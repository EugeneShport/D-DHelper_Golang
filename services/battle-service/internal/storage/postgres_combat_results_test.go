// package storage_test
//
// import (
//
//	"context"
//	"encoding/json"
//	"strconv"
//	"testing"
//	"time"
//
//	"battle-service/internal/storage"
//	"battle-service/pkg/models"
//
//	"github.com/google/uuid"
//	"github.com/stretchr/testify/assert"
//
// )
//
// // Настройка тестовой БД
//
//	func setupTestDB(t *testing.T) *storage.PostgresCombatResultsRepository {
//		db, err := storage.ConnectPostgres("postgres://user:pass@localhost:5432/testdb?sslmode=disable")
//		if err != nil {
//			t.Fatalf("cannot connect to test db: %v", err)
//		}
//		return storage.NewPostgresCombatResultsRepository(db)
//	}
//
//	func TestSaveAndGetMultipleCombatResults(t *testing.T) {
//		ctx := context.Background()
//		repo := setupTestDB(t)
//
//		results := []*models.CombatResult{
//			{
//				ID:         uuid.New(),
//				InstanceID: uuid.New(),
//				TemplateID: uuid.New(),
//				CreatedBy:  uuid.New(),
//				Summary:    json.RawMessage(`{"damage":5,"healing":3}`),
//				CreatedAt:  time.Now(),
//			},
//			{
//				ID:         uuid.New(),
//				InstanceID: uuid.New(),
//				TemplateID: uuid.New(),
//				CreatedBy:  uuid.New(),
//				Summary:    json.RawMessage(`{"damage":12,"effect":"stun"}`),
//				CreatedAt:  time.Now(),
//			},
//		}
//
//		for _, r := range results {
//			err := repo.SaveCombatResult(ctx, r)
//			assert.NoError(t, err)
//		}
//
//		for _, r := range results {
//			got, err := repo.GetCombatResult(ctx, r.InstanceID)
//			assert.NoError(t, err)
//			assert.NotNil(t, got)
//			assert.Equal(t, r.ID, got.ID)
//			assert.JSONEq(t, string(r.Summary), string(got.Summary))
//		}
//	}
//
//	func TestSaveCombatResult_InvalidJSON(t *testing.T) {
//		ctx := context.Background()
//		repo := setupTestDB(t)
//
//		// Создаём результат с "некорректным" JSON — Postgres jsonb все равно принимает
//		result := &models.CombatResult{
//			ID:         uuid.New(),
//			InstanceID: uuid.New(),
//			TemplateID: uuid.New(),
//			CreatedBy:  uuid.New(),
//			Summary:    json.RawMessage(`invalid json`), // просто строка
//			CreatedAt:  time.Now(),
//		}
//
//		err := repo.SaveCombatResult(ctx, result)
//		assert.NoError(t, err, "Postgres позволяет сохранять любой jsonb, даже некорректный")
//	}
//
//	func TestGetCombatResult_EmptySummary(t *testing.T) {
//		ctx := context.Background()
//		repo := setupTestDB(t)
//
//		instanceID := uuid.New()
//		result := &models.CombatResult{
//			ID:         uuid.New(),
//			InstanceID: instanceID,
//			TemplateID: uuid.New(),
//			CreatedBy:  uuid.New(),
//			Summary:    json.RawMessage(`{}`),
//			CreatedAt:  time.Now(),
//		}
//
//		err := repo.SaveCombatResult(ctx, result)
//		assert.NoError(t, err)
//
//		got, err := repo.GetCombatResult(ctx, instanceID)
//		assert.NoError(t, err)
//		assert.NotNil(t, got)
//		assert.JSONEq(t, "{}", string(got.Summary))
//	}
//
//	func TestGetCombatResult_MultipleInstancesSameTemplate(t *testing.T) {
//		ctx := context.Background()
//		repo := setupTestDB(t)
//
//		templateID := uuid.New()
//		for i := 0; i < 3; i++ {
//			result := &models.CombatResult{
//				ID:         uuid.New(),
//				InstanceID: uuid.New(),
//				TemplateID: templateID,
//				CreatedBy:  uuid.New(),
//				// исправлено: strconv.Itoa(i) вместо string('0'+i)
//				Summary:   json.RawMessage(`{"turns":` + strconv.Itoa(i) + `}`),
//				CreatedAt: time.Now(),
//			}
//			err := repo.SaveCombatResult(ctx, result)
//			assert.NoError(t, err)
//		}
//	}
package storage_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"regexp"
	"testing"
	"time"

	"battle-service/internal/storage"
	"battle-service/pkg/models"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func setupCombatRepo(t *testing.T) (*storage.PostgresCombatResultsRepository, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	repo := storage.NewPostgresCombatResultsRepository(db)
	return repo, mock
}

func TestSaveCombatResult_Success(t *testing.T) {
	repo, mock := setupCombatRepo(t)
	ctx := context.Background()

	result := &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: uuid.New(),
		TemplateID: uuid.New(),
		CreatedBy:  uuid.New(),
		Summary:    json.RawMessage(`{"damage":5}`),
		CreatedAt:  time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO combat_results
		 (id, instance_id, template_id, created_by, summary, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)
	`)).
		WithArgs(result.ID, result.InstanceID, result.TemplateID, result.CreatedBy, result.Summary, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.SaveCombatResult(ctx, result)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetCombatResult_Success(t *testing.T) {
	repo, mock := setupCombatRepo(t)
	ctx := context.Background()

	instanceID := uuid.New()
	resultID := uuid.New()
	summary := json.RawMessage(`{"damage":10}`)

	rows := sqlmock.NewRows([]string{"id", "instance_id", "template_id", "created_by", "summary", "created_at"}).
		AddRow(resultID, instanceID, uuid.New(), uuid.New(), summary, time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, instance_id, template_id, created_by, summary, created_at
         FROM combat_results
         WHERE instance_id=$1
	`)).
		WithArgs(instanceID).
		WillReturnRows(rows)

	got, err := repo.GetCombatResult(ctx, instanceID)
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.Equal(t, resultID, got.ID)
	assert.JSONEq(t, string(summary), string(got.Summary))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetCombatResult_NotFound(t *testing.T) {
	repo, mock := setupCombatRepo(t)
	ctx := context.Background()

	instanceID := uuid.New()
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, instance_id, template_id, created_by, summary, created_at
         FROM combat_results
         WHERE instance_id=$1
	`)).
		WithArgs(instanceID).
		WillReturnError(sql.ErrNoRows)

	got, err := repo.GetCombatResult(ctx, instanceID)
	assert.NoError(t, err)
	assert.Nil(t, got)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestSaveCombatResult_EmptySummary(t *testing.T) {
	repo, mock := setupCombatRepo(t)
	ctx := context.Background()

	result := &models.CombatResult{
		ID:         uuid.New(),
		InstanceID: uuid.New(),
		TemplateID: uuid.New(),
		CreatedBy:  uuid.New(),
		Summary:    json.RawMessage(`{}`),
		CreatedAt:  time.Now(),
	}

	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO combat_results
		 (id, instance_id, template_id, created_by, summary, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6)
	`)).
		WithArgs(result.ID, result.InstanceID, result.TemplateID, result.CreatedBy, result.Summary, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err := repo.SaveCombatResult(ctx, result)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetCombatResult_JSONFields(t *testing.T) {
	repo, mock := setupCombatRepo(t)
	ctx := context.Background()

	instanceID := uuid.New()
	summary := json.RawMessage(`{"damage":7,"effects":["burn","stun"]}`)
	resultID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "instance_id", "template_id", "created_by", "summary", "created_at"}).
		AddRow(resultID, instanceID, uuid.New(), uuid.New(), summary, time.Now())

	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id, instance_id, template_id, created_by, summary, created_at
         FROM combat_results
         WHERE instance_id=$1
	`)).WithArgs(instanceID).WillReturnRows(rows)

	got, err := repo.GetCombatResult(ctx, instanceID)
	assert.NoError(t, err)
	assert.NotNil(t, got)
	assert.JSONEq(t, string(summary), string(got.Summary))
	assert.NoError(t, mock.ExpectationsWereMet())
}
