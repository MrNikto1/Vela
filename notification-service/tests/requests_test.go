package tests

import (
	"testing"

	"github.com/vela-platform/notification-service/internal/api/requests"
)

func TestUpdatePreferencesRequest_ToPreferenceEntity(t *testing.T) {
	inApp := true
	eventTypes := map[string]bool{"timer_phase_change": false}

	req := &requests.UpdatePreferencesRequest{
		InAppNotifications: &inApp,
		EventTypes:         eventTypes,
	}

	entity := requests.ToPreferenceEntity("user_1", req)

	if entity.UserID != "user_1" {
		t.Errorf("expected UserID user_1, got %s", entity.UserID)
	}
	if !entity.InAppNotifications {
		t.Error("expected InAppNotifications true")
	}
	if entity.IsEventEnabled("timer_phase_change") {
		t.Error("expected timer_phase_change disabled")
	}
}

func TestUpdatePreferencesRequest_WithQuietHours(t *testing.T) {
	start := "23:00"
	end := "07:00"

	req := &requests.UpdatePreferencesRequest{
		QuietHoursStart: &start,
		QuietHoursEnd:   &end,
	}

	entity := requests.ToPreferenceEntity("user_1", req)

	if entity.QuietHoursStart == nil || *entity.QuietHoursStart != "23:00" {
		t.Errorf("expected QuietHoursStart 23:00, got %v", entity.QuietHoursStart)
	}
	if entity.QuietHoursEnd == nil || *entity.QuietHoursEnd != "07:00" {
		t.Errorf("expected QuietHoursEnd 07:00, got %v", entity.QuietHoursEnd)
	}
}

func TestUpdatePreferencesRequest_NilValues(t *testing.T) {
	req := &requests.UpdatePreferencesRequest{}

	entity := requests.ToPreferenceEntity("user_1", req)

	if entity.UserID != "user_1" {
		t.Errorf("expected UserID user_1, got %s", entity.UserID)
	}
	if !entity.InAppNotifications {
		t.Error("expected InAppNotifications to remain default true when nil")
	}
}
