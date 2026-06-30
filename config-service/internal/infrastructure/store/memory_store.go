package store

import (
	"context"
	"sync"

	"github.com/vela-platform/config-service/internal/domain/entities"
	domainerrors "github.com/vela-platform/config-service/internal/domain/errors"
	"github.com/vela-platform/config-service/internal/domain/interfaces"
)

type MemoryStore struct {
	mu sync.RWMutex

	instances map[string]*entities.ServiceInstance
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		instances: make(map[string]*entities.ServiceInstance),
	}
}

var _ interfaces.ConfigRepository = (*MemoryStore)(nil)

func (s *MemoryStore) GetInstances(ctx context.Context) ([]*entities.ServiceInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*entities.ServiceInstance, 0, len(s.instances))
	for _, v := range s.instances {
		result = append(result, v)
	}
	return result, nil
}

func (s *MemoryStore) GetInstance(ctx context.Context, name string) (*entities.ServiceInstance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.instances[name]
	if !ok {
		return nil, domainerrors.NotFoundError{Resource: "instance", ID: name}
	}
	return v, nil
}

func (s *MemoryStore) UpsertInstance(ctx context.Context, instance *entities.ServiceInstance) error {
	s.mu.Lock()
	s.instances[instance.Name()] = instance
	s.mu.Unlock()
	return nil
}

func (s *MemoryStore) DeleteInstance(ctx context.Context, name string) error {
	s.mu.Lock()
	delete(s.instances, name)
	s.mu.Unlock()
	return nil
}
