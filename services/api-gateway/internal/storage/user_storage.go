package storage

import (
	"api-gateway/pkg/models"
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"time"
)

func NewUserStorage(db *sql.DB) *UserStorage {
	return &UserStorage{DB: db}
}

// Создать нового пользователя
func (s *UserStorage) CreateUser(ctx context.Context, u *models.User) error {
	query := `
		INSERT INTO users (id, username, password, email, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now

	_, err := s.DB.ExecContext(ctx, query,
		u.ID, u.Username, u.Password, u.Email, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}
