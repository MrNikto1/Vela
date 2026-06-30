package events

import (
	"time"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type NotificationSentEvent struct {
	NotificationID string
	UserID         string
	Channel        entities.NotificationChannel
	OccurredAt     time.Time
}

func (NotificationSentEvent) IsDomainEvent() {}

func NewNotificationSentEvent(notifID, userID string, channel entities.NotificationChannel) NotificationSentEvent {
	return NotificationSentEvent{
		NotificationID: notifID,
		UserID:         userID,
		Channel:        channel,
		OccurredAt:     time.Now().UTC(),
	}
}
