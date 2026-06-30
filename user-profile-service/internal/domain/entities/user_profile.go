package entities

import "time"

type UserStatus string

const (
	UserStatusOnline  UserStatus = "online"
	UserStatusOffline UserStatus = "offline"
	UserStatusIdle    UserStatus = "idle"
	UserStatusDND     UserStatus = "dnd"
)

type UserProfile struct {
	ID           string
	Username     string
	DisplayName  string
	Bio          string
	AvatarURL    string
	Language     string
	Timezone     string
	Theme        string
	UserType     string
	OnlineStatus UserStatus
	LastSeenAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewUserProfile(id, username, displayName, userType string) *UserProfile {
	now := time.Now().UTC()
	return &UserProfile{
		ID:           id,
		Username:     username,
		DisplayName:  displayName,
		UserType:     userType,
		OnlineStatus: UserStatusOffline,
		Language:     "en",
		Timezone:     "UTC",
		Theme:        "light",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (p *UserProfile) Update(displayName, bio string) {
	if displayName != "" {
		p.DisplayName = displayName
	}
	if bio != "" {
		p.Bio = bio
	}
	p.UpdatedAt = time.Now().UTC()
}

func (p *UserProfile) SetOnlineStatus(status UserStatus) {
	p.OnlineStatus = status
	p.UpdatedAt = time.Now().UTC()
	now := time.Now().UTC()
	if status == UserStatusOnline {
		p.LastSeenAt = &now
	}
	p.UpdatedAt = now
}

func (p *UserProfile) SetAvatar(url string) {
	p.AvatarURL = url
	p.UpdatedAt = time.Now().UTC()
}

func (p *UserProfile) SetTheme(theme string) {
	p.Theme = theme
	p.UpdatedAt = time.Now().UTC()
}
