package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"GoVanish/internal/core/domain"

	"github.com/redis/go-redis/v9"
)

type RedisFileRepository struct {
	client *redis.Client
}

func NewRedisFileRepository(addr, password string, db int) *RedisFileRepository {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisFileRepository{client: rdb}
}

func (r *RedisFileRepository) Save(ctx context.Context, metadata *domain.FileMetadata, ttl int64) error {
	data, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	return r.client.Set(ctx, metadata.ID, data, time.Duration(ttl)*time.Minute).Err()
}

func (r *RedisFileRepository) Get(ctx context.Context, id string) (*domain.FileMetadata, error) {
	val, err := r.client.Get(ctx, id).Result()
	if err == redis.Nil {
		return nil, errors.New("file not found or expired")
	}
	if err != nil {
		return nil, err
	}

	var metadata domain.FileMetadata
	if err := json.Unmarshal([]byte(val), &metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &metadata, nil
}

func (r *RedisFileRepository) Delete(ctx context.Context, id string) error {
	return r.client.Del(ctx, id).Err()
}

func (r *RedisFileRepository) Exists(ctx context.Context, id string) (bool, error) {
	count, err := r.client.Exists(ctx, id).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
