package valueobjects

import (
	"errors"
	"fmt"
	"regexp"
)

var (
	ErrInvalidMessageID  = errors.New("invalid message ID format")
	ErrEmptyMessageID    = errors.New("message ID cannot be empty")
	messageIDRegex       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
)

// MessageID — Value Object для идентификатора сообщения.
type MessageID struct {
	value string
}

// NewMessageID создаёт и валидирует MessageID.
func NewMessageID(value string) (MessageID, error) {
	if value == "" {
		return MessageID{}, ErrEmptyMessageID
	}
	if !messageIDRegex.MatchString(value) {
		return MessageID{}, fmt.Errorf("%w: %s", ErrInvalidMessageID, value)
	}
	return MessageID{value: value}, nil
}

// String возвращает строковое представление MessageID.
func (m MessageID) String() string {
	return m.value
}

// Equals сравнивает два MessageID.
func (m MessageID) Equals(other MessageID) bool {
	return m.value == other.value
}