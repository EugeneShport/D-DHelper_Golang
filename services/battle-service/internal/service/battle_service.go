package service

import (
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type BattleService struct {
	repo storage.Repository
}

func NewBattleService(repo storage.Repository) *BattleService {
	return &BattleService{repo: repo}
}

// CalculateCombatResult — финальный подсчёт исхода сцены
func (s *BattleService) CalculateCombatResult(
	ctx context.Context,
	instanceID uuid.UUID,
	userID uuid.UUID,
) (*models.CombatResult, error) {

	instance, err := s.repo.GetInstanceState(ctx, instanceID)
	if err != nil {
		return nil, fmt.Errorf("get instance state: %w", err)
	}
	if instance == nil {
		return nil, fmt.Errorf("instance not found")
	}

	winner := determineWinner(instance)

	summaryJSON, err := json.Marshal(instance)
	if err != nil {
		return nil, fmt.Errorf("marshal summary: %w", err)
	}

	// Создаём объект результата, но не сохраняем
	result := &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: instance.ID,
		TemplateID: instance.TemplateID,
		CreatedBy:  userID,
		Winner:     winner,
		Summary:    json.RawMessage(summaryJSON),
		CreatedAt:  time.Now(),
	}

	return result, nil
}

// SaveCombatResult сохраняет итог сцены (экземпляра) в таблицу combat_results
func (s *BattleService) SaveCombatResult(ctx context.Context, instance *models.SceneInstance, userID uuid.UUID) (*models.CombatResult, error) {

	data, err := json.Marshal(instance)
	if err != nil {
		return nil, fmt.Errorf("marshal scene instance: %w", err)
	}

	result := &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: instance.ID,
		TemplateID: instance.TemplateID,
		CreatedBy:  userID,
		Summary:    json.RawMessage(data),
		CreatedAt:  time.Now(),
	}

	if err := s.repo.SaveCombatResult(ctx, result); err != nil {
		return nil, fmt.Errorf("save combat result: %w", err)
	}

	return result, nil
}

// determineWinner — простая логика победителя
func determineWinner(inst *models.SceneInstance) string {
	playersAlive := false
	monstersAlive := false

	for _, p := range inst.Players {
		if p.HP > 0 {
			playersAlive = true
			break
		}
	}

	for _, m := range inst.Monsters {
		if m.CurrentHP > 0 {
			monstersAlive = true
			break
		}
	}

	if playersAlive && !monstersAlive {
		return "players"
	}
	if monstersAlive && !playersAlive {
		return "monsters"
	}
	return "draw"
}
