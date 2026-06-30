package tests

import (
	"context"

	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type MockFriendRepo struct {
	GetByUserAndFriendFunc func(ctx context.Context, userID, friendID string) (*entities.Friend, error)
	ListByUserIDFunc       func(ctx context.Context, userID string, status entities.FriendStatus) ([]*entities.Friend, error)
	ListFriendIDsFunc      func(ctx context.Context, userID string) ([]string, error)
	CreateFunc             func(ctx context.Context, friend *entities.Friend) error
	UpdateFunc             func(ctx context.Context, friend *entities.Friend) error
	DeleteFunc             func(ctx context.Context, userID, friendID string) error
}

func (m *MockFriendRepo) GetByUserAndFriend(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
	if m.GetByUserAndFriendFunc != nil {
		return m.GetByUserAndFriendFunc(ctx, userID, friendID)
	}
	return nil, nil
}

func (m *MockFriendRepo) ListByUserID(ctx context.Context, userID string, status entities.FriendStatus) ([]*entities.Friend, error) {
	if m.ListByUserIDFunc != nil {
		return m.ListByUserIDFunc(ctx, userID, status)
	}
	return nil, nil
}

func (m *MockFriendRepo) ListFriendIDs(ctx context.Context, userID string) ([]string, error) {
	if m.ListFriendIDsFunc != nil {
		return m.ListFriendIDsFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockFriendRepo) Create(ctx context.Context, friend *entities.Friend) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, friend)
	}
	return nil
}

func (m *MockFriendRepo) Update(ctx context.Context, friend *entities.Friend) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, friend)
	}
	return nil
}

func (m *MockFriendRepo) Delete(ctx context.Context, userID, friendID string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, userID, friendID)
	}
	return nil
}
