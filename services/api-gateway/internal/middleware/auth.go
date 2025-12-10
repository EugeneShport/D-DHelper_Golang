package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"

	"api-gateway/internal/service"
)

func GinAuth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authService.GetUserFromRequest(c.Request.Context(), c.Request)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("user_id", userID)

		c.Request.Header.Set("X-User-ID", userID)

		c.Next()
	}
}
