package presence

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// HandleTypingUseCase — use case для обработки набора текста.
type HandleTypingUseCase struct {
	presenceRepo repositories.PresenceRepository
}

// NewHandleTypingUseCase создаёт экземпляр HandleTypingUseCase.
func NewHandleTypingUseCase(presenceRepo repositories.PresenceRepository) *HandleTypingUseCase {
	return &HandleTypingUseCase{presenceRepo: presenceRepo}
}

// Execute обрабатывает событие набора текста.
func (uc *HandleTypingUseCase) Execute(ctx context.Context, userID, chatID string, isTyping bool) error {
	if userID == "" {
		return errors.New("BAD_REQUEST", "user_id is required")
	}
	if chatID == "" {
		return errors.New("BAD_REQUEST", "chat_id is required")
	}

	if isTyping {
		if err := uc.presenceRepo.SetTyping(userID, chatID); err != nil {
			return errors.Wrap(err, "SET_TYPING_FAILED", "failed to set typing status")
		}
	}

	return nil
}