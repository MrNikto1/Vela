package tests

import (
	"testing"
	"time"

	"github.com/vela-platform/notification-service/internal/api/responses"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type testEvent struct{}

func (testEvent) IsDomainEvent() {}

func TestToNotificationDTO(t *testing.T) {
	now := time.Now().UTC()
	n := &entities.Notification{
		ID:        "notif_1",
		UserID:    "user_1",
		Title:     "Test Title",
		Body:      "Test Body",
		Channel:   entities.ChannelInApp,
		Status:    entities.StatusSent,
		EventType: "test_event",
		CreatedAt: now,
		SentAt:    &now,
	}

	dto := responses.ToNotificationDTO(n)

	if dto.ID != "notif_1" {
		t.Errorf("expected ID notif_1, got %s", dto.ID)
	}
	if dto.Title != "Test Title" {
		t.Errorf("expected Title 'Test Title', got %s", dto.Title)
	}
	if dto.Channel != "in_app" {
		t.Errorf("expected Channel in_app, got %s", dto.Channel)
	}
	if dto.Status != "sent" {
		t.Errorf("expected Status sent, got %s", dto.Status)
	}
	if dto.ReadAt != nil {
		t.Error("expected ReadAt to be nil")
	}
}

func TestToNotificationDTO_WithReadAt(t *testing.T) {
	now := time.Now().UTC()
	n := &entities.Notification{
		ID:        "notif_2",
		UserID:    "user_1",
		Title:     "Title",
		Body:      "Body",
		Channel:   entities.ChannelInApp,
		Status:    entities.StatusRead,
		EventType: "event",
		CreatedAt: now,
		ReadAt:    &now,
	}

	dto := responses.ToNotificationDTO(n)

	if dto.ReadAt == nil {
		t.Fatal("expected ReadAt to be set")
	}
}

func TestToPreferenceDTO(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")

	dto := responses.ToPreferenceDTO(p)

	if dto.InAppNotifications != true {
		t.Error("expected InAppNotifications true")
	}
	if dto.EventTypes == nil {
		t.Error("expected EventTypes to be non-nil")
	}
}

func TestToPreferenceDTO_WithQuietHours(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")
	start := "22:00"
	end := "08:00"
	p.QuietHoursStart = &start
	p.QuietHoursEnd = &end

	dto := responses.ToPreferenceDTO(p)

	if dto.QuietHoursStart == nil || *dto.QuietHoursStart != "22:00" {
		t.Errorf("expected QuietHoursStart 22:00, got %v", dto.QuietHoursStart)
	}
	if dto.QuietHoursEnd == nil || *dto.QuietHoursEnd != "08:00" {
		t.Errorf("expected QuietHoursEnd 08:00, got %v", dto.QuietHoursEnd)
	}
}
