package interfaces

import (
	"context"
	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type LoginAttemptRepository interface {
	Create(ctx context.Context, attempt *entities.LoginAttempt) error
}