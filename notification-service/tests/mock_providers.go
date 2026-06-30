package tests

import (
	"context"

	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type MockInAppService struct {
	SendFunc      func(ctx context.Context, userID string, notification *entities.Notification) error
	BroadcastFunc func(ctx context.Context, userIDs []string, notification *entities.Notification) error
}

func (m *MockInAppService) Send(ctx context.Context, userID string, notification *entities.Notification) error {
	if m.SendFunc != nil {
		return m.SendFunc(ctx, userID, notification)
	}
	return nil
}

func (m *MockInAppService) Broadcast(ctx context.Context, userIDs []string, notification *entities.Notification) error {
	if m.BroadcastFunc != nil {
		return m.BroadcastFunc(ctx, userIDs, notification)
	}
	return nil
}
