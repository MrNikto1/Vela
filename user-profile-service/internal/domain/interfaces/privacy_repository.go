package interfaces

import (
	"context"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type PrivacySettingsRepository interface {
	GetByUserID(ctx context.Context, userID string) (*entities.PrivacySettings, error)
	Upsert(ctx context.Context, settings *entities.PrivacySettings) error
}
