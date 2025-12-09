//go:generate mockgen -destination=mocks/mock_service.go -package=mocks sheet-service/internal/service SheetService)
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
	"sheet-service/internal/dto"
	"sheet-service/internal/service"
)

type Handler struct {
	Service service.SheetServiceInterface
}

func NewHandler(s service.SheetServiceInterface) *Handler {
	return &Handler{Service: s}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func (h *Handler) GetAllMonsters(c *gin.Context) {
	rawUserID, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userIDStr, ok := rawUserID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id format"})
		return
	}

	monsters, err := h.Service.GetAllMonsters(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch monsters"})
		return
	}
	c.JSON(http.StatusOK, monsters)
}

func (h *Handler) GetMonster(c *gin.Context) {
	id := c.Param("id")
	m, err := h.Service.GetMonster(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monster not found"})
		return
	}
	c.JSON(http.StatusOK, m)
}

func (h *Handler) CreateMonster(c *gin.Context) {
	var req dto.MonsterCreateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	monster, err := h.Service.CreateMonster(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Service error"})
		return
	}

	c.JSON(http.StatusCreated, monster)
}

func (h *Handler) UpdateMonster(c *gin.Context) {
	id := c.Param("id")
	var req dto.MonsterUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	update := req.ToMap()
	monster, err := h.Service.UpdateMonster(c.Request.Context(), id, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Service error"})
		return
	}

	c.JSON(http.StatusOK, monster)
}

func (h *Handler) DeleteMonster(c *gin.Context) {
	id := c.Param("id")
	if err := h.Service.DeleteMonster(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Service error"})
		return
	}
	c.Status(http.StatusNoContent)
}
