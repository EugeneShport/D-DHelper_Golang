package middleware

import (
	"github.com/gin-gonic/gin"
)

func GinLogger() gin.HandlerFunc {
	return gin.Logger()
}
