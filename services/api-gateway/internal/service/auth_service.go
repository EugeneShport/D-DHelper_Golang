package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"log"
	"net/http"
	"time"

	"api-gateway/internal/storage"
	"api-gateway/pkg/models"

	"github.com/google/uuid"
)

const sessionCookieName = "session_id"
const sessionTTL = 24 * time.Hour

type AuthService struct {
	Sessions *storage.SessionStorage
}

func NewAuthService(sessions *storage.SessionStorage) *AuthService {
	return &AuthService{Sessions: sessions}
}

func (s *AuthService) GenerateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// CreateSession создаёт сессию и возвращает cookie
func (s *AuthService) CreateSession(ctx context.Context, userID string, ip, userAgent string) (*http.Cookie, error) {
	sessionID, err := s.GenerateSessionID()
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		SessionID: sessionID,
		UserID:    userID,
		IPAddress: ip,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(sessionTTL),
	}

	if err := s.Sessions.CreateSession(ctx, session); err != nil {
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // в проде true
	}

	return cookie, nil
}

func (s *AuthService) DeleteSession(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		_ = s.Sessions.DeleteSession(ctx, cookie.Value)
	}
	// Очистка cookie
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   true,
	})
}

func (s *AuthService) GetUserFromRequest(ctx context.Context, r *http.Request) (userID string, ok bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}

	session, err := s.Sessions.GetSessionByID(ctx, cookie.Value)
	if err != nil {
		log.Printf("GetUserFromRequest error: %v", err)
		return "", false
	}
	if session == nil || time.Now().After(session.ExpiresAt) {
		_ = s.Sessions.DeleteSession(ctx, cookie.Value)
		return "", false
	}

	return session.UserID, true
}

func (s *AuthService) GetUserIDBySession(ctx context.Context, sessionID string) (uuid.UUID, error) {
	if sessionID == "" {
		return uuid.Nil, ErrSessionIdEmpty
	}
	userID, err := s.Sessions.GetUserIDBySession(ctx, sessionID)
	if err != nil {
		return uuid.Nil, err
	}

	return userID, nil
}
