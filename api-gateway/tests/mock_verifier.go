package tests

import (
	"context"
	"fmt"
	"sync"

	gatewayauth "github.com/vela-platform/api-gateway/internal/auth"
)

type MockVerifier struct {
	mu       sync.RWMutex
	entries  map[string]*gatewayauth.Result
}

func NewMockVerifier() *MockVerifier {
	return &MockVerifier{entries: make(map[string]*gatewayauth.Result)}
}

func (m *MockVerifier) Add(token, userID, email string) {
	m.mu.Lock()
	m.entries[token] = &gatewayauth.Result{UserID: userID, Email: email}
	m.mu.Unlock()
}

func (m *MockVerifier) VerifyToken(ctx context.Context, token string) (*gatewayauth.Result, error) {
	m.mu.RLock()
	result, ok := m.entries[token]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("mock: token not recognized")
	}
	return result, nil
}

var _ gatewayauth.Verifier = (*MockVerifier)(nil)
