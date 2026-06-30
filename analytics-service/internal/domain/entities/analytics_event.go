package entities

import "time"

type EventType string

const (
	EventUserRegistered    EventType = "user.registered"
	EventUserLoggedIn      EventType = "user.logged_in"
	EventUserLoggedOut     EventType = "user.logged_out"
	EventMessageSent       EventType = "message.sent"
	EventCallStarted       EventType = "call.started"
	EventCallEnded         EventType = "call.ended"
	EventFileUploaded      EventType = "file.uploaded"
	EventChannelCreated    EventType = "channel.created"
	EventChannelJoined     EventType = "channel.joined"
	EventChannelLeft       EventType = "channel.left"
	EventReactionAdded     EventType = "reaction.added"
	EventVoiceMessageSent  EventType = "voice_message.sent"
)

type AnalyticsEvent struct {
	ID        string
	Type      EventType
	UserID    string
	ChannelID *string
	GroupID   *string
	Meta      map[string]interface{}
	Timestamp time.Time
	CreatedAt time.Time
}

func NewAnalyticsEvent(
	id string, eventType EventType, userID string,
	channelID, groupID *string, meta map[string]interface{}, timestamp time.Time,
) *AnalyticsEvent {
	return &AnalyticsEvent{
		ID:        id,
		Type:      eventType,
		UserID:    userID,
		ChannelID: channelID,
		GroupID:   groupID,
		Meta:      meta,
		Timestamp: timestamp,
		CreatedAt: time.Now().UTC(),
	}
}
