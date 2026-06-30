package responses

import (
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type CallDTO struct {
	ID              string  `json:"id"`
	RoomID          string  `json:"roomId"`
	ChatID          *string `json:"chatId,omitempty"`
	CallType        string  `json:"callType"`
	Status          string  `json:"status"`
	InitiatorID     string  `json:"initiatorId"`
	QualityMode     string  `json:"qualityMode"`
	MaxParticipants int16   `json:"maxParticipants"`
	DurationSec     int32   `json:"durationSec"`
	StartedAt       *string `json:"startedAt,omitempty"`
	EndedAt         *string `json:"endedAt,omitempty"`
	CreatedAt       string  `json:"createdAt"`
}

type ParticipantDTO struct {
	UserID        string  `json:"userId"`
	Role          string  `json:"role"`
	JoinedAt      string  `json:"joinedAt"`
	AudioEnabled  bool    `json:"audioEnabled"`
	VideoEnabled  bool    `json:"videoEnabled"`
	ScreenShared  bool    `json:"screenShared"`
	IsMutedByHost bool    `json:"isMutedByHost"`
}

type TURNDTO struct {
	Username   string   `json:"username"`
	Credential string   `json:"credential"`
	Realm      string   `json:"realm"`
	URLs       []string `json:"urls"`
	TTLSec     int32    `json:"ttlSec"`
	ExpiresAt  string   `json:"expiresAt"`
}

func ToCallDTO(c *entities.Call) CallDTO {
	dto := CallDTO{
		ID:              c.ID,
		RoomID:          c.RoomID,
		ChatID:          c.ChatID,
		CallType:        string(c.CallType),
		Status:          string(c.Status),
		InitiatorID:     c.InitiatorID,
		QualityMode:     string(c.QualityMode),
		MaxParticipants: c.MaxParticipants,
		DurationSec:     c.DurationSec,
		CreatedAt:       c.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if c.StartedAt != nil {
		s := c.StartedAt.UTC().Format("2006-01-02T15:04:05Z")
		dto.StartedAt = &s
	}
	if c.EndedAt != nil {
		e := c.EndedAt.UTC().Format("2006-01-02T15:04:05Z")
		dto.EndedAt = &e
	}
	return dto
}

func ToParticipantDTO(p *entities.CallParticipant) ParticipantDTO {
	return ParticipantDTO{
		UserID:        p.UserID,
		Role:          string(p.Role),
		JoinedAt:      p.JoinedAt.UTC().Format("2006-01-02T15:04:05Z"),
		AudioEnabled:  p.AudioEnabled,
		VideoEnabled:  p.VideoEnabled,
		ScreenShared:  p.ScreenShared,
		IsMutedByHost: p.IsMutedByHost,
	}
}

func ToParticipantDTOs(participants []*entities.CallParticipant) []ParticipantDTO {
	dtos := make([]ParticipantDTO, len(participants))
	for i, p := range participants {
		dtos[i] = ToParticipantDTO(p)
	}
	return dtos
}

func ToTURNDTO(c *entities.TURNCredential) *TURNDTO {
	if c == nil {
		return nil
	}
	return &TURNDTO{
		Username:   c.Username,
		Credential: c.Credential,
		Realm:      c.Realm,
		URLs:       c.URLs,
		TTLSec:     c.TTLSec,
		ExpiresAt:  c.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}


