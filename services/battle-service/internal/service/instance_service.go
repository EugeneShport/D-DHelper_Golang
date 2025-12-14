package service

import (
	"battle-service/internal/dto"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"fmt"
	"github.com/google/uuid"
	"sort"
	"time"
)

type InstanceService struct {
	repo  storage.PostgresSceneInstanceRepository
	cache storage.RedisCache
}

func NewInstanceService(repo storage.PostgresSceneInstanceRepository, cache storage.RedisCache) *InstanceService {
	return &InstanceService{repo: repo, cache: cache}
}

// Активация сцены: создание SceneInstance из шаблона
func (s *InstanceService) ActivateScene(ctx context.Context, input dto.ActivateSceneDTO, userID uuid.UUID) (*models.SceneInstance, error) {
	instance := &models.SceneInstance{
		ID:          uuid.New(),
		TemplateID:  input.TemplateID,
		Players:     make([]models.PlayerInstance, len(input.Players)),
		Monsters:    []models.MonsterInstance{},
		TurnOrder:   []string{},
		CurrentTurn: 0,
		RoundNumber: 0,
		Status:      models.InstanceActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	for i, p := range input.Players {
		instance.Players[i] = models.PlayerInstance{
			ID:     uuid.New().String(),
			Name:   p.Name,
			HP:     p.HP,
			Status: models.ActorActive,
		}
	}

	if err := s.repo.CreateSceneInstance(ctx, instance, userID); err != nil {
		return nil, err
	}

	// Кешируем начальное состояние в Redis
	_ = s.cache.CacheSceneInstance(ctx, instance)

	return instance, nil
}

// Установка инициативы игроков и монстров
func (s *InstanceService) SetInitiative(ctx context.Context, input dto.InitiativeDTO) error {
	instance, err := s.repo.GetSceneInstanceByID(ctx, uuid.MustParse(input.Actors[0].ID))
	if err != nil {
		return err
	}

	for _, a := range input.Actors {
		for i := range instance.Players {
			if instance.Players[i].ID == a.ID {
				instance.Players[i].Initiative = a.Initiative
			}
		}
		for i := range instance.Monsters {
			if instance.Monsters[i].ID == a.ID {
				instance.Monsters[i].Initiative = a.Initiative
			}
		}
	}

	instance.TurnOrder = buildTurnOrder(instance.Players, instance.Monsters)
	instance.UpdatedAt = time.Now()

	if err := s.repo.UpdateSceneInstance(ctx, instance); err != nil {
		return err
	}

	return s.cache.CacheSceneInstance(ctx, instance)
}

// Получение текущего состояния боя
func (s *InstanceService) GetSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {
	state, err := s.cache.GetCachedSceneInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	if state != nil {
		return state, nil
	}
	return s.repo.GetSceneInstanceByID(ctx, instanceID)
}

// Обновление состояния конкретного актора (HP, статус, заметки)
func (s *InstanceService) UpdateActor(ctx context.Context, instanceID uuid.UUID, input dto.UpdateActorDTO) error {
	instance, err := s.repo.GetInstanceByActorID(ctx, input.ID)
	if err != nil {
		return err
	}

	for i := range instance.Players {
		if instance.Players[i].ID == input.ID {
			if input.HP != nil {
				instance.Players[i].HP = *input.HP
			}
			if input.Status != nil {
				instance.Players[i].Status = *input.Status
			}
			if input.Notes != nil {
				instance.Players[i].Notes = *input.Notes
			}
		}
	}

	for i := range instance.Monsters {
		if instance.Monsters[i].ID == input.ID {
			if input.HP != nil {
				instance.Monsters[i].CurrentHP = *input.HP
			}
			if input.Status != nil {
				instance.Monsters[i].Status = *input.Status
			}
			if input.Notes != nil {
				instance.Monsters[i].Notes = *input.Notes
			}
		}
	}

	instance.UpdatedAt = time.Now()
	if err := s.repo.UpdateSceneInstance(ctx, instance); err != nil {
		return err
	}

	return s.cache.CacheSceneInstance(ctx, instance)
}

func (s *InstanceService) UpdateInitiative(ctx context.Context, instanceID uuid.UUID, input dto.InitiativeDTO) error {
	// Получаем экземпляр сцены
	instance, err := s.repo.GetSceneInstanceByID(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("get instance: %w", err)
	}
	if instance == nil {
		return fmt.Errorf("instance not found")
	}

	// Обновляем инициативу участников
	for _, actor := range input.Actors {
		for i := range instance.Players {
			if instance.Players[i].ID == actor.ID {
				instance.Players[i].Initiative = actor.Initiative
			}
		}
		for i := range instance.Monsters {
			if instance.Monsters[i].ID == actor.ID {
				instance.Monsters[i].Initiative = actor.Initiative
			}
		}
	}

	// Пересчитываем порядок ходов
	instance.TurnOrder = buildTurnOrder(instance.Players, instance.Monsters)

	// Обновляем время последнего изменения
	instance.UpdatedAt = time.Now()

	// Сохраняем в репозиторий
	if err := s.repo.UpdateSceneInstance(ctx, instance); err != nil {
		return fmt.Errorf("update instance: %w", err)
	}

	// Кэшируем обновленное состояние
	if err := s.cache.CacheSceneInstance(ctx, instance); err != nil {
		return fmt.Errorf("cache instance: %w", err)
	}

	return nil
}

func (s *InstanceService) NextTurn(ctx context.Context, instanceID uuid.UUID) error {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return err
	}

	if len(inst.TurnOrder) == 0 {
		return fmt.Errorf("turn order is empty")
	}

	inst.CurrentTurn++

	// если вышли за предел — раунд завершён
	if inst.CurrentTurn >= len(inst.TurnOrder) {
		inst.CurrentTurn = 0
		inst.RoundNumber++
	}

	inst.UpdatedAt = time.Now()

	if err := s.saveInstance(ctx, inst); err != nil {
		return err
	}

	return nil
}

// PauseScene помечает инстанс сцены как paused и сохраняет изменения в кэш и БД.
func (s *InstanceService) PauseScene(ctx context.Context, instanceID uuid.UUID) error {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("load instance: %w", err)
	}

	inst.Status = models.InstancePaused
	inst.UpdatedAt = time.Now()

	if err := s.cache.CacheSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("cache instance: %w", err)
	}

	if err := s.repo.UpdateSceneInstance(ctx, inst); err != nil {
		_ = s.cache.DeleteCachedSceneInstance(ctx, instanceID)
		return fmt.Errorf("update instance in repo: %w", err)
	}

	return nil
}

// FinishScene завершает инстанс: помечает статус finished и вызывает финальную запись в БД.
// Переносит состояние в БД (FinishSceneInstance) и очищает кэш экземпляра.
func (s *InstanceService) FinishScene(ctx context.Context, instanceID uuid.UUID) error {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("load instance: %w", err)
	}

	inst.Status = models.InstanceFinished
	inst.UpdatedAt = time.Now()

	if err := s.repo.FinishSceneInstance(ctx, instanceID); err != nil {
		return fmt.Errorf("finish instance in repo: %w", err)
	}

	if err := s.repo.UpdateSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("update instance after finish: %w", err)
	}

	if err := s.cache.DeleteCachedSceneInstance(ctx, instanceID); err != nil {
		return fmt.Errorf("finished but failed to delete cache: %w", err)
	}

	return nil
}

func buildTurnOrder(players []models.PlayerInstance, monsters []models.MonsterInstance) []string {
	type actor struct {
		ID         string
		Initiative int
	}

	var actors []actor
	for _, p := range players {
		actors = append(actors, actor{ID: p.ID, Initiative: p.Initiative})
	}
	for _, m := range monsters {
		actors = append(actors, actor{ID: m.ID, Initiative: m.Initiative})
	}

	sort.SliceStable(actors, func(i, j int) bool {
		return actors[i].Initiative > actors[j].Initiative
	})

	turnOrder := make([]string, len(actors))
	for i, a := range actors {
		turnOrder[i] = a.ID
	}
	return turnOrder
}

// Загружаем из Redis или из PostgreSQL
func (s *InstanceService) loadInstance(ctx context.Context, id uuid.UUID) (*models.SceneInstance, error) {
	inst, err := s.cache.GetCachedSceneInstance(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("cache error: %w", err)
	}

	if inst == nil {
		inst, err = s.repo.GetSceneInstanceByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("repo error: %w", err)
		}
		if inst == nil {
			return nil, fmt.Errorf("instance not found")
		}
	}

	return inst, nil
}

// Сохраняем в Redis и PostgreSQL
func (s *InstanceService) saveInstance(ctx context.Context, inst *models.SceneInstance) error {
	if err := s.cache.CacheSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("cache save error: %w", err)
	}
	if err := s.repo.UpdateSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("db save error: %w", err)
	}
	return nil
}
