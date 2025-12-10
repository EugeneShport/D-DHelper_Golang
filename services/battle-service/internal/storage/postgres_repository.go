package storage

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"battle-service/pkg/models"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateScene(ctx context.Context, scene *models.Scene) error {
	query := `
		INSERT INTO scenes (id, name, description, status, current_turn_index, 
			round_number, player_count, experience, access_status, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`
	_, err := r.db.ExecContext(ctx, query,
		scene.ID, scene.Name, scene.Description, scene.Status,
		scene.CurrentTurnIndex, scene.RoundNumber, scene.PlayerCount,
		scene.Experience, scene.AccessStatus, scene.CreatedBy,
		scene.CreatedAt, scene.UpdatedAt,
	)
	return err
}

func (r *PostgresRepository) GetScene(ctx context.Context, id uuid.UUID) (*models.Scene, error) {
	query := `
		SELECT id,name,description,status,current_turn_index,round_number,
		       player_count,experience,access_status,created_by,created_at,updated_at
		FROM scenes 
		WHERE id=$1
	`
	var scene models.Scene
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&scene.ID, &scene.Name, &scene.Description, &scene.Status,
		&scene.CurrentTurnIndex, &scene.RoundNumber, &scene.PlayerCount,
		&scene.Experience, &scene.AccessStatus, &scene.CreatedBy,
		&scene.CreatedAt, &scene.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("scene not found")
	}
	return &scene, err
}

func (r *PostgresRepository) GetScenesByUser(ctx context.Context, userID uuid.UUID) ([]*models.Scene, error) {
	query := `
		SELECT id,name,description,status,current_turn_index,round_number,
		       player_count,experience,access_status,created_by,created_at,updated_at
		FROM scenes WHERE created_by=$1 ORDER BY updated_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scenes []*models.Scene
	for rows.Next() {
		var scene models.Scene
		if err := rows.Scan(
			&scene.ID, &scene.Name, &scene.Description, &scene.Status,
			&scene.CurrentTurnIndex, &scene.RoundNumber, &scene.PlayerCount,
			&scene.Experience, &scene.AccessStatus, &scene.CreatedBy,
			&scene.CreatedAt, &scene.UpdatedAt,
		); err != nil {
			return nil, err
		}
		scenes = append(scenes, &scene)
	}
	return scenes, nil
}

func (r *PostgresRepository) UpdateScene(ctx context.Context, scene *models.Scene) error {
	query := `
	UPDATE scenes
	SET name = $1,
	    description = $2,
	    status = $3,
	    current_turn_index = $4,
	    round_number = $5,
	    player_count = $6,
	    experience = $7,
	    access_status = $8,
	    updated_at = $9
	WHERE id = $10
	`
	_, err := r.db.ExecContext(ctx, query,
		scene.Name,
		scene.Description,
		scene.Status,
		scene.CurrentTurnIndex,
		scene.RoundNumber,
		scene.PlayerCount,
		scene.Experience,
		scene.AccessStatus,
		time.Now(),
		scene.ID,
	)

	return err
}

func (r *PostgresRepository) DeleteScene(ctx context.Context, id uuid.UUID) error {
	if err := r.DeleteParticipantsByScene(ctx, id); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `DELETE FROM scenes WHERE id=$1`, id)
	return err
}

func (r *PostgresRepository) GetAllScenes(ctx context.Context, userID uuid.UUID) ([]*models.Scene, error) {
	query := `
		SELECT id,name,description,status,current_turn_index,round_number,
		       player_count,experience,access_status,created_by,created_at,updated_at
		FROM scenes
		WHERE created_by=$1 OR access_status = 'public'
		ORDER BY updated_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scenes []*models.Scene
	for rows.Next() {
		var scene models.Scene
		if err := rows.Scan(
			&scene.ID, &scene.Name, &scene.Description, &scene.Status,
			&scene.CurrentTurnIndex, &scene.RoundNumber, &scene.PlayerCount,
			&scene.Experience, &scene.AccessStatus, &scene.CreatedBy,
			&scene.CreatedAt, &scene.UpdatedAt,
		); err != nil {
			return nil, err
		}
		scenes = append(scenes, &scene)
	}
	return scenes, nil
}

func (r *PostgresRepository) CreateParticipant(ctx context.Context, p *models.SceneParticipant) error {
	log.Printf("Creating participant: ID=%s, SceneID=%s, Type=%s, MonsterID=%v, PlayerName=%s, StatusEffects=%v",
		p.ID, p.SceneID, p.ParticipantType, p.MonsterSheetID, p.PlayerName, p.StatusEffects)

	query := `
       INSERT INTO scene_participants (id,scene_id,participant_type,monster_sheet_id,
          player_name,damage_taken,temporary_hp,initiative_order,initiative_mod,status_effects)
       VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
    `
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.SceneID, p.ParticipantType, p.MonsterSheetID,
		p.PlayerName, p.DamageTaken, p.TemporaryHP, p.InitiativeOrder,
		p.InitiativeMod, p.StatusEffects,
	)
	if err != nil {
		log.Printf("Error creating participant: %v", err)
	}
	return err
}

func (r *PostgresRepository) GetSceneParticipants(ctx context.Context, sceneID uuid.UUID) ([]*models.SceneParticipant, error) {
	query := `
		SELECT id,scene_id,participant_type,monster_sheet_id,player_name,
		       damage_taken,temporary_hp,initiative_order,initiative_mod,status_effects
		FROM scene_participants WHERE scene_id=$1
		ORDER BY initiative_order DESC, participant_type
	`
	rows, err := r.db.QueryContext(ctx, query, sceneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var participants []*models.SceneParticipant
	for rows.Next() {
		var p models.SceneParticipant
		if err := rows.Scan(
			&p.ID, &p.SceneID, &p.ParticipantType, &p.MonsterSheetID,
			&p.PlayerName, &p.DamageTaken, &p.TemporaryHP, &p.InitiativeOrder,
			&p.InitiativeMod, &p.StatusEffects,
		); err != nil {
			return nil, err
		}
		participants = append(participants, &p)
	}
	return participants, nil
}

func (r *PostgresRepository) GetParticipant(ctx context.Context, id uuid.UUID) (*models.SceneParticipant, error) {
	query := `
		SELECT id,scene_id,participant_type,monster_sheet_id,player_name,
		       damage_taken,temporary_hp,initiative_order,initiative_mod,status_effects
		FROM scene_participants WHERE id=$1
	`
	var p models.SceneParticipant
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.SceneID, &p.ParticipantType, &p.MonsterSheetID,
		&p.PlayerName, &p.DamageTaken, &p.TemporaryHP, &p.InitiativeOrder,
		&p.InitiativeMod, &p.StatusEffects,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("participant not found")
	}
	return &p, err
}

func (r *PostgresRepository) UpdateParticipant(ctx context.Context, p *models.SceneParticipant) error {
	query := `
		UPDATE scene_participants SET damage_taken=$1, temporary_hp=$2,
		    initiative_order=$3, initiative_mod=$4, status_effects=$5
		WHERE id=$6
	`
	_, err := r.db.ExecContext(ctx, query,
		p.DamageTaken, p.TemporaryHP, p.InitiativeOrder, p.InitiativeMod, p.StatusEffects, p.ID,
	)
	return err
}

func (r *PostgresRepository) UpdateParticipantHP(ctx context.Context, participantID uuid.UUID, hp int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE scene_participants SET damage_taken=$1 WHERE id=$2`, hp, participantID)
	return err
}

func (r *PostgresRepository) UpdateParticipantInitiative(ctx context.Context, participantID uuid.UUID, initiative int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE scene_participants SET initiative_order=$1 WHERE id=$2`, initiative, participantID)
	return err
}

func (r *PostgresRepository) DeleteParticipant(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM scene_participants WHERE id=$1`, id)
	return err
}

func (r *PostgresRepository) DeleteParticipantsByScene(ctx context.Context, sceneID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM scene_participants WHERE scene_id=$1`, sceneID)
	return err
}

func ConnectPostgres(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return db, nil
}
