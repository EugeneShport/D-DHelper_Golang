package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"battle-service/pkg/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// SceneInstance cache
//
// Redis хранит "активный бой", чтобы ускорять операции между ходами.

func (c *RedisCache) CacheSceneInstance(ctx context.Context, instance *models.SceneInstance) error {
	data, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("marshal scene instance: %w", err)
	}

	key := fmt.Sprintf("scene_instance:%s", instance.ID.String())
	return c.client.Set(ctx, key, data, 24*time.Hour).Err()
}

func (c *RedisCache) GetCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) (*models.SceneInstance, error) {
	key := fmt.Sprintf("scene_instance:%s", instanceID.String())

	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get cached instance: %w", err)
	}

	var inst models.SceneInstance
	if err := json.Unmarshal(data, &inst); err != nil {
		return nil, fmt.Errorf("unmarshal cached instance: %w", err)
	}

	return &inst, nil
}

func (c *RedisCache) DeleteCachedSceneInstance(ctx context.Context, instanceID uuid.UUID) error {
	key := fmt.Sprintf("scene_instance:%s", instanceID.String())
	return c.client.Del(ctx, key).Err()
}

// SceneTemplate cache
//
// При активации боя шаблон подгружается из Postgres
func (c *RedisCache) CacheSceneTemplate(ctx context.Context, tmpl *models.SceneTemplate) error {
	data, err := json.Marshal(tmpl)
	if err != nil {
		return fmt.Errorf("marshal scene template: %w", err)
	}

	key := fmt.Sprintf("scene_template:%s", tmpl.ID.String())
	return c.client.Set(ctx, key, data, 48*time.Hour).Err()
}

func (c *RedisCache) GetCachedSceneTemplate(ctx context.Context, templateID uuid.UUID) (*models.SceneTemplate, error) {
	key := fmt.Sprintf("scene_template:%s", templateID.String())

	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get cached template: %w", err)
	}

	var tmpl models.SceneTemplate
	if err := json.Unmarshal(data, &tmpl); err != nil {
		return nil, fmt.Errorf("unmarshal cached template: %w", err)
	}

	return &tmpl, nil
}

// Быстрые действия или оповещения между ходами.
func (c *RedisCache) CacheTurnBuffer(ctx context.Context, instanceID uuid.UUID, data any) error {
	serialized, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal turn buffer: %w", err)
	}

	key := fmt.Sprintf("turn_buffer:%s", instanceID.String())
	return c.client.Set(ctx, key, serialized, 5*time.Minute).Err()
}

func (c *RedisCache) GetTurnBuffer(ctx context.Context, instanceID uuid.UUID, dest any) error {
	key := fmt.Sprintf("turn_buffer:%s", instanceID.String())

	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get turn buffer: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("unmarshal turn buffer: %w", err)
	}

	return nil
}

func (c *RedisCache) ClearTurnBuffer(ctx context.Context, instanceID uuid.UUID) error {
	key := fmt.Sprintf("turn_buffer:%s", instanceID.String())
	return c.client.Del(ctx, key).Err()
}

func (c *RedisCache) Save(
	ctx context.Context,
	instance *models.SceneInstance,
) error {
	key := "scene:instance:" + instance.ID.String()
	return c.client.Set(ctx, key, instance, 0).Err()
}

func ConnectRedis(addr, password string, dbNum int) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       dbNum,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return rdb, nil
}
