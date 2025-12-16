package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type MonsterHandler struct {
	BattleService *service.BattleService
	Gateway       clients.GatewayClient
}

func NewMonsterHandler(battleService *service.BattleService, gateway clients.GatewayClient) *MonsterHandler {
	return &MonsterHandler{
		BattleService: battleService, Gateway: gateway,
	}
}

func (h *MonsterHandler) GetMonsters(c *gin.Context) {
	monsters, err := h.BattleService.GetAllMonsters(c.Request.Context())
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}
	RespondOK(c, monsters)
}

func (h *MonsterHandler) GetMonster(c *gin.Context) {
	monsterID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	monster, err := h.BattleService.GetMonsterByID(
		c.Request.Context(),
		monsterID,
	)
	if err != nil {
		RespondError(c, http.StatusNotFound, err)
		return
	}

	RespondOK(c, monster)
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

	monsters, err := h.BattleService.SearchMonsters(
		c.Request.Context(),
		query,
	)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, monsters)
}
