package middleware

import "github.com/gin-gonic/gin"

func UserIDFromHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-ID")
		if userID != "" {
			c.Set("user_id", userID)
		}

		c.Next()
	}
}
