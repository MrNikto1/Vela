package metrics

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

type GinMiddleware struct {
	red *REDMetrics
}

func NewGinMiddleware(reg *prometheus.Registry, opts Options) *GinMiddleware {
	return &GinMiddleware{
		red: NewREDMetrics(reg, opts),
	}
}

func (m *GinMiddleware) Wrap() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		m.red.requestInFlight.Inc()
		defer m.red.requestInFlight.Dec()

		c.Next()

		rw := &ginResponseWriter{
			statusCode: c.Writer.Status(),
			bytes:      c.Writer.Size(),
		}

		req := c.Request
		statusCode := rw.statusCode
		statusFamily := statusCodeClass(statusCode)
		endpoint := extractEndpoint(req)
		method := req.Method

		m.red.requestsTotal.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Inc()
		m.red.requestDuration.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(time.Since(start).Seconds())
		m.red.requestBytes.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(float64(req.ContentLength))
		m.red.responseBytes.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(float64(rw.bytes))

		if statusCode >= 400 {
			m.red.errorsTotal.WithLabelValues(method, endpoint, statusFamily).Inc()
		}
	}
}

type ginResponseWriter struct {
	statusCode int
	bytes      int
}
