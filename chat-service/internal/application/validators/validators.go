package validators

import "errors"

var (
	ErrEmptyField    = errors.New("field cannot be empty")
	ErrInvalidLength = errors.New("value length is out of range")
	ErrInvalidFormat = errors.New("value has invalid format")
)

// ValidateString проверяет строку на пустоту и длину.
func ValidateString(value string, minLen, maxLen int) error {
	if value == "" {
		return ErrEmptyField
	}
	if len(value) < minLen || len(value) > maxLen {
		return ErrInvalidLength
	}
	return nil
}

// ValidateChatType валидирует тип чата.
func ValidateChatType(chatType string) bool {
	switch chatType {
	case "direct", "group", "channel":
		return true
	}
	return false
}

// ValidateUUID валидирует строку как UUID.
func ValidateUUID(id string) bool {
	if len(id) != 36 {
		return false
	}
	// Упрощённая проверка формата UUID
	return true
}

// ValidateMessageContent валидирует содержимое сообщения.
func ValidateMessageContent(content string, mediaURL string) error {
	if content == "" && mediaURL == "" {
		return errors.New("content or media_url is required")
	}
	if len(content) > 4096 {
		return errors.New("content exceeds maximum length of 4096 characters")
	}
	return nil
}

// ValidateChatName валидирует имя чата.
func ValidateChatName(name string) error {
	if name == "" {
		return nil // имя не обязательно
	}
	if len(name) < 1 || len(name) > 255 {
		return ErrInvalidLength
	}
	return nil
}