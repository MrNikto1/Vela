package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vela-platform/chat-service/internal/core/entities"
)

var (
	ErrFileTooLarge     = fmt.Errorf("file exceeds maximum allowed size")
	ErrMimeTypeNotAllowed = fmt.Errorf("MIME type is not allowed")
	ErrVoiceTooLong     = fmt.Errorf("voice message exceeds maximum duration")
)

// StorageConfig конфигурация хранилища.
type StorageConfig struct {
	UploadPath           string
	BaseURL              string
	MaxSize              int64
	VoiceMaxSize         int64
	VoiceMaxDurationSec  int
	AllowedTypes         map[string]bool
	VoiceAllowedTypes    map[string]bool
}

// StorageService управляет загрузкой и хранением файлов.
type StorageService struct {
	config StorageConfig
}

// NewStorageService создаёт StorageService.
func NewStorageService(config StorageConfig) *StorageService {
	if err := os.MkdirAll(config.UploadPath, 0755); err != nil {
		panic(fmt.Sprintf("failed to create upload directory: %v", err))
	}
	return &StorageService{config: config}
}

// UploadResult результат загрузки.
type UploadResult struct {
	URL       string
	FileName  string
	FileSize  int64
	MimeType  string
	FileExt   string
}

// UploadFile загружает файл из reader и возвращает результат.
func (s *StorageService) UploadFile(reader io.Reader, fileName string, fileSize int64, detectedMime string) (*UploadResult, error) {
	if fileSize > s.config.MaxSize {
		return nil, ErrFileTooLarge
	}

	mimeType := s.normalizeMime(detectedMime)
	if !s.config.AllowedTypes[mimeType] {
		return nil, fmt.Errorf("%w: %s", ErrMimeTypeNotAllowed, mimeType)
	}

	ext := s.extensionFromMime(mimeType)
	if ext == "" {
		ext = filepath.Ext(fileName)
	}

	fileID := uuid.New().String()
	savedName := fmt.Sprintf("%d_%s%s", time.Now().UnixMilli(), fileID, ext)
	savePath := filepath.Join(s.config.UploadPath, savedName)

	outFile, err := os.Create(savePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	written, err := io.Copy(outFile, reader)
	if err != nil {
		os.Remove(savePath)
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	url := fmt.Sprintf("%s/%s", strings.TrimRight(s.config.BaseURL, "/"), savedName)

	return &UploadResult{
		URL:      url,
		FileName: savedName,
		FileSize: written,
		MimeType: mimeType,
		FileExt:  ext,
	}, nil
}

// UploadVoiceMessage загружает голосовое сообщение.
func (s *StorageService) UploadVoiceMessage(reader io.Reader, fileName string, fileSize int64, detectedMime string, durationMs int) (*UploadResult, error) {
	if fileSize > s.config.VoiceMaxSize {
		return nil, ErrFileTooLarge
	}

	maxDurationMs := s.config.VoiceMaxDurationSec * 1000
	if durationMs > maxDurationMs {
		return nil, ErrVoiceTooLong
	}

	mimeType := s.normalizeMime(detectedMime)
	if !s.config.VoiceAllowedTypes[mimeType] {
		return nil, fmt.Errorf("%w: %s (voice messages only support OGG/Opus)", ErrMimeTypeNotAllowed, mimeType)
	}

	fileID := uuid.New().String()
	savedName := fmt.Sprintf("voice_%d_%s.ogg", time.Now().UnixMilli(), fileID)
	savePath := filepath.Join(s.config.UploadPath, savedName)

	outFile, err := os.Create(savePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create voice file: %w", err)
	}
	defer outFile.Close()

	written, err := io.Copy(outFile, reader)
	if err != nil {
		os.Remove(savePath)
		return nil, fmt.Errorf("failed to write voice file: %w", err)
	}

	url := fmt.Sprintf("%s/%s", strings.TrimRight(s.config.BaseURL, "/"), savedName)

	return &UploadResult{
		URL:      url,
		FileName: savedName,
		FileSize: written,
		MimeType: mimeType,
		FileExt:  ".ogg",
	}, nil
}

// DetectAttachmentType определяет тип вложения по MIME.
func DetectAttachmentType(mimeType string) entities.AttachmentType {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return entities.AttachmentTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return entities.AttachmentTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return entities.AttachmentTypeAudio
	default:
		return entities.AttachmentTypeFile
	}
}

// DetectMessageType определяет тип сообщения по MIME.
func DetectMessageType(mimeType string) entities.MessageType {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return entities.MessageTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return entities.MessageTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return entities.MessageTypeAudio
	default:
		return entities.MessageTypeFile
	}
}

// DetectAudioCodec определяет аудио-кодек по MIME.
func DetectAudioCodec(mimeType string) entities.AudioCodec {
	switch mimeType {
	case "audio/ogg", "audio/opus":
		return entities.AudioCodecOpus
	case "audio/mpeg":
		return entities.AudioCodecMP3
	case "audio/mp4", "audio/aac":
		return entities.AudioCodecAAC
	default:
		return entities.AudioCodecUnknown
	}
}

// RemoveFile удаляет файл по URL.
func (s *StorageService) RemoveFile(url string) error {
	fileName := filepath.Base(url)
	filePath := filepath.Join(s.config.UploadPath, fileName)
	return os.Remove(filePath)
}

func (s *StorageService) normalizeMime(mime string) string {
	mime = strings.ToLower(mime)
	switch {
	case mime == "audio/opus":
		return "audio/ogg"
	case mime == "audio/x-ogg" || mime == "application/ogg":
		return "audio/ogg"
	case mime == "audio/x-wav":
		return "audio/wav"
	case mime == "audio/x-mpeg" || mime == "audio/mp3":
		return "audio/mpeg"
	case mime == "image/jpg":
		return "image/jpeg"
	default:
		return mime
	}
}

func (s *StorageService) extensionFromMime(mime string) string {
	mimeExt := map[string]string{
		"image/jpeg":      ".jpg",
		"image/png":       ".png",
		"image/gif":       ".gif",
		"image/webp":      ".webp",
		"video/mp4":       ".mp4",
		"video/webm":      ".webm",
		"audio/ogg":       ".ogg",
		"audio/mpeg":      ".mp3",
		"audio/mp4":       ".m4a",
		"audio/wav":       ".wav",
		"audio/flac":      ".flac",
		"application/pdf": ".pdf",
		"text/plain":      ".txt",
		"text/csv":        ".csv",
		"application/zip": ".zip",
	}
	if ext, ok := mimeExt[mime]; ok {
		return ext
	}
	return ""
}
