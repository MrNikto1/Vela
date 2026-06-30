package gateway

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/vela-platform/api-gateway/internal/discovery"
)

type ProxyConfig struct {
	FlushInterval time.Duration
}

func DefaultProxyConfig() ProxyConfig {
	return ProxyConfig{
		FlushInterval: 50 * time.Millisecond,
	}
}

func ReverseProxy(discoverer *discovery.StaticDiscovery, serviceName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		addr, err := discoverer.Resolve(serviceName)
		if err != nil {
			log.Printf("[Gateway] Service %s not found", serviceName)
			http.Error(w, `{"error":"Service Unavailable","message":"Service not found"}`, http.StatusServiceUnavailable)
			return
		}

		targetURL, err := url.Parse(addr)
		if err != nil {
			log.Printf("[Gateway] Invalid target URL %s: %v", addr, err)
			http.Error(w, `{"error":"Internal Server Error"}`, http.StatusInternalServerError)
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(targetURL)
		proxy.FlushInterval = 50 * time.Millisecond

		originalDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			originalDirector(req)

			req.Host = targetURL.Host

			if req.Header.Get("X-Forwarded-For") == "" {
				req.Header.Set("X-Forwarded-For", r.RemoteAddr)
			}
			req.Header.Set("X-Forwarded-Host", r.Host)
			req.Header.Set("X-Forwarded-Proto", r.URL.Scheme)

			if req.Header.Get("X-Request-ID") == "" {
				req.Header.Set("X-Request-ID", r.Header.Get("X-Request-ID"))
			}
		}

		proxy.ErrorHandler = func(w http.ResponseWriter, req *http.Request, err error) {
			log.Printf("[Gateway] Proxy error for %s -> %s: %v", serviceName, req.URL.String(), err)
			http.Error(w, `{"error":"Bad Gateway","message":"Upstream service error"}`, http.StatusBadGateway)
		}

		proxy.ModifyResponse = func(res *http.Response) error {
			res.Header.Set("X-Upstream-Service", serviceName)
			return nil
		}

		proxy.ServeHTTP(w, r)
	}
}
