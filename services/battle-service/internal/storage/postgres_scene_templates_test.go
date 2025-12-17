// postgres_scene_templates_test.go
package storage_test

import (
	"context"
	"regexp"
	"testing"
	"time"

	"battle-service/internal/storage"
	"battle-service/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupMockRepo(t *testing.T) (*storage.PostgresRepository, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)

	repo := storage.NewPostgresRepository(db)
	cleanup := func() { db.Close() }

	return repo, mock, cleanup
}

func TestCreateSceneTemplate_Success(t *testing.T) {
	repo, mock, cleanup := setupMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	tplID := uuid.New()
	monsterID := uuid.New()
	tpl := &models.SceneTemplate{
		ID:           tplID,
		Name:         "Test Scene",
		Description:  "Description",
		MaxPlayers:   5,
		AccessStatus: models.AccessPrivate,
		CreatedBy:    uuid.New(),
	}

	monsters := []models.SceneTemplateMonster{
		{
			ID:          monsterID,
			TemplateID:  tplID,
			Name:        "Goblin",
			MaxHP:       20,
			AC:          15,
			Str:         10,
			Dex:         12,
			Con:         10,
			Int:         8,
			Wis:         8,
			Cha:         6,
			Experience:  50,
			Description: "Small monster",
			Count:       2,
		},
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`
        INSERT INTO scene_templates (id, name, description, max_players, access_status, created_by)
        VALUES ($1, $2, $3, $4, $5, $6)
    `)).WithArgs(tpl.ID, tpl.Name, tpl.Description, tpl.MaxPlayers, tpl.AccessStatus, tpl.CreatedBy).
		WillReturnResult(sqlmock.NewResult(1, 1))

	stmt := mock.ExpectPrepare(regexp.QuoteMeta(`
        INSERT INTO scene_template_monsters
        (id, template_id, name, max_hp, ac, str, dex, con, int, wis, cha, experience, description, count)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
    `))

	stmt.ExpectExec().WithArgs(
		monsterID, tplID,
		"Goblin", 20, 15, 10, 12, 10, 8, 8, 6, 50, "Small monster", 2,
	).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err := repo.CreateSceneTemplate(ctx, tpl, monsters)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetSceneTemplatesByUser_Success(t *testing.T) {
	repo, mock, cleanup := setupMockRepo(t)
	defer cleanup()
	ctx := context.Background()
	userID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "name", "description", "max_players", "monsters_count", "experience", "created_at", "updated_at"}).
		AddRow(uuid.New(), "Scene1", "Desc1", 5, 2, 100, time.Now(), time.Now()).
		AddRow(uuid.New(), "Scene2", "Desc2", 3, 1, 50, time.Now(), time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`
        SELECT t.id, t.name, t.description, t.max_players,
               COUNT(m.id) AS monsters_count,
               COALESCE(SUM(m.experience * m.count), 0) AS experience,
               t.created_at, t.updated_at
        FROM scene_templates t
        LEFT JOIN scene_template_monsters m ON m.template_id = t.id
        WHERE t.created_by = $1
        GROUP BY t.id
    `)).WithArgs(userID).WillReturnRows(rows)

	list, err := repo.GetSceneTemplatesByUser(ctx, userID)
	assert.NoError(t, err)
	assert.Len(t, list, 2)
	assert.Equal(t, "Scene1", list[0].Name)
	assert.Equal(t, "Scene2", list[1].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateSceneTemplate_Success(t *testing.T) {
	repo, mock, cleanup := setupMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	templateID := uuid.New()
	userID := uuid.New()
	updates := map[string]interface{}{"name": "Updated Name"}

	mock.ExpectExec(regexp.QuoteMeta(`
UPDATE scene_templates SET name = $1 WHERE id = $2 AND created_by = $3
    `)).
		WithArgs("Updated Name", templateID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.UpdateSceneTemplate(ctx, templateID, updates, userID)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeleteSceneTemplate_Success(t *testing.T) {
	repo, mock, cleanup := setupMockRepo(t)
	defer cleanup()
	ctx := context.Background()

	templateID := uuid.New()
	userID := uuid.New()

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM scene_templates WHERE id=$1 AND created_by=$2`)).
		WithArgs(templateID, userID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.DeleteSceneTemplate(ctx, templateID, userID)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
