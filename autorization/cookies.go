package autorization

import (
	cryptoRand "crypto/rand"
	_ "database/sql"
	"encoding/base64"

	"dnd-battle/database"
	"net/http"
	"sync"
	"time"
)

type session struct {
	Username  string
	UserID    int
	ExpiresAt time.Time
}

var (
	sessionsMu sync.RWMutex
	sessions   = map[string]session{}
)

func NewSessionID() (string, error) {
	a := make([]byte, 32)
	if _, err := cryptoRand.Read(a); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(a), nil
}

const sessionCookieName = "session_id" //TODO здесь тоже можно поменять
const sessionTTL = 24 * time.Hour

func SetSessionCookie(w http.ResponseWriter, r *http.Request, username string) error {
	id, err := NewSessionID()
	if err != nil {
		return err
	}

	var userID int
	errr := database.DB.QueryRowContext(r.Context(), "SELECT id FROM users WHERE username = $1", username).Scan(&userID)
	if errr != nil {
		return errr
	}

	sessionsMu.Lock()
	sessions[id] = session{
		Username:  username,
		UserID:    userID,
		ExpiresAt: time.Now().Add(sessionTTL),
	}
	sessionsMu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    id,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // TODO : вот здесь надо будет поменять  в проде
	})
	return nil
}

func DeleteSession(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err == nil {
		sessionsMu.Lock()
		delete(sessions, c.Value)
		sessionsMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}
