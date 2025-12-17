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

// GetMonsters godoc
// @Summary Получить список монстров
// @Description Возвращает всех доступных монстров
// @Tags monsters
// @Produce json
// @Security SessionAuth
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /monsters/ [get]
func (h *MonsterHandler) GetMonsters(c *gin.Context) {
	monsters, err := h.BattleService.GetAllMonsters(c.Request.Context())
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}
	RespondOK(c, monsters)
}

// GetMonster godoc
// @Summary Получить монстра по ID
// @Tags monsters
// @Produce json
// @Security SessionAuth
// @Param id path string true "ID монстра"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /monsters/{id} [get]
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

// SearchMonsters godoc
// @Summary Поиск монстров
// @Description Поиск по имени или описанию
// @Tags monsters
// @Produce json
// @Security SessionAuth
// @Param q query string false "Поисковый запрос"
// @Param search query string false "Альтернативное имя параметра"
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /monsters/search [get]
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
