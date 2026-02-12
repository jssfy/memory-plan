package repository

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(p *model.Payment) error {
	return r.db.QueryRow(`
		INSERT INTO payments (user_id, subscription_id, amount, currency, status, payment_method, external_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`,
		p.UserID, p.SubscriptionID, p.Amount, p.Currency, p.Status, p.PaymentMethod, p.ExternalID,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *PaymentRepository) UpdateStatus(id uuid.UUID, status string) error {
	_, err := r.db.Exec(`UPDATE payments SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *PaymentRepository) GetByExternalID(externalID string) (*model.Payment, error) {
	var p model.Payment
	err := r.db.QueryRow(`
		SELECT id, user_id, subscription_id, amount, currency, status, payment_method, external_id, created_at
		FROM payments WHERE external_id = $1`, externalID).Scan(
		&p.ID, &p.UserID, &p.SubscriptionID, &p.Amount, &p.Currency, &p.Status, &p.PaymentMethod, &p.ExternalID, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	return &p, nil
}

func (r *PaymentRepository) ListByUserID(userID uuid.UUID) ([]model.Payment, error) {
	rows, err := r.db.Query(`
		SELECT id, user_id, subscription_id, amount, currency, status, payment_method, external_id, created_at
		FROM payments WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	var payments []model.Payment
	for rows.Next() {
		var p model.Payment
		if err := rows.Scan(&p.ID, &p.UserID, &p.SubscriptionID, &p.Amount, &p.Currency,
			&p.Status, &p.PaymentMethod, &p.ExternalID, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, p)
	}
	return payments, nil
}
