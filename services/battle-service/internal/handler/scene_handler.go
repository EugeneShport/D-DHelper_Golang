package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"context"
	"github.com/gin-gonic/gin"
	"net/http"

	"github.com/google/uuid"
)

type SceneHandler struct {
	BattleService *service.BattleService
	gateway       clients.GatewayClient
}

func NewSceneHandler(battleService *service.BattleService, gateway clients.GatewayClient) *SceneHandler {
	return &SceneHandler{
		BattleService: battleService,
		gateway:       gateway,
	}
}

func (h *SceneHandler) GetScenes(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	scenes, err := h.BattleService.GetAllScenes(context.Background(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusOK, scenes)
}

func (h *SceneHandler) GetScene(c *gin.Context) {
	sceneID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scene ID"})
		return
	}
	scene, err := h.BattleService.GetScene(context.Background(), sceneID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Scene not found"})
		return
	}
	c.JSON(http.StatusOK, scene)
}

func (h *SceneHandler) CreateScene(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	var req dto.SceneCreateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	scene, err := h.BattleService.CreateScene(context.Background(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusCreated, scene)
}

func (h *SceneHandler) UpdateScene(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	sceneID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scene ID"})
		return
	}
	var req dto.SceneUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if err := h.BattleService.UpdateScene(context.Background(), sceneID, &req, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Scene updated"})
}

func (h *SceneHandler) DeleteScene(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	sceneID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid scene ID"})
		return
	}
	if err := h.BattleService.DeleteScene(context.Background(), sceneID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.Status(http.StatusNoContent)
}
