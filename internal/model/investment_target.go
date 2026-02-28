package model

type InvestmentTarget struct {
	ID           string  `json:"id"`
	UserID       string  `json:"user_id"`
	Ticker       string  `json:"ticker"`
	AnnualReturn float64 `json:"annual_return"`
}

type InvestmentTargetRequest struct {
	Ticker       string  `json:"ticker"`
	AnnualReturn float64 `json:"annual_return"`
}
