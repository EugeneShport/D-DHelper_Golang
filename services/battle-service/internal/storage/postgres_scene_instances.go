package storage

import (
	"battle-service/pkg/models"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PostgresSceneInstanceRepository struct {
	db *sql.DB
}

func NewPostgresSceneInstanceRepository(db *sql.DB) *PostgresSceneInstanceRepository {
	return &PostgresSceneInstanceRepository{db: db}
}

// CreateSceneInstance - создание SceneInstance
func (r *PostgresSceneInstanceRepository) CreateSceneInstance(ctx context.Context, instance *models.SceneInstance, userId uuid.UUID) error {

	playersJSON, err := json.Marshal(instance.Players)
	if err != nil {
		return fmt.Errorf("marshal players: %w", err)
	}
	monstersJSON, err := json.Marshal(instance.Monsters)
	if err != nil {
		return fmt.Errorf("marshal monsters: %w", err)
	}
	turnOrderJSON, err := json.Marshal(instance.TurnOrder)
	if err != nil {
		return fmt.Errorf("marshal turn_order: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO scene_instances
         (id, template_id, players, monsters, turn_order, current_turn, round, status, сreated_by, created_at, updated_at)
         VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		instance.ID,
		instance.TemplateID,
		playersJSON,
		monstersJSON,
		turnOrderJSON,
		instance.CurrentTurn,
		instance.RoundNumber,
		instance.Status,
		userId,
		instance.CreatedAt,
		instance.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("insert instance: %w", err)
	}

	return nil
}

// GetSceneInstanceByID
func (r *PostgresSceneInstanceRepository) GetSceneInstanceByID(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {

	row := r.db.QueryRowContext(ctx, `
		SELECT id, template_id, players, monsters,
		       turn_order, current_turn, round,
		       status, created_at, updated_at
		FROM scene_instances
		WHERE id=$1
	`, instanceID)

	var inst models.SceneInstance

	var playersJSON, monstersJSON, orderJSON []byte

	err := row.Scan(
		&inst.ID,
		&inst.TemplateID,
		&playersJSON,
		&monstersJSON,
		&orderJSON,
		&inst.CurrentTurn,
		&inst.RoundNumber,
		&inst.Status,
		&inst.CreatedAt,
		&inst.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan instance: %w", err)
	}

	if err := json.Unmarshal(playersJSON, &inst.Players); err != nil {
		return nil, fmt.Errorf("failed to unmarshal players: %w", err)
	}
	if err := json.Unmarshal(monstersJSON, &inst.Monsters); err != nil {
		return nil, fmt.Errorf("failed to unmarshal monsters: %w", err)
	}
	if err := json.Unmarshal(orderJSON, &inst.TurnOrder); err != nil {
		return nil, fmt.Errorf("failed to unmarshal turn order: %w", err)
	}

	return &inst, nil
}

func (r *PostgresSceneInstanceRepository) GetInstanceByActorID(ctx context.Context, actorID string) (*models.SceneInstance, error) {
	query := `
		SELECT id, template_id, players, monsters, turn_order, current_turn, round, status, created_at, updated_at
		FROM scene_instances
		WHERE 
			EXISTS (
				SELECT 1
				FROM jsonb_array_elements(
					CASE
						WHEN jsonb_typeof(players) = 'array' THEN players
						ELSE '[]'::jsonb
					END
				) AS p
				WHERE p->>'id' = $1
			)
			OR
			EXISTS (
				SELECT 1
				FROM jsonb_array_elements(
					CASE
						WHEN jsonb_typeof(monsters) = 'array' THEN monsters
						ELSE '[]'::jsonb
					END
				) AS m
				WHERE m->>'id' = $1
			)
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, actorID)

	var instance models.SceneInstance
	var playersData, monstersData []byte

	if err := row.Scan(
		&instance.ID,
		&instance.TemplateID,
		&playersData,
		&monstersData,
		&instance.TurnOrder,
		&instance.CurrentTurn,
		&instance.RoundNumber,
		&instance.Status,
		&instance.CreatedAt,
		&instance.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(playersData, &instance.Players); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(monstersData, &instance.Monsters); err != nil {
		return nil, err
	}

	return &instance, nil
}

// UpdateSceneInstance - обновление JSON полей после изменения актора
func (r *PostgresSceneInstanceRepository) UpdateSceneInstance(ctx context.Context, inst *models.SceneInstance) error {

	playersJSON, err1 := json.Marshal(inst.Players)
	if err1 != nil {
		return fmt.Errorf("failed to marshal players: %w", err1)
	}
	monstersJSON, err2 := json.Marshal(inst.Monsters)
	if err2 != nil {
		return fmt.Errorf("failed to marshal monsters: %w", err2)
	}
	orderJSON, err3 := json.Marshal(inst.TurnOrder)
	if err3 != nil {
		return fmt.Errorf("failed to marshal turn order: %w", err3)
	}

	inst.UpdatedAt = time.Now()

	_, err := r.db.ExecContext(ctx,
		`UPDATE scene_instances
         SET players=$2, monsters=$3, turn_order=$4,
             current_turn=$5, round=$6, status=$7,
             updated_at=$8
         WHERE id=$1`,
		inst.ID,
		playersJSON,
		monstersJSON,
		orderJSON,
		inst.CurrentTurn,
		inst.RoundNumber,
		inst.Status,
		inst.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("update instance: %w", err)
	}

	return nil
}

// FinishSceneInstance - завершение боя
func (r *PostgresSceneInstanceRepository) FinishSceneInstance(ctx context.Context, instanceID uuid.UUID) error {

	_, err := r.db.ExecContext(ctx,
		`UPDATE scene_instances
         SET status='finished', updated_at=$2
         WHERE id=$1`,
		instanceID,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("finish instance: %w", err)
	}

	return nil
}

// DeleteInstance - на случай if rollback/ошибок
func (r *PostgresSceneInstanceRepository) DeleteInstance(ctx context.Context, instanceID uuid.UUID) error {

	_, err := r.db.ExecContext(ctx,
		`DELETE FROM scene_instances WHERE id=$1`,
		instanceID,
	)
	return err
}

func (r *PostgresSceneInstanceRepository) SetPlayers(ctx context.Context, instanceID uuid.UUID, players []models.PlayerInstance) error {

	playersJSON, err := json.Marshal(players)
	if err != nil {
		return fmt.Errorf("marshal players: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE scene_instances
		SET players = $2,
		    updated_at = NOW()
		WHERE id = $1
	`, instanceID, playersJSON)

	if err != nil {
		return fmt.Errorf("update players: %w", err)
	}

	return nil
}
