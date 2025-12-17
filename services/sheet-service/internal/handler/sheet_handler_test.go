// sheet_handler.go - sheet_handler_test.go (без моков)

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
	"sheet-service/internal/service"
	"sheet-service/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Простая тестовая реализация интерфейса SheetServiceInterface
type testSheetService struct{}

func (t *testSheetService) CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error) {
	return &models.Monster{
		ID:          uuid.New().String(),
		Name:        d.Name,
		MaxHP:       d.MaxHP,
		AC:          d.AC,
		Str:         d.Str,
		Dex:         d.Dex,
		Con:         d.Con,
		Int:         d.Int,
		Wis:         d.Wis,
		Cha:         d.Cha,
		Experience:  d.Experience,
		Description: d.Description,
		CreatedBy:   d.CreatedBy,
		Status:      d.Status,
	}, nil
}

func (t *testSheetService) GetMonster(ctx context.Context, id string) (*models.Monster, error) {
	return &models.Monster{
		ID:    id,
		Name:  "Test Monster",
		MaxHP: 50,
		AC:    15,
	}, nil
}

func (t *testSheetService) GetAllMonsters(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	return []*models.Monster{
		{
			ID:        "1",
			Name:      "Test Monster 1",
			MaxHP:     30,
			AC:        12,
			CreatedBy: userID.String(),
			Status:    "private",
		},
	}, nil
}

func (t *testSheetService) UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error) {
	return &models.Monster{
		ID:    id,
		Name:  "Updated Monster",
		MaxHP: 100,
		AC:    18,
	}, nil
}

func (t *testSheetService) DeleteMonster(ctx context.Context, id string) error {
	return nil
}

func setupTestRouter() (*gin.Engine, *testSheetService) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	testService := &testSheetService{}
	testHandler := handler.NewHandler(testService)

	// Настраиваем маршруты как в routes.go
	router.GET("/health", testHandler.Health)
	router.GET("/v1/monsters", testHandler.GetAllMonsters)
	router.GET("/v1/monsters/:id", testHandler.GetMonster)
	router.POST("/v1/monsters", testHandler.CreateMonster)
	router.PATCH("/v1/monsters/:id", testHandler.UpdateMonster)
	router.DELETE("/v1/monsters/:id", testHandler.DeleteMonster)

	return router, testService
}

func TestHandler_GetAllMonsters_NoUserID(t *testing.T) {
	router, _ := setupTestRouter()

	req := httptest.NewRequest("GET", "/v1/monsters", nil)
	// Нет заголовка X-User-ID
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "unauthorized", response["error"])
}

func TestHandler_CreateMonster_Success(t *testing.T) {
	router, _ := setupTestRouter()

	requestBody := map[string]interface{}{
		"name":        "Test Goblin",
		"maxHP":       24,
		"ac":          15,
		"str":         8,
		"dex":         14,
		"con":         10,
		"int":         8,
		"wis":         10,
		"cha":         8,
		"experience":  50,
		"description": "A test goblin",
		"createdBy":   "test-user",
		"status":      "private",
	}

	body, _ := json.Marshal(requestBody)
	req := httptest.NewRequest("POST", "/v1/monsters", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var monster models.Monster
	err := json.Unmarshal(w.Body.Bytes(), &monster)
	assert.NoError(t, err)
	assert.Equal(t, "Test Goblin", monster.Name)
	assert.Equal(t, 24, monster.MaxHP)
	assert.Equal(t, "test-user", monster.CreatedBy)
}

func TestHandler_CreateMonster_InvalidJSON(t *testing.T) {
	router, _ := setupTestRouter()

	// Некорректный JSON
	req := httptest.NewRequest("POST", "/v1/monsters", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]string
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "Invalid JSON", response["error"])
}

func TestHandler_GetMonster_Success(t *testing.T) {
	router, _ := setupTestRouter()

	testID := "test-monster-id"
	req := httptest.NewRequest("GET", "/v1/monsters/"+testID, nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var monster models.Monster
	err := json.Unmarshal(w.Body.Bytes(), &monster)
	assert.NoError(t, err)
	assert.Equal(t, "Test Monster", monster.Name)
	assert.Equal(t, 50, monster.MaxHP)
}

func TestHandler_DeleteMonster_Success(t *testing.T) {
	router, _ := setupTestRouter()

	testID := "delete-id"
	req := httptest.NewRequest("DELETE", "/v1/monsters/"+testID, nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, 0, w.Body.Len())
}

func TestHandler_InterfaceCompatibility(t *testing.T) {
	// Проверяем что testSheetService реализует интерфейс
	var _ service.SheetServiceInterface = (*testSheetService)(nil)

	testService := &testSheetService{}
	testHandler := handler.NewHandler(testService)

	assert.NotNil(t, testHandler)
	assert.NotNil(t, testHandler.Service)
}
