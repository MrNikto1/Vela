package tests

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func newRedisClient(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	t.Cleanup(func() { client.Close() })

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("Redis ping failed: %v", err)
	}
	return client
}

func TestRedis_SetGet(t *testing.T) {
	client := newRedisClient(t)
	ctx := context.Background()

	err := client.Set(ctx, "test:key", "hello-world", 0).Err()
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, err := client.Get(ctx, "test:key").Result()
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if val != "hello-world" {
		t.Errorf("Expected 'hello-world', got '%s'", val)
	}
}

func TestRedis_TTL(t *testing.T) {
	client := newRedisClient(t)
	ctx := context.Background()

	err := client.Set(ctx, "test:ttl", "expires-soon", 2*time.Second).Err()
	if err != nil {
		t.Fatalf("Set with TTL failed: %v", err)
	}

	ttl, err := client.TTL(ctx, "test:ttl").Result()
	if err != nil {
		t.Fatalf("TTL query failed: %v", err)
	}
	if ttl <= 0 || ttl > 3*time.Second {
		t.Errorf("Expected TTL ~2s, got %v", ttl)
	}

	// wait for expiration
	time.Sleep(3 * time.Second)

	exists, err := client.Exists(ctx, "test:ttl").Result()
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists != 0 {
		t.Error("Expected key to be expired")
	}
}

func TestRedis_Delete(t *testing.T) {
	client := newRedisClient(t)
	ctx := context.Background()

	client.Set(ctx, "test:delete", "value", 0)
	err := client.Del(ctx, "test:delete").Err()
	if err != nil {
		t.Fatalf("Del failed: %v", err)
	}

	exists, err := client.Exists(ctx, "test:delete").Result()
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if exists != 0 {
		t.Error("Expected key to be deleted")
	}
}

func TestRedis_RateLimiting(t *testing.T) {
	client := newRedisClient(t)
	ctx := context.Background()
	key := "ratelimit:testuser:login"

	// Simulate 5 failed attempts in a window
	for i := range 5 {
		val, err := client.Incr(ctx, key).Result()
		if err != nil {
			t.Fatalf("Incr failed: %v", err)
		}
		if val != int64(i+1) {
			t.Errorf("Expected count %d, got %d", i+1, val)
		}
		client.Expire(ctx, key, 15*time.Minute)
	}

	count, err := client.Get(ctx, key).Int()
	if err != nil {
		t.Fatalf("Get count failed: %v", err)
	}
	if count != 5 {
		t.Errorf("Expected count 5, got %d", count)
	}

	// exceed threshold
	if count >= 5 {
		client.Set(ctx, "blocked:testuser", true, 15*time.Minute)
	}

	blocked, err := client.Get(ctx, "blocked:testuser").Bool()
	if err != nil {
		t.Fatalf("Get blocked failed: %v", err)
	}
	if !blocked {
		t.Error("Expected user to be blocked after 5 attempts")
	}

	client.Del(ctx, key, "blocked:testuser")
}

func TestRedis_KeyPatterns(t *testing.T) {
	client := newRedisClient(t)
	ctx := context.Background()

	entries := map[string]string{
		"session:user-1:tok-1":  "active",
		"session:user-1:tok-2":  "active",
		"session:user-2:tok-3":  "active",
		"cache:user:user-1":     `{"name":"Alice"}`,
		"cache:user:user-2":     `{"name":"Bob"}`,
	}
	for k, v := range entries {
		client.Set(ctx, k, v, 0)
	}

	keys, err := client.Keys(ctx, "session:user-1:*").Result()
	if err != nil {
		t.Fatalf("Keys pattern failed: %v", err)
	}
	if len(keys) != 2 {
		t.Errorf("Expected 2 session keys for user-1, got %d: %v", len(keys), keys)
	}

	client.FlushAll(ctx)
}
