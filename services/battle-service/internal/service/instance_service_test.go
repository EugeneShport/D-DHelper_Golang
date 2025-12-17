// service/instance_service_integration_test.go
package service

import (
	"battle-service/internal/dto"
	"battle-service/pkg/models"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==================== IN-MEMORY IMPLEMENTATIONS ====================

// inMemorySceneRepo - реализация SceneRepoInterface в памяти
type inMemorySceneRepo struct {
	mu               sync.RWMutex
	templates        map[uuid.UUID]*models.SceneTemplate
	templateMonsters map[uuid.UUID][]models.SceneTemplateMonster
}

func newInMemorySceneRepo() *inMemorySceneRepo {
	return &inMemorySceneRepo{
		templates:        make(map[uuid.UUID]*models.SceneTemplate),
		templateMonsters: make(map[uuid.UUID][]models.SceneTemplateMonster),
	}
}

func (r *inMemorySceneRepo) CreateSceneTemplate(ctx context.Context, template *models.SceneTemplate, monsters []models.SceneTemplateMonster) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.templates[template.ID] = template
	r.templateMonsters[template.ID] = monsters
	return nil
}

func (r *inMemorySceneRepo) UpdateSceneTemplate(ctx context.Context, id uuid.UUID, updates map[string]interface{}, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tpl, ok := r.templates[id]
	if !ok || tpl.CreatedBy != userID {
		return fmt.Errorf("not found or permission denied")
	}

	// Применяем обновления (упрощенно)
	if name, ok := updates["name"].(string); ok {
		tpl.Name = name
	}
	if desc, ok := updates["description"].(string); ok {
		tpl.Description = desc
	}

	return nil
}

func (r *inMemorySceneRepo) DeleteSceneTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tpl, ok := r.templates[id]
	if !ok || tpl.CreatedBy != userID {
		return fmt.Errorf("not found or permission denied")
	}

	delete(r.templates, id)
	delete(r.templateMonsters, id)
	return nil
}

func (r *inMemorySceneRepo) GetSceneTemplateByID(ctx context.Context, id uuid.UUID, requester uuid.UUID) (*models.SceneTemplate, []models.SceneTemplateMonster, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tpl, ok := r.templates[id]
	if !ok {
		return nil, nil, fmt.Errorf("not found")
	}

	// Проверка доступа
	if tpl.AccessStatus == models.AccessPrivate && tpl.CreatedBy != requester {
		return nil, nil, fmt.Errorf("access denied")
	}

	monsters := r.templateMonsters[id]
	if monsters == nil {
		monsters = []models.SceneTemplateMonster{}
	}

	return tpl, monsters, nil
}

func (r *inMemorySceneRepo) GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []dto.SceneTemplateListDTO
	for _, tpl := range r.templates {
		if tpl.CreatedBy == userID {
			monsters := r.templateMonsters[tpl.ID]
			exp := 0
			for _, m := range monsters {
				exp += m.Experience * m.Count
			}

			result = append(result, dto.SceneTemplateListDTO{
				ID:            tpl.ID,
				Name:          tpl.Name,
				Description:   tpl.Description,
				MaxPlayers:    tpl.MaxPlayers,
				MonstersCount: len(monsters),
				Experience:    exp,
				CreatedAt:     tpl.CreatedAt,
				UpdatedAt:     tpl.UpdatedAt,
			})
		}
	}

	return result, nil
}

func (r *inMemorySceneRepo) ListAvailableSceneTemplates(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []dto.SceneTemplateListDTO
	for _, tpl := range r.templates {
		if tpl.AccessStatus == models.AccessPublic || tpl.CreatedBy == userID {
			monsters := r.templateMonsters[tpl.ID]
			exp := 0
			for _, m := range monsters {
				exp += m.Experience * m.Count
			}

			result = append(result, dto.SceneTemplateListDTO{
				ID:            tpl.ID,
				Name:          tpl.Name,
				Description:   tpl.Description,
				MaxPlayers:    tpl.MaxPlayers,
				MonstersCount: len(monsters),
				Experience:    exp,
				CreatedAt:     tpl.CreatedAt,
				UpdatedAt:     tpl.UpdatedAt,
			})
		}
	}

	return result, nil
}

// inMemoryInstanceRepo - реализация InstanceRepoInterface в памяти
type inMemoryInstanceRepo struct {
	mu        sync.RWMutex
	instances map[uuid.UUID]*models.SceneInstance
}

func newInMemoryInstanceRepo() *inMemoryInstanceRepo {
	return &inMemoryInstanceRepo{
		instances: make(map[uuid.UUID]*models.SceneInstance),
	}
}

func (r *inMemoryInstanceRepo) CreateSceneInstance(ctx context.Context, instance *models.SceneInstance, userId uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.instances[instance.ID] = instance
	return nil
}

func (r *inMemoryInstanceRepo) GetSceneInstanceByID(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	inst, ok := r.instances[instanceID]
	if !ok {
		return nil, fmt.Errorf("instance not found")
	}

	return inst, nil
}

func (r *inMemoryInstanceRepo) GetInstanceByActorID(ctx context.Context, actorID string) (*models.SceneInstance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, inst := range r.instances {
		for _, player := range inst.Players {
			if player.ID == actorID {
				return inst, nil
			}
		}
		for _, monster := range inst.Monsters {
			if monster.ID == actorID {
				return inst, nil
			}
		}
	}

	return nil, fmt.Errorf("actor not found")
}

func (r *inMemoryInstanceRepo) FinishSceneInstance(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	inst, ok := r.instances[id]
	if !ok {
		return fmt.Errorf("instance not found")
	}

	inst.Status = models.InstanceFinished
	inst.UpdatedAt = time.Now()
	return nil
}

func (r *inMemoryInstanceRepo) UpdateSceneInstance(ctx context.Context, inst *models.SceneInstance) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.instances[inst.ID]; !ok {
		return fmt.Errorf("instance not found")
	}

	inst.UpdatedAt = time.Now()
	r.instances[inst.ID] = inst
	return nil
}

func (r *inMemoryInstanceRepo) DeleteInstance(ctx context.Context, instanceID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.instances, instanceID)
	return nil
}

func (r *inMemoryInstanceRepo) SetPlayers(ctx context.Context, instanceID uuid.UUID, players []models.PlayerInstance) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	inst, ok := r.instances[instanceID]
	if !ok {
		return fmt.Errorf("instance not found")
	}

	inst.Players = players
	inst.UpdatedAt = time.Now()
	return nil
}

// inMemoryCombatRepo - реализация CombatRepoInterface в памяти
type inMemoryCombatRepo struct {
	mu      sync.RWMutex
	results map[uuid.UUID]*models.CombatResult
}

func newInMemoryCombatRepo() *inMemoryCombatRepo {
	return &inMemoryCombatRepo{
		results: make(map[uuid.UUID]*models.CombatResult),
	}
}

func (r *inMemoryCombatRepo) SaveCombatResult(ctx context.Context, result *models.CombatResult) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.results[result.InstanceID] = result
	return nil
}

func (r *inMemoryCombatRepo) GetCombatResult(ctx context.Context, instanceID uuid.UUID) (*models.CombatResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result, ok := r.results[instanceID]
	if !ok {
		return nil, fmt.Errorf("result not found")
	}

	return result, nil
}

// inMemoryCache - реализация Cache в памяти
type inMemoryCache struct {
	mu          sync.RWMutex
	instances   map[uuid.UUID]*models.SceneInstance
	templates   map[uuid.UUID]*models.SceneTemplate
	turnBuffers map[uuid.UUID][]byte
}

func newInMemoryCache() *inMemoryCache {
	return &inMemoryCache{
		instances:   make(map[uuid.UUID]*models.SceneInstance),
		templates:   make(map[uuid.UUID]*models.SceneTemplate),
		turnBuffers: make(map[uuid.UUID][]byte),
	}
}

func (c *inMemoryCache) SaveRuntimeInstance(ctx context.Context, inst *models.SceneInstance) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.instances[inst.ID] = inst
	return nil
}

func (c *inMemoryCache) GetCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	inst, ok := c.instances[instanceID]
	if !ok {
		return nil, nil // Не ошибка, просто нет в кэше
	}

	return inst, nil
}

func (c *inMemoryCache) DeleteCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.instances, instanceID)
	return nil
}

func (c *inMemoryCache) CacheSceneTemplate(ctx context.Context, tmpl *models.SceneTemplate) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.templates[tmpl.ID] = tmpl
	return nil
}

func (c *inMemoryCache) GetCachedSceneTemplate(ctx context.Context, templateID uuid.UUID) (*models.SceneTemplate, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	tmpl, ok := c.templates[templateID]
	if !ok {
		return nil, nil
	}

	return tmpl, nil
}

func (c *inMemoryCache) CacheTurnBuffer(ctx context.Context, instanceID uuid.UUID, data any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	serialized, err := json.Marshal(data)
	if err != nil {
		return err
	}

	c.turnBuffers[instanceID] = serialized
	return nil
}

func (c *inMemoryCache) GetTurnBuffer(ctx context.Context, instanceID uuid.UUID, dest any) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data, ok := c.turnBuffers[instanceID]
	if !ok {
		return nil // Не ошибка
	}

	return json.Unmarshal(data, dest)
}

func (c *inMemoryCache) ClearTurnBuffer(ctx context.Context, instanceID uuid.UUID) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.turnBuffers, instanceID)
	return nil
}

// inMemoryBattleService - реализация BattleServiceInterface в памяти
type inMemoryBattleService struct{}

func newInMemoryBattleService() *inMemoryBattleService {
	return &inMemoryBattleService{}
}

func (s *inMemoryBattleService) CalculateCombatResult(ctx context.Context, instanceID uuid.UUID, userID uuid.UUID) (*models.CombatResult, error) {
	return &models.CombatResult{
		ID:        uuid.New(),
		Winner:    "draw",
		CreatedAt: time.Now(),
	}, nil
}

func (s *inMemoryBattleService) SaveCombatResult(ctx context.Context, instance *models.SceneInstance, userID uuid.UUID) (*models.CombatResult, error) {
	data, _ := json.Marshal(instance)
	return &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: instance.ID,
		TemplateID: instance.TemplateID,
		CreatedBy:  userID,
		Summary:    data,
		CreatedAt:  time.Now(),
	}, nil
}

// ==================== ИНТЕГРАЦИОННЫЕ ТЕСТЫ ====================

func TestInstanceService_Integration_NewSceneInstance(t *testing.T) {
	service := &InstanceService{}

	tests := []struct {
		name     string
		template *models.SceneTemplate
		monsters []models.SceneTemplateMonster
		input    dto.ActivateSceneDTO
		userID   uuid.UUID
		validate func(t *testing.T, instance *models.SceneInstance)
	}{
		{
			name: "basic creation",
			template: &models.SceneTemplate{
				ID:        uuid.New(),
				Name:      "Test Template",
				CreatedBy: uuid.New(),
			},
			monsters: []models.SceneTemplateMonster{
				{Name: "Goblin", MaxHP: 7, AC: 15, Experience: 50, Count: 2},
			},
			input: dto.ActivateSceneDTO{
				Players: []dto.PlayerInitDTO{
					{Name: "Player 1", HP: 30, Note: "Test"},
				},
			},
			userID: uuid.New(),
			validate: func(t *testing.T, instance *models.SceneInstance) {
				assert.Equal(t, models.InstanceActive, instance.Status)
				assert.Equal(t, 1, instance.RoundNumber)
				assert.Equal(t, 0, instance.CurrentTurn)
				assert.Len(t, instance.Players, 1)
				assert.Len(t, instance.Monsters, 2)
				assert.Equal(t, "Player 1", instance.Players[0].Name)
				assert.Equal(t, 30, instance.Players[0].HP)
				assert.Equal(t, "Test", instance.Players[0].Notes)
			},
		},
		{
			name:     "no players",
			template: &models.SceneTemplate{ID: uuid.New()},
			monsters: []models.SceneTemplateMonster{{Name: "Goblin", Count: 1}},
			input:    dto.ActivateSceneDTO{Players: []dto.PlayerInitDTO{}},
			userID:   uuid.New(),
			validate: func(t *testing.T, instance *models.SceneInstance) {
				assert.Len(t, instance.Players, 0)
				assert.Len(t, instance.Monsters, 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance := service.NewSceneInstance(tt.template, tt.monsters, tt.input, tt.userID)
			require.NotNil(t, instance)
			tt.validate(t, instance)
		})
	}
}

func TestInstanceService_Integration_ActivateScene(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		setup      func() (*InstanceService, uuid.UUID, uuid.UUID)
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "successful activation",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				sceneRepo := newInMemorySceneRepo()
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				templateID := uuid.New()
				userID := uuid.New()

				// Создаем template
				sceneRepo.templates[templateID] = &models.SceneTemplate{
					ID:           templateID,
					Name:         "Test Template",
					AccessStatus: models.AccessPublic,
					CreatedBy:    userID,
				}
				sceneRepo.templateMonsters[templateID] = []models.SceneTemplateMonster{
					{Name: "Goblin", Count: 2, MaxHP: 10},
				}

				service := NewInstanceService(
					instanceRepo,
					newInMemoryCombatRepo(),
					sceneRepo,
					cache,
					newInMemoryBattleService(),
				)

				return service, templateID, userID
			},
			wantError: false,
		},
		{
			name: "template not found",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				service := NewInstanceService(
					newInMemoryInstanceRepo(),
					newInMemoryCombatRepo(),
					newInMemorySceneRepo(), // Пустой репозиторий
					newInMemoryCache(),
					newInMemoryBattleService(),
				)
				return service, uuid.New(), uuid.New()
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "not found")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, templateID, userID := tt.setup()

			input := dto.ActivateSceneDTO{
				Players: []dto.PlayerInitDTO{
					{Name: "Player", HP: 20},
				},
			}

			instanceID, err := service.ActivateScene(ctx, templateID, userID, input)

			if tt.wantError {
				assert.Error(t, err)
				if tt.errorCheck != nil {
					tt.errorCheck(t, err)
				}
			} else {
				assert.NoError(t, err)
				assert.NotEqual(t, uuid.Nil, instanceID)
			}
		})
	}
}

func TestInstanceService_Integration_SetInitiative(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setup     func() (*InstanceService, uuid.UUID, uuid.UUID)
		input     dto.InitiativeDTO
		wantError bool
	}{
		{
			name: "successful initiative set",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				// Создаем instance без инициативы
				instance := &models.SceneInstance{
					ID:         instanceID,
					TemplateID: uuid.New(),
					CreatedBy:  userID,
					Status:     models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
						{ID: "player-2", Name: "Player 2"},
					},
					Monsters: []models.MonsterInstance{
						{ID: "monster-1", Name: "Goblin", CurrentHP: 10},
					},
				}

				instanceRepo.instances[instanceID] = instance
				cache.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			input: dto.InitiativeDTO{
				Actors: []struct {
					ID         string `json:"id"`
					Initiative int    `json:"initiative"`
				}{
					{ID: "player-1", Initiative: 15},
					{ID: "player-2", Initiative: 20},
					{ID: "monster-1", Initiative: 18},
				},
			},
			wantError: false,
		},
		{
			name: "missing actor initiative",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				instance := &models.SceneInstance{
					ID:        instanceID,
					CreatedBy: userID,
					Status:    models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
					},
				}

				instanceRepo.instances[instanceID] = instance
				cache.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			input: dto.InitiativeDTO{
				Actors: []struct {
					ID         string `json:"id"`
					Initiative int    `json:"initiative"`
				}{
					// Не указываем инициативу для player-1
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, instanceID, userID := tt.setup()

			err := service.SetInitiative(ctx, instanceID, userID, tt.input)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				// Проверяем что инициатива установлена
				instance, err := service.instanceRepo.GetSceneInstanceByID(ctx, instanceID)
				require.NoError(t, err)
				require.NotNil(t, instance)

				assert.NotEmpty(t, instance.TurnOrder)
				assert.Len(t, instance.TurnOrder, 3)

				// Проверяем порядок (убывание инициативы)
				for _, actor := range tt.input.Actors {
					if actor.ID == "player-1" {
						assert.Equal(t, 15, instance.Players[0].Initiative)
					} else if actor.ID == "player-2" {
						assert.Equal(t, 20, instance.Players[1].Initiative)
					} else if actor.ID == "monster-1" {
						assert.Equal(t, 18, instance.Monsters[0].Initiative)
					}
				}
			}
		})
	}
}

func TestInstanceService_Integration_NextTurn(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setup     func() (*InstanceService, uuid.UUID, uuid.UUID)
		wantError bool
		validate  func(t *testing.T, instance *models.SceneInstance)
	}{
		{
			name: "next turn within round",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				// Создаем instance с установленной инициативой
				instance := &models.SceneInstance{
					ID:          instanceID,
					CreatedBy:   userID,
					Status:      models.InstanceActive,
					RoundNumber: 1,
					CurrentTurn: 0,
					TurnOrder:   []string{"player-1", "player-2", "monster-1"},
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1", Initiative: 20},
						{ID: "player-2", Name: "Player 2", Initiative: 15},
					},
					Monsters: []models.MonsterInstance{
						{ID: "monster-1", Name: "Goblin", Initiative: 10},
					},
				}

				cache.instances[instanceID] = instance

				service := NewInstanceService(
					newInMemoryInstanceRepo(),
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			wantError: false,
			validate: func(t *testing.T, instance *models.SceneInstance) {
				assert.Equal(t, 1, instance.CurrentTurn) // Перешли на следующий ход
				assert.Equal(t, 1, instance.RoundNumber) // Раунд не изменился
			},
		},
		{
			name: "end of round",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				// Последний ход в раунде
				instance := &models.SceneInstance{
					ID:          instanceID,
					CreatedBy:   userID,
					Status:      models.InstanceActive,
					RoundNumber: 1,
					CurrentTurn: 2, // Последний индекс
					TurnOrder:   []string{"player-1", "player-2", "monster-1"},
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
						{ID: "player-2", Name: "Player 2"},
					},
					Monsters: []models.MonsterInstance{
						{ID: "monster-1", Name: "Goblin"},
					},
				}

				instanceRepo.instances[instanceID] = instance
				cache.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			wantError: false,
			validate: func(t *testing.T, instance *models.SceneInstance) {
				assert.Equal(t, 0, instance.CurrentTurn) // Сбросилось на начало
				assert.Equal(t, 2, instance.RoundNumber) // Раунд увеличился
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, instanceID, userID := tt.setup()

			instance, err := service.NextTurn(ctx, instanceID, userID)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, instance)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, instance)

				if tt.validate != nil {
					tt.validate(t, instance)
				}
			}
		})
	}
}

func TestInstanceService_Integration_UpdateActor(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setup     func() (*InstanceService, uuid.UUID)
		input     dto.UpdateActorDTO
		wantError bool
	}{
		{
			name: "update player HP",
			setup: func() (*InstanceService, uuid.UUID) {
				cache := newInMemoryCache()

				instanceID := uuid.New()

				instance := &models.SceneInstance{
					ID:     instanceID,
					Status: models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1", HP: 30},
					},
					Monsters: []models.MonsterInstance{
						{ID: "monster-1", Name: "Goblin", CurrentHP: 10},
					},
				}

				cache.instances[instanceID] = instance

				service := NewInstanceService(
					nil,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID
			},
			input: dto.UpdateActorDTO{
				ID: "player-1",
				HP: intPtr(15),
			},
			wantError: false,
		},
		{
			name: "update monster HP",
			setup: func() (*InstanceService, uuid.UUID) {
				cache := newInMemoryCache()

				instanceID := uuid.New()

				instance := &models.SceneInstance{
					ID:     instanceID,
					Status: models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1", HP: 30},
					},
					Monsters: []models.MonsterInstance{
						{ID: "monster-1", Name: "Goblin", CurrentHP: 10},
					},
				}

				cache.instances[instanceID] = instance

				service := NewInstanceService(
					nil,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID
			},
			input: dto.UpdateActorDTO{
				ID: "monster-1",
				HP: intPtr(5),
			},
			wantError: false,
		},
		{
			name: "actor not found",
			setup: func() (*InstanceService, uuid.UUID) {
				cache := newInMemoryCache()

				instanceID := uuid.New()

				instance := &models.SceneInstance{
					ID:     instanceID,
					Status: models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
					},
				}

				cache.instances[instanceID] = instance

				service := NewInstanceService(
					nil,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID
			},
			input: dto.UpdateActorDTO{
				ID: "non-existent",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, instanceID := tt.setup()

			err := service.UpdateActor(ctx, instanceID, tt.input)

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestInstanceService_Integration_GetSceneInstance(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setup     func() (*InstanceService, uuid.UUID)
		wantError bool
	}{
		{
			name: "get from cache",
			setup: func() (*InstanceService, uuid.UUID) {
				cache := newInMemoryCache()
				instanceRepo := newInMemoryInstanceRepo()

				instanceID := uuid.New()

				instance := &models.SceneInstance{
					ID:     instanceID,
					Status: models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
					},
				}

				cache.instances[instanceID] = instance
				// instanceRepo пустой

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID
			},
			wantError: false,
		},
		{
			name: "get from repo when not in cache",
			setup: func() (*InstanceService, uuid.UUID) {
				cache := newInMemoryCache() // Пустой кэш
				instanceRepo := newInMemoryInstanceRepo()

				instanceID := uuid.New()

				instance := &models.SceneInstance{
					ID:     instanceID,
					Status: models.InstanceActive,
					Players: []models.PlayerInstance{
						{ID: "player-1", Name: "Player 1"},
					},
				}

				instanceRepo.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, instanceID := tt.setup()

			instance, err := service.GetSceneInstance(ctx, instanceID)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, instance)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, instance)
				assert.Equal(t, instanceID, instance.ID)
			}
		})
	}
}

func TestInstanceService_Integration_PauseAndFinish(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		setup     func() (*InstanceService, uuid.UUID, uuid.UUID)
		action    string // "pause" or "finish"
		wantError bool
	}{
		{
			name: "pause instance",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				instance := &models.SceneInstance{
					ID:        instanceID,
					CreatedBy: userID,
					Status:    models.InstanceActive,
					Players:   []models.PlayerInstance{{ID: "player-1"}},
				}

				instanceRepo.instances[instanceID] = instance
				cache.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			action:    "pause",
			wantError: false,
		},
		{
			name: "finish instance",
			setup: func() (*InstanceService, uuid.UUID, uuid.UUID) {
				instanceRepo := newInMemoryInstanceRepo()
				cache := newInMemoryCache()

				instanceID := uuid.New()
				userID := uuid.New()

				instance := &models.SceneInstance{
					ID:        instanceID,
					CreatedBy: userID,
					Status:    models.InstanceActive,
					Players:   []models.PlayerInstance{{ID: "player-1"}},
				}

				instanceRepo.instances[instanceID] = instance
				cache.instances[instanceID] = instance

				service := NewInstanceService(
					instanceRepo,
					nil,
					nil,
					cache,
					nil,
				)

				return service, instanceID, userID
			},
			action:    "finish",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, instanceID, userID := tt.setup()

			var err error
			switch tt.action {
			case "pause":
				err = service.PauseInstance(ctx, instanceID)
			case "finish":
				err = service.FinishInstance(ctx, instanceID, userID)
			}

			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				// Проверяем изменение статуса
				instance, err := service.instanceRepo.GetSceneInstanceByID(ctx, instanceID)
				require.NoError(t, err)

				if tt.action == "pause" {
					assert.Equal(t, models.InstancePaused, instance.Status)
				} else if tt.action == "finish" {
					assert.Equal(t, models.InstanceFinished, instance.Status)
				}
			}
		})
	}
}

// Вспомогательные функции
func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}
