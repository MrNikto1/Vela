package tests

import (
	"testing"

	domainErrors "github.com/vela-platform/user-profile-service/internal/domain/errors"
)

func TestProfileNotFoundError(t *testing.T) {
	err := domainErrors.ErrProfileNotFound
	if err.Error() != "Profile not found" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_001" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestUsernameTakenError(t *testing.T) {
	err := domainErrors.ErrUsernameTaken
	if err.Error() != "Username already taken" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_002" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestInvalidUsernameError(t *testing.T) {
	err := domainErrors.ErrInvalidUsername
	if err.Error() != "Invalid username format" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_003" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestPrivacySettingsNotFoundError(t *testing.T) {
	err := domainErrors.ErrPrivacySettingsNotFound
	if err.Error() != "Privacy settings not found" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_004" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestFriendNotFoundError(t *testing.T) {
	err := domainErrors.ErrFriendNotFound
	if err.Error() != "Friend not found" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_005" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestFriendRequestExistsError(t *testing.T) {
	err := domainErrors.ErrFriendRequestExists
	if err.Error() != "Friend request already exists" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_006" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestCannotFriendSelfError(t *testing.T) {
	err := domainErrors.ErrCannotFriendSelf
	if err.Error() != "Cannot add yourself as friend" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_007" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestFriendBlockedError(t *testing.T) {
	err := domainErrors.ErrFriendBlocked
	if err.Error() != "Friend is blocked" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_008" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestForbiddenError(t *testing.T) {
	err := domainErrors.ErrForbidden
	if err.Error() != "Access denied" {
		t.Errorf("unexpected message: %s", err.Error())
	}
	if err.Code() != "PROFILE_403" {
		t.Errorf("unexpected code: %s", err.Code())
	}
}

func TestAllErrorCodesAreUnique(t *testing.T) {
	all := []domainErrors.DomainError{
		domainErrors.ErrProfileNotFound,
		domainErrors.ErrUsernameTaken,
		domainErrors.ErrInvalidUsername,
		domainErrors.ErrPrivacySettingsNotFound,
		domainErrors.ErrFriendNotFound,
		domainErrors.ErrFriendRequestExists,
		domainErrors.ErrCannotFriendSelf,
		domainErrors.ErrFriendBlocked,
		domainErrors.ErrForbidden,
	}

	codes := make(map[string]bool)
	for _, e := range all {
		code := e.Code()
		if codes[code] {
			t.Errorf("duplicate error code: %s", code)
		}
		codes[code] = true
	}
}
