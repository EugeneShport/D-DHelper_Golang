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

type PostgresCombatResultsRepository struct {
	db *sql.DB
}

func NewPostgresCombatResultsRepository(db *sql.DB) *PostgresCombatResultsRepository {
	return &PostgresCombatResultsRepository{db: db}
}

// SaveCombatResult
func (r *PostgresCombatResultsRepository) SaveCombatResult(
	ctx context.Context,
	result *models.CombatResult,
) error {

	summaryJSON, err := json.Marshal(result.Summary)
	if err != nil {
		return fmt.Errorf("marshal summary: %w", err)
	}

	result.CreatedAt = time.Now()

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO combat_results
		 (id, instance_id, template_id, created_by, summary, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		result.ID,
		result.InstanceID,
		result.TemplateID,
		result.CreatedBy,
		summaryJSON,
		result.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("insert combat_result: %w", err)
	}

	return nil
}

// GetCombatResultByInstance
func (r *PostgresCombatResultsRepository) GetCombatResultByInstance(
	ctx context.Context,
	instanceID uuid.UUID,
) (*models.CombatResult, error) {

	row := r.db.QueryRowContext(ctx,
		`SELECT id, instance_id, template_id, created_by, summary, created_at
         FROM combat_results
         WHERE instance_id=$1`,
		instanceID,
	)

	var res models.CombatResult
	var summaryJSON []byte

	err := row.Scan(
		&res.ID,
		&res.InstanceID,
		&res.TemplateID,
		&res.CreatedBy,
		&summaryJSON,
		&res.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan combat_result: %w", err)
	}

	if err := json.Unmarshal(summaryJSON, &res.Summary); err != nil {
		return nil, fmt.Errorf("failed to unmarshal summaryJSON: %w", err)
	}

	return &res, nil
}
