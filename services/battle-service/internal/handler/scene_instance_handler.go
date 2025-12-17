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
	b, _ := json.MarshalIndent(input, "", "  ")
	fmt.Printf("DEBUG: /initiative input:\n%s\n", string(b))

	if err := h.service.SetInitiative(c.Request.Context(), instanceID, userID, input); err != nil {
		fmt.Printf("Точка 8")
		fmt.Printf(err.Error())
		fmt.Printf("Точка 9")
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

	inst, err := h.service.NextTurn(c.Request.Context(), instID, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, inst)
}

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
