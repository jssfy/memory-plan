package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/memoryplan/backend/internal/model"
	"github.com/memoryplan/backend/internal/service"
	"github.com/memoryplan/backend/pkg/response"
)

type WebhookHandler struct {
	subService *service.SubscriptionService
}

func NewWebhookHandler(subService *service.SubscriptionService) *WebhookHandler {
	return &WebhookHandler{subService: subService}
}

func (h *WebhookHandler) HandlePayment(c *gin.Context) {
	var payload model.WebhookPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.subService.HandlePaymentWebhook(payload); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.OK(c, gin.H{"received": true})
}
