package repository

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
)

type PlanRepository struct {
	db *sql.DB
}

func NewPlanRepository(db *sql.DB) *PlanRepository {
	return &PlanRepository{db: db}
}

func (r *PlanRepository) List() ([]model.Plan, error) {
	rows, err := r.db.Query(`
		SELECT id, name, slug, description, price_monthly, price_yearly, is_custom, sort_order, is_active, created_at, updated_at
		FROM plans WHERE is_active = true ORDER BY sort_order`)
	if err != nil {
		return nil, fmt.Errorf("list plans: %w", err)
	}
	defer rows.Close()

	var plans []model.Plan
	for rows.Next() {
		var p model.Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.PriceMonthly, &p.PriceYearly,
			&p.IsCustom, &p.SortOrder, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan plan: %w", err)
		}
		plans = append(plans, p)
	}

	// load features for all plans
	for i := range plans {
		features, err := r.GetFeatures(plans[i].ID)
		if err != nil {
			return nil, err
		}
		plans[i].Features = features
	}
	return plans, nil
}

func (r *PlanRepository) GetByID(id uuid.UUID) (*model.Plan, error) {
	var p model.Plan
	err := r.db.QueryRow(`
		SELECT id, name, slug, description, price_monthly, price_yearly, is_custom, sort_order, is_active, created_at, updated_at
		FROM plans WHERE id = $1`, id).Scan(
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.PriceMonthly, &p.PriceYearly,
		&p.IsCustom, &p.SortOrder, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get plan: %w", err)
	}
	features, err := r.GetFeatures(p.ID)
	if err != nil {
		return nil, err
	}
	p.Features = features
	return &p, nil
}

func (r *PlanRepository) GetBySlug(slug string) (*model.Plan, error) {
	var p model.Plan
	err := r.db.QueryRow(`
		SELECT id, name, slug, description, price_monthly, price_yearly, is_custom, sort_order, is_active, created_at, updated_at
		FROM plans WHERE slug = $1`, slug).Scan(
		&p.ID, &p.Name, &p.Slug, &p.Description, &p.PriceMonthly, &p.PriceYearly,
		&p.IsCustom, &p.SortOrder, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get plan by slug: %w", err)
	}
	features, err := r.GetFeatures(p.ID)
	if err != nil {
		return nil, err
	}
	p.Features = features
	return &p, nil
}

func (r *PlanRepository) Create(p *model.Plan) error {
	return r.db.QueryRow(`
		INSERT INTO plans (name, slug, description, price_monthly, price_yearly, is_custom, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at, updated_at`,
		p.Name, p.Slug, p.Description, p.PriceMonthly, p.PriceYearly, p.IsCustom, p.SortOrder,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *PlanRepository) Update(p *model.Plan) error {
	_, err := r.db.Exec(`
		UPDATE plans SET name=$1, description=$2, price_monthly=$3, price_yearly=$4,
		is_custom=$5, sort_order=$6, is_active=$7 WHERE id=$8`,
		p.Name, p.Description, p.PriceMonthly, p.PriceYearly, p.IsCustom, p.SortOrder, p.IsActive, p.ID)
	return err
}

func (r *PlanRepository) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(`DELETE FROM plans WHERE id = $1`, id)
	return err
}

func (r *PlanRepository) GetFeatures(planID uuid.UUID) ([]model.PlanFeature, error) {
	rows, err := r.db.Query(`
		SELECT id, plan_id, name, key, value, value_type, sort_order
		FROM plan_features WHERE plan_id = $1 ORDER BY sort_order`, planID)
	if err != nil {
		return nil, fmt.Errorf("get features: %w", err)
	}
	defer rows.Close()

	var features []model.PlanFeature
	for rows.Next() {
		var f model.PlanFeature
		if err := rows.Scan(&f.ID, &f.PlanID, &f.Name, &f.Key, &f.Value, &f.ValueType, &f.SortOrder); err != nil {
			return nil, fmt.Errorf("scan feature: %w", err)
		}
		features = append(features, f)
	}
	return features, nil
}

func (r *PlanRepository) ReplaceFeatures(planID uuid.UUID, features []model.PlanFeature) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM plan_features WHERE plan_id = $1`, planID); err != nil {
		return err
	}
	for _, f := range features {
		_, err := tx.Exec(`
			INSERT INTO plan_features (plan_id, name, key, value, value_type, sort_order)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			planID, f.Name, f.Key, f.Value, f.ValueType, f.SortOrder)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
