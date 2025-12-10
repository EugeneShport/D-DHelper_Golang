package service

import (
	"battle-service/internal/clients"
	"battle-service/internal/dto"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"time"

	"github.com/google/uuid"
)

/*
	Методы управления боем (StartBattle, NextTurn, Pause, End)
*/

// BattleService основной сервис
type BattleService struct {
	repo    storage.BattleRepository
	cache   storage.BattleCache
	gateway clients.GatewayClient
}

// NewBattleService конструктор
func NewBattleService(
	repo storage.BattleRepository,
	cache storage.BattleCache,
	gateway clients.GatewayClient,
) *BattleService {
	return &BattleService{
		repo:    repo,
		cache:   cache,
		gateway: gateway,
	}
}

// StartBattle начинает битву (инициализация инициативы и перевод в active)
func (s *BattleService) StartBattle(ctx *gin.Context, sceneID uuid.UUID, req *dto.BattleStartDTO, userID uuid.UUID) (*dto.BattleResponseDTO, error) {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	if scene.CreatedBy != userID {
		return nil, fmt.Errorf("access denied")
	}

	if scene.Status != models.SceneStatusPreparing {
		return nil, fmt.Errorf("battle already started or completed")
	}

	participants, err := s.repo.GetSceneParticipants(ctx, sceneID)
	if err != nil {
		return nil, fmt.Errorf("failed to get participants: %w", err)
	}

	for _, participant := range participants {
		if participant.ParticipantType == models.ParticipantTypeMonster {
			participant.InitiativeOrder = models.CalculateInitiative(participant.InitiativeMod)
		} else if participant.ParticipantType == models.ParticipantTypePlayer {
			if req != nil && req.PlayerInitiatives != nil {
				if initiative, ok := req.PlayerInitiatives[participant.PlayerName]; ok {
					participant.InitiativeOrder = initiative
				} else {
					participant.InitiativeOrder = models.CalculateInitiative(participant.InitiativeMod)
				}
			} else {
				participant.InitiativeOrder = models.CalculateInitiative(participant.InitiativeMod)
			}
		}

		if err := s.repo.UpdateParticipant(ctx, participant); err != nil {
			return nil, fmt.Errorf("failed to update participant initiative: %w", err)
		}
	}

	scene.Status = models.SceneStatusActive
	scene.CurrentTurnIndex = 0
	scene.RoundNumber = 1
	scene.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, scene); err != nil {
		return nil, fmt.Errorf("failed to update scene: %w", err)
	}

	return s.GetBattleState(ctx, sceneID, userID)
}

// GetBattleState возвращает полное состояние битвы (использует кэш)
func (s *BattleService) GetBattleState(ctx *gin.Context, sceneID uuid.UUID, userID uuid.UUID) (*dto.BattleResponseDTO, error) {
	if cachedState, err := s.cache.GetCachedBattleState(ctx, sceneID); err == nil && cachedState != nil {
		return s.convertToBattleResponseDTO(cachedState), nil
	}

	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	if scene.CreatedBy != userID && scene.AccessStatus == "private" {
		return nil, fmt.Errorf("access denied")
	}

	participants, err := s.repo.GetSceneParticipants(ctx, sceneID)
	if err != nil {
		return nil, fmt.Errorf("failed to get participants: %w", err)
	}

	battleDTO := s.buildBattleResponseDTO(ctx, scene, participants)

	battleState := s.convertToBattleState(battleDTO)
	_ = s.cache.CacheBattleState(ctx, sceneID, battleState)

	return battleDTO, nil
}

// NextTurn переход к следующему ходу
func (s *BattleService) NextTurn(ctx *gin.Context, sceneID, userID uuid.UUID) (*dto.BattleResponseDTO, error) {
	battleState, err := s.GetBattleState(ctx, sceneID, userID)
	if err != nil {
		return nil, err
	}

	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	if scene.CreatedBy != userID {
		return nil, fmt.Errorf("access denied")
	}

	currentIndex := scene.CurrentTurnIndex
	var nextIndex int
	attempts := 0

	for {
		if len(battleState.Participants) == 0 {
			scene.Status = models.SceneStatusCompleted
			break
		}
		nextIndex = (currentIndex + 1) % len(battleState.Participants)
		attempts++

		if attempts > len(battleState.Participants) {
			scene.Status = models.SceneStatusCompleted
			break
		}

		if !battleState.Participants[nextIndex].IsDead {
			scene.CurrentTurnIndex = nextIndex
			break
		}

		currentIndex = nextIndex
	}

	if scene.CurrentTurnIndex == 0 {
		scene.RoundNumber++
	}

	scene.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, scene); err != nil {
		return nil, fmt.Errorf("failed to update scene: %w", err)
	}

	s.cache.DeleteCachedBattleState(ctx, sceneID)
	return s.GetBattleState(ctx, sceneID, userID)
}

// PauseBattle приостанавливает битву
func (s *BattleService) PauseBattle(ctx context.Context, sceneID, userID uuid.UUID) error {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return err
	}

	if scene.CreatedBy != userID {
		return fmt.Errorf("access denied")
	}

	scene.Status = models.SceneStatusPaused
	scene.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, scene); err != nil {
		return fmt.Errorf("failed to pause battle: %w", err)
	}

	s.cache.DeleteCachedBattleState(ctx, sceneID)
	return nil
}

// EndBattle завершает битву
func (s *BattleService) EndBattle(ctx context.Context, sceneID, userID uuid.UUID) error {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return err
	}

	if scene.CreatedBy != userID {
		return fmt.Errorf("access denied")
	}

	scene.Status = models.SceneStatusCompleted
	scene.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, scene); err != nil {
		return fmt.Errorf("failed to end battle: %w", err)
	}

	s.cache.DeleteCachedBattleState(ctx, sceneID)
	return nil
}
