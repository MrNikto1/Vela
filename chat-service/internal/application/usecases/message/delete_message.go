package message

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// DeleteMessageUseCase — use case для удаления сообщения.
type DeleteMessageUseCase struct {
	messageRepo repositories.MessageRepository
}

// NewDeleteMessageUseCase создаёт экземпляр DeleteMessageUseCase.
func NewDeleteMessageUseCase(messageRepo repositories.MessageRepository) *DeleteMessageUseCase {
	return &DeleteMessageUseCase{messageRepo: messageRepo}
}

// Execute удаляет сообщение.
func (uc *DeleteMessageUseCase) Execute(ctx context.Context, messageID, senderID string) error {
	if messageID == "" {
		return errors.New("BAD_REQUEST", "message_id is required")
	}
	if senderID == "" {
		return errors.New("BAD_REQUEST", "sender_id is required")
	}

	// Получаем сообщение
	existing, err := uc.messageRepo.GetByID(messageID)
	if err != nil {
		return errors.Wrap(err, "MESSAGE_GET_FAILED", "failed to get message")
	}

	// Проверяем право на удаление (только отправитель или админ)
	if existing.SenderID != senderID {
		return errors.New("FORBIDDEN", "only sender can delete message")
	}

	// Мягкое удаление
	if err := uc.messageRepo.Delete(messageID); err != nil {
		return errors.Wrap(err, "MESSAGE_DELETE_FAILED", "failed to delete message")
	}

	return nil
}