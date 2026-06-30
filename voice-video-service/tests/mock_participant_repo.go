package tests

import (
	"context"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/interfaces"
)

var _ interfaces.ParticipantRepository = (*MockParticipantRepository)(nil)

type MockParticipantRepository struct {
	GetByCallAndUserFunc  func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error)
	ListByCallIDFunc      func(ctx context.Context, callID string) ([]*entities.CallParticipant, error)
	CountByCallIDFunc     func(ctx context.Context, callID string) (int, error)
	CreateFunc            func(ctx context.Context, participant *entities.CallParticipant) error
	UpdateFunc            func(ctx context.Context, participant *entities.CallParticipant) error
	DeleteFunc            func(ctx context.Context, callID, userID string) error
	UpdateAudioFunc       func(ctx context.Context, callID, userID string, enabled bool) error
	UpdateVideoFunc       func(ctx context.Context, callID, userID string, enabled bool) error
	UpdateScreenShareFunc func(ctx context.Context, callID, userID string, shared bool) error
}

func (m *MockParticipantRepository) GetByCallAndUser(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
	if m.GetByCallAndUserFunc != nil {
		return m.GetByCallAndUserFunc(ctx, callID, userID)
	}
	return nil, nil
}

func (m *MockParticipantRepository) ListByCallID(ctx context.Context, callID string) ([]*entities.CallParticipant, error) {
	if m.ListByCallIDFunc != nil {
		return m.ListByCallIDFunc(ctx, callID)
	}
	return nil, nil
}

func (m *MockParticipantRepository) CountByCallID(ctx context.Context, callID string) (int, error) {
	if m.CountByCallIDFunc != nil {
		return m.CountByCallIDFunc(ctx, callID)
	}
	return 0, nil
}

func (m *MockParticipantRepository) Create(ctx context.Context, participant *entities.CallParticipant) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, participant)
	}
	return nil
}

func (m *MockParticipantRepository) Update(ctx context.Context, participant *entities.CallParticipant) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, participant)
	}
	return nil
}

func (m *MockParticipantRepository) Delete(ctx context.Context, callID, userID string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, callID, userID)
	}
	return nil
}

func (m *MockParticipantRepository) UpdateAudio(ctx context.Context, callID, userID string, enabled bool) error {
	if m.UpdateAudioFunc != nil {
		return m.UpdateAudioFunc(ctx, callID, userID, enabled)
	}
	return nil
}

func (m *MockParticipantRepository) UpdateVideo(ctx context.Context, callID, userID string, enabled bool) error {
	if m.UpdateVideoFunc != nil {
		return m.UpdateVideoFunc(ctx, callID, userID, enabled)
	}
	return nil
}

func (m *MockParticipantRepository) UpdateScreenShare(ctx context.Context, callID, userID string, shared bool) error {
	if m.UpdateScreenShareFunc != nil {
		return m.UpdateScreenShareFunc(ctx, callID, userID, shared)
	}
	return nil
}
