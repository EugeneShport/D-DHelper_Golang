package storage

import (
	"context"

	"battle-service/pkg/models"

	"github.com/google/uuid"
)

type BattleRepository interface {
	CreateScene(ctx context.Context, scene *models.Scene) error
	GetScene(ctx context.Context, id uuid.UUID) (*models.Scene, error)
	GetScenesByUser(ctx context.Context, userID uuid.UUID) ([]*models.Scene, error)
	UpdateScene(ctx context.Context, scene *models.Scene) error
	DeleteScene(ctx context.Context, id uuid.UUID) error
	GetAllScenes(ctx context.Context, userID uuid.UUID) ([]*models.Scene, error) // Для фронтенда

	CreateParticipant(ctx context.Context, participant *models.SceneParticipant) error
	GetSceneParticipants(ctx context.Context, sceneID uuid.UUID) ([]*models.SceneParticipant, error)
	GetParticipant(ctx context.Context, id uuid.UUID) (*models.SceneParticipant, error)
	UpdateParticipant(ctx context.Context, participant *models.SceneParticipant) error
	UpdateParticipantHP(ctx context.Context, participantID uuid.UUID, hp int) error
	UpdateParticipantInitiative(ctx context.Context, participantID uuid.UUID, initiative int) error
	DeleteParticipant(ctx context.Context, id uuid.UUID) error
	DeleteParticipantsByScene(ctx context.Context, sceneID uuid.UUID) error
}

type BattleCache interface {
	CacheBattleState(ctx context.Context, sceneID uuid.UUID, state *models.BattleState) error
	GetCachedBattleState(ctx context.Context, sceneID uuid.UUID) (*models.BattleState, error)
	DeleteCachedBattleState(ctx context.Context, sceneID uuid.UUID) error
}

// переделать на api gateway
type GatewayClient interface {
	GetMonster(ctx context.Context, monsterID uuid.UUID) (*models.MonsterData, error)
	ValidateMonster(ctx context.Context, monsterID uuid.UUID) (bool, error)
	GetAllMonsters(ctx context.Context) ([]*models.MonsterData, error)
	SearchMonsters(ctx context.Context, query string) ([]*models.MonsterData, error)
}
