package chat

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
	"github.com/vela-platform/chat-service/internal/application/dto"
)

// AddMemberUseCase — use case для добавления участника в чат.
type AddMemberUseCase struct {
	chatRepo     repositories.ChatRepository
	presenceRepo interface {
		IsOnline(userID string) (bool, error)
	}
}

// NewAddMemberUseCase создаёт экземпляр AddMemberUseCase.
func NewAddMemberUseCase(
	chatRepo repositories.ChatRepository,
	presenceRepo interface {
		IsOnline(userID string) (bool, error)
	},
) *AddMemberUseCase {
	return &AddMemberUseCase{
		chatRepo:     chatRepo,
		presenceRepo: presenceRepo,
	}
}

// Execute добавляет участника в чат.
func (uc *AddMemberUseCase) Execute(ctx context.Context, chatID, userID, requesterID string, role int) (*dto.ChatResponse, error) {
	if chatID == "" {
		return nil, errors.New("BAD_REQUEST", "chat_id is required")
	}
	if userID == "" {
		return nil, errors.New("BAD_REQUEST", "user_id is required")
	}

	// Проверяем, что чат существует
	chatRow, err := uc.chatRepo.GetByID(chatID)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_GET_FAILED", "failed to get chat")
	}

	// Проверяем, что requester является участником
	members, err := uc.chatRepo.GetMembers(chatID)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_MEMBERS_GET_FAILED", "failed to get members")
	}

	requesterIsMember := false
	for _, m := range members {
		if m.UserID == requesterID && m.LeftAt == nil {
			requesterIsMember = true
			break
		}
	}
	if !requesterIsMember {
		return nil, errors.New("FORBIDDEN", "requester is not a member of this chat")
	}

	// Добавляем участника
	if err := uc.chatRepo.AddMember(chatID, userID, role); err != nil {
		return nil, errors.Wrap(err, "CHAT_MEMBER_ADD_FAILED", "failed to add member")
	}

	return &dto.ChatResponse{
		ID: chatRow.ID,
		Name: chatRow.Name,
	}, nil
}