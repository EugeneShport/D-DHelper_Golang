package service

import (
	"battle-service/internal/clients"
	"battle-service/internal/dto"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"time"

	"github.com/google/uuid"
)

type SceneService struct {
	repo    storage.SceneRepoInterface
	gateway clients.GatewayClient
}

func NewSceneService(repo storage.SceneRepoInterface, gateway clients.GatewayClient) *SceneService {
	return &SceneService{repo: repo, gateway: gateway}
}

// Создание шаблона сцены
func (s *SceneService) CreateSceneTemplate(ctx context.Context, input dto.CreateSceneTemplateDTO, userID uuid.UUID) (*models.SceneTemplate, error) {
	template := &models.SceneTemplate{
		ID:           uuid.New(),
		Name:         input.Name,
		Description:  input.Description,
		MaxPlayers:   input.MaxPlayers,
		AccessStatus: input.AccessStatus,
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	monsters := make([]models.SceneTemplateMonster, 0, len(input.Monsters))

	for _, m := range input.Monsters {
		monster, err := s.gateway.GetMonster(ctx, m.MonsterID)
		if err != nil {
			return nil, err
		}

		count := m.Count
		if count <= 0 {
			count = 1
		}

		monsters = append(monsters, models.SceneTemplateMonster{
			ID:          uuid.New(),
			TemplateID:  template.ID,
			Name:        monster.Name,
			MaxHP:       monster.MaxHP,
			AC:          monster.AC,
			Str:         monster.Str,
			Dex:         monster.Dex,
			Con:         monster.Con,
			Int:         monster.Int,
			Wis:         monster.Wis,
			Cha:         monster.Cha,
			Experience:  monster.Experience,
			Description: monster.Description,
			Count:       count,
		})
	}

	if err := s.repo.CreateSceneTemplate(ctx, template, monsters); err != nil {
		return nil, err
	}

	return template, nil
}

// Обновление шаблона сцены
func (s *SceneService) UpdateSceneTemplate(ctx context.Context, templateID uuid.UUID, input dto.SceneTemplateUpdateDTO, userID uuid.UUID) (*models.SceneTemplate, error) {
	updates := make(map[string]interface{})
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.MaxPlayers != nil {
		updates["max_players"] = *input.MaxPlayers
	}
	if input.AccessStatus != nil {
		updates["access_status"] = *input.AccessStatus
	}
	if err := s.repo.UpdateSceneTemplate(ctx, templateID, updates, userID); err != nil {
		return nil, err
	}
	// Получаем обновлённый шаблон
	template, _, err := s.repo.GetSceneTemplateByID(ctx, templateID, userID)
	if err != nil {
		return nil, err
	}
	return template, nil
}

// Получить шаблон сцены по ID
func (s *SceneService) GetSceneTemplateByID(ctx context.Context, templateID, userID uuid.UUID) (*dto.SceneTemplateDTO, error) {
	tpl, monsters, err := s.repo.GetSceneTemplateByID(ctx, templateID, userID)
	if err != nil {
		return nil, err
	}

	return &dto.SceneTemplateDTO{
		ID:           tpl.ID,
		Name:         tpl.Name,
		Description:  tpl.Description,
		MaxPlayers:   tpl.MaxPlayers,
		AccessStatus: tpl.AccessStatus,
		CreatedBy:    tpl.CreatedBy,
		CreatedAt:    tpl.CreatedAt,
		UpdatedAt:    tpl.UpdatedAt,
		Monsters:     monsters,
	}, nil
}

// Получить все шаблоны, доступные пользователю (public + свои)
func (s *SceneService) GetAllSceneTemplates(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {
	return s.repo.ListAvailableSceneTemplates(ctx, userID)
}

// Получить все шаблоны, созданные конкретным пользователем
func (s *SceneService) GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {
	return s.repo.GetSceneTemplatesByUser(ctx, userID)
}

// Удаление шаблона сцены
func (s *SceneService) DeleteSceneTemplate(ctx context.Context, templateID, userID uuid.UUID) error {
	return s.repo.DeleteSceneTemplate(ctx, templateID, userID)
}
