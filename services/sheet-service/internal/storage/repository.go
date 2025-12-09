package storage

import (
	"context"
	"github.com/google/uuid"
	"sheet-service/pkg/models"
)

type MonsterRepository interface {
	Create(ctx context.Context, m *models.Monster) (string, error)
	GetByID(ctx context.Context, id string) (*models.Monster, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error)
	Update(ctx context.Context, id string, update map[string]interface{}) error
	Delete(ctx context.Context, id string) error
}
