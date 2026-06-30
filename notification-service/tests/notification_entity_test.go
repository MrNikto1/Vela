package tests

import (
	"testing"
	"time"

	"github.com/vela-platform/notification-service/internal/domain/entities"
)

func TestNewNotification(t *testing.T) {
	n := entities.NewNotification("user_1", "Test Title", "Test Body", entities.ChannelInApp, "test_event")

	if n.UserID != "user_1" {
		t.Errorf("expected UserID user_1, got %s", n.UserID)
	}
	if n.Title != "Test Title" {
		t.Errorf("expected Title 'Test Title', got %s", n.Title)
	}
	if n.Body != "Test Body" {
		t.Errorf("expected Body 'Test Body', got %s", n.Body)
	}
	if n.Channel != entities.ChannelInApp {
		t.Errorf("expected Channel in_app, got %s", n.Channel)
	}
	if n.Status != entities.StatusPending {
		t.Errorf("expected Status pending, got %s", n.Status)
	}
	if n.EventType != "test_event" {
		t.Errorf("expected EventType test_event, got %s", n.EventType)
	}
	if n.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestNotification_MarkAsSent(t *testing.T) {
	n := entities.NewNotification("user_1", "Title", "Body", entities.ChannelInApp, "event")
	n.MarkAsSent()

	if n.Status != entities.StatusSent {
		t.Errorf("expected Status sent, got %s", n.Status)
	}
	if n.SentAt == nil {
		t.Error("expected SentAt to be set")
	}
}

func TestNotification_MarkAsRead(t *testing.T) {
	n := entities.NewNotification("user_1", "Title", "Body", entities.ChannelInApp, "event")
	n.MarkAsRead()

	if n.Status != entities.StatusRead {
		t.Errorf("expected Status read, got %s", n.Status)
	}
	if n.ReadAt == nil {
		t.Error("expected ReadAt to be set")
	}
}

func TestNotification_MarkAsFailed(t *testing.T) {
	n := entities.NewNotification("user_1", "Title", "Body", entities.ChannelInApp, "event")
	errMsg := "connection timeout"
	n.MarkAsFailed(errMsg)

	if n.Status != entities.StatusFailed {
		t.Errorf("expected Status failed, got %s", n.Status)
	}
	if n.FailedAt == nil {
		t.Error("expected FailedAt to be set")
	}
	if n.FailureMsg == nil || *n.FailureMsg != errMsg {
		t.Errorf("expected FailureMsg '%s', got %v", errMsg, n.FailureMsg)
	}
}

func TestNotification_MarkAsDelivered(t *testing.T) {
	n := entities.NewNotification("user_1", "Title", "Body", entities.ChannelInApp, "event")
	n.MarkAsDelivered()

	if n.Status != entities.StatusDelivered {
		t.Errorf("expected Status delivered, got %s", n.Status)
	}
}

func TestNotification_DomainEvents(t *testing.T) {
	n := entities.NewNotification("user_1", "Title", "Body", entities.ChannelInApp, "event")

	if len(n.DomainEvents()) != 0 {
		t.Error("expected no domain events initially")
	}

	n.AddDomainEvent(testEvent{})
	if len(n.DomainEvents()) != 1 {
		t.Error("expected 1 domain event after add")
	}

	n.ClearDomainEvents()
	if len(n.DomainEvents()) != 0 {
		t.Error("expected 0 domain events after clear")
	}
}

func TestNotificationStatusTransitions(t *testing.T) {
	tests := []struct {
		name     string
		apply    func(*entities.Notification)
		expected entities.NotificationStatus
	}{
		{"MarkAsSent", func(n *entities.Notification) { n.MarkAsSent() }, entities.StatusSent},
		{"MarkAsDelivered", func(n *entities.Notification) { n.MarkAsDelivered() }, entities.StatusDelivered},
		{"MarkAsRead", func(n *entities.Notification) { n.MarkAsRead() }, entities.StatusRead},
		{"MarkAsFailed", func(n *entities.Notification) { n.MarkAsFailed("err") }, entities.StatusFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := entities.NewNotification("u1", "Title", "Body", entities.ChannelInApp, "evt")
			tt.apply(n)
			if n.Status != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, n.Status)
			}
		})
	}
}

func TestNotificationTimestamps(t *testing.T) {
	n := entities.NewNotification("u1", "T", "B", entities.ChannelInApp, "e")

	before := time.Now().UTC().Add(-time.Second)
	n.MarkAsSent()
	after := time.Now().UTC().Add(time.Second)

	if n.SentAt == nil {
		t.Fatal("expected SentAt to be set")
	}
	if n.SentAt.Before(before) || n.SentAt.After(after) {
		t.Error("SentAt should be within expected range")
	}

	before = time.Now().UTC().Add(-time.Second)
	n.MarkAsRead()
	after = time.Now().UTC().Add(time.Second)

	if n.ReadAt == nil {
		t.Fatal("expected ReadAt to be set")
	}
	if n.ReadAt.Before(before) || n.ReadAt.After(after) {
		t.Error("ReadAt should be within expected range")
	}
}
