package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/analytics-service/internal/api/handlers"
	"github.com/vela-platform/analytics-service/internal/api/middleware"
	"github.com/vela-platform/analytics-service/internal/domain/entities"
)

const testAPIKey = "test-api-key-12345"

type testFixtures struct {
	router      *chi.Mux
	mockEvent   *MockAnalyticsEventRepo
	mockAct     *MockUserActivityRepo
	mockChan    *MockChannelDailyActivityRepo
	mockUserMet *MockUserDailyMetricRepo
	mockDaily   *MockPlatformDailyMetricRepo
	mockWeekly  *MockPlatformWeeklyMetricRepo
	mockMonthly *MockPlatformMonthlyMetricRepo
}

func setupTest() *testFixtures {
	mockEvent := &MockAnalyticsEventRepo{}
	mockAct := &MockUserActivityRepo{}
	mockChan := &MockChannelDailyActivityRepo{}
	mockUserMet := &MockUserDailyMetricRepo{}
	mockDaily := &MockPlatformDailyMetricRepo{}
	mockWeekly := &MockPlatformWeeklyMetricRepo{}
	mockMonthly := &MockPlatformMonthlyMetricRepo{}

	analyticsHandler := handlers.NewAnalyticsHandler(mockEvent, mockAct, mockChan, mockUserMet, mockDaily)
	metricsHandler := handlers.NewMetricsHandler(mockDaily, mockWeekly, mockMonthly)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(testAPIKey)

	r := chi.NewRouter()
	r.Get("/api/health", healthHandler.Check)

	r.Route("/api/v1/analytics", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Post("/events/ingest", analyticsHandler.IngestEvent)
		r.Get("/events", analyticsHandler.ListEvents)
		r.Get("/events/{id}", analyticsHandler.GetEventByID)
		r.Get("/users/{userID}/activities", analyticsHandler.GetUserActivities)
		r.Get("/users/{userID}/metrics", analyticsHandler.GetUserDailyMetrics)
		r.Get("/channels/{channelID}/activity", analyticsHandler.GetChannelActivity)
	})

	r.Route("/api/v1/metrics", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Get("/dau", metricsHandler.GetDAU)
		r.Get("/wau", metricsHandler.GetWAU)
		r.Get("/mau", metricsHandler.GetMAU)
		r.Get("/global", metricsHandler.GetGlobalStats)
		r.Get("/platform/latest", analyticsHandler.GetLatestPlatformMetrics)
	})

	return &testFixtures{
		router:      r,
		mockEvent:   mockEvent,
		mockAct:     mockAct,
		mockChan:    mockChan,
		mockUserMet: mockUserMet,
		mockDaily:   mockDaily,
		mockWeekly:  mockWeekly,
		mockMonthly: mockMonthly,
	}
}

func request(router *chi.Mux, method, path, body, apiKey string) *httptest.ResponseRecorder {
	var reqBody io.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestHealthEndpoint(t *testing.T) {
	fx := setupTest()
	w := request(fx.router, http.MethodGet, "/api/health", "", "")

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status ok, got %s", body["status"])
	}
}

func TestIngestEventSuccess(t *testing.T) {
	fx := setupTest()
	fx.mockEvent.CreateFunc = func(ctx context.Context, event *entities.AnalyticsEvent) error {
		return nil
	}

	body := `{"type":"user.registered","user_id":"user-1","timestamp":"2024-01-15T10:00:00Z"}`
	w := request(fx.router, http.MethodPost, "/api/v1/analytics/events/ingest", body, testAPIKey)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["id"] == "" {
		t.Error("expected non-empty id in response")
	}
}

func TestIngestEventMissingAPIKey(t *testing.T) {
	fx := setupTest()

	body := `{"type":"user.registered","user_id":"user-1","timestamp":"2024-01-15T10:00:00Z"}`
	w := request(fx.router, http.MethodPost, "/api/v1/analytics/events/ingest", body, "")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestIngestEventInvalidAPIKey(t *testing.T) {
	fx := setupTest()

	body := `{"type":"user.registered","user_id":"user-1","timestamp":"2024-01-15T10:00:00Z"}`
	w := request(fx.router, http.MethodPost, "/api/v1/analytics/events/ingest", body, "wrong-key")

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestGetDAUSuccess(t *testing.T) {
	fx := setupTest()
	now := time.Now().Truncate(24 * time.Hour)
	fx.mockDaily.GetByDateFunc = func(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error) {
		return &entities.PlatformDailyMetric{
			ID:               "dau-1",
			Date:             now,
			DailyActiveUsers: 100,
			TotalMessages:    500,
			TotalCalls:       50,
			TotalFiles:       20,
			ActiveChannels:   10,
			CreatedAt:        time.Now().UTC(),
		}, nil
	}

	w := request(fx.router, http.MethodGet, "/api/v1/metrics/dau", "", testAPIKey)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["daily_active_users"] != float64(100) {
		t.Errorf("expected daily_active_users 100, got %v", resp["daily_active_users"])
	}
}

func TestGetWAUSuccess(t *testing.T) {
	fx := setupTest()
	fx.mockWeekly.GetByWeekFunc = func(ctx context.Context, weekStart time.Time) (*entities.PlatformWeeklyMetric, error) {
		return &entities.PlatformWeeklyMetric{
			ID:                "wau-1",
			WeekStart:         weekStart,
			WeekEnd:           weekStart.AddDate(0, 0, 7),
			WeeklyActiveUsers: 500,
			TotalMessages:     2500,
			CreatedAt:         time.Now().UTC(),
		}, nil
	}

	w := request(fx.router, http.MethodGet, "/api/v1/metrics/wau", "", testAPIKey)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp entities.PlatformWeeklyMetric
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.WeeklyActiveUsers != 500 {
		t.Errorf("expected WeeklyActiveUsers 500, got %d", resp.WeeklyActiveUsers)
	}
}

func TestGetMAUSuccess(t *testing.T) {
	fx := setupTest()
	fx.mockMonthly.GetByMonthFunc = func(ctx context.Context, monthStart time.Time) (*entities.PlatformMonthlyMetric, error) {
		return &entities.PlatformMonthlyMetric{
			ID:                 "mau-1",
			MonthStart:         monthStart,
			MonthEnd:           monthStart.AddDate(0, 1, 0),
			MonthlyActiveUsers: 2000,
			TotalMessages:      10000,
			CreatedAt:          time.Now().UTC(),
		}, nil
	}

	w := request(fx.router, http.MethodGet, "/api/v1/metrics/mau", "", testAPIKey)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp entities.PlatformMonthlyMetric
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.MonthlyActiveUsers != 2000 {
		t.Errorf("expected MonthlyActiveUsers 2000, got %d", resp.MonthlyActiveUsers)
	}
}

func TestGetGlobalStatsSuccess(t *testing.T) {
	fx := setupTest()
	fx.mockDaily.ListFunc = func(ctx context.Context, from, to time.Time) ([]*entities.PlatformDailyMetric, error) {
		return []*entities.PlatformDailyMetric{
			{ID: "d-1", DailyActiveUsers: 100, CreatedAt: time.Now().UTC()},
		}, nil
	}
	fx.mockWeekly.ListFunc = func(ctx context.Context, from, to time.Time) ([]*entities.PlatformWeeklyMetric, error) {
		return []*entities.PlatformWeeklyMetric{
			{ID: "w-1", WeeklyActiveUsers: 500, CreatedAt: time.Now().UTC()},
		}, nil
	}
	fx.mockMonthly.ListFunc = func(ctx context.Context, from, to time.Time) ([]*entities.PlatformMonthlyMetric, error) {
		return []*entities.PlatformMonthlyMetric{
			{ID: "m-1", MonthlyActiveUsers: 2000, CreatedAt: time.Now().UTC()},
		}, nil
	}

	w := request(fx.router, http.MethodGet, "/api/v1/metrics/global", "", testAPIKey)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["daily"] == nil {
		t.Error("expected daily metrics in response")
	}
	if resp["weekly"] == nil {
		t.Error("expected weekly metrics in response")
	}
	if resp["monthly"] == nil {
		t.Error("expected monthly metrics in response")
	}
}

func TestHealthEndpointReturnsJSON(t *testing.T) {
	fx := setupTest()
	w := request(fx.router, http.MethodGet, "/api/health", "", "")

	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
}

func TestAllAuthRoutesRejectWithoutKey(t *testing.T) {
	fx := setupTest()

	protectedRoutes := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/analytics/events/ingest", `{"type":"test","user_id":"u","timestamp":"2024-01-15T10:00:00Z"}`},
		{http.MethodGet, "/api/v1/analytics/events", ""},
		{http.MethodGet, "/api/v1/analytics/events/evt-1", ""},
		{http.MethodGet, "/api/v1/analytics/users/u/activities", ""},
		{http.MethodGet, "/api/v1/analytics/users/u/metrics", ""},
		{http.MethodGet, "/api/v1/analytics/channels/c/activity", ""},
		{http.MethodGet, "/api/v1/metrics/dau", ""},
		{http.MethodGet, "/api/v1/metrics/wau", ""},
		{http.MethodGet, "/api/v1/metrics/mau", ""},
		{http.MethodGet, "/api/v1/metrics/global", ""},
		{http.MethodGet, "/api/v1/metrics/platform/latest", ""},
	}

	for _, route := range protectedRoutes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			w := request(fx.router, route.method, route.path, route.body, "")
			if w.Code != http.StatusUnauthorized {
				t.Errorf("expected 401 for %s %s, got %d", route.method, route.path, w.Code)
			}
		})
	}
}

func TestAllAuthRoutesRejectWithWrongKey(t *testing.T) {
	fx := setupTest()

	protectedRoutes := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/analytics/events/ingest", `{"type":"test","user_id":"u","timestamp":"2024-01-15T10:00:00Z"}`},
		{http.MethodGet, "/api/v1/metrics/dau", ""},
	}

	for _, route := range protectedRoutes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			w := request(fx.router, route.method, route.path, route.body, "wrong-key")
			if w.Code != http.StatusUnauthorized {
				t.Errorf("expected 401 for %s %s, got %d", route.method, route.path, w.Code)
			}
		})
	}
}
