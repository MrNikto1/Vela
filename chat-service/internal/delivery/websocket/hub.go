package websocket

import (
	"sync"

	"go.uber.org/atomic"
)

// BroadcastMessage представляет сообщение для широковещательной рассылки.
type BroadcastMessage struct {
	Client  *Client
	Message []byte
	Type    MessageType
}

// MessageType тип сообщения WebSocket.
type MessageType int

const (
	MessageTypeText MessageType = iota
	MessageTypeBinary
	MessageTypeClose
)

// Hub управляет WebSocket-соединениями и распределением сообщений.
type Hub struct {
	clients    map[string]*Client   // sessionID -> Client
	chatRooms  map[string]map[string]*Client // chatID -> sessionID -> Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan *BroadcastMessage
	shutdown   chan struct{}
	isRunning  *atomic.Bool
	mu         sync.RWMutex
}

// NewHub создаёт новый WebSocket Hub.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		chatRooms:  make(map[string]map[string]*Client),
		register:   make(chan *Client, 100),
		unregister: make(chan *Client, 100),
		broadcast:  make(chan *BroadcastMessage, 1000),
		shutdown:   make(chan struct{}),
		isRunning:  atomic.NewBool(false),
	}
}

// Run запускает основной цикл Hub.
func (h *Hub) Run() {
	h.isRunning.Store(true)

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case msg := <-h.broadcast:
			h.handleBroadcast(msg)

		case <-h.shutdown:
			h.shutdownAll()
			return
		}
	}
}

// Stop останавливает Hub.
func (h *Hub) Stop() {
	h.isRunning.Store(false)
	close(h.shutdown)
}

// IsRunning возвращает true, если Hub запущен.
func (h *Hub) IsRunning() bool {
	return h.isRunning.Load()
}

// RegisterClient регистрирует клиента в Hub.
func (h *Hub) RegisterClient(client *Client) {
	h.register <- client
}

// UnregisterClient удаляет клиента из Hub.
func (h *Hub) UnregisterClient(client *Client) {
	h.unregister <- client
}

// BroadcastMessage транслирует сообщение.
func (h *Hub) BroadcastMessage(msg *BroadcastMessage) {
	h.broadcast <- msg
}

// JoinChat добавляет клиента в чат-комнату.
func (h *Hub) JoinChat(client *Client, chatID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.chatRooms[chatID]; !exists {
		h.chatRooms[chatID] = make(map[string]*Client)
	}
	h.chatRooms[chatID][client.id] = client
}

// LeaveChat удаляет клиента из чат-комнаты.
func (h *Hub) LeaveChat(client *Client, chatID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, exists := h.chatRooms[chatID]; exists {
		delete(room, client.id)
		if len(room) == 0 {
			delete(h.chatRooms, chatID)
		}
	}
}

// GetChatClients возвращает клиентов в чат-комнате.
func (h *Hub) GetChatClients(chatID string) []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var clients []*Client
	if room, exists := h.chatRooms[chatID]; exists {
		for _, c := range room {
			clients = append(clients, c)
		}
	}
	return clients
}

// GetOnlineCount возвращает количество онлайн-клиентов.
func (h *Hub) GetOnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// registerClient регистрирует клиента (внутренний метод).
func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[client.id] = client
}

// unregisterClient удаляет клиента (внутренний метод).
func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.clients[client.id]; exists {
		// Удаляем клиента из всех чат-комнат
		for chatID, room := range h.chatRooms {
			delete(room, client.id)
			if len(room) == 0 {
				delete(h.chatRooms, chatID)
			}
		}

		delete(h.clients, client.id)
		client.Close()
	}
}

// handleBroadcast обрабатывает широковещательное сообщение.
func (h *Hub) handleBroadcast(msg *BroadcastMessage) {
	switch msg.Type {
	case MessageTypeText, MessageTypeBinary:
		h.broadcastToRoom(msg)
	case MessageTypeClose:
		h.unregisterClient(msg.Client)
	}
}

// broadcastToRoom отправляет сообщение всем участникам чата.
func (h *Hub) broadcastToRoom(msg *BroadcastMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	// Определяем chatID из сообщения (упрощённая логика)
	// В продакшене нужно парсить chat_id из JSON-сообщения
	for _, client := range h.clients {
		if client.id != msg.Client.id {
			_ = client.Send(msg.Message)
		}
	}
}

// ShutdownAll закрывает все соединения.
func (h *Hub) shutdownAll() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, client := range h.clients {
		client.Close()
	}
	h.clients = make(map[string]*Client)
	h.chatRooms = make(map[string]map[string]*Client)
}

// WSConnectionInterface определяет интерфейс WebSocket-соединения.
type WSConnectionInterface interface {
	ReadMessage() (int, []byte, error)
	WriteMessage(messageType int, data []byte) error
	Close() error
}