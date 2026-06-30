package entities

import "time"

type FriendStatus string

const (
	FriendStatusPending  FriendStatus = "pending"
	FriendStatusAccepted FriendStatus = "accepted"
	FriendStatusBlocked  FriendStatus = "blocked"
)

type Friend struct {
	UserID    string
	FriendID  string
	Status    FriendStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewFriendRequest(userID, friendID string) *Friend {
	now := time.Now().UTC()
	return &Friend{
		UserID:    userID,
		FriendID:  friendID,
		Status:    FriendStatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (f *Friend) Accept() {
	f.Status = FriendStatusAccepted
	f.UpdatedAt = time.Now().UTC()
}

func (f *Friend) Block() {
	f.Status = FriendStatusBlocked
	f.UpdatedAt = time.Now().UTC()
}
