package tests

import (
	"context"

	"github.com/vela-platform/voice-video-service/internal/domain/entities"
	"github.com/vela-platform/voice-video-service/internal/domain/services"
)

var (
	_ services.TURNService      = (*MockTURNService)(nil)
	_ services.SignalingService = (*MockSignalingService)(nil)
	_ services.CacheService     = (*MockCacheService)(nil)
)

type MockAuthClient struct {
	VerifyTokenFunc func(ctx context.Context, token string) (string, error)
}

func (m *MockAuthClient) VerifyToken(ctx context.Context, token string) (string, error) {
	if m.VerifyTokenFunc != nil {
		return m.VerifyTokenFunc(ctx, token)
	}
	return "test-user-id", nil
}

type MockTURNService struct {
	GenerateCredentialsFunc func(ctx context.Context, userID string) (*entities.TURNCredential, error)
	ValidateCredentialsFunc func(ctx context.Context, username, credential string) (bool, error)
}

func (m *MockTURNService) GenerateCredentials(ctx context.Context, userID string) (*entities.TURNCredential, error) {
	if m.GenerateCredentialsFunc != nil {
		return m.GenerateCredentialsFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockTURNService) ValidateCredentials(ctx context.Context, username, credential string) (bool, error) {
	if m.ValidateCredentialsFunc != nil {
		return m.ValidateCredentialsFunc(ctx, username, credential)
	}
	return false, nil
}

type MockSignalingService struct {
	SendOfferFunc        func(ctx context.Context, callID string, fromUserID string, sdp string) error
	SendAnswerFunc       func(ctx context.Context, callID string, fromUserID string, sdp string) error
	SendICECandidateFunc func(ctx context.Context, callID string, fromUserID string, candidate string) error
	BroadcastToCallFunc  func(ctx context.Context, callID string, eventType string, payload interface{}) error
}

func (m *MockSignalingService) SendOffer(ctx context.Context, callID string, fromUserID string, sdp string) error {
	if m.SendOfferFunc != nil {
		return m.SendOfferFunc(ctx, callID, fromUserID, sdp)
	}
	return nil
}

func (m *MockSignalingService) SendAnswer(ctx context.Context, callID string, fromUserID string, sdp string) error {
	if m.SendAnswerFunc != nil {
		return m.SendAnswerFunc(ctx, callID, fromUserID, sdp)
	}
	return nil
}

func (m *MockSignalingService) SendICECandidate(ctx context.Context, callID string, fromUserID string, candidate string) error {
	if m.SendICECandidateFunc != nil {
		return m.SendICECandidateFunc(ctx, callID, fromUserID, candidate)
	}
	return nil
}

func (m *MockSignalingService) BroadcastToCall(ctx context.Context, callID string, eventType string, payload interface{}) error {
	if m.BroadcastToCallFunc != nil {
		return m.BroadcastToCallFunc(ctx, callID, eventType, payload)
	}
	return nil
}

type MockCacheService struct {
	GetFunc    func(ctx context.Context, key string) (string, error)
	SetFunc    func(ctx context.Context, key, value string, ttl int) error
	DeleteFunc func(ctx context.Context, key string) error
}

func (m *MockCacheService) Get(ctx context.Context, key string) (string, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, key)
	}
	return "", nil
}

func (m *MockCacheService) Set(ctx context.Context, key, value string, ttl int) error {
	if m.SetFunc != nil {
		return m.SetFunc(ctx, key, value, ttl)
	}
	return nil
}

func (m *MockCacheService) Delete(ctx context.Context, key string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, key)
	}
	return nil
}
