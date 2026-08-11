package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
)

type FarmLifecycleHandler struct {
	svc *service.FarmLifecycleService
}

func NewFarmLifecycleHandler(svc *service.FarmLifecycleService) *FarmLifecycleHandler {
	return &FarmLifecycleHandler{svc: svc}
}

func (h *FarmLifecycleHandler) actor(c *gin.Context) service.Actor {
	claims := c.MustGet("claims").(*service.Claims)
	return service.Actor{ID: claims.UserID, Email: claims.Email}
}

func farmIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		handleErr(c, domain.ErrInvalidFarmID)
		return 0, false
	}
	return uint(id), true
}

type statusChangeBody struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

// POST /api/farms/:id/status — request a status change
func (h *FarmLifecycleHandler) ChangeStatus(c *gin.Context) {
	id, ok := farmIDParam(c)
	if !ok {
		return
	}
	var body statusChangeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		handleErr(c, domain.ErrInvalidFarmStatusReq)
		return
	}
	req, err := h.svc.RequestStatusChange(c.Request.Context(), id, body.Status, body.Reason, h.actor(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	if req != nil {
		c.JSON(http.StatusAccepted, gin.H{"data": req, "message": "approval_required"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "status_changed"})
}

// GET /api/farms/:id/events
func (h *FarmLifecycleHandler) ListEvents(c *gin.Context) {
	id, ok := farmIDParam(c)
	if !ok {
		return
	}
	events, err := h.svc.ListEvents(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": events})
}

// POST /api/farms/:id/events — add a manual event
func (h *FarmLifecycleHandler) AddEvent(c *gin.Context) {
	id, ok := farmIDParam(c)
	if !ok {
		return
	}
	var req domain.CreateFarmEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFarmEventReq)
		return
	}
	event, err := h.svc.AddEvent(c.Request.Context(), id, req, h.actor(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": event})
}

// GET /api/farms/:id/snapshots
func (h *FarmLifecycleHandler) ListSnapshots(c *gin.Context) {
	id, ok := farmIDParam(c)
	if !ok {
		return
	}
	snaps, err := h.svc.ListSnapshots(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": snaps})
}

// GET /api/farms/:id/approvals — approval history for a farm
func (h *FarmLifecycleHandler) ListFarmApprovals(c *gin.Context) {
	id, ok := farmIDParam(c)
	if !ok {
		return
	}
	reqs, err := h.svc.ListFarmApprovals(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": reqs})
}

// GET /api/approvals?status=pending — approval queue
func (h *FarmLifecycleHandler) ListApprovals(c *gin.Context) {
	status := c.Query("status")
	rows, meta, err := h.svc.ListApprovalsPaginated(c.Request.Context(), status, parsePageQuery(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": meta})
}

// POST /api/approvals/:id/review — approve/reject/return
func (h *FarmLifecycleHandler) ReviewApproval(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		handleErr(c, domain.ErrInvalidApprovalID)
		return
	}
	var body domain.ReviewApprovalRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		handleErr(c, domain.ErrInvalidApprovalRequest)
		return
	}
	req, err := h.svc.ReviewApproval(c.Request.Context(), uint(id), body.Action, body.Note, h.actor(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": req})
}
