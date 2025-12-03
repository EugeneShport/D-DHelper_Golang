/*
Методы работы с монстрами (GetAllMonsters, SearchMonsters)
*/
package service

import (
	"context"

	"battle-service/internal/dto"

	"github.com/google/uuid"
)

// GetAllMonsters возвращает всех монстров (прокси к sheet)
func (s *BattleService) GetAllMonsters(ctx context.Context) ([]*dto.MonsterInfoDTO, error) {
	monsters, err := s.sheetClient.GetAllMonsters(ctx)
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

// SearchMonsters ищет монстров
func (s *BattleService) SearchMonsters(ctx context.Context, query string) ([]*dto.MonsterInfoDTO, error) {
	monsters, err := s.sheetClient.SearchMonsters(ctx, query)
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
