package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	messageUC "github.com/vela-platform/chat-service/internal/application/usecases/message"
)

type WSMessage struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

type WSEventHandler struct {
	hub             *Hub
	messageUseCase  interface {
		Execute(ctx context.Context, input messageUC.SendMessageInput) (*messageUC.SendMessageResult, error)
	}
	historyUseCase  interface {
		Execute(ctx context.Context, input messageUC.GetHistoryInput) (*messageUC.GetHistoryResult, error)
	}
	presenceUseCase interface {
		Execute(ctx context.Context, userID, sessionID string) error
	}
	typingUseCase interface {
		Execute(ctx context.Context, userID, chatID string, isTyping bool) error
	}
	authClient interface {
		VerifyToken(ctx context.Context, token string) (string, error)
	}
	callRepo CallRepository
	logger   *slog.Logger
}

func NewWSEventHandler(
	hub *Hub,
	logger *slog.Logger,
	_ interface{},
) *WSEventHandler {
	return &WSEventHandler{
		hub:    hub,
		logger: logger,
	}
}

const (
	WSEventAuth         = "auth"
	WSEventMessageSend  = "message.send"
	WSEventMessageEdit  = "message.edit"
	WSEventMessageDelete = "message.delete"
	WSEventVoiceSend    = "voice.send"
	WSEventFileSend     = "file.send"
	WSEventTyping       = "typing"
	WSEventJoinChat     = "chat.join"
	WSEventLeaveChat    = "chat.leave"
	WSEventChatHistory  = "chat.history"
	WSEventError        = "error"
	WSEventAck          = "ack"
)

type WSAuthPayload struct {
	Token string `json:"token"`
}

type WSMessagePayload struct {
	ChatID     string `json:"chat_id"`
	Content    string `json:"content"`
	PlainHash  string `json:"plain_hash"`
	MediaURL   string `json:"media_url"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	MimeType   string `json:"mime_type"`
	DurationMs int    `json:"duration_ms"`
	ReplyToID  string `json:"reply_to_id"`
}

type WSVoiceMessagePayload struct {
	ChatID     string `json:"chat_id"`
	MediaURL   string `json:"media_url"`
	FileSize   int64  `json:"file_size"`
	MimeType   string `json:"mime_type"`
	DurationMs int    `json:"duration_ms"`
	ReplyToID  string `json:"reply_to_id"`
}

type WSResponse struct {
	Event   string      `json:"event"`
	Payload interface{} `json:"payload,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *WSEventHandler) HandleMessage(client *Client, rawMessage []byte) {
	var msg WSMessage
	if err := json.Unmarshal(rawMessage, &msg); err != nil {
		h.sendError(client, "INVALID_MESSAGE_FORMAT", "failed to parse message")
		return
	}

	h.logger.Info("WebSocket message received",
		"event", msg.Event,
		"client_id", client.GetID(),
		"user_id", client.GetUserID(),
	)

	switch msg.Event {
	case WSEventAuth:
		h.handleAuth(client, msg.Payload)
	case WSEventMessageSend:
		h.handleMessageSend(client, msg.Payload)
	case WSEventVoiceSend:
		h.handleVoiceSend(client, msg.Payload)
	case WSEventFileSend:
		h.handleFileSend(client, msg.Payload)
	case WSEventTyping:
		h.handleTyping(client, msg.Payload)
	case WSEventJoinChat:
		h.handleJoinChat(client, msg.Payload)
	case WSEventLeaveChat:
		h.handleLeaveChat(client, msg.Payload)
	case WSEventChatHistory:
		h.handleChatHistory(client, msg.Payload)
	case WSEventCallStart:
		h.handleCallStart(client, msg.Payload)
	case WSEventCallOffer:
		h.handleCallOffer(client, msg.Payload)
	case WSEventCallAnswer:
		h.handleCallAnswer(client, msg.Payload)
	case WSEventCallICECandidate:
		h.handleCallICECandidate(client, msg.Payload)
	case WSEventCallHangup:
		h.handleCallHangup(client, msg.Payload)
	default:
		h.sendError(client, "UNKNOWN_EVENT", "unknown event type: "+msg.Event)
	}
}

func (h *WSEventHandler) handleAuth(client *Client, payload json.RawMessage) {
	var auth WSAuthPayload
	if err := json.Unmarshal(payload, &auth); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse auth payload")
		return
	}

	if h.authClient == nil {
		h.sendError(client, "AUTH_NOT_CONFIGURED", "auth client is not configured")
		return
	}

	userID, err := h.authClient.VerifyToken(context.Background(), auth.Token)
	if err != nil {
		h.sendError(client, "AUTH_FAILED", "invalid token")
		return
	}

	client.userID = userID

	if h.presenceUseCase != nil {
		_ = h.presenceUseCase.Execute(context.Background(), userID, client.id)
	}

	h.sendAck(client, WSEventAuth, map[string]string{"user_id": userID})
}

func (h *WSEventHandler) handleMessageSend(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var msg WSMessagePayload
	if err := json.Unmarshal(payload, &msg); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse message payload")
		return
	}

	if msg.ChatID == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id is required")
		return
	}

	if h.messageUseCase == nil {
		h.sendError(client, "USE_CASE_NOT_CONFIGURED", "message use case is not configured")
		return
	}

	input := messageUC.SendMessageInput{
		ChatID:      msg.ChatID,
		SenderID:    client.GetUserID(),
		Content:     msg.Content,
		PlainHash:   msg.PlainHash,
		MediaURL:    msg.MediaURL,
		FileName:    msg.FileName,
		FileSize:    msg.FileSize,
		MimeType:    msg.MimeType,
		DurationMs:  msg.DurationMs,
		ReplyToID:   msg.ReplyToID,
	}

	result, err := h.messageUseCase.Execute(context.Background(), input)
	if err != nil {
		h.logger.Error("Failed to send message", "error", err)
		h.sendError(client, "SEND_FAILED", err.Error())
		return
	}

	h.sendAck(client, WSEventMessageSend, map[string]interface{}{
		"message_id": result.MessageID,
		"sent_at":    result.SentAt,
	})

	clients := h.hub.GetChatClients(msg.ChatID)
	broadcast := WSResponse{
		Event: "message.new",
		Payload: map[string]interface{}{
			"message_id":  result.MessageID,
			"chat_id":     msg.ChatID,
			"sender_id":   client.GetUserID(),
			"type":        0,
			"content":     msg.Content,
			"plain_hash":  msg.PlainHash,
			"media_url":   msg.MediaURL,
			"file_name":   msg.FileName,
			"file_size":   msg.FileSize,
			"mime_type":   msg.MimeType,
			"duration_ms": msg.DurationMs,
			"reply_to_id": msg.ReplyToID,
			"sent_at":     result.SentAt,
		},
	}
	data, _ := json.Marshal(broadcast)
	for _, c := range clients {
		if c.GetUserID() == client.GetUserID() {
			continue
		}
		_ = c.Send(data)
	}
}

func (h *WSEventHandler) handleVoiceSend(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var msg WSVoiceMessagePayload
	if err := json.Unmarshal(payload, &msg); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse voice message payload")
		return
	}

	if msg.ChatID == "" || msg.MediaURL == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id and media_url are required")
		return
	}

	if h.messageUseCase == nil {
		h.sendError(client, "USE_CASE_NOT_CONFIGURED", "message use case is not configured")
		return
	}

	input := messageUC.SendMessageInput{
		ChatID:      msg.ChatID,
		SenderID:    client.GetUserID(),
		MessageType: 4,
		MediaURL:    msg.MediaURL,
		FileSize:    msg.FileSize,
		MimeType:    msg.MimeType,
		DurationMs:  msg.DurationMs,
		ReplyToID:   msg.ReplyToID,
	}

	result, err := h.messageUseCase.Execute(context.Background(), input)
	if err != nil {
		h.logger.Error("Failed to send voice message", "error", err)
		h.sendError(client, "SEND_FAILED", err.Error())
		return
	}

	h.sendAck(client, WSEventVoiceSend, map[string]interface{}{
		"message_id": result.MessageID,
		"sent_at":    result.SentAt,
	})

	clients := h.hub.GetChatClients(msg.ChatID)
	broadcast := WSResponse{
		Event: "message.new",
		Payload: map[string]interface{}{
			"message_id":  result.MessageID,
			"chat_id":     msg.ChatID,
			"sender_id":   client.GetUserID(),
			"type":        4,
			"media_url":   msg.MediaURL,
			"file_size":   msg.FileSize,
			"mime_type":   msg.MimeType,
			"duration_ms": msg.DurationMs,
			"reply_to_id": msg.ReplyToID,
			"sent_at":     result.SentAt,
		},
	}
	data, _ := json.Marshal(broadcast)
	for _, c := range clients {
		if c.GetUserID() == client.GetUserID() {
			continue
		}
		_ = c.Send(data)
	}
}

func (h *WSEventHandler) handleFileSend(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var msg WSMessagePayload
	if err := json.Unmarshal(payload, &msg); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse file message payload")
		return
	}

	if msg.ChatID == "" || msg.MediaURL == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id and media_url are required")
		return
	}

	if h.messageUseCase == nil {
		h.sendError(client, "USE_CASE_NOT_CONFIGURED", "message use case is not configured")
		return
	}

	input := messageUC.SendMessageInput{
		ChatID:      msg.ChatID,
		SenderID:    client.GetUserID(),
		MessageType: 1,
		Content:     msg.Content,
		PlainHash:   msg.PlainHash,
		MediaURL:    msg.MediaURL,
		FileName:    msg.FileName,
		FileSize:    msg.FileSize,
		MimeType:    msg.MimeType,
		DurationMs:  msg.DurationMs,
		ReplyToID:   msg.ReplyToID,
	}

	result, err := h.messageUseCase.Execute(context.Background(), input)
	if err != nil {
		h.logger.Error("Failed to send file", "error", err)
		h.sendError(client, "SEND_FAILED", err.Error())
		return
	}

	h.sendAck(client, WSEventFileSend, map[string]interface{}{
		"message_id": result.MessageID,
		"sent_at":    result.SentAt,
	})

	clients := h.hub.GetChatClients(msg.ChatID)
	broadcast := WSResponse{
		Event: "message.new",
		Payload: map[string]interface{}{
			"message_id":  result.MessageID,
			"chat_id":     msg.ChatID,
			"sender_id":   client.GetUserID(),
			"type":        1,
			"media_url":   msg.MediaURL,
			"file_name":   msg.FileName,
			"file_size":   msg.FileSize,
			"mime_type":   msg.MimeType,
			"reply_to_id": msg.ReplyToID,
			"sent_at":     result.SentAt,
		},
	}
	data, _ := json.Marshal(broadcast)
	for _, c := range clients {
		if c.GetUserID() == client.GetUserID() {
			continue
		}
		_ = c.Send(data)
	}
}

func (h *WSEventHandler) handleTyping(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var typing struct {
		ChatID   string `json:"chat_id"`
		IsTyping bool   `json:"is_typing"`
	}
	if err := json.Unmarshal(payload, &typing); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse typing payload")
		return
	}

	if h.typingUseCase != nil {
		_ = h.typingUseCase.Execute(context.Background(), client.GetUserID(), typing.ChatID, typing.IsTyping)
	}
}

func (h *WSEventHandler) handleJoinChat(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var join struct {
		ChatID string `json:"chat_id"`
	}
	if err := json.Unmarshal(payload, &join); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse join payload")
		return
	}

	h.hub.JoinChat(client, join.ChatID)
	h.sendAck(client, WSEventJoinChat, map[string]string{"chat_id": join.ChatID})
}

func (h *WSEventHandler) handleLeaveChat(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var leave struct {
		ChatID string `json:"chat_id"`
	}
	if err := json.Unmarshal(payload, &leave); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse leave payload")
		return
	}

	h.hub.LeaveChat(client, leave.ChatID)
	h.sendAck(client, WSEventLeaveChat, map[string]string{"chat_id": leave.ChatID})
}

func (h *WSEventHandler) handleChatHistory(client *Client, payload json.RawMessage) {
	if client.GetUserID() == "" {
		h.sendError(client, "UNAUTHORIZED", "authentication required")
		return
	}

	var req struct {
		ChatID string `json:"chat_id"`
		Limit  int    `json:"limit"`
		Offset int    `json:"offset"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		h.sendError(client, "INVALID_PAYLOAD", "failed to parse history payload")
		return
	}

	if req.ChatID == "" {
		h.sendError(client, "VALIDATION_ERROR", "chat_id is required")
		return
	}
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	if h.historyUseCase == nil {
		h.sendError(client, "USE_CASE_NOT_CONFIGURED", "history use case is not configured")
		return
	}

	result, err := h.historyUseCase.Execute(context.Background(), messageUC.GetHistoryInput{
		ChatID: req.ChatID,
		Limit:  req.Limit,
		Offset: req.Offset,
	})
	if err != nil {
		h.logger.Error("Failed to fetch history", "error", err)
		h.sendError(client, "HISTORY_FETCH_FAILED", err.Error())
		return
	}

	type msgDTO struct {
		ID         string `json:"id"`
		ChatID     string `json:"chat_id"`
		SenderID   string `json:"sender_id"`
		Type       int    `json:"type"`
		Content    string `json:"content"`
		PlainHash  string `json:"plain_hash"`
		MediaURL   string `json:"media_url,omitempty"`
		FileName   string `json:"file_name,omitempty"`
		FileSize   int64  `json:"file_size,omitempty"`
		MimeType   string `json:"mime_type,omitempty"`
		DurationMs int    `json:"duration_ms,omitempty"`
		ReplyToID  string `json:"reply_to_id,omitempty"`
		IsEdited   bool   `json:"is_edited"`
		CreatedAt  string `json:"created_at"`
	}

	messages := make([]msgDTO, 0, len(result.Messages))
	for _, msg := range result.Messages {
		messages = append(messages, msgDTO{
			ID:         msg.GetID(),
			ChatID:     msg.GetChatID(),
			SenderID:   msg.GetSenderID(),
			Type:       int(msg.GetMessageType()),
			Content:    msg.GetContent(),
			PlainHash:  msg.GetPlainHash(),
			MediaURL:   msg.GetMediaURL(),
			FileName:   msg.GetFileName(),
			FileSize:   msg.GetFileSize(),
			MimeType:   msg.GetMimeType(),
			DurationMs: msg.GetDurationMs(),
			ReplyToID:  msg.GetReplyToID(),
			IsEdited:   msg.IsEdited(),
			CreatedAt:  msg.GetCreatedAt().Format(time.RFC3339Nano),
		})
	}

	h.sendAck(client, WSEventChatHistory, map[string]interface{}{
		"chat_id":  req.ChatID,
		"messages": messages,
		"total":    result.Total,
		"limit":    req.Limit,
		"offset":   req.Offset,
	})
}

func (h *WSEventHandler) broadcastToClients(clients []*Client, response WSResponse, targetUserID string) {
	data, err := json.Marshal(response)
	if err != nil {
		h.logger.Error("Failed to marshal WS response", "error", err)
		return
	}

	for _, c := range clients {
		if targetUserID != "" && c.GetUserID() != targetUserID {
			continue
		}
		if err := c.Send(data); err != nil {
			h.logger.Error("Failed to send WS message",
				"client_id", c.GetID(),
				"error", err,
			)
		}
	}
}

func (h *WSEventHandler) sendAck(client *Client, event string, payload interface{}) {
	response := WSResponse{
		Event: WSEventAck,
		Payload: map[string]interface{}{
			"for":     event,
			"details": payload,
		},
	}
	data, _ := json.Marshal(response)
	_ = client.Send(data)
}

func (h *WSEventHandler) sendError(client *Client, code, message string) {
	response := WSResponse{
		Event: WSEventError,
		Error: code + ": " + message,
	}
	data, _ := json.Marshal(response)
	_ = client.Send(data)
}

func (h *WSEventHandler) SetAuthClient(client interface {
	VerifyToken(ctx context.Context, token string) (string, error)
}) {
	h.authClient = client
}

func (h *WSEventHandler) SetMessageUseCase(useCase interface {
	Execute(ctx context.Context, input messageUC.SendMessageInput) (*messageUC.SendMessageResult, error)
}) {
	h.messageUseCase = useCase
}

func (h *WSEventHandler) SetHistoryUseCase(useCase interface {
	Execute(ctx context.Context, input messageUC.GetHistoryInput) (*messageUC.GetHistoryResult, error)
}) {
	h.historyUseCase = useCase
}

func (h *WSEventHandler) SetPresenceUseCase(useCase interface {
	Execute(ctx context.Context, userID, sessionID string) error
}) {
	h.presenceUseCase = useCase
}

func (h *WSEventHandler) SetTypingUseCase(useCase interface {
	Execute(ctx context.Context, userID, chatID string, isTyping bool) error
}) {
	h.typingUseCase = useCase
}

// SetCallRepository sets the call state repository.
func (h *WSEventHandler) SetCallRepository(repo CallRepository) {
	h.callRepo = repo
}
