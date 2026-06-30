package repositories

import "time"

// MessageRepository определяет интерфейс для работы с хранилищем сообщений.
type MessageRepository interface {
	// Save сохраняет сообщение.
	Save(messageID, chatID, senderID string, messageType int, content, plainHash, mediaURL, fileName, mimeType string, fileSize, durationMs int64, replyToID string, createdAt time.Time) error
	// GetByID возвращает сообщение по ID.
	GetByID(messageID string) (*MessageRow, error)
	// GetByChatID возвращает сообщения чата с пагинацией.
	GetByChatID(chatID string, limit, offset int) ([]MessageRow, error)
	// Edit обновляет содержимое сообщения.
	Edit(messageID, content, plainHash string) error
	// Delete помечает сообщение как удалённое.
	Delete(messageID string) error
	// GetLastN возвращает последние N сообщений чата.
	GetLastN(chatID string, n int) ([]MessageRow, error)
}

// MessageRow — проекция сообщения из БД.
type MessageRow struct {
	ID          string
	ChatID      string
	SenderID    string
	MessageType int
	Content     string // E2E-зашифрованный контент
	PlainHash   string // хеш открытого текста
	MediaURL    string
	FileName    string
	FileSize    int64
	MimeType    string
	DurationMs  int64
	ReplyToID   string
	IsEdited    bool
	IsDeleted   bool
	CreatedAt   int64
	EditedAt    *int64
	DeletedAt   *int64
}