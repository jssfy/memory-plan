package service

import (
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
	"github.com/memoryplan/backend/internal/repository"
)

type SubscriptionService struct {
	subRepo     *repository.SubscriptionRepository
	planRepo    *repository.PlanRepository
	quotaRepo   *repository.QuotaRepository
	paymentRepo *repository.PaymentRepository
}

func NewSubscriptionService(
	subRepo *repository.SubscriptionRepository,
	planRepo *repository.PlanRepository,
	quotaRepo *repository.QuotaRepository,
	paymentRepo *repository.PaymentRepository,
) *SubscriptionService {
	return &SubscriptionService{
		subRepo:     subRepo,
		planRepo:    planRepo,
		quotaRepo:   quotaRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *SubscriptionService) Subscribe(userID uuid.UUID, req model.SubscribeRequest) (*model.Subscription, error) {
	planID, err := uuid.Parse(req.PlanID)
	if err != nil {
		return nil, errors.New("invalid plan ID")
	}

	plan, err := s.planRepo.GetByID(planID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, errors.New("plan not found")
	}
	if plan.IsCustom {
		return nil, errors.New("enterprise plans require contacting sales")
	}

	// Cancel existing active subscription
	existing, _ := s.subRepo.GetActiveByUserID(userID)
	if existing != nil {
		if err := s.subRepo.Cancel(existing.ID); err != nil {
			return nil, err
		}
	}

	now := time.Now()
	var periodEnd time.Time
	if req.BillingCycle == "yearly" {
		periodEnd = now.AddDate(1, 0, 0)
	} else {
		periodEnd = now.AddDate(0, 1, 0)
	}

	sub := &model.Subscription{
		UserID:             userID,
		PlanID:             planID,
		Status:             model.SubscriptionActive,
		BillingCycle:       req.BillingCycle,
		CurrentPeriodStart: now,
		CurrentPeriodEnd:   periodEnd,
	}

	if err := s.subRepo.Create(sub); err != nil {
		return nil, err
	}

	// Create payment record for paid plans
	amount := plan.PriceMonthly
	if req.BillingCycle == "yearly" {
		amount = plan.PriceYearly
	}
	if amount > 0 {
		payment := &model.Payment{
			UserID:         userID,
			SubscriptionID: sub.ID,
			Amount:         amount,
			Currency:       "USD",
			Status:         "pending",
			PaymentMethod:  "card",
			ExternalID:     "sim_" + uuid.New().String(),
		}
		if err := s.paymentRepo.Create(payment); err != nil {
			return nil, err
		}
	}

	// Initialize quota usage records
	s.initQuotaUsage(userID, sub.ID, plan.Features, now, periodEnd)

	return s.subRepo.GetByID(sub.ID)
}

func (s *SubscriptionService) GetCurrentSubscription(userID uuid.UUID) (*model.Subscription, error) {
	sub, err := s.subRepo.GetActiveByUserID(userID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errors.New("no active subscription")
	}
	return sub, nil
}

func (s *SubscriptionService) CancelSubscription(userID uuid.UUID) error {
	sub, err := s.subRepo.GetActiveByUserID(userID)
	if err != nil {
		return err
	}
	if sub == nil {
		return errors.New("no active subscription")
	}
	return s.subRepo.Cancel(sub.ID)
}

func (s *SubscriptionService) ListSubscriptions(userID uuid.UUID) ([]model.Subscription, error) {
	return s.subRepo.ListByUserID(userID)
}

func (s *SubscriptionService) RecordUsage(userID uuid.UUID, req model.RecordUsageRequest) (*model.QuotaUsage, error) {
	sub, err := s.subRepo.GetActiveByUserID(userID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errors.New("no active subscription")
	}

	plan, err := s.planRepo.GetByID(sub.PlanID)
	if err != nil {
		return nil, err
	}

	var featureLimit int64 = -1
	for _, f := range plan.Features {
		if f.Key == req.FeatureKey && f.ValueType == "number" {
			val, _ := strconv.ParseInt(f.Value, 10, 64)
			featureLimit = val
			break
		}
	}

	quota, err := s.quotaRepo.GetOrCreate(userID, sub.ID, req.FeatureKey, featureLimit, sub.CurrentPeriodStart, sub.CurrentPeriodEnd)
	if err != nil {
		return nil, err
	}

	// Check if quota would be exceeded (limit -1 means unlimited)
	if quota.Limit >= 0 && quota.Used+req.Delta > quota.Limit {
		return nil, errors.New("quota exceeded")
	}

	if err := s.quotaRepo.IncrementUsage(quota.ID, req.Delta); err != nil {
		return nil, err
	}

	quota.Used += req.Delta
	return quota, nil
}

func (s *SubscriptionService) GetQuotaUsage(userID uuid.UUID) ([]model.QuotaUsage, error) {
	return s.quotaRepo.ListByUser(userID)
}

func (s *SubscriptionService) HandlePaymentWebhook(payload model.WebhookPayload) error {
	payment, err := s.paymentRepo.GetByExternalID(payload.ExternalID)
	if err != nil {
		return err
	}

	switch payload.EventType {
	case "payment.succeeded":
		if payment != nil {
			return s.paymentRepo.UpdateStatus(payment.ID, "succeeded")
		}
		// Create new payment record
		userID, _ := uuid.Parse(payload.UserID)
		sub, _ := s.subRepo.GetActiveByUserID(userID)
		if sub == nil {
			return errors.New("no active subscription for user")
		}
		p := &model.Payment{
			UserID:         userID,
			SubscriptionID: sub.ID,
			Amount:         payload.Amount,
			Currency:       payload.Currency,
			Status:         "succeeded",
			PaymentMethod:  "webhook",
			ExternalID:     payload.ExternalID,
		}
		return s.paymentRepo.Create(p)

	case "payment.failed":
		if payment != nil {
			if err := s.paymentRepo.UpdateStatus(payment.ID, "failed"); err != nil {
				return err
			}
			return s.subRepo.UpdateStatus(payment.SubscriptionID, model.SubscriptionPastDue)
		}
		return errors.New("payment not found")

	default:
		return errors.New("unknown event type")
	}
}

func (s *SubscriptionService) initQuotaUsage(userID, subID uuid.UUID, features []model.PlanFeature, start, end time.Time) {
	for _, f := range features {
		if f.ValueType != "number" {
			continue
		}
		limit, _ := strconv.ParseInt(f.Value, 10, 64)
		s.quotaRepo.GetOrCreate(userID, subID, f.Key, limit, start, end)
	}
}
