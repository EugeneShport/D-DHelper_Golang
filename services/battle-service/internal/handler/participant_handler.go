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

func (h *ParticipantHandler) GetParticipants(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/participants")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	participants, err := h.BattleService.GetParticipants(context.Background(), sceneID, userID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, participants)
}

func (h *ParticipantHandler) UpdateParticipantHP(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/participants/")
	id = strings.TrimSuffix(id, "/hp")
	participantID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid participant ID")
		return
	}
	var req dto.HPUpdateDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.BattleService.UpdateParticipantHP(context.Background(), participantID, req.HP, userID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "HP updated"})
}
