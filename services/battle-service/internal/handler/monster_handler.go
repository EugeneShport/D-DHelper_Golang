package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/service"
	"context"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type MonsterHandler struct {
	BattleService *service.BattleService
	gateway       clients.GatewayClient
}

func NewMonsterHandler(battleService *service.BattleService, gateway clients.GatewayClient) *MonsterHandler {
	return &MonsterHandler{
		BattleService: battleService,
		gateway:       gateway,
	}
}

func (h *MonsterHandler) GetMonsters(c *gin.Context) {
	monsters, err := h.BattleService.GetAllMonsters(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusOK, monsters)
}

func (h *MonsterHandler) GetMonster(c *gin.Context) {
	idParam := c.Param("id")
	monsterID, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid monster ID"})
		return
	}

	monster, err := h.BattleService.GetMonsterByID(c.Request.Context(), monsterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "monster not found or service error"})
		return
	}

	c.JSON(http.StatusOK, monster)
}

func (h *MonsterHandler) SearchMonsters(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		query = c.Query("search")
	}

	if query == "" {
		h.GetMonsters(c)
		return
	}

	monsters, err := h.BattleService.SearchMonsters(context.Background(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
		return
	}
	c.JSON(http.StatusOK, monsters)
}
