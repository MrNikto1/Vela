package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	namespace = "vela"
)

type Options struct {
	ServiceName string
	Subsystem   string
}

func MustRegister(opts Options) *prometheus.Registry {
	reg := prometheus.NewRegistry()

	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	buildInfo := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: namespace,
		Subsystem: opts.Subsystem,
		Name:      "build_info",
		Help:      "Build information",
		ConstLabels: prometheus.Labels{
			"service": opts.ServiceName,
		},
	})
	buildInfo.Set(1)
	reg.MustRegister(buildInfo)

	return reg
}

func MetricsHandler(reg *prometheus.Registry) http.Handler {
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
}

type REDMetrics struct {
	requestsTotal    *prometheus.CounterVec
	requestDuration  *prometheus.HistogramVec
	requestInFlight  prometheus.Gauge
	requestBytes     *prometheus.HistogramVec
	responseBytes    *prometheus.HistogramVec
	errorsTotal      *prometheus.CounterVec
}

func NewREDMetrics(reg *prometheus.Registry, opts Options) *REDMetrics {
	constLabels := prometheus.Labels{"service": opts.ServiceName}
	labels := []string{"method", "endpoint", "status_code"}

	m := &REDMetrics{
		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_requests_total",
			Help:        "Total number of HTTP requests",
			ConstLabels: constLabels,
		}, labels),

		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_request_duration_seconds",
			Help:        "HTTP request latency in seconds",
			Buckets:     prometheus.DefBuckets,
			ConstLabels: constLabels,
		}, labels),

		requestInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_requests_in_flight",
			Help:        "Current number of in-flight HTTP requests",
			ConstLabels: constLabels,
		}),

		requestBytes: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_request_size_bytes",
			Help:        "HTTP request size in bytes",
			Buckets:     prometheus.ExponentialBuckets(64, 2, 10),
			ConstLabels: constLabels,
		}, labels),

		responseBytes: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_response_size_bytes",
			Help:        "HTTP response size in bytes",
			Buckets:     prometheus.ExponentialBuckets(64, 2, 10),
			ConstLabels: constLabels,
		}, labels),

		errorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace:   namespace,
			Subsystem:   opts.Subsystem,
			Name:        "http_errors_total",
			Help:        "Total number of HTTP errors by status code family",
			ConstLabels: constLabels,
		}, []string{"method", "endpoint", "status_family"}),
	}

	reg.MustRegister(
		m.requestsTotal,
		m.requestDuration,
		m.requestInFlight,
		m.requestBytes,
		m.responseBytes,
		m.errorsTotal,
	)

	return m
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	bytes      int
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.bytes += n
	return n, err
}

func (m *REDMetrics) Observe(r *http.Request, rw *responseWriter, started time.Time) {
	statusCode := rw.statusCode
	statusFamily := statusCodeClass(statusCode)
	endpoint := extractEndpoint(r)
	method := r.Method

	m.requestsTotal.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Inc()
	m.requestDuration.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(time.Since(started).Seconds())
	m.requestBytes.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(float64(r.ContentLength))
	m.responseBytes.WithLabelValues(method, endpoint, http.StatusText(statusCode)).Observe(float64(rw.bytes))

	if statusCode >= 400 {
		m.errorsTotal.WithLabelValues(method, endpoint, statusFamily).Inc()
	}
}

func statusCodeClass(code int) string {
	switch {
	case code < 200:
		return "1xx"
	case code < 300:
		return "2xx"
	case code < 400:
		return "3xx"
	case code < 500:
		return "4xx"
	default:
		return "5xx"
	}
}

func extractEndpoint(r *http.Request) string {
	if r.URL != nil {
		return r.URL.Path
	}
	return "/unknown"
}
