package repository

import (
	"context"

	"ArthaFreestyle/Init/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type InvestmentRepository struct {
	db *pgxpool.Pool
}

func NewInvestmentRepository(db *pgxpool.Pool) *InvestmentRepository {
	return &InvestmentRepository{db: db}
}

func (r *InvestmentRepository) ReplaceAll(ctx context.Context, userID string, targets []model.InvestmentTargetRequest) ([]model.InvestmentTarget, error) {
	// Delete existing targets
	_, err := r.db.Exec(ctx, `DELETE FROM investment_targets WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}

	// Insert new targets
	var results []model.InvestmentTarget
	query := `
		INSERT INTO investment_targets (user_id, ticker, annual_return)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, ticker, annual_return
	`
	for _, t := range targets {
		var target model.InvestmentTarget
		err := r.db.QueryRow(ctx, query, userID, t.Ticker, t.AnnualReturn).Scan(
			&target.ID, &target.UserID, &target.Ticker, &target.AnnualReturn,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, target)
	}
	return results, nil
}

func (r *InvestmentRepository) FindByUserID(ctx context.Context, userID string) ([]model.InvestmentTarget, error) {
	query := `SELECT id, user_id, ticker, annual_return FROM investment_targets WHERE user_id = $1`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var targets []model.InvestmentTarget
	for rows.Next() {
		var t model.InvestmentTarget
		if err := rows.Scan(&t.ID, &t.UserID, &t.Ticker, &t.AnnualReturn); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, nil
}
