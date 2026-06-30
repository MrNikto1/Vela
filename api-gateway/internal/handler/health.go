package handler

import (
	"encoding/json"
	"net/http"

	"github.com/vela-platform/api-gateway/internal/discovery"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func ReadinessCheck(discoverer *discovery.StaticDiscovery) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		services := discoverer.All()

		status := make(map[string]string)
		allHealthy := true

		for name, addr := range services {
			resp, err := http.Get(addr + "/api/health")
			if err != nil || resp.StatusCode != http.StatusOK {
				status[name] = "unhealthy"
				allHealthy = false
				if resp != nil {
					resp.Body.Close()
				}
			} else {
				status[name] = "healthy"
				resp.Body.Close()
			}
		}

		response := map[string]interface{}{
			"status":   "ok",
			"healthy":  allHealthy,
			"services": status,
		}

		w.Header().Set("Content-Type", "application/json")
		if !allHealthy {
			w.WriteHeader(http.StatusServiceUnavailable)
			response["status"] = "degraded"
		}
		json.NewEncoder(w).Encode(response)
	}
}
