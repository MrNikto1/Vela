package tests

import (
	"context"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/interfaces"
)

var _ interfaces.TURNRepository = (*MockTURNRepository)(nil)

type MockTURNRepository struct {
	GetByUserIDFunc func(ctx context.Context, userID string) (*entities.TURNCredential, error)
	CreateFunc      func(ctx context.Context, credential *entities.TURNCredential) error
	DeleteExpiredFunc func(ctx context.Context) (int64, error)
}

func (m *MockTURNRepository) GetByUserID(ctx context.Context, userID string) (*entities.TURNCredential, error) {
	if m.GetByUserIDFunc != nil {
		return m.GetByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockTURNRepository) Create(ctx context.Context, credential *entities.TURNCredential) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, credential)
	}
	return nil
}

func (m *MockTURNRepository) DeleteExpired(ctx context.Context) (int64, error) {
	if m.DeleteExpiredFunc != nil {
		return m.DeleteExpiredFunc(ctx)
	}
	return 0, nil
}
