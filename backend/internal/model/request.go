package model

// RegisterRequest is the payload for user registration.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required,min=1"`
}

// LoginRequest is the payload for user login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// CreatePlanRequest is the payload for creating a plan.
type CreatePlanRequest struct {
	Name         string               `json:"name" binding:"required"`
	Slug         string               `json:"slug" binding:"required"`
	Description  string               `json:"description"`
	PriceMonthly int                  `json:"price_monthly" binding:"gte=0"`
	PriceYearly  int                  `json:"price_yearly" binding:"gte=0"`
	IsCustom     bool                 `json:"is_custom"`
	SortOrder    int                  `json:"sort_order"`
	Features     []CreateFeatureInput `json:"features"`
}

// CreateFeatureInput is used within CreatePlanRequest.
type CreateFeatureInput struct {
	Name      string `json:"name" binding:"required"`
	Key       string `json:"key" binding:"required"`
	Value     string `json:"value" binding:"required"`
	ValueType string `json:"value_type" binding:"required,oneof=number boolean string"`
	SortOrder int    `json:"sort_order"`
}

// UpdatePlanRequest is the payload for updating a plan.
type UpdatePlanRequest struct {
	Name         *string              `json:"name"`
	Description  *string              `json:"description"`
	PriceMonthly *int                 `json:"price_monthly"`
	PriceYearly  *int                 `json:"price_yearly"`
	IsCustom     *bool                `json:"is_custom"`
	SortOrder    *int                 `json:"sort_order"`
	IsActive     *bool                `json:"is_active"`
	Features     []CreateFeatureInput `json:"features,omitempty"`
}

// SubscribeRequest is the payload for subscribing to a plan.
type SubscribeRequest struct {
	PlanID       string `json:"plan_id" binding:"required,uuid"`
	BillingCycle string `json:"billing_cycle" binding:"required,oneof=monthly yearly"`
}

// RecordUsageRequest is the payload for recording quota usage.
type RecordUsageRequest struct {
	FeatureKey string `json:"feature_key" binding:"required"`
	Delta      int64  `json:"delta" binding:"required,gt=0"`
}

// WebhookPayload represents an incoming payment webhook.
type WebhookPayload struct {
	EventType  string `json:"event_type" binding:"required"` // "payment.succeeded", "payment.failed"
	ExternalID string `json:"external_id" binding:"required"`
	Amount     int    `json:"amount"`
	Currency   string `json:"currency"`
	UserID     string `json:"user_id" binding:"required,uuid"`
	PlanID     string `json:"plan_id" binding:"required,uuid"`
}
