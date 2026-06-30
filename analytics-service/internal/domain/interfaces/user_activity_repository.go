package interfaces

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type UserActivityRepository interface {
	Create(ctx context.Context, activity *entities.UserActivity) error
	GetByID(ctx context.Context, id string) (*entities.UserActivity, error)
	ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.UserActivity, error)
	ListRecent(ctx context.Context, limit, offset int) ([]*entities.UserActivity, error)
	CountByUserAndType(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error)
}
