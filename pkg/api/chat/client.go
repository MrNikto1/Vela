package chat

import (
	"context"
	"fmt"

	"github.com/vela-platform/pkg/client"
)

type ChatServiceClient struct {
	*client.ServiceClient
}

type ChatInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	AvatarURL   string `json:"avatarUrl"`
	OwnerID     string `json:"ownerId"`
	MemberCount int    `json:"memberCount"`
	CreatedAt   string `json:"createdAt"`
}

type CreateChatRequest struct {
	Type        int      `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	AvatarURL   string   `json:"avatarUrl"`
	MemberIDs   []string `json:"memberIds"`
}

type AddMemberRequest struct {
	UserID string `json:"userId"`
	Role   int    `json:"role"`
}

type ChatMember struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`
	JoinedAt string `json:"joinedAt"`
}

type Message struct {
	ID        string `json:"id"`
	ChatID    string `json:"chatId"`
	SenderID  string `json:"senderId"`
	Content   string `json:"content"`
	PlainHash string `json:"plainHash"`
	MediaURL  string `json:"mediaUrl"`
	CreatedAt string `json:"createdAt"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewClient(baseURL string, opts ...client.ClientOption) *ChatServiceClient {
	return &ChatServiceClient{
		ServiceClient: client.NewServiceClient(baseURL, opts...),
	}
}

func (c *ChatServiceClient) CreateChat(ctx context.Context, req CreateChatRequest) (*ChatInfo, error) {
	var result SuccessResponse
	if err := c.Post(ctx, "/api/v1/chats", req, &result); err != nil {
		return nil, fmt.Errorf("create chat: %w", err)
	}
	return mapToChatInfo(result.Data), nil
}

func (c *ChatServiceClient) GetChat(ctx context.Context, chatID string) (*ChatInfo, error) {
	var result SuccessResponse
	if err := c.Get(ctx, fmt.Sprintf("/api/v1/chats/%s", chatID), &result); err != nil {
		return nil, fmt.Errorf("get chat: %w", err)
	}
	return mapToChatInfo(result.Data), nil
}

func (c *ChatServiceClient) AddMember(ctx context.Context, chatID string, req AddMemberRequest) error {
	var result SuccessResponse
	if err := c.Post(ctx, fmt.Sprintf("/api/v1/chats/%s/members", chatID), req, &result); err != nil {
		return fmt.Errorf("add member: %w", err)
	}
	return nil
}

func (c *ChatServiceClient) RemoveMember(ctx context.Context, chatID, memberID string) error {
	var result SuccessResponse
	if err := c.Delete(ctx, fmt.Sprintf("/api/v1/chats/%s/members/%s", chatID, memberID), &result); err != nil {
		return fmt.Errorf("remove member: %w", err)
	}
	return nil
}

func (c *ChatServiceClient) ListMembers(ctx context.Context, chatID string) ([]ChatMember, error) {
	var result SuccessResponse
	if err := c.Get(ctx, fmt.Sprintf("/api/v1/chats/%s/members", chatID), &result); err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}

	data, ok := result.Data.([]interface{})
	if !ok {
		return nil, nil
	}

	members := make([]ChatMember, 0, len(data))
	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			members = append(members, ChatMember{
				UserID:   getString(m, "userId"),
				Username: getString(m, "username"),
				Role:     getString(m, "role"),
				JoinedAt: getString(m, "joinedAt"),
			})
		}
	}
	return members, nil
}

func mapToChatInfo(data interface{}) *ChatInfo {
	if m, ok := data.(map[string]interface{}); ok {
		return &ChatInfo{
			ID:          getString(m, "id"),
			Name:        getString(m, "name"),
			Description: getString(m, "description"),
			Type:        getString(m, "type"),
			AvatarURL:   getString(m, "avatarUrl"),
			OwnerID:     getString(m, "ownerId"),
			MemberCount: getInt(m, "memberCount"),
			CreatedAt:   getString(m, "createdAt"),
		}
	}
	return nil
}

func getString(data map[string]interface{}, key string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return ""
}

func getInt(data map[string]interface{}, key string) int {
	if v, ok := data[key].(float64); ok {
		return int(v)
	}
	return 0
}
