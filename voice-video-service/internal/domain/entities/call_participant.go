package entities

import "time"

type ParticipantRole string

const (
	RoleParticipant ParticipantRole = "participant"
	RoleHost        ParticipantRole = "host"
	RolePresenter   ParticipantRole = "presenter"
)

type CallParticipant struct {
	CallID          string
	UserID          string
	Role            ParticipantRole
	JoinedAt        time.Time
	LeftAt          *time.Time
	DurationSec     int32
	AudioEnabled    bool
	VideoEnabled    bool
	ScreenShared    bool
	ConnectionScore *float32
	IsMutedByHost   bool
}

func NewCallParticipant(callID, userID string, role ParticipantRole) *CallParticipant {
	return &CallParticipant{
		CallID:       callID,
		UserID:       userID,
		Role:         role,
		JoinedAt:     time.Now().UTC(),
		AudioEnabled: true,
		VideoEnabled: true,
	}
}

func (p *CallParticipant) Leave() {
	now := time.Now().UTC()
	p.LeftAt = &now
	p.DurationSec = int32(now.Sub(p.JoinedAt).Seconds())
}

func (p *CallParticipant) ToggleAudio() {
	p.AudioEnabled = !p.AudioEnabled
}

func (p *CallParticipant) ToggleVideo() {
	p.VideoEnabled = !p.VideoEnabled
}

func (p *CallParticipant) ToggleScreenShare() {
	p.ScreenShared = !p.ScreenShared
}

func (p *CallParticipant) MuteByHost() {
	p.IsMutedByHost = true
	p.AudioEnabled = false
}

func (p *CallParticipant) UnmuteByHost() {
	p.IsMutedByHost = false
}
