package message

import (
	"context"
	"time"

	"github.com/vela-platform/chat-service/internal/application/dto"
	"github.com/vela-platform/chat-service/internal/core/entities"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

// GetHistoryUseCase — use case для получения истории сообщений.
type GetHistoryUseCase struct {
	messageRepo repositories.MessageRepository
}

// NewGetHistoryUseCase создаёт экземпляр GetHistoryUseCase.
func NewGetHistoryUseCase(messageRepo repositories.MessageRepository) *GetHistoryUseCase {
	return &GetHistoryUseCase{messageRepo: messageRepo}
}

// GetHistoryInput входные данные для получения истории.
type GetHistoryInput struct {
	ChatID string
	Limit  int
	Offset int
}

// GetHistoryResult результат получения истории.
type GetHistoryResult struct {
	Messages []*entities.Message
	Total    int
}

// Execute выполняет получение истории сообщений чата.
func (uc *GetHistoryUseCase) Execute(ctx context.Context, input GetHistoryInput) (*GetHistoryResult, error) {
	if input.ChatID == "" {
		return nil, errors.New("BAD_REQUEST", "chat_id is required")
	}
	if input.Limit <= 0 {
		input.Limit = 50
	}
	if input.Limit > 100 {
		input.Limit = 100
	}

	msgs, err := uc.messageRepo.GetByChatID(input.ChatID, input.Limit, input.Offset)
	if err != nil {
		return nil, errors.Wrap(err, "HISTORY_FETCH_FAILED", "failed to fetch message history")
	}

	messages := make([]*entities.Message, 0, len(msgs))
	for _, row := range msgs {
		msg := &entities.Message{}
		msg.SetID(row.ID)
		msg.SetChatID(row.ChatID)
		msg.SetSenderID(row.SenderID)
		msg.SetContent(row.Content)
		msg.SetPlainHash(row.PlainHash)
		msg.SetMediaURL(row.MediaURL)
		msg.SetReplyToID(row.ReplyToID)
		msg.SetIsEdited(row.IsEdited)
		msg.SetIsDeleted(row.IsDeleted)
		msg.SetCreatedAt(time.UnixMilli(row.CreatedAt))
		if row.EditedAt != nil {
			t := time.UnixMilli(*row.EditedAt)
			msg.SetEditedAt(&t)
		}
		if row.DeletedAt != nil {
			t := time.UnixMilli(*row.DeletedAt)
			msg.SetDeletedAt(&t)
		}
		messages = append(messages, msg)
	}

	total := len(msgs) // В реальности будет отдельный COUNT запрос

	return &GetHistoryResult{
		Messages: messages,
		Total:    total,
	}, nil
}

// GetHistoryForChat получает историю и конвертирует в DTO.
func (uc *GetHistoryUseCase) GetHistoryForChat(ctx context.Context, chatID string, limit, offset int) (*dto.MessagesListResponse, error) {
	result, err := uc.Execute(ctx, GetHistoryInput{
		ChatID: chatID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}

	// TODO: реальный маппинг из result.Messages
	return &dto.MessagesListResponse{
		Messages: []dto.MessageResponse{},
		Total:    result.Total,
		Limit:    limit,
		Offset:   offset,
		HasMore:  offset+limit < result.Total,
	}, nil
}