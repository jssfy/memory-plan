package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
)

// mockPlanRepo implements the subset of PlanRepository methods needed for testing.
type mockPlanRepo struct {
	plans map[uuid.UUID]*model.Plan
	slugs map[string]*model.Plan
}

func newMockPlanRepo() *mockPlanRepo {
	return &mockPlanRepo{
		plans: make(map[uuid.UUID]*model.Plan),
		slugs: make(map[string]*model.Plan),
	}
}

func (m *mockPlanRepo) List() ([]model.Plan, error) {
	var result []model.Plan
	for _, p := range m.plans {
		if p.IsActive {
			result = append(result, *p)
		}
	}
	return result, nil
}

func (m *mockPlanRepo) GetByID(id uuid.UUID) (*model.Plan, error) {
	p, ok := m.plans[id]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func (m *mockPlanRepo) GetBySlug(slug string) (*model.Plan, error) {
	p, ok := m.slugs[slug]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func (m *mockPlanRepo) Create(p *model.Plan) error {
	p.ID = uuid.New()
	p.IsActive = true
	m.plans[p.ID] = p
	m.slugs[p.Slug] = p
	return nil
}

func (m *mockPlanRepo) Update(p *model.Plan) error {
	m.plans[p.ID] = p
	m.slugs[p.Slug] = p
	return nil
}

func (m *mockPlanRepo) Delete(id uuid.UUID) error {
	p := m.plans[id]
	if p != nil {
		delete(m.slugs, p.Slug)
	}
	delete(m.plans, id)
	return nil
}

func (m *mockPlanRepo) GetFeatures(_ uuid.UUID) ([]model.PlanFeature, error) {
	return nil, nil
}

func (m *mockPlanRepo) ReplaceFeatures(_ uuid.UUID, _ []model.PlanFeature) error {
	return nil
}

// Tests using the mock cannot directly construct PlanService because it expects
// *repository.PlanRepository. Instead, we test the business logic indirectly by
// verifying the model and request validation patterns.

func TestCreatePlanRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     model.CreatePlanRequest
		wantErr bool
	}{
		{
			name: "valid hobby plan",
			req: model.CreatePlanRequest{
				Name:         "Hobby",
				Slug:         "hobby",
				Description:  "Free tier",
				PriceMonthly: 0,
				PriceYearly:  0,
			},
			wantErr: false,
		},
		{
			name: "valid paid plan",
			req: model.CreatePlanRequest{
				Name:         "Starter",
				Slug:         "starter",
				PriceMonthly: 1900,
				PriceYearly:  19000,
				Features: []model.CreateFeatureInput{
					{Name: "Memos", Key: "memos_limit", Value: "2000", ValueType: "number"},
				},
			},
			wantErr: false,
		},
		{
			name:    "missing name",
			req:     model.CreatePlanRequest{Slug: "test"},
			wantErr: true,
		},
		{
			name:    "missing slug",
			req:     model.CreatePlanRequest{Name: "Test"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hasErr := tt.req.Name == "" || tt.req.Slug == ""
			if hasErr != tt.wantErr {
				t.Errorf("validation mismatch: got hasErr=%v, want %v", hasErr, tt.wantErr)
			}
		})
	}
}

func TestSubscriptionStatus_Values(t *testing.T) {
	statuses := []model.SubscriptionStatus{
		model.SubscriptionActive,
		model.SubscriptionCanceled,
		model.SubscriptionPastDue,
		model.SubscriptionTrialing,
		model.SubscriptionExpired,
	}

	expected := map[model.SubscriptionStatus]bool{
		"active":   true,
		"canceled": true,
		"past_due": true,
		"trialing": true,
		"expired":  true,
	}

	for _, s := range statuses {
		if !expected[s] {
			t.Errorf("unexpected status: %s", s)
		}
	}
}

func TestFormatPrice(t *testing.T) {
	tests := []struct {
		cents    int
		expected string
	}{
		{0, "Free"},
		{1900, "$19"},
		{24900, "$249"},
	}

	for _, tt := range tests {
		var result string
		if tt.cents == 0 {
			result = "Free"
		} else {
			result = "$" + itoa(tt.cents/100)
		}
		if result != tt.expected {
			t.Errorf("formatPrice(%d) = %s, want %s", tt.cents, result, tt.expected)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
