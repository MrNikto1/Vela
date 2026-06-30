package chat

import (
	"context"

	"github.com/vela-platform/chat-service/internal/core/entities"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
	"github.com/vela-platform/chat-service/internal/application/dto"
	"github.com/vela-platform/chat-service/internal/application/mapper"
)

// CreateChatUseCase — use case для создания чата.
type CreateChatUseCase struct {
	chatRepo repositories.ChatRepository
}

// NewCreateChatUseCase создаёт экземпляр CreateChatUseCase.
func NewCreateChatUseCase(chatRepo repositories.ChatRepository) *CreateChatUseCase {
	return &CreateChatUseCase{chatRepo: chatRepo}
}

// CreateChatInput входные данные для создания чата.
type CreateChatInput struct {
	Type        entities.ChatType
	Name        string
	Description string
	AvatarURL   string
	OwnerID     string
	MemberIDs   []string
}

// Execute создаёт новый чат.
func (uc *CreateChatUseCase) Execute(ctx context.Context, input CreateChatInput) (*dto.ChatResponse, error) {
	params := entities.ChatParams{
		Name:        input.Name,
		Description: input.Description,
		ChatType:    input.Type,
		AvatarURL:   input.AvatarURL,
		OwnerID:     input.OwnerID,
		MemberIDs:   input.MemberIDs,
	}

	chat, err := entities.NewChat(params)
	if err != nil {
		return nil, errors.Wrap(err, "CHAT_CREATION_FAILED", "failed to create chat entity")
	}

	// Сохраняем в БД
	if err := uc.chatRepo.Create(
		chat.GetID(),
		chat.GetName(),
		chat.GetDescription(),
		chat.GetOwnerID(),
		int(input.Type),
	); err != nil {
		return nil, errors.Wrap(err, "CHAT_SAVE_FAILED", "failed to save chat to repository")
	}

	// Сохраняем участников
	for _, memberID := range input.MemberIDs {
		role := 0 // RoleMember
		if memberID == input.OwnerID {
			role = 2 // RoleOwner
		}
		if err := uc.chatRepo.AddMember(chat.GetID(), memberID, role); err != nil {
			return nil, errors.Wrap(err, "CHAT_MEMBER_ADD_FAILED", "failed to add member")
		}
	}

	return mapper.ChatToResponse(chat), nil
}