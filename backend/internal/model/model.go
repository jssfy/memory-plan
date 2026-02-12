package model

import (
	"time"

	"github.com/google/uuid"
)

// Plan represents a subscription pricing plan.
type Plan struct {
	ID          uuid.UUID     `json:"id"`
	Name        string        `json:"name"`
	Slug        string        `json:"slug"`
	Description string        `json:"description"`
	PriceMonthly int          `json:"price_monthly"` // cents, 0 for free
	PriceYearly  int          `json:"price_yearly"`  // cents, 0 for free
	IsCustom    bool          `json:"is_custom"`      // for Enterprise
	SortOrder   int           `json:"sort_order"`
	IsActive    bool          `json:"is_active"`
	Features    []PlanFeature `json:"features,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

// PlanFeature represents a feature or quota associated with a plan.
type PlanFeature struct {
	ID        uuid.UUID `json:"id"`
	PlanID    uuid.UUID `json:"plan_id"`
	Name      string    `json:"name"`
	Key       string    `json:"key"`       // e.g. "memos_limit", "api_calls"
	Value     string    `json:"value"`     // e.g. "1000", "unlimited", "true"
	ValueType string    `json:"value_type"` // "number", "boolean", "string"
	SortOrder int       `json:"sort_order"`
}

// User represents a registered user.
type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SubscriptionStatus enumerates subscription states.
type SubscriptionStatus string

const (
	SubscriptionActive    SubscriptionStatus = "active"
	SubscriptionCanceled  SubscriptionStatus = "canceled"
	SubscriptionPastDue   SubscriptionStatus = "past_due"
	SubscriptionTrialing  SubscriptionStatus = "trialing"
	SubscriptionExpired   SubscriptionStatus = "expired"
)

// Subscription represents a user's subscription to a plan.
type Subscription struct {
	ID                uuid.UUID          `json:"id"`
	UserID            uuid.UUID          `json:"user_id"`
	PlanID            uuid.UUID          `json:"plan_id"`
	Status            SubscriptionStatus `json:"status"`
	BillingCycle      string             `json:"billing_cycle"` // "monthly" or "yearly"
	CurrentPeriodStart time.Time         `json:"current_period_start"`
	CurrentPeriodEnd   time.Time         `json:"current_period_end"`
	CanceledAt        *time.Time         `json:"canceled_at,omitempty"`
	Plan              *Plan              `json:"plan,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

// QuotaUsage tracks how much of a feature quota a user has consumed.
type QuotaUsage struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	SubscriptionID uuid.UUID `json:"subscription_id"`
	FeatureKey     string    `json:"feature_key"`
	Used           int64     `json:"used"`
	Limit          int64     `json:"limit"` // -1 for unlimited
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Payment represents a payment transaction record.
type Payment struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	SubscriptionID uuid.UUID `json:"subscription_id"`
	Amount         int       `json:"amount"` // cents
	Currency       string    `json:"currency"`
	Status         string    `json:"status"` // "pending", "succeeded", "failed"
	PaymentMethod  string    `json:"payment_method"`
	ExternalID     string    `json:"external_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
