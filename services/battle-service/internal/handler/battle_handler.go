package handler

import (
	"battle-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BattleHandler struct {
	service  *service.BattleService
	instServ *service.InstanceService
}

func NewBattleHandler(s *service.BattleService, i *service.InstanceService) *BattleHandler {
	return &BattleHandler{service: s, instServ: i}
}

// SaveResult godoc
// @Summary Сохранить результат боя
// @Description Завершает бой и сохраняет результат для текущего пользователя
// @Tags battle
// @Security SessionAuth
// @Produce json
// @Param instanceID path string true "ID инстанса сцены"
// @Success 200 {object} map[string]interface{} "Результат боя сохранён"
// @Failure 400 {object} map[string]string "Некорректный instanceID"
// @Failure 401 {object} map[string]string "Пользователь не авторизован"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /battle/{instanceID}/save-result [post]
func (h *BattleHandler) SaveResult(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	instance, err := h.instServ.GetSceneInstance(c.Request.Context(), instID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	result, err := h.service.SaveCombatResult(c.Request.Context(), instance, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, result)
}

func (h *BattleHandler) GetResults(c *gin.Context) {
	userID, ok := GetUserID(c)
	if !ok {
		return
	}

	instID, err := uuid.Parse(c.Param("instanceID"))
	if err != nil {
		RespondError(c, http.StatusBadRequest, err)
		return
	}

	instance, err := h.instServ.GetSceneInstance(c.Request.Context(), instID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	result, err := h.service.SaveCombatResult(c.Request.Context(), instance, userID)
	if err != nil {
		RespondError(c, http.StatusInternalServerError, err)
		return
	}

	RespondOK(c, result)
}
