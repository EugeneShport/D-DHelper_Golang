// services/sheet-service/internal/service/service_interface.go
package service

import (
	"context"
	"sheet-service/internal/dto"
	"sheet-service/pkg/models"
)

type SheetServiceInterface interface {
	CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error)
	GetMonster(ctx context.Context, id string) (*models.Monster, error)
	GetAllMonsters(ctx context.Context) ([]*models.Monster, error)
	UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error)
	DeleteMonster(ctx context.Context, id string) error
}
