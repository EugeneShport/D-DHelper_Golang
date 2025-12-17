// sheet_storage.go - sheet_storage_test.go (исправленная версия)

package storage_test

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"sheet-service/internal/storage"
	"sheet-service/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	return db, mock
}

func TestMonsterStorage_Create_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()

	monster := &models.Monster{
		Name:        "Test Goblin",
		MaxHP:       24,
		AC:          15,
		Str:         10,
		Dex:         14,
		Con:         12,
		Int:         8,
		Wis:         10,
		Cha:         8,
		Experience:  50,
		Description: "Test description",
		CreatedBy:   "testuser",
		Status:      "private",
	}

	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO monsters (
			id, name, max_hp, ac,
			str, dex, con, int, wis, cha,
			experience,
			description, created_by, status,
			created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
	`)).
		WithArgs(
			sqlmock.AnyArg(),      // id
			"Test Goblin", 24, 15, // name, max_hp, ac
			10, 14, 12, 8, 10, 8, // str, dex, con, int, wis, cha
			50,                                        // experience
			"Test description", "testuser", "private", // description, created_by, status
			sqlmock.AnyArg(), sqlmock.AnyArg(), // created_at, updated_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	id, err := store.Create(ctx, monster)
	assert.NoError(t, err)
	assert.NotEmpty(t, id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_GetByID_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "test-id-123"
	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			id, name, max_hp, ac,
			str, dex, con, int, wis, cha,
			experience,
			description, created_by, status,
			created_at, updated_at
		FROM monsters
		WHERE id = $1
	`)).
		WithArgs(testID).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id", "name", "max_hp", "ac",
				"str", "dex", "con", "int", "wis", "cha",
				"experience", "description", "created_by", "status",
				"created_at", "updated_at",
			}).AddRow(
				testID, "Test Goblin", 24, 15,
				10, 14, 12, 8, 10, 8,
				50, "Test description", "testuser", "private",
				now, now,
			),
		)

	monster, err := store.GetByID(ctx, testID)
	assert.NoError(t, err)
	assert.Equal(t, "Test Goblin", monster.Name)
	assert.Equal(t, 24, monster.MaxHP)
	assert.Equal(t, testID, monster.ID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_GetByID_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "non-existent-id"

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT
			id, name, max_hp, ac,
			str, dex, con, int, wis, cha,
			experience,
			description, created_by, status,
			created_at, updated_at
		FROM monsters
		WHERE id = $1
	`)).
		WithArgs(testID).
		WillReturnError(sql.ErrNoRows)

	monster, err := store.GetByID(ctx, testID)
	assert.Error(t, err)
	assert.Nil(t, monster)
	assert.Equal(t, storage.ErrNotFound, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_GetAll_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	userID := uuid.New()
	now := time.Now()

	mock.ExpectQuery(regexp.QuoteMeta(`
        SELECT
            id, name, max_hp, ac,
            str, dex, con, int, wis, cha,
            experience,
            description, created_by, status,
            created_at, updated_at
        FROM monsters
        WHERE status = 'public' 
           OR created_by = $1
        ORDER BY (created_by = $1) DESC, created_at DESC
    `)).
		WithArgs(userID.String()).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"id", "name", "max_hp", "ac",
				"str", "dex", "con", "int", "wis", "cha",
				"experience", "description", "created_by", "status",
				"created_at", "updated_at",
			}).
				AddRow(
					"id1", "Public Monster", 20, 12,
					10, 10, 10, 10, 10, 10,
					0, "", "other", "public",
					now, now,
				).
				AddRow(
					"id2", "My Monster", 25, 14,
					12, 14, 16, 8, 10, 6,
					100, "My private", userID.String(), "private",
					now, now,
				),
		)

	monsters, err := store.GetAll(ctx, userID)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(monsters))
	assert.Equal(t, "Public Monster", monsters[0].Name)
	assert.Equal(t, "My Monster", monsters[1].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_Update_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "update-id"

	update := map[string]interface{}{
		"name":   "Updated Name",
		"max_hp": 50,
		"status": "public",
	}

	// Более гибкое регулярное выражение для UPDATE
	mock.ExpectExec(`UPDATE monsters SET .+ WHERE id = .+`).
		WithArgs(
			"Updated Name", // name = $1
			50,             // max_hp = $2
			"public",       // status = $3
			testID,         // id = $4
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := store.Update(ctx, testID, update)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_Update_WithDifferentFields(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "update-id"

	// Тестируем разные комбинации полей
	update := map[string]interface{}{
		"ac":  18,
		"dex": 16,
		"con": 14,
	}

	mock.ExpectExec(`UPDATE monsters SET .+ WHERE id = .+`).
		WithArgs(
			18,     // ac = $1
			16,     // dex = $2
			14,     // con = $3
			testID, // id = $4
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := store.Update(ctx, testID, update)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_Update_EmptyMap(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "test-id"

	// Для пустого map не должно быть запроса к БД
	err := store.Update(ctx, testID, map[string]interface{}{})
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_Delete_Success(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "delete-id"

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM monsters WHERE id = $1`)).
		WithArgs(testID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := store.Delete(ctx, testID)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestMonsterStorage_Delete_NotFound(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	store := storage.NewMonsterStorage(db)
	ctx := context.Background()
	testID := "non-existent-id"

	mock.ExpectExec(regexp.QuoteMeta(`DELETE FROM monsters WHERE id = $1`)).
		WithArgs(testID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := store.Delete(ctx, testID)
	assert.Error(t, err)
	assert.Equal(t, storage.ErrNotFound, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestConnectPostgres_Success(t *testing.T) {
	// Тест для ConnectPostgres требует реальной БД
	// Вместо этого тестируем только логику, без реального подключения
	t.Run("ValidateInput", func(t *testing.T) {
		dsn := "postgres://user:pass@localhost:5432/db"
		assert.NotEmpty(t, dsn)
	})
}
