package handler

import (
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SceneInstanceHandler struct {
	service *service.InstanceService
}

func NewSceneInstanceHandler(s *service.InstanceService) *SceneInstanceHandler {
	return &SceneInstanceHandler{service: s}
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
	instanceID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}
	userID := c.MustGet("user_id").(uuid.UUID)

	var input dto.InitiativeDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.SetInitiative(c.Request.Context(), instanceID, userID, input); err != nil {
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

	userID := c.MustGet("user_id").(uuid.UUID)

	if err := h.service.NextTurn(c.Request.Context(), instID, userID); err != nil {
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

func (h *SceneInstanceHandler) Activate(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	templateID, err := uuid.Parse(c.Param("templateID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	var input dto.ActivateSceneDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	instanceID, err := h.service.ActivateScene(
		c.Request.Context(),
		templateID,
		userID,
		input,
	)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"instanceId": instanceID})
}
