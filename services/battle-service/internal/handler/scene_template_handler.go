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

// CreateSceneTemplate godoc
// @Summary Создать шаблон сцены
// @Tags scene-templates
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param template body dto.CreateSceneTemplateDTO true "Данные шаблона"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /templates/ [post]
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

// UpdateSceneTemplate godoc
// @Summary Обновить шаблон сцены
// @Tags scene-templates
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param templateID path string true "ID шаблона"
// @Param template body dto.SceneTemplateUpdateDTO true "Обновляемые поля"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /templates/{templateID} [patch]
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

// GetSceneTemplateByID godoc
// @Summary Получить шаблон сцены
// @Tags scene-templates
// @Produce json
// @Security SessionAuth
// @Param templateID path string true "ID шаблона"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /templates/{templateID} [get]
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

// ListMyTemplates godoc
// @Summary Получить мои шаблоны сцен
// @Tags scene-templates
// @Produce json
// @Security SessionAuth
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /templates/ [get]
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

// ListAvailableTemplates godoc
// @Summary Получить доступные шаблоны сцен
// @Tags scene-templates
// @Produce json
// @Security SessionAuth
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /templates/available [get]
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

// DeleteTemplate godoc
// @Summary Удалить шаблон сцены
// @Tags scene-templates
// @Produce json
// @Security SessionAuth
// @Param templateID path string true "ID шаблона"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /templates/{templateID} [delete]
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
