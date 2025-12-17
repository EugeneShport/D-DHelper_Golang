// service/battle_service_test.go
package service

import (
	"battle-service/pkg/models"
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestNewBattleService - тест создания сервиса
func TestNewBattleService(t *testing.T) {
	service := NewBattleService(nil, nil, nil, nil)
	assert.NotNil(t, service)
	assert.IsType(t, &BattleService{}, service)
}

// TestDetermineWinner_PlayersWin - тест победы игроков
func TestDetermineWinner_PlayersWin(t *testing.T) {
	service := &BattleService{}

	t.Run("players alive, monsters dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 10, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "players", winner)
	})

	t.Run("players alive with low HP, monsters dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 1, Status: models.ActorActive},
				{HP: 0, Status: models.ActorUnconscious},
				{HP: 2, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorDead},
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "players", winner)
	})

	t.Run("players with various statuses but alive, monsters dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 5, Status: models.ActorActive},
				{HP: 0, Status: models.ActorUnconscious},
				{HP: 0, Status: models.ActorStunned},
				{HP: 3, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorDead},
				{CurrentHP: 0, Status: models.ActorDead},
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "players", winner)
	})
}

// TestDetermineWinner_MonstersWin - тест победы монстров
func TestDetermineWinner_MonstersWin(t *testing.T) {
	service := &BattleService{}

	t.Run("monsters alive, players dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 10, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "monsters", winner)
	})

	t.Run("monsters alive with low HP, players dead or unconscious", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorDead},
				{HP: 0, Status: models.ActorUnconscious},
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 1, Status: models.ActorActive},
				{CurrentHP: 2, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "monsters", winner)
	})

	t.Run("monsters with various statuses but alive, players dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorDead},
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 5, Status: models.ActorActive},
				{CurrentHP: 0, Status: models.ActorUnconscious},
				{CurrentHP: 3, Status: models.ActorPoisoned},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "monsters", winner)
	})
}

// TestDetermineWinner_Draw - тест ничьей
func TestDetermineWinner_Draw(t *testing.T) {
	service := &BattleService{}

	t.Run("both sides alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 10, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 10, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "draw", winner)
	})

	t.Run("both sides dead", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "draw", winner)
	})

	t.Run("empty instance", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players:  []models.PlayerInstance{},
			Monsters: []models.MonsterInstance{},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "draw", winner)
	})

	t.Run("mixed: some alive on both sides", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 5, Status: models.ActorActive},
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 3, Status: models.ActorActive},
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "draw", winner)
	})

	t.Run("players all unconscious but not dead, monsters alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorUnconscious},
				{HP: 0, Status: models.ActorUnconscious},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 5, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		// По текущей логике: HP=0 → playersAlive=false, monstersAlive=true → "monsters"
		assert.Equal(t, "monsters", winner)
	})

	t.Run("players alive, monsters unconscious", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 5, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorUnconscious},
			},
		}

		winner := service.DetermineWinner(instance)
		// По текущей логике: playersAlive=true, monstersAlive=false → "players"
		assert.Equal(t, "players", winner)
	})
}

// TestBattleService_SaveCombatResult - тест сохранения результата боя

// TestDetermineWinner_EdgeCases - тест граничных случаев
func TestDetermineWinner_EdgeCases(t *testing.T) {
	service := &BattleService{}

	t.Run("players fleeing but alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 5, Status: models.ActorFleeing}, // HP > 0 → жив
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 10, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=true (HP=5), monstersAlive=true → draw
		assert.Equal(t, "draw", winner)
	})

	t.Run("monsters poisoned but alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 15, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 5, Status: models.ActorPoisoned}, // HP > 0 → жив
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=true, monstersAlive=true → draw
		assert.Equal(t, "draw", winner)
	})

	t.Run("stunned actors on both sides", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 10, Status: models.ActorStunned}, // HP > 0 → жив
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 10, Status: models.ActorStunned}, // HP > 0 → жив
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=true, monstersAlive=true → draw
		assert.Equal(t, "draw", winner)
	})

	t.Run("zero HP but not dead status", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorUnconscious}, // HP=0 → не жив
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorUnconscious}, // HP=0 → не жив
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=false, monstersAlive=false → draw
		assert.Equal(t, "draw", winner)
	})

	t.Run("players fleeing with 0 HP", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorFleeing}, // HP=0 → не жив
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 10, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=false, monstersAlive=true → monsters
		assert.Equal(t, "monsters", winner)
	})
}

// TestBattleService_GetAllMonsters - тест получения всех монстров
func TestBattleService_GetAllMonsters(t *testing.T) {
	ctx := context.Background()
	service := &BattleService{}

	// Ожидаем панику из-за nil gateway
	assert.Panics(t, func() {
		_, _ = service.GetAllMonsters(ctx)
	})
}

// TestBattleService_GetMonsterByID - тест получения монстра по ID
func TestBattleService_GetMonsterByID(t *testing.T) {
	ctx := context.Background()
	service := &BattleService{}
	monsterID := uuid.New()

	// Ожидаем панику из-за nil gateway
	assert.Panics(t, func() {
		_, _ = service.GetMonsterByID(ctx, monsterID)
	})
}

// TestBattleService_SearchMonsters - тест поиска монстров
func TestBattleService_SearchMonsters(t *testing.T) {
	ctx := context.Background()
	service := &BattleService{}

	// Ожидаем панику из-за nil gateway
	assert.Panics(t, func() {
		_, _ = service.SearchMonsters(ctx, "goblin")
	})
}

// TestDetermineWinner_ComplexScenarios - тест сложных сценариев
func TestDetermineWinner_ComplexScenarios(t *testing.T) {
	service := &BattleService{}

	t.Run("multiple actors with mixed statuses", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 15, Status: models.ActorActive},     // Жив (HP>0)
				{HP: 0, Status: models.ActorDead},        // Мертв
				{HP: 3, Status: models.ActorPoisoned},    // Жив (HP>0)
				{HP: 0, Status: models.ActorUnconscious}, // Не жив (HP=0)
				{HP: 7, Status: models.ActorFleeing},     // Жив (HP>0)
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 12, Status: models.ActorActive}, // Жив
				{CurrentHP: 0, Status: models.ActorDead},    // Мертв
				{CurrentHP: 2, Status: models.ActorStunned}, // Жив (HP>0)
				{CurrentHP: 0, Status: models.ActorDead},    // Мертв
				{CurrentHP: 5, Status: models.ActorActive},  // Жив
			},
		}

		// Подсчет живых: игроки - 3 живых, монстры - 3 живых → draw
		winner := service.DetermineWinner(instance)
		assert.Equal(t, "draw", winner)
	})

	t.Run("only one player barely alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 1, Status: models.ActorActive}, // Едва жив
				{HP: 0, Status: models.ActorDead},
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 0, Status: models.ActorDead},
				{CurrentHP: 0, Status: models.ActorDead},
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "players", winner)
	})

	t.Run("only one monster barely alive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 0, Status: models.ActorDead},
				{HP: 0, Status: models.ActorDead},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 1, Status: models.ActorActive}, // Едва жив
				{CurrentHP: 0, Status: models.ActorDead},
			},
		}

		winner := service.DetermineWinner(instance)
		assert.Equal(t, "monsters", winner)
	})
}

// TestDetermineWinner_StatusDeadButHPPositive - тест когда статус "dead" но HP > 0
func TestDetermineWinner_StatusDeadButHPPositive(t *testing.T) {
	service := &BattleService{}

	t.Run("player dead status but HP positive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 10, Status: models.ActorDead}, // Статус dead, но HP>0 → не жив
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 5, Status: models.ActorActive},
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=false (status=dead), monstersAlive=true → monsters
		assert.Equal(t, "monsters", winner)
	})

	t.Run("monster dead status but HP positive", func(t *testing.T) {
		instance := &models.SceneInstance{
			Players: []models.PlayerInstance{
				{HP: 10, Status: models.ActorActive},
			},
			Monsters: []models.MonsterInstance{
				{CurrentHP: 5, Status: models.ActorDead}, // Статус dead, но HP>0 → не жив
			},
		}

		winner := service.DetermineWinner(instance)
		// playersAlive=true, monstersAlive=false (status=dead) → players
		assert.Equal(t, "players", winner)
	})
}
