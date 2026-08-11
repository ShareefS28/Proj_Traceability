package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	secureCookie bool
}

func NewAuthHandler(authService *service.AuthService, secureCookie bool) *AuthHandler {
	return &AuthHandler{authService: authService, secureCookie: secureCookie}
}

func (h *AuthHandler) setAccessTokenCookie(c *gin.Context, token string) {
	maxAge := int(domain.AccessTokenExpiry.Seconds())
	value := fmt.Sprintf("access_token=%s; Path=/; Max-Age=%d; HttpOnly; SameSite=Lax", token, maxAge)
	if h.secureCookie {
		value += "; Secure"
	}
	c.Writer.Header().Add("Set-Cookie", value)
}

func (h *AuthHandler) setRefreshTokenCookie(c *gin.Context, token string) {
	maxAge := int(domain.RefreshTokenExpiry.Seconds())
	value := fmt.Sprintf("refresh_token=%s; Path=/; Max-Age=%d; HttpOnly; SameSite=Lax", token, maxAge)
	if h.secureCookie {
		value += "; Secure"
	}
	c.Writer.Header().Add("Set-Cookie", value)
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	c.Writer.Header().Add("Set-Cookie", "access_token=; Path=/; Max-Age=-1; HttpOnly; SameSite=Lax")
	c.Writer.Header().Add("Set-Cookie", "refresh_token=; Path=/; Max-Age=-1; HttpOnly; SameSite=Lax")
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}

	input := service.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	}

	accessToken, refreshToken, user, err := h.authService.Login(c.Request.Context(), input)
	if err != nil {
		respondAppError(c, err)
		return
	}

	h.setAccessTokenCookie(c, accessToken)
	h.setRefreshTokenCookie(c, refreshToken)
	respondSuccess(c, http.StatusOK, gin.H{"user": user})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		respondError(c, domain.ErrTokenMissing)
		return
	}

	accessToken, err := h.authService.RefreshSession(c.Request.Context(), refreshToken)
	if err != nil {
		h.clearAuthCookies(c)
		respondAppError(c, err)
		return
	}

	h.setAccessTokenCookie(c, accessToken)
	respondSuccess(c, http.StatusOK, gin.H{"message": "refreshed"})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	claims := mustGetClaims(c)
	_ = h.authService.Logout(c.Request.Context(), claims.TokenID)
	h.clearAuthCookies(c)
	respondSuccess(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := mustGetClaims(c)
	user, err := h.authService.GetCurrentUser(c.Request.Context(), claims.Email)
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, user)
}

func (h *AuthHandler) CreateUser(c *gin.Context) {
	var req domain.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}
	user, err := h.authService.CreateUser(c.Request.Context(), req)
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, user)
}

func (h *AuthHandler) ListUsers(c *gin.Context) {
	users, err := h.authService.ListUsers(c.Request.Context())
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, users)
}

func (h *AuthHandler) DeleteUser(c *gin.Context) {
	email := c.Param("email")
	if err := h.authService.DeleteUser(c.Request.Context(), email); err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, gin.H{"message": "deleted"})
}

func (h *AuthHandler) UpdateUserRole(c *gin.Context) {
	email := c.Param("email")
	var req struct {
		RoleID uint `json:"role_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}
	user, err := h.authService.UpdateUserRole(c.Request.Context(), email, req.RoleID)
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, user)
}

// --- Session admin endpoints ---

func (h *AuthHandler) ListUserSessions(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}
	sessions, err := h.authService.ListUserSessions(c.Request.Context(), uint(userID))
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, sessions)
}

func (h *AuthHandler) RevokeAllSessions(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}
	if err := h.authService.RevokeAllSessions(c.Request.Context(), uint(userID)); err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, gin.H{"message": "all sessions revoked"})
}

func (h *AuthHandler) RevokeSession(c *gin.Context) {
	tokenID := c.Param("tokenId")
	if err := h.authService.RevokeSession(c.Request.Context(), tokenID); err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, gin.H{"message": "session revoked"})
}

func (h *AuthHandler) GetLoginHistory(c *gin.Context) {
	userID, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil {
		respondError(c, domain.ErrBadRequest)
		return
	}
	history, err := h.authService.GetLoginHistory(c.Request.Context(), uint(userID))
	if err != nil {
		respondAppError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, history)
}

// --- Response helpers ---

func respondSuccess(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{"data": data})
}

func respondError(c *gin.Context, appErr *domain.AppError) {
	c.JSON(appErr.HTTPStatus, gin.H{"error": gin.H{"code": appErr.Code, "message": appErr.Message}})
}

func respondAppError(c *gin.Context, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		respondError(c, appErr)
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": domain.ErrInternal})
}

func mustGetClaims(c *gin.Context) *service.Claims {
	return c.MustGet("claims").(*service.Claims)
}
