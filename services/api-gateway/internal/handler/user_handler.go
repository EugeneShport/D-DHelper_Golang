// internal/handler/user_handler.go
package handler

import (
	"api-gateway/internal/service"

	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UserHandler — CRUD для пользователей (админка)
type UserHandler struct {
	Service *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{Service: s}
}

// POST /v1/users — создание пользователя (дублирует register, но для админа)

// CreateUser godoc
// @Summary Создание пользователя
// @Tags users
// @Accept json
// @Produce json
// @Security SessionAuth
// @Success 201 {object} map[string]interface{}
// @Router /v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Email    string `json:"email"    binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	user, err := h.Service.RegisterUser(c.Request.Context(), req.Username, req.Password, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	user.Password = "" // никогда не возвращаем пароль
	c.JSON(http.StatusCreated, user)
}

// GET /v1/users
// Поддерживает:
//
//	?id=123                 → один пользователь
//	?limit=10&offset=0       → пагинация

// GetUsers godoc
// @Summary Получение пользователей
// @Tags users
// @Produce json
// @Param id query string false "ID пользователя"
// @Param limit query int false "Лимит"
// @Param offset query int false "Смещение"
// @Security SessionAuth
// @Success 200 {array} map[string]interface{}
// @Router /v1/users [get]
func (h *UserHandler) GetUsers(c *gin.Context) {
	id := c.Query("id")
	if id != "" {
		user, err := h.Service.GetUserByID(c.Request.Context(), id)
		if err != nil {
			if err == service.ErrUserNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
		user.Password = ""
		c.JSON(http.StatusOK, user)
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			limit = n
		}
	}

	offset := 0
	if o := c.Query("offset"); o != "" {
		if n, err := strconv.Atoi(o); err == nil && n >= 0 {
			offset = n
		}
	}

	users, err := h.Service.ListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch users"})
		return
	}

	for i := range users {
		users[i].Password = ""
	}

	c.JSON(http.StatusOK, users)
}

// PUT /v1/users?id=123 — обновление пользователя

// UpdateUser godoc
// @Summary Обновление пользователя
// @Tags users
// @Accept json
// @Produce json
// @Param id query string true "ID пользователя"
// @Security SessionAuth
// @Success 200 {object} map[string]interface{}
// @Router /v1/users [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'id' is required"})
		return
	}

	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password,omitempty"`
		Email    string `json:"email"    binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON", "details": err.Error()})
		return
	}

	user, err := h.Service.UpdateUser(c.Request.Context(), id, req.Username, req.Password, req.Email)
	if err != nil {
		if err == service.ErrUserNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update user"})
		return
	}

	user.Password = ""
	c.JSON(http.StatusOK, user)
}

// DELETE /v1/users?id=123

// DeleteUser godoc
// @Summary Удаление пользователя
// @Tags users
// @Param id query string true "ID пользователя"
// @Security SessionAuth
// @Success 204
// @Router /v1/users [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'id' is required"})
		return
	}

	if err := h.Service.DeleteUser(c.Request.Context(), id); err != nil {
		if err == service.ErrUserNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}

	c.Status(http.StatusNoContent)
}
