package entities

import (
	"time"

	"github.com/google/uuid"
)

// MessageType определяет тип сообщения.
type MessageType int

const (
	MessageTypeText  MessageType = iota // Текстовое сообщение
	MessageTypeFile                     // Файл
	MessageTypeImage                    // Изображение
	MessageTypeVideo                    // Видео
	MessageTypeVoice                    // Голосовое сообщение
	MessageTypeAudio                    // Аудиофайл
)

// Message представляет сущность сообщения в чате.
type Message struct {
	id          string
	chatID      string
	senderID    string
	messageType MessageType
	content     string // зашифрованный контент (E2E)
	plainHash   string // хеш открытого текста для верификации доставки
	mediaURL    string
	fileName    string
	fileSize    int64
	mimeType    string
	durationMs  int    // длительность в мс (для голосовых/аудио)
	replyToID   string
	isEdited    bool
	isDeleted   bool
	createdAt   time.Time
	editedAt    *time.Time
	deletedAt   *time.Time
}

// NewMessage создаёт новое сообщение.
func NewMessage(params MessageParams) (*Message, error) {
	if params.ChatID == "" {
		return nil, ErrEmptyChatID
	}
	if params.SenderID == "" {
		return nil, ErrEmptySenderID
	}
	if params.Content == "" && params.MediaURL == "" && params.MessageType == MessageTypeText {
		return nil, ErrEmptyMessageContent
	}

	msgType := params.MessageType
	if msgType == MessageTypeText && params.MediaURL != "" {
		msgType = MessageTypeFile
	}

	return &Message{
		id:          uuid.New().String(),
		chatID:      params.ChatID,
		senderID:    params.SenderID,
		messageType: msgType,
		content:     params.Content,
		plainHash:   params.PlainHash,
		mediaURL:    params.MediaURL,
		fileName:    params.FileName,
		fileSize:    params.FileSize,
		mimeType:    params.MimeType,
		durationMs:  params.DurationMs,
		replyToID:   params.ReplyToID,
		isEdited:    false,
		isDeleted:   false,
		createdAt:   time.Now().UTC(),
	}, nil
}

// Edit редактирует содержимое сообщения.
func (m *Message) Edit(content, plainHash string) {
	m.content = content
	m.plainHash = plainHash
	m.isEdited = true
	now := time.Now().UTC()
	m.editedAt = &now
}

// Delete помечает сообщение как удалённое.
func (m *Message) Delete() {
	m.isDeleted = true
	now := time.Now().UTC()
	m.deletedAt = &now
}

// GetID возвращает ID сообщения.
func (m *Message) GetID() string { return m.id }

// GetChatID возвращает ID чата.
func (m *Message) GetChatID() string { return m.chatID }

// GetSenderID возвращает ID отправителя.
func (m *Message) GetSenderID() string { return m.senderID }

// GetMessageType возвращает тип сообщения.
func (m *Message) GetMessageType() MessageType { return m.messageType }

// GetContent возвращает содержимое (E2E-зашифрованное).
func (m *Message) GetContent() string { return m.content }

// GetPlainHash возвращает хеш открытого текста.
func (m *Message) GetPlainHash() string { return m.plainHash }

// GetMediaURL возвращает URL медиа-вложения.
func (m *Message) GetMediaURL() string { return m.mediaURL }

// GetFileName возвращает имя файла.
func (m *Message) GetFileName() string { return m.fileName }

// GetFileSize возвращает размер файла.
func (m *Message) GetFileSize() int64 { return m.fileSize }

// GetMimeType возвращает MIME-тип.
func (m *Message) GetMimeType() string { return m.mimeType }

// GetDurationMs возвращает длительность в мс.
func (m *Message) GetDurationMs() int { return m.durationMs }

// GetReplyToID возвращает ID сообщения-ответа.
func (m *Message) GetReplyToID() string { return m.replyToID }

// IsEdited возвращает флаг редактирования.
func (m *Message) IsEdited() bool { return m.isEdited }

// IsDeleted возвращает флаг удаления.
func (m *Message) IsDeleted() bool { return m.isDeleted }

// GetCreatedAt возвращает время создания.
func (m *Message) GetCreatedAt() time.Time { return m.createdAt }

// GetEditedAt возвращает время редактирования.
func (m *Message) GetEditedAt() *time.Time { return m.editedAt }

// GetDeletedAt возвращает время удаления.
func (m *Message) GetDeletedAt() *time.Time { return m.deletedAt }

// SetID устанавливает ID сообщения.
func (m *Message) SetID(id string) { m.id = id }

// SetChatID устанавливает ID чата.
func (m *Message) SetChatID(chatID string) { m.chatID = chatID }

// SetSenderID устанавливает ID отправителя.
func (m *Message) SetSenderID(senderID string) { m.senderID = senderID }

// SetMessageType устанавливает тип сообщения.
func (m *Message) SetMessageType(t MessageType) { m.messageType = t }

// SetContent устанавливает содержимое.
func (m *Message) SetContent(content string) { m.content = content }

// SetPlainHash устанавливает хеш.
func (m *Message) SetPlainHash(hash string) { m.plainHash = hash }

// SetMediaURL устанавливает URL медиа.
func (m *Message) SetMediaURL(url string) { m.mediaURL = url }

// SetFileName устанавливает имя файла.
func (m *Message) SetFileName(name string) { m.fileName = name }

// SetFileSize устанавливает размер файла.
func (m *Message) SetFileSize(size int64) { m.fileSize = size }

// SetMimeType устанавливает MIME-тип.
func (m *Message) SetMimeType(mime string) { m.mimeType = mime }

// SetDurationMs устанавливает длительность.
func (m *Message) SetDurationMs(ms int) { m.durationMs = ms }

// SetReplyToID устанавливает ID ответа.
func (m *Message) SetReplyToID(replyToID string) { m.replyToID = replyToID }

// SetIsEdited устанавливает флаг редактирования.
func (m *Message) SetIsEdited(v bool) { m.isEdited = v }

// SetIsDeleted устанавливает флаг удаления.
func (m *Message) SetIsDeleted(v bool) { m.isDeleted = v }

// SetCreatedAt устанавливает время создания.
func (m *Message) SetCreatedAt(t time.Time) { m.createdAt = t }

// SetEditedAt устанавливает время редактирования.
func (m *Message) SetEditedAt(t *time.Time) { m.editedAt = t }

// SetDeletedAt устанавливает время удаления.
func (m *Message) SetDeletedAt(t *time.Time) { m.deletedAt = t }

// --- Params & Errors ---

type MessageParams struct {
	ChatID      string
	SenderID    string
	MessageType MessageType
	Content     string // E2E-зашифрованный контент
	PlainHash   string // хеш открытого текста
	MediaURL    string
	FileName    string
	FileSize    int64
	MimeType    string
	DurationMs  int
	ReplyToID   string
}

var (
	ErrEmptyChatID       = entitiesError("chat ID cannot be empty")
	ErrEmptySenderID     = entitiesError("sender ID cannot be empty")
	ErrEmptyMessageContent = entitiesError("message content or media URL cannot be empty")
)