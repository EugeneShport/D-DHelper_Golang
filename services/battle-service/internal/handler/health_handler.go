package handler

import (
	"context"
	"database/sql"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
)

type HealthHandler struct {
	DB  *sql.DB
	RDB *redis.Client
}

func NewHealthHandler(db *sql.DB, rdb *redis.Client) *HealthHandler {
	return &HealthHandler{
		DB:  db,
		RDB: rdb,
	}
}

// Health godoc
// @Summary Проверка состояния сервиса
// @Description Проверяет доступность Postgres и Redis
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string "Сервис работает"
// @Failure 500 {object} map[string]string "Один из сервисов недоступен"
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	if err := h.DB.Ping(); err != nil {
		log.Printf("Postgres unhealthy: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Postgres unhealthy"})
		return
	}

	if err := h.RDB.Ping(context.Background()).Err(); err != nil {
		log.Printf("Redis unhealthy: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis unhealthy"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
