package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/memoryplan/backend/internal/model"
	"github.com/memoryplan/backend/internal/service"
	"github.com/memoryplan/backend/pkg/response"
)

type PlanHandler struct {
	planService *service.PlanService
}

func NewPlanHandler(planService *service.PlanService) *PlanHandler {
	return &PlanHandler{planService: planService}
}

func (h *PlanHandler) ListPlans(c *gin.Context) {
	plans, err := h.planService.ListPlans()
	if err != nil {
		response.InternalError(c, "failed to list plans")
		return
	}
	response.OK(c, plans)
}

func (h *PlanHandler) GetPlan(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		// try slug
		plan, err := h.planService.GetPlanBySlug(idStr)
		if err != nil {
			response.NotFound(c, err.Error())
			return
		}
		response.OK(c, plan)
		return
	}

	plan, err := h.planService.GetPlan(id)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, plan)
}

func (h *PlanHandler) CreatePlan(c *gin.Context) {
	var req model.CreatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	plan, err := h.planService.CreatePlan(req)
	if err != nil {
		response.Conflict(c, err.Error())
		return
	}
	response.Created(c, plan)
}

func (h *PlanHandler) UpdatePlan(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid plan ID")
		return
	}

	var req model.UpdatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	plan, err := h.planService.UpdatePlan(id, req)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, plan)
}

func (h *PlanHandler) DeletePlan(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid plan ID")
		return
	}

	if err := h.planService.DeletePlan(id); err != nil {
		response.NotFound(c, err.Error())
		return
	}
	response.OK(c, gin.H{"deleted": true})
}
