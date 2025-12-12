package storage

import (
	"battle-service/internal/dto"
	"battle-service/pkg/models"

	"context"

	"github.com/google/uuid"
)

type Repository interface {
	CreateSceneTemplate(ctx context.Context, template *models.SceneTemplate, monsters []models.SceneTemplateMonster) error
	UpdateSceneTemplate(ctx context.Context, id uuid.UUID, updates map[string]interface{}, userID uuid.UUID) error
	DeleteSceneTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	GetSceneTemplateByID(ctx context.Context, id uuid.UUID, requester uuid.UUID) (*models.SceneTemplate, []models.SceneTemplateMonster, error)
	GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error)
	ListAvailableSceneTemplates(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error)

	CreateSceneInstance(ctx context.Context, instance *models.SceneInstance, userId uuid.UUID) error
	GetSceneInstanceByID(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*models.SceneInstance, error)
	GetInstanceByActorID(ctx context.Context, actorID string) (*models.SceneInstance, error)
	FinishSceneInstance(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	SaveInstanceState(ctx context.Context, instanceID uuid.UUID, state *models.SceneInstance) error
	UpdateInstance(ctx context.Context, inst *models.SceneInstance) error
	GetInstanceState(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error)
	DeleteInstanceState(ctx context.Context, instanceID uuid.UUID) error

	SaveCombatResult(ctx context.Context, result *models.CombatResult) error
	GetCombatResult(ctx context.Context, resultID uuid.UUID, userID uuid.UUID) (*models.CombatResult, error)
}
