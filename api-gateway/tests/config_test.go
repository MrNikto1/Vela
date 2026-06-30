package tests

import (
	"testing"

	"github.com/vela-platform/api-gateway/internal/config"
)

func TestConfigDefaults(t *testing.T) {
	cfg := config.Load()

	if cfg.Server.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Server.Port)
	}
	if cfg.RateLimit.RequestsPerMin != 60 {
		t.Errorf("expected default RateLimit 60, got %d", cfg.RateLimit.RequestsPerMin)
	}
	if cfg.RateLimit.Burst != 10 {
		t.Errorf("expected default Burst 10, got %d", cfg.RateLimit.Burst)
	}
}

func TestConfigServices(t *testing.T) {
	cfg := config.Load()

	expectedServices := map[string]string{
		"auth-service":          "http://localhost:8010",
		"user-profile-service":  "http://localhost:8020",
		"voice-video-service":  "http://localhost:8030",
		"notification-service": "http://localhost:8040",
		"chat-service":         "http://localhost:8050",
	}

	for name, expectedAddr := range expectedServices {
		addr, ok := cfg.Services[name]
		if !ok {
			t.Errorf("missing service: %s", name)
			continue
		}
		if addr != expectedAddr {
			t.Errorf("service %s: expected %s, got %s", name, expectedAddr, addr)
		}
	}
}

func TestConfigAllServicesPresent(t *testing.T) {
	cfg := config.Load()

	required := []string{
		"auth-service",
		"user-profile-service",
		"voice-video-service",
		"notification-service",
		"chat-service",
		"collaboration-service",
		"game-hub-service",
		"analytics-service",
		"privacy-service",
		"lan-service",
	}

	for _, name := range required {
		if _, ok := cfg.Services[name]; !ok {
			t.Errorf("required service missing: %s", name)
		}
	}
}
