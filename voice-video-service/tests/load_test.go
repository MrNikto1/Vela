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
	"github.com/go-chi/cors"

	"github.com/vela-platform/voice-video-service/internal/api/handlers"
	"github.com/vela-platform/voice-video-service/internal/api/middleware"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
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

func setupLoadRouter() (*chi.Mux, *MockCallRepository, *MockParticipantRepository, *MockUnitOfWork) {
	callRepo := &MockCallRepository{}
	participantRepo := &MockParticipantRepository{}
	turnRepo := &MockTURNRepository{}
	uow := &MockUnitOfWork{
		BeginFunc:  func(ctx context.Context) error { return nil },
		CommitFunc: func(ctx context.Context) error { return nil },
	}
	turnSvc := &MockTURNService{}
	signalSvc := &MockSignalingService{}
	cache := &MockCacheService{}

	callHandler := handlers.NewCallHandler(
		callRepo, participantRepo, turnRepo,
		turnSvc, signalSvc, uow, cache,
	)
	authMiddleware := middleware.NewAuthMiddleware(&MockAuthClient{
		VerifyTokenFunc: func(ctx context.Context, token string) (string, error) {
			return token, nil
		},
	})

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	r.Route("/api/v1/voice", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Post("/calls", callHandler.Create)
		r.Get("/channels/{channelId}/active", callHandler.GetActiveCall)
	})

	return r, callRepo, participantRepo, uow
}

func TestLoadCreateCall(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}
	router, _, _, uow := setupLoadRouter()
	uow.CommitFunc = func(ctx context.Context) error { return nil }
	uow.BeginFunc = func(ctx context.Context) error { return nil }

	body, _ := json.Marshal(map[string]string{"callType": "audio"})
	headers := map[string]string{"Authorization": "Bearer user123"}

	res := runLoadTest(router, "POST", "/api/v1/voice/calls", body, headers, 15, 30)
	res.name = "Create Call Load Test"
	printLoadResult(t, res)
}

func TestLoadGetActiveCall(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}
	router, callRepo, participantRepo, _ := setupLoadRouter()
	callRepo.GetActiveByChannelIDFunc = func(ctx context.Context, channelID string) (*entities.Call, error) {
		return &entities.Call{
			ID: "call_1", RoomID: "room_1",
			Status: entities.CallStatusActive,
		}, nil
	}
	participantRepo.ListByCallIDFunc = func(ctx context.Context, callID string) ([]*entities.CallParticipant, error) {
		return []*entities.CallParticipant{
			{UserID: "user123", Role: entities.RoleHost},
		}, nil
	}

	headers := map[string]string{"Authorization": "Bearer user123"}
	res := runLoadTest(router, "GET", "/api/v1/voice/channels/channel_1/active", nil, headers, 15, 30)
	res.name = "Get Active Call Load Test"
	printLoadResult(t, res)
}

func TestLoadMixedWorkload(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}
	router, callRepo, participantRepo, uow := setupLoadRouter()
	uow.CommitFunc = func(ctx context.Context) error { return nil }
	uow.BeginFunc = func(ctx context.Context) error { return nil }
	callRepo.GetActiveByChannelIDFunc = func(ctx context.Context, channelID string) (*entities.Call, error) {
		return &entities.Call{
			ID: "call_1", RoomID: "room_1",
			Status: entities.CallStatusActive,
		}, nil
	}
	participantRepo.ListByCallIDFunc = func(ctx context.Context, callID string) ([]*entities.CallParticipant, error) {
		return []*entities.CallParticipant{
			{UserID: "user123", Role: entities.RoleHost},
		}, nil
	}

	createBody, _ := json.Marshal(map[string]string{"callType": "audio"})
	createHeaders := map[string]string{"Authorization": "Bearer user123"}
	getHeaders := map[string]string{"Authorization": "Bearer user123"}

	var wg sync.WaitGroup
	start := time.Now()
	createRes := make(chan loadResult, 1)
	getRes := make(chan loadResult, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		createRes <- runLoadTest(router, "POST", "/api/v1/voice/calls", createBody, createHeaders, 15, 30)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		getRes <- runLoadTest(router, "GET", "/api/v1/voice/channels/channel_1/active", nil, getHeaders, 15, 30)
	}()

	wg.Wait()
	totalDur := time.Since(start)

	cr := <-createRes
	cr.name = "Mixed - Create Calls"
	printLoadResult(t, cr)

	gr := <-getRes
	gr.name = "Mixed - Get Active Calls"
	printLoadResult(t, gr)

	total := cr.total + gr.total
	t.Logf("\n=== Mixed Workload Summary ===")
	t.Logf("  Total: %d, Duration: %v, Rate: %.0f req/s", total, totalDur, float64(total)/totalDur.Seconds())
}
