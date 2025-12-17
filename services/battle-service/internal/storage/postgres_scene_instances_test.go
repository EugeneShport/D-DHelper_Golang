// package storage_test
//
// import (
//
//	"context"
//	"encoding/json"
//	"testing"
//	"time"
//
//	"battle-service/internal/storage"
//	"battle-service/pkg/models"
//
//	"github.com/DATA-DOG/go-sqlmock"
//	"github.com/google/uuid"
//	"github.com/stretchr/testify/assert"
//
// )
//
//	func setupSceneInstanceRepo(t *testing.T) (*storage.PostgresSceneInstanceRepository, sqlmock.Sqlmock) {
//		db, mock, err := sqlmock.New()
//		if err != nil {
//			t.Fatalf("cannot create sqlmock: %v", err)
//		}
//		return storage.NewPostgresSceneInstanceRepository(db), mock
//	}
//
//	func TestCreateAndGetSceneInstance(t *testing.T) {
//		repo, mock := setupSceneInstanceRepo(t)
//		ctx := context.Background()
//
//		inst := &models.SceneInstance{
//			ID:          uuid.New(),
//			TemplateID:  uuid.New(),
//			CurrentTurn: 1,
//			RoundNumber: 1,
//			Status:      "active",
//			Players:     []models.PlayerInstance{{ID: "p1"}},
//			Monsters:    []models.MonsterInstance{{ID: "m1"}},
//			TurnOrder:   []string{"p1", "m1"},
//			CreatedAt:   time.Now(),
//			UpdatedAt:   time.Now(),
//		}
//
//		playersJSON, _ := json.Marshal(inst.Players)
//		monstersJSON, _ := json.Marshal(inst.Monsters)
//		orderJSON, _ := json.Marshal(inst.TurnOrder)
//
//		mock.ExpectExec(`INSERT INTO scene_instances`).
//			WithArgs(
//				inst.ID, inst.TemplateID, playersJSON, monstersJSON, orderJSON,
//				inst.CurrentTurn, inst.RoundNumber, inst.Status, sqlmock.AnyArg(), inst.CreatedAt, inst.UpdatedAt,
//			).WillReturnResult(sqlmock.NewResult(1, 1))
//
//		err := repo.CreateSceneInstance(ctx, inst, uuid.New())
//		assert.NoError(t, err)
//
//		// GetSceneInstanceByID
//		rows := sqlmock.NewRows([]string{
//			"id", "template_id", "players", "monsters", "turn_order",
//			"current_turn", "round", "status", "created_at", "updated_at",
//		}).AddRow(inst.ID, inst.TemplateID, playersJSON, monstersJSON, orderJSON,
//			inst.CurrentTurn, inst.RoundNumber, inst.Status, inst.CreatedAt, inst.UpdatedAt)
//
//		mock.ExpectQuery(`SELECT id, template_id, players, monsters, turn_order, current_turn, round, status, created_at, updated_at FROM scene_instances WHERE id=`).
//			WithArgs(inst.ID).WillReturnRows(rows)
//
//		got, err := repo.GetSceneInstanceByID(ctx, inst.ID)
//		assert.NoError(t, err)
//		assert.Equal(t, inst.ID, got.ID)
//		assert.Equal(t, inst.Players[0].ID, got.Players[0].ID)
//	}
//
//	func TestUpdateAndFinishSceneInstance(t *testing.T) {
//		repo, mock := setupSceneInstanceRepo(t)
//		ctx := context.Background()
//
//		inst := &models.SceneInstance{
//			ID:          uuid.New(),
//			Players:     []models.PlayerInstance{{ID: "p1"}},
//			Monsters:    []models.MonsterInstance{{ID: "m1"}},
//			TurnOrder:   []string{"p1", "m1"},
//			CurrentTurn: 2,
//			RoundNumber: 1,
//			Status:      "active",
//			UpdatedAt:   time.Now(),
//		}
//
//		playersJSON, _ := json.Marshal(inst.Players)
//		monstersJSON, _ := json.Marshal(inst.Monsters)
//		orderJSON, _ := json.Marshal(inst.TurnOrder)
//
//		mock.ExpectExec(`UPDATE scene_instances`).
//			WithArgs(inst.ID, playersJSON, monstersJSON, orderJSON,
//				inst.CurrentTurn, inst.RoundNumber, inst.Status, sqlmock.AnyArg(),
//			).WillReturnResult(sqlmock.NewResult(1, 1))
//
//		err := repo.UpdateSceneInstance(ctx, inst)
//		assert.NoError(t, err)
//
//		// FinishSceneInstance
//		mock.ExpectExec(`UPDATE scene_instances SET status='finished', updated_at=`).
//			WithArgs(inst.ID, sqlmock.AnyArg()).
//			WillReturnResult(sqlmock.NewResult(1, 1))
//
//		err = repo.FinishSceneInstance(ctx, inst.ID)
//		assert.NoError(t, err)
//	}
//
//	func TestSetPlayers(t *testing.T) {
//		repo, mock := setupSceneInstanceRepo(t)
//		ctx := context.Background()
//
//		instID := uuid.New()
//		players := []models.PlayerInstance{{ID: "p1"}}
//		playersJSON, _ := json.Marshal(players)
//
//		mock.ExpectExec(`UPDATE scene_instances`).
//			WithArgs(instID, playersJSON).
//			WillReturnResult(sqlmock.NewResult(1, 1))
//
//		err := repo.SetPlayers(ctx, instID, players)
//		assert.NoError(t, err)
//	}
package storage_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"battle-service/internal/storage"
	"battle-service/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Setup sqlmock
func setupMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	return db, mock
}

func TestCreateAndGetSceneInstance(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := storage.NewPostgresSceneInstanceRepository(db)
	ctx := context.Background()

	instanceID := uuid.New()
	instance := &models.SceneInstance{
		ID:          instanceID,
		TemplateID:  uuid.New(),
		Players:     []models.PlayerInstance{{ID: "p1", Name: "Alice"}},
		Monsters:    []models.MonsterInstance{{ID: "m1", Name: "Goblin"}},
		TurnOrder:   []string{"p1", "m1"},
		CurrentTurn: 0,
		RoundNumber: 1,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Marshal JSON fields
	playersJSON, _ := json.Marshal(instance.Players)
	monstersJSON, _ := json.Marshal(instance.Monsters)
	turnJSON, _ := json.Marshal(instance.TurnOrder)

	mock.ExpectExec(`INSERT INTO scene_instances`).
		WithArgs(
			instance.ID,
			instance.TemplateID,
			playersJSON,
			monstersJSON,
			turnJSON,
			instance.CurrentTurn,
			instance.RoundNumber,
			instance.Status,
			sqlmock.AnyArg(), // created_by
			instance.CreatedAt,
			instance.UpdatedAt,
		).WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.CreateSceneInstance(ctx, instance, uuid.New())
	assert.NoError(t, err)

	// Mock SELECT for GetSceneInstanceByID
	mock.ExpectQuery(`SELECT id, template_id, players, monsters, turn_order, current_turn, round, status, created_at, updated_at FROM scene_instances WHERE id=\$1`).
		WithArgs(instanceID).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "template_id", "players", "monsters", "turn_order",
			"current_turn", "round", "status", "created_at", "updated_at",
		}).AddRow(
			instance.ID,
			instance.TemplateID,
			playersJSON,
			monstersJSON,
			turnJSON,
			instance.CurrentTurn,
			instance.RoundNumber,
			instance.Status,
			instance.CreatedAt,
			instance.UpdatedAt,
		))

	got, err := repo.GetSceneInstanceByID(ctx, instanceID)
	assert.NoError(t, err)
	assert.Equal(t, instance.ID, got.ID)
	assert.Equal(t, instance.Players[0].Name, got.Players[0].Name)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateSceneInstance(t *testing.T) {
	db, mock := setupMockDB(t)
	defer db.Close()

	repo := storage.NewPostgresSceneInstanceRepository(db)
	ctx := context.Background()

	instance := &models.SceneInstance{
		ID:        uuid.New(),
		Players:   []models.PlayerInstance{{ID: "p1"}},
		Monsters:  []models.MonsterInstance{{ID: "m1"}},
		TurnOrder: []string{"p1", "m1"},
	}

	playersJSON, _ := json.Marshal(instance.Players)
	monstersJSON, _ := json.Marshal(instance.Monsters)
	turnJSON, _ := json.Marshal(instance.TurnOrder)

	mock.ExpectExec(`UPDATE scene_instances`).
		WithArgs(
			instance.ID,
			playersJSON,
			monstersJSON,
			turnJSON,
			instance.CurrentTurn,
			instance.RoundNumber,
			instance.Status,
			sqlmock.AnyArg(), // updated_at
		).WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.UpdateSceneInstance(ctx, instance)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}
