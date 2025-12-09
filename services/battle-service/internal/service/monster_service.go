/*
Методы работы с монстрами (GetAllMonsters, SearchMonsters)
*/
package service

import (
	"fmt"
	"github.com/gin-gonic/gin"

	"battle-service/internal/dto"

	"github.com/google/uuid"
)

// GetAllMonsters возвращает всех монстров (прокси к sheet)
func (s *BattleService) GetAllMonsters(ctx *gin.Context) ([]*dto.MonsterInfoDTO, error) {
	monsters, err := s.gateway.GetAllMonsters(ctx)
	if err != nil {
		return nil, err
	}

	var monsterDTOs []*dto.MonsterInfoDTO
	for _, monster := range monsters {
		idStr := monster.ID.String()
		if monster.ID == uuid.Nil {
			idStr = ""
		}
		monsterDTO := &dto.MonsterInfoDTO{
			ID:          idStr,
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
		}
		monsterDTOs = append(monsterDTOs, monsterDTO)
	}

	return monsterDTOs, nil
}

// GetMonsterByID возвращает монстра по ID  (прокси к sheet)
func (s *BattleService) GetMonsterByID(ctx *gin.Context, monsterID uuid.UUID) (*dto.MonsterInfoDTO, error) {
	monster, err := s.gateway.GetMonster(ctx, monsterID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch monster from gateway: %w", err)
	}

	return &dto.MonsterInfoDTO{
		ID:          monster.ID.String(),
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
	}, nil
}

// SearchMonsters ищет монстров
func (s *BattleService) SearchMonsters(ctx *gin.Context, query string) ([]*dto.MonsterInfoDTO, error) {
	monsters, err := s.gateway.SearchMonsters(ctx, query)
	if err != nil {
		return nil, err
	}

	var monsterDTOs []*dto.MonsterInfoDTO
	for _, monster := range monsters {
		idStr := monster.ID.String()
		if monster.ID == uuid.Nil {
			idStr = ""
		}
		monsterDTO := &dto.MonsterInfoDTO{
			ID:          idStr,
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
		}
		monsterDTOs = append(monsterDTOs, monsterDTO)
	}

	return monsterDTOs, nil
}
