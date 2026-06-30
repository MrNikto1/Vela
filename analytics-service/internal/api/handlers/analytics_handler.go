package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/vela-platform/analytics-service/internal/domain/entities"
	"github.com/vela-platform/analytics-service/internal/domain/interfaces"
)

type AnalyticsHandler struct {
	eventRepo      interfaces.AnalyticsEventRepository
	activityRepo   interfaces.UserActivityRepository
	channelRepo    interfaces.ChannelDailyActivityRepository
	userMetricRepo interfaces.UserDailyMetricRepository
	dailyMetricRepo interfaces.PlatformDailyMetricRepository
}

func NewAnalyticsHandler(
	eventRepo interfaces.AnalyticsEventRepository,
	activityRepo interfaces.UserActivityRepository,
	channelRepo interfaces.ChannelDailyActivityRepository,
	userMetricRepo interfaces.UserDailyMetricRepository,
	dailyMetricRepo interfaces.PlatformDailyMetricRepository,
) *AnalyticsHandler {
	return &AnalyticsHandler{
		eventRepo:       eventRepo,
		activityRepo:    activityRepo,
		channelRepo:     channelRepo,
		userMetricRepo:  userMetricRepo,
		dailyMetricRepo: dailyMetricRepo,
	}
}

type IngestEventRequest struct {
	Type      string                 `json:"type"`
	UserID    string                 `json:"user_id"`
	ChannelID *string                `json:"channel_id,omitempty"`
	GroupID   *string                `json:"group_id,omitempty"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

func (h *AnalyticsHandler) IngestEvent(w http.ResponseWriter, r *http.Request) {
	var req IngestEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	ts, err := time.Parse(time.RFC3339, req.Timestamp)
	if err != nil {
		http.Error(w, `{"error":"invalid timestamp format, use RFC3339"}`, http.StatusBadRequest)
		return
	}

	event := entities.NewAnalyticsEvent(
		uuid.New().String(),
		entities.EventType(req.Type),
		req.UserID,
		req.ChannelID,
		req.GroupID,
		req.Meta,
		ts,
	)

	if err := h.eventRepo.Create(r.Context(), event); err != nil {
		http.Error(w, `{"error":"failed to ingest event"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"id": event.ID})
}

func (h *AnalyticsHandler) GetEventByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, `{"error":"id is required"}`, http.StatusBadRequest)
		return
	}

	event, err := h.eventRepo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"event not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

func (h *AnalyticsHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	eventType := entities.EventType(r.URL.Query().Get("type"))
	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -7))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())
	limit := parseIntQuery(r.URL.Query().Get("limit"), 50)
	offset := parseIntQuery(r.URL.Query().Get("offset"), 0)

	events, err := h.eventRepo.ListByType(r.Context(), eventType, from, to, limit, offset)
	if err != nil {
		http.Error(w, `{"error":"failed to list events"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func (h *AnalyticsHandler) GetUserActivities(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		http.Error(w, `{"error":"user_id is required"}`, http.StatusBadRequest)
		return
	}

	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -7))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())
	limit := parseIntQuery(r.URL.Query().Get("limit"), 50)
	offset := parseIntQuery(r.URL.Query().Get("offset"), 0)

	activities, err := h.activityRepo.ListByUser(r.Context(), userID, from, to, limit, offset)
	if err != nil {
		http.Error(w, `{"error":"failed to list activities"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activities)
}

func (h *AnalyticsHandler) GetUserDailyMetrics(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		http.Error(w, `{"error":"user_id is required"}`, http.StatusBadRequest)
		return
	}

	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -30))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())

	metrics, err := h.userMetricRepo.ListByUser(r.Context(), userID, from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to list metrics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (h *AnalyticsHandler) GetChannelActivity(w http.ResponseWriter, r *http.Request) {
	channelID := chi.URLParam(r, "channelID")
	if channelID == "" {
		http.Error(w, `{"error":"channel_id is required"}`, http.StatusBadRequest)
		return
	}

	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -7))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())

	activities, err := h.channelRepo.ListByChannel(r.Context(), channelID, from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to list channel activities"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activities)
}

func (h *AnalyticsHandler) GetPlatformMetrics(w http.ResponseWriter, r *http.Request) {
	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -30))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())

	metrics, err := h.dailyMetricRepo.List(r.Context(), from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to list metrics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (h *AnalyticsHandler) GetLatestPlatformMetrics(w http.ResponseWriter, r *http.Request) {
	metric, err := h.dailyMetricRepo.GetLatest(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to get latest metrics"}`, http.StatusInternalServerError)
		return
	}
	if metric == nil {
		http.Error(w, `{"error":"no metrics available"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metric)
}
