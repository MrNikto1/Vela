package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/vela-platform/analytics-service/internal/domain/interfaces"
)

type MetricsHandler struct {
	dailyRepo   interfaces.PlatformDailyMetricRepository
	weeklyRepo  interfaces.PlatformWeeklyMetricRepository
	monthlyRepo interfaces.PlatformMonthlyMetricRepository
}

func NewMetricsHandler(
	dailyRepo interfaces.PlatformDailyMetricRepository,
	weeklyRepo interfaces.PlatformWeeklyMetricRepository,
	monthlyRepo interfaces.PlatformMonthlyMetricRepository,
) *MetricsHandler {
	return &MetricsHandler{
		dailyRepo:   dailyRepo,
		weeklyRepo:  weeklyRepo,
		monthlyRepo: monthlyRepo,
	}
}

func (h *MetricsHandler) GetDAU(w http.ResponseWriter, r *http.Request) {
	date := parseQueryTime(r.URL.Query().Get("date"), time.Now().Truncate(24*time.Hour))

	metric, err := h.dailyRepo.GetByDate(r.Context(), date)
	if err != nil {
		http.Error(w, `{"error":"failed to get DAU"}`, http.StatusInternalServerError)
		return
	}
	if metric == nil {
		http.Error(w, `{"error":"no data for this date"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"date":             metric.Date,
		"daily_active_users": metric.DailyActiveUsers,
		"total_messages":   metric.TotalMessages,
		"total_calls":      metric.TotalCalls,
		"total_files":      metric.TotalFiles,
		"active_channels":  metric.ActiveChannels,
	})
}

func (h *MetricsHandler) GetWAU(w http.ResponseWriter, r *http.Request) {
	weekStart := parseQueryTime(r.URL.Query().Get("week_start"), truncateToWeek(time.Now()))
	weekStart = weekStart.Truncate(24 * time.Hour)

	metric, err := h.weeklyRepo.GetByWeek(r.Context(), weekStart)
	if err != nil {
		http.Error(w, `{"error":"failed to get WAU"}`, http.StatusInternalServerError)
		return
	}
	if metric == nil {
		http.Error(w, `{"error":"no data for this week"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metric)
}

func (h *MetricsHandler) GetMAU(w http.ResponseWriter, r *http.Request) {
	monthStart := parseQueryTime(r.URL.Query().Get("month_start"), truncateToMonth(time.Now()))
	monthStart = monthStart.Truncate(24 * time.Hour)

	metric, err := h.monthlyRepo.GetByMonth(r.Context(), monthStart)
	if err != nil {
		http.Error(w, `{"error":"failed to get MAU"}`, http.StatusInternalServerError)
		return
	}
	if metric == nil {
		http.Error(w, `{"error":"no data for this month"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metric)
}

func (h *MetricsHandler) GetGlobalStats(w http.ResponseWriter, r *http.Request) {
	from := parseQueryTime(r.URL.Query().Get("from"), time.Now().AddDate(0, 0, -7))
	to := parseQueryTime(r.URL.Query().Get("to"), time.Now())

	daily, err := h.dailyRepo.List(r.Context(), from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to get daily metrics"}`, http.StatusInternalServerError)
		return
	}

	weekly, err := h.weeklyRepo.List(r.Context(), from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to get weekly metrics"}`, http.StatusInternalServerError)
		return
	}

	monthly, err := h.monthlyRepo.List(r.Context(), from, to)
	if err != nil {
		http.Error(w, `{"error":"failed to get monthly metrics"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"daily":   daily,
		"weekly":  weekly,
		"monthly": monthly,
	})
}

func truncateToWeek(t time.Time) time.Time {
	weekday := t.Weekday()
	if weekday == time.Sunday {
		weekday = 7
	}
	return t.AddDate(0, 0, -int(weekday-time.Monday))
}

func truncateToMonth(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}
