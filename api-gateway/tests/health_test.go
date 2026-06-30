package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vela-platform/api-gateway/internal/handler"
	"github.com/vela-platform/api-gateway/internal/discovery"
)

func TestHealthCheck(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	handler.HealthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("expected non-empty body")
	}
}

func TestReadinessCheck_AllHealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	services := map[string]string{
		"test-service": server.URL,
	}
	d := discovery.NewStaticDiscovery(services)

	req := httptest.NewRequest(http.MethodGet, "/api/health/ready", nil)
	w := httptest.NewRecorder()

	handler.ReadinessCheck(d).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
}

func TestReadinessCheck_Unhealthy(t *testing.T) {
	services := map[string]string{
		"unhealthy-service": "http://localhost:99999",
	}
	d := discovery.NewStaticDiscovery(services)

	req := httptest.NewRequest(http.MethodGet, "/api/health/ready", nil)
	w := httptest.NewRecorder()

	handler.ReadinessCheck(d).ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}
}
