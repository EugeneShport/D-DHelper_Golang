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

// Health godoc
// @Summary Проверка живости сервиса
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// GetAllMonsters godoc
// @Summary Получение всех монстров пользователя
// @Tags monsters
// @Produce json
// @Security SessionAuth
// @Success 200 {array} map[string]interface{}
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monsters [get]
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

// GetMonster godoc
// @Summary Получение монстра по ID
// @Tags monsters
// @Produce json
// @Param id path string true "ID монстра"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /monsters/{id} [get]
func (h *Handler) GetMonster(c *gin.Context) {
	id := c.Param("id")
	m, err := h.Service.GetMonster(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Monster not found"})
		return
	}
	c.JSON(http.StatusOK, m)
}

// CreateMonster godoc
// @Summary Создание нового монстра
// @Tags monsters
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param monster body dto.MonsterCreateDTO true "Данные монстра"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monsters [post]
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

// UpdateMonster godoc
// @Summary Обновление монстра
// @Tags monsters
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param id path string true "ID монстра"
// @Param monster body dto.MonsterUpdateDTO true "Данные для обновления"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /monsters/{id} [patch]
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

// DeleteMonster godoc
// @Summary Удаление монстра
// @Tags monsters
// @Produce json
// @Security SessionAuth
// @Param id path string true "ID монстра"
// @Success 204
// @Failure 500 {object} map[string]string
// @Router /monsters/{id} [delete]
func (h *Handler) DeleteMonster(c *gin.Context) {
	id := c.Param("id")
	if err := h.Service.DeleteMonster(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Service error"})
		return
	}
	c.Status(http.StatusNoContent)
}
