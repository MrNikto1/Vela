package tests

import (
	"context"

	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type MockUserProfileRepo struct {
	GetByIDFunc       func(ctx context.Context, id string) (*entities.UserProfile, error)
	GetByUsernameFunc func(ctx context.Context, username string) (*entities.UserProfile, error)
	SearchFunc        func(ctx context.Context, query string, limit, offset int) ([]*entities.UserProfile, error)
	CreateFunc        func(ctx context.Context, profile *entities.UserProfile) error
	UpdateFunc        func(ctx context.Context, profile *entities.UserProfile) error
	UpdateStatusFunc  func(ctx context.Context, id string, status entities.UserStatus) error
	UpdateAvatarFunc  func(ctx context.Context, id, avatarURL string) error
}

func (m *MockUserProfileRepo) GetByID(ctx context.Context, id string) (*entities.UserProfile, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockUserProfileRepo) GetByUsername(ctx context.Context, username string) (*entities.UserProfile, error) {
	if m.GetByUsernameFunc != nil {
		return m.GetByUsernameFunc(ctx, username)
	}
	return nil, nil
}

func (m *MockUserProfileRepo) Search(ctx context.Context, query string, limit, offset int) ([]*entities.UserProfile, error) {
	if m.SearchFunc != nil {
		return m.SearchFunc(ctx, query, limit, offset)
	}
	return nil, nil
}

func (m *MockUserProfileRepo) Create(ctx context.Context, profile *entities.UserProfile) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, profile)
	}
	return nil
}

func (m *MockUserProfileRepo) Update(ctx context.Context, profile *entities.UserProfile) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, profile)
	}
	return nil
}

func (m *MockUserProfileRepo) UpdateStatus(ctx context.Context, id string, status entities.UserStatus) error {
	if m.UpdateStatusFunc != nil {
		return m.UpdateStatusFunc(ctx, id, status)
	}
	return nil
}

func (m *MockUserProfileRepo) UpdateAvatar(ctx context.Context, id, avatarURL string) error {
	if m.UpdateAvatarFunc != nil {
		return m.UpdateAvatarFunc(ctx, id, avatarURL)
	}
	return nil
}
