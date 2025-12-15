package service

import (
	"battle-service/internal/dto"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"time"

	"github.com/google/uuid"
)

type SceneService struct {
	repo storage.SceneRepoInterface
}

func NewSceneService(repo storage.SceneRepoInterface) *SceneService {
	return &SceneService{repo: repo}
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

	monsters := make([]models.SceneTemplateMonster, len(input.Monsters))
	for i, m := range input.Monsters {
		monsters[i] = models.SceneTemplateMonster{
			ID:          uuid.New(),
			TemplateID:  template.ID,
			Name:        m.Name,
			MaxHP:       m.MaxHP,
			AC:          m.AC,
			Str:         m.Str,
			Dex:         m.Dex,
			Con:         m.Con,
			Int:         m.Int,
			Wis:         m.Wis,
			Cha:         m.Cha,
			Experience:  m.Experience,
			Description: m.Description,
			Count:       1,
		}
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
