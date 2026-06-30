package handlers

//TODO: Исправить на тесты
// Это тесты!!!

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vela-platform/auth-service/internal/api/requests"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

type mockUserRepo struct {
	user          *entities.User
	existsByEmail bool
	existsByUser  bool
	createErr     error
	updateErr     error
	getErr        error

	//Новые моковые поля
	searchResult []entities.User
	serchErr     error
}

func (m *mockUserRepo) SearchByQuery(ctx context.Context, query string, limit int) ([]entities.User, error) {
	return m.searchResult, m.serchErr
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*entities.User, error) {
	return m.user, m.getErr
}
func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	return m.user, m.getErr
}
func (m *mockUserRepo) GetByEmailWithRoles(ctx context.Context, email string) (*entities.User, error) {
	return m.user, m.getErr
}
func (m *mockUserRepo) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	return m.user, m.getErr
}
func (m *mockUserRepo) GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*entities.User, error) {
	return m.user, m.getErr
}
func (m *mockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return m.existsByEmail, nil
}
func (m *mockUserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	return m.existsByUser, nil
}
func (m *mockUserRepo) Create(ctx context.Context, user *entities.User) error {
	return m.createErr
}
func (m *mockUserRepo) Update(ctx context.Context, user *entities.User) error {
	return m.updateErr
}

type mockRefreshRepo struct {
	token     *entities.RefreshToken
	createErr error
	updateErr error
	revokeErr error
}

func (m *mockRefreshRepo) GetByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	return m.token, nil
}
func (m *mockRefreshRepo) GetActiveByUserID(ctx context.Context, userID string) ([]*entities.RefreshToken, error) {
	if m.token != nil {
		return []*entities.RefreshToken{m.token}, nil
	}
	return nil, nil
}
func (m *mockRefreshRepo) Create(ctx context.Context, token *entities.RefreshToken) error {
	return m.createErr
}
func (m *mockRefreshRepo) Update(ctx context.Context, token *entities.RefreshToken) error {
	return m.updateErr
}
func (m *mockRefreshRepo) RevokeAllForUser(ctx context.Context, userID, reason string) error {
	return m.revokeErr
}

type mockTokenService struct {
	tokens      services.TokenPair
	validateErr error
	refreshErr  error
}

func (m *mockTokenService) GenerateTokens(user *entities.User) (services.TokenPair, error) {
	return m.tokens, nil
}
func (m *mockTokenService) ValidateToken(token string) (string, error) {
	if m.validateErr != nil {
		return "", m.validateErr
	}
	return "user-123", nil
}
func (m *mockTokenService) RefreshTokens(refreshToken string) (services.TokenPair, error) {
	if m.refreshErr != nil {
		return services.TokenPair{}, m.refreshErr
	}
	return m.tokens, nil
}

type mockPasswordHasher struct {
	hash    string
	verify  bool
	hashErr error
}

func (m *mockPasswordHasher) HashPassword(password string) (string, error) {
	return m.hash, m.hashErr
}
func (m *mockPasswordHasher) VerifyPassword(hash, password string) bool {
	return m.verify
}

type mockTwoFAService struct {
	secret     string
	qrCodeURL  string
	verifyCode bool
}

func (m *mockTwoFAService) GenerateSecret(email string) (string, string) {
	return m.secret, m.qrCodeURL
}
func (m *mockTwoFAService) VerifyCode(secret, code string) bool {
	return m.verifyCode
}
func (m *mockTwoFAService) GenerateBackupCodes() []string {
	return []string{"1234-5678", "9012-3456"}
}

type mockEmailService struct {
	sendErr error
}

func (m *mockEmailService) SendWelcomeEmail(ctx context.Context, email, username, displayName string) error {
	return m.sendErr
}
func (m *mockEmailService) SendPasswordResetEmail(ctx context.Context, email, resetLink string) error {
	return m.sendErr
}
func (m *mockEmailService) Send2FACodeEmail(ctx context.Context, email, code string) error {
	return m.sendErr
}

type mockUnitOfWork struct{}

func (m *mockUnitOfWork) Begin(ctx context.Context) error    { return nil }
func (m *mockUnitOfWork) Commit(ctx context.Context) error   { return nil }
func (m *mockUnitOfWork) Rollback(ctx context.Context) error { return nil }

type mockLoginAttemptRepo struct {
	createErr error
}

func (m *mockLoginAttemptRepo) Create(ctx context.Context, attempt *entities.LoginAttempt) error {
	return m.createErr
}

type mockCacheService struct {
	data map[string]string
}

func (m *mockCacheService) Get(ctx context.Context, key string) (string, error) {
	if m.data == nil {
		m.data = make(map[string]string)
	}
	return m.data[key], nil
}

func (m *mockCacheService) Set(ctx context.Context, key, value string, ttl int) error {
	if m.data == nil {
		m.data = make(map[string]string)
	}
	m.data[key] = value
	return nil
}

func (m *mockCacheService) Delete(ctx context.Context, key string) error {
	if m.data == nil {
		return nil
	}
	delete(m.data, key)
	return nil
}

func createTestHandler() (*AuthHandler, *mockUserRepo, *mockRefreshRepo) {
	userRepo := &mockUserRepo{}
	refreshRepo := &mockRefreshRepo{}
	loginAttempRepo := &mockLoginAttemptRepo{}
	cacheSvc := &mockCacheService{}
	tokenSvc := &mockTokenService{
		tokens: services.TokenPair{
			AccessToken:  "test-access-token",
			RefreshToken: "test-refresh-token",
			ExpiresAt:    time.Now().UTC().Add(15 * time.Minute).Format(time.RFC3339),
		},
	}
	passwordHasher := &mockPasswordHasher{
		hash: "hashed-password",
	}
	twoFASvc := &mockTwoFAService{
		secret:    "totp-secret",
		qrCodeURL: "otpauth://totp/Vela:test@example.com",
	}
	emailSvc := &mockEmailService{}
	uow := &mockUnitOfWork{}

	handler := NewAuthHandler(userRepo, refreshRepo, tokenSvc, passwordHasher, twoFASvc, emailSvc, uow, cacheSvc, loginAttempRepo)
	return handler, userRepo, refreshRepo
}

func TestAuthHandler_Register_MissingFields(t *testing.T) {
	handler, _, _ := createTestHandler()

	body := requests.RegisterRequest{
		Email:    "test@example.com",
		Password: "",
		Username: "testuser",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestAuthHandler_Register_UserAlreadyExists(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	userRepo.existsByEmail = true

	body := requests.RegisterRequest{
		Email:       "test@example.com",
		Password:    "password123",
		Username:    "testuser",
		DisplayName: "Test User",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, w.Code)
	}
}

func TestAuthHandler_Register_Success(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	userRepo.existsByEmail = false
	userRepo.existsByUser = false

	body := requests.RegisterRequest{
		Email:       "test@example.com",
		Password:    "password123",
		Username:    "testuser",
		DisplayName: "Test User",
		UserType:    "User",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Register(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["accessToken"] != "test-access-token" {
		t.Errorf("expected access token 'test-access-token', got '%v'", resp["accessToken"])
	}
}

func TestAuthHandler_Login_MissingCredentials(t *testing.T) {
	handler, _, _ := createTestHandler()

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	userRepo.user = nil

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "wrong-password",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_Login_AccountLocked(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.IsActive = false
	userRepo.user = user
	handler.passwordHasher = &mockPasswordHasher{hash: "hashed", verify: true}
	userRepo.existsByEmail = false

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

func TestAuthHandler_Login_Requires2FA(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.IsActive = true
	user.MfaEnabled = true
	userRepo.user = user
	handler.passwordHasher = &mockPasswordHasher{hash: "hashed", verify: true}

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["requires2FA"] != true {
		t.Errorf("expected requires2FA to be true")
	}
}

func TestAuthHandler_Login_Success(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.IsActive = true
	user.MfaEnabled = false
	userRepo.user = user

	hasher := &mockPasswordHasher{hash: "hashed", verify: true}
	handler.passwordHasher = hasher

	body := requests.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Login(w, req)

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

func TestAuthHandler_Logout_Success(t *testing.T) {
	handler, _, _ := createTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Logout(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestAuthHandler_Enable2FA_Success(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	userRepo.user = user

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/enable", nil)
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Enable2FA(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["secret"] != "totp-secret" {
		t.Errorf("expected secret 'totp-secret', got '%v'", resp["secret"])
	}
}

func TestAuthHandler_Verify2FA_Unauthenticated(t *testing.T) {
	handler, _, _ := createTestHandler()

	body := requests.Verify2FARequest{Code: "123456"}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthHandler_Verify2FA_UserNotFound(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	userRepo.user = nil
	userRepo.getErr = nil

	body := requests.Verify2FARequest{Code: "123456"}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestAuthHandler_Verify2FA_MFANotEnabled(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.MfaEnabled = false
	user.MfaSecret = nil
	userRepo.user = user

	body := requests.Verify2FARequest{Code: "123456"}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["code"] != "AUTH_008" {
		t.Errorf("expected error code AUTH_008, got %s", resp["code"])
	}
}

func TestAuthHandler_Verify2FA_EmptyCode(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.MfaEnabled = true
	secret := "test-secret"
	user.MfaSecret = &secret
	userRepo.user = user

	body := requests.Verify2FARequest{Code: ""}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["code"] != "AUTH_009" {
		t.Errorf("expected error code AUTH_009, got %s", resp["code"])
	}
}

func TestAuthHandler_Verify2FA_InvalidCode(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.MfaEnabled = true
	secret := "test-secret"
	user.MfaSecret = &secret
	userRepo.user = user
	handler.twoFAService = &mockTwoFAService{verifyCode: false}

	body := requests.Verify2FARequest{Code: "000000"}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["code"] != "AUTH_009" {
		t.Errorf("expected error code AUTH_009, got %s", resp["code"])
	}
}

func TestAuthHandler_Verify2FA_Success(t *testing.T) {
	handler, userRepo, _ := createTestHandler()
	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"
	user.MfaEnabled = true
	secret := "test-secret"
	user.MfaSecret = &secret
	userRepo.user = user
	handler.twoFAService = &mockTwoFAService{verifyCode: true}

	body := requests.Verify2FARequest{Code: "123456"}
	reqBody, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/2fa/verify", bytes.NewReader(reqBody))
	ctx := ContextWithUserID(req.Context(), "user-123")
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.Verify2FA(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["accessToken"] != "test-access-token" {
		t.Errorf("expected access token 'test-access-token', got '%v'", resp["accessToken"])
	}
	if resp["refreshToken"] != "test-refresh-token" {
		t.Errorf("expected refresh token 'test-refresh-token', got '%v'", resp["refreshToken"])
	}

	userObj, ok := resp["user"].(map[string]interface{})
	if !ok {
		t.Error("expected user object in response")
	} else {
		if userObj["mfaEnabled"] != true {
			t.Errorf("expected mfaEnabled to be true, got %v", userObj["mfaEnabled"])
		}
	}
}

func TestHealthHandler(t *testing.T) {
	handler := NewHealthHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()

	handler.Check(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Errorf("expected status 'ok', got '%s'", resp["status"])
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"key": "value"}

	writeJSON(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected Content-Type 'application/json', got '%s'", w.Header().Get("Content-Type"))
	}
}

func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()

	WriteError(w, http.StatusBadRequest, "test error", "AUTH_001")

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["message"] != "test error" {
		t.Errorf("expected message 'test error', got '%s'", resp["message"])
	}
	if resp["code"] != "AUTH_001" {
		t.Errorf("expected code 'AUTH_001', got '%s'", resp["code"])
	}
}

func TestUserIDFromContext(t *testing.T) {
	ctx := context.Background()
	if UserIDFromContext(ctx) != "" {
		t.Error("expected empty string for missing user ID")
	}

	ctx = ContextWithUserID(ctx, "user-123")
	if UserIDFromContext(ctx) != "user-123" {
		t.Errorf("expected 'user-123', got '%s'", UserIDFromContext(ctx))
	}
}

func TestStrPtr(t *testing.T) {
	s := strPtr("test")
	if s == nil || *s != "test" {
		t.Errorf("expected 'test', got '%v'", s)
	}
}
