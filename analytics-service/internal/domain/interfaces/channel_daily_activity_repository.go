package interfaces

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type ChannelDailyActivityRepository interface {
	Create(ctx context.Context, activity *entities.ChannelDailyActivity) error
	GetByChannelAndDate(ctx context.Context, channelID string, date time.Time) (*entities.ChannelDailyActivity, error)
	Upsert(ctx context.Context, activity *entities.ChannelDailyActivity) error
	ListByChannel(ctx context.Context, channelID string, from, to time.Time) ([]*entities.ChannelDailyActivity, error)
	ListByDate(ctx context.Context, date time.Time) ([]*entities.ChannelDailyActivity, error)
	GetTopChannels(ctx context.Context, from, to time.Time, limit int) ([]*entities.ChannelDailyActivity, error)
	CountActiveChannels(ctx context.Context, date time.Time) (int64, error)
}
