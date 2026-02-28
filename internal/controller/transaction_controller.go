package controller

import (
	"io"

	"ArthaFreestyle/Init/internal/model"
	"ArthaFreestyle/Init/internal/service"
	"ArthaFreestyle/Init/pkg/response"

	"github.com/gofiber/fiber/v2"
)

type TransactionController struct {
	txSvc *service.TransactionService
}

func NewTransactionController(txSvc *service.TransactionService) *TransactionController {
	return &TransactionController{txSvc: txSvc}
}

// ManualInput godoc
// @Summary      Submit manual transaction
// @Description  Evaluate a purchase with manual text input. Returns status, AI feedback, and simulation.
// @Tags         Transactions
// @Accept       json
// @Produce      json
// @Param        body  body  model.ManualTransactionRequest  true  "Transaction data with persona"
// @Success      201  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/transactions/manual [post]
func (ctrl *TransactionController) ManualInput(c *fiber.Ctx) error {
	var req model.ManualTransactionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	if req.UserID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id wajib diisi")
	}
	if req.ItemName == "" {
		return response.Error(c, fiber.StatusBadRequest, "item_name wajib diisi")
	}
	if req.Price <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "price harus lebih dari 0")
	}
	if req.Persona == "" {
		req.Persona = "NORMAL"
	}
	if req.Persona != "NORMAL" && req.Persona != "TIMOTHY_STYLE" {
		return response.Error(c, fiber.StatusBadRequest, "persona harus NORMAL atau TIMOTHY_STYLE")
	}

	result, err := ctrl.txSvc.ProcessManual(c.Context(), &req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(response.Response{
		Success: true,
		Message: "Transaksi dievaluasi",
		Data:    result,
	})
}

// OCRInput godoc
// @Summary      Submit OCR transaction
// @Description  Evaluate a purchase from receipt/screenshot image via Gemini Vision OCR.
// @Tags         Transactions
// @Accept       multipart/form-data
// @Produce      json
// @Param        image    formData  file    true  "Receipt/screenshot image"
// @Param        user_id  formData  string  true  "User ID"
// @Param        persona  formData  string  false "AI persona: NORMAL or TIMOTHY_STYLE"
// @Success      201  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/transactions/ocr [post]
func (ctrl *TransactionController) OCRInput(c *fiber.Ctx) error {
	userID := c.FormValue("user_id")
	if userID == "" {
		return response.Error(c, fiber.StatusBadRequest, "user_id wajib diisi")
	}

	persona := c.FormValue("persona")
	if persona == "" {
		persona = "NORMAL"
	}
	if persona != "NORMAL" && persona != "TIMOTHY_STYLE" {
		return response.Error(c, fiber.StatusBadRequest, "persona harus NORMAL atau TIMOTHY_STYLE")
	}

	file, err := c.FormFile("image")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "File gambar wajib dikirim (field: image)")
	}

	f, err := file.Open()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membaca file")
	}
	defer f.Close()

	imageData, err := io.ReadAll(f)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membaca file")
	}

	mimeType := file.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	result, err := ctrl.txSvc.ProcessOCR(c.Context(), userID, persona, imageData, mimeType)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(response.Response{
		Success: true,
		Message: "Transaksi OCR dievaluasi",
		Data:    result,
	})
}

// Resolve godoc
// @Summary      Resolve transaction decision
// @Description  Finalize transaction as BOUGHT or CANCELED
// @Tags         Transactions
// @Accept       json
// @Produce      json
// @Param        id    path  string              true  "Transaction ID"
// @Param        body  body  model.ResolveRequest true  "Decision"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Response
// @Router       /api/v1/transactions/{id}/resolve [put]
func (ctrl *TransactionController) Resolve(c *fiber.Ctx) error {
	txID := c.Params("id")

	var req model.ResolveRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	result, err := ctrl.txSvc.Resolve(c.Context(), txID, req.Decision)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	msg := "Transaksi diperbarui"
	if req.Decision == "CANCELED" {
		msg = "🎉 Uangmu selamat! Good job!"
	} else {
		msg = "😤 Ya sudah... semoga nggak nyesel."
	}

	return response.Success(c, msg, result)
}
