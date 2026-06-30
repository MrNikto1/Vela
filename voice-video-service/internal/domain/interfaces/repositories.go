package interfaces

import (
	"context"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

type CallRepository interface {
	GetByID(ctx context.Context, id string) (*entities.Call, error)
	GetByRoomID(ctx context.Context, roomID string) (*entities.Call, error)
	GetActiveByChannelID(ctx context.Context, channelID string) (*entities.Call, error)
	Create(ctx context.Context, call *entities.Call) error
	UpdateStatus(ctx context.Context, id string, status entities.CallStatus, endedAt *entities.Call) error
	Update(ctx context.Context, call *entities.Call) error
}

type ParticipantRepository interface {
	GetByCallAndUser(ctx context.Context, callID, userID string) (*entities.CallParticipant, error)
	ListByCallID(ctx context.Context, callID string) ([]*entities.CallParticipant, error)
	CountByCallID(ctx context.Context, callID string) (int, error)
	Create(ctx context.Context, participant *entities.CallParticipant) error
	Update(ctx context.Context, participant *entities.CallParticipant) error
	Delete(ctx context.Context, callID, userID string) error
	UpdateAudio(ctx context.Context, callID, userID string, enabled bool) error
	UpdateVideo(ctx context.Context, callID, userID string, enabled bool) error
	UpdateScreenShare(ctx context.Context, callID, userID string, shared bool) error
}

type TURNRepository interface {
	GetByUserID(ctx context.Context, userID string) (*entities.TURNCredential, error)
	Create(ctx context.Context, credential *entities.TURNCredential) error
	DeleteExpired(ctx context.Context) (int64, error)
}
