package entities

import "time"

type NotificationChannel string

const (
	ChannelInApp NotificationChannel = "in_app"
)

type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
	StatusRead      NotificationStatus = "read"
)

type Notification struct {
	ID          string
	UserID      string
	Title       string
	Body        string
	Channel     NotificationChannel
	Status      NotificationStatus
	EventType   string
	ReferenceID string
	Metadata    map[string]interface{}
	CreatedAt   time.Time
	SentAt      *time.Time
	ReadAt      *time.Time
	FailedAt    *time.Time
	FailureMsg  *string
	domainEvents []DomainEvent
}

func NewNotification(userID, title, body string, channel NotificationChannel, eventType string) *Notification {
	return &Notification{
		ID:        "",
		UserID:    userID,
		Title:     title,
		Body:      body,
		Channel:   channel,
		Status:    StatusPending,
		EventType: eventType,
		CreatedAt: time.Now().UTC(),
	}
}

func (n *Notification) MarkAsSent() {
	now := time.Now().UTC()
	n.Status = StatusSent
	n.SentAt = &now
}

func (n *Notification) MarkAsDelivered() {
	n.Status = StatusDelivered
}

func (n *Notification) MarkAsRead() {
	now := time.Now().UTC()
	n.Status = StatusRead
	n.ReadAt = &now
}

func (n *Notification) MarkAsFailed(errMsg string) {
	now := time.Now().UTC()
	n.Status = StatusFailed
	n.FailedAt = &now
	n.FailureMsg = &errMsg
}

func (n *Notification) AddDomainEvent(event DomainEvent) {
	n.domainEvents = append(n.domainEvents, event)
}

func (n *Notification) DomainEvents() []DomainEvent {
	return n.domainEvents
}

func (n *Notification) ClearDomainEvents() {
	n.domainEvents = nil
}
