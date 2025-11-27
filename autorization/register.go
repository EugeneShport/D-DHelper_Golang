package autorization

import (
	"database/sql"
	"dnd-battle/database"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "cannot parse form", http.StatusBadRequest)
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := strings.TrimSpace(r.FormValue("password"))

	if username == "" || password == "" {
		http.Error(w, "username or password empty", http.StatusBadRequest)
		return
	}

	var exists string
	err := database.DB.QueryRowContext(r.Context(), "SELECT username FROM users WHERE username = $1", username).Scan(&exists)
	if err == nil {
		http.Error(w, "Пользователь уже существует", http.StatusConflict)
		return
	} else if err != sql.ErrNoRows {
		http.Error(w, "database error", http.StatusInternalServerError)

		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "cannot hash password", http.StatusInternalServerError)
		return
	}

	_, err = database.DB.Exec("INSERT INTO users (username, password) VALUES (?, ?)", username, hash)
	if err != nil {
		http.Error(w, "cannot save user", http.StatusInternalServerError)
		return
	}

	if err := SetSessionCookie(w, r, username); err != nil {
		http.Error(w, "cannot create session", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther) // TODO надо указать эндпоинт
}
