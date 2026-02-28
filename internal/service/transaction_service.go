package service

import (
	"context"
	"fmt"

	"ArthaFreestyle/Init/internal/model"
	"ArthaFreestyle/Init/internal/repository"
)

type TransactionService struct {
	txRepo         *repository.TransactionRepository
	userRepo       *repository.UserRepository
	investmentRepo *repository.InvestmentRepository
	geminiSvc      *GeminiService
	simulationSvc  *SimulationService
}

func NewTransactionService(
	txRepo *repository.TransactionRepository,
	userRepo *repository.UserRepository,
	investmentRepo *repository.InvestmentRepository,
	geminiSvc *GeminiService,
	simulationSvc *SimulationService,
) *TransactionService {
	return &TransactionService{
		txRepo:         txRepo,
		userRepo:       userRepo,
		investmentRepo: investmentRepo,
		geminiSvc:      geminiSvc,
		simulationSvc:  simulationSvc,
	}
}

// EvaluateStatus determines SAFE / WARNING / CRITICAL
func (s *TransactionService) EvaluateStatus(price, sua float64) string {
	if sua <= 0 {
		return "CRITICAL"
	}
	ratio := (price / sua) * 100
	switch {
	case ratio <= 15:
		return "SAFE"
	case ratio <= 30:
		return "WARNING"
	default:
		return "CRITICAL"
	}
}

// ProcessManual handles manual text input transactions.
func (s *TransactionService) ProcessManual(ctx context.Context, req *model.ManualTransactionRequest) (*model.TransactionResponse, error) {
	// Get user
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("user tidak ditemukan, isi profil dulu")
	}

	// Calculate SUA
	sua := user.MonthlyIncome - (user.MonthlyNeeds + user.MonthlyDebt)

	// Evaluate status
	status := s.EvaluateStatus(req.Price, sua)

	// Simulation for WARNING/CRITICAL
	var simulation *model.SimulationResult
	if status != "SAFE" {
		simulation = s.buildSimulation(ctx, req.UserID, req.Price)
	}

	// Generate LLM feedback
	feedback, err := s.geminiSvc.GenerateFeedback(ctx, user, sua, req.ItemName, req.Price, status, req.Persona, simulation)
	if err != nil {
		return nil, err
	}

	// Save transaction
	tx := &model.Transaction{
		UserID:      req.UserID,
		ItemName:    req.ItemName,
		Price:       req.Price,
		InputType:   "MANUAL",
		Status:      status,
		LLMFeedback: feedback,
		Decision:    "PENDING",
	}
	saved, err := s.txRepo.Create(ctx, tx)
	if err != nil {
		return nil, err
	}

	return &model.TransactionResponse{
		Transaction: *saved,
		SUA:         sua,
		Simulation:  simulation,
	}, nil
}

// ProcessOCR handles image-based transactions via Gemini Vision.
func (s *TransactionService) ProcessOCR(ctx context.Context, userID, persona string, imageData []byte, mimeType string) (*model.TransactionResponse, error) {
	// Extract item from image
	ocr, err := s.geminiSvc.ExtractOCR(ctx, imageData, mimeType)
	if err != nil {
		return nil, err
	}
	if ocr.Price <= 0 {
		return nil, fmt.Errorf("gagal membaca harga dari gambar, coba input manual")
	}

	// Process like manual
	return s.ProcessManual(ctx, &model.ManualTransactionRequest{
		UserID:   userID,
		ItemName: ocr.ItemName,
		Price:    ocr.Price,
		Persona:  persona,
	})
}

// Resolve finalizes a transaction decision (BOUGHT or CANCELED).
func (s *TransactionService) Resolve(ctx context.Context, txID, decision string) (*model.Transaction, error) {
	// Validate decision
	if decision != "BOUGHT" && decision != "CANCELED" {
		return nil, fmt.Errorf("decision harus BOUGHT atau CANCELED")
	}

	// Get transaction
	tx, err := s.txRepo.FindByID(ctx, txID)
	if err != nil {
		return nil, fmt.Errorf("transaksi tidak ditemukan")
	}

	if tx.Decision != "PENDING" {
		return nil, fmt.Errorf("transaksi sudah diputuskan: %s", tx.Decision)
	}

	return s.txRepo.UpdateDecision(ctx, txID, decision)
}

func (s *TransactionService) buildSimulation(ctx context.Context, userID string, price float64) *model.SimulationResult {
	targets, err := s.investmentRepo.FindByUserID(ctx, userID)
	if err != nil || len(targets) == 0 {
		// Default simulation if no target set
		fv := s.simulationSvc.CalculateFV(price, 0.10, 10)
		return &model.SimulationResult{
			Ticker:       "Default (10%)",
			AnnualReturn: 0.10,
			Years:        10,
			FutureValue:  fv,
			Profit:       fv - price,
		}
	}

	// Use first investment target
	t := targets[0]
	fv := s.simulationSvc.CalculateFV(price, t.AnnualReturn, 10)
	return &model.SimulationResult{
		Ticker:       t.Ticker,
		AnnualReturn: t.AnnualReturn,
		Years:        10,
		FutureValue:  fv,
		Profit:       fv - price,
	}
}
