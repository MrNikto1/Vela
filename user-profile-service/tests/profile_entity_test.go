package tests

import (
	"testing"
	"time"

	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

func TestNewUserProfile(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John Doe", "user")

	if p.ID != "id-1" {
		t.Errorf("expected ID id-1, got %s", p.ID)
	}
	if p.Username != "johndoe" {
		t.Errorf("expected username johndoe, got %s", p.Username)
	}
	if p.DisplayName != "John Doe" {
		t.Errorf("expected DisplayName John Doe, got %s", p.DisplayName)
	}
	if p.UserType != "user" {
		t.Errorf("expected UserType user, got %s", p.UserType)
	}
	if p.OnlineStatus != entities.UserStatusOffline {
		t.Errorf("expected OnlineStatus offline, got %s", p.OnlineStatus)
	}
	if p.Language != "en" {
		t.Errorf("expected Language en, got %s", p.Language)
	}
	if p.Timezone != "UTC" {
		t.Errorf("expected Timezone UTC, got %s", p.Timezone)
	}
	if p.Theme != "light" {
		t.Errorf("expected Theme light, got %s", p.Theme)
	}
	if p.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be non-zero")
	}
	if p.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero")
	}
	if p.LastSeenAt != nil {
		t.Error("expected LastSeenAt to be nil")
	}
}

func TestUserProfile_Update(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John", "user")
	oldUpdated := p.UpdatedAt

	time.Sleep(time.Millisecond)
	p.Update("Jane", "Hello world")

	if p.DisplayName != "Jane" {
		t.Errorf("expected DisplayName Jane, got %s", p.DisplayName)
	}
	if p.Bio != "Hello world" {
		t.Errorf("expected Bio 'Hello world', got %s", p.Bio)
	}
	if !p.UpdatedAt.After(oldUpdated) {
		t.Error("expected UpdatedAt to be after previous value")
	}
}

func TestUserProfile_Update_EmptyFields(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John", "user")
	p.Update("", "")

	if p.DisplayName != "John" {
		t.Errorf("expected DisplayName to remain John, got %s", p.DisplayName)
	}
	if p.Bio != "" {
		t.Errorf("expected Bio to remain empty, got %s", p.Bio)
	}
}

func TestUserProfile_SetOnlineStatus(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John", "user")
	oldUpdated := p.UpdatedAt

	time.Sleep(time.Millisecond)
	p.SetOnlineStatus(entities.UserStatusOnline)

	if p.OnlineStatus != entities.UserStatusOnline {
		t.Errorf("expected OnlineStatus online, got %s", p.OnlineStatus)
	}
	if p.LastSeenAt == nil {
		t.Fatal("expected LastSeenAt to be set when going online")
	}
	if !p.UpdatedAt.After(oldUpdated) {
		t.Error("expected UpdatedAt to change after setting status")
	}

	oldUpdated2 := p.UpdatedAt
	lastSeen := *p.LastSeenAt

	time.Sleep(time.Millisecond)
	p.SetOnlineStatus(entities.UserStatusIdle)

	if p.OnlineStatus != entities.UserStatusIdle {
		t.Errorf("expected OnlineStatus idle, got %s", p.OnlineStatus)
	}
	if !p.UpdatedAt.After(oldUpdated2) {
		t.Error("expected UpdatedAt to change again")
	}
	if p.LastSeenAt == nil || !p.LastSeenAt.Equal(lastSeen) {
		t.Error("expected LastSeenAt to retain previous value when not going online")
	}
}

func TestUserProfile_SetAvatar(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John", "user")
	p.SetAvatar("https://example.com/avatar.png")

	if p.AvatarURL != "https://example.com/avatar.png" {
		t.Errorf("expected avatar URL to be set, got %s", p.AvatarURL)
	}
	if p.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero after SetAvatar")
	}
}

func TestUserProfile_SetTheme(t *testing.T) {
	p := entities.NewUserProfile("id-1", "johndoe", "John", "user")
	p.SetTheme("dark")

	if p.Theme != "dark" {
		t.Errorf("expected Theme dark, got %s", p.Theme)
	}
	if p.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero after SetTheme")
	}
}

func TestNewPrivacySettings(t *testing.T) {
	s := entities.NewPrivacySettings("user-1")

	if s.UserID != "user-1" {
		t.Errorf("expected UserID user-1, got %s", s.UserID)
	}
	if !s.ShowOnlineStatus {
		t.Error("expected ShowOnlineStatus to default to true")
	}
	if !s.ShowLastSeen {
		t.Error("expected ShowLastSeen to default to true")
	}
	if !s.AllowFriendRequests {
		t.Error("expected AllowFriendRequests to default to true")
	}
	if !s.ShowInSearch {
		t.Error("expected ShowInSearch to default to true")
	}
	if s.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero")
	}
}

func TestPrivacySettings_Update(t *testing.T) {
	s := entities.NewPrivacySettings("user-1")

	s.Update(false, false, false, false)

	if s.ShowOnlineStatus {
		t.Error("expected ShowOnlineStatus to be false")
	}
	if s.ShowLastSeen {
		t.Error("expected ShowLastSeen to be false")
	}
	if s.AllowFriendRequests {
		t.Error("expected AllowFriendRequests to be false")
	}
	if s.ShowInSearch {
		t.Error("expected ShowInSearch to be false")
	}

	s.Update(true, true, true, true)

	if !s.ShowOnlineStatus {
		t.Error("expected ShowOnlineStatus to be true after second update")
	}
	if !s.ShowLastSeen {
		t.Error("expected ShowLastSeen to be true after second update")
	}
	if !s.AllowFriendRequests {
		t.Error("expected AllowFriendRequests to be true after second update")
	}
	if !s.ShowInSearch {
		t.Error("expected ShowInSearch to be true after second update")
	}
}

func TestNewFriendRequest(t *testing.T) {
	f := entities.NewFriendRequest("user-1", "user-2")

	if f.UserID != "user-1" {
		t.Errorf("expected UserID user-1, got %s", f.UserID)
	}
	if f.FriendID != "user-2" {
		t.Errorf("expected FriendID user-2, got %s", f.FriendID)
	}
	if f.Status != entities.FriendStatusPending {
		t.Errorf("expected Status pending, got %s", f.Status)
	}
	if f.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be non-zero")
	}
	if f.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero")
	}
}

func TestFriend_Accept(t *testing.T) {
	f := entities.NewFriendRequest("user-1", "user-2")
	f.Accept()

	if f.Status != entities.FriendStatusAccepted {
		t.Errorf("expected Status accepted, got %s", f.Status)
	}
	if f.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero after Accept")
	}
}

func TestFriend_Block(t *testing.T) {
	f := entities.NewFriendRequest("user-1", "user-2")
	f.Block()

	if f.Status != entities.FriendStatusBlocked {
		t.Errorf("expected Status blocked, got %s", f.Status)
	}
	if f.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be non-zero after Block")
	}
}
