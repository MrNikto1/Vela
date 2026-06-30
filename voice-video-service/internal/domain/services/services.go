package services

import (
	"context"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

type TURNService interface {
	GenerateCredentials(ctx context.Context, userID string) (*entities.TURNCredential, error)
	ValidateCredentials(ctx context.Context, username, credential string) (bool, error)
}

type SignalingService interface {
	SendOffer(ctx context.Context, callID string, fromUserID string, sdp string) error
	SendAnswer(ctx context.Context, callID string, fromUserID string, sdp string) error
	SendICECandidate(ctx context.Context, callID string, fromUserID string, candidate string) error
	BroadcastToCall(ctx context.Context, callID string, eventType string, payload interface{}) error
}

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl int) error
	Delete(ctx context.Context, key string) error
}
