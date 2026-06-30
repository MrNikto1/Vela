package interfaces

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByEmailWithRoles(ctx context.Context, email string) (*entities.User, error)
	GetByUsername(ctx context.Context, username string) (*entities.User, error)
	GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*entities.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	Create(ctx context.Context, user *entities.User) error
	Update(ctx context.Context, user *entities.User) error
	SearchByQuery(ctx context.Context, query string, limit int) ([]entities.User, error)
}
