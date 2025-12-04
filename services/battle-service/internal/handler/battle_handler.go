package handler

import (
	"battle-service/internal/clients"
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type BattleHandler struct {
	BattleService *service.BattleService
	gateway       clients.GatewayClient
}

func NewBattleHandler(battleService *service.BattleService, gateway clients.GatewayClient) *BattleHandler {
	return &BattleHandler{
		BattleService: battleService,
		gateway:       gateway,
	}
}

func (h *BattleHandler) StartBattle(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Invalid session")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/start")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	var req dto.BattleStartDTO
	_ = json.NewDecoder(r.Body).Decode(&req)

	battleState, err := h.BattleService.StartBattle(context.Background(), sceneID, &req, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battleState)
}

func (h *BattleHandler) GetBattle(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/battle")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	battleState, err := h.BattleService.GetBattleState(context.Background(), sceneID, userID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battleState)
}

func (h *BattleHandler) NextTurn(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/next-turn")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	battleState, err := h.BattleService.NextTurn(context.Background(), sceneID, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, battleState)
}

func (h *BattleHandler) PauseBattle(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/pause")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	if err := h.BattleService.PauseBattle(context.Background(), sceneID, userID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Battle paused"})
}

func (h *BattleHandler) EndBattle(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/complete")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	if err := h.BattleService.EndBattle(context.Background(), sceneID, userID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Battle ended"})
}
