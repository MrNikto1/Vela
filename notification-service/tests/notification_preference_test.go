package tests

import (
	"testing"

	"github.com/vela-platform/notification-service/internal/domain/entities"
)

func TestNewNotificationPreference(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")

	if p.UserID != "user_1" {
		t.Errorf("expected UserID user_1, got %s", p.UserID)
	}
	if !p.InAppNotifications {
		t.Error("expected InAppNotifications to be true by default")
	}

	expected := map[string]bool{
		"timer_phase_change":   true,
		"poll_created":         true,
		"media_room_invite":    true,
		"game_invite":          true,
		"focus_mode_activated": false,
	}
	for k, v := range expected {
		if p.EventTypes[k] != v {
			t.Errorf("expected EventTypes[%s] = %v, got %v", k, v, p.EventTypes[k])
		}
	}
}

func TestNotificationPreference_IsEventEnabled(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")

	tests := []struct {
		eventType string
		expected  bool
	}{
		{"timer_phase_change", true},
		{"focus_mode_activated", false},
		{"unknown_event", true},
	}

	for _, tt := range tests {
		t.Run(tt.eventType, func(t *testing.T) {
			got := p.IsEventEnabled(tt.eventType)
			if got != tt.expected {
				t.Errorf("IsEventEnabled(%s) = %v, expected %v", tt.eventType, got, tt.expected)
			}
		})
	}
}

func TestNotificationPreference_Update(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")

	inApp := true
	eventUpdates := map[string]bool{
		"timer_phase_change": false,
		"custom_event":       true,
	}

	p.Update(&inApp, eventUpdates)

	if p.InAppNotifications != true {
		t.Error("expected InAppNotifications to be true")
	}
	if p.IsEventEnabled("timer_phase_change") {
		t.Error("expected timer_phase_change to be disabled")
	}
	if !p.IsEventEnabled("custom_event") {
		t.Error("expected custom_event to be enabled")
	}
}

func TestNotificationPreference_UpdatePartial(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")

	p.Update(nil, nil)

	if !p.InAppNotifications {
		t.Error("expected InAppNotifications to remain true")
	}
}

func TestNotificationPreference_UpdatedAt(t *testing.T) {
	p := entities.NewNotificationPreference("user_1")
	original := p.UpdatedAt

	inApp := false
	p.Update(&inApp, nil)

	if !p.UpdatedAt.After(original) && !p.UpdatedAt.Equal(original) {
		t.Error("expected UpdatedAt to be updated after changes")
	}
}
