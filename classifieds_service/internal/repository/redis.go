package repository

import (
	"context"
	"encoding/json"
	"time"

	"searching-for-lost-items/classifieds_service/internal/domain"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(addr string) *RedisRepository {
	return &RedisRepository{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (r *RedisRepository) SetActiveAnnouncement(ctx context.Context, a *domain.Announcement) error {
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, "announcement:"+a.ID, data, 24*time.Hour).Err()
}

func (r *RedisRepository) GetActiveAnnouncement(ctx context.Context, id string) (*domain.Announcement, error) {
	data, err := r.client.Get(ctx, "announcement:"+id).Bytes()
	if err != nil {
		return nil, err
	}
	var a domain.Announcement
	err = json.Unmarshal(data, &a)
	return &a, err
}
