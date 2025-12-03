package handler

import (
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
}

func NewParticipantHandler(battleService *service.BattleService) *ParticipantHandler {
	return &ParticipantHandler{BattleService: battleService}
}

func (h *ParticipantHandler) GetParticipants(w http.ResponseWriter, r *http.Request) {
	userID := getUserIDFromRequest(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	id = strings.TrimSuffix(id, "/participants")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}

	participants, err := h.BattleService.GetParticipants(context.Background(), sceneID, uuid.MustParse(userID))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, participants)
}

func (h *ParticipantHandler) UpdateParticipantHP(w http.ResponseWriter, r *http.Request) {
	userID := getUserIDFromRequest(r)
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

	if err := h.BattleService.UpdateParticipantHP(context.Background(), participantID, req.HP, uuid.MustParse(userID)); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "HP updated"})
}
