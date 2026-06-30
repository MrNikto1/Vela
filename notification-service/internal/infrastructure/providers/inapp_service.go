package providers

import (
	"context"
	"encoding/json"
	"log"

	"github.com/vela-platform/notification-service/internal/domain/entities"
	"github.com/vela-platform/notification-service/internal/domain/services"
)

type inAppService struct {
	cache services.CacheService
}

func NewInAppService(cache services.CacheService) *inAppService {
	return &inAppService{cache: cache}
}

func (s *inAppService) Send(ctx context.Context, userID string, notification *entities.Notification) error {
	log.Printf("[InAppService] Sending in-app notification to user %s: %s", userID, notification.Title)

	data, err := json.Marshal(notification)
	if err != nil {
		return err
	}

	key := "inapp:" + userID
	return s.cache.Set(ctx, key, string(data), 86400)
}

func (s *inAppService) Broadcast(ctx context.Context, userIDs []string, notification *entities.Notification) error {
	for _, uid := range userIDs {
		if err := s.Send(ctx, uid, notification); err != nil {
			log.Printf("[InAppService] Failed to broadcast to user %s: %v", uid, err)
		}
	}
	return nil
}
