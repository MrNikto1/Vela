package entities

import "time"

type CallType string

const (
	CallTypeAudio      CallType = "audio"
	CallTypeVideo      CallType = "video"
	CallTypeScreenShare CallType = "screen_share"
)

type CallStatus string

const (
	CallStatusPending CallStatus = "pending"
	CallStatusActive  CallStatus = "active"
	CallStatusEnded   CallStatus = "ended"
	CallStatusMissed  CallStatus = "missed"
)

type QualityMode string

const (
	QualityModeAuto    QualityMode = "auto"
	QualityModeVoice   QualityMode = "voice"
	QualityModeHD      QualityMode = "hd"
	QualityModeFullHD  QualityMode = "full_hd"
)

type Call struct {
	ID              string
	RoomID          string
	ChatID          *string
	CallType        CallType
	Status          CallStatus
	InitiatorID     string
	QualityMode     QualityMode
	MaxParticipants int16
	StartedAt       *time.Time
	EndedAt         *time.Time
	DurationSec     int32
	DeletedAt       *time.Time
	CreatedAt       time.Time
	domainEvents    []DomainEvent
}

func NewCall(roomID string, callType CallType, initiatorID string) *Call {
	return &Call{
		RoomID:          roomID,
		CallType:        callType,
		Status:          CallStatusPending,
		InitiatorID:     initiatorID,
		QualityMode:     QualityModeAuto,
		MaxParticipants: 2,
		CreatedAt:       time.Now().UTC(),
	}
}

func (c *Call) Start() {
	now := time.Now().UTC()
	c.Status = CallStatusActive
	c.StartedAt = &now
}

func (c *Call) End() {
	now := time.Now().UTC()
	c.Status = CallStatusEnded
	c.EndedAt = &now
	if c.StartedAt != nil {
		c.DurationSec = int32(now.Sub(*c.StartedAt).Seconds())
	}
}

func (c *Call) IsActive() bool {
	return c.Status == CallStatusActive
}

func (c *Call) AddDomainEvent(event DomainEvent) {
	c.domainEvents = append(c.domainEvents, event)
}

func (c *Call) DomainEvents() []DomainEvent {
	return c.domainEvents
}

func (c *Call) ClearDomainEvents() {
	c.domainEvents = nil
}
