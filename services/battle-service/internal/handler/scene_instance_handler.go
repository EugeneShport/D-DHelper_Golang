package handler

import (
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type SceneInstanceHandler struct {
	service *service.InstanceService
}

func NewSceneInstanceHandler(s *service.InstanceService) *SceneInstanceHandler {
	return &SceneInstanceHandler{service: s}
}

// Start instance from template
func (h *SceneInstanceHandler) CreateInstance(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	var input dto.ActivateSceneDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	instance, err := h.service.ActivateScene(c.Request.Context(), input, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, instance)
}

func (h *SceneInstanceHandler) GetInstanceByID(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	instance, err := h.service.GetSceneInstance(c.Request.Context(), instID)
	if err != nil {
		RespondError(c, http.StatusNotFound, err)
		return
	}

	RespondOK(c, instance)
}

func (h *SceneInstanceHandler) UpdateActor(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}
	var input dto.UpdateActorDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.UpdateActor(c.Request.Context(), instID, input); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"updated": true})
}

func (h *SceneInstanceHandler) SetInitiative(c *gin.Context) {
	var input dto.InitiativeDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.SetInitiative(c.Request.Context(), input); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"saved": true})
}

func (h *SceneInstanceHandler) NextTurn(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.NextTurn(c.Request.Context(), instID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"turn_advanced": true})
}

func (h *SceneInstanceHandler) PauseScene(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.PauseScene(c.Request.Context(), instID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"paused": true})
}

func (h *SceneInstanceHandler) FinishScene(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.FinishScene(c.Request.Context(), instID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"finish": true})
}
