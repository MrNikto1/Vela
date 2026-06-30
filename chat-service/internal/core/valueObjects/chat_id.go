package valueobjects

import (
	"errors"
	"fmt"
	"regexp"
)

var (
	ErrInvalidChatID  = errors.New("invalid chat ID format")
	ErrEmptyChatID    = errors.New("chat ID cannot be empty")
	chatIDRegex       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
)

// ChatID — Value Object для идентификатора чата.
type ChatID struct {
	value string
}

// NewChatID создаёт и валидирует ChatID.
func NewChatID(value string) (ChatID, error) {
	if value == "" {
		return ChatID{}, ErrEmptyChatID
	}
	if !chatIDRegex.MatchString(value) {
		return ChatID{}, fmt.Errorf("%w: %s", ErrInvalidChatID, value)
	}
	return ChatID{value: value}, nil
}

// String возвращает строковое представление ChatID.
func (c ChatID) String() string {
	return c.value
}

// Equals сравнивает два ChatID.
func (c ChatID) Equals(other ChatID) bool {
	return c.value == other.value
}