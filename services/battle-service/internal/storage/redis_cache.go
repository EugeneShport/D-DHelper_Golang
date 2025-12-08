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

func (c *RedisCache) CacheBattleState(ctx context.Context, sceneID uuid.UUID, state *models.BattleState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal battle state: %w", err)
	}
	key := fmt.Sprintf("battle_state:%s", sceneID.String())
	return c.client.Set(ctx, key, data, 24*time.Hour).Err()
}

func (c *RedisCache) GetCachedBattleState(ctx context.Context, sceneID uuid.UUID) (*models.BattleState, error) {
	key := fmt.Sprintf("battle_state:%s", sceneID.String())
	data, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get cached battle state: %w", err)
	}

	var state models.BattleState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("unmarshal battle state: %w", err)
	}
	return &state, nil
}

func (c *RedisCache) DeleteCachedBattleState(ctx context.Context, sceneID uuid.UUID) error {
	key := fmt.Sprintf("battle_state:%s", sceneID.String())
	return c.client.Del(ctx, key).Err()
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
