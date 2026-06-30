package tests

import (
	"testing"
	"time"

	"github.com/vela-platform/user-profile-service/internal/api/responses"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

func TestToProfileDTO(t *testing.T) {
	now := time.Now().UTC()
	p := &entities.UserProfile{
		ID:           "id-1",
		Username:     "johndoe",
		DisplayName:  "John Doe",
		Bio:          "Hello",
		AvatarURL:    "https://example.com/avatar.png",
		Language:     "en",
		Timezone:     "UTC",
		Theme:        "light",
		UserType:     "user",
		OnlineStatus: entities.UserStatusOnline,
		LastSeenAt:   &now,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	dto := responses.ToProfileDTO(p)

	if dto.ID != p.ID {
		t.Errorf("expected ID %s, got %s", p.ID, dto.ID)
	}
	if dto.Username != p.Username {
		t.Errorf("expected Username %s, got %s", p.Username, dto.Username)
	}
	if dto.DisplayName != p.DisplayName {
		t.Errorf("expected DisplayName %s, got %s", p.DisplayName, dto.DisplayName)
	}
	if dto.Bio != p.Bio {
		t.Errorf("expected Bio %s, got %s", p.Bio, dto.Bio)
	}
	if dto.AvatarURL != p.AvatarURL {
		t.Errorf("expected AvatarURL %s, got %s", p.AvatarURL, dto.AvatarURL)
	}
	if dto.Language != p.Language {
		t.Errorf("expected Language %s, got %s", p.Language, dto.Language)
	}
	if dto.Timezone != p.Timezone {
		t.Errorf("expected Timezone %s, got %s", p.Timezone, dto.Timezone)
	}
	if dto.Theme != p.Theme {
		t.Errorf("expected Theme %s, got %s", p.Theme, dto.Theme)
	}
	if dto.UserType != p.UserType {
		t.Errorf("expected UserType %s, got %s", p.UserType, dto.UserType)
	}
	if dto.OnlineStatus != string(p.OnlineStatus) {
		t.Errorf("expected OnlineStatus %s, got %s", p.OnlineStatus, dto.OnlineStatus)
	}
	if dto.LastSeenAt == nil || !dto.LastSeenAt.Equal(*p.LastSeenAt) {
		t.Error("LastSeenAt mismatch")
	}
	if !dto.CreatedAt.Equal(p.CreatedAt) {
		t.Error("CreatedAt mismatch")
	}
	if !dto.UpdatedAt.Equal(p.UpdatedAt) {
		t.Error("UpdatedAt mismatch")
	}
}

func TestToProfileDTO_NilLastSeen(t *testing.T) {
	now := time.Now().UTC()
	p := &entities.UserProfile{
		ID: "id-1", Username: "johndoe", DisplayName: "John",
		UserType: "user", OnlineStatus: entities.UserStatusOffline,
		Language: "en", Timezone: "UTC", Theme: "light",
		CreatedAt: now, UpdatedAt: now,
	}

	dto := responses.ToProfileDTO(p)

	if dto.LastSeenAt != nil {
		t.Error("expected LastSeenAt to be nil")
	}
}

func TestToPrivacySettingsDTO(t *testing.T) {
	s := &entities.PrivacySettings{
		UserID:              "user-1",
		ShowOnlineStatus:    true,
		ShowLastSeen:        false,
		AllowFriendRequests: true,
		ShowInSearch:        false,
		UpdatedAt:           time.Now().UTC(),
	}

	dto := responses.ToPrivacySettingsDTO(s)

	if dto.ShowOnlineStatus != s.ShowOnlineStatus {
		t.Error("ShowOnlineStatus mismatch")
	}
	if dto.ShowLastSeen != s.ShowLastSeen {
		t.Error("ShowLastSeen mismatch")
	}
	if dto.AllowFriendRequests != s.AllowFriendRequests {
		t.Error("AllowFriendRequests mismatch")
	}
	if dto.ShowInSearch != s.ShowInSearch {
		t.Error("ShowInSearch mismatch")
	}
}

func TestToFriendDTO(t *testing.T) {
	now := time.Now().UTC()
	f := &entities.Friend{
		UserID:    "user-1",
		FriendID:  "user-2",
		Status:    entities.FriendStatusAccepted,
		CreatedAt: now,
		UpdatedAt: now,
	}

	dto := responses.ToFriendDTO(f)

	if dto.UserID != f.UserID {
		t.Errorf("expected UserID %s, got %s", f.UserID, dto.UserID)
	}
	if dto.FriendID != f.FriendID {
		t.Errorf("expected FriendID %s, got %s", f.FriendID, dto.FriendID)
	}
	if dto.Status != string(f.Status) {
		t.Errorf("expected Status %s, got %s", f.Status, dto.Status)
	}
	if !dto.CreatedAt.Equal(f.CreatedAt) {
		t.Error("CreatedAt mismatch")
	}
}

func TestToFriendDTOs_NilInput(t *testing.T) {
	dtos := responses.ToFriendDTOs(nil)
	if dtos == nil {
		t.Error("expected non-nil slice for nil input")
	}
	if len(dtos) != 0 {
		t.Errorf("expected empty slice, got len %d", len(dtos))
	}
}

func TestToFriendDTOs_Multiple(t *testing.T) {
	now := time.Now().UTC()
	friends := []*entities.Friend{
		{UserID: "user-1", FriendID: "user-2", Status: entities.FriendStatusAccepted, CreatedAt: now, UpdatedAt: now},
		{UserID: "user-1", FriendID: "user-3", Status: entities.FriendStatusPending, CreatedAt: now, UpdatedAt: now},
	}

	dtos := responses.ToFriendDTOs(friends)

	if len(dtos) != 2 {
		t.Fatalf("expected 2 dtos, got %d", len(dtos))
	}
	if dtos[0].FriendID != "user-2" {
		t.Errorf("expected first friend user-2, got %s", dtos[0].FriendID)
	}
	if dtos[0].Status != "accepted" {
		t.Errorf("expected first status accepted, got %s", dtos[0].Status)
	}
	if dtos[1].FriendID != "user-3" {
		t.Errorf("expected second friend user-3, got %s", dtos[1].FriendID)
	}
	if dtos[1].Status != "pending" {
		t.Errorf("expected second status pending, got %s", dtos[1].Status)
	}
}
