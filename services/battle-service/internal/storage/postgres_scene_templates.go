package storage

import (
	"battle-service/internal/dto"
	"battle-service/pkg/models"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

func (r *PostgresRepository) CreateSceneTemplate(ctx context.Context, tpl *models.SceneTemplate, monsters []models.SceneTemplateMonster) error {

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO scene_templates (id, name, description, max_players, access_status, created_by)
        VALUES ($1, $2, $3, $4, $5, $6)
    `, tpl.ID, tpl.Name, tpl.Description, tpl.MaxPlayers, tpl.AccessStatus, tpl.CreatedBy)
	if err != nil {
		tx.Rollback()
		return err
	}

	stmt, err := tx.PrepareContext(ctx, `
        INSERT INTO scene_template_monsters
        (id, template_id, name, max_hp, ac, str, dex, con, int, wis, cha, experience, description, count)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
    `)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, m := range monsters {
		_, err = stmt.ExecContext(ctx,
			m.ID, tpl.ID,
			m.Name, m.MaxHP, m.AC,
			m.Str, m.Dex, m.Con, m.Int, m.Wis, m.Cha,
			m.Experience, m.Description, m.Count,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresRepository) UpdateSceneTemplate(ctx context.Context, id uuid.UUID, updates map[string]interface{}, userID uuid.UUID) error {

	if len(updates) == 0 {
		return nil
	}

	query := "UPDATE scene_templates SET "
	params := []interface{}{}
	i := 1

	for k, v := range updates {
		query += fmt.Sprintf("%s = $%d, ", k, i)
		params = append(params, v)
		i++
	}

	query = query[:len(query)-2]
	query += fmt.Sprintf(" WHERE id = $%d AND created_by = $%d", i, i+1)
	params = append(params, id, userID)

	res, err := r.db.ExecContext(ctx, query, params...)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return errors.New("scene not found or permission denied")
	}

	return nil
}

func (r *PostgresRepository) DeleteSceneTemplate(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {

	res, err := r.db.ExecContext(ctx, `
		DELETE FROM scene_templates WHERE id=$1 AND created_by=$2
	`, id, userID)

	if err != nil {
		return err
	}

	if rows, _ := res.RowsAffected(); rows == 0 {
		return errors.New("scene not found or permission denied")
	}

	return nil
}

func (r *PostgresRepository) GetSceneTemplateByID(ctx context.Context, id uuid.UUID, requester uuid.UUID) (*models.SceneTemplate, []models.SceneTemplateMonster, error) {

	tpl := models.SceneTemplate{}

	err := r.db.QueryRowContext(ctx, `
        SELECT id, name, description, max_players, access_status, created_by, created_at, updated_at
		FROM scene_templates
		WHERE id = $1
	`, id).Scan(
		&tpl.ID, &tpl.Name, &tpl.Description,
		&tpl.MaxPlayers, &tpl.AccessStatus,
		&tpl.CreatedBy, &tpl.CreatedAt, &tpl.UpdatedAt,
	)
	if err != nil {
		return nil, nil, err
	}

	// Проверка приватности
	if tpl.AccessStatus == models.AccessPrivate && tpl.CreatedBy != requester {
		return nil, nil, errors.New("access denied")
	}

	rows, err := r.db.QueryContext(ctx, `
        SELECT id, template_id, name, max_hp, ac, str, dex, con, int, wis, cha, experience, description, count
        FROM scene_template_monsters
        WHERE template_id=$1
    `, id)
	if err != nil {
		return &tpl, nil, err
	}
	defer rows.Close()

	var monsters []models.SceneTemplateMonster

	for rows.Next() {
		var m models.SceneTemplateMonster
		if err := rows.Scan(
			&m.ID, &m.TemplateID, &m.Name, &m.MaxHP, &m.AC,
			&m.Str, &m.Dex, &m.Con, &m.Int, &m.Wis, &m.Cha,
			&m.Experience, &m.Description, &m.Count,
		); err != nil {
			return &tpl, nil, err
		}

		monsters = append(monsters, m)
	}

	return &tpl, monsters, nil
}

func (r *PostgresRepository) GetSceneTemplatesByUser(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {

	rows, err := r.db.QueryContext(ctx, `
        SELECT t.id, t.name, t.description, t.max_players,
               COUNT(m.id) AS monsters_count,
               COALESCE(SUM(m.experience * m.count), 0) AS experience,
               t.created_at, t.updated_at
        FROM scene_templates t
        LEFT JOIN scene_template_monsters m ON m.template_id = t.id
        WHERE t.created_by = $1
        GROUP BY t.id
    `, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []dto.SceneTemplateListDTO

	for rows.Next() {
		var item dto.SceneTemplateListDTO
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description,
			&item.MaxPlayers, &item.MonstersCount,
			&item.Experience, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, nil
}

func (r *PostgresRepository) ListAvailableSceneTemplates(ctx context.Context, userID uuid.UUID) ([]dto.SceneTemplateListDTO, error) {

	rows, err := r.db.QueryContext(ctx, `
        SELECT t.id, t.name, t.description, t.max_players,
               COUNT(m.id) AS monsters_count,
               COALESCE(SUM(m.experience * m.count), 0) AS experience,
               t.created_at, t.updated_at
        FROM scene_templates t
        LEFT JOIN scene_template_monsters m ON m.template_id = t.id
        WHERE t.access_status='public' OR t.created_by=$1
        GROUP BY t.id
    `, userID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []dto.SceneTemplateListDTO

	for rows.Next() {
		var item dto.SceneTemplateListDTO
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description,
			&item.MaxPlayers, &item.MonstersCount,
			&item.Experience, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, nil
}
