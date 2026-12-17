package repository

import (
	"context"
	"encoding/json"
	"time"

	"searching-for-lost-items/search_service/internal/domain"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(addr string) *RedisRepository {
	return &RedisRepository{client: redis.NewClient(&redis.Options{Addr: addr})}
}

func (r *RedisRepository) SaveCandidate(ctx context.Context, item *domain.ItemPayload) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	// Сохраняем в множество активных кандидатов по типу
	key := "candidates:" + item.Type
	return r.client.HSet(ctx, key, item.ID, data).Err()
}

func (r *RedisRepository) GetCandidatesByType(ctx context.Context, itemType string) ([]domain.ItemPayload, error) {
	key := "candidates:" + itemType
	res, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var list []domain.ItemPayload
	for _, val := range res {
		var it domain.ItemPayload
		if err := json.Unmarshal([]byte(val), &it); err == nil {
			list = append(list, it)
		}
	}
	return list, nil
}

func (r *RedisRepository) CacheMatch(ctx context.Context, m *domain.Match) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, "match:"+m.ID, data, 12*time.Hour).Err()
}
