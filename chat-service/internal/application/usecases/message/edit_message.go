package message

import (
	"context"
	"time"

	"github.com/vela-platform/chat-service/internal/core/entities"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// EditMessageUseCase — use case для редактирования сообщения.
type EditMessageUseCase struct {
	messageRepo repositories.MessageRepository
}

// NewEditMessageUseCase создаёт экземпляр EditMessageUseCase.
func NewEditMessageUseCase(messageRepo repositories.MessageRepository) *EditMessageUseCase {
	return &EditMessageUseCase{messageRepo: messageRepo}
}

// EditMessageInput входные данные для редактирования.
type EditMessageInput struct {
	MessageID   string
	SenderID    string
	NewContent  string // E2E-зашифрованный контент
	NewPlainHash string // новый хеш открытого текста
}

// EditMessageResult результат редактирования.
type EditMessageResult struct {
	EditedAt time.Time
}

// Execute выполняет редактирование сообщения.
func (uc *EditMessageUseCase) Execute(ctx context.Context, input EditMessageInput) (*EditMessageResult, error) {
	if input.MessageID == "" {
		return nil, errors.New("BAD_REQUEST", "message_id is required")
	}
	if input.NewContent == "" && input.NewPlainHash == "" {
		return nil, errors.New("BAD_REQUEST", "new content or plain hash is required")
	}

	// Получаем сообщение из БД
	existing, err := uc.messageRepo.GetByID(input.MessageID)
	if err != nil {
		return nil, errors.Wrap(err, "MESSAGE_GET_FAILED", "failed to get message")
	}

	// Проверяем право на редактирование
	if existing.SenderID != input.SenderID {
		return nil, errors.New("FORBIDDEN", "only sender can edit message")
	}

	// Обновляем через сущность
	msg := &entities.Message{}
	msg.Edit(input.NewContent, input.NewPlainHash)

	// Сохраняем в БД
	if err := uc.messageRepo.Edit(
		input.MessageID,
		input.NewContent,
		input.NewPlainHash,
	); err != nil {
		return nil, errors.Wrap(err, "MESSAGE_EDIT_FAILED", "failed to edit message")
	}

	return &EditMessageResult{
		EditedAt: time.Now().UTC(),
	}, nil
}