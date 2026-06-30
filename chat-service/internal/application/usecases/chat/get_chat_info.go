package chat

import (
	"context"
	"time"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
	"github.com/vela-platform/chat-service/internal/application/dto"
)

// GetChatInfoUseCase — use case для получения информации о чате.
type GetChatInfoUseCase struct {
	chatRepo repositories.ChatRepository
}

// NewGetChatInfoUseCase создаёт экземпляр GetChatInfoUseCase.
func NewGetChatInfoUseCase(chatRepo repositories.ChatRepository) *GetChatInfoUseCase {
	return &GetChatInfoUseCase{chatRepo: chatRepo}
}

// GetChatInfoInput входные данные.
type GetChatInfoInput struct {
	ChatID string
}

// Execute выполняет получение информации о чате.
func (uc *GetChatInfoUseCase) Execute(ctx context.Context, input GetChatInfoInput) (*dto.ChatResponse, error) {
	if input.ChatID == "" {
		return nil, errors.New("BAD_REQUEST", "chat_id is required")
	}

	row, err := uc.chatRepo.GetByID(input.ChatID)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_GET_FAILED", "failed to get chat")
	}

	chatType := "direct"
	switch row.ChatType {
	case 1:
		chatType = "group"
	case 2:
		chatType = "channel"
	}

	return &dto.ChatResponse{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description,
		Type:        chatType,
		AvatarURL:   row.AvatarURL,
		OwnerID:     row.OwnerID,
		CreatedAt:   time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:   time.Unix(row.UpdatedAt, 0).UTC(),
	}, nil
}

// GetChatMembersUseCase — use case для получения участников чата.
type GetChatMembersUseCase struct {
	chatRepo repositories.ChatRepository
}

// NewGetChatMembersUseCase создаёт экземпляр.
func NewGetChatMembersUseCase(chatRepo repositories.ChatRepository) *GetChatMembersUseCase {
	return &GetChatMembersUseCase{chatRepo: chatRepo}
}

// Execute возвращает список участников чата.
func (uc *GetChatMembersUseCase) Execute(ctx context.Context, chatID string) ([]dto.Member, error) {
	if chatID == "" {
		return nil, errors.New("BAD_REQUEST", "chat_id is required")
	}

	_, err := uc.chatRepo.GetByID(chatID)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_MEMBERS_GET_FAILED", "failed to get chat")
	}

	rows, err := uc.chatRepo.GetMembers(chatID)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_MEMBERS_GET_FAILED", "failed to get chat members")
	}

	members := make([]dto.Member, 0, len(rows))
	for _, row := range rows {
		role := "member"
		switch row.Role {
		case 1:
			role = "admin"
		case 2:
			role = "owner"
		case 3:
			role = "muted"
		case 4:
			role = "banned"
		}
		members = append(members, dto.Member{
			UserID:   row.UserID,
			Role:     role,
			JoinedAt: time.Unix(row.JoinedAt, 0).UTC(),
		})
	}

	return members, nil
}