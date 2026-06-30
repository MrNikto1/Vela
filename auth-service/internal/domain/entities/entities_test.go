package entities

import (
	"testing"
	"time"
)

func TestNewUser(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	if user.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", user.Email)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", user.Username)
	}
	if user.DisplayName != "Test User" {
		t.Errorf("expected display name 'Test User', got '%s'", user.DisplayName)
	}
	if user.PasswordHash != "hashedpass" {
		t.Errorf("expected password hash 'hashedpass', got '%s'", user.PasswordHash)
	}
	if user.UserType != UserTypeUser {
		t.Errorf("expected user type 'User', got '%s'", user.UserType)
	}
	if !user.IsActive {
		t.Error("expected user to be active")
	}
	if user.IsVerified {
		t.Error("expected user to be not verified")
	}
	if user.MfaEnabled {
		t.Error("expected user to have 2FA disabled")
	}
	if user.IsDeleted {
		t.Error("expected user to be not deleted")
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
	if user.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}
	if user.LastActivityAt.IsZero() {
		t.Error("expected LastActivityAt to be set")
	}
}

func TestUserEnableTwoFactorAuthentication(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	user.EnableTwoFactorAuthentication("secret123")

	if !user.MfaEnabled {
		t.Error("expected MFA to be enabled")
	}
	if user.MfaSecret == nil || *user.MfaSecret != "secret123" {
		t.Errorf("expected MFA secret 'secret123', got '%v'", user.MfaSecret)
	}
}

func TestUserDisableTwoFactorAuthentication(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)
	user.EnableTwoFactorAuthentication("secret123")

	user.DisableTwoFactorAuthentication()

	if user.MfaEnabled {
		t.Error("expected MFA to be disabled")
	}
	if user.MfaSecret != nil {
		t.Errorf("expected MFA secret to be nil, got '%v'", user.MfaSecret)
	}
}

func TestUserUpdatePassword(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "oldhash", UserTypeUser)

	user.UpdatePassword("newhash")

	if user.PasswordHash != "newhash" {
		t.Errorf("expected password hash 'newhash', got '%s'", user.PasswordHash)
	}
}

func TestUserUpdateProfile(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	newName := "Updated Name"
	newUser := "updateduser"
	user.UpdateProfile(&newName, &newUser)

	if user.DisplayName != "Updated Name" {
		t.Errorf("expected display name 'Updated Name', got '%s'", user.DisplayName)
	}
	if user.Username != "updateduser" {
		t.Errorf("expected username 'updateduser', got '%s'", user.Username)
	}
}

func TestUserUpdateProfileEmptyValues(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	empty := ""
	user.UpdateProfile(&empty, &empty)

	if user.DisplayName != "Test User" {
		t.Errorf("expected display name unchanged 'Test User', got '%s'", user.DisplayName)
	}
	if user.Username != "testuser" {
		t.Errorf("expected username unchanged 'testuser', got '%s'", user.Username)
	}
}

func TestUserActivateDeactivate(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	user.Deactivate()
	if user.IsActive {
		t.Error("expected user to be inactive after Deactivate")
	}

	user.Activate()
	if !user.IsActive {
		t.Error("expected user to be active after Activate")
	}
}

func TestUserDomainEvents(t *testing.T) {
	user := NewUser("test@example.com", "testuser", "Test User", "hashedpass", UserTypeUser)

	if len(user.DomainEvents()) != 0 {
		t.Error("expected no domain events initially")
	}

	user.AddDomainEvent(nil)
	if len(user.DomainEvents()) != 1 {
		t.Error("expected 1 domain event after AddDomainEvent")
	}

	user.ClearDomainEvents()
	if len(user.DomainEvents()) != 0 {
		t.Error("expected no domain events after ClearDomainEvents")
	}
}

func TestRefreshTokenNewRefreshToken(t *testing.T) {
	now := time.Now().UTC()
	expiresAt := now.AddDate(0, 0, 7)
	deviceType := "web"
	platform := "device_default"

	rt := NewRefreshToken("user-123", "token-abc", expiresAt, &deviceType, &platform, now)

	if rt.UserID != "user-123" {
		t.Errorf("expected UserID 'user-123', got '%s'", rt.UserID)
	}
	if rt.Token != "token-abc" {
		t.Errorf("expected Token 'token-abc', got '%s'", rt.Token)
	}
	if !rt.ExpiresAt.Equal(expiresAt) {
		t.Error("expected ExpiresAt to match")
	}
	if rt.IsRevoked {
		t.Error("expected token to not be revoked")
	}
}

func TestRefreshTokenRevoke(t *testing.T) {
	now := time.Now().UTC()
	expiresAt := now.AddDate(0, 0, 7)

	rt := NewRefreshToken("user-123", "token-abc", expiresAt, nil, nil, now)

	reason := "User logout"
	rt.Revoke(&reason)

	if !rt.IsRevoked {
		t.Error("expected token to be revoked")
	}
	if rt.RevokedReason == nil || *rt.RevokedReason != "User logout" {
		t.Errorf("expected RevokedReason 'User logout', got '%v'", rt.RevokedReason)
	}
	if rt.RevokedAt == nil {
		t.Error("expected RevokedAt to be set")
	}
}

func TestRefreshTokenIsActive(t *testing.T) {
	now := time.Now().UTC()
	future := now.AddDate(0, 0, 7)
	past := now.AddDate(0, 0, -1)

	active := NewRefreshToken("user-123", "token-abc", future, nil, nil, now)
	if !active.IsActive() {
		t.Error("expected token to be active")
	}

	expired := NewRefreshToken("user-123", "token-abc", past, nil, nil, now)
	if expired.IsActive() {
		t.Error("expected token to be not active (expired)")
	}

	revoked := NewRefreshToken("user-123", "token-abc", future, nil, nil, now)
	revoked.Revoke(nil)
	if revoked.IsActive() {
		t.Error("expected token to be not active (revoked)")
	}
}

func TestRefreshTokenIsExpired(t *testing.T) {
	now := time.Now().UTC()
	future := now.AddDate(0, 0, 7)
	past := now.AddDate(0, 0, -1)

	active := NewRefreshToken("user-123", "token-abc", future, nil, nil, now)
	if active.IsExpired() {
		t.Error("expected token to not be expired")
	}

	expired := NewRefreshToken("user-123", "token-abc", past, nil, nil, now)
	if !expired.IsExpired() {
		t.Error("expected token to be expired")
	}
}

func TestRoleCreation(t *testing.T) {
	role := NewRole("admin")

	if role.Name != "admin" {
		t.Errorf("expected name 'admin', got '%s'", role.Name)
	}
	if role.IsActive {
		t.Error("expected role to be inactive by default")
	}
	if role.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestRoleActivateDeactivate(t *testing.T) {
	role := NewRole("admin")

	role.Activate()
	if !role.IsActive {
		t.Error("expected role to be active after Activate")
	}

	role.Deactivate()
	if role.IsActive {
		t.Error("expected role to be inactive after Deactivate")
	}
}

func TestUserTypeConstants(t *testing.T) {
	if UserTypeAdmin != "Admin" {
		t.Errorf("expected UserTypeAdmin 'Admin', got '%s'", UserTypeAdmin)
	}
	if UserTypeUser != "User" {
		t.Errorf("expected UserTypeUser 'User', got '%s'", UserTypeUser)
	}
	if UserTypeModerator != "Moderator" {
		t.Errorf("expected UserTypeModerator 'Moderator', got '%s'", UserTypeModerator)
	}
}
