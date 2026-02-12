package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
	"github.com/memoryplan/backend/internal/service"
	"github.com/memoryplan/backend/pkg/response"
)

type SubscriptionHandler struct {
	subService *service.SubscriptionService
}

func NewSubscriptionHandler(subService *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{subService: subService}
}

func (h *SubscriptionHandler) Subscribe(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req model.SubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	sub, err := h.subService.Subscribe(userID, req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Created(c, sub)
}

func (h *SubscriptionHandler) GetCurrent(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	sub, err := h.subService.GetCurrentSubscription(userID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, sub)
}

func (h *SubscriptionHandler) Cancel(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	if err := h.subService.CancelSubscription(userID); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"canceled": true})
}

func (h *SubscriptionHandler) ListHistory(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	subs, err := h.subService.ListSubscriptions(userID)
	if err != nil {
		response.InternalError(c, "failed to list subscriptions")
		return
	}
	response.OK(c, subs)
}

func (h *SubscriptionHandler) RecordUsage(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var req model.RecordUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	quota, err := h.subService.RecordUsage(userID, req)
	if err != nil {
		if err.Error() == "quota exceeded" {
			response.Forbidden(c, "quota exceeded for feature: "+req.FeatureKey)
			return
		}
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, quota)
}

func (h *SubscriptionHandler) GetQuotaUsage(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	quotas, err := h.subService.GetQuotaUsage(userID)
	if err != nil {
		response.InternalError(c, "failed to get quota usage")
		return
	}
	response.OK(c, quotas)
}
