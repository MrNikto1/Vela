package presence

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// SetOfflineUseCase — use case для установки статуса оффлайн.
type SetOfflineUseCase struct {
	presenceRepo repositories.PresenceRepository
}

// NewSetOfflineUseCase создаёт экземпляр SetOfflineUseCase.
func NewSetOfflineUseCase(presenceRepo repositories.PresenceRepository) *SetOfflineUseCase {
	return &SetOfflineUseCase{presenceRepo: presenceRepo}
}

// Execute устанавливает пользователя оффлайн.
func (uc *SetOfflineUseCase) Execute(ctx context.Context, userID, sessionID string) error {
	if userID == "" {
		return errors.New("BAD_REQUEST", "user_id is required")
	}

	// Удаляем сессию
	if err := uc.presenceRepo.UnregisterSession(userID, sessionID); err != nil {
		return errors.Wrap(err, "UNREGISTER_SESSION_FAILED", "failed to unregister session")
	}

	// Проверяем, остались ли ещё активные сессии
	sessions, err := uc.presenceRepo.GetUserSessions(userID)
	if err != nil {
		return errors.Wrap(err, "GET_SESSIONS_FAILED", "failed to get user sessions")
	}

	// Если нет активных сессий — устанавливаем оффлайн
	if len(sessions) == 0 {
		if err := uc.presenceRepo.SetOffline(userID); err != nil {
			return errors.Wrap(err, "SET_OFFLINE_FAILED", "failed to set user offline")
		}
	}

	return nil
}