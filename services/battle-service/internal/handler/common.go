package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

func GetUserID(c *gin.Context) (uuid.UUID, bool) {
	uid := c.GetString("user_id")
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id missing in context"})
		return uuid.Nil, false
	}
	id, err := uuid.Parse(uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user_id"})
		return uuid.Nil, false
	}
	return id, true
}

func RespondError(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"error": err.Error()})
}

func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}
