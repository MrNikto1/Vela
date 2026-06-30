package discovery

import (
	"sync"
)

type ServiceDiscovery interface {
	Resolve(serviceName string) (string, error)
	All() map[string]string
}

type StaticDiscovery struct {
	mu       sync.RWMutex
	services map[string]string
}

func NewStaticDiscovery(services map[string]string) *StaticDiscovery {
	return &StaticDiscovery{
		services: services,
	}
}

func (d *StaticDiscovery) Resolve(serviceName string) (string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	addr, ok := d.services[serviceName]
	if !ok {
		return "", ErrServiceNotFound
	}
	return addr, nil
}

func (d *StaticDiscovery) All() map[string]string {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make(map[string]string, len(d.services))
	for k, v := range d.services {
		result[k] = v
	}
	return result
}

func (d *StaticDiscovery) Update(serviceName, addr string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.services[serviceName] = addr
}
