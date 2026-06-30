package entities

import "time"

type SDPType string

const (
	SDPTypeOffer SDPType = "offer"
	SDPTypeAnswer SDPType = "answer"
)

type ConnectionState string

const (
	ConnStateNew          ConnectionState = "new"
	ConnStateChecking     ConnectionState = "checking"
	ConnStateConnected    ConnectionState = "connected"
	ConnStateCompleted    ConnectionState = "completed"
	ConnStateFailed       ConnectionState = "failed"
	ConnStateDisconnected ConnectionState = "disconnected"
	ConnStateClosed       ConnectionState = "closed"
)

type PeerConnectionLog struct {
	ID              int64
	CallID          string
	UserID          string
	ICECandidate    *string
	SDPType         *string
	SDPContent      *string
	ConnectionState *ConnectionState
	ICEState        *string
	LatencyMs       *int32
	CreatedAt       time.Time
}
