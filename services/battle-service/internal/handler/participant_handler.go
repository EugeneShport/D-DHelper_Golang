package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type ParticipantHandler struct {
	BattleService *service.BattleService
	gateway       clients.GatewayClient
}

func NewParticipantHandler(battleService *service.BattleService, gateway clients.GatewayClient) *ParticipantHandler {
	return &ParticipantHandler{
		BattleService: battleService,
		gateway:       gateway,
	}
}

func (h *ParticipantHandler) GetParticipants(c *gin.Context) {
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

	participants, err := h.BattleService.GetParticipants(context.Background(), sceneID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found participant"})
		return
	}
	c.JSON(http.StatusOK, participants)
}

func (h *ParticipantHandler) UpdateParticipantHP(c *gin.Context) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	participantID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid participant ID"})
		return
	}
	var req dto.HPUpdateDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := h.BattleService.UpdateParticipantHP(context.Background(), participantID, req.HP, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "HP updated"})
}
