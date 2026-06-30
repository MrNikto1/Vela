package interfaces

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type FederatedIdentityRepository interface {
	GetByID(ctx context.Context, id string) (*entities.FederatedIdentity, error)
	GetByProvider(ctx context.Context, provider entities.IdentityProvider, providerID string) (*entities.FederatedIdentity, error)
	ListByUserID(ctx context.Context, userID string) ([]*entities.FederatedIdentity, error)
	Create(ctx context.Context, identity *entities.FederatedIdentity) error
	Delete(ctx context.Context, id string) error
}
