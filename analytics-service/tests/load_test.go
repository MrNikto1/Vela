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

	"github.com/vela-platform/analytics-service/internal/api/handlers"
	"github.com/vela-platform/analytics-service/internal/api/middleware"
	"github.com/vela-platform/analytics-service/internal/domain/entities"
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

func setupLoadRouter() *chi.Mux {
	mockEvent := &MockAnalyticsEventRepo{
		CreateFunc: func(ctx context.Context, event *entities.AnalyticsEvent) error {
			return nil
		},
	}
	mockAct := &MockUserActivityRepo{}
	mockChan := &MockChannelDailyActivityRepo{}
	mockUserMet := &MockUserDailyMetricRepo{}
	mockDaily := &MockPlatformDailyMetricRepo{
		GetByDateFunc: func(ctx context.Context, date time.Time) (*entities.PlatformDailyMetric, error) {
			return &entities.PlatformDailyMetric{
				ID:               "dau-1",
				Date:             time.Now().Truncate(24 * time.Hour),
				DailyActiveUsers: 100,
				TotalMessages:    500,
				TotalCalls:       50,
				TotalFiles:       20,
				ActiveChannels:   10,
				CreatedAt:        time.Now().UTC(),
			}, nil
		},
	}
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

	return r
}

func TestLoadAnalyticsEventIngest(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router := setupLoadRouter()
	body, _ := json.Marshal(map[string]interface{}{
		"type":      "user.registered",
		"user_id":   "user-1",
		"timestamp": "2024-01-15T10:00:00Z",
	})
	headers := map[string]string{"X-API-Key": testAPIKey}

	res := runLoadTest(router, http.MethodPost, "/api/v1/analytics/events/ingest", body, headers, loadConcurrency, loadRequests)
	res.name = "Event Ingest"
	printLoadResult(t, res)
}

func TestLoadMetricsDAU(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router := setupLoadRouter()
	headers := map[string]string{"X-API-Key": testAPIKey}

	res := runLoadTest(router, http.MethodGet, "/api/v1/metrics/dau", nil, headers, loadConcurrency, loadRequests)
	res.name = "Metrics DAU"
	printLoadResult(t, res)
}

func TestLoadAnalyticsMixedWorkload(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	router := setupLoadRouter()
	headers := map[string]string{"X-API-Key": testAPIKey}

	ingestBody, _ := json.Marshal(map[string]interface{}{
		"type":      "user.registered",
		"user_id":   "user-1",
		"timestamp": "2024-01-15T10:00:00Z",
	})

	endpoints := []struct {
		method string
		path   string
		body   []byte
	}{
		{http.MethodPost, "/api/v1/analytics/events/ingest", ingestBody},
		{http.MethodGet, "/api/v1/metrics/dau", nil},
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
