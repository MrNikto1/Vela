package valueobjects

import (
	"errors"
	"fmt"
	"regexp"
)

var (
	ErrInvalidUserID  = errors.New("invalid user ID format")
	ErrEmptyUserID    = errors.New("user ID cannot be empty")
	userIDRegex       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
)

// UserID — Value Object для идентификатора пользователя.
type UserID struct {
	value string
}

// NewUserID создаёт и валидирует UserID.
func NewUserID(value string) (UserID, error) {
	if value == "" {
		return UserID{}, ErrEmptyUserID
	}
	if !userIDRegex.MatchString(value) {
		return UserID{}, fmt.Errorf("%w: %s", ErrInvalidUserID, value)
	}
	return UserID{value: value}, nil
}

// String возвращает строковое представление UserID.
func (u UserID) String() string {
	return u.value
}

// Equals сравнивает два UserID.
func (u UserID) Equals(other UserID) bool {
	return u.value == other.value
}