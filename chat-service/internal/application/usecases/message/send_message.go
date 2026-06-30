package message

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/vela-platform/chat-service/internal/core/entities"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// SendMessageUseCase — use case для отправки сообщения.
type SendMessageUseCase struct {
	messageRepo  repositories.MessageRepository
	presenceRepo repositories.PresenceRepository
	eventBus     interface {
		Publish(ctx context.Context, topic string, event interface{}) error
	}
}

// NewSendMessageUseCase создаёт экземпляр SendMessageUseCase.
func NewSendMessageUseCase(
	messageRepo repositories.MessageRepository,
	presenceRepo repositories.PresenceRepository,
	eventBus interface {
		Publish(ctx context.Context, topic string, event interface{}) error
	},
) *SendMessageUseCase {
	return &SendMessageUseCase{
		messageRepo:  messageRepo,
		presenceRepo: presenceRepo,
		eventBus:     eventBus,
	}
}

// SendMessageInput входные данные для отправки сообщения.
type SendMessageInput struct {
	ChatID      string
	SenderID    string
	MessageType int
	Content     string // E2E-зашифрованный контент
	PlainHash   string // хеш открытого текста для верификации
	MediaURL    string
	FileName    string
	FileSize    int64
	MimeType    string
	DurationMs  int
	ReplyToID   string
}

// SendMessageResult результат отправки сообщения.
type SendMessageResult struct {
	MessageID string
	SentAt    time.Time
}

// Execute выполняет отправку сообщения.
func (uc *SendMessageUseCase) Execute(ctx context.Context, input SendMessageInput) (*SendMessageResult, error) {
	// Создаём сущность сообщения
	params := entities.MessageParams{
		ChatID:      input.ChatID,
		SenderID:    input.SenderID,
		MessageType: entities.MessageType(input.MessageType),
		Content:     input.Content,
		PlainHash:   input.PlainHash,
		MediaURL:    input.MediaURL,
		FileName:    input.FileName,
		FileSize:    input.FileSize,
		MimeType:    input.MimeType,
		DurationMs:  input.DurationMs,
		ReplyToID:   input.ReplyToID,
	}

	msg, err := entities.NewMessage(params)
	if err != nil {
		return nil, errors.Wrap(err, "MESSAGE_CREATION_FAILED", "failed to create message entity")
	}

	// Сохраняем в репозиторий
	if err := uc.messageRepo.Save(
		msg.GetID(),
		msg.GetChatID(),
		msg.GetSenderID(),
		int(msg.GetMessageType()),
		msg.GetContent(),
		msg.GetPlainHash(),
		msg.GetMediaURL(),
		msg.GetFileName(),
		msg.GetMimeType(),
		msg.GetFileSize(),
		int64(msg.GetDurationMs()),
		msg.GetReplyToID(),
		msg.GetCreatedAt(),
	); err != nil {
		return nil, errors.Wrap(err, "MESSAGE_SAVE_FAILED", "failed to save message")
	}

	// Публикуем событие
	_ = uc.eventBus.Publish(ctx, "message.created", map[string]string{
		"message_id": msg.GetID(),
		"chat_id":    msg.GetChatID(),
		"sender_id":  msg.GetSenderID(),
	})

	return &SendMessageResult{
		MessageID: msg.GetID(),
		SentAt:    msg.GetCreatedAt(),
	}, nil
}

// GetUUID возвращает новый UUID для ID сообщения.
func GetUUID() string {
	return uuid.New().String()
}