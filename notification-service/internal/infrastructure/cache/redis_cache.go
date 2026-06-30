package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vela-platform/notification-service/internal/domain/services"
)

type redisCache struct {
	client *redis.Client
}

func NewRedisCache(addr, password string, db int) services.CacheService {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &redisCache{client: client}
}

func (c *redisCache) Get(ctx context.Context, key string) (string, error) {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

func (c *redisCache) Set(ctx context.Context, key, value string, ttlSeconds int) error {
	return c.client.Set(ctx, key, value, time.Duration(ttlSeconds)*time.Second).Err()
}

func (c *redisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func CacheKeys() struct {
	NotificationKey func(userID string) string
	PreferenceKey   func(userID string) string
} {
	return struct {
		NotificationKey func(userID string) string
		PreferenceKey   func(userID string) string
	}{
		NotificationKey: func(userID string) string {
			return fmt.Sprintf("notifications:%s", userID)
		},
		PreferenceKey: func(userID string) string {
			return fmt.Sprintf("preferences:%s", userID)
		},
	}
}
