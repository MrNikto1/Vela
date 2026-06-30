package middleware

import (
	"net/http"
	"time"
)

type CacheMiddleware struct{}

func NewCacheMiddleware() *CacheMiddleware {
	return &CacheMiddleware{}
}

func (m *CacheMiddleware) Cache(ttl time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age="+itoa(int(ttl.Seconds())))
			next.ServeHTTP(w, r)
		})
	}
}
