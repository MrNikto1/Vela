package entities

import "time"

type UserDailyMetric struct {
	ID               string
	UserID           string
	Date             time.Time
	MessagesSent     int64
	CallsMade        int64
	CallsDuration    int64
	FilesUploaded    int64
	ReactionsAdded   int64
	VoiceMessagesSent int64
	ChannelsJoined   int64
	ChannelsLeft     int64
	ActiveMinutes    int64
	LastActivityAt   *time.Time
	CreatedAt        time.Time
}

func NewUserDailyMetric(id, userID string, date time.Time) *UserDailyMetric {
	return &UserDailyMetric{
		ID:        id,
		UserID:    userID,
		Date:      date.Truncate(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
}

func (m *UserDailyMetric) AddMessage() {
	m.MessagesSent++
}

func (m *UserDailyMetric) AddCall(duration int64) {
	m.CallsMade++
	m.CallsDuration += duration
}

func (m *UserDailyMetric) AddFileUpload() {
	m.FilesUploaded++
}

func (m *UserDailyMetric) AddReaction() {
	m.ReactionsAdded++
}

func (m *UserDailyMetric) AddVoiceMessage() {
	m.VoiceMessagesSent++
}

func (m *UserDailyMetric) JoinChannel() {
	m.ChannelsJoined++
}

func (m *UserDailyMetric) LeaveChannel() {
	m.ChannelsLeft++
}
