package storage_test

import (
	"context"
	"github.com/redis/go-redis/v9"

	"testing"

	"battle-service/internal/storage"
	"battle-service/pkg/models"

	"github.com/alicebob/miniredis/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func setupRedis(t *testing.T) (*storage.RedisCache, *miniredis.Miniredis) {
	srv, err := miniredis.Run()
	assert.NoError(t, err)

	// Создаём реальный go-redis клиент, подключаясь к miniredis
	rdbClient := redis.NewClient(&redis.Options{
		Addr: srv.Addr(),
	})

	cache := storage.NewRedisCache(rdbClient)

	return cache, srv
}

func TestRedisCache_SaveAndGetSceneInstance(t *testing.T) {
	cache, _ := setupRedis(t)
	ctx := context.Background()

	instance := &models.SceneInstance{
		ID:         uuid.New(),
		TemplateID: uuid.New(),
		Players:    nil,
		Monsters:   nil,
		TurnOrder:  nil,
	}

	err := cache.SaveRuntimeInstance(ctx, instance)
	assert.NoError(t, err)

	got, err := cache.GetCachedSceneInstance(ctx, instance.ID)
	assert.NoError(t, err)
	assert.Equal(t, instance.ID, got.ID)
}

func TestRedisCache_TurnBuffer(t *testing.T) {
	cache, srv := setupRedis(t)
	ctx := context.Background()

	instanceID := uuid.New()
	data := map[string]int{"damage": 10}

	// Сохраняем
	err := cache.CacheTurnBuffer(ctx, instanceID, data)
	assert.NoError(t, err)

	// Получаем
	var got map[string]int
	err = cache.GetTurnBuffer(ctx, instanceID, &got)
	assert.NoError(t, err)
	assert.Equal(t, data, got)

	// Удаляем
	err = cache.ClearTurnBuffer(ctx, instanceID)
	assert.NoError(t, err)

	// Проверяем, что ключ удалён
	key := "turn_buffer:" + instanceID.String()
	assert.False(t, srv.Exists(key), "Turn buffer key should be removed from Redis")
}

func TestRedisCache_CacheSceneTemplate(t *testing.T) {
	cache, srv := setupRedis(t)
	ctx := context.Background()

	tmpl := &models.SceneTemplate{
		ID:   uuid.New(),
		Name: "Test Scene",
	}

	err := cache.CacheSceneTemplate(ctx, tmpl)
	assert.NoError(t, err)

	got, err := cache.GetCachedSceneTemplate(ctx, tmpl.ID)
	assert.NoError(t, err)
	assert.Equal(t, tmpl.ID, got.ID)

	// Проверяем удаление
	key := "scene_template:" + tmpl.ID.String()
	srv.Del(key)
	got, err = cache.GetCachedSceneTemplate(ctx, tmpl.ID)
	assert.NoError(t, err)
	assert.Nil(t, got)
}
