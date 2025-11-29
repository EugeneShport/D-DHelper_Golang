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

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockSheetService struct {
	mock.Mock
}

func (m *mockSheetService) CreateMonster(ctx context.Context, d dto.MonsterCreateDTO) (*models.Monster, error) {
	args := m.Called(ctx, d)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Monster), args.Error(1)
}

func (m *mockSheetService) GetAllMonsters(ctx context.Context) ([]*models.Monster, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.Monster), args.Error(1)
}

func (m *mockSheetService) GetMonster(ctx context.Context, id string) (*models.Monster, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Monster), args.Error(1)
}

func (m *mockSheetService) UpdateMonster(ctx context.Context, id string, update map[string]interface{}) (*models.Monster, error) {
	args := m.Called(ctx, id, update)
	return args.Get(0).(*models.Monster), args.Error(1)
}

func (m *mockSheetService) DeleteMonster(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestHandler_CreateMonster_Success(t *testing.T) {

	mockSvc := new(mockSheetService)

	expectedMonster := &models.Monster{
		ID:        uuid.New().String(),
		Name:      "Goblin",
		MaxHP:     7,
		AC:        15,
		CreatedBy: "player1",
		Status:    "private",
	}

	mockSvc.On("CreateMonster", mock.Anything, mock.Anything).Return(expectedMonster, nil)

	h := handler.NewHandler(mockSvc)

	body := []byte(`{
		"name": "Goblin",
		"maxHP": 7,
		"ac": 15,
		"str": 8, "dex": 14, "con": 10,
		"int": 10, "wis": 8, "cha": 8,
		"createdBy": "player1"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/v1/monsters", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.MonstersHandler(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp models.Monster
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.Equal(t, "Goblin", resp.Name)
	assert.Equal(t, expectedMonster.ID, resp.ID)

	mockSvc.AssertExpectations(t)
}
