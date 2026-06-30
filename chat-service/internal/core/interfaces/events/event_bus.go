package events

import "context"

// EventBus определяет интерфейс для асинхронной передачи событий.
type EventBus interface {
	// Publish публикует событие в шину.
	Publish(ctx context.Context, topic string, event Event) error
	// Subscribe подписывается на топик и возвращает канал событий.
	Subscribe(ctx context.Context, topic string) (<-chan Event, error)
	// Close закрывает соединение с шиной событий.
	Close() error
}

// Event представляет событие в системе.
type Event struct {
	// Topic топик события (например, "message.created", "chat.member.added").
	Topic string
	// Type тип события.
	Type string
	// Payload данные события (JSON).
	Payload []byte
	// Metadata метаданные события.
	Metadata map[string]string
}