package entities

import "time"

type PlatformDailyMetric struct {
	ID               string
	Date             time.Time
	DailyActiveUsers int64
	TotalMessages    int64
	TotalCalls       int64
	TotalCallsDuration int64
	TotalFiles       int64
	TotalReactions   int64
	TotalVoiceMessages int64
	TotalUsers       int64
	NewUsers         int64
	ActiveChannels   int64
	MessagesPerUser  float64
	CreatedAt        time.Time
}

func NewPlatformDailyMetric(id string, date time.Time) *PlatformDailyMetric {
	return &PlatformDailyMetric{
		ID:        id,
		Date:      date.Truncate(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
}

type PlatformWeeklyMetric struct {
	ID               string
	WeekStart        time.Time
	WeekEnd          time.Time
	WeeklyActiveUsers int64
	TotalMessages    int64
	TotalCalls       int64
	TotalCallsDuration int64
	TotalFiles       int64
	NewUsers         int64
	CreatedAt        time.Time
}

func NewPlatformWeeklyMetric(id string, weekStart time.Time) *PlatformWeeklyMetric {
	return &PlatformWeeklyMetric{
		ID:        id,
		WeekStart: weekStart.Truncate(24 * time.Hour),
		WeekEnd:   weekStart.AddDate(0, 0, 7).Truncate(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
}

type PlatformMonthlyMetric struct {
	ID                string
	MonthStart        time.Time
	MonthEnd          time.Time
	MonthlyActiveUsers int64
	TotalMessages     int64
	TotalCalls        int64
	TotalCallsDuration int64
	TotalFiles        int64
	NewUsers          int64
	CreatedAt         time.Time
}

func NewPlatformMonthlyMetric(id string, monthStart time.Time) *PlatformMonthlyMetric {
	return &PlatformMonthlyMetric{
		ID:        id,
		MonthStart: monthStart.Truncate(24 * time.Hour),
		MonthEnd:   monthStart.AddDate(0, 1, 0).Truncate(24 * time.Hour),
		CreatedAt:  time.Now().UTC(),
	}
}
