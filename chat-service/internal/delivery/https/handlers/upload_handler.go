package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gabriel-vasile/mimetype"
	messageUC "github.com/vela-platform/chat-service/internal/application/usecases/message"
	"github.com/vela-platform/chat-service/internal/infrastructure/storage"
)

// UploadHandler обрабатывает загрузку файлов и голосовых сообщений.
type UploadHandler struct {
	storageService    *storage.StorageService
	sendMessageUseCase interface {
		Execute(ctx context.Context, input messageUC.SendMessageInput) (*messageUC.SendMessageResult, error)
	}
	logger interface {
		Debug(msg string, args ...interface{})
		Error(msg string, args ...interface{})
	}
}

// NewUploadHandler создаёт UploadHandler.
func NewUploadHandler(
	storageService *storage.StorageService,
	sendMessageUseCase interface {
		Execute(ctx context.Context, input messageUC.SendMessageInput) (*messageUC.SendMessageResult, error)
	},
	logger interface {
		Debug(msg string, args ...interface{})
		Error(msg string, args ...interface{})
	},
) *UploadHandler {
	return &UploadHandler{
		storageService:    storageService,
		sendMessageUseCase: sendMessageUseCase,
		logger:           logger,
	}
}

// RegisterRoutes регистрирует маршруты загрузки файлов.
func (h *UploadHandler) RegisterRoutes(g *gin.RouterGroup) {
	uploads := g.Group("/uploads")
	{
		uploads.POST("/file", h.uploadFile)
		uploads.POST("/voice", h.uploadVoice)
	}
}

// uploadFile обрабатывает загрузку произвольного файла.
func (h *UploadHandler) uploadFile(c *gin.Context) {
	userID := c.GetString("userID")
	chatID := c.PostForm("chat_id")

	if chatID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chat_id is required"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	defer file.Close()

	mimeType, err := mimetype.DetectReader(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to detect file type"})
		return
	}

	// Reset reader after MIME detection
	fileSeeker, ok := file.(io.ReadSeeker)
	if ok {
		fileSeeker.Seek(0, io.SeekStart)
	}

	result, err := h.storageService.UploadFile(file, header.Filename, header.Size, mimeType.String())
	if err != nil {
		h.logger.Error("File upload failed", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	msgType := int(storage.DetectMessageType(result.MimeType))

	input := messageUC.SendMessageInput{
		ChatID:      chatID,
		SenderID:    userID,
		MessageType: msgType,
		MediaURL:    result.URL,
		FileName:    header.Filename,
		FileSize:    result.FileSize,
		MimeType:    result.MimeType,
		ReplyToID:   c.PostForm("reply_to_id"),
	}

	sendResult, err := h.sendMessageUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		h.logger.Error("Failed to create message for uploaded file", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message_id": sendResult.MessageID,
		"url":        result.URL,
		"file_name":  header.Filename,
		"file_size":  result.FileSize,
		"mime_type":  result.MimeType,
		"sent_at":    sendResult.SentAt,
	})
}

// uploadVoice обрабатывает загрузку голосового сообщения (OGG).
func (h *UploadHandler) uploadVoice(c *gin.Context) {
	userID := c.GetString("userID")
	chatID := c.PostForm("chat_id")

	if chatID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chat_id is required"})
		return
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "voice file is required"})
		return
	}
	defer file.Close()

	mimeType, err := mimetype.DetectReader(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to detect file type"})
		return
	}

	fileSeeker, ok := file.(io.ReadSeeker)
	if ok {
		fileSeeker.Seek(0, io.SeekStart)
	}

	durationStr := c.PostForm("duration_ms")
	durationMs := 0
	if durationStr != "" {
		durationMs, _ = strconv.Atoi(durationStr)
	}

	result, err := h.storageService.UploadVoiceMessage(file, header.Filename, header.Size, mimeType.String(), durationMs)
	if err != nil {
		h.logger.Error("Voice upload failed", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := messageUC.SendMessageInput{
		ChatID:      chatID,
		SenderID:    userID,
		MessageType: 4, // MessageTypeVoice
		MediaURL:    result.URL,
		FileName:    result.FileName,
		FileSize:    result.FileSize,
		MimeType:    result.MimeType,
		DurationMs:  durationMs,
		ReplyToID:   c.PostForm("reply_to_id"),
	}

	sendResult, err := h.sendMessageUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		h.logger.Error("Failed to create message for voice", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message_id": sendResult.MessageID,
		"url":        result.URL,
		"duration_ms": durationMs,
		"mime_type":  result.MimeType,
		"sent_at":    sendResult.SentAt,
	})
}

// maxUploadSize возвращает максимальный размер для multipart формы.
func maxUploadSize(maxSize int64) string {
	if maxSize >= 1048576 {
		return fmt.Sprintf("%dMB", maxSize/1048576)
	}
	return fmt.Sprintf("%dKB", maxSize/1024)
}

func isAllowedExtension(ext string, allowedExts map[string]bool) bool {
	return allowedExts[strings.ToLower(ext)]
}

func sanitizeFileName(name string) string {
	return filepath.Base(name)
}
