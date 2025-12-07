// internal/handler/auth_handler.go
package handler

import (
	"net/http"

	"api-gateway/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	UserService *service.UserService
	AuthService *service.AuthService
}

func NewAuthHandler(us *service.UserService, as *service.AuthService) *AuthHandler {
	return &AuthHandler{
		UserService: us,
		AuthService: as,
	}
}

// POST /v1/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Email    string `json:"email"    binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "details": err.Error()})
		return
	}

	user, err := h.UserService.RegisterUser(c.Request.Context(), req.Username, req.Password, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot create user"})
		return
	}

	user.Password = ""

	c.JSON(http.StatusCreated, user)
}

// POST /v1/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}

	userID, err := h.UserService.Authenticate(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	cookie, err := h.AuthService.CreateSession(c.Request.Context(), userID, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot create session"})
		return
	}

	http.SetCookie(c.Writer, cookie)
	c.JSON(http.StatusOK, gin.H{"message": "login success"})
}

// POST /v1/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	h.AuthService.DeleteSession(c.Request.Context(), c.Writer, c.Request)
	c.JSON(http.StatusOK, gin.H{"message": "logout success"})
}

// GET /v1/auth/validate
func (h *AuthHandler) ValidateSession(c *gin.Context) {
	cookie, err := c.Cookie("session_id")
	if err != nil || cookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no session"})
		return
	}

	userID, err := h.AuthService.GetUserIDBySession(c.Request.Context(), cookie)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"userId": userID.String(),
	})
}
