package interfaces

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type PlatformDailyMetricRepository interface {
	Create(ctx context.Context, metric *entities.PlatformDailyMetric) error
	GetByDate(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error)
	Upsert(ctx context.Context, metric *entities.PlatformDailyMetric) error
	List(ctx context.Context, from, to time.Time) ([]*entities.PlatformDailyMetric, error)
	GetLatest(ctx context.Context) (*entities.PlatformDailyMetric, error)
}

type PlatformWeeklyMetricRepository interface {
	Create(ctx context.Context, metric *entities.PlatformWeeklyMetric) error
	GetByWeek(ctx context.Context, weekStart time.Time) (*entities.PlatformWeeklyMetric, error)
	Upsert(ctx context.Context, metric *entities.PlatformWeeklyMetric) error
	List(ctx context.Context, from, to time.Time) ([]*entities.PlatformWeeklyMetric, error)
}

type PlatformMonthlyMetricRepository interface {
	Create(ctx context.Context, metric *entities.PlatformMonthlyMetric) error
	GetByMonth(ctx context.Context, monthStart time.Time) (*entities.PlatformMonthlyMetric, error)
	Upsert(ctx context.Context, metric *entities.PlatformMonthlyMetric) error
	List(ctx context.Context, from, to time.Time) ([]*entities.PlatformMonthlyMetric, error)
}
