package interfaces

import (
	"context"

	"github.com/vela-platform/config-service/internal/domain/entities"
)

type ConfigRepository interface {
	GetInstances(ctx context.Context) ([]*entities.ServiceInstance, error)
	GetInstance(ctx context.Context, name string) (*entities.ServiceInstance, error)
	UpsertInstance(ctx context.Context, instance *entities.ServiceInstance) error
	DeleteInstance(ctx context.Context, name string) error
}
