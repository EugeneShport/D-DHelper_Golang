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

func (h *SceneHandler) GetScenes(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	scenes, err := h.BattleService.GetAllScenes(context.Background(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, scenes)
}

func (h *SceneHandler) GetScene(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}
	scene, err := h.BattleService.GetScene(context.Background(), sceneID)
	if err != nil {
		writeError(w, http.StatusNotFound, "Scene not found")
		return
	}
	writeJSON(w, http.StatusOK, scene)
}

func (h *SceneHandler) CreateScene(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	var req dto.SceneCreateDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	scene, err := h.BattleService.CreateScene(context.Background(), &req, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, scene)
}

func (h *SceneHandler) UpdateScene(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}
	var req dto.SceneUpdateDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.BattleService.UpdateScene(context.Background(), sceneID, &req, userID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Scene updated"})
}

func (h *SceneHandler) DeleteScene(w http.ResponseWriter, r *http.Request) {
	userID, err := h.gateway.GetUserIDFromSession(r)
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/scenes/")
	sceneID, err := uuid.Parse(id)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid scene ID")
		return
	}
	if err := h.BattleService.DeleteScene(context.Background(), sceneID, userID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
