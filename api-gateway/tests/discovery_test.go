package tests

import (
	"testing"

	"github.com/vela-platform/api-gateway/internal/discovery"
)

func TestStaticDiscovery_Resolve(t *testing.T) {
	services := map[string]string{
		"auth-service": "http://localhost:8010",
		"chat-service": "http://localhost:8050",
	}

	d := discovery.NewStaticDiscovery(services)

	addr, err := d.Resolve("auth-service")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "http://localhost:8010" {
		t.Errorf("expected http://localhost:8010, got %s", addr)
	}
}

func TestStaticDiscovery_Resolve_NotFound(t *testing.T) {
	d := discovery.NewStaticDiscovery(map[string]string{})

	_, err := d.Resolve("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown service")
	}
	if err != discovery.ErrServiceNotFound {
		t.Errorf("expected ErrServiceNotFound, got %v", err)
	}
}

func TestStaticDiscovery_All(t *testing.T) {
	services := map[string]string{
		"auth": "http://localhost:8010",
		"chat": "http://localhost:8050",
	}

	d := discovery.NewStaticDiscovery(services)
	all := d.All()

	if len(all) != 2 {
		t.Errorf("expected 2 services, got %d", len(all))
	}
	if all["auth"] != "http://localhost:8010" {
		t.Errorf("expected http://localhost:8010 for auth, got %s", all["auth"])
	}
}

func TestStaticDiscovery_Update(t *testing.T) {
	d := discovery.NewStaticDiscovery(map[string]string{
		"auth": "http://localhost:8010",
	})

	d.Update("auth", "http://localhost:8011")

	addr, err := d.Resolve("auth")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "http://localhost:8011" {
		t.Errorf("expected http://localhost:8011, got %s", addr)
	}
}

func TestStaticDiscovery_AddNewService(t *testing.T) {
	d := discovery.NewStaticDiscovery(map[string]string{})

	d.Update("new-service", "http://localhost:9999")
	addr, err := d.Resolve("new-service")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "http://localhost:9999" {
		t.Errorf("expected http://localhost:9999, got %s", addr)
	}
}

func TestStaticDiscovery_Concurrency(t *testing.T) {
	d := discovery.NewStaticDiscovery(map[string]string{
		"svc1": "http://localhost:8010",
	})

	done := make(chan bool)
	go func() {
		d.Update("svc1", "http://localhost:9999")
		done <- true
	}()
	go func() {
		d.Resolve("svc1")
		done <- true
	}()
	go func() {
		d.All()
		done <- true
	}()

	for i := 0; i < 3; i++ {
		<-done
	}
}
