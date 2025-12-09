package service_test

import (
	"context"
	"testing"

	"sheet-service/internal/dto"
	"sheet-service/internal/service"
	"sheet-service/pkg/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

//go:generate mockgen -source=../storage/repository.go -destination=mocks/mock_repository.go

type mockMonsterRepo struct {
	mock.Mock
}

func (m *mockMonsterRepo) Create(ctx context.Context, monster *models.Monster) (string, error) {
	args := m.Called(ctx, monster)
	return args.String(0), args.Error(1)
}

func (m *mockMonsterRepo) GetByID(ctx context.Context, id string) (*models.Monster, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Monster), args.Error(1)
}

func (m *mockMonsterRepo) GetAll(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.Monster), args.Error(1)
}

func (m *mockMonsterRepo) Update(ctx context.Context, id string, update map[string]interface{}) error {
	args := m.Called(ctx, id, update)
	return args.Error(0)
}

func (m *mockMonsterRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestSheetService_CreateMonster(t *testing.T) {
	mockRepo := new(mockMonsterRepo)
	svc := service.NewSheetService(mockRepo)

	dtoInput := dto.MonsterCreateDTO{
		Name:        "Orc",
		MaxHP:       30,
		AC:          13,
		Str:         16,
		Dex:         12,
		Con:         16,
		Int:         7,
		Wis:         11,
		Cha:         10,
		Experience:  200,
		Description: "Большой и злой",
		CreatedBy:   "GM",
	}

	expectedID := uuid.New().String()

	mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.Monster")).
		Return(expectedID, nil).
		Run(func(args mock.Arguments) {
			monster := args.Get(1).(*models.Monster)
			monster.ID = expectedID
		})

	result, err := svc.CreateMonster(context.Background(), dtoInput)

	assert.NoError(t, err)
	assert.Equal(t, expectedID, result.ID)
	assert.Equal(t, "Orc", result.Name)
	assert.Equal(t, "private", result.Status) // дефолтное значение
	mockRepo.AssertExpectations(t)
}
