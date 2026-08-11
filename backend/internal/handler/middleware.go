package handler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/sta-traceability/backend/internal/domain"
	"github.com/sta-traceability/backend/internal/service"
)

func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := c.Cookie("access_token")
		if err != nil || tokenStr == "" {
			fmt.Printf("[DEBUG] No access_token cookie | path: %s | cookies: %v\n", c.Request.URL.Path, c.Request.Header.Get("Cookie"))
			respondError(c, domain.ErrTokenMissing)
			c.Abort()
			return
		}

		claims, err := authService.ValidateToken(tokenStr)
		if err != nil {
			fmt.Printf("[DEBUG] Token invalid | path: %s | error: %v\n", c.Request.URL.Path, err)
			respondError(c, domain.ErrTokenInvalid)
			c.Abort()
			return
		}

		if err := authService.ValidateSession(c.Request.Context(), claims, c.ClientIP()); err != nil {
			respondAppError(c, err)
			c.Abort()
			return
		}

		c.Set("claims", claims)
		c.Next()
	}
}

// RequirePermission checks if user has the required module:action permission.
func RequirePermission(module, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := mustGetClaims(c)
		if !domain.HasPermission(claims.Permissions, module, action) {
			respondError(c, domain.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
