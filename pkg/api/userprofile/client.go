package userprofile

import (
	"context"
	"fmt"

	"github.com/vela-platform/pkg/client"
)

type UserProfileClient struct {
	*client.ServiceClient
}

type UserProfile struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl"`
	Status      string `json:"status"`
	UserType    string `json:"userType"`
	CreatedAt   string `json:"createdAt"`
}

type UpdateProfileRequest struct {
	DisplayName *string `json:"displayName,omitempty"`
	Username    *string `json:"username,omitempty"`
	AvatarURL   *string `json:"avatarUrl,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type Friend struct {
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Status    string `json:"status"`
	AddedAt   string `json:"addedAt"`
}

type PrivacySettings struct {
	ProfileVisibility   string `json:"profileVisibility"`
	LastSeenVisibility  string `json:"lastSeenVisibility"`
	ReadReceipts        bool   `json:"readReceipts"`
	TypingIndicator     bool   `json:"typingIndicator"`
	AllowVoiceCalls     bool   `json:"allowVoiceCalls"`
	AllowVideoCalls     bool   `json:"allowVideoCalls"`
	AllowFriendRequests bool   `json:"allowFriendRequests"`
}

type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewClient(baseURL string, opts ...client.ClientOption) *UserProfileClient {
	return &UserProfileClient{
		ServiceClient: client.NewServiceClient(baseURL, opts...),
	}
}

func (c *UserProfileClient) GetProfile(ctx context.Context, userID string) (*UserProfile, error) {
	var result SuccessResponse
	if err := c.Get(ctx, fmt.Sprintf("/api/v1/users/%s", userID), &result); err != nil {
		return nil, fmt.Errorf("get profile: %w", err)
	}
	return mapToProfile(result.Data), nil
}

func (c *UserProfileClient) GetMe(ctx context.Context) (*UserProfile, error) {
	var result SuccessResponse
	if err := c.Get(ctx, "/api/v1/users/me", &result); err != nil {
		return nil, fmt.Errorf("get me: %w", err)
	}
	return mapToProfile(result.Data), nil
}

func (c *UserProfileClient) UpdateProfile(ctx context.Context, req UpdateProfileRequest) (*UserProfile, error) {
	var result SuccessResponse
	if err := c.Patch(ctx, "/api/v1/users/me", req, &result); err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return mapToProfile(result.Data), nil
}

func (c *UserProfileClient) SearchUsers(ctx context.Context, query string) ([]UserProfile, error) {
	var result SuccessResponse
	if err := c.Get(ctx, fmt.Sprintf("/api/v1/users/search?q=%s", query), &result); err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}

	data, ok := result.Data.([]interface{})
	if !ok {
		return nil, nil
	}

	profiles := make([]UserProfile, 0, len(data))
	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			profiles = append(profiles, mapToProfileData(m))
		}
	}
	return profiles, nil
}

func (c *UserProfileClient) GetFriends(ctx context.Context) ([]Friend, error) {
	var result SuccessResponse
	if err := c.Get(ctx, "/api/v1/users/friends", &result); err != nil {
		return nil, fmt.Errorf("get friends: %w", err)
	}

	data, ok := result.Data.([]interface{})
	if !ok {
		return nil, nil
	}

	friends := make([]Friend, 0, len(data))
	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			friends = append(friends, Friend{
				UserID:   getString(m, "userId"),
				Username: getString(m, "username"),
				Status:   getString(m, "status"),
				AddedAt:  getString(m, "addedAt"),
			})
		}
	}
	return friends, nil
}

func (c *UserProfileClient) AddFriend(ctx context.Context, friendUserID string) error {
	var result SuccessResponse
	if err := c.Post(ctx, "/api/v1/users/friends/add", map[string]string{"friendId": friendUserID}, &result); err != nil {
		return fmt.Errorf("add friend: %w", err)
	}
	return nil
}

func (c *UserProfileClient) RemoveFriend(ctx context.Context, friendUserID string) error {
	var result SuccessResponse
	if err := c.Delete(ctx, fmt.Sprintf("/api/v1/users/friends/%s", friendUserID), &result); err != nil {
		return fmt.Errorf("remove friend: %w", err)
	}
	return nil
}

func (c *UserProfileClient) GetPrivacySettings(ctx context.Context) (*PrivacySettings, error) {
	var result SuccessResponse
	if err := c.Get(ctx, "/api/v1/users/privacy", &result); err != nil {
		return nil, fmt.Errorf("get privacy settings: %w", err)
	}

	data, ok := result.Data.(map[string]interface{})
	if !ok {
		return nil, nil
	}

	return &PrivacySettings{
		ProfileVisibility:   getString(data, "profileVisibility"),
		LastSeenVisibility:  getString(data, "lastSeenVisibility"),
		ReadReceipts:        getBool(data, "readReceipts"),
		TypingIndicator:     getBool(data, "typingIndicator"),
		AllowVoiceCalls:     getBool(data, "allowVoiceCalls"),
		AllowVideoCalls:     getBool(data, "allowVideoCalls"),
		AllowFriendRequests: getBool(data, "allowFriendRequests"),
	}, nil
}

func mapToProfile(data interface{}) *UserProfile {
	if m, ok := data.(map[string]interface{}); ok {
		profile := mapToProfileData(m)
		return &profile
	}
	return nil
}

func mapToProfileData(data map[string]interface{}) UserProfile {
	return UserProfile{
		ID:          getString(data, "id"),
		Email:       getString(data, "email"),
		Username:    getString(data, "username"),
		DisplayName: getString(data, "displayName"),
		AvatarURL:   getString(data, "avatarUrl"),
		Status:      getString(data, "status"),
		UserType:    getString(data, "userType"),
		CreatedAt:   getString(data, "createdAt"),
	}
}

func getString(data map[string]interface{}, key string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return ""
}

func getBool(data map[string]interface{}, key string) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return false
}
