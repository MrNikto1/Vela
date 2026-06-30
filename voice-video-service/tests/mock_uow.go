package tests

import (
	"context"

	"github.com/vela-platform/voice-video-service/internal/domain/interfaces"
)

var _ interfaces.UnitOfWork = (*MockUnitOfWork)(nil)

type MockUnitOfWork struct {
	BeginFunc    func(ctx context.Context) error
	CommitFunc   func(ctx context.Context) error
	RollbackFunc func(ctx context.Context) error
}

func (m *MockUnitOfWork) Begin(ctx context.Context) error {
	if m.BeginFunc != nil {
		return m.BeginFunc(ctx)
	}
	return nil
}

func (m *MockUnitOfWork) Commit(ctx context.Context) error {
	if m.CommitFunc != nil {
		return m.CommitFunc(ctx)
	}
	return nil
}

func (m *MockUnitOfWork) Rollback(ctx context.Context) error {
	if m.RollbackFunc != nil {
		return m.RollbackFunc(ctx)
	}
	return nil
}
