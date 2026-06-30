package responses

import (
	"time"

	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type SuccessResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type ProfileDTO struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	DisplayName  string     `json:"display_name"`
	Bio          string     `json:"bio"`
	AvatarURL    string     `json:"avatar_url"`
	Language     string     `json:"language"`
	Timezone     string     `json:"timezone"`
	Theme        string     `json:"theme"`
	UserType     string     `json:"user_type"`
	OnlineStatus string     `json:"online_status"`
	LastSeenAt   *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type PrivacySettingsDTO struct {
	ShowOnlineStatus    bool `json:"show_online_status"`
	ShowLastSeen        bool `json:"show_last_seen"`
	AllowFriendRequests bool `json:"allow_friend_requests"`
	ShowInSearch        bool `json:"show_in_search"`
}

type FriendDTO struct {
	UserID    string    `json:"user_id"`
	FriendID  string    `json:"friend_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func ToProfileDTO(p *entities.UserProfile) ProfileDTO {
	dto := ProfileDTO{
		ID:           p.ID,
		Username:     p.Username,
		DisplayName:  p.DisplayName,
		Bio:          p.Bio,
		AvatarURL:    p.AvatarURL,
		Language:     p.Language,
		Timezone:     p.Timezone,
		Theme:        p.Theme,
		UserType:     p.UserType,
		OnlineStatus: string(p.OnlineStatus),
		LastSeenAt:   p.LastSeenAt,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
	return dto
}

func ToPrivacySettingsDTO(s *entities.PrivacySettings) PrivacySettingsDTO {
	return PrivacySettingsDTO{
		ShowOnlineStatus:    s.ShowOnlineStatus,
		ShowLastSeen:        s.ShowLastSeen,
		AllowFriendRequests: s.AllowFriendRequests,
		ShowInSearch:        s.ShowInSearch,
	}
}

func ToFriendDTO(f *entities.Friend) FriendDTO {
	return FriendDTO{
		UserID:    f.UserID,
		FriendID:  f.FriendID,
		Status:    string(f.Status),
		CreatedAt: f.CreatedAt,
	}
}

func ToFriendDTOs(friends []*entities.Friend) []FriendDTO {
	dtos := make([]FriendDTO, len(friends))
	for i, f := range friends {
		dtos[i] = ToFriendDTO(f)
	}
	return dtos
}
