package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	cerrors "github.com/vela-platform/chat-service/internal/core/errors"
)

// PresenceRepository — реализация PresenceRepository на Redis.
type PresenceRepository struct {
	client *redis.Client
}

// NewPresenceRepository создаёт новый PresenceRepository.
func NewPresenceRepository(client *redis.Client) *PresenceRepository {
	return &PresenceRepository{client: client}
}

func (r *PresenceRepository) onlineKey(userID string) string {
	return fmt.Sprintf("presence:online:%s", userID)
}

func (r *PresenceRepository) typingKey(userID, chatID string) string {
	return fmt.Sprintf("presence:typing:%s:%s", userID, chatID)
}

func (r *PresenceRepository) sessionKey(userID, sessionID string) string {
	return fmt.Sprintf("presence:session:%s:%s", userID, sessionID)
}

func (r *PresenceRepository) lastSeenKey(userID string) string {
	return fmt.Sprintf("presence:lastseen:%s", userID)
}

func (r *PresenceRepository) callStateKey(chatID string) string {
	return fmt.Sprintf("call:%s", chatID)
}

// SetOnline устанавливает пользователя онлайн.
func (r *PresenceRepository) SetOnline(userID string) error {
	ctx := context.Background()
	if err := r.client.Set(ctx, r.onlineKey(userID), "1", 0).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to set online status")
	}
	if err := r.client.Set(ctx, r.lastSeenKey(userID), time.Now().Unix(), 0).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to set last seen")
	}
	return nil
}

// SetOffline устанавливает пользователя оффлайн.
func (r *PresenceRepository) SetOffline(userID string) error {
	ctx := context.Background()
	if err := r.client.Del(ctx, r.onlineKey(userID)).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_DEL_FAILED", "failed to set offline status")
	}
	if err := r.client.Set(ctx, r.lastSeenKey(userID), time.Now().Unix(), 0).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to set last seen")
	}
	return nil
}

// SetTyping устанавливает статус "печатает".
func (r *PresenceRepository) SetTyping(userID, chatID string) error {
	ctx := context.Background()
	if err := r.client.Set(ctx, r.typingKey(userID, chatID), "1", 5*time.Second).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to set typing status")
	}
	return nil
}

// IsOnline проверяет, онлайн ли пользователь.
func (r *PresenceRepository) IsOnline(userID string) (bool, error) {
	ctx := context.Background()
	val, err := r.client.Get(ctx, r.onlineKey(userID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, cerrors.Wrap(err, "REDIS_GET_FAILED", "failed to check online status")
	}
	return val == "1", nil
}

// GetLastSeen возвращает время последней активности.
func (r *PresenceRepository) GetLastSeen(userID string) (int64, error) {
	ctx := context.Background()
	val, err := r.client.Get(ctx, r.lastSeenKey(userID)).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		return 0, cerrors.Wrap(err, "REDIS_GET_FAILED", "failed to get last seen")
	}
	return val, nil
}

// GetOnlineUsers возвращает список онлайн-пользователей.
func (r *PresenceRepository) GetOnlineUsers() ([]string, error) {
	ctx := context.Background()
	iter := r.client.Scan(ctx, 0, "presence:online:*", 100).Iterator()
	var users []string
	for iter.Next(ctx) {
		key := iter.Val()
		// Извлекаем userID из ключа "presence:online:{userID}"
		userID := key[len("presence:online:"):]
		users = append(users, userID)
	}
	if err := iter.Err(); err != nil {
		return nil, cerrors.Wrap(err, "REDIS_SCAN_FAILED", "failed to scan online users")
	}
	return users, nil
}

// RegisterSession регистрирует WS-сессию пользователя.
func (r *PresenceRepository) RegisterSession(userID, sessionID string) error {
	ctx := context.Background()
	if err := r.client.Set(ctx, r.sessionKey(userID, sessionID), "1", 24*time.Hour).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to register session")
	}
	return nil
}

// UnregisterSession 注销WS-сеcсии.
func (r *PresenceRepository) UnregisterSession(userID, sessionID string) error {
	ctx := context.Background()
	if err := r.client.Del(ctx, r.sessionKey(userID, sessionID)).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_DEL_FAILED", "failed to unregister session")
	}
	return nil
}

// GetUserSessions возвращает активные сессии пользователя.
func (r *PresenceRepository) GetUserSessions(userID string) ([]string, error) {
	ctx := context.Background()
	iter := r.client.Scan(ctx, 0, r.sessionKey(userID, "*"), 100).Iterator()
	var sessions []string
	prefix := fmt.Sprintf("presence:session:%s:", userID)
	for iter.Next(ctx) {
		key := iter.Val()
		sessionID := key[len(prefix):]
		sessions = append(sessions, sessionID)
	}
	if err := iter.Err(); err != nil {
		return nil, cerrors.Wrap(err, "REDIS_SCAN_FAILED", "failed to scan sessions")
	}
	return sessions, nil
}

// presenceData используется для сериализации/десериализации состояния присутствия.
type presenceData struct {
	Status    string `json:"status"`
	LastSeen  int64  `json:"last_seen"`
	ChatID    string `json:"chat_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
}

func marshalPresence(data presenceData) (string, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalPresence(s string) (presenceData, error) {
	var data presenceData
	if err := json.Unmarshal([]byte(s), &data); err != nil {
		return presenceData{}, err
	}
	return data, nil
}

// SetCallState stores call state in Redis with a TTL.
func (r *PresenceRepository) SetCallState(chatID string, state []byte, ttl time.Duration) error {
	ctx := context.Background()
	if err := r.client.Set(ctx, r.callStateKey(chatID), state, ttl).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_SET_FAILED", "failed to set call state")
	}
	return nil
}

// GetCallState retrieves call state from Redis.
func (r *PresenceRepository) GetCallState(chatID string) ([]byte, error) {
	ctx := context.Background()
	val, err := r.client.Get(ctx, r.callStateKey(chatID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, cerrors.Wrap(err, "REDIS_GET_FAILED", "failed to get call state")
	}
	return val, nil
}

// DeleteCallState removes call state from Redis.
func (r *PresenceRepository) DeleteCallState(chatID string) error {
	ctx := context.Background()
	if err := r.client.Del(ctx, r.callStateKey(chatID)).Err(); err != nil {
		return cerrors.Wrap(err, "REDIS_DEL_FAILED", "failed to delete call state")
	}
	return nil
}