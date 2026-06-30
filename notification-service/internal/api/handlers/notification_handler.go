package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/vela-platform/notification-service/internal/api/requests"
	"github.com/vela-platform/notification-service/internal/api/responses"
	"github.com/vela-platform/notification-service/internal/domain/interfaces"
	"github.com/vela-platform/notification-service/internal/domain/services"
)

type NotificationHandler struct {
	notifRepo interfaces.NotificationRepository
	prefRepo  interfaces.PreferenceRepository
	inAppSvc  services.InAppService
	uow       interfaces.UnitOfWork
	cache     services.CacheService
}

func NewNotificationHandler(
	notifRepo interfaces.NotificationRepository,
	prefRepo interfaces.PreferenceRepository,
	inAppSvc services.InAppService,
	uow interfaces.UnitOfWork,
	cache services.CacheService,
) *NotificationHandler {
	return &NotificationHandler{
		notifRepo: notifRepo,
		prefRepo:  prefRepo,
		inAppSvc:  inAppSvc,
		uow:       uow,
		cache:     cache,
	}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	notifications, err := h.notifRepo.ListByUserID(r.Context(), userID, limit, offset)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to fetch notifications", "NOTIF_500")
		return
	}

	unreadCount, err := h.notifRepo.CountUnreadByUserID(r.Context(), userID)
	if err != nil {
		unreadCount = 0
	}

	items := make([]responses.NotificationDTO, len(notifications))
	for i, n := range notifications {
		items[i] = responses.ToNotificationDTO(n)
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "notifications fetched",
		Data: map[string]interface{}{
			"items":        items,
			"unreadCount":  unreadCount,
			"limit":        limit,
			"offset":       offset,
		},
	})
}

func (h *NotificationHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	prefs, err := h.prefRepo.GetByUserID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Preferences not found", "NOTIF_002")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "preferences fetched",
		Data:    responses.ToPreferenceDTO(prefs),
	})
}

func (h *NotificationHandler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	var req requests.UpdatePreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "NOTIF_400")
		return
	}

	prefs, err := h.prefRepo.GetByUserID(r.Context(), userID)
	if err != nil {
		prefs = nil
	}

	if prefs == nil {
		prefs = requests.ToPreferenceEntity(userID, &req)
	} else {
		prefs.Update(req.InAppNotifications, req.EventTypes)
	}

	if err := h.prefRepo.Upsert(r.Context(), prefs); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update preferences", "NOTIF_500")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "preferences updated",
		Data:    responses.ToPreferenceDTO(prefs),
	})
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	notifID := chi.URLParam(r, "id")

	notif, err := h.notifRepo.GetByID(r.Context(), notifID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "Notification not found", "NOTIF_001")
		return
	}

	if notif.UserID != userID {
		WriteError(w, http.StatusForbidden, "Access denied", "NOTIF_403")
		return
	}

	if err := h.notifRepo.MarkAsRead(r.Context(), notifID); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to mark as read", "NOTIF_500")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "notification marked as read"})
}

func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	count, err := h.notifRepo.MarkAllAsRead(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to mark all as read", "NOTIF_500")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{
		Message: "all notifications marked as read",
		Data:    map[string]int64{"marked": count},
	})
}
