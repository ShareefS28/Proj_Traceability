package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
)

type RoleHandler struct {
	roleRepo domain.RoleRepository
	permRepo domain.PermissionRepository
}

func NewRoleHandler(roleRepo domain.RoleRepository, permRepo domain.PermissionRepository) *RoleHandler {
	return &RoleHandler{roleRepo: roleRepo, permRepo: permRepo}
}

func (h *RoleHandler) ListRoles(c *gin.Context) {
	roles, err := h.roleRepo.List(c.Request.Context())
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, roles)
}

func (h *RoleHandler) ListPermissions(c *gin.Context) {
	perms, err := h.permRepo.List(c.Request.Context())
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, perms)
}

func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req domain.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}

	existing, _ := h.roleRepo.FindByName(c.Request.Context(), req.Name)
	if existing != nil {
		respondError(c, domain.ErrRoleAlreadyExists)
		return
	}

	role := &domain.Role{Name: req.Name, Description: req.Description}
	if err := h.roleRepo.Create(c.Request.Context(), role); err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, role)
}

func (h *RoleHandler) UpdateRolePermissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}

	var req domain.UpdateRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}

	if err := h.roleRepo.SetPermissions(c.Request.Context(), uint(id), req.PermissionIDs); err != nil {
		respondAppError(c, err)
		return
	}

	role, _ := h.roleRepo.FindByID(c.Request.Context(), uint(id))
	respondSuccess(c, http.StatusOK, role)
}

func (h *RoleHandler) DeleteRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}

	if err := h.roleRepo.Delete(c.Request.Context(), uint(id)); err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, gin.H{"message": "deleted"})
}
