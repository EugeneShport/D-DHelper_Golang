package storage

import (
	"api-gateway/pkg/models"
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type SessionStorage struct {
	DB *sql.DB
}

func NewSessionStorage(db *sql.DB) *SessionStorage {
	return &SessionStorage{DB: db}
}

func (s *SessionStorage) CreateSession(ctx context.Context, session *models.Session) error {
	query := `
		INSERT INTO sessions (session_id, user_id, refresh_token, ip_address, user_agent, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := s.DB.ExecContext(ctx, query,
		session.SessionID,
		session.UserID,
		session.RefreshToken,
		session.IPAddress,
		session.UserAgent,
		session.CreatedAt,
		session.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (s *SessionStorage) GetSessionByID(ctx context.Context, sessionID string) (*models.Session, error) {
	query := `
		SELECT session_id, user_id, refresh_token, ip_address, user_agent, created_at, expires_at
		FROM sessions WHERE session_id = $1
	`
	var sess models.Session
	err := s.DB.QueryRowContext(ctx, query, sessionID).Scan(
		&sess.SessionID,
		&sess.UserID,
		&sess.RefreshToken,
		&sess.IPAddress,
		&sess.UserAgent,
		&sess.CreatedAt,
		&sess.ExpiresAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get session by id: %w", err)
	}
	return &sess, nil
}

func (s *SessionStorage) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE session_id = $1", sessionID)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *SessionStorage) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at < NOW()")
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}

func (s *SessionStorage) GetUserIDBySession(ctx context.Context, sessionID string) (uuid.UUID, error) {
	query := `
		SELECT user_id 
		FROM sessions 
		WHERE session_id=$1 AND expires_at > NOW()
		LIMIT 1
	`

	var userID string
	err := s.DB.QueryRowContext(ctx, query, sessionID).Scan(&userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, fmt.Errorf("session not found")
		}
		return uuid.Nil, fmt.Errorf("database error: %w", err)
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user_id in database: %w", err)
	}

	return uid, nil
}
