package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/vela-platform/auth-service/internal/domain/entities"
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

func TestRegister_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	f := newTestFixture()
	f.Mocks.UserRepo.ExistsByEmailFunc = func(_ context.Context, email string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.ExistsByUsernameFunc = func(_ context.Context, username string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.CreateFunc = func(_ context.Context, user *entities.User) error {
		user.ID = "user-123"
		return nil
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body, _ := json.Marshal(map[string]string{
		"email":    "load@test.com",
		"password": "password123",
		"username": "loaduser",
	})

	res := runLoadTest(f.Router, "POST", "/api/v1/auth/register", body, nil, 20, 50)
	res.name = "Register Load Test"
	printLoadResult(t, res)
}

func TestLogin_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	f := newTestFixture()
	f.Mocks.UserRepo.GetByEmailFunc = func(_ context.Context, email string) (*entities.User, error) {
		user := entities.NewUser(email, "loaduser", "Load User", "hashed-password", entities.UserTypeUser)
		user.ID = "user-123"
		return user, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return true
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body, _ := json.Marshal(map[string]string{
		"email":    "load@test.com",
		"password": "password123",
	})

	res := runLoadTest(f.Router, "POST", "/api/v1/auth/login", body, nil, 20, 50)
	res.name = "Login Load Test"
	printLoadResult(t, res)
}

func TestRefreshToken_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	f := newTestFixture()
	now := time.Now().UTC()
	f.Mocks.RefreshRepo.GetByTokenFunc = func(_ context.Context, token string) (*entities.RefreshToken, error) {
		return &entities.RefreshToken{
			ID:        "rt-123",
			UserID:    "user-123",
			Token:     token,
			ExpiresAt: now.Add(24 * time.Hour),
			CreatedAt: now,
			IsRevoked: false,
		}, nil
	}
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("load@test.com", "loaduser", "Load User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body, _ := json.Marshal(map[string]string{"token": "load-refresh-token"})

	res := runLoadTest(f.Router, "POST", "/api/v1/auth/refresh", body, nil, 20, 50)
	res.name = "Refresh Token Load Test"
	printLoadResult(t, res)
}

func TestGetProfile_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	f := newTestFixture()
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("load@test.com", "loaduser", "Load User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}

	headers := map[string]string{"Authorization": "Bearer user-123"}

	res := runLoadTest(f.Router, "GET", "/api/v1/users/me/", nil, headers, 20, 50)
	res.name = "Get Profile Load Test"
	printLoadResult(t, res)
}

func TestAuth_MixedLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	f := newTestFixture()
	now := time.Now().UTC()

	f.Mocks.UserRepo.ExistsByEmailFunc = func(_ context.Context, email string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.ExistsByUsernameFunc = func(_ context.Context, username string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.CreateFunc = func(_ context.Context, user *entities.User) error {
		user.ID = "user-123"
		return nil
	}
	f.Mocks.UserRepo.GetByEmailFunc = func(_ context.Context, email string) (*entities.User, error) {
		user := entities.NewUser(email, "loaduser", "Load User", "hashed-password", entities.UserTypeUser)
		user.ID = "user-123"
		return user, nil
	}
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("load@test.com", "loaduser", "Load User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return true
	}
	f.Mocks.RefreshRepo.GetByTokenFunc = func(_ context.Context, token string) (*entities.RefreshToken, error) {
		return &entities.RefreshToken{
			ID:        "rt-123",
			UserID:    "user-123",
			Token:     token,
			ExpiresAt: now.Add(24 * time.Hour),
			CreatedAt: now,
			IsRevoked: false,
		}, nil
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	registerBody, _ := json.Marshal(map[string]string{
		"email":    "load@test.com",
		"password": "password123",
		"username": "loaduser",
	})
	loginBody, _ := json.Marshal(map[string]string{
		"email":    "load@test.com",
		"password": "password123",
	})
	refreshBody, _ := json.Marshal(map[string]string{"token": "load-refresh-token"})

	type operation struct {
		method  string
		path    string
		body    []byte
		headers map[string]string
	}

	ops := []operation{
		{"POST", "/api/v1/auth/register", registerBody, nil},
		{"POST", "/api/v1/auth/login", loginBody, nil},
		{"POST", "/api/v1/auth/refresh", refreshBody, nil},
		{"GET", "/api/v1/users/me/", nil, map[string]string{"Authorization": "Bearer user-123"}},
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
				f.Router.ServeHTTP(w, req)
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
	res.name = "Auth Mixed Load Test"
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
