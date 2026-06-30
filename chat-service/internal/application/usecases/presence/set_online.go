package presence

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// SetOnlineUseCase — use case для установки статуса "онлайн".
type SetOnlineUseCase struct {
	presenceRepo repositories.PresenceRepository
}

// NewSetOnlineUseCase создаёт экземпляр SetOnlineUseCase.
func NewSetOnlineUseCase(presenceRepo repositories.PresenceRepository) *SetOnlineUseCase {
	return &SetOnlineUseCase{presenceRepo: presenceRepo}
}

// Execute устанавливает пользователя онлайн.
func (uc *SetOnlineUseCase) Execute(ctx context.Context, userID, sessionID string) error {
	if userID == "" {
		return errors.New("BAD_REQUEST", "user_id is required")
	}

	if err := uc.presenceRepo.SetOnline(userID); err != nil {
		return errors.Wrap(err, "SET_ONLINE_FAILED", "failed to set user online")
	}

	if err := uc.presenceRepo.RegisterSession(userID, sessionID); err != nil {
		return errors.Wrap(err, "REGISTER_SESSION_FAILED", "failed to register session")
	}

	return nil
}