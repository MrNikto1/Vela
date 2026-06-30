package mapper

import (
	vela "github.com/vela-platform/chat-service/internal/application/dto"
	"github.com/vela-platform/chat-service/internal/core/entities"
)

// MessageToResponse converts a Message entity to a MessageResponse DTO.
func MessageToResponse(msg *entities.Message) *vela.MessageResponse {
	return &vela.MessageResponse{
		ID:         msg.GetID(),
		ChatID:     msg.GetChatID(),
		SenderID:   msg.GetSenderID(),
		Type:       int(msg.GetMessageType()),
		Content:    msg.GetContent(),
		PlainHash:  msg.GetPlainHash(),
		MediaURL:   msg.GetMediaURL(),
		FileName:   msg.GetFileName(),
		FileSize:   msg.GetFileSize(),
		MimeType:   msg.GetMimeType(),
		DurationMs: msg.GetDurationMs(),
		ReplyToID:  msg.GetReplyToID(),
		IsEdited:   msg.IsEdited(),
		IsDeleted:  msg.IsDeleted(),
		CreatedAt:  msg.GetCreatedAt(),
	}
}

// MessagesToResponse converts a slice of Message entities to a list response.
func MessagesToResponse(msgs []*entities.Message, total, limit, offset int) *vela.MessagesListResponse {
	resp := &vela.MessagesListResponse{
		Messages: make([]vela.MessageResponse, 0, len(msgs)),
		Total:    total,
		Limit:    limit,
		Offset:   offset,
		HasMore:  offset+limit < total,
	}
	for _, m := range msgs {
		resp.Messages = append(resp.Messages, *MessageToResponse(m))
	}
	return resp
}

// ChatToResponse converts a Chat entity to a ChatResponse DTO.
func ChatToResponse(chat *entities.Chat) *vela.ChatResponse {
	members := make([]vela.Member, 0)
	for _, p := range chat.GetMembers() {
		members = append(members, vela.Member{
			UserID:   p.GetUserID(),
			Role:     roleToString(p.GetRole()),
			JoinedAt: p.GetJoinedAt(),
		})
	}

	return &vela.ChatResponse{
		ID:          chat.GetID(),
		Name:        chat.GetName(),
		Description: chat.GetDescription(),
		Type:        chatTypeToString(chat.GetChatType()),
		AvatarURL:   chat.GetAvatarURL(),
		OwnerID:     chat.GetOwnerID(),
		Members:     members,
		CreatedAt:   chat.GetCreatedAt(),
		UpdatedAt:   chat.GetUpdatedAt(),
	}
}

// ChatsToResponse converts a slice of Chat entities to a list response.
func ChatsToResponse(chats []*entities.Chat, total, limit, offset int) *vela.ChatListResponse {
	resp := &vela.ChatListResponse{
		Chats:  make([]vela.ChatResponse, 0, len(chats)),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	for _, c := range chats {
		resp.Chats = append(resp.Chats, *ChatToResponse(c))
	}
	return resp
}

func chatTypeToString(t entities.ChatType) string {
	switch t {
	case entities.ChatTypeDirect:
		return "direct"
	case entities.ChatTypeGroup:
		return "group"
	case entities.ChatTypeChannel:
		return "channel"
	default:
		return "unknown"
	}
}

func roleToString(r entities.ParticipantRole) string {
	switch r {
	case entities.RoleAdmin:
		return "admin"
	case entities.RoleOwner:
		return "owner"
	case entities.RoleMuted:
		return "muted"
	case entities.RoleBanned:
		return "banned"
	default:
		return "member"
	}
}