package tests

import (
	"testing"

	domainerrors "github.com/vela-platform/voice-video-service/internal/domain/errors"
)

func TestCallNotFoundError(t *testing.T) {
	err := domainerrors.NewCallNotFoundError("call_123")

	if err.ErrorCode != "VOICE_001" {
		t.Errorf("expected ErrorCode VOICE_001, got %s", err.ErrorCode)
	}
	if err.Message != "Call not found: call_123" {
		t.Errorf("unexpected message: %s", err.Message)
	}
}

func TestCallNotActiveError(t *testing.T) {
	err := domainerrors.NewCallNotActiveError("call_123")

	if err.ErrorCode != "VOICE_002" {
		t.Errorf("expected ErrorCode VOICE_002, got %s", err.ErrorCode)
	}
}

func TestParticipantNotFoundError(t *testing.T) {
	err := domainerrors.NewParticipantNotFoundError("user_1")

	if err.ErrorCode != "VOICE_003" {
		t.Errorf("expected ErrorCode VOICE_003, got %s", err.ErrorCode)
	}
}

func TestParticipantAlreadyJoinedError(t *testing.T) {
	err := domainerrors.NewParticipantAlreadyJoinedError("user_1")

	if err.ErrorCode != "VOICE_004" {
		t.Errorf("expected ErrorCode VOICE_004, got %s", err.ErrorCode)
	}
}

func TestCallFullError(t *testing.T) {
	err := domainerrors.NewCallFullError()

	if err.ErrorCode != "VOICE_005" {
		t.Errorf("expected ErrorCode VOICE_005, got %s", err.ErrorCode)
	}
}

func TestTURNCredentialsExpiredError(t *testing.T) {
	err := domainerrors.NewTURNCredentialsExpiredError()

	if err.ErrorCode != "VOICE_006" {
		t.Errorf("expected ErrorCode VOICE_006, got %s", err.ErrorCode)
	}
}

func TestRecordingNotFoundError(t *testing.T) {
	err := domainerrors.NewRecordingNotFoundError("rec_123")

	if err.ErrorCode != "VOICE_007" {
		t.Errorf("expected ErrorCode VOICE_007, got %s", err.ErrorCode)
	}
}

func TestDomainErrorFormat(t *testing.T) {
	err := domainerrors.NewDomainError("VOICE_000", "test error")

	if err.Error() != "[VOICE_000] test error" {
		t.Errorf("unexpected error format: %s", err.Error())
	}
}

func TestVoiceErrorCodesAreUnique(t *testing.T) {
	codes := []string{
		domainerrors.NewCallNotFoundError("").ErrorCode,
		domainerrors.NewCallNotActiveError("").ErrorCode,
		domainerrors.NewParticipantNotFoundError("").ErrorCode,
		domainerrors.NewParticipantAlreadyJoinedError("").ErrorCode,
		domainerrors.NewCallFullError().ErrorCode,
		domainerrors.NewTURNCredentialsExpiredError().ErrorCode,
		domainerrors.NewRecordingNotFoundError("").ErrorCode,
	}

	seen := make(map[string]bool)
	for _, code := range codes {
		if seen[code] {
			t.Errorf("duplicate error code: %s", code)
		}
		seen[code] = true
	}
}
