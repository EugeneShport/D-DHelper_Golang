package handler

import (
	"battle-service/internal/dto"
	"battle-service/internal/service"
	"encoding/json"
	"fmt"
	"log"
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

// GetInstanceByID godoc
// @Summary Получить экземпляр сцены по ID
// @Tags scene-instances
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /instances/{instanceID} [get]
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

// UpdateActor godoc
// @Summary Обновить актёра в сцене
// @Tags scene-instances
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Param actor body dto.UpdateActorDTO true "Данные актёра"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/actor [patch]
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

// SetInitiative godoc
// @Summary Установить инициативу
// @Tags scene-instances
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Param initiative body dto.InitiativeDTO true "Инициатива участников"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/initiative [patch]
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
	b, _ := json.MarshalIndent(input, "", "  ")
	fmt.Printf("DEBUG: /initiative input:\n%s\n", string(b))

	if err := h.service.SetInitiative(c.Request.Context(), instanceID, userID, input); err != nil {
		fmt.Println("Точка 8")
		fmt.Println(err.Error())
		fmt.Println("Точка 9")
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"saved": true})
}

// NextTurn godoc
// @Summary Перейти к следующему ходу
// @Tags scene-instances
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/next-turn [post]
func (h *SceneInstanceHandler) NextTurn(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	userID := c.MustGet("user_id").(uuid.UUID)

	inst, err := h.service.NextTurn(c.Request.Context(), instID, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, inst)
}

// PauseScene godoc
// @Summary Поставить сцену на паузу
// @Tags scene-instances
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/pause [post]
func (h *SceneInstanceHandler) PauseScene(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	if err := h.service.PauseInstance(c.Request.Context(), instID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"paused": true})
}

// FinishScene godoc
// @Summary Завершить сцену
// @Tags scene-instances
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/finish [post]
func (h *SceneInstanceHandler) FinishScene(c *gin.Context) {
	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}
	userID := c.MustGet("user_id").(uuid.UUID)

	if err := h.service.FinishInstance(c.Request.Context(), instID, userID); err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	c.Status(http.StatusNoContent)
}

// @Summary Активировать шаблон сцены
// @Tags scene-instances
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param templateID path string true "ID шаблона сцены"
// @Param activate body dto.ActivateSceneDTO true "Параметры активации"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /templates/{templateID}/activate [post]
func (h *SceneInstanceHandler) Activate(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		log.Println("Activate: no userID in context")
		return
	}
	log.Println("Activate: userID =", userID)

	templateIDStr := c.Param("templateID")
	log.Println("Activate: templateID param =", templateIDStr)
	templateID, err := uuid.Parse(templateIDStr)
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		log.Println("Activate: invalid templateID:", err)
		return
	}

	var input dto.ActivateSceneDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		log.Println("Activate: error binding JSON:", err)
		// для дебага можно даже вывести body
		body, _ := c.GetRawData()
		log.Println("Activate: raw body =", string(body))
		return
	}

	log.Println("Activate: input DTO =", input)

	instanceID, err := h.service.ActivateScene(
		c.Request.Context(),
		templateID,
		userID,
		input,
	)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		log.Println("Activate: error activating scene:", err)
		return
	}

	log.Println("Activate: scene instance created, ID =", instanceID)
	RespondOK(c, gin.H{"instanceId": instanceID})
}

// SetPlayers godoc
// @Summary Установить игроков сцены
// @Tags scene-instances
// @Accept json
// @Produce json
// @Security SessionAuth
// @Param instanceID path string true "ID экземпляра сцены"
// @Param players body dto.SetPlayersDTO true "Игроки сцены"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /instances/{instanceID}/players [patch]
func (h *SceneInstanceHandler) SetPlayers(c *gin.Context) {
	instanceIDStr := c.Param("instanceID")

	instanceID, err := uuid.Parse(instanceIDStr)
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	var input dto.SetPlayersDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	players, err := h.service.SetPlayers(
		c.Request.Context(),
		instanceID,
		input,
	)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, gin.H{"status": "ok", "players": players})
}
