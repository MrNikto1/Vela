package tests

import (
	"testing"

	domainerrors "github.com/vela-platform/notification-service/internal/domain/errors"
)

func TestNotificationNotFoundError(t *testing.T) {
	err := domainerrors.NewNotificationNotFoundError("notif_123")

	if err.ErrorCode != "NOTIF_001" {
		t.Errorf("expected ErrorCode NOTIF_001, got %s", err.ErrorCode)
	}
	if err.Message != "Notification not found: notif_123" {
		t.Errorf("unexpected message: %s", err.Message)
	}
}

func TestPreferencesNotFoundError(t *testing.T) {
	err := domainerrors.NewPreferencesNotFoundError("user_1")

	if err.ErrorCode != "NOTIF_002" {
		t.Errorf("expected ErrorCode NOTIF_002, got %s", err.ErrorCode)
	}
}

func TestInvalidChannelError(t *testing.T) {
	err := domainerrors.NewInvalidChannelError("sms")

	if err.ErrorCode != "NOTIF_003" {
		t.Errorf("expected ErrorCode NOTIF_003, got %s", err.ErrorCode)
	}
}

func TestTemplateNotFoundError(t *testing.T) {
	err := domainerrors.NewTemplateNotFoundError("welcome_email")

	if err.ErrorCode != "NOTIF_004" {
		t.Errorf("expected ErrorCode NOTIF_004, got %s", err.ErrorCode)
	}
}

func TestDeliveryFailedError(t *testing.T) {
	err := domainerrors.NewDeliveryFailedError("push", "device offline")

	if err.ErrorCode != "NOTIF_005" {
		t.Errorf("expected ErrorCode NOTIF_005, got %s", err.ErrorCode)
	}
}

func TestDomainErrorInterface(t *testing.T) {
	err := domainerrors.NewDomainError("NOTIF_000", "test error")

	errStr := err.Error()
	if errStr != "[NOTIF_000] test error" {
		t.Errorf("unexpected error string: %s", errStr)
	}
}

func TestAllErrorCodesAreUnique(t *testing.T) {
	codes := []string{
		domainerrors.NewNotificationNotFoundError("").ErrorCode,
		domainerrors.NewPreferencesNotFoundError("").ErrorCode,
		domainerrors.NewInvalidChannelError("").ErrorCode,
		domainerrors.NewTemplateNotFoundError("").ErrorCode,
		domainerrors.NewDeliveryFailedError("", "").ErrorCode,
	}

	seen := make(map[string]bool)
	for _, code := range codes {
		if seen[code] {
			t.Errorf("duplicate error code: %s", code)
		}
		seen[code] = true
	}
}
