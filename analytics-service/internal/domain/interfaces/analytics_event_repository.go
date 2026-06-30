package interfaces

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type AnalyticsEventRepository interface {
	Create(ctx context.Context, event *entities.AnalyticsEvent) error
	GetByID(ctx context.Context, id string) (*entities.AnalyticsEvent, error)
	ListByType(ctx context.Context, eventType entities.EventType, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	ListByChannel(ctx context.Context, channelID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	CountByType(ctx context.Context, eventType entities.EventType, from, to time.Time) (int64, error)
	CountByUser(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error)
}
