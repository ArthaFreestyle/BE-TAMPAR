package model

import "time"

type User struct {
	ID             string    `json:"id"`
	MonthlyIncome  float64   `json:"monthly_income"`
	MonthlyNeeds   float64   `json:"monthly_needs"`
	MonthlyDebt    float64   `json:"monthly_debt"`
	DependentCount int       `json:"dependent_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type UserProfileRequest struct {
	MonthlyIncome     float64                   `json:"monthly_income"`
	MonthlyNeeds      float64                   `json:"monthly_needs"`
	MonthlyDebt       float64                   `json:"monthly_debt"`
	DependentCount    int                       `json:"dependent_count"`
	InvestmentTargets []InvestmentTargetRequest `json:"investment_targets"`
}
