package middleware

import (
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	requestsPerMin int
	burst          int
	mu             sync.Mutex
	visitors       map[string]*visitor
}

type visitor struct {
	tokens   int
	lastSeen time.Time
}

func NewRateLimiter(requestsPerMin, burst int) *RateLimiter {
	rl := &RateLimiter{
		requestsPerMin: requestsPerMin,
		burst:          burst,
		visitors:       make(map[string]*visitor),
	}

	go rl.cleanup()

	return rl
}

func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr

		rl.mu.Lock()
		v, exists := rl.visitors[ip]
		if !exists {
			v = &visitor{tokens: rl.burst, lastSeen: time.Now()}
			rl.visitors[ip] = v
		}

		now := time.Now()
		elapsed := now.Sub(v.lastSeen)
		v.lastSeen = now

		refill := int(elapsed.Seconds() * float64(rl.requestsPerMin) / 60)
		v.tokens = min(v.tokens+refill, rl.burst)

		if v.tokens <= 0 {
			rl.mu.Unlock()
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"error":"Too Many Requests","message":"Rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}

		v.tokens--
		rl.mu.Unlock()

		w.Header().Set("X-RateLimit-Remaining", itoa(v.tokens))
		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastSeen) > 10*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
