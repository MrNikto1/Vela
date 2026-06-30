package interfaces

import (
	"context"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
)

type FriendRepository interface {
	GetByUserAndFriend(ctx context.Context, userID, friendID string) (*entities.Friend, error)
	ListByUserID(ctx context.Context, userID string, status entities.FriendStatus) ([]*entities.Friend, error)
	ListFriendIDs(ctx context.Context, userID string) ([]string, error)
	Create(ctx context.Context, friend *entities.Friend) error
	Update(ctx context.Context, friend *entities.Friend) error
	Delete(ctx context.Context, userID, friendID string) error
}
