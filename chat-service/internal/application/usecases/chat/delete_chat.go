package chat

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// DeleteChatUseCase — use case для удаления чата.
type DeleteChatUseCase struct {
	chatRepo repositories.ChatRepository
}

// NewDeleteChatUseCase создаёт экземпляр DeleteChatUseCase.
func NewDeleteChatUseCase(chatRepo repositories.ChatRepository) *DeleteChatUseCase {
	return &DeleteChatUseCase{chatRepo: chatRepo}
}

// Execute удаляет чат.
func (uc *DeleteChatUseCase) Execute(ctx context.Context, chatID, requesterID string) error {
	if chatID == "" {
		return errors.New("BAD_REQUEST", "chat_id is required")
	}
	if requesterID == "" {
		return errors.New("BAD_REQUEST", "requester_id is required")
	}

	// Получаем чат
	chatRow, err := uc.chatRepo.GetByID(chatID)
	if err != nil {
		return errors.Wrap(err, "CHAT_GET_FAILED", "failed to get chat")
	}

	// Проверяем, что requester является владельцем
	if chatRow.OwnerID != requesterID {
		return errors.New("FORBIDDEN", "only owner can delete chat")
	}

	// Удаляем чат
	if err := uc.chatRepo.Delete(chatID); err != nil {
		return errors.Wrap(err, "CHAT_DELETE_FAILED", "failed to delete chat")
	}

	return nil
}