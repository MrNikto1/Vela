package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/vela-platform/config-service/internal/api/requests"
	"github.com/vela-platform/config-service/internal/api/responses"
	"github.com/vela-platform/config-service/internal/domain/entities"
	domainerrors "github.com/vela-platform/config-service/internal/domain/errors"
	"github.com/vela-platform/config-service/internal/domain/interfaces"
)

type ConfigHandler struct {
	store interfaces.ConfigRepository
}

func NewConfigHandler(store interfaces.ConfigRepository) *ConfigHandler {
	return &ConfigHandler{store: store}
}

func respondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *ConfigHandler) Health(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ConfigHandler) ListInstances(w http.ResponseWriter, r *http.Request) {
	instances, err := h.store.GetInstances(r.Context())
	if err != nil {
		respondJSON(w, http.StatusInternalServerError, responses.Err(err.Error()))
		return
	}
	respondJSON(w, http.StatusOK, responses.OK(instances))
}

func (h *ConfigHandler) GetInstance(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	instance, err := h.store.GetInstance(r.Context(), name)
	if err != nil {
		if _, ok := err.(domainerrors.NotFoundError); ok {
			respondJSON(w, http.StatusNotFound, responses.Err(err.Error()))
			return
		}
		respondJSON(w, http.StatusInternalServerError, responses.Err(err.Error()))
		return
	}
	respondJSON(w, http.StatusOK, responses.OK(instance))
}

func (h *ConfigHandler) UpsertInstance(w http.ResponseWriter, r *http.Request) {
	var req requests.CreateInstanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, responses.Err("invalid request body"))
		return
	}
	instance, err := entities.NewServiceInstance(entities.ServiceInstanceParams{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Version:     req.Version,
		Host:        req.Host,
		Port:        req.Port,
		Protocol:    entities.Protocol(req.Protocol),
		HealthPath:  req.HealthPath,
		Metadata:    req.Metadata,
		Enabled:     req.Enabled,
	})
	if err != nil {
		respondJSON(w, http.StatusBadRequest, responses.Err(err.Error()))
		return
	}
	if err := h.store.UpsertInstance(r.Context(), instance); err != nil {
		respondJSON(w, http.StatusInternalServerError, responses.Err(err.Error()))
		return
	}
	respondJSON(w, http.StatusOK, responses.Created(instance))
}

func (h *ConfigHandler) DeleteInstance(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if err := h.store.DeleteInstance(r.Context(), name); err != nil {
		respondJSON(w, http.StatusInternalServerError, responses.Err(err.Error()))
		return
	}
	respondJSON(w, http.StatusOK, responses.Deleted())
}

type contextKey string

const (
	UserEmailKey contextKey = "userEmail"
)

func (h *ConfigHandler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		email := r.Header.Get("X-User-Email")
		if email != "" {
			ctx := context.WithValue(r.Context(), UserEmailKey, email)
			r = r.WithContext(ctx)
		}
		if r.Header.Get("Authorization") == "" && email == "" {
			respondJSON(w, http.StatusUnauthorized, responses.Err("missing authorization"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
