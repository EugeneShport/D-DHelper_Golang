/*
Методы по сценам (Create, Update, Delete, GetAll, Get)
*/
package service

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"

	"battle-service/internal/dto"
	"battle-service/pkg/models"

	"github.com/google/uuid"
)

// CreateScene создает новую сцену
func (s *BattleService) CreateScene(ctx *gin.Context, req *dto.SceneCreateDTO, userID uuid.UUID) (*dto.SceneResponseDTO, error) {
	if len(req.PlayerNames) < 1 {
		return nil, fmt.Errorf("player count must be at least 1")
	}

	sceneModel := &models.Scene{
		ID:               uuid.New(),
		Name:             req.Name,
		Description:      req.Description,
		Status:           models.SceneStatusPreparing,
		CurrentTurnIndex: 0,
		RoundNumber:      0,
		PlayerCount:      len(req.PlayerNames),
		Experience:       0,
		AccessStatus:     models.AccessStatus(req.AccessStatus),
		CreatedBy:        userID,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.repo.CreateScene(ctx, sceneModel); err != nil {
		return nil, fmt.Errorf("failed to create scene: %w", err)
	}

	var rollbackErr error
	defer func() {
		if rollbackErr != nil {
			_ = s.repo.DeleteScene(ctx, sceneModel.ID)
		}
	}()

	totalExp := 0
	monsterCount := 0
	for _, monsterID := range req.Monsters {
		monster, err := s.gateway.GetMonster(ctx, monsterID)
		if err != nil {
			monster = &models.MonsterData{
				ID:          monsterID,
				Name:        "Удаленный монстр",
				Description: "Этот монстр был удален",
				MaxHP:       0,
				AC:          0,
				Experience:  0,
			}
		}
		participant := &models.SceneParticipant{
			ID:              uuid.New(),
			SceneID:         sceneModel.ID,
			ParticipantType: models.ParticipantTypeMonster,
			MonsterSheetID:  &monsterID,
			PlayerName:      "",
			DamageTaken:     0,
			TemporaryHP:     0,
			InitiativeOrder: 0,
			InitiativeMod:   models.CalculateModifier(monster.Dex),
			StatusEffects:   models.StringSlice{},
		}
		if err := s.repo.CreateParticipant(ctx, participant); err != nil {
			rollbackErr = err
			return nil, fmt.Errorf("failed to create monster participant: %w", err)
		}
		totalExp += monster.Experience
		monsterCount++
	}

	// Создаём игроков
	for _, name := range req.PlayerNames {
		participant := &models.SceneParticipant{
			ID:              uuid.New(),
			SceneID:         sceneModel.ID,
			ParticipantType: models.ParticipantTypePlayer,
			MonsterSheetID:  nil,
			PlayerName:      name,
			DamageTaken:     0,
			TemporaryHP:     0,
			InitiativeOrder: 0,
			InitiativeMod:   2,
			StatusEffects:   models.StringSlice{},
		}
		if err := s.repo.CreateParticipant(ctx, participant); err != nil {
			rollbackErr = err
			return nil, fmt.Errorf("failed to create player participant: %w", err)
		}
	}

	// Обновляем опыт сцены
	sceneModel.Experience = totalExp
	sceneModel.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, sceneModel); err != nil {
		rollbackErr = err
		return nil, fmt.Errorf("failed to update scene experience: %w", err)
	}

	acc := req.AccessStatus
	if acc == "" {
		acc = "private"
	}
	sceneModel.AccessStatus = models.AccessStatus(acc)

	// DTO
	sceneDTO := &dto.SceneResponseDTO{
		ID:            sceneModel.ID,
		Name:          sceneModel.Name,
		Description:   sceneModel.Description,
		Status:        string(sceneModel.Status),
		CurrentTurn:   sceneModel.CurrentTurnIndex,
		RoundNumber:   sceneModel.RoundNumber,
		PlayerCount:   sceneModel.PlayerCount,
		Experience:    sceneModel.Experience,
		AccessStatus:  string(sceneModel.AccessStatus),
		CreatedBy:     sceneModel.CreatedBy,
		CreatedAt:     sceneModel.CreatedAt.Unix(),
		UpdatedAt:     sceneModel.UpdatedAt.Unix(),
		MonstersCount: monsterCount,
	}
	return sceneDTO, nil
}

// GetAllScenes возвращает все сцены
func (s *BattleService) GetAllScenes(ctx *gin.Context, userID uuid.UUID) ([]*dto.SceneListDTO, error) {
	scenes, err := s.repo.GetAllScenes(ctx, userID)
	if err != nil {
		return nil, err
	}

	var sceneDTOs []*dto.SceneListDTO
	for _, scene := range scenes {
		participants, err := s.repo.GetSceneParticipants(ctx, scene.ID)
		monsterCount := 0
		if err == nil {
			for _, p := range participants {
				if p.ParticipantType == models.ParticipantTypeMonster {
					monsterCount++
				}
			}
		}

		sceneDTO := &dto.SceneListDTO{
			ID:            scene.ID,
			Name:          scene.Name,
			Description:   scene.Description,
			Status:        string(scene.Status),
			PlayerCount:   scene.PlayerCount,
			MonstersCount: monsterCount,
			Experience:    scene.Experience,
			CreatedAt:     scene.CreatedAt,
			UpdatedAt:     scene.UpdatedAt,
		}
		sceneDTOs = append(sceneDTOs, sceneDTO)
	}

	return sceneDTOs, nil
}

// GetScene возвращает сцену по ID
func (s *BattleService) GetScene(ctx *gin.Context, sceneID uuid.UUID) (*dto.SceneResponseDTO, error) {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	participants, err := s.repo.GetSceneParticipants(ctx, sceneID)
	monsterCount := 0
	if err == nil {
		for _, p := range participants {
			if p.ParticipantType == models.ParticipantTypeMonster {
				monsterCount++
			}
		}
	}

	sceneDTO := &dto.SceneResponseDTO{
		ID:            scene.ID,
		Name:          scene.Name,
		Description:   scene.Description,
		Status:        string(scene.Status),
		CurrentTurn:   scene.CurrentTurnIndex,
		RoundNumber:   scene.RoundNumber,
		PlayerCount:   scene.PlayerCount,
		Experience:    scene.Experience,
		AccessStatus:  string(scene.AccessStatus),
		CreatedBy:     scene.CreatedBy,
		CreatedAt:     scene.CreatedAt.Unix(),
		UpdatedAt:     scene.UpdatedAt.Unix(),
		MonstersCount: monsterCount,
	}

	return sceneDTO, nil
}

// UpdateScene обновляет сцену
func (s *BattleService) UpdateScene(ctx *gin.Context, sceneID uuid.UUID, req *dto.SceneUpdateDTO, userID uuid.UUID) error {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return err
	}

	if scene.CreatedBy != userID {
		return fmt.Errorf("access denied")
	}

	if scene.Status == "" {
		scene.Status = models.SceneStatusPreparing
	}

	if scene.Status != models.SceneStatusPreparing {
		// В бою можно регулировать только публичность/название/описание
		if req.AccessStatus != nil {
			scene.AccessStatus = *req.AccessStatus
		}
		if req.Name != nil {
			scene.Name = *req.Name
		}
		if req.Description != nil {
			scene.Description = *req.Description
		}

		scene.UpdatedAt = time.Now()

		if err := s.repo.UpdateScene(ctx, scene); err != nil {
			return fmt.Errorf("failed to update scene: %w", err)
		}
		return nil
	}

	// ===== Статус PREPARING — можно менять поля подготовки =====

	if req.Name != nil {
		scene.Name = *req.Name
	}
	if req.Description != nil {
		scene.Description = *req.Description
	}
	if req.AccessStatus != nil {
		scene.AccessStatus = *req.AccessStatus
	}

	// Если статус не передали — всегда PREPARING
	if req.Status == nil || *req.Status == "" {
		scene.Status = models.SceneStatusPreparing
	} else {
		// Но статус в BATTLE, PAUSED, COMPLETED в UpdateScene запрещен
		if *req.Status == string(models.SceneStatusPreparing) {
			scene.Status = models.SceneStatusPreparing
		}
	}

	scene.UpdatedAt = time.Now()

	if err := s.repo.UpdateScene(ctx, scene); err != nil {
		return fmt.Errorf("failed to update scene: %w", err)
	}

	// Сброс кэша — только если сцена еще готовится
	s.cache.DeleteCachedBattleState(ctx, sceneID)
	return nil
}

// DeleteScene удаляет сцену
func (s *BattleService) DeleteScene(ctx *gin.Context, sceneID, userID uuid.UUID) error {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return err
	}

	if scene.CreatedBy != userID {
		return fmt.Errorf("access denied")
	}

	if err := s.repo.DeleteScene(ctx, sceneID); err != nil {
		return fmt.Errorf("failed to delete scene: %w", err)
	}

	s.cache.DeleteCachedBattleState(ctx, sceneID)
	return nil
}
