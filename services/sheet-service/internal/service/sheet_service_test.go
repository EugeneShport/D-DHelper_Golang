// sheet_service_test.go - исправленная версия БЕЗ моков

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"sheet-service/internal/dto"
	"sheet-service/pkg/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestMonsterRepository заглушка для тестирования
type TestMonsterRepository struct {
	Monsters map[string]*models.Monster
}

func NewTestMonsterRepository() *TestMonsterRepository {
	return &TestMonsterRepository{
		Monsters: make(map[string]*models.Monster),
	}
}

func (r *TestMonsterRepository) Create(ctx context.Context, m *models.Monster) (string, error) {
	id := uuid.New().String()
	m.ID = id
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	r.Monsters[id] = m
	return id, nil
}

func (r *TestMonsterRepository) GetByID(ctx context.Context, id string) (*models.Monster, error) {
	monster, exists := r.Monsters[id]
	if !exists {
		return nil, errors.New("not found")
	}
	return monster, nil
}

func (r *TestMonsterRepository) GetAll(ctx context.Context, userID uuid.UUID) ([]*models.Monster, error) {
	var monsters []*models.Monster
	for _, monster := range r.Monsters {
		if monster.Status == "public" || monster.CreatedBy == userID.String() {
			monsters = append(monsters, monster)
		}
	}
	return monsters, nil
}

func (r *TestMonsterRepository) Update(ctx context.Context, id string, update map[string]interface{}) error {
	monster, exists := r.Monsters[id]
	if !exists {
		return errors.New("not found")
	}

	if name, ok := update["name"]; ok {
		monster.Name = name.(string)
	}
	if maxHP, ok := update["max_hp"]; ok {
		monster.MaxHP = maxHP.(int)
	}
	if ac, ok := update["ac"]; ok {
		monster.AC = ac.(int)
	}
	if status, ok := update["status"]; ok {
		monster.Status = status.(string)
	}

	monster.UpdatedAt = time.Now()
	return nil
}

func (r *TestMonsterRepository) Delete(ctx context.Context, id string) error {
	_, exists := r.Monsters[id]
	if !exists {
		return errors.New("not found")
	}
	delete(r.Monsters, id)
	return nil
}

func TestSheetService_CreateMonster_DefaultStatus(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	createDTO := dto.MonsterCreateDTO{
		Name:      "Test Monster",
		MaxHP:     100,
		AC:        15,
		CreatedBy: "user123",
		// Status не указан - должен быть "private" по умолчанию
	}

	monster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)
	assert.NotNil(t, monster)
	assert.Equal(t, "Test Monster", monster.Name)
	assert.Equal(t, 100, monster.MaxHP)
	assert.Equal(t, 15, monster.AC)
	assert.Equal(t, "private", monster.Status) // Проверка дефолтного значения
	assert.NotEmpty(t, monster.ID)
	assert.NotZero(t, monster.CreatedAt)
}

func TestSheetService_CreateMonster_WithCustomStatus(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	createDTO := dto.MonsterCreateDTO{
		Name:      "Public Monster",
		MaxHP:     50,
		AC:        12,
		CreatedBy: "admin",
		Status:    "public", // Явно указанный статус
	}

	monster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)
	assert.Equal(t, "Public Monster", monster.Name)
	assert.Equal(t, "public", monster.Status)
	assert.Equal(t, "admin", monster.CreatedBy)
}

func TestSheetService_GetMonster_Success(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	// Сначала создаем монстра
	createDTO := dto.MonsterCreateDTO{
		Name:      "Test Monster",
		MaxHP:     100,
		AC:        15,
		CreatedBy: "user123",
	}

	createdMonster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)

	// Затем получаем его
	foundMonster, err := service.GetMonster(ctx, createdMonster.ID)
	assert.NoError(t, err)
	assert.NotNil(t, foundMonster)
	assert.Equal(t, createdMonster.ID, foundMonster.ID)
	assert.Equal(t, "Test Monster", foundMonster.Name)
}

func TestSheetService_GetMonster_NotFound(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	monster, err := service.GetMonster(ctx, "non-existent-id")
	assert.Error(t, err)
	assert.Nil(t, monster)
}

func TestSheetService_GetAllMonsters(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	userID := uuid.New()

	// Создаем несколько монстров
	monster1 := dto.MonsterCreateDTO{
		Name:      "My Private Monster",
		MaxHP:     100,
		AC:        15,
		CreatedBy: userID.String(),
		Status:    "private",
	}

	monster2 := dto.MonsterCreateDTO{
		Name:      "Public Monster",
		MaxHP:     80,
		AC:        12,
		CreatedBy: "other-user",
		Status:    "public",
	}

	monster3 := dto.MonsterCreateDTO{
		Name:      "Other Private",
		MaxHP:     60,
		AC:        10,
		CreatedBy: "other-user",
		Status:    "private",
	}

	_, err := service.CreateMonster(ctx, monster1)
	assert.NoError(t, err)

	_, err = service.CreateMonster(ctx, monster2)
	assert.NoError(t, err)

	_, err = service.CreateMonster(ctx, monster3)
	assert.NoError(t, err)

	// Получаем все монстры для пользователя
	monsters, err := service.GetAllMonsters(ctx, userID)
	assert.NoError(t, err)
	assert.Len(t, monsters, 2) // Должны получить: свой private + все public
}

func TestSheetService_UpdateMonster_Success(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	// Создаем монстра
	createDTO := dto.MonsterCreateDTO{
		Name:      "Old Monster",
		MaxHP:     50,
		AC:        10,
		CreatedBy: "user123",
		Status:    "private",
	}

	createdMonster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)

	// Обновляем его
	updateData := map[string]interface{}{
		"name":   "Updated Monster",
		"max_hp": 100,
		"status": "public",
	}

	updatedMonster, err := service.UpdateMonster(ctx, createdMonster.ID, updateData)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Monster", updatedMonster.Name)
	assert.Equal(t, 100, updatedMonster.MaxHP)
	assert.Equal(t, "public", updatedMonster.Status)
}

func TestSheetService_UpdateMonster_NotFound(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	updateData := map[string]interface{}{
		"name": "Updated Name",
	}

	monster, err := service.UpdateMonster(ctx, "non-existent-id", updateData)
	assert.Error(t, err)
	assert.Nil(t, monster)
}

func TestSheetService_UpdateMonster_EmptyUpdate(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	// Создаем монстра
	createDTO := dto.MonsterCreateDTO{
		Name:      "Test Monster",
		MaxHP:     50,
		AC:        10,
		CreatedBy: "user123",
	}

	createdMonster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)

	// Пытаемся обновить с пустым map
	updatedMonster, err := service.UpdateMonster(ctx, createdMonster.ID, map[string]interface{}{})
	assert.NoError(t, err)
	assert.NotNil(t, updatedMonster)
	assert.Equal(t, createdMonster.Name, updatedMonster.Name) // Имя не должно измениться
}

func TestSheetService_DeleteMonster_Success(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	// Создаем монстра
	createDTO := dto.MonsterCreateDTO{
		Name:      "Monster to Delete",
		MaxHP:     50,
		AC:        10,
		CreatedBy: "user123",
	}

	createdMonster, err := service.CreateMonster(ctx, createDTO)
	assert.NoError(t, err)

	// Удаляем его
	err = service.DeleteMonster(ctx, createdMonster.ID)
	assert.NoError(t, err)

	// Проверяем, что удален
	monster, err := service.GetMonster(ctx, createdMonster.ID)
	assert.Error(t, err)
	assert.Nil(t, monster)
}

func TestSheetService_DeleteMonster_NotFound(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)
	ctx := context.Background()

	err := service.DeleteMonster(ctx, "non-existent-id")
	assert.Error(t, err)
}

func TestSheetService_InterfaceImplementation(t *testing.T) {
	repo := NewTestMonsterRepository()
	service := NewSheetService(repo)

	// Проверяем, что сервис реализует интерфейс
	var _ SheetServiceInterface = service
	assert.NotNil(t, service)
}

func TestDTO_Conversion(t *testing.T) {
	// Тест для метода ToMap() из DTO
	name := "Updated Name"
	maxHP := 200
	status := "public"

	updateDTO := dto.MonsterUpdateDTO{
		Name:   &name,
		MaxHP:  &maxHP,
		Status: &status,
	}

	resultMap := updateDTO.ToMap()

	assert.Equal(t, "Updated Name", resultMap["name"])
	assert.Equal(t, 200, resultMap["max_hp"])
	assert.Equal(t, "public", resultMap["status"])
	assert.Equal(t, 3, len(resultMap))

	// Проверка частичного обновления
	name2 := "Partial Update"
	updateDTO2 := dto.MonsterUpdateDTO{
		Name: &name2,
	}

	resultMap2 := updateDTO2.ToMap()
	assert.Equal(t, "Partial Update", resultMap2["name"])
	assert.Equal(t, 1, len(resultMap2))

	// Проверка пустого обновления
	updateDTO3 := dto.MonsterUpdateDTO{}
	resultMap3 := updateDTO3.ToMap()
	assert.Equal(t, 0, len(resultMap3))
}
