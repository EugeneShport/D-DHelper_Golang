package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/service"
	"context"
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

func (h *MonsterHandler) GetMonsters(w http.ResponseWriter, r *http.Request) {
	monsters, err := h.BattleService.GetAllMonsters(context.Background())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, monsters)
}

func (h *MonsterHandler) SearchMonsters(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		query = r.URL.Query().Get("search")
	}
	if query == "" {
		h.GetMonsters(w, r)
		return
	}

	monsters, err := h.BattleService.SearchMonsters(context.Background(), query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, monsters)
}
