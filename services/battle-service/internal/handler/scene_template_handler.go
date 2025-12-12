package handler

import (
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type SceneTemplateHandler struct {
	service *service.SceneService
}

func NewSceneTemplateHandler(s *service.SceneService) *SceneTemplateHandler {
	return &SceneTemplateHandler{service: s}
}

// Create template
func (h *SceneTemplateHandler) CreateSceneTemplate(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	var input dto.CreateSceneTemplateDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	tpl, err := h.service.CreateSceneTemplate(c.Request.Context(), input, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, tpl)
}

// Update template
func (h *SceneTemplateHandler) UpdateSceneTemplate(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	tplID, err := uuid.Parse(c.Param("templateID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	var input dto.SceneTemplateUpdateDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	tpl, err := h.service.UpdateSceneTemplate(c.Request.Context(), tplID, input, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, tpl)
}

func (h *SceneTemplateHandler) GetSceneTemplateByID(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	tplID, err := uuid.Parse(c.Param("templateID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	tpl, err := h.service.GetSceneTemplateByID(c.Request.Context(), tplID, userID)
	if err != nil {
		RespondError(c, http.StatusNotFound, err)
		return
	}

	RespondOK(c, tpl)
}

func (h *SceneTemplateHandler) ListMyTemplates(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	list, err := h.service.GetSceneTemplatesByUser(c.Request.Context(), userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, list)
}

func (h *SceneTemplateHandler) ListAvailableTemplates(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	list, err := h.service.GetAllSceneTemplates(c.Request.Context(), userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, list)
}

func (h *SceneTemplateHandler) DeleteTemplate(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	tplID, err := uuid.Parse(c.Param("templateID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.DeleteSceneTemplate(c.Request.Context(), tplID, userID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true})
}
