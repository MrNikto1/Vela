package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/api-gateway/internal/discovery"
	"github.com/vela-platform/api-gateway/internal/gateway"
	"github.com/vela-platform/api-gateway/internal/handler"
	"github.com/vela-platform/api-gateway/internal/middleware"
)

func TestAuthMiddleware_ValidToken(t *testing.T) {
	mockVerifier := NewMockVerifier()
	mockVerifier.Add("valid-token-42", "user-42", "user-42@test.com")

	mw := middleware.NewAuthMiddleware(mockVerifier)
	var capturedUserID string

	h := mw.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUserID = middleware.UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token-42")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if capturedUserID != "user-42" {
		t.Errorf("expected userID 'user-42', got '%s'", capturedUserID)
	}
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	mockVerifier := NewMockVerifier()

	mw := middleware.NewAuthMiddleware(mockVerifier)
	h := mw.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestAuthMiddleware_WrongSecret(t *testing.T) {
	mockVerifier := NewMockVerifier()

	mw := middleware.NewAuthMiddleware(mockVerifier)
	h := mw.Authenticate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	req.Header.Set("Authorization", "Bearer wrong-secret-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestProxy_ForwardedHeaders(t *testing.T) {
	var capturedFor, capturedHost, capturedProto string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedFor = r.Header.Get("X-Forwarded-For")
		capturedHost = r.Header.Get("X-Forwarded-Host")
		capturedProto = r.Header.Get("X-Forwarded-Proto")
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	d := discovery.NewStaticDiscovery(map[string]string{
		"test-svc": upstream.URL,
	})

	h := gateway.ReverseProxy(d, "test-svc")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test/endpoint", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	req.Host = "gateway.example.com"
	req.URL.Scheme = "https"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if capturedFor == "" {
		t.Error("expected X-Forwarded-For to be set")
	}
	if capturedHost != "gateway.example.com" {
		t.Errorf("expected X-Forwarded-Host 'gateway.example.com', got '%s'", capturedHost)
	}
	if capturedProto != "https" {
		t.Errorf("expected X-Forwarded-Proto 'https', got '%s'", capturedProto)
	}
}

func TestProxy_EndToEnd(t *testing.T) {
	var upstreamPath string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"ok"}`))
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	d := discovery.NewStaticDiscovery(map[string]string{
		"test-svc": upstream.URL,
	})

	mockVerifier := NewMockVerifier()
	mockVerifier.Add("test-token-for-e2e", "user-42", "user@test.com")

	r.Get("/api/health", handler.HealthCheck)
	r.Route("/api/v1/test", func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(mockVerifier).Authenticate)
		r.Use(middleware.NewRateLimiter(1000, 100).Limit)

		r.Get("/*", gateway.ReverseProxy(d, "test-svc"))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test/hello", nil)
	req.Header.Set("Authorization", "Bearer test-token-for-e2e")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if upstreamPath != "/test/hello" {
		t.Errorf("expected upstream path '/test/hello', got '%s'", upstreamPath)
	}

	if !strings.Contains(w.Body.String(), `"service":"ok"`) {
		t.Errorf("expected body to contain service ok, got '%s'", w.Body.String())
	}
}

func TestProxy_EndToEnd_UpstreamError(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"upstream failed"}`))
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	d := discovery.NewStaticDiscovery(map[string]string{
		"test-svc": upstream.URL,
	})

	mockVerifier := NewMockVerifier()
	mockVerifier.Add("test-token-err", "user-42", "user@test.com")

	r.Route("/api/v1/test", func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(mockVerifier).Authenticate)
		r.Get("/*", gateway.ReverseProxy(d, "test-svc"))
	})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test/hello", nil)
	req.Header.Set("Authorization", "Bearer test-token-err")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 from upstream, got %d", w.Code)
	}
}

func TestProxy_UpstreamServiceHeader(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	d := discovery.NewStaticDiscovery(map[string]string{
		"my-svc": upstream.URL,
	})

	h := gateway.ReverseProxy(d, "my-svc")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Header().Get("X-Upstream-Service") != "my-svc" {
		t.Errorf("expected X-Upstream-Service 'my-svc', got '%s'", w.Header().Get("X-Upstream-Service"))
	}
}

func TestFullRouter_HealthEndpoint(t *testing.T) {
	r := chi.NewRouter()
	r.Get("/api/health", handler.HealthCheck)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "ok") {
		t.Errorf("expected body to contain 'ok', got '%s'", w.Body.String())
	}
}

func TestFullRouter_NoAuthForHealth(t *testing.T) {
	mockVerifier := NewMockVerifier()
	r := chi.NewRouter()

	r.Get("/api/health", handler.HealthCheck)
	r.Route("/api/v1/protected", func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(mockVerifier).Authenticate)
		r.Get("/data", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
	})

	healthReq := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	healthW := httptest.NewRecorder()
	r.ServeHTTP(healthW, healthReq)
	if healthW.Code != http.StatusOK {
		t.Errorf("health endpoint should be accessible without auth, got %d", healthW.Code)
	}

	protectedReq := httptest.NewRequest(http.MethodGet, "/api/v1/protected/data", nil)
	protectedW := httptest.NewRecorder()
	r.ServeHTTP(protectedW, protectedReq)
	if protectedW.Code != http.StatusUnauthorized {
		t.Errorf("protected endpoint should require auth, got %d", protectedW.Code)
	}
}
