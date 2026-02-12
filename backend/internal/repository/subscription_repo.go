package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) Create(s *model.Subscription) error {
	return r.db.QueryRow(`
		INSERT INTO subscriptions (user_id, plan_id, status, billing_cycle, current_period_start, current_period_end)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`,
		s.UserID, s.PlanID, s.Status, s.BillingCycle, s.CurrentPeriodStart, s.CurrentPeriodEnd,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *SubscriptionRepository) GetActiveByUserID(userID uuid.UUID) (*model.Subscription, error) {
	var s model.Subscription
	var p model.Plan
	err := r.db.QueryRow(`
		SELECT s.id, s.user_id, s.plan_id, s.status, s.billing_cycle,
			s.current_period_start, s.current_period_end, s.canceled_at, s.created_at, s.updated_at,
			p.id, p.name, p.slug, p.description, p.price_monthly, p.price_yearly, p.is_custom
		FROM subscriptions s
		JOIN plans p ON p.id = s.plan_id
		WHERE s.user_id = $1 AND s.status IN ('active','trialing')
		ORDER BY s.created_at DESC LIMIT 1`, userID).Scan(
		&s.ID, &s.UserID, &s.PlanID, &s.Status, &s.BillingCycle,
		&s.CurrentPeriodStart, &s.CurrentPeriodEnd, &s.CanceledAt, &s.CreatedAt, &s.UpdatedAt,
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.PriceMonthly, &p.PriceYearly, &p.IsCustom)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active subscription: %w", err)
	}
	s.Plan = &p
	return &s, nil
}

func (r *SubscriptionRepository) GetByID(id uuid.UUID) (*model.Subscription, error) {
	var s model.Subscription
	var p model.Plan
	err := r.db.QueryRow(`
		SELECT s.id, s.user_id, s.plan_id, s.status, s.billing_cycle,
			s.current_period_start, s.current_period_end, s.canceled_at, s.created_at, s.updated_at,
			p.id, p.name, p.slug, p.description, p.price_monthly, p.price_yearly, p.is_custom
		FROM subscriptions s
		JOIN plans p ON p.id = s.plan_id
		WHERE s.id = $1`, id).Scan(
		&s.ID, &s.UserID, &s.PlanID, &s.Status, &s.BillingCycle,
		&s.CurrentPeriodStart, &s.CurrentPeriodEnd, &s.CanceledAt, &s.CreatedAt, &s.UpdatedAt,
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.PriceMonthly, &p.PriceYearly, &p.IsCustom)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get subscription: %w", err)
	}
	s.Plan = &p
	return &s, nil
}

func (r *SubscriptionRepository) Cancel(id uuid.UUID) error {
	now := time.Now()
	_, err := r.db.Exec(`
		UPDATE subscriptions SET status = 'canceled', canceled_at = $1 WHERE id = $2`,
		now, id)
	return err
}

func (r *SubscriptionRepository) UpdateStatus(id uuid.UUID, status model.SubscriptionStatus) error {
	_, err := r.db.Exec(`UPDATE subscriptions SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *SubscriptionRepository) ListByUserID(userID uuid.UUID) ([]model.Subscription, error) {
	rows, err := r.db.Query(`
		SELECT s.id, s.user_id, s.plan_id, s.status, s.billing_cycle,
			s.current_period_start, s.current_period_end, s.canceled_at, s.created_at, s.updated_at,
			p.name, p.slug
		FROM subscriptions s
		JOIN plans p ON p.id = s.plan_id
		WHERE s.user_id = $1 ORDER BY s.created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var s model.Subscription
		var p model.Plan
		if err := rows.Scan(&s.ID, &s.UserID, &s.PlanID, &s.Status, &s.BillingCycle,
			&s.CurrentPeriodStart, &s.CurrentPeriodEnd, &s.CanceledAt, &s.CreatedAt, &s.UpdatedAt,
			&p.Name, &p.Slug); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		s.Plan = &p
		subs = append(subs, s)
	}
	return subs, nil
}
