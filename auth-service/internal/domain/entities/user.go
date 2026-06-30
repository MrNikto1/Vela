package entities

import "time"

type User struct {
	ID            string
	Email         string
	Username      string
	DisplayName   string
	AvatarURL     string
	PasswordHash  string
	UserRole      *UserRole
	UserType      UserType
	IsActive      bool
	IsVerified    bool
	MfaEnabled    bool
	EmailVerified bool
	MfaSecret     *string
	LastLoginAt   *time.Time
	LastActivityAt time.Time
	CreatedAt     time.Time
	DeletedAt     *time.Time
	UpdatedAt     time.Time
	IsDeleted     bool
	RefreshTokens []RefreshToken
	domainEvents  []DomainEvent
}

func NewUser(email, username, displayName, passwordHash string, userType UserType) *User {
	now := time.Now().UTC()
	return &User{
		Email:          email,
		Username:       username,
		DisplayName:    displayName,
		PasswordHash:   passwordHash,
		UserType:       userType,
		IsActive:       true,
		IsVerified:     false,
		MfaEnabled:     false,
		EmailVerified:  false,
		LastActivityAt: now,
		CreatedAt:      now,
		UpdatedAt:      now,
		IsDeleted:      false,
		RefreshTokens:  make([]RefreshToken, 0),
		domainEvents:   make([]DomainEvent, 0),
	}
}

func (u *User) EnableTwoFactorAuthentication(secret string) {
	u.MfaEnabled = true
	u.MfaSecret = &secret
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) DisableTwoFactorAuthentication() {
	u.MfaEnabled = false
	u.MfaSecret = nil
	u.DeletedAt = newTime(time.Now().UTC())
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) UpdatePassword(newPasswordHash string) {
	u.PasswordHash = newPasswordHash
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) UpdateProfile(displayName, username *string) {
	if displayName != nil && *displayName != "" {
		u.DisplayName = *displayName
	}
	if username != nil && *username != "" {
		u.Username = *username
	}
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) UpdateEmail(newEmail string) {
	u.Email = newEmail
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) SetAvatarURL(url string) {
	u.AvatarURL = url
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) AddDomainEvent(event DomainEvent) {
	u.domainEvents = append(u.domainEvents, event)
}

func (u *User) DomainEvents() []DomainEvent {
	return u.domainEvents
}

func (u *User) ClearDomainEvents() {
	u.domainEvents = nil
}

func newTime(t time.Time) *time.Time {
	return &t
}
