package interfaces

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type RefreshTokenRepository interface {
	GetByToken(ctx context.Context, token string) (*entities.RefreshToken, error)
	GetActiveByUserID(ctx context.Context, userID string) ([]*entities.RefreshToken, error)
	Create(ctx context.Context, token *entities.RefreshToken) error
	Update(ctx context.Context, token *entities.RefreshToken) error
	RevokeAllForUser(ctx context.Context, userID, reason string) error
}
