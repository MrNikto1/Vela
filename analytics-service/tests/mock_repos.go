package tests

import (
	"context"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

type MockAnalyticsEventRepo struct {
	CreateFunc       func(ctx context.Context, event *entities.AnalyticsEvent) error
	GetByIDFunc      func(ctx context.Context, id string) (*entities.AnalyticsEvent, error)
	ListByTypeFunc   func(ctx context.Context, eventType entities.EventType, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	ListByUserFunc   func(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	ListByChannelFunc func(ctx context.Context, channelID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error)
	CountByTypeFunc  func(ctx context.Context, eventType entities.EventType, from, to time.Time) (int64, error)
	CountByUserFunc  func(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error)
}

func (m *MockAnalyticsEventRepo) Create(ctx context.Context, event *entities.AnalyticsEvent) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, event)
	}
	return nil
}

func (m *MockAnalyticsEventRepo) GetByID(ctx context.Context, id string) (*entities.AnalyticsEvent, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockAnalyticsEventRepo) ListByType(ctx context.Context, eventType entities.EventType, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	if m.ListByTypeFunc != nil {
		return m.ListByTypeFunc(ctx, eventType, from, to, limit, offset)
	}
	return nil, nil
}

func (m *MockAnalyticsEventRepo) ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID, from, to, limit, offset)
	}
	return nil, nil
}

func (m *MockAnalyticsEventRepo) ListByChannel(ctx context.Context, channelID string, from, to time.Time, limit, offset int) ([]*entities.AnalyticsEvent, error) {
	if m.ListByChannelFunc != nil {
		return m.ListByChannelFunc(ctx, channelID, from, to, limit, offset)
	}
	return nil, nil
}

func (m *MockAnalyticsEventRepo) CountByType(ctx context.Context, eventType entities.EventType, from, to time.Time) (int64, error) {
	if m.CountByTypeFunc != nil {
		return m.CountByTypeFunc(ctx, eventType, from, to)
	}
	return 0, nil
}

func (m *MockAnalyticsEventRepo) CountByUser(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error) {
	if m.CountByUserFunc != nil {
		return m.CountByUserFunc(ctx, userID, eventType, from, to)
	}
	return 0, nil
}

type MockUserActivityRepo struct {
	CreateFunc          func(ctx context.Context, activity *entities.UserActivity) error
	GetByIDFunc         func(ctx context.Context, id string) (*entities.UserActivity, error)
	ListByUserFunc      func(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.UserActivity, error)
	ListRecentFunc      func(ctx context.Context, limit, offset int) ([]*entities.UserActivity, error)
	CountByUserAndTypeFunc func(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error)
}

func (m *MockUserActivityRepo) Create(ctx context.Context, activity *entities.UserActivity) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, activity)
	}
	return nil
}

func (m *MockUserActivityRepo) GetByID(ctx context.Context, id string) (*entities.UserActivity, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockUserActivityRepo) ListByUser(ctx context.Context, userID string, from, to time.Time, limit, offset int) ([]*entities.UserActivity, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID, from, to, limit, offset)
	}
	return nil, nil
}

func (m *MockUserActivityRepo) ListRecent(ctx context.Context, limit, offset int) ([]*entities.UserActivity, error) {
	if m.ListRecentFunc != nil {
		return m.ListRecentFunc(ctx, limit, offset)
	}
	return nil, nil
}

func (m *MockUserActivityRepo) CountByUserAndType(ctx context.Context, userID string, eventType entities.EventType, from, to time.Time) (int64, error) {
	if m.CountByUserAndTypeFunc != nil {
		return m.CountByUserAndTypeFunc(ctx, userID, eventType, from, to)
	}
	return 0, nil
}

type MockChannelDailyActivityRepo struct {
	CreateFunc             func(ctx context.Context, activity *entities.ChannelDailyActivity) error
	GetByChannelAndDateFunc func(ctx context.Context, channelID string, date time.Time) (*entities.ChannelDailyActivity, error)
	UpsertFunc             func(ctx context.Context, activity *entities.ChannelDailyActivity) error
	ListByChannelFunc      func(ctx context.Context, channelID string, from, to time.Time) ([]*entities.ChannelDailyActivity, error)
	ListByDateFunc         func(ctx context.Context, date time.Time) ([]*entities.ChannelDailyActivity, error)
	GetTopChannelsFunc     func(ctx context.Context, from, to time.Time, limit int) ([]*entities.ChannelDailyActivity, error)
	CountActiveChannelsFunc func(ctx context.Context, date time.Time) (int64, error)
}

func (m *MockChannelDailyActivityRepo) Create(ctx context.Context, activity *entities.ChannelDailyActivity) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, activity)
	}
	return nil
}

func (m *MockChannelDailyActivityRepo) GetByChannelAndDate(ctx context.Context, channelID string, date time.Time) (*entities.ChannelDailyActivity, error) {
	if m.GetByChannelAndDateFunc != nil {
		return m.GetByChannelAndDateFunc(ctx, channelID, date)
	}
	return nil, nil
}

func (m *MockChannelDailyActivityRepo) Upsert(ctx context.Context, activity *entities.ChannelDailyActivity) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, activity)
	}
	return nil
}

func (m *MockChannelDailyActivityRepo) ListByChannel(ctx context.Context, channelID string, from, to time.Time) ([]*entities.ChannelDailyActivity, error) {
	if m.ListByChannelFunc != nil {
		return m.ListByChannelFunc(ctx, channelID, from, to)
	}
	return nil, nil
}

func (m *MockChannelDailyActivityRepo) ListByDate(ctx context.Context, date time.Time) ([]*entities.ChannelDailyActivity, error) {
	if m.ListByDateFunc != nil {
		return m.ListByDateFunc(ctx, date)
	}
	return nil, nil
}

func (m *MockChannelDailyActivityRepo) GetTopChannels(ctx context.Context, from, to time.Time, limit int) ([]*entities.ChannelDailyActivity, error) {
	if m.GetTopChannelsFunc != nil {
		return m.GetTopChannelsFunc(ctx, from, to, limit)
	}
	return nil, nil
}

func (m *MockChannelDailyActivityRepo) CountActiveChannels(ctx context.Context, date time.Time) (int64, error) {
	if m.CountActiveChannelsFunc != nil {
		return m.CountActiveChannelsFunc(ctx, date)
	}
	return 0, nil
}

type MockUserDailyMetricRepo struct {
	CreateFunc          func(ctx context.Context, metric *entities.UserDailyMetric) error
	GetByUserAndDateFunc func(ctx context.Context, userID string, date time.Time) (*entities.UserDailyMetric, error)
	UpsertFunc          func(ctx context.Context, metric *entities.UserDailyMetric) error
	ListByUserFunc      func(ctx context.Context, userID string, from, to time.Time) ([]*entities.UserDailyMetric, error)
	ListByDateFunc      func(ctx context.Context, date time.Time) ([]*entities.UserDailyMetric, error)
	GetTopUsersFunc     func(ctx context.Context, from, to time.Time, limit int) ([]*entities.UserDailyMetric, error)
	CountActiveUsersFunc func(ctx context.Context, date time.Time) (int64, error)
}

func (m *MockUserDailyMetricRepo) Create(ctx context.Context, metric *entities.UserDailyMetric) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, metric)
	}
	return nil
}

func (m *MockUserDailyMetricRepo) GetByUserAndDate(ctx context.Context, userID string, date time.Time) (*entities.UserDailyMetric, error) {
	if m.GetByUserAndDateFunc != nil {
		return m.GetByUserAndDateFunc(ctx, userID, date)
	}
	return nil, nil
}

func (m *MockUserDailyMetricRepo) Upsert(ctx context.Context, metric *entities.UserDailyMetric) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, metric)
	}
	return nil
}

func (m *MockUserDailyMetricRepo) ListByUser(ctx context.Context, userID string, from, to time.Time) ([]*entities.UserDailyMetric, error) {
	if m.ListByUserFunc != nil {
		return m.ListByUserFunc(ctx, userID, from, to)
	}
	return nil, nil
}

func (m *MockUserDailyMetricRepo) ListByDate(ctx context.Context, date time.Time) ([]*entities.UserDailyMetric, error) {
	if m.ListByDateFunc != nil {
		return m.ListByDateFunc(ctx, date)
	}
	return nil, nil
}

func (m *MockUserDailyMetricRepo) GetTopUsers(ctx context.Context, from, to time.Time, limit int) ([]*entities.UserDailyMetric, error) {
	if m.GetTopUsersFunc != nil {
		return m.GetTopUsersFunc(ctx, from, to, limit)
	}
	return nil, nil
}

func (m *MockUserDailyMetricRepo) CountActiveUsers(ctx context.Context, date time.Time) (int64, error) {
	if m.CountActiveUsersFunc != nil {
		return m.CountActiveUsersFunc(ctx, date)
	}
	return 0, nil
}

type MockPlatformDailyMetricRepo struct {
	CreateFunc  func(ctx context.Context, metric *entities.PlatformDailyMetric) error
	GetByDateFunc func(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error)
	UpsertFunc  func(ctx context.Context, metric *entities.PlatformDailyMetric) error
	ListFunc    func(ctx context.Context, from, to time.Time) ([]*entities.PlatformDailyMetric, error)
	GetLatestFunc func(ctx context.Context) (*entities.PlatformDailyMetric, error)
}

func (m *MockPlatformDailyMetricRepo) Create(ctx context.Context, metric *entities.PlatformDailyMetric) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformDailyMetricRepo) GetByDate(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error) {
	if m.GetByDateFunc != nil {
		return m.GetByDateFunc(ctx, date)
	}
	return nil, nil
}

func (m *MockPlatformDailyMetricRepo) Upsert(ctx context.Context, metric *entities.PlatformDailyMetric) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformDailyMetricRepo) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformDailyMetric, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, from, to)
	}
	return nil, nil
}

func (m *MockPlatformDailyMetricRepo) GetLatest(ctx context.Context) (*entities.PlatformDailyMetric, error) {
	if m.GetLatestFunc != nil {
		return m.GetLatestFunc(ctx)
	}
	return nil, nil
}

type MockPlatformWeeklyMetricRepo struct {
	CreateFunc   func(ctx context.Context, metric *entities.PlatformWeeklyMetric) error
	GetByWeekFunc func(ctx context.Context, weekStart time.Time) (*entities.PlatformWeeklyMetric, error)
	UpsertFunc   func(ctx context.Context, metric *entities.PlatformWeeklyMetric) error
	ListFunc     func(ctx context.Context, from, to time.Time) ([]*entities.PlatformWeeklyMetric, error)
}

func (m *MockPlatformWeeklyMetricRepo) Create(ctx context.Context, metric *entities.PlatformWeeklyMetric) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformWeeklyMetricRepo) GetByWeek(ctx context.Context, weekStart time.Time) (*entities.PlatformWeeklyMetric, error) {
	if m.GetByWeekFunc != nil {
		return m.GetByWeekFunc(ctx, weekStart)
	}
	return nil, nil
}

func (m *MockPlatformWeeklyMetricRepo) Upsert(ctx context.Context, metric *entities.PlatformWeeklyMetric) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformWeeklyMetricRepo) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformWeeklyMetric, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, from, to)
	}
	return nil, nil
}

type MockPlatformMonthlyMetricRepo struct {
	CreateFunc    func(ctx context.Context, metric *entities.PlatformMonthlyMetric) error
	GetByMonthFunc func(ctx context.Context, monthStart time.Time) (*entities.PlatformMonthlyMetric, error)
	UpsertFunc    func(ctx context.Context, metric *entities.PlatformMonthlyMetric) error
	ListFunc      func(ctx context.Context, from, to time.Time) ([]*entities.PlatformMonthlyMetric, error)
}

func (m *MockPlatformMonthlyMetricRepo) Create(ctx context.Context, metric *entities.PlatformMonthlyMetric) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformMonthlyMetricRepo) GetByMonth(ctx context.Context, monthStart time.Time) (*entities.PlatformMonthlyMetric, error) {
	if m.GetByMonthFunc != nil {
		return m.GetByMonthFunc(ctx, monthStart)
	}
	return nil, nil
}

func (m *MockPlatformMonthlyMetricRepo) Upsert(ctx context.Context, metric *entities.PlatformMonthlyMetric) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, metric)
	}
	return nil
}

func (m *MockPlatformMonthlyMetricRepo) List(ctx context.Context, from, to time.Time) ([]*entities.PlatformMonthlyMetric, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, from, to)
	}
	return nil, nil
}
