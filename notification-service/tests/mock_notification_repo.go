package tests

import (
	"context"

	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type MockNotificationRepo struct {
	GetByIDFunc               func(ctx context.Context, id string) (*entities.Notification, error)
	ListByUserIDFunc          func(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error)
	ListByUserIDAndChannelFunc func(ctx context.Context, userID string, channel entities.NotificationChannel, limit, offset int) ([]*entities.Notification, error)
	CreateFunc                func(ctx context.Context, n *entities.Notification) error
	UpdateStatusFunc          func(ctx context.Context, id string, status entities.NotificationStatus) error
	MarkAsReadFunc            func(ctx context.Context, id string) error
	MarkAllAsReadFunc         func(ctx context.Context, userID string) (int64, error)
	CountUnreadByUserIDFunc   func(ctx context.Context, userID string) (int, error)
}

func (m *MockNotificationRepo) GetByID(ctx context.Context, id string) (*entities.Notification, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockNotificationRepo) ListByUserID(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
	if m.ListByUserIDFunc != nil {
		return m.ListByUserIDFunc(ctx, userID, limit, offset)
	}
	return nil, nil
}

func (m *MockNotificationRepo) ListByUserIDAndChannel(ctx context.Context, userID string, channel entities.NotificationChannel, limit, offset int) ([]*entities.Notification, error) {
	if m.ListByUserIDAndChannelFunc != nil {
		return m.ListByUserIDAndChannelFunc(ctx, userID, channel, limit, offset)
	}
	return nil, nil
}

func (m *MockNotificationRepo) Create(ctx context.Context, n *entities.Notification) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, n)
	}
	return nil
}

func (m *MockNotificationRepo) UpdateStatus(ctx context.Context, id string, status entities.NotificationStatus) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, status)
	}
	return nil
}

func (m *MockNotificationRepo) MarkAsRead(ctx context.Context, id string) error {
	if m.MarkAsReadFunc != nil {
		return m.MarkAsReadFunc(ctx, id)
	}
	return nil
}

func (m *MockNotificationRepo) MarkAllAsRead(ctx context.Context, userID string) (int64, error) {
	if m.MarkAllAsReadFunc != nil {
		return m.MarkAllAsReadFunc(ctx, userID)
	}
	return 0, nil
}

func (m *MockNotificationRepo) CountUnreadByUserID(ctx context.Context, userID string) (int, error) {
	if m.CountUnreadByUserIDFunc != nil {
		return m.CountUnreadByUserIDFunc(ctx, userID)
	}
	return 0, nil
}
