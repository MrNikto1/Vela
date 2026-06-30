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
	"github.com/go-chi/cors"

	"github.com/vela-platform/voice-video-service/internal/api/handlers"
	"github.com/vela-platform/voice-video-service/internal/api/middleware"
	"github.com/vela-platform/voice-video-service/internal/api/responses"
	"github.com/vela-platform/voice-video-service/internal/domain/entities"
)

func setupRouter() (
	*chi.Mux,
	*MockCallRepository,
	*MockParticipantRepository,
	*MockTURNRepository,
	*MockUnitOfWork,
	*MockTURNService,
	*MockSignalingService,
	*MockCacheService,
) {
	callRepo := &MockCallRepository{}
	participantRepo := &MockParticipantRepository{}
	turnRepo := &MockTURNRepository{}
	uow := &MockUnitOfWork{}
	turnSvc := &MockTURNService{}
	signalSvc := &MockSignalingService{}
	cache := &MockCacheService{}

	callHandler := handlers.NewCallHandler(
		callRepo, participantRepo, turnRepo,
		turnSvc, signalSvc, uow, cache,
	)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(&MockAuthClient{
		VerifyTokenFunc: func(ctx context.Context, token string) (string, error) {
			return token, nil
		},
	})

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	r.Get("/api/health", healthHandler.Check)

	r.Route("/api/v1/voice", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)

		r.Get("/channels/{channelId}/active", callHandler.GetActiveCall)
		r.Post("/calls", callHandler.Create)
		r.Post("/calls/{callId}/join", callHandler.Join)
		r.Post("/calls/{callId}/leave", callHandler.Leave)
		r.Post("/calls/{callId}/end", callHandler.End)

		r.Patch("/calls/{callId}/participants/me/audio", callHandler.ToggleAudio)
		r.Patch("/calls/{callId}/participants/me/video", callHandler.ToggleVideo)
		r.Patch("/calls/{callId}/participants/me/screen", callHandler.ToggleScreenShare)

		r.Get("/turn/credentials", callHandler.GetTURNCredentials)

		r.Post("/calls/{callId}/signal", callHandler.Signal)
	})

	return r, callRepo, participantRepo, turnRepo, uow, turnSvc, signalSvc, cache
}

func decodeSuccess(t *testing.T, body *strings.Reader) responses.SuccessResponse {
	t.Helper()
	var resp responses.SuccessResponse
	if err := json.NewDecoder(body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode success response: %v", err)
	}
	return resp
}

func TestHealthEndpoint(t *testing.T) {
	router, _, _, _, _, _, _, _ := setupRouter()

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("expected status ok, got %s", body["status"])
	}
}

func TestCreateCall(t *testing.T) {
	router, _, _, _, uow, _, _, _ := setupRouter()
	uow.BeginFunc = func(ctx context.Context) error { return nil }
	uow.CommitFunc = func(ctx context.Context) error { return nil }

	body := `{"callType":"audio"}`
	req := httptest.NewRequest("POST", "/api/v1/voice/calls", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	if roomID, _ := data["roomId"].(string); roomID == "" {
		t.Error("expected non-empty roomId")
	}
	if initiatorID, _ := data["initiatorId"].(string); initiatorID != "user123" {
		t.Errorf("expected initiatorId user123, got %s", initiatorID)
	}
	if callType, _ := data["callType"].(string); callType != "audio" {
		t.Errorf("expected callType audio, got %s", callType)
	}
	if status, _ := data["status"].(string); status != "active" {
		t.Errorf("expected status active, got %s", status)
	}
}

func TestCreateCall_InvalidBody(t *testing.T) {
	router, _, _, _, _, _, _, _ := setupRouter()

	req := httptest.NewRequest("POST", "/api/v1/voice/calls", strings.NewReader(`{bad json`))
	req.Header.Set("Authorization", "Bearer user123")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestCreateCall_RepoError(t *testing.T) {
	router, callRepo, _, _, uow, _, _, _ := setupRouter()
	uow.BeginFunc = func(ctx context.Context) error { return nil }
	callRepo.CreateFunc = func(ctx context.Context, call *entities.Call) error {
		return errors.New("db error")
	}
	rollbackCalled := false
	uow.RollbackFunc = func(ctx context.Context) error {
		rollbackCalled = true
		return nil
	}

	body := `{"callType":"audio"}`
	req := httptest.NewRequest("POST", "/api/v1/voice/calls", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", w.Code)
	}
	if !rollbackCalled {
		t.Error("expected Rollback to be called")
	}
}

func TestJoin(t *testing.T) {
	router, callRepo, participantRepo, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, Status: entities.CallStatusActive,
			MaxParticipants: 10,
		}, nil
	}
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return nil, nil
	}
	participantRepo.CountByCallIDFunc = func(ctx context.Context, callID string) (int, error) {
		return 1, nil
	}
	participantRepo.CreateFunc = func(ctx context.Context, p *entities.CallParticipant) error {
		return nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/join", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	if resp.Message != "joined call" {
		t.Errorf("expected 'joined call', got %s", resp.Message)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	if _, ok := data["participant"]; !ok {
		t.Error("expected participant in response")
	}
}

func TestJoin_CallNotFound(t *testing.T) {
	router, callRepo, _, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return nil, errors.New("not found")
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/join", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestJoin_CallInactive(t *testing.T) {
	router, callRepo, _, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, Status: entities.CallStatusEnded,
		}, nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/join", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestJoin_AlreadyInCall(t *testing.T) {
	router, callRepo, participantRepo, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, Status: entities.CallStatusActive,
		}, nil
	}
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return &entities.CallParticipant{UserID: userID}, nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/join", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestJoin_CallFull(t *testing.T) {
	router, callRepo, participantRepo, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, Status: entities.CallStatusActive,
			MaxParticipants: 2,
		}, nil
	}
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return nil, nil
	}
	participantRepo.CountByCallIDFunc = func(ctx context.Context, callID string) (int, error) {
		return 2, nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/join", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestLeave(t *testing.T) {
	router, _, participantRepo, _, _, _, _, _ := setupRouter()
	participant := entities.NewCallParticipant("call_1", "user123", entities.RoleParticipant)
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return participant, nil
	}
	participantRepo.UpdateFunc = func(ctx context.Context, p *entities.CallParticipant) error {
		return nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/leave", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	if resp.Message != "left call" {
		t.Errorf("expected 'left call', got %s", resp.Message)
	}
}

func TestLeave_NotInCall(t *testing.T) {
	router, _, participantRepo, _, _, _, _, _ := setupRouter()
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return nil, errors.New("not found")
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/leave", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestEnd(t *testing.T) {
	router, callRepo, _, _, _, _, _, _ := setupRouter()
	startedAt := time.Now().Add(-5 * time.Second)
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, InitiatorID: "user123",
			Status: entities.CallStatusActive, StartedAt: &startedAt,
		}, nil
	}
	callRepo.UpdateFunc = func(ctx context.Context, call *entities.Call) error {
		return nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/end", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	if resp.Message != "call ended" {
		t.Errorf("expected 'call ended', got %s", resp.Message)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	dur, ok := data["durationSec"].(float64)
	if !ok || dur <= 0 {
		t.Errorf("expected positive durationSec, got %v", data["durationSec"])
	}
}

func TestEnd_Forbidden(t *testing.T) {
	router, callRepo, _, _, _, _, _, _ := setupRouter()
	callRepo.GetByIDFunc = func(ctx context.Context, id string) (*entities.Call, error) {
		return &entities.Call{
			ID: id, InitiatorID: "other_user",
			Status: entities.CallStatusActive,
		}, nil
	}

	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/end", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403, got %d", w.Code)
	}
}

func TestToggleAudio(t *testing.T) {
	router, _, participantRepo, _, _, _, _, _ := setupRouter()
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return &entities.CallParticipant{
			CallID: callID, UserID: userID,
			AudioEnabled: true,
		}, nil
	}

	req := httptest.NewRequest("PATCH", "/api/v1/voice/calls/call_1/participants/me/audio", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	enabled, ok := data["audioEnabled"].(bool)
	if !ok {
		t.Fatal("expected audioEnabled bool")
	}
	if enabled {
		t.Error("expected audioEnabled to be false after toggle")
	}
}

func TestToggleVideo(t *testing.T) {
	router, _, participantRepo, _, _, _, _, _ := setupRouter()
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return &entities.CallParticipant{
			CallID: callID, UserID: userID,
			VideoEnabled: true,
		}, nil
	}

	req := httptest.NewRequest("PATCH", "/api/v1/voice/calls/call_1/participants/me/video", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	enabled, ok := data["videoEnabled"].(bool)
	if !ok {
		t.Fatal("expected videoEnabled bool")
	}
	if enabled {
		t.Error("expected videoEnabled to be false after toggle")
	}
}

func TestToggleScreenShare(t *testing.T) {
	router, _, participantRepo, _, _, _, _, _ := setupRouter()
	participantRepo.GetByCallAndUserFunc = func(ctx context.Context, callID, userID string) (*entities.CallParticipant, error) {
		return &entities.CallParticipant{
			CallID: callID, UserID: userID,
			ScreenShared: false,
		}, nil
	}

	req := httptest.NewRequest("PATCH", "/api/v1/voice/calls/call_1/participants/me/screen", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	shared, ok := data["screenShared"].(bool)
	if !ok {
		t.Fatal("expected screenShared bool")
	}
	if !shared {
		t.Error("expected screenShared to be true after toggle")
	}
}

func TestGetActiveCall(t *testing.T) {
	router, callRepo, participantRepo, _, _, _, _, _ := setupRouter()
	callRepo.GetActiveByChannelIDFunc = func(ctx context.Context, channelID string) (*entities.Call, error) {
		return &entities.Call{
			ID: "call_1", RoomID: "room_1",
			Status: entities.CallStatusActive,
		}, nil
	}
	participantRepo.ListByCallIDFunc = func(ctx context.Context, callID string) ([]*entities.CallParticipant, error) {
		return []*entities.CallParticipant{
			{UserID: "user123", Role: entities.RoleHost},
		}, nil
	}

	req := httptest.NewRequest("GET", "/api/v1/voice/channels/channel_1/active", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	active, ok := data["active"].(bool)
	if !ok || !active {
		t.Error("expected active to be true")
	}
	if _, ok := data["call"]; !ok {
		t.Error("expected call data")
	}
	if _, ok := data["participants"]; !ok {
		t.Error("expected participants data")
	}
}

func TestGetActiveCall_NotFound(t *testing.T) {
	router, callRepo, _, _, _, _, _, _ := setupRouter()
	callRepo.GetActiveByChannelIDFunc = func(ctx context.Context, channelID string) (*entities.Call, error) {
		return nil, errors.New("not found")
	}

	req := httptest.NewRequest("GET", "/api/v1/voice/channels/channel_1/active", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	active, ok := data["active"].(bool)
	if !ok || active {
		t.Error("expected active to be false")
	}
}

func TestGetTURNCredentials_Cached(t *testing.T) {
	router, _, _, turnRepo, _, _, _, _ := setupRouter()
	turnRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.TURNCredential, error) {
		return entities.NewTURNCredential(userID, "user_token", "cred_hash", "vela.app",
			[]string{"turn:turn.vela.app:3478"}, 3600), nil
	}

	req := httptest.NewRequest("GET", "/api/v1/voice/turn/credentials", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	if username, _ := data["username"].(string); username != "user_token" {
		t.Errorf("expected username user_token, got %s", username)
	}
}

func TestGetTURNCredentials_Generate(t *testing.T) {
	router, _, _, turnRepo, _, turnSvc, _, _ := setupRouter()
	turnRepo.GetByUserIDFunc = func(ctx context.Context, userID string) (*entities.TURNCredential, error) {
		return nil, errors.New("not found")
	}
	turnSvc.GenerateCredentialsFunc = func(ctx context.Context, userID string) (*entities.TURNCredential, error) {
		return entities.NewTURNCredential(userID, "new_token", "new_cred", "vela.app",
			[]string{"turn:turn.vela.app:3478"}, 3600), nil
	}
	turnRepo.CreateFunc = func(ctx context.Context, cred *entities.TURNCredential) error {
		return nil
	}

	req := httptest.NewRequest("GET", "/api/v1/voice/turn/credentials", nil)
	req.Header.Set("Authorization", "Bearer user123")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatal("expected data to be an object")
	}
	if username, _ := data["username"].(string); username != "new_token" {
		t.Errorf("expected username new_token, got %s", username)
	}
}

func TestSignal(t *testing.T) {
	router, _, _, _, _, _, _, _ := setupRouter()

	body := `{"type":"offer","sdp":"test sdp"}`
	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/signal", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	resp := decodeSuccess(t, strings.NewReader(w.Body.String()))
	if resp.Message != "signal sent" {
		t.Errorf("expected 'signal sent', got %s", resp.Message)
	}
}

func TestSignal_UnknownType(t *testing.T) {
	router, _, _, _, _, _, _, _ := setupRouter()

	body := `{"type":"invalid"}`
	req := httptest.NewRequest("POST", "/api/v1/voice/calls/call_1/signal", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer user123")
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestAuthMiddleware_Required(t *testing.T) {
	router, _, _, _, _, _, _, _ := setupRouter()

	req := httptest.NewRequest("GET", "/api/v1/voice/turn/credentials", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}
