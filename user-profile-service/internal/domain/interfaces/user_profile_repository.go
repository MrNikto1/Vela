package interfaces

import (
	"context"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type UserProfileRepository interface {
	GetByID(ctx context.Context, id string) (*entities.UserProfile, error)
	GetByUsername(ctx context.Context, username string) (*entities.UserProfile, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entities.UserProfile, error)
	Create(ctx context.Context, profile *entities.UserProfile) error
	Update(ctx context.Context, profile *entities.UserProfile) error
	UpdateStatus(ctx context.Context, id string, status entities.UserStatus) error
	UpdateAvatar(ctx context.Context, id, avatarURL string) error
}
