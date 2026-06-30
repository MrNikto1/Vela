package tests

import (
	"bytes"
	"context"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/user-profile-service/internal/api/handlers"
	"github.com/vela-platform/user-profile-service/internal/api/middleware"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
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

func setupLoadRouter() (*chi.Mux, *MockUserProfileRepo) {
	profileRepo := &MockUserProfileRepo{}
	privacyRepo := &MockPrivacySettingsRepo{}
	friendRepo := &MockFriendRepo{}

	profileHandler := handlers.NewProfileHandler(profileRepo)
	privacyHandler := handlers.NewPrivacyHandler(privacyRepo)
	friendHandler := handlers.NewFriendHandler(friendRepo)
	healthHandler := handlers.NewHealthHandler()
	auth := middleware.NewAuthMiddleware("test-secret")

	r := chi.NewRouter()

	r.Get("/api/health", healthHandler.Check)

	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticate)

		r.Get("/api/v1/users/me", profileHandler.GetMe)
		r.Patch("/api/v1/users/me", profileHandler.UpdateMe)
		r.Get("/api/v1/users/me/privacy", privacyHandler.GetSettings)
		r.Put("/api/v1/users/me/privacy", privacyHandler.UpdateSettings)
		r.Get("/api/v1/users/me/friends", friendHandler.List)
		r.Post("/api/v1/users/me/friends", friendHandler.Add)
		r.Get("/api/v1/users/me/friends/requests", friendHandler.ListRequests)
		r.Post("/api/v1/users/me/friends/{friendId}", friendHandler.HandleRequest)
		r.Delete("/api/v1/users/me/friends/{friendId}", friendHandler.Remove)
		r.Get("/api/v1/users/search", profileHandler.Search)
		r.Get("/api/v1/users/{id}", profileHandler.GetByID)
	})

	return r, profileRepo
}

func TestGetMe_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	r, profileRepo := setupLoadRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "loaduser", DisplayName: "Load User",
			Bio: "load test", AvatarURL: "https://example.com/avatar.png",
			Language: "en", Timezone: "UTC", Theme: "light",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}

	headers := map[string]string{"Authorization": "Bearer user-123"}

	res := runLoadTest(r, "GET", "/api/v1/users/me", nil, headers, 20, 50)
	res.name = "Get Me Load Test"
	printLoadResult(t, res)
}

func TestUpdateMe_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	r, profileRepo := setupLoadRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "loaduser", DisplayName: "Load User",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			Language: "en", Timezone: "UTC", Theme: "light",
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}
	profileRepo.UpdateFunc = func(ctx context.Context, _ *entities.UserProfile) error {
		return nil
	}

	body := []byte(`{"display_name":"Updated Name","bio":"Updated bio"}`)
	headers := map[string]string{"Authorization": "Bearer user-123"}

	res := runLoadTest(r, "PATCH", "/api/v1/users/me", body, headers, 20, 50)
	res.name = "Update Me Load Test"
	printLoadResult(t, res)
}

func TestProfile_MixedLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	r, profileRepo := setupLoadRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "loaduser", DisplayName: "Load User",
			Bio: "load test", AvatarURL: "https://example.com/avatar.png",
			Language: "en", Timezone: "UTC", Theme: "light",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}
	profileRepo.UpdateFunc = func(ctx context.Context, _ *entities.UserProfile) error {
		return nil
	}

	getHeaders := map[string]string{"Authorization": "Bearer user-123"}
	patchBody := []byte(`{"display_name":"Updated Name","bio":"Updated bio"}`)
	patchHeaders := map[string]string{"Authorization": "Bearer user-123"}

	type operation struct {
		method  string
		path    string
		body    []byte
		headers map[string]string
	}

	ops := []operation{
		{"GET", "/api/v1/users/me", nil, getHeaders},
		{"PATCH", "/api/v1/users/me", patchBody, patchHeaders},
	}

	var wg sync.WaitGroup
	statsCh := make(chan loadStat, 20*50)
	start := time.Now()

	for w := 0; w < 20; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(workerID)))
			for i := 0; i < 50; i++ {
				op := ops[rng.Intn(len(ops))]
				req := httptest.NewRequest(op.method, op.path, bytes.NewReader(op.body))
				req.Header.Set("Content-Type", "application/json")
				for k, v := range op.headers {
					req.Header.Set(k, v)
				}
				reqStart := time.Now()
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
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
	res.total = len(stats)
	res.totalDur = totalDur
	res.name = "Profile Mixed Load Test"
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
