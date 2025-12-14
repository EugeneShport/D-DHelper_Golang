package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	raw := c.GetHeader("X-User-Id")
	if raw == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user id missing in context"})
		return uuid.Nil, false
	}
	uid, err := uuid.Parse(raw)
	if err != nil {
		RespondError(c, http.StatusUnauthorized, err)
		return uuid.Nil, false
	}
	return uid, true
}

func RespondError(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"error": err.Error()})
}

func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}
