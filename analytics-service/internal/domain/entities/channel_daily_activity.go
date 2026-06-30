package entities

import "time"

type ChannelDailyActivity struct {
	ID              string
	ChannelID       string
	Date            time.Time
	MessagesCount   int64
	CallsCount      int64
	CallsDuration   int64
	FilesCount      int64
	ReactionsCount  int64
	ActiveUsers     int64
	NewMembers      int64
	LeftMembers     int64
	CreatedAt       time.Time
}

func NewChannelDailyActivity(id, channelID string, date time.Time) *ChannelDailyActivity {
	return &ChannelDailyActivity{
		ID:        id,
		ChannelID: channelID,
		Date:      date.Truncate(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
}
