package interfaces

import (
	"context"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type NotificationRepository interface {
	GetByID(ctx context.Context, id string) (*entities.Notification, error)
	ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error)
	ListByUserIDAndChannel(ctx context.Context, userID string, channel entities.NotificationChannel, limit, offset int) ([]*entities.Notification, error)
	Create(ctx context.Context, notification *entities.Notification) error
	UpdateStatus(ctx context.Context, id string, status entities.NotificationStatus) error
	MarkAsRead(ctx context.Context, id string) error
	MarkAllAsRead(ctx context.Context, userID string) (int64, error)
	CountUnreadByUserID(ctx context.Context, userID string) (int, error)
}

type PreferenceRepository interface {
	GetByUserID(ctx context.Context, userID string) (*entities.NotificationPreference, error)
	Upsert(ctx context.Context, preference *entities.NotificationPreference) error
}
