package entities

import (
	"github.com/google/uuid"
	"time"
)

// AttachmentType определяет тип вложения.
type AttachmentType int

const (
	AttachmentTypeFile  AttachmentType = iota // Обычный файл
	AttachmentTypeImage                       // Изображение
	AttachmentTypeVideo                       // Видео
	AttachmentTypeAudio                       // Аудиофайл
	AttachmentTypeVoice                       // Голосовое сообщение
)

// AudioCodec определяет аудио-кодек.
type AudioCodec int

const (
	AudioCodecUnknown AudioCodec = iota
	AudioCodecOpus               // Opus (OGG, WebM)
	AudioCodecAAC                // AAC (M4A)
	AudioCodecMP3                // MP3
)

// Attachment представляет вложение к сообщению.
type Attachment struct {
	id             string
	messageID      string
	fileName       string
	fileSize       int64
	mimeType       string
	attachmentType AttachmentType
	url            string
	width          int
	height         int
	durationMs     int      // длительность в мс (для аудио/видео)
	audioCodec     AudioCodec
	createdAt      time.Time
}

// NewAttachment создаёт новое вложение.
func NewAttachment(params AttachmentParams) (*Attachment, error) {
	if params.MessageID == "" {
		return nil, ErrEmptyMessageID
	}
	if params.URL == "" {
		return nil, ErrEmptyAttachmentURL
	}
	if params.FileName == "" {
		return nil, ErrEmptyAttachmentFileName
	}

	return &Attachment{
		id:             uuid.New().String(),
		messageID:      params.MessageID,
		fileName:       params.FileName,
		fileSize:       params.FileSize,
		mimeType:       params.MimeType,
		attachmentType: params.AttachmentType,
		url:            params.URL,
		width:          params.Width,
		height:         params.Height,
		durationMs:     params.DurationMs,
		audioCodec:     params.AudioCodec,
		createdAt:      time.Now().UTC(),
	}, nil
}

// GetID возвращает ID вложения.
func (a *Attachment) GetID() string { return a.id }

// GetMessageID возвращает ID сообщения.
func (a *Attachment) GetMessageID() string { return a.messageID }

// GetFileName возвращает имя файла.
func (a *Attachment) GetFileName() string { return a.fileName }

// GetURL возвращает URL вложения.
func (a *Attachment) GetURL() string { return a.url }

// GetMimeType возвращает MIME-тип.
func (a *Attachment) GetMimeType() string { return a.mimeType }

// GetFileSize возвращает размер файла.
func (a *Attachment) GetFileSize() int64 { return a.fileSize }

// GetAttachmentType возвращает тип вложения.
func (a *Attachment) GetAttachmentType() AttachmentType { return a.attachmentType }

// GetWidth возвращает ширину (для изображений/видео).
func (a *Attachment) GetWidth() int { return a.width }

// GetHeight возвращает высоту (для изображений/видео).
func (a *Attachment) GetHeight() int { return a.height }

// GetDurationMs возвращает длительность в миллисекундах.
func (a *Attachment) GetDurationMs() int { return a.durationMs }

// GetAudioCodec возвращает аудио-кодек.
func (a *Attachment) GetAudioCodec() AudioCodec { return a.audioCodec }

// IsVoiceMessage возвращает true, если это голосовое сообщение.
func (a *Attachment) IsVoiceMessage() bool { return a.attachmentType == AttachmentTypeVoice }

// --- Params & Errors ---

type AttachmentParams struct {
	MessageID      string
	FileName       string
	FileSize       int64
	MimeType       string
	AttachmentType AttachmentType
	URL            string
	Width          int
	Height         int
	DurationMs     int
	AudioCodec     AudioCodec
}

var (
	ErrEmptyMessageID          = entitiesError("message ID cannot be empty")
	ErrEmptyAttachmentURL      = entitiesError("attachment URL cannot be empty")
	ErrEmptyAttachmentFileName = entitiesError("attachment file name cannot be empty")
)