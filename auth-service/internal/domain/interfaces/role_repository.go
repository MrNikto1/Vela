package interfaces

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type RoleRepository interface {
	GetByID(ctx context.Context, id string) (*entities.Role, error)
	GetByName(ctx context.Context, name string) (*entities.Role, error)
	GetAll(ctx context.Context) ([]*entities.Role, error)
	GetRolesForUser(ctx context.Context, userID string) ([]*entities.Role, error)
	RoleExists(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, role *entities.Role) error
	Update(ctx context.Context, role *entities.Role) error
	Delete(ctx context.Context, id string) error
	HasPermission(ctx context.Context, roleID, permissionCode string) (bool, error)
}
