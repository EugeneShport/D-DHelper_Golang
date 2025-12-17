// routes.go - routes_test.go (исправленная версия)

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"sheet-service/internal/dto"
	"sheet-service/internal/handler"
	"sheet-service/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Простая тестовая реализация, совместимая с service.SheetServiceInterface
type testService struct{}

func (t *testService) CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error) {
	return &models.Monster{
		ID:        uuid.New().String(),
		Name:      d.Name,
		MaxHP:     d.MaxHP,
		AC:        d.AC,
		CreatedBy: d.CreatedBy,
		Status:    "private",
	}, nil
}

func (t *testService) GetMonster(ctx context.Context, id string) (*models.Monster, error) {
	if id == "" {
		return nil, assert.AnError
	}
	return &models.Monster{
		ID:    id,
		Name:  "Test Monster",
		MaxHP: 50,
		AC:    15,
	}, nil
}

func (t *testService) GetAllMonsters(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	return []*models.Monster{
		{
			ID:        "1",
			Name:      "Monster 1",
			MaxHP:     30,
			AC:        12,
			CreatedBy: userID.String(),
			Status:    "private",
		},
	}, nil
}

func (t *testService) UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error) {
	return &models.Monster{
		ID:    id,
		Name:  "Updated Monster",
		MaxHP: 100,
	}, nil
}

func (t *testService) DeleteMonster(ctx context.Context, id string) error {
	if id == "" {
		return assert.AnError
	}
	return nil
}

func TestSetupRoutes_HealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestSetupRoutes_MetricsEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Prometheus метрики возвращают 200
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSetupRoutes_GetAllMonsters_NoUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	// Без заголовка X-User-ID middleware вернет 401
	req := httptest.NewRequest("GET", "/v1/monsters", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestSetupRoutes_GetMonster_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	// Для GET /monsters/:id не требуется X-User-ID (проверяем только что маршрут работает)
	req := httptest.NewRequest("GET", "/v1/monsters/test-id", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var monster models.Monster
	err := json.Unmarshal(w.Body.Bytes(), &monster)
	assert.NoError(t, err)
	assert.Equal(t, "Test Monster", monster.Name)
}

func TestSetupRoutes_CreateMonster_WithUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	requestBody := map[string]interface{}{
		"name":      "New Monster",
		"maxHP":     25,
		"ac":        13,
		"createdBy": "test-user",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest("POST", "/v1/monsters", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "test-user-id") // Middleware требует этот заголовок
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Создание должно пройти успешно
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSetupRoutes_CreateMonster_InvalidJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	req := httptest.NewRequest("POST", "/v1/monsters", bytes.NewBufferString("{invalid json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "test-user-id")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSetupRoutes_UpdateMonster_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	requestBody := map[string]interface{}{
		"name":  "Updated Name",
		"maxHP": 100,
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest("PATCH", "/v1/monsters/update-id", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "test-user-id")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSetupRoutes_DeleteMonster_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	req := httptest.NewRequest("DELETE", "/v1/monsters/delete-id", nil)
	req.Header.Set("X-User-ID", "test-user-id")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestSetupRoutes_InvalidRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	req := httptest.NewRequest("GET", "/nonexistent-route", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSetupRoutes_V1PrefixRequired(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testService{}
	testHandler := handler.NewHandler(testService)

	handler.SetupRoutes(router, testHandler)

	// Без /v1 префикса маршруты не работают
	req := httptest.NewRequest("GET", "/monsters", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
