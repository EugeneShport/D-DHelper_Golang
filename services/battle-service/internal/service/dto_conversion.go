/*
Вспомогательные методы конвертации между DTO и моделями
*/
package service

import (
	"time"

	"github.com/gin-gonic/gin"

	"battle-service/internal/dto"
	"battle-service/pkg/models"

	"github.com/google/uuid"
)

func (s *BattleService) buildBattleResponseDTO(ctx *gin.Context, scene *models.Scene, participants []*models.SceneParticipant) *dto.BattleResponseDTO {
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
		MonstersCount: 0,
	}

	var participantDTOs []*dto.ParticipantDTO
	for _, participant := range participants {
		participantDTO := &dto.ParticipantDTO{
			ID:              participant.ID,
			SceneID:         participant.SceneID,
			Type:            string(participant.ParticipantType),
			CurrentHP:       0,
			TemporaryHP:     participant.TemporaryHP,
			InitiativeOrder: participant.InitiativeOrder,
			InitiativeMod:   participant.InitiativeMod,
			StatusEffects:   []string(participant.StatusEffects),
			IsDead:          false,
			Name:            "",
			AC:              0,
		}

		if participant.ParticipantType == models.ParticipantTypeMonster && participant.MonsterSheetID != nil {
			monsterIDStr := participant.MonsterSheetID.String()
			participantDTO.MonsterSheetID = &monsterIDStr

			monster, err := s.gateway.GetMonster(ctx, *participant.MonsterSheetID)
			if err != nil {
				participantDTO.Name = "Удаленный монстр"
				participantDTO.CurrentHP = 0
				participantDTO.AC = 0
			} else {
				participantDTO.Name = monster.Name
				participantDTO.CurrentHP = models.Max(0, monster.MaxHP-participant.DamageTaken)
				participantDTO.AC = monster.AC
			}
			sceneDTO.MonstersCount++
		} else {
			participantDTO.PlayerName = &participant.PlayerName
			participantDTO.Name = participant.PlayerName
			participantDTO.CurrentHP = models.Max(0, 20-participant.DamageTaken)
			participantDTO.AC = 10
		}

		participantDTO.IsDead = participantDTO.CurrentHP <= 0
		participantDTOs = append(participantDTOs, participantDTO)
	}

	return &dto.BattleResponseDTO{
		Scene:            sceneDTO,
		Participants:     participantDTOs,
		CurrentTurnIndex: scene.CurrentTurnIndex,
	}
}

func (s *BattleService) convertParticipantsToDTO(ctx *gin.Context, participants []*models.SceneParticipant) []*dto.ParticipantDTO {
	var participantDTOs []*dto.ParticipantDTO
	for _, participant := range participants {
		participantDTO := &dto.ParticipantDTO{
			ID:              participant.ID,
			SceneID:         participant.SceneID,
			Type:            string(participant.ParticipantType),
			CurrentHP:       0,
			TemporaryHP:     participant.TemporaryHP,
			InitiativeOrder: participant.InitiativeOrder,
			InitiativeMod:   participant.InitiativeMod,
			StatusEffects:   []string(participant.StatusEffects),
			IsDead:          false,
			Name:            "",
			AC:              0,
		}

		if participant.ParticipantType == models.ParticipantTypeMonster && participant.MonsterSheetID != nil {
			monsterIDStr := participant.MonsterSheetID.String()
			participantDTO.MonsterSheetID = &monsterIDStr

			monster, err := s.gateway.GetMonster(ctx, *participant.MonsterSheetID)
			if err != nil {
				participantDTO.Name = "Удаленный монстр"
				participantDTO.CurrentHP = 0
				participantDTO.AC = 0
			} else {
				participantDTO.Name = monster.Name
				participantDTO.CurrentHP = models.Max(0, monster.MaxHP-participant.DamageTaken)
				participantDTO.AC = monster.AC
			}
		} else {
			participantDTO.PlayerName = &participant.PlayerName
			participantDTO.Name = participant.PlayerName
			participantDTO.CurrentHP = models.Max(0, 20-participant.DamageTaken)
			participantDTO.AC = 10
		}

		participantDTO.IsDead = participantDTO.CurrentHP <= 0
		participantDTOs = append(participantDTOs, participantDTO)
	}

	return participantDTOs
}

func (s *BattleService) convertToBattleResponseDTO(battleState *models.BattleState) *dto.BattleResponseDTO {
	sceneDTO := &dto.SceneResponseDTO{
		ID:            battleState.Scene.ID,
		Name:          battleState.Scene.Name,
		Description:   battleState.Scene.Description,
		Status:        string(battleState.Scene.Status),
		CurrentTurn:   battleState.Scene.CurrentTurnIndex,
		RoundNumber:   battleState.Scene.RoundNumber,
		PlayerCount:   battleState.Scene.PlayerCount,
		Experience:    battleState.Scene.Experience,
		AccessStatus:  string(battleState.Scene.AccessStatus),
		CreatedBy:     battleState.Scene.CreatedBy,
		CreatedAt:     battleState.Scene.CreatedAt.Unix(),
		UpdatedAt:     battleState.Scene.UpdatedAt.Unix(),
		MonstersCount: 0,
	}

	var participantDTOs []*dto.ParticipantDTO
	for _, participant := range battleState.Participants {
		participantDTO := &dto.ParticipantDTO{
			ID:              participant.ID,
			SceneID:         participant.SceneID,
			Type:            string(participant.ParticipantType),
			CurrentHP:       0,
			TemporaryHP:     participant.TemporaryHP,
			InitiativeOrder: participant.InitiativeOrder,
			InitiativeMod:   participant.InitiativeMod,
			StatusEffects:   []string(participant.StatusEffects),
			IsDead:          false,
			Name:            "",
			AC:              0,
		}

		if participant.ParticipantType == models.ParticipantTypeMonster {
			sceneDTO.MonstersCount++
		}

		participantDTOs = append(participantDTOs, participantDTO)
	}

	return &dto.BattleResponseDTO{
		Scene:            sceneDTO,
		Participants:     participantDTOs,
		CurrentTurnIndex: battleState.CurrentTurnIndex,
	}
}

func (s *BattleService) convertToBattleState(battleDTO *dto.BattleResponseDTO) *models.BattleState {
	scene := &models.Scene{
		ID:               battleDTO.Scene.ID,
		Name:             battleDTO.Scene.Name,
		Description:      battleDTO.Scene.Description,
		Status:           models.SceneStatus(battleDTO.Scene.Status),
		CurrentTurnIndex: battleDTO.Scene.CurrentTurn,
		RoundNumber:      battleDTO.Scene.RoundNumber,
		PlayerCount:      battleDTO.Scene.PlayerCount,
		Experience:       battleDTO.Scene.Experience,
		AccessStatus:     models.AccessStatus(battleDTO.Scene.AccessStatus),
		CreatedBy:        battleDTO.Scene.CreatedBy,
		CreatedAt:        time.Unix(battleDTO.Scene.CreatedAt, 0),
		UpdatedAt:        time.Unix(battleDTO.Scene.UpdatedAt, 0),
	}

	var participants []*models.SceneParticipant
	for _, participantDTO := range battleDTO.Participants {
		participant := &models.SceneParticipant{
			ID:              participantDTO.ID,
			SceneID:         participantDTO.SceneID,
			ParticipantType: models.ParticipantType(participantDTO.Type),
			PlayerName:      "",
			DamageTaken:     0,
			TemporaryHP:     participantDTO.TemporaryHP,
			InitiativeOrder: participantDTO.InitiativeOrder,
			InitiativeMod:   participantDTO.InitiativeMod,
			StatusEffects:   models.StringSlice(participantDTO.StatusEffects),
		}

		if participantDTO.MonsterSheetID != nil {
			monsterID, _ := uuid.Parse(*participantDTO.MonsterSheetID)
			participant.MonsterSheetID = &monsterID
		} else if participantDTO.PlayerName != nil {
			participant.PlayerName = *participantDTO.PlayerName
		}

		participants = append(participants, participant)
	}

	return &models.BattleState{
		Scene:            scene,
		Participants:     participants,
		CurrentTurnIndex: battleDTO.CurrentTurnIndex,
	}
}
