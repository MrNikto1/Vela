package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/notification-service/internal/api/handlers"
	"github.com/vela-platform/notification-service/internal/api/middleware"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

type loadStat struct {
	duration time.Duration
	success  bool
}

type loadResult struct {
	name       string
	total      int
	success    int
	failed     int
	minDur     time.Duration
	maxDur     time.Duration
	avgDur     time.Duration
	p50Dur     time.Duration
	p95Dur     time.Duration
	p99Dur     time.Duration
	totalDur   time.Duration
}

func runLoadTest(handler http.Handler, method, path string, body []byte, headers map[string]string, concurrency, requestsPerWorker int) loadResult {
	var wg sync.WaitGroup
	statsCh := make(chan loadStat, concurrency*requestsPerWorker)
	start := time.Now()

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < requestsPerWorker; i++ {
				req := httptest.NewRequest(method, path, bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				for k, v := range headers {
					req.Header.Set(k, v)
				}
				reqStart := time.Now()
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				statsCh <- loadStat{
					duration: time.Since(reqStart),
					success:  w.Code >= 200 && w.Code < 500,
				}
			}
		}()
	}

	wg.Wait()
	close(statsCh)
	totalDur := time.Since(start)

	var stats []loadStat
	for s := range statsCh {
		stats = append(stats, s)
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].duration < stats[j].duration
	})

	var res loadResult
	res.total = len(stats)
	res.totalDur = totalDur
	if res.total > 0 {
		res.minDur = stats[0].duration
		res.maxDur = stats[len(stats)-1].duration
		sum := time.Duration(0)
		for _, s := range stats {
			sum += s.duration
			if s.success {
				res.success++
			} else {
				res.failed++
			}
		}
		res.avgDur = sum / time.Duration(len(stats))
		res.p50Dur = stats[len(stats)*50/100].duration
		res.p95Dur = stats[len(stats)*95/100].duration
		res.p99Dur = stats[len(stats)*99/100].duration
	}

	return res
}

func printLoadResult(t *testing.T, res loadResult) {
	t.Logf("\n=== %s ===", res.name)
	t.Logf("  Total requests: %d", res.total)
	t.Logf("  Success: %d, Failed: %d (%.1f%%)", res.success, res.failed, float64(res.failed)/float64(res.total)*100)
	t.Logf("  Total duration: %v", res.totalDur)
	t.Logf("  Request rate: %.0f req/s", float64(res.total)/res.totalDur.Seconds())
	t.Logf("  Latency:")
	t.Logf("    Min:    %v", res.minDur)
	t.Logf("    Avg:    %v", res.avgDur)
	t.Logf("    Max:    %v", res.maxDur)
	t.Logf("    P50:    %v", res.p50Dur)
	t.Logf("    P95:    %v", res.p95Dur)
	t.Logf("    P99:    %v", res.p99Dur)
}

const (
	loadConcurrency = 20
	loadRequests    = 50
)

func setupLoadRouter() (*chi.Mux, *MockNotificationRepo, *MockPreferenceRepo) {
	notifRepo := &MockNotificationRepo{
		CreateFunc: func(ctx context.Context, n *entities.Notification) error {
			return nil
		},
		ListByUserIDFunc: func(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
			now := time.Now().UTC()
			n := entities.NewNotification(userID, "Test Title", "Test Body", entities.ChannelInApp, "test_event")
			n.ID = "notif_1"
			n.CreatedAt = now
			return []*entities.Notification{n}, nil
		},
		CountUnreadByUserIDFunc: func(ctx context.Context, userID string) (int, error) {
			return 5, nil
		},
	}
	prefRepo := &MockPreferenceRepo{
		GetByUserIDFunc: func(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
			return entities.NewNotificationPreference(userID), nil
		},
	}
	inAppSvc := &MockInAppService{}
	uow := &MockUnitOfWork{}
	cache := &MockCacheService{}

	notifHandler := handlers.NewNotificationHandler(notifRepo, prefRepo, inAppSvc, uow, cache)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware("test-secret")
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	r := chi.NewRouter()
	r.Use(errorMiddleware.Handle)
	r.Get("/api/health", healthHandler.Check)
	r.Route("/api/v1/notifications", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Post("/", notifHandler.List)
		r.Get("/", notifHandler.List)
		r.Put("/preferences", notifHandler.UpdatePreferences)
		r.Get("/preferences", notifHandler.GetPreferences)
		r.Post("/{id}/read", notifHandler.MarkAsRead)
		r.Post("/read-all", notifHandler.MarkAllAsRead)
	})

	return r, notifRepo, prefRepo
}

func TestLoadCreateNotification(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router, _, _ := setupLoadRouter()
	body, _ := json.Marshal(map[string]interface{}{
		"user_id":    "user-1",
		"title":      "Test Notification",
		"body":       "This is a test notification body",
		"channel":    "in_app",
		"event_type": "test_event",
	})
	headers := map[string]string{"Authorization": "Bearer user-1"}

	res := runLoadTest(router, http.MethodPost, "/api/v1/notifications", body, headers, loadConcurrency, loadRequests)
	res.name = "Create Notification"
	printLoadResult(t, res)
}

func TestLoadListNotifications(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router, _, _ := setupLoadRouter()
	headers := map[string]string{"Authorization": "Bearer user-1"}

	res := runLoadTest(router, http.MethodGet, "/api/v1/notifications/?limit=20&offset=0", nil, headers, loadConcurrency, loadRequests)
	res.name = "List Notifications"
	printLoadResult(t, res)
}

func TestLoadGetPreferences(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router, _, _ := setupLoadRouter()
	headers := map[string]string{"Authorization": "Bearer user-1"}

	res := runLoadTest(router, http.MethodGet, "/api/v1/notifications/preferences", nil, headers, loadConcurrency, loadRequests)
	res.name = "Get Preferences"
	printLoadResult(t, res)
}

func TestLoadNotificationMixedWorkload(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router, _, _ := setupLoadRouter()
	headers := map[string]string{"Authorization": "Bearer user-1"}

	createBody, _ := json.Marshal(map[string]interface{}{
		"user_id":    "user-1",
		"title":      "Test Notification",
		"body":       "This is a test notification body",
		"channel":    "in_app",
		"event_type": "test_event",
	})

	endpoints := []struct {
		method string
		path   string
		body   []byte
	}{
		{http.MethodPost, "/api/v1/notifications", createBody},
		{http.MethodGet, "/api/v1/notifications/?limit=20&offset=0", nil},
		{http.MethodGet, "/api/v1/notifications/preferences", nil},
	}

	var wg sync.WaitGroup
	statsCh := make(chan loadStat, loadConcurrency*loadRequests*len(endpoints))
	start := time.Now()

	for w := 0; w < loadConcurrency; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < loadRequests; i++ {
				ep := endpoints[(workerID+i)%len(endpoints)]
				req := httptest.NewRequest(ep.method, ep.path, bytes.NewReader(ep.body))
				req.Header.Set("Content-Type", "application/json")
				for k, v := range headers {
					req.Header.Set(k, v)
				}
				reqStart := time.Now()
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)
				statsCh <- loadStat{
					duration: time.Since(reqStart),
					success:  w.Code >= 200 && w.Code < 500,
				}
			}
		}(w)
	}

	wg.Wait()
	close(statsCh)
	totalDur := time.Since(start)

	var stats []loadStat
	for s := range statsCh {
		stats = append(stats, s)
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].duration < stats[j].duration
	})

	var res loadResult
	res.name = "Mixed Workload"
	res.total = len(stats)
	res.totalDur = totalDur
	if res.total > 0 {
		res.minDur = stats[0].duration
		res.maxDur = stats[len(stats)-1].duration
		sum := time.Duration(0)
		for _, s := range stats {
			sum += s.duration
			if s.success {
				res.success++
			} else {
				res.failed++
			}
		}
		res.avgDur = sum / time.Duration(len(stats))
		res.p50Dur = stats[len(stats)*50/100].duration
		res.p95Dur = stats[len(stats)*95/100].duration
		res.p99Dur = stats[len(stats)*99/100].duration
	}

	printLoadResult(t, res)
}
