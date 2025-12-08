package middleware

import (
	"battle-service/internal/clients"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GinAuth(gw clients.GatewayClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := gw.GetUserIDFromSession(c.Request)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Set("user_id", userID.String())
		c.Next()
	}
}
