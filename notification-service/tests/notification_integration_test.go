package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/vela-platform/notification-service/internal/api/handlers"
	"github.com/vela-platform/notification-service/internal/api/middleware"
	"github.com/vela-platform/notification-service/internal/domain/entities"
)

func setupRouter() (*chi.Mux, *MockNotificationRepo, *MockPreferenceRepo, *MockInAppService, *MockUnitOfWork, *MockCacheService) {
	notifRepo := &MockNotificationRepo{}
	prefRepo := &MockPreferenceRepo{}
	inAppSvc := &MockInAppService{}
	uow := &MockUnitOfWork{}
	cache := &MockCacheService{}

	notifHandler := handlers.NewNotificationHandler(notifRepo, prefRepo, inAppSvc, uow, cache)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware("test-secret")
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	r := chi.NewRouter()
	r.Use(errorMiddleware.Handle)
	r.Get("/api/health", healthHandler.Check)
	r.Route("/api/v1/notifications", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Get("/", notifHandler.List)
		r.Put("/preferences", notifHandler.UpdatePreferences)
		r.Get("/preferences", notifHandler.GetPreferences)
		r.Post("/{id}/read", notifHandler.MarkAsRead)
		r.Post("/read-all", notifHandler.MarkAllAsRead)
	})

	return r, notifRepo, prefRepo, inAppSvc, uow, cache
}

func executeRequest(req *http.Request, router http.Handler) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

func parseResponse(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil {
		t.Fatalf("failed to parse response body: %v", err)
	}
	return result
}

func TestHealthEndpoint(t *testing.T) {
	router, _, _, _, _, _ := setupRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["status"] != "ok" {
		t.Errorf("expected status 'ok', got %v", result["status"])
	}
}

func TestListNotifications(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	now := time.Now().UTC()
	notifRepo.ListByUserIDFunc = func(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
		if userID != "user123" {
			t.Errorf("expected userID 'user123', got %q", userID)
		}
		if limit != 10 {
			t.Errorf("expected limit 10, got %d", limit)
		}
		if offset != 0 {
			t.Errorf("expected offset 0, got %d", offset)
		}
		n := entities.NewNotification("user123", "Test Title", "Test Body", entities.ChannelInApp, "test_event")
		n.ID = "notif_1"
		n.CreatedAt = now
		return []*entities.Notification{n}, nil
	}

	notifRepo.CountUnreadByUserIDFunc = func(ctx context.Context, userID string) (int, error) {
		if userID != "user123" {
			t.Errorf("expected userID 'user123', got %q", userID)
		}
		return 5, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/?limit=10&offset=0", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["message"] != "notifications fetched" {
		t.Errorf("expected message 'notifications fetched', got %v", result["message"])
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data field to be an object")
	}

	items, ok := data["items"].([]interface{})
	if !ok {
		t.Fatal("expected items to be an array")
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	item, ok := items[0].(map[string]interface{})
	if !ok {
		t.Fatal("expected item to be an object")
	}
	if item["id"] != "notif_1" {
		t.Errorf("expected item id 'notif_1', got %v", item["id"])
	}
	if item["title"] != "Test Title" {
		t.Errorf("expected item title 'Test Title', got %v", item["title"])
	}
	if item["channel"] != "in_app" {
		t.Errorf("expected channel 'in_app', got %v", item["channel"])
	}

	unreadCount, ok := data["unreadCount"].(float64)
	if !ok || int(unreadCount) != 5 {
		t.Errorf("expected unreadCount 5, got %v", data["unreadCount"])
	}

	limit, ok := data["limit"].(float64)
	if !ok || int(limit) != 10 {
		t.Errorf("expected limit 10, got %v", data["limit"])
	}

	offset, ok := data["offset"].(float64)
	if !ok || int(offset) != 0 {
		t.Errorf("expected offset 0, got %v", data["offset"])
	}
}

func TestListNotifications_DefaultPagination(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.ListByUserIDFunc = func(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
		if limit != 20 {
			t.Errorf("expected default limit 20, got %d", limit)
		}
		if offset != 0 {
			t.Errorf("expected default offset 0, got %d", offset)
		}
		return []*entities.Notification{}, nil
	}

	notifRepo.CountUnreadByUserIDFunc = func(ctx context.Context, userID string) (int, error) {
		return 0, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestListNotifications_RepoError(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.ListByUserIDFunc = func(ctx context.Context, userID string, limit, offset int) ([]*entities.Notification, error) {
		return nil, errors.New("db error")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_500" {
		t.Errorf("expected code 'NOTIF_500', got %v", result["code"])
	}
}

func TestGetPreferences(t *testing.T) {
	router, _, prefRepo, _, _, _ := setupRouter()

	prefRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
		if userID != "user123" {
			t.Errorf("expected userID 'user123', got %q", userID)
		}
		return entities.NewNotificationPreference("user123"), nil
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/preferences", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["message"] != "preferences fetched" {
		t.Errorf("expected message 'preferences fetched', got %v", result["message"])
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data field to be an object")
	}

	if data["inAppNotifications"] != true {
		t.Errorf("expected inAppNotifications true, got %v", data["inAppNotifications"])
	}
	if _, ok := data["eventTypes"]; !ok {
		t.Error("expected eventTypes field")
	}
	if _, ok := data["updatedAt"]; !ok {
		t.Error("expected updatedAt field")
	}
}

func TestGetPreferences_NotFound(t *testing.T) {
	router, _, prefRepo, _, _, _ := setupRouter()

	prefRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
		return nil, errors.New("not found")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/preferences", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_002" {
		t.Errorf("expected code 'NOTIF_002', got %v", result["code"])
	}
}

func TestUpdatePreferences(t *testing.T) {
	router, _, prefRepo, _, _, _ := setupRouter()

	prefRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
		return nil, errors.New("not found")
	}

	var upserted *entities.NotificationPreference
	prefRepo.UpsertFunc = func(ctx context.Context, p *entities.NotificationPreference) error {
		upserted = p
		if p.UserID != "user123" {
			t.Errorf("expected UserID 'user123', got %q", p.UserID)
		}
		return nil
	}

	body := `{"inAppNotifications":true}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/preferences", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["message"] != "preferences updated" {
		t.Errorf("expected message 'preferences updated', got %v", result["message"])
	}

	if upserted == nil {
		t.Fatal("expected Upsert to be called")
	}
	if !upserted.InAppNotifications {
		t.Error("expected InAppNotifications to be true")
	}
}

func TestUpdatePreferences_InvalidBody(t *testing.T) {
	router, _, _, _, _, _ := setupRouter()

	req := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/preferences", strings.NewReader("not-json"))
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_400" {
		t.Errorf("expected code 'NOTIF_400', got %v", result["code"])
	}
}

func TestUpdatePreferences_UpsertError(t *testing.T) {
	router, _, prefRepo, _, _, _ := setupRouter()

	prefRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.NotificationPreference, error) {
		return nil, errors.New("not found")
	}

	prefRepo.UpsertFunc = func(ctx context.Context, p *entities.NotificationPreference) error {
		return errors.New("db error")
	}

	body := `{"inAppNotifications":true}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/preferences", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_500" {
		t.Errorf("expected code 'NOTIF_500', got %v", result["code"])
	}
}

func TestMarkAsRead(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Notification, error) {
		if id != "notif_1" {
			t.Errorf("expected id 'notif_1', got %q", id)
		}
		n := entities.NewNotification("user123", "Title", "Body", entities.ChannelInApp, "event")
		n.ID = "notif_1"
		return n, nil
	}

	var markedID string
	notifRepo.MarkAsReadFunc = func(ctx context.Context, id string) error {
		markedID = id
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/notif_1/read", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	if markedID != "notif_1" {
		t.Errorf("expected MarkAsRead to be called with 'notif_1', got %q", markedID)
	}

	result := parseResponse(t, rr)
	if result["message"] != "notification marked as read" {
		t.Errorf("expected message 'notification marked as read', got %v", result["message"])
	}
}

func TestMarkAsRead_NotFound(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Notification, error) {
		return nil, errors.New("not found")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/notif_1/read", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_001" {
		t.Errorf("expected code 'NOTIF_001', got %v", result["code"])
	}
}

func TestMarkAsRead_Forbidden(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Notification, error) {
		n := entities.NewNotification("other_user", "Title", "Body", entities.ChannelInApp, "event")
		n.ID = "notif_1"
		return n, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/notif_1/read", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_403" {
		t.Errorf("expected code 'NOTIF_403', got %v", result["code"])
	}
}

func TestMarkAllAsRead(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.MarkAllAsReadFunc = func(ctx context.Context, userID string) (int64, error) {
		if userID != "user123" {
			t.Errorf("expected userID 'user123', got %q", userID)
		}
		return 5, nil
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read-all", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["message"] != "all notifications marked as read" {
		t.Errorf("expected message 'all notifications marked as read', got %v", result["message"])
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data field to be an object")
	}

	marked, ok := data["marked"].(float64)
	if !ok || int(marked) != 5 {
		t.Errorf("expected marked 5, got %v", data["marked"])
	}
}

func TestMarkAllAsRead_Error(t *testing.T) {
	router, notifRepo, _, _, _, _ := setupRouter()

	notifRepo.MarkAllAsReadFunc = func(ctx context.Context, userID string) (int64, error) {
		return 0, errors.New("db error")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/read-all", nil)
	req.Header.Set("Authorization", "Bearer user123")
	rr := executeRequest(req, router)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["code"] != "NOTIF_500" {
		t.Errorf("expected code 'NOTIF_500', got %v", result["code"])
	}
}

func TestAuthMiddleware_Required(t *testing.T) {
	router, _, _, _, _, _ := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/", nil)
	rr := executeRequest(req, router)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rr.Code)
	}

	result := parseResponse(t, rr)
	if result["error"] != "Unauthorized" {
		t.Errorf("expected error 'Unauthorized', got %v", result["error"])
	}
}
