package model

import "time"

type Transaction struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	ItemName    string    `json:"item_name"`
	Price       float64   `json:"price"`
	InputType   string    `json:"input_type"`
	Status      string    `json:"status"`
	LLMFeedback string    `json:"llm_feedback"`
	Decision    string    `json:"decision"`
	CreatedAt   time.Time `json:"created_at"`
}

type ManualTransactionRequest struct {
	UserID   string  `json:"user_id"`
	ItemName string  `json:"item_name"`
	Price    float64 `json:"price"`
	Persona  string  `json:"persona"`
}

type ResolveRequest struct {
	Decision string `json:"decision"`
}

type TransactionResponse struct {
	Transaction Transaction       `json:"transaction"`
	SUA         float64           `json:"sua"`
	Simulation  *SimulationResult `json:"simulation,omitempty"`
}

type SimulationResult struct {
	Ticker       string  `json:"ticker"`
	AnnualReturn float64 `json:"annual_return"`
	Years        int     `json:"years"`
	FutureValue  float64 `json:"future_value"`
	Profit       float64 `json:"profit"`
}

type OCRResult struct {
	ItemName string  `json:"item_name"`
	Price    float64 `json:"price"`
}
