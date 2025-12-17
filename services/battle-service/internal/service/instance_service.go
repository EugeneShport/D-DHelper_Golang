package service

import (
	"battle-service/internal/dto"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
)

var ErrForbidden = errors.New("forbidden")

type InstanceService struct {
	instanceRepo storage.InstanceRepoInterface
	combatRepo   storage.CombatRepoInterface
	sceneRepo    storage.SceneRepoInterface
	cache        storage.Cache
}

func NewInstanceService(
	instanceRepo storage.InstanceRepoInterface,
	combatRepo storage.CombatRepoInterface,
	sceneRepo storage.SceneRepoInterface,
	cache storage.Cache,
) *InstanceService {
	return &InstanceService{
		instanceRepo: instanceRepo,
		combatRepo:   combatRepo,
		sceneRepo:    sceneRepo,
		cache:        cache,
	}
}

func (s *InstanceService) NewSceneInstance(
	tpl *models.SceneTemplate,
	monsters []models.SceneTemplateMonster,
	input dto.ActivateSceneDTO,
	userID uuid.UUID,
) *models.SceneInstance {

	instance := &models.SceneInstance{
		ID:          uuid.New(),
		TemplateID:  tpl.ID,
		CreatedBy:   userID,
		Status:      models.InstanceActive,
		RoundNumber: 1,
	}

	// игроки
	for _, p := range input.Players {
		instance.Players = append(instance.Players, models.PlayerInstance{
			ID:     "player-" + uuid.New().String(),
			Name:   p.Name,
			HP:     p.HP,
			Status: models.ActorActive,
			Notes:  p.Note,
		})
	}

	// монстры из шаблона
	for _, m := range monsters {
		for i := 0; i < m.Count; i++ {
			instance.Monsters = append(instance.Monsters, models.MonsterInstance{
				ID:         "monster-" + uuid.New().String(),
				Name:       fmt.Sprintf("%s #%d", m.Name, i+1),
				MaxHP:      m.MaxHP,
				CurrentHP:  m.MaxHP,
				AC:         m.AC,
				Experience: m.Experience,
				Status:     models.ActorActive,
			})
		}
	}

	return instance
}

// Активация сцены: создание SceneInstance из шаблона
func (s *InstanceService) ActivateScene(
	ctx context.Context,
	templateID uuid.UUID,
	userID uuid.UUID,
	input dto.ActivateSceneDTO,
) (uuid.UUID, error) {

	tpl, monsters, err := s.sceneRepo.GetSceneTemplateByID(
		ctx,
		templateID,
		userID,
	)
	if err != nil {
		return uuid.Nil, err
	}

	if tpl.CreatedBy != userID && tpl.AccessStatus != models.AccessPublic {
		return uuid.Nil, ErrForbidden
	}

	instance := s.NewSceneInstance(
		tpl,
		monsters,
		input,
		userID,
	)

	if err := s.instanceRepo.CreateSceneInstance(ctx, instance, userID); err != nil {
		return uuid.Nil, err
	}

	return instance.ID, nil
}

// SetInitiative - Установка инициативы игроков и монстров
func (s *InstanceService) SetInitiative(ctx context.Context, instanceID uuid.UUID, userID uuid.UUID, input dto.InitiativeDTO) error {

	instance, err := s.instanceRepo.GetSceneInstanceByID(ctx, instanceID)
	if err != nil {
		return err
	}

	if instance == nil {
		return errors.New("instance not found")
	}

	if instance.Status != models.InstanceActive {
		return errors.New("instance is not active")
	}

	if len(instance.TurnOrder) > 0 {
		return errors.New("initiative already set")
	}

	initMap := make(map[string]int)
	for _, a := range input.Actors {
		initMap[a.ID] = a.Initiative
	}

	for i := range instance.Players {
		init, ok := initMap[instance.Players[i].ID]
		if !ok {
			return errors.New("missing initiative for player " + instance.Players[i].ID)
		}
		instance.Players[i].Initiative = init
	}

	for i := range instance.Monsters {
		init, ok := initMap[instance.Monsters[i].ID]
		if !ok {
			return errors.New("missing initiative for monster " + instance.Monsters[i].ID)
		}
		instance.Monsters[i].Initiative = init
	}

	instance.TurnOrder = buildTurnOrder(instance.Players, instance.Monsters)
	instance.UpdatedAt = time.Now()

	if err := s.instanceRepo.UpdateSceneInstance(ctx, instance); err != nil {
		return err
	}

	if s.cache != nil {
		return s.cache.SaveRuntimeInstance(ctx, instance)
	}

	return nil
}

// GetSceneInstance Получение текущего состояния боя
func (s *InstanceService) GetSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {
	state, err := s.cache.GetCachedSceneInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	if state != nil {
		return state, nil
	}
	return s.instanceRepo.GetSceneInstanceByID(ctx, instanceID)
}

// UpdateActor Обновление состояния конкретного актора (HP, статус, заметки)
func (s *InstanceService) UpdateActor(ctx context.Context, instanceID uuid.UUID, input dto.UpdateActorDTO) error {
	instance, err := s.loadInstanceFromRedisOnly(ctx, instanceID)
	if err != nil {
		return err
	}

	found := false

	for i := range instance.Players {
		if instance.Players[i].ID == input.ID {
			found = true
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
			found = true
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

	if !found {
		return fmt.Errorf("actor %s not found in instance %s", input.ID, instanceID)
	}

	instance.UpdatedAt = time.Now()

	/* убрал постоянное сохранение в постгрес, только редис
	if err := s.instanceRepo.UpdateSceneInstance(ctx, instance); err != nil {
		return err
	}
	*/

	return s.cache.SaveRuntimeInstance(ctx, instance)
}

func (s *InstanceService) UpdateInitiative(ctx context.Context, instanceID uuid.UUID, input dto.InitiativeDTO) error {
	instance, err := s.instanceRepo.GetSceneInstanceByID(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("get instance: %w", err)
	}
	if instance == nil {
		return fmt.Errorf("instance not found")
	}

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

	instance.TurnOrder = buildTurnOrder(instance.Players, instance.Monsters)
	instance.UpdatedAt = time.Now()

	if err := s.instanceRepo.UpdateSceneInstance(ctx, instance); err != nil {
		return fmt.Errorf("update instance: %w", err)
	}

	if err := s.cache.SaveRuntimeInstance(ctx, instance); err != nil {
		return fmt.Errorf("cache instance: %w", err)
	}

	return nil
}

func (s *InstanceService) NextTurn(ctx context.Context, instanceID uuid.UUID, userID uuid.UUID) (*models.SceneInstance, error) {
	inst, err := s.cache.GetCachedSceneInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}

	if inst == nil {
		return nil, fmt.Errorf("instance not found in cache")
	}

	/*
		if inst.CreatedBy != userID {
			return fmt.Errorf("forbidden")
		}
	*/

	if len(inst.TurnOrder) == 0 {
		return nil, fmt.Errorf("turn order is empty")
	}

	isEndOfRound := inst.CurrentTurn == len(inst.TurnOrder)-1

	if isEndOfRound {
		inst.CurrentTurn = 0
		inst.RoundNumber++
		if err := s.instanceRepo.UpdateSceneInstance(ctx, inst); err != nil {
			return nil, err
		}
	} else {
		inst.CurrentTurn++
	}

	inst.UpdatedAt = time.Now()

	if err := s.cache.SaveRuntimeInstance(ctx, inst); err != nil {
		return nil, err
	}
	return inst, nil
}

// PauseScene помечает инстанс сцены как paused и сохраняет изменения в кэш и БД.
func (s *InstanceService) PauseScene(ctx context.Context, instanceID uuid.UUID) error {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("load instance: %w", err)
	}

	inst.Status = models.InstancePaused
	inst.UpdatedAt = time.Now()

	if err := s.cache.SaveRuntimeInstance(ctx, inst); err != nil {
		return fmt.Errorf("cache instance: %w", err)
	}

	if err := s.instanceRepo.UpdateSceneInstance(ctx, inst); err != nil {
		_ = s.cache.DeleteCachedSceneInstance(ctx, instanceID)
		return fmt.Errorf("update instance in repo: %w", err)
	}

	return nil
}

// FinishScene завершает инстанс: помечает статус finished и вызывает финальную запись в БД.
func (s *InstanceService) FinishScene(ctx context.Context, instanceID uuid.UUID) error {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return fmt.Errorf("load instance: %w", err)
	}

	inst.Status = models.InstanceFinished
	inst.UpdatedAt = time.Now()

	if err := s.instanceRepo.FinishSceneInstance(ctx, instanceID); err != nil {
		return fmt.Errorf("finish instance in repo: %w", err)
	}

	winner := determineWinner(inst)
	summaryJSON, err := json.Marshal(inst)
	if err != nil {
		return fmt.Errorf("marshal summary: %w", err)
	}
	result := &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: inst.ID,
		TemplateID: inst.TemplateID,
		CreatedBy:  inst.CreatedBy,
		Winner:     winner,
		Summary:    json.RawMessage(summaryJSON),
		CreatedAt:  time.Now(),
	}

	if err := s.combatRepo.SaveCombatResult(ctx, result); err != nil {
		return fmt.Errorf("save combat result: %w", err)
	}

	if err := s.instanceRepo.UpdateSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("update instance after finish: %w", err)
	}

	if err := s.cache.DeleteCachedSceneInstance(ctx, instanceID); err != nil {
		return fmt.Errorf("finished but failed to delete cache: %w", err)
	}

	return nil
}

func (s *InstanceService) SetPlayers(ctx context.Context, instanceID uuid.UUID, input dto.SetPlayersDTO) ([]models.PlayerInstance, error) {

	players := make([]models.PlayerInstance, 0, len(input.Players))

	for _, p := range input.Players {
		id := p.ID
		if id == "" {
			id = "player-" + uuid.NewString()
		}

		players = append(players, models.PlayerInstance{
			ID:         id,
			Name:       p.Name,
			HP:         p.HP,
			Initiative: p.Initiative,
			Status:     models.ActorActive,
			Notes:      p.Notes,
		})
	}
	if err := s.instanceRepo.SetPlayers(ctx, instanceID, players); err != nil {
		return nil, err
	}

	return players, nil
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

	turnOrder := make([]string, 0, len(actors))
	for _, a := range actors {
		turnOrder = append(turnOrder, a.ID)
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
		inst, err = s.instanceRepo.GetSceneInstanceByID(ctx, id)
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
	if s.cache != nil {
		if err := s.cache.SaveRuntimeInstance(ctx, inst); err != nil {
			return fmt.Errorf("cache save error: %w", err)
		}
	}

	if err := s.instanceRepo.UpdateSceneInstance(ctx, inst); err != nil {
		return fmt.Errorf("db save error: %w", err)
	}
	return nil
}

// Загружаем инстанс из Redis
func (s *InstanceService) loadInstanceFromRedisOnly(ctx context.Context, id uuid.UUID) (*models.SceneInstance, error) {
	inst, err := s.cache.GetCachedSceneInstance(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("cache error: %w", err)
	}

	return inst, nil
}

// Сохраняем инстанс в Redis
func (s *InstanceService) saveInstanceToRedisOnly(ctx context.Context, inst *models.SceneInstance) error {
	if s.cache != nil {
		if err := s.cache.SaveRuntimeInstance(ctx, inst); err != nil {
			return fmt.Errorf("cache save error: %w", err)
		}
	}

	return nil
}
