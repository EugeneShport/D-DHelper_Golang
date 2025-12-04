package handler

import (
	"api-gateway/internal/service"
	"encoding/json"
	"net/http"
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

// POST /register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.Username == "" || req.Password == "" || req.Email == "" {
		writeError(w, http.StatusBadRequest, "username, password, email required")
		return
	}

	user, err := h.UserService.RegisterUser(r.Context(), req.Username, req.Password, req.Email)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot create user")
		return
	}

	user.Password = ""
	writeJSON(w, http.StatusCreated, user)
}

// POST /login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "cannot parse form")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "cannot parse JSON")
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password required")
		return
	}

	userID, err := h.UserService.Authenticate(r.Context(), req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Создаём сессию через AuthService
	cookie, err := h.AuthService.CreateSession(
		r.Context(),
		userID,
		r.RemoteAddr,
		r.UserAgent(),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot create session")
		return
	}

	http.SetCookie(w, cookie)
	writeJSON(w, http.StatusOK, map[string]string{"message": "login success"})
}

// GET /logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.AuthService.DeleteSession(r.Context(), w, r)
	writeJSON(w, http.StatusOK, map[string]string{"message": "logout success"})
}

func (h *AuthHandler) ValidateSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "no session")
		return
	}

	userID, err := h.AuthService.GetUserIDBySession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"userId": userID.String(),
	})
}
