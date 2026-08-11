package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
)

type MasterDataHandler struct {
	svc          *service.MasterDataService
	eventRepo    domain.FarmEventRepository
	approvalRepo domain.ApprovalRequestRepository
}

func NewMasterDataHandler(svc *service.MasterDataService, eventRepo domain.FarmEventRepository, approvalRepo domain.ApprovalRequestRepository) *MasterDataHandler {
	return &MasterDataHandler{svc: svc, eventRepo: eventRepo, approvalRepo: approvalRepo}
}

func (h *MasterDataHandler) userFromCtx(c *gin.Context) (uint, string) {
	claims := c.MustGet("claims").(*service.Claims)
	return claims.UserID, claims.Email
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		handleErr(c, domain.ErrInvalidID)
		return 0, false
	}
	return uint(id), true
}

func parsePageQuery(c *gin.Context) domain.PageQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	return domain.PageQuery{Page: page, PerPage: perPage}
}

func handleErr(c *gin.Context, err error) {
	if appErr, ok := err.(*domain.AppError); ok {
		c.JSON(appErr.HTTPStatus, gin.H{"error": appErr})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInternal})
}

// --- Farmers ---

func (h *MasterDataHandler) ListFarmers(c *gin.Context) {
	rows, meta, err := h.svc.ListFarmersPaginated(c.Request.Context(), parsePageQuery(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": meta})
}

func (h *MasterDataHandler) GetFarmer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	farmer, err := h.svc.GetFarmer(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farmer})
}

func (h *MasterDataHandler) CreateFarmer(c *gin.Context) {
	var req domain.CreateFarmerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFarmerRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	farmer, err := h.svc.CreateFarmer(c.Request.Context(), req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": farmer})
}

func (h *MasterDataHandler) UpdateFarmer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req domain.UpdateFarmerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFarmerRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	farmer, err := h.svc.UpdateFarmer(c.Request.Context(), id, req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farmer})
}

func (h *MasterDataHandler) DeleteFarmer(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID, email := h.userFromCtx(c)
	if err := h.svc.DeleteFarmer(c.Request.Context(), id, userID, email); err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "deleted"})
}

// --- Farms ---

func (h *MasterDataHandler) ListFarms(c *gin.Context) {
	rows, meta, err := h.svc.ListFarmsPaginated(c.Request.Context(), parsePageQuery(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": meta})
}

func (h *MasterDataHandler) GetFarm(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	farm, err := h.svc.GetFarm(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farm})
}

func (h *MasterDataHandler) CreateFarm(c *gin.Context) {
	var req domain.CreateFarmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFarmRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	farm, err := h.svc.CreateFarm(c.Request.Context(), req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": farm})
}

func (h *MasterDataHandler) UpdateFarm(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req domain.UpdateFarmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFarmRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	farm, err := h.svc.UpdateFarm(c.Request.Context(), id, req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": farm})
}

func (h *MasterDataHandler) DeleteFarm(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID, email := h.userFromCtx(c)
	if err := h.svc.DeleteFarm(c.Request.Context(), id, userID, email); err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "deleted"})
}

// --- Vendors ---

func (h *MasterDataHandler) ListVendors(c *gin.Context) {
	rows, meta, err := h.svc.ListVendorsPaginated(c.Request.Context(), parsePageQuery(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": meta})
}

func (h *MasterDataHandler) GetVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	vendor, err := h.svc.GetVendor(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vendor})
}

func (h *MasterDataHandler) CreateVendor(c *gin.Context) {
	var req domain.CreateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidVendorRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	vendor, err := h.svc.CreateVendor(c.Request.Context(), req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": vendor})
}

func (h *MasterDataHandler) UpdateVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req domain.UpdateVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidVendorRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	vendor, err := h.svc.UpdateVendor(c.Request.Context(), id, req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": vendor})
}

func (h *MasterDataHandler) DeleteVendor(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID, email := h.userFromCtx(c)
	if err := h.svc.DeleteVendor(c.Request.Context(), id, userID, email); err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "deleted"})
}

// --- Factories ---

func (h *MasterDataHandler) ListFactories(c *gin.Context) {
	rows, meta, err := h.svc.ListFactoriesPaginated(c.Request.Context(), parsePageQuery(c))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "meta": meta})
}

func (h *MasterDataHandler) GetFactory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	factory, err := h.svc.GetFactory(c.Request.Context(), id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": factory})
}

func (h *MasterDataHandler) CreateFactory(c *gin.Context) {
	var req domain.CreateFactoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFactoryRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	factory, err := h.svc.CreateFactory(c.Request.Context(), req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": factory})
}

func (h *MasterDataHandler) UpdateFactory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req domain.UpdateFactoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleErr(c, domain.ErrInvalidFactoryRequest)
		return
	}
	userID, email := h.userFromCtx(c)
	factory, err := h.svc.UpdateFactory(c.Request.Context(), id, req, userID, email)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": factory})
}

func (h *MasterDataHandler) DeleteFactory(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	userID, email := h.userFromCtx(c)
	if err := h.svc.DeleteFactory(c.Request.Context(), id, userID, email); err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": "deleted"})
}

// --- Audit Trail ---

func (h *MasterDataHandler) GetAuditTrail(c *gin.Context) {
	tableName := c.Query("table")
	recordID, _ := strconv.ParseUint(c.Query("record_id"), 10, 64)
	if tableName == "" || recordID == 0 {
		handleErr(c, domain.ErrMissingQueryParam)
		return
	}
	entries, err := h.svc.GetAuditTrail(c.Request.Context(), tableName, uint(recordID))
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": entries})
}


// --- Dashboard ---

func (h *MasterDataHandler) GetDashboardStats(c *gin.Context) {
	stats, err := h.svc.GetDashboardStats(c.Request.Context(), h.eventRepo, h.approvalRepo)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}
