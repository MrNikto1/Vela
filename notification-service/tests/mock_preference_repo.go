package tests

import (
	"context"

	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type MockPreferenceRepo struct {
	GetByUserIDFunc func(ctx context.Context, userID string) (*entities.NotificationPreference, error)
	UpsertFunc      func(ctx context.Context, p *entities.NotificationPreference) error
}

func (m *MockPreferenceRepo) GetByUserID(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
	if m.GetByUserIDFunc != nil {
		return m.GetByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockPreferenceRepo) Upsert(ctx context.Context, p *entities.NotificationPreference) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, p)
	}
	return nil
}
