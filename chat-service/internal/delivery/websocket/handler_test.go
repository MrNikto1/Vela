package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"testing"
	"time"

	messageUC "github.com/vela-platform/chat-service/internal/application/usecases/message"
	"github.com/vela-platform/chat-service/internal/core/entities"
	"github.com/vela-platform/chat-service/internal/core/errors"
)

// mockMessageUseCase реализует интерфейс отправки сообщений для тестов.
type mockMessageUseCase struct {
	result *messageUC.SendMessageResult
	err    error
}

func (m *mockMessageUseCase) Execute(_ context.Context, _ messageUC.SendMessageInput) (*messageUC.SendMessageResult, error) {
	return m.result, m.err
}

// mockHistoryUseCase реализует интерфейс истории сообщений для тестов.
type mockHistoryUseCase struct {
	result *messageUC.GetHistoryResult
	err    error
}

func (m *mockHistoryUseCase) Execute(_ context.Context, _ messageUC.GetHistoryInput) (*messageUC.GetHistoryResult, error) {
	return m.result, m.err
}

// mockConn реализует WSConnectionInterface для тестов.
type mockConn struct {
	readBuf  chan []byte
	writeBuf chan []byte
	closed   bool
	mu       sync.Mutex
}

func newMockConn() *mockConn {
	return &mockConn{
		readBuf:  make(chan []byte, 256),
		writeBuf: make(chan []byte, 256),
	}
}

func (m *mockConn) ReadMessage() (int, []byte, error) {
	msg, ok := <-m.readBuf
	if !ok {
		return 0, nil, errors.New("CONN_CLOSED", "read buffer closed")
	}
	return 1, msg, nil
}

func (m *mockConn) WriteMessage(_ int, msg []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("CONN_CLOSED", "connection closed")
	}
	m.writeBuf <- msg
	return nil
}

func (m *mockConn) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.closed = true
		close(m.writeBuf)
		close(m.readBuf)
	}
	return nil
}

func (m *mockConn) nextWrite(t *testing.T) []byte {
	t.Helper()
	select {
	case msg := <-m.writeBuf:
		return msg
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for write")
		return nil
	}
}

func (m *mockConn) hasNoMoreWrites(t *testing.T) {
	t.Helper()
	select {
	case <-m.writeBuf:
		t.Fatal("unexpected additional write")
	case <-time.After(50 * time.Millisecond):
	}
}

type testFixture struct {
	hub     *Hub
	handler *WSEventHandler
	conn    *mockConn
	client  *Client
}

func newTestFixture(t *testing.T, userID string) *testFixture {
	t.Helper()

	hub := NewHub()
	go hub.Run()
	t.Cleanup(hub.Stop)

	conn := newMockConn()
	client := NewClient(userID, hub, conn)
	hub.RegisterClient(client)
	go client.WritePump()
	t.Cleanup(func() { client.Close() })

	handler := NewWSEventHandler(hub, slog.Default(), nil)

	// Устанавливаем use case по умолчанию (успешный)
	handler.SetMessageUseCase(&mockMessageUseCase{
		result: &messageUC.SendMessageResult{
			MessageID: "msg-123",
			SentAt:    time.Now(),
		},
	})

	return &testFixture{
		hub:     hub,
		handler: handler,
		conn:    conn,
		client:  client,
	}
}

func mustMarshal(t *testing.T, v interface{}) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	return data
}

func parseResponse(t *testing.T, data []byte) WSResponse {
	t.Helper()
	var resp WSResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	return resp
}

func TestWSEventHandler_MessageSend_Unauthenticated(t *testing.T) {
	f := newTestFixture(t, "")

	msg := WSMessage{
		Event:   WSEventMessageSend,
		Payload: json.RawMessage(`{"chat_id":"c1","content":"hi"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error event, got %s", resp.Event)
	}
	if resp.Error != "UNAUTHORIZED: authentication required" {
		t.Fatalf("expected unauthorized error, got %s", resp.Error)
	}
	f.conn.hasNoMoreWrites(t)
}

func TestWSEventHandler_MessageSend_InvalidPayload(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg := WSMessage{
		Event:   WSEventMessageSend,
		Payload: json.RawMessage(`"not-an-object"`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error event, got %s", resp.Event)
	}
	if resp.Error != "INVALID_PAYLOAD: failed to parse message payload" {
		t.Fatalf("expected invalid payload error, got %s", resp.Error)
	}
	f.conn.hasNoMoreWrites(t)
}

func TestWSEventHandler_MessageSend_Success(t *testing.T) {
	f := newTestFixture(t, "user-1")

	payload := WSMessage{
		Event: WSEventMessageSend,
		Payload: json.RawMessage(`{
			"chat_id": "chat-123",
			"content": "Hello, World!",
			"plain_hash": "abc123",
			"media_url": "",
			"reply_to_id": ""
		}`),
	}
	data, _ := json.Marshal(payload)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack event, got %s (error: %s)", resp.Event, resp.Error)
	}

	ackPayload, ok := resp.Payload.(map[string]interface{})
	if !ok {
		t.Fatalf("ack payload is not a map, got %T", resp.Payload)
	}
	if ackPayload["for"] != WSEventMessageSend {
		t.Fatalf("expected ack for message.send, got %v", ackPayload["for"])
	}
	details, ok := ackPayload["details"].(map[string]interface{})
	if !ok {
		t.Fatalf("ack details is not a map, got %T", ackPayload["details"])
	}
	if details["message_id"] != "msg-123" {
		t.Fatalf("expected message_id msg-123, got %v", details["message_id"])
	}
	f.conn.hasNoMoreWrites(t)
}

func TestWSEventHandler_MessageSend_MultipleClients(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	t.Cleanup(hub.Stop)

	logger := slog.Default()

	makeClient := func(userID string) (*mockConn, *Client) {
		conn := newMockConn()
		client := NewClient(userID, hub, conn)
		hub.RegisterClient(client)
		go client.WritePump()
		t.Cleanup(func() { client.Close() })
		return conn, client
	}

	conn1, client1 := makeClient("user-1")
	conn2, client2 := makeClient("user-2")
	_, client3 := makeClient("user-3")

	handler := NewWSEventHandler(hub, logger, nil)
	handler.SetMessageUseCase(&mockMessageUseCase{
		result: &messageUC.SendMessageResult{
			MessageID: "msg-456",
			SentAt:    time.Now(),
		},
	})

	hub.JoinChat(client1, "room-1")
	hub.JoinChat(client2, "room-1")
	hub.JoinChat(client3, "room-2")

	clients := hub.GetChatClients("room-1")
	if len(clients) != 2 {
		t.Fatalf("expected 2 clients in room-1, got %d", len(clients))
	}
	clients = hub.GetChatClients("room-2")
	if len(clients) != 1 {
		t.Fatalf("expected 1 client in room-2, got %d", len(clients))
	}

	msg := WSMessage{
		Event:   WSEventMessageSend,
		Payload: json.RawMessage(`{"chat_id":"room-1","content":"hello"}`),
	}
	data, _ := json.Marshal(msg)
	handler.HandleMessage(client1, data)

	resp := parseResponse(t, conn1.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("client1 expected ack, got %s", resp.Event)
	}
	conn1.hasNoMoreWrites(t)

	// client2 (в той же комнате) должен получить рассылку message.new
	resp2 := parseResponse(t, conn2.nextWrite(t))
	if resp2.Event != "message.new" {
		t.Fatalf("client2 expected message.new, got %s", resp2.Event)
	}
	conn2.hasNoMoreWrites(t)
}

func TestHandleJoinChat_Unauthenticated(t *testing.T) {
	f := newTestFixture(t, "")

	msg := WSMessage{
		Event:   WSEventJoinChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error, got %s", resp.Event)
	}
	if resp.Error != "UNAUTHORIZED: authentication required" {
		t.Fatalf("expected unauthorized, got %s", resp.Error)
	}
}

func TestHandleJoinChat_Success(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg := WSMessage{
		Event:   WSEventJoinChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack, got %s (error: %s)", resp.Event, resp.Error)
	}
	ackPayload, ok := resp.Payload.(map[string]interface{})
	if !ok {
		t.Fatalf("ack payload is not a map, got %T", resp.Payload)
	}
	details, ok := ackPayload["details"].(map[string]interface{})
	if !ok {
		t.Fatalf("details is not a map, got %T", ackPayload["details"])
	}
	if details["chat_id"] != "room-1" {
		t.Fatalf("expected chat_id room-1, got %v", details["chat_id"])
	}
	if ackPayload["for"] != "chat.join" {
		t.Fatalf("expected for=chat.join, got %v", ackPayload["for"])
	}

	clients := f.hub.GetChatClients("room-1")
	if len(clients) != 1 {
		t.Fatalf("expected 1 client in room-1, got %d", len(clients))
	}
}

func TestHandleLeaveChat_Unauthenticated(t *testing.T) {
	f := newTestFixture(t, "")

	msg := WSMessage{
		Event:   WSEventLeaveChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error, got %s", resp.Event)
	}
	if resp.Error != "UNAUTHORIZED: authentication required" {
		t.Fatalf("expected unauthorized, got %s", resp.Error)
	}
}

func TestHandleLeaveChat_Success(t *testing.T) {
	f := newTestFixture(t, "user-1")

	f.handler.HandleMessage(f.client, mustMarshal(t, WSMessage{
		Event:   WSEventJoinChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}))
	f.conn.nextWrite(t) // consume ack

	msg := WSMessage{
		Event:   WSEventLeaveChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack, got %s (error: %s)", resp.Event, resp.Error)
	}
	ackPayload, ok := resp.Payload.(map[string]interface{})
	if !ok {
		t.Fatalf("ack payload is not a map, got %T", resp.Payload)
	}
	details, ok := ackPayload["details"].(map[string]interface{})
	if !ok {
		t.Fatalf("details is not a map, got %T", ackPayload["details"])
	}
	if details["chat_id"] != "room-1" {
		t.Fatalf("expected chat_id room-1, got %v", details["chat_id"])
	}
	if ackPayload["for"] != "chat.leave" {
		t.Fatalf("expected for=chat.leave, got %v", ackPayload["for"])
	}

	clients := f.hub.GetChatClients("room-1")
	if len(clients) != 0 {
		t.Fatalf("expected 0 clients in room-1 after leave, got %d", len(clients))
	}
}

func TestHandleLeaveChat_NotInChat(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg := WSMessage{
		Event:   WSEventLeaveChat,
		Payload: json.RawMessage(`{"chat_id":"room-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack, got %s (error: %s)", resp.Event, resp.Error)
	}
}

func TestWSEventHandler_InvalidEvent(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg := WSMessage{
		Event:   "unknown.event",
		Payload: json.RawMessage(`{}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error event, got %s", resp.Event)
	}
	if resp.Error != "UNKNOWN_EVENT: unknown event type: unknown.event" {
		t.Fatalf("expected unknown event error, got %s", resp.Error)
	}
	f.conn.hasNoMoreWrites(t)
}

func TestWSEventHandler_InvalidJSON(t *testing.T) {
	f := newTestFixture(t, "user-1")

	f.handler.HandleMessage(f.client, []byte(`not-json`))

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error event, got %s", resp.Event)
	}
	if resp.Error != "INVALID_MESSAGE_FORMAT: failed to parse message" {
		t.Fatalf("expected parse error, got %s", resp.Error)
	}
	f.conn.hasNoMoreWrites(t)
}

func TestWSEventHandler_ChatHistory_Unauthenticated(t *testing.T) {
	f := newTestFixture(t, "")

	msg := WSMessage{
		Event:   WSEventChatHistory,
		Payload: json.RawMessage(`{"chat_id":"c1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error, got %s", resp.Event)
	}
	if resp.Error != "UNAUTHORIZED: authentication required" {
		t.Fatalf("expected unauthorized, got %s", resp.Error)
	}
}

func TestWSEventHandler_ChatHistory_MissingChatID(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg := WSMessage{
		Event:   WSEventChatHistory,
		Payload: json.RawMessage(`{}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventError {
		t.Fatalf("expected error, got %s", resp.Event)
	}
	if resp.Error != "VALIDATION_ERROR: chat_id is required" {
		t.Fatalf("expected validation error, got %s", resp.Error)
	}
}

func TestWSEventHandler_ChatHistory_Success(t *testing.T) {
	f := newTestFixture(t, "user-1")

	now := time.Now()
	f.handler.SetHistoryUseCase(&mockHistoryUseCase{
		result: &messageUC.GetHistoryResult{
			Messages: []*entities.Message{},
			Total:    0,
		},
	})

	msg := WSMessage{
		Event:   WSEventChatHistory,
		Payload: json.RawMessage(`{"chat_id":"chat-1","limit":10,"offset":0}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack, got %s (error: %s)", resp.Event, resp.Error)
	}

	ackPayload, ok := resp.Payload.(map[string]interface{})
	if !ok {
		t.Fatalf("ack payload is not a map, got %T", resp.Payload)
	}
	details, ok := ackPayload["details"].(map[string]interface{})
	if !ok {
		t.Fatalf("ack details is not a map, got %T", ackPayload["details"])
	}
	if details["chat_id"] != "chat-1" {
		t.Fatalf("expected chat_id chat-1, got %v", details["chat_id"])
	}
	if details["total"] != float64(0) {
		t.Fatalf("expected total 0, got %v", details["total"])
	}
	_ = now
}

func TestWSEventHandler_ChatHistory_WithMessages(t *testing.T) {
	f := newTestFixture(t, "user-1")

	msg1 := entities.Message{}
	msg1.SetID("msg-1")
	msg1.SetChatID("chat-1")
	msg1.SetSenderID("user-1")
	msg1.SetContent("hello")
	msg1.SetCreatedAt(time.Now())

	f.handler.SetHistoryUseCase(&mockHistoryUseCase{
		result: &messageUC.GetHistoryResult{
			Messages: []*entities.Message{&msg1},
			Total:    1,
		},
	})

	msg := WSMessage{
		Event:   WSEventChatHistory,
		Payload: json.RawMessage(`{"chat_id":"chat-1"}`),
	}
	data, _ := json.Marshal(msg)
	f.handler.HandleMessage(f.client, data)

	resp := parseResponse(t, f.conn.nextWrite(t))
	if resp.Event != WSEventAck {
		t.Fatalf("expected ack, got %s", resp.Event)
	}

	ackPayload := resp.Payload.(map[string]interface{})
	details := ackPayload["details"].(map[string]interface{})
	messages := details["messages"].([]interface{})
	if len(messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(messages))
	}

	first := messages[0].(map[string]interface{})
	if first["id"] != "msg-1" {
		t.Fatalf("expected msg-1, got %v", first["id"])
	}
	if first["content"] != "hello" {
		t.Fatalf("expected content hello, got %v", first["content"])
	}
}

func TestClient_Send_ChannelFull(t *testing.T) {
	f := newTestFixture(t, "user-1")

	client := f.client

	for i := 0; i < 256; i++ {
		err := client.Send([]byte("test"))
		if err != nil {
			t.Fatalf("unexpected error on send %d: %v", i, err)
		}
	}

	err := client.Send([]byte("overflow"))
	if err == nil {
		t.Fatal("expected error on overflow send, got nil")
	}
}

func TestClient_Send_ClosedConnection(t *testing.T) {
	f := newTestFixture(t, "user-1")

	f.client.Close()

	err := f.client.Send([]byte("test"))
	if err == nil {
		t.Fatal("expected error on closed connection, got nil")
	}
}
