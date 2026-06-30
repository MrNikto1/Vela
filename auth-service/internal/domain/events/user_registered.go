package events

import "time"

type UserRegisteredEvent struct {
	UserID    string
	Email     string
	OccurredAt time.Time
}

func (UserRegisteredEvent) IsDomainEvent() {}

func NewUserRegisteredEvent(userID, email string) UserRegisteredEvent {
	return UserRegisteredEvent{
		UserID:     userID,
		Email:      email,
		OccurredAt: time.Now().UTC(),
	}
}
