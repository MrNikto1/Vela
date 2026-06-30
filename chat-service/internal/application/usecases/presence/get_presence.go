package presence

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// GetPresenceUseCase — use case для получения статуса присутствия.
type GetPresenceUseCase struct {
	presenceRepo repositories.PresenceRepository
}

// NewGetPresenceUseCase создаёт экземпляр GetPresenceUseCase.
func NewGetPresenceUseCase(presenceRepo repositories.PresenceRepository) *GetPresenceUseCase {
	return &GetPresenceUseCase{presenceRepo: presenceRepo}
}

// Execute возвращает статус пользователя.
func (uc *GetPresenceUseCase) Execute(ctx context.Context, userID string) (bool, int64, error) {
	isOnline, err := uc.presenceRepo.IsOnline(userID)
	if err != nil {
		return false, 0, err
	}

	lastSeen, err := uc.presenceRepo.GetLastSeen(userID)
	if err != nil {
		return false, 0, err
	}

	return isOnline, lastSeen, nil
}