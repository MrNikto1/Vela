package interfaces

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type UserDailyMetricRepository interface {
	Create(ctx context.Context, metric *entities.UserDailyMetric) error
	GetByUserAndDate(ctx context.Context, userID string, date time.Time) (*entities.UserDailyMetric, error)
	Upsert(ctx context.Context, metric *entities.UserDailyMetric) error
	ListByUser(ctx context.Context, userID string, from, to time.Time) ([]*entities.UserDailyMetric, error)
	ListByDate(ctx context.Context, date time.Time) ([]*entities.UserDailyMetric, error)
	GetTopUsers(ctx context.Context, from, to time.Time, limit int) ([]*entities.UserDailyMetric, error)
	CountActiveUsers(ctx context.Context, date time.Time) (int64, error)
}
