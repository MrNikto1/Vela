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
	"github.com/vela-platform/auth-service/internal/api/handlers"
	"github.com/vela-platform/auth-service/internal/api/middleware"
	"github.com/vela-platform/auth-service/internal/api/requests"
	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type testFixture struct {
	Router *chi.Mux
	Mocks  *testMocks
}

type testMocks struct {
	UserRepo         *MockUserRepo
	RefreshRepo      *MockRefreshRepo
	LoginAttemptRepo *MockLoginAttemptRepo
	CacheSvc         *MockCacheService
	TokenSvc         *MockTokenService
	PasswordHasher   *MockPasswordHasher
	TwoFASvc         *MockTwoFAService
	EmailSvc         *MockEmailService
	UoW              *MockUnitOfWork
}

func newTestFixture() *testFixture {
	m := &testMocks{
		UserRepo:         &MockUserRepo{},
		RefreshRepo:      &MockRefreshRepo{},
		LoginAttemptRepo: &MockLoginAttemptRepo{},
		CacheSvc:         &MockCacheService{},
		TokenSvc:         &MockTokenService{},
		PasswordHasher:   &MockPasswordHasher{},
		TwoFASvc:         &MockTwoFAService{},
		EmailSvc:         &MockEmailService{},
		UoW:              &MockUnitOfWork{},
	}

	authHandler := handlers.NewAuthHandler(
		m.UserRepo,
		m.RefreshRepo,
		m.TokenSvc,
		m.PasswordHasher,
		m.TwoFASvc,
		m.EmailSvc,
		m.UoW,
		m.CacheSvc,
		m.LoginAttemptRepo,
	)
	userHandler := handlers.NewUserHandler(m.UserRepo, m.PasswordHasher)
	healthHandler := handlers.NewHealthHandler()
	authMW := middleware.NewAuthMiddleware(m.TokenSvc)
	errorMW := middleware.NewErrorHandlingMiddleware()

	r := chi.NewRouter()
	r.Use(errorMW.Handle)

	r.Get("/api/health", healthHandler.Check)

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.RefreshToken)
		r.With(authMW.Authenticate).Post("/logout", authHandler.Logout)
		r.With(authMW.Authenticate).Post("/2fa/enable", authHandler.Enable2FA)
		r.With(authMW.Authenticate).Post("/2fa/verify", authHandler.Verify2FA)
	})

	r.Route("/api/v1/users/me", func(r chi.Router) {
		r.Use(authMW.Authenticate)
		r.Get("/", userHandler.GetProfile)
		r.Patch("/", userHandler.UpdateProfile)
		r.Post("/change-password", userHandler.ChangePassword)
	})

	return &testFixture{Router: r, Mocks: m}
}

func TestHealthEndpoint(t *testing.T) {
	f := newTestFixture()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", resp["status"])
	}
}

func TestRegister_Success(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.ExistsByEmailFunc = func(_ context.Context, email string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.ExistsByUsernameFunc = func(_ context.Context, username string) (bool, error) {
		return false, nil
	}
	f.Mocks.UserRepo.CreateFunc = func(_ context.Context, user *entities.User) error {
		user.ID = "user-123"
		return nil
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body := requests.RegisterRequest{
		Email:       "test@example.com",
		Password:    "password123",
		Username:    "testuser",
		DisplayName: "Test User",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["accessToken"] != "test-access-token" {
		t.Errorf("expected access token 'test-access-token', got '%v'", resp["accessToken"])
	}
}

func TestRegister_MissingFields(t *testing.T) {
	f := newTestFixture()

	body := requests.RegisterRequest{
		Email:    "test@example.com",
		Password: "",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestRegister_EmailExists(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.ExistsByEmailFunc = func(_ context.Context, email string) (bool, error) {
		return true, nil
	}

	body := requests.RegisterRequest{
		Email:       "existing@example.com",
		Password:    "password123",
		Username:    "testuser",
		DisplayName: "Test User",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, w.Code)
	}
}

func TestLogin_Success(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByEmailFunc = func(_ context.Context, email string) (*entities.User, error) {
		user := entities.NewUser(email, "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = "user-123"
		return user, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return true
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["success"] != true {
		t.Errorf("expected success to be true")
	}
	if resp["requires2FA"] != false {
		t.Errorf("expected requires2FA to be false")
	}
}

func TestLogin_InvalidCredentials(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByEmailFunc = func(_ context.Context, email string) (*entities.User, error) {
		return nil, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return false
	}

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "wrong-password",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestLogin_AccountLocked(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByEmailFunc = func(_ context.Context, email string) (*entities.User, error) {
		user := entities.NewUser(email, "lockeduser", "Locked User", "hashed-password", entities.UserTypeUser)
		user.ID = "user-123"
		user.IsActive = false
		return user, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return true
	}

	body := requests.LoginRequest{
		Email:    "locked@example.com",
		Password: "password123",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

func TestRefreshToken_Success(t *testing.T) {
	f := newTestFixture()
	now := time.Now().UTC()
	f.Mocks.RefreshRepo.GetByTokenFunc = func(_ context.Context, token string) (*entities.RefreshToken, error) {
		return &entities.RefreshToken{
			ID:        "rt-123",
			UserID:    "user-123",
			Token:     token,
			ExpiresAt: now.Add(24 * time.Hour),
			CreatedAt: now,
			IsRevoked: false,
		}, nil
	}
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body := map[string]string{"token": "valid-refresh-token"}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["accessToken"] != "test-access-token" {
		t.Errorf("expected access token, got '%v'", resp["accessToken"])
	}
	if resp["refreshToken"] != "test-refresh-token" {
		t.Errorf("expected refresh token, got '%v'", resp["refreshToken"])
	}
}

func TestRefreshToken_Invalid(t *testing.T) {
	f := newTestFixture()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
	req.Header.Set("Content-Type", "application/json")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestLogout(t *testing.T) {
	f := newTestFixture()
	f.Mocks.RefreshRepo.RevokeAllForUserFunc = func(_ context.Context, userID, reason string) error {
		return nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "Logged out successfully" {
		t.Errorf("expected success message, got '%v'", resp["message"])
	}
}

func TestLogout_Unauthenticated(t *testing.T) {
	f := newTestFixture()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestEnable2FA(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.UserRepo.UpdateFunc = func(_ context.Context, user *entities.User) error {
		return nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/enable", nil)
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["secret"] != "totp-secret" {
		t.Errorf("expected totp-secret, got '%v'", resp["secret"])
	}
}

func TestEnable2FA_Unauthenticated(t *testing.T) {
	f := newTestFixture()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/enable", nil)

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestVerify2FA_Success(t *testing.T) {
	f := newTestFixture()
	secret := "totp-secret"
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		user.MfaEnabled = true
		user.MfaSecret = &secret
		return user, nil
	}
	f.Mocks.TwoFASvc.VerifyCodeFunc = func(secret, code string) bool {
		return true
	}
	f.Mocks.RefreshRepo.CreateFunc = func(_ context.Context, token *entities.RefreshToken) error {
		return nil
	}

	body := map[string]string{"code": "123456"}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["accessToken"] != "test-access-token" {
		t.Errorf("expected access token, got '%v'", resp["accessToken"])
	}
}

func TestVerify2FA_NoCode(t *testing.T) {
	f := newTestFixture()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", nil)
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetProfile(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me/", nil)
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["email"] != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%v'", resp["email"])
	}
}

func TestGetProfile_Unauthenticated(t *testing.T) {
	f := newTestFixture()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me/", nil)

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestUpdateProfile(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.UserRepo.UpdateFunc = func(_ context.Context, user *entities.User) error {
		return nil
	}

	body := map[string]string{"displayName": "Updated Name"}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me/", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["displayName"] != "Updated Name" {
		t.Errorf("expected displayName 'Updated Name', got '%v'", resp["displayName"])
	}
}

func TestChangePassword(t *testing.T) {
	f := newTestFixture()
	f.Mocks.UserRepo.GetByIDFunc = func(_ context.Context, id string) (*entities.User, error) {
		user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed-password", entities.UserTypeUser)
		user.ID = id
		return user, nil
	}
	f.Mocks.PasswordHasher.VerifyPasswordFunc = func(hash, password string) bool {
		return true
	}
	f.Mocks.PasswordHasher.HashPasswordFunc = func(password string) (string, error) {
		return "new-hashed-password", nil
	}
	f.Mocks.UserRepo.UpdateFunc = func(_ context.Context, user *entities.User) error {
		return nil
	}

	body := map[string]string{
		"currentPassword": "old-password",
		"newPassword":     "new-password",
		"confirmPassword": "new-password",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/change-password", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "Password updated successfully" {
		t.Errorf("expected success message, got '%v'", resp["message"])
	}
}

func TestChangePassword_Mismatch(t *testing.T) {
	f := newTestFixture()

	body := map[string]string{
		"currentPassword": "old-password",
		"newPassword":     "new-password",
		"confirmPassword": "different-password",
	}
	reqBody, _ := json.Marshal(body)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/me/change-password", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer user-123")

	f.Router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
