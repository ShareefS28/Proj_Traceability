package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
)

// GeographyHandler serves the cascading address picker: Country → Province →
// District → Subdistrict. All endpoints are GET-only and require authentication
// but no specific permission (this is reference data).
type GeographyHandler struct {
	svc *service.GeographyService
}

func NewGeographyHandler(svc *service.GeographyService) *GeographyHandler {
	return &GeographyHandler{svc: svc}
}

func parseUintQuery(c *gin.Context, key string) (uint, bool) {
	raw := c.Query(key)
	if raw == "" {
		handleErr(c, domain.ErrMissingQueryParam)
		return 0, false
	}
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		handleErr(c, domain.ErrInvalidID)
		return 0, false
	}
	return uint(n), true
}

// GET /api/countries — list all seeded countries. Small response (Thailand only
// today), no pagination.
func (h *GeographyHandler) ListCountries(c *gin.Context) {
	rows, err := h.svc.ListCountries(c.Request.Context())
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// GET /api/provinces?country_id=1
func (h *GeographyHandler) ListProvinces(c *gin.Context) {
	countryID, ok := parseUintQuery(c, "country_id")
	if !ok {
		return
	}
	rows, err := h.svc.ListProvinces(c.Request.Context(), countryID)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// GET /api/districts?province_id=10
func (h *GeographyHandler) ListDistricts(c *gin.Context) {
	provinceID, ok := parseUintQuery(c, "province_id")
	if !ok {
		return
	}
	rows, err := h.svc.ListDistricts(c.Request.Context(), provinceID)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

// GET /api/subdistricts?district_id=1004 — response includes postal_code so
// the frontend can display it automatically after subdistrict selection.
func (h *GeographyHandler) ListSubdistricts(c *gin.Context) {
	districtID, ok := parseUintQuery(c, "district_id")
	if !ok {
		return
	}
	rows, err := h.svc.ListSubdistricts(c.Request.Context(), districtID)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}
