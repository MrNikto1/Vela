package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type ChiMiddleware struct {
	red *REDMetrics
}

func NewChiMiddleware(reg *prometheus.Registry, opts Options) *ChiMiddleware {
	return &ChiMiddleware{
		red: NewREDMetrics(reg, opts),
	}
}

func (m *ChiMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := newResponseWriter(w)

		m.red.requestInFlight.Inc()
		defer m.red.requestInFlight.Dec()

		next.ServeHTTP(rw, r)

		m.red.Observe(r, rw, start)
	})
}
