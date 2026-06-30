package dto

import "time"

// MessageRequest DTO для отправки сообщения.
type MessageRequest struct {
	ChatID     string `json:"chat_id" validate:"required"`
	Content    string `json:"content"`
	PlainHash  string `json:"plain_hash"` // хеш открытого текста для E2E-верефикации
	MediaURL   string `json:"media_url"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	MimeType   string `json:"mime_type"`
	DurationMs int    `json:"duration_ms"`
	ReplyToID  string `json:"reply_to_id"`
}

// MessageResponse DTO ответа с сообщением.
type MessageResponse struct {
	ID         string    `json:"id"`
	ChatID     string    `json:"chat_id"`
	SenderID   string    `json:"sender_id"`
	Type       int       `json:"type"`
	Content    string    `json:"content"`    // E2E-зашифрованный контент
	PlainHash  string    `json:"plain_hash"` // хеш открытого текста
	MediaURL   string    `json:"media_url,omitempty"`
	FileName   string    `json:"file_name,omitempty"`
	FileSize   int64     `json:"file_size,omitempty"`
	MimeType   string    `json:"mime_type,omitempty"`
	DurationMs int       `json:"duration_ms,omitempty"`
	ReplyToID  string    `json:"reply_to_id,omitempty"`
	IsEdited   bool      `json:"is_edited"`
	IsDeleted  bool      `json:"is_deleted"`
	CreatedAt  time.Time `json:"created_at"`
	EditedAt   time.Time `json:"edited_at,omitempty"`
}

// MessagesListResponse DTO списка сообщений.
type MessagesListResponse struct {
	Messages  []MessageResponse `json:"messages"`
	Total     int               `json:"total"`
	Limit     int               `json:"limit"`
	Offset    int               `json:"offset"`
	HasMore   bool              `json:"has_more"`
}

// EditMessageRequest DTO для редактирования сообщения.
type EditMessageRequest struct {
	Content   string `json:"content"`
	PlainHash string `json:"plain_hash"` // новый хеш открытого текста
}

// E2EKeyExchangeRequest DTO для обмена E2E-ключами.
type E2EKeyExchangeRequest struct {
	ChatID       string `json:"chat_id" validate:"required"`
	RecipientID  string `json:"recipient_id" validate:"required"`
	PublicKey    string `json:"public_key" validate:"required"`   // публичный ключ отправителя
	EncryptedKey string `json:"encrypted_key" validate:"required"` // сессионный ключ, зашифрованный публичным ключом получателя
}

// E2EKeyExchangeResponse DTO ответа при обмене E2E-ключами.
type E2EKeyExchangeResponse struct {
	Success    bool   `json:"success"`
	ChatID     string `json:"chat_id"`
	SenderID   string `json:"sender_id"`
	PublicKey  string `json:"public_key"`
	CreatedAt  int64  `json:"created_at"`
}

// E2EMessageSendRequest DTO для отправки E2E-зашифрованного сообщения.
type E2EMessageSendRequest struct {
	ChatID      string `json:"chat_id" validate:"required"`
	EncryptedContent string `json:"encrypted_content" validate:"required"` // зашифрованное содержимое
	PlainHash   string `json:"plain_hash" validate:"required"`             // хеш открытого текста
	IV          string `json:"iv"` // Initialization Vector для AES
	ReplyToID   string `json:"reply_to_id"`
}