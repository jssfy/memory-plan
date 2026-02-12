package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
	"github.com/memoryplan/backend/internal/repository"
)

type PlanService struct {
	planRepo *repository.PlanRepository
}

func NewPlanService(planRepo *repository.PlanRepository) *PlanService {
	return &PlanService{planRepo: planRepo}
}

func (s *PlanService) ListPlans() ([]model.Plan, error) {
	return s.planRepo.List()
}

func (s *PlanService) GetPlan(id uuid.UUID) (*model.Plan, error) {
	plan, err := s.planRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, errors.New("plan not found")
	}
	return plan, nil
}

func (s *PlanService) GetPlanBySlug(slug string) (*model.Plan, error) {
	plan, err := s.planRepo.GetBySlug(slug)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, errors.New("plan not found")
	}
	return plan, nil
}

func (s *PlanService) CreatePlan(req model.CreatePlanRequest) (*model.Plan, error) {
	existing, _ := s.planRepo.GetBySlug(req.Slug)
	if existing != nil {
		return nil, errors.New("plan slug already exists")
	}

	plan := &model.Plan{
		Name:         req.Name,
		Slug:         req.Slug,
		Description:  req.Description,
		PriceMonthly: req.PriceMonthly,
		PriceYearly:  req.PriceYearly,
		IsCustom:     req.IsCustom,
		SortOrder:    req.SortOrder,
		IsActive:     true,
	}

	if err := s.planRepo.Create(plan); err != nil {
		return nil, err
	}

	if len(req.Features) > 0 {
		features := make([]model.PlanFeature, len(req.Features))
		for i, f := range req.Features {
			features[i] = model.PlanFeature{
				PlanID:    plan.ID,
				Name:      f.Name,
				Key:       f.Key,
				Value:     f.Value,
				ValueType: f.ValueType,
				SortOrder: f.SortOrder,
			}
		}
		if err := s.planRepo.ReplaceFeatures(plan.ID, features); err != nil {
			return nil, err
		}
	}

	return s.planRepo.GetByID(plan.ID)
}

func (s *PlanService) UpdatePlan(id uuid.UUID, req model.UpdatePlanRequest) (*model.Plan, error) {
	plan, err := s.planRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, errors.New("plan not found")
	}

	if req.Name != nil {
		plan.Name = *req.Name
	}
	if req.Description != nil {
		plan.Description = *req.Description
	}
	if req.PriceMonthly != nil {
		plan.PriceMonthly = *req.PriceMonthly
	}
	if req.PriceYearly != nil {
		plan.PriceYearly = *req.PriceYearly
	}
	if req.IsCustom != nil {
		plan.IsCustom = *req.IsCustom
	}
	if req.SortOrder != nil {
		plan.SortOrder = *req.SortOrder
	}
	if req.IsActive != nil {
		plan.IsActive = *req.IsActive
	}

	if err := s.planRepo.Update(plan); err != nil {
		return nil, err
	}

	if len(req.Features) > 0 {
		features := make([]model.PlanFeature, len(req.Features))
		for i, f := range req.Features {
			features[i] = model.PlanFeature{
				PlanID:    plan.ID,
				Name:      f.Name,
				Key:       f.Key,
				Value:     f.Value,
				ValueType: f.ValueType,
				SortOrder: f.SortOrder,
			}
		}
		if err := s.planRepo.ReplaceFeatures(plan.ID, features); err != nil {
			return nil, err
		}
	}

	return s.planRepo.GetByID(id)
}

func (s *PlanService) DeletePlan(id uuid.UUID) error {
	plan, err := s.planRepo.GetByID(id)
	if err != nil {
		return err
	}
	if plan == nil {
		return errors.New("plan not found")
	}
	return s.planRepo.Delete(id)
}
