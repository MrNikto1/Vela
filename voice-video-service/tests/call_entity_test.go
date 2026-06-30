package tests

import (
	"testing"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

func TestNewCall(t *testing.T) {
	c := entities.NewCall("room_abc", entities.CallTypeVideo, "user_1")

	if c.RoomID != "room_abc" {
		t.Errorf("expected RoomID room_abc, got %s", c.RoomID)
	}
	if c.CallType != entities.CallTypeVideo {
		t.Errorf("expected CallType video, got %s", c.CallType)
	}
	if c.InitiatorID != "user_1" {
		t.Errorf("expected InitiatorID user_1, got %s", c.InitiatorID)
	}
	if c.Status != entities.CallStatusPending {
		t.Errorf("expected Status pending, got %s", c.Status)
	}
	if c.QualityMode != entities.QualityModeAuto {
		t.Errorf("expected QualityMode auto, got %s", c.QualityMode)
	}
	if c.MaxParticipants != 2 {
		t.Errorf("expected MaxParticipants 2, got %d", c.MaxParticipants)
	}
}

func TestCall_Start(t *testing.T) {
	c := entities.NewCall("room_1", entities.CallTypeAudio, "user_1")
	c.Start()

	if c.Status != entities.CallStatusActive {
		t.Errorf("expected Status active, got %s", c.Status)
	}
	if c.StartedAt == nil {
		t.Error("expected StartedAt to be set")
	}
	if !c.IsActive() {
		t.Error("expected call to be active")
	}
}

func TestCall_End(t *testing.T) {
	c := entities.NewCall("room_1", entities.CallTypeAudio, "user_1")
	c.Start()
	c.End()

	if c.Status != entities.CallStatusEnded {
		t.Errorf("expected Status ended, got %s", c.Status)
	}
	if c.EndedAt == nil {
		t.Error("expected EndedAt to be set")
	}
	if c.DurationSec < 0 {
		t.Errorf("expected DurationSec >= 0, got %d", c.DurationSec)
	}
	if c.IsActive() {
		t.Error("expected call to not be active after end")
	}
}

func TestCall_EndWithoutStart(t *testing.T) {
	c := entities.NewCall("room_1", entities.CallTypeVideo, "user_1")
	c.End()

	if c.Status != entities.CallStatusEnded {
		t.Errorf("expected Status ended, got %s", c.Status)
	}
	if c.DurationSec != 0 {
		t.Errorf("expected DurationSec 0 when not started, got %d", c.DurationSec)
	}
}

func TestCall_DomainEvents(t *testing.T) {
	c := entities.NewCall("room_1", entities.CallTypeAudio, "user_1")

	if len(c.DomainEvents()) != 0 {
		t.Error("expected no domain events initially")
	}

	c.AddDomainEvent(callTestEvent{})
	if len(c.DomainEvents()) != 1 {
		t.Error("expected 1 domain event after add")
	}

	c.ClearDomainEvents()
	if len(c.DomainEvents()) != 0 {
		t.Error("expected 0 domain events after clear")
	}
}

func TestCallStatusTransitions(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*entities.Call)
		check func(*entities.Call) bool
	}{
		{
			name:  "pending to active",
			setup: func(c *entities.Call) { c.Start() },
			check: func(c *entities.Call) bool { return c.Status == entities.CallStatusActive },
		},
		{
			name:  "active to ended",
			setup: func(c *entities.Call) { c.Start(); c.End() },
			check: func(c *entities.Call) bool { return c.Status == entities.CallStatusEnded },
		},
		{
			name:  "pending to ended",
			setup: func(c *entities.Call) { c.End() },
			check: func(c *entities.Call) bool { return c.Status == entities.CallStatusEnded },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := entities.NewCall("room", entities.CallTypeAudio, "u1")
			tt.setup(c)
			if !tt.check(c) {
				t.Errorf("unexpected status: %s", c.Status)
			}
		})
	}
}

type callTestEvent struct{}

func (callTestEvent) IsDomainEvent() {}
