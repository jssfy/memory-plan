package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
)

type QuotaRepository struct {
	db *sql.DB
}

func NewQuotaRepository(db *sql.DB) *QuotaRepository {
	return &QuotaRepository{db: db}
}

func (r *QuotaRepository) GetOrCreate(userID, subscriptionID uuid.UUID, featureKey string, limit int64, periodStart, periodEnd time.Time) (*model.QuotaUsage, error) {
	var q model.QuotaUsage
	err := r.db.QueryRow(`
		SELECT id, user_id, subscription_id, feature_key, used, "limit", period_start, period_end, updated_at
		FROM quota_usage
		WHERE user_id = $1 AND feature_key = $2 AND period_start = $3`,
		userID, featureKey, periodStart).Scan(
		&q.ID, &q.UserID, &q.SubscriptionID, &q.FeatureKey, &q.Used, &q.Limit, &q.PeriodStart, &q.PeriodEnd, &q.UpdatedAt)
	if err == sql.ErrNoRows {
		q = model.QuotaUsage{
			UserID:         userID,
			SubscriptionID: subscriptionID,
			FeatureKey:     featureKey,
			Used:           0,
			Limit:          limit,
			PeriodStart:    periodStart,
			PeriodEnd:      periodEnd,
		}
		err = r.db.QueryRow(`
			INSERT INTO quota_usage (user_id, subscription_id, feature_key, used, "limit", period_start, period_end)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, updated_at`,
			q.UserID, q.SubscriptionID, q.FeatureKey, q.Used, q.Limit, q.PeriodStart, q.PeriodEnd,
		).Scan(&q.ID, &q.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("create quota: %w", err)
		}
		return &q, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get quota: %w", err)
	}
	return &q, nil
}

func (r *QuotaRepository) IncrementUsage(id uuid.UUID, delta int64) error {
	_, err := r.db.Exec(`UPDATE quota_usage SET used = used + $1 WHERE id = $2`, delta, id)
	return err
}

func (r *QuotaRepository) ListByUser(userID uuid.UUID) ([]model.QuotaUsage, error) {
	now := time.Now()
	rows, err := r.db.Query(`
		SELECT id, user_id, subscription_id, feature_key, used, "limit", period_start, period_end, updated_at
		FROM quota_usage
		WHERE user_id = $1 AND period_start <= $2 AND period_end > $2
		ORDER BY feature_key`, userID, now)
	if err != nil {
		return nil, fmt.Errorf("list quota: %w", err)
	}
	defer rows.Close()

	var quotas []model.QuotaUsage
	for rows.Next() {
		var q model.QuotaUsage
		if err := rows.Scan(&q.ID, &q.UserID, &q.SubscriptionID, &q.FeatureKey, &q.Used, &q.Limit,
			&q.PeriodStart, &q.PeriodEnd, &q.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan quota: %w", err)
		}
		quotas = append(quotas, q)
	}
	return quotas, nil
}
