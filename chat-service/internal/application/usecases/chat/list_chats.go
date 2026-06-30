package chat

import (
	"context"
	"time"

	"github.com/vela-platform/chat-service/internal/application/dto"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

type ListChatsUseCase struct {
	chatRepo repositories.ChatRepository
}

func NewListChatsUseCase(chatRepo repositories.ChatRepository) *ListChatsUseCase {
	return &ListChatsUseCase{chatRepo: chatRepo}
}

type ListChatsInput struct {
	UserID string
	Limit  int
	Offset int
}

func (uc *ListChatsUseCase) Execute(ctx context.Context, input ListChatsInput) (*dto.ChatListResponse, error) {
	if input.UserID == "" {
		return nil, errors.New("BAD_REQUEST", "user_id is required")
	}
	if input.Limit <= 0 {
		input.Limit = 50
	}
	if input.Offset < 0 {
		input.Offset = 0
	}

	rows, err := uc.chatRepo.GetUserChats(input.UserID, input.Limit, input.Offset)
	if err != nil {
		return nil, errors.Wrap(err, "CHATS_LIST_FAILED", "failed to list user chats")
	}

	chats := make([]dto.ChatResponse, 0, len(rows))
	for _, row := range rows {
		chatType := "direct"
		switch row.ChatType {
		case 1:
			chatType = "group"
		case 2:
			chatType = "channel"
		}
		chats = append(chats, dto.ChatResponse{
			ID:          row.ID,
			Name:        row.Name,
			Description: row.Description,
			Type:        chatType,
			AvatarURL:   row.AvatarURL,
			OwnerID:     row.OwnerID,
			CreatedAt:   time.Unix(row.CreatedAt, 0).UTC(),
			UpdatedAt:   time.Unix(row.UpdatedAt, 0).UTC(),
		})
	}

	total := len(rows)
	if total == input.Limit {
		total++
	}

	return &dto.ChatListResponse{
		Chats:  chats,
		Total:  total,
		Limit:  input.Limit,
		Offset: input.Offset,
	}, nil
}
