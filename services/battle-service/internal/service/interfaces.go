package service

import (
	"context"

	"battle-service/internal/dto"
	"battle-service/pkg/models"

	"github.com/google/uuid"
)

// SceneServiceInterface — операции с шаблонами сцен
type SceneServiceInterface interface {
	CreateSceneTemplate(ctx context.Context, input dto.CreateSceneTemplateDTO, userID uuid.UUID) (*models.SceneTemplate, error)
	UpdateSceneTemplate(ctx context.Context, sceneID uuid.UUID, input dto.SceneTemplateUpdateDTO, userID uuid.UUID) error
	DeleteSceneTemplate(ctx context.Context, sceneID uuid.UUID, userID uuid.UUID) error
	GetSceneTemplateByID(ctx context.Context, sceneID, userID uuid.UUID) (*models.SceneTemplate, error)
	GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error)
	ListSceneTemplates(ctx context.Context, userID uuid.UUID) ([]models.SceneTemplate, error)
}

// InstanceServiceInterface — операции с активными сценами (экземплярами)
type InstanceServiceInterface interface {
	NewSceneInstance(tpl *models.SceneTemplate, input dto.ActivateSceneDTO, userID uuid.UUID) *models.SceneInstance
	ActivateScene(ctx context.Context, templateID uuid.UUID, userID uuid.UUID, input dto.ActivateSceneDTO) (uuid.UUID, error)
	SetInitiative(ctx context.Context, input dto.InitiativeDTO) error
	GetSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error)
	UpdateActor(ctx context.Context, instanceID uuid.UUID, input dto.UpdateActorDTO) error
	UpdateInitiative(ctx context.Context, instanceID uuid.UUID, input dto.InitiativeDTO) error
	NextTurn(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error)
	PauseInstance(ctx context.Context, instanceID uuid.UUID) error
	FinishInstance(ctx context.Context, instanceID uuid.UUID, userID uuid.UUID) error
	SetPlayers(ctx context.Context, instanceID uuid.UUID, input dto.SetPlayersDTO) ([]models.PlayerInstance, error)
}

// BattleServiceInterface — логика битвы, подсчёт результатов
type BattleServiceInterface interface {
	CalculateCombatResult(ctx context.Context, instanceID uuid.UUID, userID uuid.UUID) (*models.CombatResult, error)
	SaveCombatResult(ctx context.Context, instance *models.SceneInstance, userID uuid.UUID) (*models.CombatResult, error)
}
