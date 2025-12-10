package service

import (
	"context"
	"github.com/google/uuid"
	"sheet-service/internal/dto"
	"sheet-service/pkg/models"
)

type SheetServiceInterface interface {
	CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error)
	GetMonster(ctx context.Context, id string) (*models.Monster, error)
	GetAllMonsters(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error)
	UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error)
	DeleteMonster(ctx context.Context, id string) error
}
