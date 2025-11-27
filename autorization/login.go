package autorization

import (
	"dnd-battle/database"

	"database/sql"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"strings"

	"time"
)

func GetUserFromRequest(r *http.Request) (int, string, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return 0, "", false
	}
	sessionsMu.RLock()
	s, ok := sessions[c.Value]
	sessionsMu.RUnlock()
	if !ok || time.Now().After(s.ExpiresAt) {
		return 0, "", false
	}
	return s.UserID, s.Username, true
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := GetUserFromRequest(r); ok {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// TODO просто написал мало ли что то добавить надо
}

func LoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "cannot parse form", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	if username == "" || password == "" {
		http.Error(w, "username or password required", http.StatusBadRequest)
		return
	}

	var hash string
	err := database.DB.QueryRow("SELECT password FROM users WHERE username = $1", username).Scan(&hash)
	if err == sql.ErrNoRows {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		log.Println("129 stroka user_autorization: invalid credentials")
		return
	}
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := SetSessionCookie(w, r, username); err != nil {
		http.Error(w, "cannot create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther) // TODO указать эндпоинт
}

func ProfilePage(w http.ResponseWriter, r *http.Request) {
	// это проверка авторизации
	_, _, ok := GetUserFromRequest(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

}

func Logout(w http.ResponseWriter, r *http.Request) {
	DeleteSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther) // TODO добавить эндпоинт
}

// TODO : надо сесси хранить в бд или в редисе
