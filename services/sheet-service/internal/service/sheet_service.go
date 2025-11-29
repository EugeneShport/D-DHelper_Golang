package service

import (
	"context"
	"sheet-service/internal/dto"
	"sheet-service/internal/storage"
	"sheet-service/pkg/models"
	"time"
)

type SheetService struct {
	Monsters *storage.MonsterStorage
}

func NewSheetService(ms *storage.MonsterStorage) *SheetService {
	return &SheetService{
		Monsters: ms,
	}
}

func (s *SheetService) CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error) {

	now := time.Now()

	m := &models.Monster{
		ID:          "",
		Name:        d.Name,
		MaxHP:       d.MaxHP,
		AC:          d.AC,
		Str:         d.Str,
		Dex:         d.Dex,
		Con:         d.Con,
		Int:         d.Int,
		Wis:         d.Wis,
		Cha:         d.Cha,
		Experience:  d.Experience,
		Description: d.Description,
		CreatedBy:   d.CreatedBy,
		Status:      d.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if m.Status == "" {
		m.Status = "private"
	}

	id, err := s.Monsters.Create(ctx, m)
	if err != nil {
		return nil, err
	}

	m.ID = id
	return m, nil
}

func (s *SheetService) GetMonster(ctx context.Context, id string) (*models.Monster, error) {
	return s.Monsters.GetByID(ctx, id)
}

func (s *SheetService) GetAllMonsters(ctx context.Context) ([]*models.Monster, error) {
	return s.Monsters.GetAll(ctx)
}

func (s *SheetService) UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error) {
	_, err := s.Monsters.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	err = s.Monsters.Update(ctx, id, update)
	if err != nil {
		return nil, err
	}

	return s.Monsters.GetByID(ctx, id)
}

func (s *SheetService) DeleteMonster(ctx context.Context, id string) error {
	return s.Monsters.Delete(ctx, id)
}
