package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"ArthaFreestyle/Init/config"
	"ArthaFreestyle/Init/internal/model"

	"google.golang.org/genai"
)

type GeminiService struct {
	client *genai.Client
}

func NewGeminiService(cfg *config.Config) *GeminiService {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.GeminiAPIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}
	return &GeminiService{client: client}
}

// ExtractOCR uses Gemini Vision to extract item_name and price from an image.
func (s *GeminiService) ExtractOCR(ctx context.Context, imageData []byte, mimeType string) (*model.OCRResult, error) {
	promptText := `Kamu adalah asisten OCR. Dari gambar struk/screenshot belanja ini, ekstrak SATU item utama dan harganya.

Balas HANYA dalam format JSON (tanpa markdown, tanpa backtick):
{"item_name": "nama barang", "price": 123000}

Jika ada beberapa item, pilih yang paling mahal. Harga dalam Rupiah, tanpa titik/koma pemisah ribuan.
Jika tidak bisa membaca, balas: {"item_name": "unknown", "price": 0}`

	contents := []*genai.Content{{
		Role: genai.RoleUser,
		Parts: []*genai.Part{
			genai.NewPartFromText(promptText),
			genai.NewPartFromBytes(imageData, mimeType),
		},
	}}

	result, err := s.client.Models.GenerateContent(ctx, "gemini-2.0-flash", contents, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal proses OCR: %v", err)
	}

	text := ""
	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		text = result.Candidates[0].Content.Parts[0].Text
	}

	var ocr model.OCRResult
	if err := json.Unmarshal([]byte(text), &ocr); err != nil {
		return nil, fmt.Errorf("gagal parse hasil OCR: %s", text)
	}

	return &ocr, nil
}

// GenerateFeedback creates AI feedback/roasting based on financial data and persona.
func (s *GeminiService) GenerateFeedback(ctx context.Context, user *model.User, sua float64, itemName string, price float64, status string, persona string, simulation *model.SimulationResult) (string, error) {

	var personaInstruction string
	switch persona {
	case "TIMOTHY_STYLE":
		personaInstruction = `PERSONA: Kamu adalah "Timothy Ronald" versi sarkastis. Gaya bicara:
- Tegas, to the point, dan pedas
- Sering menyindir dengan analogi investasi
- Bandingkan harga barang dengan potensi investasi
- Gunakan kalimat-kalimat iconic seperti "Uang itu bukan buat dibuang, tapi buat bekerja untuk kamu"
- Roasting agresif tapi tetap edukatif
- Pakai bahasa Indonesia campur istilah finance`
	default: // NORMAL
		personaInstruction = `PERSONA: Kamu adalah penasihat keuangan yang ramah tapi jujur.
- Evaluasi pembelian secara objektif
- Berikan saran yang konstruktif
- Tetap sopan tapi tegas kalau pengeluaran berbahaya
- Gunakan bahasa Indonesia yang mudah dipahami`
	}

	simulationContext := ""
	if simulation != nil {
		simulationContext = fmt.Sprintf(`
SIMULASI INVESTASI:
- Jika uang Rp %.0f diinvestasikan ke %s (return %.1f%%/tahun)
- Dalam %d tahun akan menjadi Rp %.0f
- Keuntungan: Rp %.0f`,
			price, simulation.Ticker, simulation.AnnualReturn*100,
			simulation.Years, simulation.FutureValue, simulation.Profit)
	}

	prompt := fmt.Sprintf(`%s

DATA KEUANGAN USER:
- Pendapatan Bulanan: Rp %.0f
- Kebutuhan Pokok: Rp %.0f
- Utang Bulanan: Rp %.0f
- Jumlah Tanggungan: %d orang
- Sisa Uang Aman (SUA): Rp %.0f

TRANSAKSI:
- Barang: %s
- Harga: Rp %.0f
- Status: %s (rasio terhadap SUA)
%s

INSTRUKSI:
1. Berikan feedback 2-3 paragraf tentang keputusan pembelian ini
2. Gunakan fakta tanggungan %d orang untuk memperkuat narasi jika pengeluaran berbahaya
3. Bandingkan harga barang dengan konteks utang dan kebutuhan bulanan
4. JANGAN gunakan markdown formatting (bold, italic, header)
5. Gunakan emoji seperlunya`,
		personaInstruction,
		user.MonthlyIncome, user.MonthlyNeeds, user.MonthlyDebt,
		user.DependentCount, sua,
		itemName, price, status,
		simulationContext,
		user.DependentCount,
	)

	result, err := s.client.Models.GenerateContent(ctx, "gemini-2.0-flash", genai.Text(prompt), nil)
	if err != nil {
		return "", fmt.Errorf("gagal generate feedback: %v", err)
	}

	text := ""
	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		text = result.Candidates[0].Content.Parts[0].Text
	}

	return text, nil
}
