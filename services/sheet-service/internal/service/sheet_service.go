package service

import (
	"context"
	"github.com/google/uuid"
	"sheet-service/internal/dto"
	"sheet-service/pkg/models"
	"time"
)

type MonsterRepository interface {
	Create(ctx context.Context, m *models.Monster) (string, error)
	GetByID(ctx context.Context, id string) (*models.Monster, error)
	GetAll(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error)
	Update(ctx context.Context, id string, update map[string]interface{}) error
	Delete(ctx context.Context, id string) error
}

type SheetService struct {
	Monsters MonsterRepository
}

var _ SheetServiceInterface = (*SheetService)(nil)

func NewSheetService(repo MonsterRepository) *SheetService {
	return &SheetService{Monsters: repo}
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

func (s *SheetService) GetAllMonsters(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	return s.Monsters.GetAll(ctx, userID)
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
