/*
Методы по участникам (GetParticipants, UpdateHP)
*/
package service

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"

	"battle-service/internal/dto"

	"github.com/google/uuid"
)

// GetParticipants возвращает участников сцены (с проверкой доступа)
func (s *BattleService) GetParticipants(ctx *gin.Context, sceneID uuid.UUID, userID uuid.UUID) ([]*dto.ParticipantDTO, error) {
	scene, err := s.repo.GetScene(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	if scene.CreatedBy != userID && scene.AccessStatus == "private" {
		return nil, fmt.Errorf("access denied")
	}

	participants, err := s.repo.GetSceneParticipants(ctx, sceneID)
	if err != nil {
		return nil, err
	}

	return s.convertParticipantsToDTO(ctx, participants), nil
}

// UpdateParticipantHP обновляет HP участника
func (s *BattleService) UpdateParticipantHP(ctx context.Context, participantID uuid.UUID, hp int, userID uuid.UUID) error {
	participant, err := s.repo.GetParticipant(ctx, participantID)
	if err != nil {
		return err
	}

	scene, err := s.repo.GetScene(ctx, participant.SceneID)
	if err != nil {
		return err
	}

	if scene.CreatedBy != userID {
		return fmt.Errorf("access denied")
	}

	if err := s.repo.UpdateParticipantHP(ctx, participantID, hp); err != nil {
		return fmt.Errorf("failed to update participant HP: %w", err)
	}

	s.cache.DeleteCachedBattleState(ctx, participant.SceneID)
	return nil
}
