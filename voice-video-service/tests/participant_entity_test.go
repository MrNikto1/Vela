package tests

import (
	"testing"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

func TestNewCallParticipant(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleHost)

	if p.CallID != "call_1" {
		t.Errorf("expected CallID call_1, got %s", p.CallID)
	}
	if p.UserID != "user_1" {
		t.Errorf("expected UserID user_1, got %s", p.UserID)
	}
	if p.Role != entities.RoleHost {
		t.Errorf("expected Role host, got %s", p.Role)
	}
	if !p.AudioEnabled {
		t.Error("expected AudioEnabled true by default")
	}
	if !p.VideoEnabled {
		t.Error("expected VideoEnabled true by default")
	}
	if p.ScreenShared {
		t.Error("expected ScreenShared false by default")
	}
	if p.JoinedAt.IsZero() {
		t.Error("expected JoinedAt to be set")
	}
}

func TestCallParticipant_Leave(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)
	p.Leave()

	if p.LeftAt == nil {
		t.Error("expected LeftAt to be set after leave")
	}
	if p.DurationSec < 0 {
		t.Errorf("expected DurationSec >= 0, got %d", p.DurationSec)
	}
}

func TestCallParticipant_ToggleAudio(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)

	p.ToggleAudio()
	if p.AudioEnabled {
		t.Error("expected AudioEnabled false after toggle")
	}

	p.ToggleAudio()
	if !p.AudioEnabled {
		t.Error("expected AudioEnabled true after second toggle")
	}
}

func TestCallParticipant_ToggleVideo(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)

	p.ToggleVideo()
	if p.VideoEnabled {
		t.Error("expected VideoEnabled false after toggle")
	}

	p.ToggleVideo()
	if !p.VideoEnabled {
		t.Error("expected VideoEnabled true after second toggle")
	}
}

func TestCallParticipant_ToggleScreenShare(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)

	p.ToggleScreenShare()
	if !p.ScreenShared {
		t.Error("expected ScreenShared true after toggle")
	}

	p.ToggleScreenShare()
	if p.ScreenShared {
		t.Error("expected ScreenShared false after second toggle")
	}
}

func TestCallParticipant_MuteByHost(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)

	p.MuteByHost()

	if !p.IsMutedByHost {
		t.Error("expected IsMutedByHost true")
	}
	if p.AudioEnabled {
		t.Error("expected AudioEnabled false after mute")
	}
}

func TestCallParticipant_UnmuteByHost(t *testing.T) {
	p := entities.NewCallParticipant("call_1", "user_1", entities.RoleParticipant)

	p.MuteByHost()
	p.UnmuteByHost()

	if p.IsMutedByHost {
		t.Error("expected IsMutedByHost false after unmute")
	}
}

func TestCallParticipantRoles(t *testing.T) {
	tests := []struct {
		name     string
		role     entities.ParticipantRole
		expected string
	}{
		{"host", entities.RoleHost, "host"},
		{"participant", entities.RoleParticipant, "participant"},
		{"presenter", entities.RolePresenter, "presenter"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.role) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, string(tt.role))
			}
		})
	}
}
