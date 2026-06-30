package dto

import "time"

// CreateChatRequest DTO для создания чата.
type CreateChatRequest struct {
	Type        string   `json:"type" validate:"required,oneof=direct group channel"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Members     []string `json:"members" validate:"required,min=1"`
}

// ChatResponse DTO ответа с чатом.
type ChatResponse struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Type        string      `json:"type"`
	AvatarURL   string      `json:"avatar_url"`
	OwnerID     string      `json:"owner_id"`
	Members     []Member    `json:"members"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Member модель участника для API.
type Member struct {
	UserID   string    `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

// AddMemberRequest DTO для добавления участника.
type AddMemberRequest struct {
	UserID string `json:"user_id" validate:"required"`
	Role   string `json:"role" validate:"oneof=member admin"`
}

// ChatListResponse DTO списка чатов.
type ChatListResponse struct {
	Chats  []ChatResponse `json:"chats"`
	Total  int            `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// GetChatInfoRequest DTO для получения информации о чате.
type GetChatInfoRequest struct {
	ChatID string `json:"chat_id" validate:"required"`
}

// RemoveMemberRequest DTO для удаления участника.
type RemoveMemberRequest struct {
	UserID string `json:"user_id" validate:"required"`
}