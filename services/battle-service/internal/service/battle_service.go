package service

import (
	"battle-service/internal/clients"
	"battle-service/internal/storage"
	"battle-service/pkg/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type BattleService struct {
	repo    storage.Repository
	gateway clients.GatewayClient
}

func NewBattleService(repo storage.Repository, gateway clients.GatewayClient) *BattleService {
	return &BattleService{repo: repo, gateway: gateway}
}

// CalculateCombatResult — финальный подсчёт исхода сцены
func (s *BattleService) CalculateCombatResult(
	ctx context.Context,
	instanceID uuid.UUID,
	userID uuid.UUID,
) (*models.CombatResult, error) {

	instance, err := s.repo.GetSceneInstanceByID(ctx, instanceID, userID)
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

func (s *BattleService) GetAllMonsters(
	ctx context.Context,
) ([]*models.MonsterData, error) {
	monsters, err := s.gateway.GetAllMonsters(ctx)
	if err != nil {
		return nil, err
	}
	return monsters, nil
}

func (s *BattleService) GetMonsterByID(
	ctx context.Context,
	monsterID uuid.UUID,
) (*models.MonsterData, error) {
	monster, err := s.gateway.GetMonster(ctx, monsterID)
	if err != nil {
		return nil, err
	}
	return monster, nil
}

func (s *BattleService) SearchMonsters(
	ctx context.Context,
	query string,
) ([]*models.MonsterData, error) {
	monsters, err := s.gateway.SearchMonsters(ctx, query)
	if err != nil {
		return nil, err
	}
	return monsters, nil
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

func mapMonster(m *models.MonsterData) *models.MonsterData {
	if m == nil {
		return nil
	}

	return &models.MonsterData{
		ID:          m.ID,
		Name:        m.Name,
		MaxHP:       m.MaxHP,
		AC:          m.AC,
		Str:         m.Str,
		Dex:         m.Dex,
		Con:         m.Con,
		Int:         m.Int,
		Wis:         m.Wis,
		Cha:         m.Cha,
		Experience:  m.Experience,
		Description: m.Description,
	}
}
