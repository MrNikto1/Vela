package tests

import (
	"bytes"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/api-gateway/internal/discovery"
	"github.com/vela-platform/api-gateway/internal/gateway"
	"github.com/vela-platform/api-gateway/internal/handler"
	"github.com/vela-platform/api-gateway/internal/middleware"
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

func TestHealthEndpoint_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	r := chi.NewRouter()
	r.Get("/api/health", handler.HealthCheck)

	res := runLoadTest(r, "GET", "/api/health", nil, nil, 10, 30)
	res.name = "Health Endpoint Load Test"
	printLoadResult(t, res)
}

func TestProxy_Load(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"ok"}`))
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	d := discovery.NewStaticDiscovery(map[string]string{
		"test-svc": upstream.URL,
	})

	mockVerifier := NewMockVerifier()
	mockVerifier.Add("load-test-token", "user-42", "user@test.com")

	r.Route("/api/v1/test", func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(mockVerifier).Authenticate)
		r.Get("/*", gateway.ReverseProxy(d, "test-svc"))
	})

	headers := map[string]string{"Authorization": "Bearer load-test-token"}

	res := runLoadTest(r, "GET", "/api/v1/test/endpoint", nil, headers, 10, 30)
	res.name = "Proxy Load Test"
	printLoadResult(t, res)
}

func TestGateway_MixedLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load test in short mode")
	}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"ok"}`))
	}))
	defer upstream.Close()

	r := chi.NewRouter()
	d := discovery.NewStaticDiscovery(map[string]string{
		"test-svc": upstream.URL,
	})

	mixedVerifier := NewMockVerifier()
	mixedVerifier.Add("mixed-load-token", "user-42", "user@test.com")

	r.Get("/api/health", handler.HealthCheck)
	r.Route("/api/v1/test", func(r chi.Router) {
		r.Use(middleware.NewAuthMiddleware(mixedVerifier).Authenticate)
		r.Get("/*", gateway.ReverseProxy(d, "test-svc"))
	})

	proxyHeaders := map[string]string{"Authorization": "Bearer mixed-load-token"}

	type operation struct {
		method  string
		path    string
		body    []byte
		headers map[string]string
	}

	ops := []operation{
		{"GET", "/api/health", nil, nil},
		{"GET", "/api/v1/test/endpoint", nil, proxyHeaders},
	}

	var wg sync.WaitGroup
	statsCh := make(chan loadStat, 10*30)
	start := time.Now()

	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(workerID)))
			for i := 0; i < 30; i++ {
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
	res.name = "Gateway Mixed Load Test"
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
