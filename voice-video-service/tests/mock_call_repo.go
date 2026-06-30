package tests

import (
	"context"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/interfaces"
)

var _ interfaces.CallRepository = (*MockCallRepository)(nil)

type MockCallRepository struct {
	GetByIDFunc            func(ctx context.Context, id string) (*entities.Call, error)
	GetByRoomIDFunc        func(ctx context.Context, roomID string) (*entities.Call, error)
	GetActiveByChannelIDFunc func(ctx context.Context, channelID string) (*entities.Call, error)
	CreateFunc             func(ctx context.Context, call *entities.Call) error
	UpdateStatusFunc       func(ctx context.Context, id string, status entities.CallStatus, endedAt *entities.Call) error
	UpdateFunc             func(ctx context.Context, call *entities.Call) error
}

func (m *MockCallRepository) GetByID(ctx context.Context, id string) (*entities.Call, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockCallRepository) GetByRoomID(ctx context.Context, roomID string) (*entities.Call, error) {
	if m.GetByRoomIDFunc != nil {
		return m.GetByRoomIDFunc(ctx, roomID)
	}
	return nil, nil
}

func (m *MockCallRepository) GetActiveByChannelID(ctx context.Context, channelID string) (*entities.Call, error) {
	if m.GetActiveByChannelIDFunc != nil {
		return m.GetActiveByChannelIDFunc(ctx, channelID)
	}
	return nil, nil
}

func (m *MockCallRepository) Create(ctx context.Context, call *entities.Call) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, call)
	}
	return nil
}

func (m *MockCallRepository) UpdateStatus(ctx context.Context, id string, status entities.CallStatus, endedAt *entities.Call) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, status, endedAt)
	}
	return nil
}

func (m *MockCallRepository) Update(ctx context.Context, call *entities.Call) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, call)
	}
	return nil
}
