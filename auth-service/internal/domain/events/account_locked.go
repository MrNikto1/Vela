package events

import "time"

type AccountLockedEvent struct {
	UserID     string
	Email      string
	Reason     string
	OccurredAt time.Time
}

func (AccountLockedEvent) IsDomainEvent() {}

func NewAccountLockedEvent(userID, email, reason string) AccountLockedEvent {
	return AccountLockedEvent{
		UserID:     userID,
		Email:      email,
		Reason:     reason,
		OccurredAt: time.Now().UTC(),
	}
}
