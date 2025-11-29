package storage_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"sheet-service/internal/storage"
	"sheet-service/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	ctx := context.Background()

	pgContainer, err := postgres.RunContainer(ctx,
		testcontainers.WithImage("postgres:18-alpine"),
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("secret"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err, "failed to start postgres container")

	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Logf("failed to terminate container: %v", err)
		}
	})

	time.Sleep(2 * time.Second)

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	var db *sql.DB
	require.Eventually(t, func() bool {
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			return false
		}
		return db.PingContext(ctx) == nil
	}, 20*time.Second, 1*time.Second, "failed to connect to postgres")

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS monsters (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			max_hp INT NOT NULL,
			ac INT NOT NULL,
			str INT, dex INT, con INT, int INT, wis INT, cha INT,
			experience INT DEFAULT 0,
			description TEXT,
			created_by TEXT NOT NULL,
			status TEXT DEFAULT 'private',
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		);
	`)
	require.NoError(t, err)

	return db, func() { db.Close() }
}

func TestMonsterStorage_CRUD(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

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
		Description: "Зелёный и злой",
		CreatedBy:   "testuser",
	}

	// Create
	id, err := store.Create(ctx, monster)
	require.NoError(t, err)
	assert.NotEmpty(t, id)
	monster.ID = id

	// GetByID
	got, err := store.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Test Goblin", got.Name)
	assert.Equal(t, 24, got.MaxHP)

	// GetAll
	all, err := store.GetAll(ctx)
	require.NoError(t, err)
	assert.Len(t, all, 1)

	// Update
	err = store.Update(ctx, id, map[string]interface{}{
		"name":   "Super Goblin",
		"max_hp": 50,
	})
	require.NoError(t, err)

	updated, err := store.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Super Goblin", updated.Name)
	assert.Equal(t, 50, updated.MaxHP)

	// Delete
	err = store.Delete(ctx, id)
	require.NoError(t, err)

	_, err = store.GetByID(ctx, id)
	assert.ErrorIs(t, err, storage.ErrNotFound)
}
