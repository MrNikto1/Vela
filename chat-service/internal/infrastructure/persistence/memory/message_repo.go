package memory

import (
	"sync"
	"time"

	"github.com/vela-platform/chat-service/internal/core/errors"
	"github.com/vela-platform/chat-service/internal/core/interfaces/repositories"
)

type MessageRepository struct {
	mu   sync.RWMutex
	msgs map[string]*repositories.MessageRow
}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{
		msgs: make(map[string]*repositories.MessageRow),
	}
}

func (r *MessageRepository) Save(messageID, chatID, senderID string, messageType int, content, plainHash, mediaURL, fileName, mimeType string, fileSize, durationMs int64, replyToID string, createdAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := createdAt.UnixMilli()
	r.msgs[messageID] = &repositories.MessageRow{
		ID:          messageID,
		ChatID:      chatID,
		SenderID:    senderID,
		MessageType: messageType,
		Content:     content,
		PlainHash:   plainHash,
		MediaURL:    mediaURL,
		FileName:    fileName,
		FileSize:    fileSize,
		MimeType:    mimeType,
		DurationMs:  durationMs,
		ReplyToID:   replyToID,
		CreatedAt:   ts,
	}
	return nil
}

func (r *MessageRepository) GetByID(messageID string) (*repositories.MessageRow, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	msg, ok := r.msgs[messageID]
	if !ok {
		return nil, errors.New("NOT_FOUND", "message not found")
	}
	return msg, nil
}

func (r *MessageRepository) GetByChatID(chatID string, limit, offset int) ([]repositories.MessageRow, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []repositories.MessageRow
	for _, m := range r.msgs {
		if m.ChatID == chatID {
			result = append(result, *m)
		}
	}
	return result, nil
}

func (r *MessageRepository) Edit(messageID, content, plainHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	msg, ok := r.msgs[messageID]
	if !ok {
		return errors.New("NOT_FOUND", "message not found")
	}
	msg.Content = content
	msg.PlainHash = plainHash
	msg.IsEdited = true
	ts := time.Now().UnixMilli()
	msg.EditedAt = &ts
	return nil
}

func (r *MessageRepository) Delete(messageID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	msg, ok := r.msgs[messageID]
	if !ok {
		return errors.New("NOT_FOUND", "message not found")
	}
	msg.IsDeleted = true
	ts := time.Now().UnixMilli()
	msg.DeletedAt = &ts
	return nil
}

func (r *MessageRepository) GetLastN(chatID string, n int) ([]repositories.MessageRow, error) {
	return r.GetByChatID(chatID, n, 0)
}
