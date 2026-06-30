package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/vela-platform/auth-service/internal/domain/services"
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
	if err != nil {
		return "", fmt.Errorf("failed to get from cache: %w", err)
	}
	return val, nil
}

func (c *redisCache) Set(ctx context.Context, key, value string, ttlSeconds int) error {
	ttl := time.Duration(ttlSeconds) * time.Second
	if err := c.client.Set(ctx, key, value, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}
	return nil
}

func (c *redisCache) Delete(ctx context.Context, key string) error {
	if err := c.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete from cache: %w", err)
	}
	return nil
}

func CacheKeys() struct {
	TwoFactorCode func(userID string) string
	RateLimit     func(endpoint, identifier string) string
	Session       func(jti string) string
} {
	return struct {
		TwoFactorCode func(userID string) string
		RateLimit     func(endpoint, identifier string) string
		Session       func(jti string) string
	}{
		TwoFactorCode: func(userID string) string { return "2fa:code:" + userID },
		RateLimit:     func(endpoint, identifier string) string { return "rate_limit:" + endpoint + ":" + identifier },
		Session:       func(jti string) string { return "session:" + jti },
	}
}
