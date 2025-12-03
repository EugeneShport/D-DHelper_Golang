package service

import (
	"battle-service/internal/storage"
)

/*
	Основная структура и конструктор
*/

// BattleService основной сервис
type BattleService struct {
	repo        storage.BattleRepository
	cache       storage.BattleCache
	sheetClient storage.SheetClient
}

// NewBattleService конструктор
func NewBattleService(
	repo storage.BattleRepository,
	cache storage.BattleCache,
	sheetClient storage.SheetClient,
) *BattleService {
	return &BattleService{
		repo:        repo,
		cache:       cache,
		sheetClient: sheetClient,
	}
}
