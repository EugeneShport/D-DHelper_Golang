// service/instance_service_test.go
package service

import (
	"battle-service/pkg/models"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBuildTurnOrder - тест функции построения порядка хода

// TestBuildTurnOrder_SameInitiative - тест при одинаковой инициативе
func TestBuildTurnOrder_SameInitiative(t *testing.T) {
	// Arrange
	players := []models.PlayerInstance{
		{
			ID:         "player-1",
			Initiative: 15,
		},
	}

	monsters := []models.MonsterInstance{
		{
			ID:         "monster-1",
			Initiative: 15,
		},
	}

	// Act
	turnOrder := buildTurnOrder(players, monsters)

	// Assert
	assert.Len(t, turnOrder, 2)
	// При одинаковой инициативе сохраняется порядок добавления: игроки, потом монстры
	assert.Equal(t, "player-1", turnOrder[0])
	assert.Equal(t, "monster-1", turnOrder[1])
}

// TestNewSceneInstance - тест создания нового экземпляра сцены

// TestBattleService_DetermineWinner - тест определения победителя
func TestBattleService_DetermineWinner(t *testing.T) {
	// Arrange
	service := &BattleService{}

	// Сценарий 1: Победа игроков
	instance1 := &models.SceneInstance{
		Players: []models.PlayerInstance{
			{HP: 10, Status: models.ActorActive},
			{HP: 5, Status: models.ActorActive},
		},
		Monsters: []models.MonsterInstance{
			{CurrentHP: 0, Status: models.ActorDead},
			{CurrentHP: 0, Status: models.ActorDead},
		},
	}

	// Сценарий 2: Победа монстров
	instance2 := &models.SceneInstance{
		Players: []models.PlayerInstance{
			{HP: 0, Status: models.ActorDead},
			{HP: 0, Status: models.ActorDead},
		},
		Monsters: []models.MonsterInstance{
			{CurrentHP: 10, Status: models.ActorActive},
			{CurrentHP: 5, Status: models.ActorActive},
		},
	}

	// Сценарий 3: Ничья (оба живы)
	instance3 := &models.SceneInstance{
		Players: []models.PlayerInstance{
			{HP: 10, Status: models.ActorActive},
		},
		Monsters: []models.MonsterInstance{
			{CurrentHP: 10, Status: models.ActorActive},
		},
	}

	// Сценарий 4: Ничья (оба мертвы)
	instance4 := &models.SceneInstance{
		Players: []models.PlayerInstance{
			{HP: 0, Status: models.ActorDead},
		},
		Monsters: []models.MonsterInstance{
			{CurrentHP: 0, Status: models.ActorDead},
		},
	}

	// Act & Assert
	winner1 := service.DetermineWinner(instance1)
	assert.Equal(t, "players", winner1)

	winner2 := service.DetermineWinner(instance2)
	assert.Equal(t, "monsters", winner2)

	winner3 := service.DetermineWinner(instance3)
	assert.Equal(t, "draw", winner3)

	winner4 := service.DetermineWinner(instance4)
	assert.Equal(t, "draw", winner4)
}

// Вспомогательные функции
func intPtrScene(i int) *int {
	return &i
}

func stringPtrScene(s string) *string {
	return &s
}
