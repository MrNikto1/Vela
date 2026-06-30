package services

import (
	"context"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type InAppService interface {
	Send(ctx context.Context, userID string, notification *entities.Notification) error
	Broadcast(ctx context.Context, userIDs []string, notification *entities.Notification) error
}

type TemplateService interface {
	Render(templateName string, data map[string]interface{}) (title, body string, err error)
}

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl int) error
	Delete(ctx context.Context, key string) error
}
