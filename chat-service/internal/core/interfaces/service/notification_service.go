package service

import (
	"context"
)

// NotificationService определяет интерфейс для отправки уведомлений.
type NotificationService interface {
	// PushNotification отправляет push-уведомление пользователю.
	PushNotification(ctx context.Context, userID, title, body string, data map[string]string) error
	// SendEmail отправляет email-уведомление.
	SendEmail(ctx context.Context, userID, subject, body string) error
	// BroadcastEvent транслирует событие через event bus.
	BroadcastEvent(ctx context.Context, eventType string, payload []byte) error
}