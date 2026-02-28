package repository

import (
	"context"

	"ArthaFreestyle/Init/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Upsert(ctx context.Context, userID string, req *model.UserProfileRequest) (*model.User, error) {
	query := `
		INSERT INTO users (id, monthly_income, monthly_needs, monthly_debt, dependent_count)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			monthly_income = EXCLUDED.monthly_income,
			monthly_needs = EXCLUDED.monthly_needs,
			monthly_debt = EXCLUDED.monthly_debt,
			dependent_count = EXCLUDED.dependent_count
		RETURNING id, monthly_income, monthly_needs, monthly_debt, dependent_count, created_at
	`
	user := &model.User{}
	err := r.db.QueryRow(ctx, query,
		userID, req.MonthlyIncome, req.MonthlyNeeds, req.MonthlyDebt, req.DependentCount,
	).Scan(&user.ID, &user.MonthlyIncome, &user.MonthlyNeeds, &user.MonthlyDebt, &user.DependentCount, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, userID string) (*model.User, error) {
	query := `SELECT id, monthly_income, monthly_needs, monthly_debt, dependent_count, created_at FROM users WHERE id = $1`
	user := &model.User{}
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID, &user.MonthlyIncome, &user.MonthlyNeeds, &user.MonthlyDebt, &user.DependentCount, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}
