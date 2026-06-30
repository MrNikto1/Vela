package entities

import (
	"time"
)

// User представляет сущность пользователя (локальная проекция).
type User struct {
	id             string
	username       string
	displayName    string
	avatarURL      string
	status         UserStatus
	lastSeenAt     time.Time
	createdAt      time.Time
}

// UserStatus определяет статус пользователя.
type UserStatus int

const (
	StatusOffline  UserStatus = iota
	StatusOnline
	StatusTyping
	StatusAway
)

// NewUser создаёт нового пользователя.
func NewUser(params UserParams) (*User, error) {
	if params.ID == "" {
		return nil, ErrEmptyUserID
	}
	return &User{
		id:          params.ID,
		username:    params.Username,
		displayName: params.DisplayName,
		avatarURL:   params.AvatarURL,
		status:      StatusOffline,
		createdAt:   time.Now().UTC(),
	}, nil
}

// SetOnline устанавливает статус "онлайн".
func (u *User) SetOnline() {
	u.status = StatusOnline
	u.lastSeenAt = time.Now().UTC()
}

// SetOffline устанавливает статус "оффлайн".
func (u *User) SetOffline() {
	u.status = StatusOffline
	u.lastSeenAt = time.Now().UTC()
}

// SetTyping устанавливает статус "печатает".
func (u *User) SetTyping() {
	u.status = StatusTyping
}

// GetID возвращает ID пользователя.
func (u *User) GetID() string { return u.id }

// GetUsername возвращает username.
func (u *User) GetUsername() string { return u.username }

// GetDisplayName возвращает отображаемое имя.
func (u *User) GetDisplayName() string { return u.displayName }

// GetStatus возвращает текущий статус.
func (u *User) GetStatus() UserStatus { return u.status }

// GetLastSeenAt возвращает время последней активности.
func (u *User) GetLastSeenAt() time.Time { return u.lastSeenAt }

// --- Params & Errors ---

type UserParams struct {
	ID          string
	Username    string
	DisplayName string
	AvatarURL   string
}

var (
	ErrEmptyUserID = entitiesError("user ID cannot be empty")
)