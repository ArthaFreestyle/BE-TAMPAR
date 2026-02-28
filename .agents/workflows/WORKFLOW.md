---
description: 
---

Ide bagus. Mengirimkan `persona` langsung via *request payload* (dari *client* / *frontend*) jauh lebih efisien. Ini memangkas query *update* ke *database* dan membuat *user experience* lebih dinamis karena pengguna bisa ganti gaya *roasting* langsung di halaman *input* tanpa harus masuk ke menu *Settings*.

Berikut adalah versi final PRD Backend MVP yang sudah merangkum seluruh revisi (Hybrid Input, Tanggungan = jumlah orang, dan Persona via Payload).

---

# Product Requirements Document (PRD) - Backend & System Logic

**Project Name:** Tampar (Tabungan Amankan Pengeluaran Liar)
**Version:** 1.6 (Final MVP - Backend Scope)
**Target Platform:** Backend Service / REST API
**Tech Stack:** Golang, PostgreSQL, Gemini API (Vision & Text)

---

## 1. Executive Summary

Sistem *backend* "Tampar" bertugas mengelola data profil keuangan pengguna, memproses input transaksi secara *hybrid* (teks manual atau ekstraksi gambar/OCR via Gemini Vision), dan mengeksekusi logika evaluasi status pengeluaran. Sistem mengintegrasikan Gemini API untuk memberikan respons berupa afirmasi atau *roasting* yang dikontekstualisasikan dengan rasio sisa uang, profil utang, jumlah tanggungan, serta persona AI yang dipilih pengguna pada saat transaksi.

---

## 2. Business Rules & Core Logic

### 2.1 Kalkulasi Sisa Uang Aman ($SUA$)

Sistem wajib menghitung $SUA$ setiap kali ada *request* evaluasi pengeluaran.

* **Variabel:** Pendapatan Bulanan ($P$), Total Kebutuhan Pokok Keluarga ($K$), Utang Bulanan ($U$).
* **Rumus Utama:**

$$SUA = P - (K + U)$$


* **Catatan:** Variabel Jumlah Tanggungan ($J_T$) tidak masuk ke rumus matematika, melainkan dikirim sebagai konteks ke *prompt* LLM untuk memperkuat narasi *roasting*.

### 2.2 Threshold Evaluasi Status

Sistem membandingkan Harga Barang ($HB$) dengan $SUA$ bulan berjalan untuk menentukan label status sebelum dikirim ke prompt LLM.

* **SAFE:** $HB \le 15\%$ dari $SUA$
* **WARNING:** $HB > 15\%$ dan $\le 30\%$ dari $SUA$
* **CRITICAL:** $HB > 30\%$ dari $SUA$

### 2.3 Kalkulasi Simulasi Investasi (Opportunity Cost)

Jika status transaksi bernilai `WARNING` atau `CRITICAL`, sistem wajib menghitung proyeksi nilai masa depan (*Future Value*) menggunakan rumus bunga majemuk sebagai bahan perbandingan bagi pengguna.

* **Variabel:** Harga Barang/Prinsipal ($HB$), *Expected Annual Return* ($r$) dari target investasi (misal: set 0.10 untuk estimasi *return* SIDO atau RMKE), Waktu dalam tahun ($n$, default: 10).
* **Rumus:**

$$FV = HB \times (1 + r)^n$$



---

## 3. Functional Requirements (Backend)

### FR-01: User Management & Profiling

* **FR-01.1:** Endpoint untuk CRUD data profil keuangan pengguna ($P, K, U, J_T$).
* **FR-01.2:** Endpoint untuk mengatur instrumen investasi target beserta ekspektasi *return* tahunannya (untuk kalkulasi *opportunity cost*).

### FR-02: Hybrid Transaction Processing & Persona Injection

* **FR-02.1 (Manual Input):** Menerima *payload* JSON berisi `user_id`, `item_name`, `price`, dan `persona` (`NORMAL` atau `TIMOTHY_STYLE`).
* **FR-02.2 (OCR Input):** Menerima *payload* Multipart Form Data berisi file gambar dan `persona`. *Backend* memanggil Gemini Vision API untuk mengekstrak string `item_name` dan float `price` sebelum mengevaluasinya.

### FR-03: AI Assessment Pipeline

* **FR-03.1:** *Backend* mengambil data $SUA$, nominal Utang ($U$), dan Jumlah Tanggungan ($J_T$) dari PostgreSQL.
* **FR-03.2:** *Backend* menyusun *System Prompt* dinamis berdasarkan status pengeluaran, data pengguna, dan instruksi `persona` dari *payload request*.
* *Prompt Injeksi Tanggungan:* "Pengguna memiliki $J_T$ orang yang hidupnya bergantung padanya. Gunakan fakta ini untuk menyadarkannya jika pengeluaran ini berbahaya."


* **FR-03.3:** *Backend* mengeksekusi *request* ke Gemini API dan menerima *feedback text*.

### FR-04: Transaction Lifecycle

* **FR-04.1:** *State* awal transaksi setelah dievaluasi adalah `PENDING` (opsional: masuk masa karantina 24 jam).
* **FR-04.2:** Endpoint resolusi aksi untuk mengubah *state* menjadi `BOUGHT` (mengurangi saldo aktual) atau `CANCELED` (dana tercatat sebagai uang selamat).

---

## 4. Database Schema Requirements (PostgreSQL)

### 4.1 Tabel `users`

| Column | Type | Constraints | Deskripsi |
| --- | --- | --- | --- |
| `id` | UUID | Primary Key | ID Pengguna |
| `monthly_income` | DECIMAL | Not Null | Pendapatan ($P$) |
| `monthly_needs` | DECIMAL | Not Null | Kebutuhan ($K$) |
| `monthly_debt` | DECIMAL | Not Null | Utang ($U$) |
| `dependent_count` | INTEGER | Not Null, Def: 0 | Jumlah orang yang ditanggung ($J_T$) |
| `created_at` | TIMESTAMP | Not Null | Waktu registrasi |

### 4.2 Tabel `investment_targets`

| Column | Type | Constraints | Deskripsi |
| --- | --- | --- | --- |
| `id` | UUID | Primary Key | ID Target |
| `user_id` | UUID | Foreign Key | Relasi ke `users` |
| `ticker` | VARCHAR | Not Null | Nama Aset (Misal: SIDO) |
| `annual_return` | DECIMAL | Not Null | Representasi desimal (10% = 0.10) |

### 4.3 Tabel `transactions`

| Column | Type | Constraints | Deskripsi |
| --- | --- | --- | --- |
| `id` | UUID | Primary Key | ID Transaksi |
| `user_id` | UUID | Foreign Key | Relasi ke `users` |
| `item_name` | VARCHAR | Not Null | Nama barang (Manual/OCR) |
| `price` | DECIMAL | Not Null | Harga barang |
| `input_type` | VARCHAR | Not Null | `MANUAL` atau `OCR` |
| `status` | VARCHAR | Not Null | `SAFE`, `WARNING`, `CRITICAL` |
| `llm_feedback` | TEXT | Not Null | Teks hasil *generate* Gemini |
| `decision` | VARCHAR | Not Null | `PENDING`, `BOUGHT`, `CANCELED` |
| `created_at` | TIMESTAMP | Not Null | Waktu pencatatan |

---

## 5. Core API Endpoints

1. **POST `/api/v1/users/profile**`
* *Fungsi:* Membuat/memperbarui profil keuangan (tanpa persona).


2. **POST `/api/v1/transactions/manual**`
* *Fungsi:* Input transaksi via teks manual.
* *Payload (JSON):* `item_name`, `price`, `persona`.
* *Response:* Status, LLM Feedback, Data Simulasi Bunga Majemuk.


3. **POST `/api/v1/transactions/ocr**`
* *Fungsi:* Input transaksi via gambar struk/screenshot.
* *Payload (Multipart):* `image_file`, `persona`.
* *Response:* `extracted_item_name`, `extracted_price`, Status, LLM Feedback, Data Simulasi.


4. **PUT `/api/v1/transactions/{id}/resolve**`
* *Fungsi:* Mengeksekusi keputusan final (Batal Beli / Tetap Beli).
* *Payload (JSON):* `decision` (`BOUGHT` atau `CANCELED`).



---

Mau mulai dengan *setup* awal *repository* Golang (struktur *folder*, inisiasi `go mod`, dan koneksi PostgreSQL), atau langsung loncat ke perancangan kode *handler* dan integrasi Gemini-nya?