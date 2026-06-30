package requests

type FriendRequest struct {
	FriendID string `json:"friend_id"`
}

type HandleFriendRequest struct {
	Action string `json:"action"` // "accept" or "decline"
}
