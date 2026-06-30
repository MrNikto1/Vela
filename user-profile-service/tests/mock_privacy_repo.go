package tests

import (
	"context"

	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type MockPrivacySettingsRepo struct {
	GetByUserIDFunc func(ctx context.Context, userID string) (*entities.PrivacySettings, error)
	UpsertFunc      func(ctx context.Context, settings *entities.PrivacySettings) error
}

func (m *MockPrivacySettingsRepo) GetByUserID(ctx context.Context, userID string) (*entities.PrivacySettings, error) {
	if m.GetByUserIDFunc != nil {
		return m.GetByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockPrivacySettingsRepo) Upsert(ctx context.Context, settings *entities.PrivacySettings) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, settings)
	}
	return nil
}
