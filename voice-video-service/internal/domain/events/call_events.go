package events

import (
	"time"
)

type CallStartedEvent struct {
	CallID  string
	RoomID  string
	UserID  string
	OccurredAt time.Time
}

func (CallStartedEvent) IsDomainEvent() {}

func NewCallStartedEvent(callID, roomID, userID string) CallStartedEvent {
	return CallStartedEvent{
		CallID:      callID,
		RoomID:      roomID,
		UserID:      userID,
		OccurredAt:  time.Now().UTC(),
	}
}

type CallEndedEvent struct {
	CallID      string
	RoomID      string
	DurationSec int32
	OccurredAt  time.Time
}

func (CallEndedEvent) IsDomainEvent() {}

func NewCallEndedEvent(callID, roomID string, durationSec int32) CallEndedEvent {
	return CallEndedEvent{
		CallID:      callID,
		RoomID:      roomID,
		DurationSec: durationSec,
		OccurredAt:  time.Now().UTC(),
	}
}

type ParticipantJoinedEvent struct {
	CallID string
	UserID string
	OccurredAt time.Time
}

func (ParticipantJoinedEvent) IsDomainEvent() {}

func NewParticipantJoinedEvent(callID, userID string) ParticipantJoinedEvent {
	return ParticipantJoinedEvent{
		CallID:      callID,
		UserID:      userID,
		OccurredAt:  time.Now().UTC(),
	}
}

type ParticipantLeftEvent struct {
	CallID string
	UserID string
	OccurredAt time.Time
}

func (ParticipantLeftEvent) IsDomainEvent() {}

func NewParticipantLeftEvent(callID, userID string) ParticipantLeftEvent {
	return ParticipantLeftEvent{
		CallID:      callID,
		UserID:      userID,
		OccurredAt:  time.Now().UTC(),
	}
}
