package repository

import (
	"context"

	"ArthaFreestyle/Init/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	db *pgxpool.Pool
}

func NewTransactionRepository(db *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *model.Transaction) (*model.Transaction, error) {
	query := `
		INSERT INTO transactions (user_id, item_name, price, input_type, status, llm_feedback, decision)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, item_name, price, input_type, status, llm_feedback, decision, created_at
	`
	result := &model.Transaction{}
	err := r.db.QueryRow(ctx, query,
		tx.UserID, tx.ItemName, tx.Price, tx.InputType, tx.Status, tx.LLMFeedback, tx.Decision,
	).Scan(
		&result.ID, &result.UserID, &result.ItemName, &result.Price,
		&result.InputType, &result.Status, &result.LLMFeedback, &result.Decision, &result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *TransactionRepository) FindByID(ctx context.Context, id string) (*model.Transaction, error) {
	query := `
		SELECT id, user_id, item_name, price, input_type, status, llm_feedback, decision, created_at
		FROM transactions WHERE id = $1
	`
	result := &model.Transaction{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&result.ID, &result.UserID, &result.ItemName, &result.Price,
		&result.InputType, &result.Status, &result.LLMFeedback, &result.Decision, &result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *TransactionRepository) UpdateDecision(ctx context.Context, id, decision string) (*model.Transaction, error) {
	query := `
		UPDATE transactions SET decision = $1 WHERE id = $2
		RETURNING id, user_id, item_name, price, input_type, status, llm_feedback, decision, created_at
	`
	result := &model.Transaction{}
	err := r.db.QueryRow(ctx, query, decision, id).Scan(
		&result.ID, &result.UserID, &result.ItemName, &result.Price,
		&result.InputType, &result.Status, &result.LLMFeedback, &result.Decision, &result.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *TransactionRepository) FindByUserID(ctx context.Context, userID string) ([]model.Transaction, error) {
	query := `
		SELECT id, user_id, item_name, price, input_type, status, llm_feedback, decision, created_at
		FROM transactions WHERE user_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []model.Transaction
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.ItemName, &t.Price,
			&t.InputType, &t.Status, &t.LLMFeedback, &t.Decision, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, t)
	}
	return txs, nil
}
