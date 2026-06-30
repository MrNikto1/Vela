package websocket

import (
	"sync"

	"github.com/google/uuid"
	"github.com/vela-platform/chat-service/internal/core/errors"
	"go.uber.org/atomic"
)

// Client представляет WebSocket-клиента.
type Client struct {
	id           string
	userID       string
	hub          *Hub
	send         chan []byte
	conn         WSConnectionInterface
	mu           sync.RWMutex
	isClosed     *atomic.Bool
	eventHandler *WSEventHandler
}

// NewClient создаёт нового WebSocket-клиента.
func NewClient(userID string, hub *Hub, conn WSConnectionInterface) *Client {
	return &Client{
		id:       uuid.New().String(),
		userID:   userID,
		hub:      hub,
		send:     make(chan []byte, 256),
		conn:     conn,
		isClosed: atomic.NewBool(false),
	}
}

// GetID возвращает ID клиента.
func (c *Client) GetID() string { return c.id }

// GetUserID возвращает ID пользователя.
func (c *Client) GetUserID() string { return c.userID }

// SetEventHandler устанавливает обработчик событий.
func (c *Client) SetEventHandler(handler *WSEventHandler) {
	c.eventHandler = handler
}

// Send отправляет сообщение клиенту.
func (c *Client) Send(message []byte) error {
	if c.isClosed.Load() {
		return errors.New("CONNECTION_CLOSED", "cannot send to closed connection")
	}

	select {
	case c.send <- message:
		return nil
	default:
		return errors.New("CHANNEL_FULL", "send channel is full")
	}
}

// WritePump читает из канала send и пишет в WebSocket.
func (c *Client) WritePump() {
	defer func() {
		c.conn.Close()
		c.hub.unregister <- c
	}()

	for message := range c.send {
		if err := c.conn.WriteMessage(1, message); err != nil {
			c.isClosed.Store(true)
			break
		}
	}
}

// ReadPump читает из WebSocket и отправляет в hub.
func (c *Client) ReadPump() {
	defer func() {
		c.isClosed.Store(true)
		c.conn.Close()
		c.hub.unregister <- c
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if !c.isClosed.Load() {
				c.isClosed.Store(true)
			}
			break
		}

		if c.eventHandler != nil {
			c.eventHandler.HandleMessage(c, message)
		} else {
			// fallback: передаём сообщение в hub для широковещательной рассылки
			c.hub.broadcast <- &BroadcastMessage{
				Client:  c,
				Message: message,
				Type:    MessageTypeText,
			}
		}
	}
}

// Close закрывает соединение.
func (c *Client) Close() {
	if !c.isClosed.Swap(true) {
		close(c.send)
	}
}