package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/vela-platform/user-profile-service/internal/api/handlers"
	"github.com/vela-platform/user-profile-service/internal/api/middleware"
	"github.com/vela-platform/user-profile-service/internal/domain/entities"
	domainErrors "github.com/vela-platform/user-profile-service/internal/domain/errors"
)

func setupRouter() (*chi.Mux, *MockUserProfileRepo, *MockPrivacySettingsRepo, *MockFriendRepo) {
	profileRepo := &MockUserProfileRepo{}
	privacyRepo := &MockPrivacySettingsRepo{}
	friendRepo := &MockFriendRepo{}

	profileHandler := handlers.NewProfileHandler(profileRepo)
	privacyHandler := handlers.NewPrivacyHandler(privacyRepo)
	friendHandler := handlers.NewFriendHandler(friendRepo)
	healthHandler := handlers.NewHealthHandler()
	auth := middleware.NewAuthMiddleware("test-secret")

	r := chi.NewRouter()

	r.Get("/api/health", healthHandler.Check)

	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticate)

		r.Get("/api/v1/users/me", profileHandler.GetMe)
		r.Patch("/api/v1/users/me", profileHandler.UpdateMe)
		r.Get("/api/v1/users/me/privacy", privacyHandler.GetSettings)
		r.Put("/api/v1/users/me/privacy", privacyHandler.UpdateSettings)
		r.Get("/api/v1/users/me/friends", friendHandler.List)
		r.Post("/api/v1/users/me/friends", friendHandler.Add)
		r.Get("/api/v1/users/me/friends/requests", friendHandler.ListRequests)
		r.Post("/api/v1/users/me/friends/{friendId}", friendHandler.HandleRequest)
		r.Delete("/api/v1/users/me/friends/{friendId}", friendHandler.Remove)
		r.Get("/api/v1/users/search", profileHandler.Search)
		r.Get("/api/v1/users/{id}", profileHandler.GetByID)
	})

	return r, profileRepo, privacyRepo, friendRepo
}

func executeRequest(r chi.Router, method, path string, body []byte, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func checkResponseCode(t *testing.T, expected, actual int) {
	t.Helper()
	if expected != actual {
		t.Errorf("expected HTTP %d, got %d", expected, actual)
	}
}

func TestHealthEndpoint(t *testing.T) {
	r, _, _, _ := setupRouter()
	w := executeRequest(r, "GET", "/api/health", nil, "")

	checkResponseCode(t, http.StatusOK, w.Code)

	var body map[string]string
	json.NewDecoder(w.Body).Decode(&body)
	if body["status"] != "ok" {
		t.Errorf("expected status ok, got %s", body["status"])
	}
}

func TestGetMe(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "johndoe", DisplayName: "John Doe",
			Bio: "Hello", AvatarURL: "https://example.com/avatar.png",
			Language: "en", Timezone: "UTC", Theme: "light",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}

	w := executeRequest(r, "GET", "/api/v1/users/me", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	if data["id"] != "user-123" {
		t.Errorf("expected id user-123, got %v", data["id"])
	}
	if data["username"] != "johndoe" {
		t.Errorf("expected username johndoe, got %v", data["username"])
	}
}

func TestGetMe_NotFound(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return nil, domainErrors.ErrProfileNotFound
	}

	w := executeRequest(r, "GET", "/api/v1/users/me", nil, "user-123")
	checkResponseCode(t, http.StatusNotFound, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["code"] != "PROFILE_001" {
		t.Errorf("expected code PROFILE_001, got %v", resp["code"])
	}
}

func TestUpdateMe(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "johndoe", DisplayName: "John",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			Language: "en", Timezone: "UTC", Theme: "light",
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}
	profileRepo.UpdateFunc = func(ctx context.Context, _ *entities.UserProfile) error {
		return nil
	}

	body := `{"display_name":"Jane","bio":"Updated bio"}`
	w := executeRequest(r, "PATCH", "/api/v1/users/me", []byte(body), "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "profile updated" {
		t.Errorf("expected message 'profile updated', got %v", resp["message"])
	}
}

func TestUpdateMe_InvalidBody(t *testing.T) {
	r, _, _, _ := setupRouter()

	w := executeRequest(r, "PATCH", "/api/v1/users/me", []byte("{bad json}"), "user-123")
	checkResponseCode(t, http.StatusBadRequest, w.Code)
}

func TestGetByID(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()
	now := time.Now().UTC()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return &entities.UserProfile{
			ID: id, Username: "someuser", DisplayName: "Some User",
			UserType: "user", OnlineStatus: entities.UserStatusOffline,
			Language: "en", Timezone: "UTC", Theme: "light",
			CreatedAt: now, UpdatedAt: now,
		}, nil
	}

	w := executeRequest(r, "GET", "/api/v1/users/user-456", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	if data["id"] != "user-456" {
		t.Errorf("expected id user-456, got %v", data["id"])
	}
}

func TestGetByID_NotFound(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()

	profileRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.UserProfile, error) {
		return nil, domainErrors.ErrProfileNotFound
	}

	w := executeRequest(r, "GET", "/api/v1/users/user-456", nil, "user-123")
	checkResponseCode(t, http.StatusNotFound, w.Code)
}

func TestSearch(t *testing.T) {
	r, profileRepo, _, _ := setupRouter()
	now := time.Now().UTC()

	profileRepo.SearchFunc = func(ctx context.Context, query string, limit, offset int) ([]*entities.UserProfile, error) {
		return []*entities.UserProfile{
			{
				ID: "user-1", Username: "testuser", DisplayName: "Test User",
				UserType: "user", OnlineStatus: entities.UserStatusOffline,
				Language: "en", Timezone: "UTC", Theme: "light",
				CreatedAt: now, UpdatedAt: now,
			},
		}, nil
	}

	w := executeRequest(r, "GET", "/api/v1/users/search?q=test", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	items := data["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("expected 1 item, got %d", len(items))
	}
}

func TestSearch_MissingQuery(t *testing.T) {
	r, _, _, _ := setupRouter()

	w := executeRequest(r, "GET", "/api/v1/users/search", nil, "user-123")
	checkResponseCode(t, http.StatusBadRequest, w.Code)
}

func TestGetPrivacy(t *testing.T) {
	r, _, privacyRepo, _ := setupRouter()

	privacyRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.PrivacySettings, error) {
		return entities.NewPrivacySettings(userID), nil
	}

	w := executeRequest(r, "GET", "/api/v1/users/me/privacy", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	if data["show_online_status"] != true {
		t.Error("expected show_online_status to be true")
	}
}

func TestUpdatePrivacy(t *testing.T) {
	r, _, privacyRepo, _ := setupRouter()

	privacyRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.PrivacySettings, error) {
		return entities.NewPrivacySettings(userID), nil
	}
	privacyRepo.UpsertFunc = func(ctx context.Context, _ *entities.PrivacySettings) error {
		return nil
	}

	body := `{"show_online_status":false,"show_last_seen":false}`
	w := executeRequest(r, "PUT", "/api/v1/users/me/privacy", []byte(body), "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "privacy settings updated" {
		t.Errorf("expected message 'privacy settings updated', got %v", resp["message"])
	}
}

func TestListFriends(t *testing.T) {
	r, _, _, friendRepo := setupRouter()
	now := time.Now().UTC()

	friendRepo.ListByUserIDFunc = func(ctx context.Context, userID string, status entities.FriendStatus) ([]*entities.Friend, error) {
		return []*entities.Friend{
			{UserID: userID, FriendID: "friend-1", Status: entities.FriendStatusAccepted, CreatedAt: now, UpdatedAt: now},
			{UserID: userID, FriendID: "friend-2", Status: entities.FriendStatusAccepted, CreatedAt: now, UpdatedAt: now},
		}, nil
	}

	w := executeRequest(r, "GET", "/api/v1/users/me/friends", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	data := resp["data"].(map[string]interface{})
	items := data["items"].([]interface{})
	if len(items) != 2 {
		t.Errorf("expected 2 friends, got %d", len(items))
	}
	if count := data["count"].(float64); int(count) != 2 {
		t.Errorf("expected count 2, got %v", count)
	}
}

func TestAddFriend(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.GetByUserAndFriendFunc = func(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
		return nil, nil
	}
	friendRepo.CreateFunc = func(ctx context.Context, _ *entities.Friend) error {
		return nil
	}

	body := `{"friend_id":"friend-456"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends", []byte(body), "user-123")
	checkResponseCode(t, http.StatusCreated, w.Code)
}

func TestAddFriend_Self(t *testing.T) {
	r, _, _, _ := setupRouter()

	body := `{"friend_id":"user-123"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends", []byte(body), "user-123")
	checkResponseCode(t, http.StatusBadRequest, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["code"] != "PROFILE_007" {
		t.Errorf("expected code PROFILE_007, got %v", resp["code"])
	}
}

func TestAddFriend_AlreadyExists(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.GetByUserAndFriendFunc = func(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
		return &entities.Friend{
			UserID: userID, FriendID: friendID,
			Status: entities.FriendStatusPending,
		}, nil
	}

	body := `{"friend_id":"friend-456"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends", []byte(body), "user-123")
	checkResponseCode(t, http.StatusConflict, w.Code)
}

func TestHandleFriendRequest_Accept(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.GetByUserAndFriendFunc = func(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
		return &entities.Friend{
			UserID: userID, FriendID: friendID,
			Status: entities.FriendStatusPending,
		}, nil
	}
	friendRepo.UpdateFunc = func(ctx context.Context, _ *entities.Friend) error {
		return nil
	}

	body := `{"action":"accept"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends/friend-456", []byte(body), "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)
}

func TestHandleFriendRequest_Decline(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.GetByUserAndFriendFunc = func(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
		return &entities.Friend{
			UserID: userID, FriendID: friendID,
			Status: entities.FriendStatusPending,
		}, nil
	}
	friendRepo.DeleteFunc = func(ctx context.Context, userID, friendID string) error {
		return nil
	}

	body := `{"action":"decline"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends/friend-456", []byte(body), "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "friend request declined" {
		t.Errorf("expected 'friend request declined', got %v", resp["message"])
	}
}

func TestHandleFriendRequest_InvalidAction(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.GetByUserAndFriendFunc = func(ctx context.Context, userID, friendID string) (*entities.Friend, error) {
		return &entities.Friend{
			UserID: userID, FriendID: friendID,
			Status: entities.FriendStatusPending,
		}, nil
	}

	body := `{"action":"invalid"}`
	w := executeRequest(r, "POST", "/api/v1/users/me/friends/friend-456", []byte(body), "user-123")
	checkResponseCode(t, http.StatusBadRequest, w.Code)
}

func TestRemoveFriend(t *testing.T) {
	r, _, _, friendRepo := setupRouter()

	friendRepo.DeleteFunc = func(ctx context.Context, userID, friendID string) error {
		return nil
	}

	w := executeRequest(r, "DELETE", "/api/v1/users/me/friends/friend-456", nil, "user-123")
	checkResponseCode(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "friend removed" {
		t.Errorf("expected 'friend removed', got %v", resp["message"])
	}
}

func TestAuthMiddleware(t *testing.T) {
	r, _, _, _ := setupRouter()

	w := executeRequest(r, "GET", "/api/v1/users/me", nil, "")
	checkResponseCode(t, http.StatusUnauthorized, w.Code)
}
