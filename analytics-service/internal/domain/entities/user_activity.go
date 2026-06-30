package entities

import "time"

type UserActivity struct {
	ID          string
	UserID      string
	EventType   EventType
	Description string
	IP          string
	UserAgent   string
	SessionID   string
	Meta        map[string]interface{}
	Timestamp   time.Time
	CreatedAt   time.Time
}

func NewUserActivity(
	id, userID string, eventType EventType, description, ip, userAgent, sessionID string,
	meta map[string]interface{}, timestamp time.Time,
) *UserActivity {
	return &UserActivity{
		ID:          id,
		UserID:      userID,
		EventType:   eventType,
		Description: description,
		IP:          ip,
		UserAgent:   userAgent,
		SessionID:   sessionID,
		Meta:        meta,
		Timestamp:   timestamp,
		CreatedAt:   time.Now().UTC(),
	}
}
