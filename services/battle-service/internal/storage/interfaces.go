package storage

import (
	"battle-service/internal/dto"
	"battle-service/pkg/models"

	"context"

	"github.com/google/uuid"
)

type SceneRepoInterface interface {
	CreateSceneTemplate(ctx context.Context, template *models.SceneTemplate, monsters []models.SceneTemplateMonster) error
	UpdateSceneTemplate(ctx context.Context, id uuid.UUID, updates map[string]interface{}, userID uuid.UUID) error
	DeleteSceneTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	GetSceneTemplateByID(ctx context.Context, id uuid.UUID, requester uuid.UUID) (*models.SceneTemplate, []models.SceneTemplateMonster, error)
	GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error)
	ListAvailableSceneTemplates(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error)
}
type InstanceRepoInterface interface {
	CreateSceneInstance(ctx context.Context, instance *models.SceneInstance, userId uuid.UUID) error
	GetSceneInstanceByID(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error)
	GetInstanceByActorID(ctx context.Context, actorID string) (*models.SceneInstance, error)
	FinishSceneInstance(ctx context.Context, id uuid.UUID) error
	UpdateSceneInstance(ctx context.Context, inst *models.SceneInstance) error
	DeleteInstance(ctx context.Context, instanceID uuid.UUID) error
	SetPlayers(ctx context.Context, instanceID uuid.UUID, players []models.PlayerInstance) error
}
type CombatRepoInterface interface {
	SaveCombatResult(ctx context.Context, result *models.CombatResult) error
	GetCombatResult(ctx context.Context, instanceID uuid.UUID) (*models.CombatResult, error)
}

type Cache interface {
	SaveRuntimeInstance(ctx context.Context, inst *models.SceneInstance) error
	GetCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error)
	DeleteCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) error
	CacheSceneTemplate(ctx context.Context, tmpl *models.SceneTemplate) error
	GetCachedSceneTemplate(ctx context.Context, templateID uuid.UUID) (*models.SceneTemplate, error)
	CacheTurnBuffer(ctx context.Context, instanceID uuid.UUID, data any) error
	GetTurnBuffer(ctx context.Context, instanceID uuid.UUID, dest any) error
	ClearTurnBuffer(ctx context.Context, instanceID uuid.UUID) error
}
