package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/vela-platform/auth-service/internal/api/handlers"
	"github.com/vela-platform/auth-service/internal/api/middleware"
	"github.com/vela-platform/auth-service/internal/infrastructure/auth"
	"github.com/vela-platform/auth-service/internal/infrastructure/cache"
	"github.com/vela-platform/auth-service/internal/infrastructure/config"
	"github.com/vela-platform/auth-service/internal/infrastructure/crypto"
	"github.com/vela-platform/auth-service/internal/infrastructure/db"
	dbrepos "github.com/vela-platform/auth-service/internal/infrastructure/db/repositories"
	"github.com/vela-platform/auth-service/internal/infrastructure/email"
)

var (
	testDB       *pgxpool.Pool
	testRedis    *redis.Client
	e2eHost      string
	e2eDBPort    string
	e2eRedisHost string
	e2eRedisPort string
)

type e2eFixture struct {
	Router *chi.Mux
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	// PostgreSQL
	pgReq := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
	}
	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: pgReq,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("Failed to start PostgreSQL: %v", err)
	}

	e2eHost, _ = pgContainer.Host(ctx)
	port, _ := pgContainer.MappedPort(ctx, "5432")
	e2eDBPort = port.Port()

	dsn := fmt.Sprintf("host=%s port=%s user=test password=test dbname=testdb sslmode=disable", e2eHost, e2eDBPort)
	testDB, err = pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	// Run migrations
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS users (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email           VARCHAR(255) NOT NULL UNIQUE CHECK (char_length(email) BETWEEN 10 AND 255),
			username        VARCHAR(100) NOT NULL UNIQUE CHECK (char_length(username) BETWEEN 7 AND 100),
			display_name    VARCHAR(200) NOT NULL CHECK (char_length(display_name) BETWEEN 3 AND 200),
			password_hash   TEXT NOT NULL CHECK (char_length(password_hash) > 0),
			user_type       VARCHAR(50) NOT NULL DEFAULT 'User',
			is_active       BOOLEAN NOT NULL DEFAULT true,
			is_verified     BOOLEAN NOT NULL DEFAULT false,
			mfa_enabled     BOOLEAN NOT NULL DEFAULT false,
			email_verified  BOOLEAN NOT NULL DEFAULT false,
			mfa_secret      TEXT,
			last_login_at   TIMESTAMP WITH TIME ZONE,
			last_activity_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			deleted_at      TIMESTAMP WITH TIME ZONE,
			updated_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			is_deleted      BOOLEAN NOT NULL DEFAULT false
		)`,
		`CREATE TABLE IF NOT EXISTS refresh_tokens (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token           VARCHAR(500) NOT NULL UNIQUE,
			expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
			revoked_at      TIMESTAMP WITH TIME ZONE,
			revoked_reason  TEXT,
			is_revoked      BOOLEAN NOT NULL DEFAULT false,
			device_type     VARCHAR(50),
			ip_address      VARCHAR(45),
			user_agent      TEXT,
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS roles (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name            VARCHAR(100) NOT NULL UNIQUE,
			description     TEXT,
			is_active       BOOLEAN NOT NULL DEFAULT true,
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS user_roles (
			user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role_id         UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			assigned_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			PRIMARY KEY (user_id, role_id)
		)`,
		`CREATE TABLE IF NOT EXISTS verification_tokens (
			id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token           VARCHAR(500) NOT NULL UNIQUE,
			token_type      VARCHAR(50) NOT NULL,
			expires_at      TIMESTAMP WITH TIME ZONE NOT NULL,
			used_at         TIMESTAMP WITH TIME ZONE,
			created_at      TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_users_email ON users(email) WHERE is_deleted = false`,
		`CREATE INDEX IF NOT EXISTS idx_users_username ON users(username) WHERE is_deleted = false`,
		`CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id)`,
		`CREATE TABLE IF NOT EXISTS federated_identities (
			id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			provider    TEXT NOT NULL,
			provider_id TEXT NOT NULL,
			email       TEXT NOT NULL DEFAULT '',
			display_name TEXT NOT NULL DEFAULT '',
			avatar_url  TEXT NOT NULL DEFAULT '',
			access_token TEXT NOT NULL DEFAULT '',
			refresh_token TEXT NOT NULL DEFAULT '',
			expires_at  TIMESTAMPTZ,
			linked_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			last_used_at TIMESTAMPTZ,
			UNIQUE(provider, provider_id)
		)`,
	}
	for _, m := range migrations {
		if _, err := testDB.Exec(ctx, m); err != nil {
			log.Fatalf("Migration failed: %v\nSQL: %s", err, m)
		}
	}

	// Redis
	redisReq := testcontainers.ContainerRequest{
		Image:        "redis:7-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("* Ready to accept connections"),
	}
	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: redisReq,
		Started:          true,
	})
	if err != nil {
		log.Fatalf("Failed to start Redis: %v", err)
	}

	e2eRedisHost, _ = redisContainer.Host(ctx)
	redisPort, _ := redisContainer.MappedPort(ctx, "6379")
	e2eRedisPort = redisPort.Port()

	testRedis = redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", e2eRedisHost, e2eRedisPort),
	})
	if err := testRedis.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	code := m.Run()

	testDB.Close()
	testRedis.Close()
	pgContainer.Terminate(ctx)
	redisContainer.Terminate(ctx)

	os.Exit(code)
}

func newE2EFixture(t *testing.T) *e2eFixture {
	t.Helper()

	uow := db.NewUnitOfWork(testDB)

	userRepo := dbrepos.NewUserRepository(testDB, uow)
	refreshRepo := dbrepos.NewRefreshTokenRepository(testDB, uow)
	loginAttemptRepo := dbrepos.NewLoginAttemptRepository(testDB, uow)

	jwtCfg := auth.JWTConfig{
		Secret:                    "test-secret-key-for-e2e-tests-min-32-chars!!",
		Issuer:                    "vela-auth-test",
		Audience:                  "vela-platform-test",
		AccessTokenExpirationMin:  15,
		RefreshTokenExpirationDay: 7,
	}

	jwtSvc := auth.NewJWTService(jwtCfg)

	passwordHasher := crypto.NewBcryptHasher(4)
	totpSvc := auth.NewTOTPService("Vela-Test")

	emailCfg := config.EmailConfig{
		UseMock:   true,
		FromEmail: "test@vela.com",
		FromName:  "Vela Test",
	}
	emailSvc := email.NewEmailService(emailCfg)

	redisCache := cache.NewRedisCache(fmt.Sprintf("%s:%s", e2eRedisHost, e2eRedisPort), "", 0)

	authHandler := handlers.NewAuthHandler(
		userRepo, refreshRepo, jwtSvc, passwordHasher, totpSvc, emailSvc, uow, redisCache, loginAttemptRepo,
	)
	userHandler := handlers.NewUserHandler(userRepo, passwordHasher)
	healthHandler := handlers.NewHealthHandler()

	authMW := middleware.NewAuthMiddleware(jwtSvc)
	errorMW := middleware.NewErrorHandlingMiddleware()

	r := chi.NewRouter()
	r.Use(errorMW.Handle)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", healthHandler.Check)

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.RefreshToken)
		r.Post("/verify", authHandler.VerifyToken)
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

	return &e2eFixture{Router: r}
}

func e2eRequest(t *testing.T, router *chi.Mux, method, path string, body interface{}, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	var reqBody []byte
	if body != nil {
		reqBody, _ = json.Marshal(body)
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func TestE2E_Health(t *testing.T) {
	f := newE2EFixture(t)
	w := e2eRequest(t, f.Router, http.MethodGet, "/api/health", nil, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["status"] != "ok" {
		t.Fatalf("Expected status 'ok', got '%s'", resp["status"])
	}
}

func TestE2E_FullAuthFlow(t *testing.T) {
	f := newE2EFixture(t)

	// 1. Register
	registerBody := map[string]string{
		"email":       "e2e-test@example.com",
		"password":    "StrongPass1!",
		"username":    "e2etester",
		"displayName": "E2E Tester",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", registerBody, nil)

	if w.Code != http.StatusCreated {
		t.Fatalf("Register: expected 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	var regResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&regResp)

	accessToken := regResp["accessToken"].(string)
	refreshToken := regResp["refreshToken"].(string)

	if accessToken == "" || refreshToken == "" {
		t.Fatal("Register: accessToken or refreshToken is empty")
	}

	userMap := regResp["user"].(map[string]interface{})
	userID := userMap["id"].(string)
	if userID == "" {
		t.Fatal("Register: user id is empty")
	}

	// 2. Login
	loginBody := map[string]string{
		"email":    "e2e-test@example.com",
		"password": "StrongPass1!",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/login", loginBody, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Login: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var loginResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&loginResp)

	if loginResp["success"] != true {
		t.Fatal("Login: expected success to be true")
	}
	if loginResp["requires2FA"] != false {
		t.Fatal("Login: expected requires2FA to be false")
	}

	authResult := loginResp["authenticationResult"].(map[string]interface{})
	loginAccessToken := authResult["accessToken"].(string)
	loginRefreshToken := authResult["refreshToken"].(string)

	if loginAccessToken == "" || loginRefreshToken == "" {
		t.Fatal("Login: tokens are empty")
	}

	// 3. Refresh token
	refreshBody := map[string]string{
		"token": loginRefreshToken,
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/refresh", refreshBody, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Refresh: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var refreshResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&refreshResp)

	newAccessToken := refreshResp["accessToken"].(string)
	newRefreshToken := refreshResp["refreshToken"].(string)

	if newAccessToken == "" || newRefreshToken == "" {
		t.Fatal("Refresh: tokens are empty")
	}

	if newAccessToken == loginAccessToken {
		t.Log("Note: access token hasn't changed (same user claims)")
	}

	// 4. Verify token
	verifyBody := map[string]string{
		"token": newAccessToken,
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/verify", verifyBody, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Verify: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	// 5. Get profile
	w = e2eRequest(t, f.Router, http.MethodGet, "/api/v1/users/me/", nil, map[string]string{
		"Authorization": "Bearer " + newAccessToken,
	})

	if w.Code != http.StatusOK {
		t.Fatalf("GetProfile: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var profileResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&profileResp)

	if profileResp["email"] != "e2e-test@example.com" {
		t.Fatalf("GetProfile: expected email 'e2e-test@example.com', got '%v'", profileResp["email"])
	}

	// 6. Update profile
	updateBody := map[string]string{
		"displayName": "Updated E2E Tester",
	}
	w = e2eRequest(t, f.Router, http.MethodPatch, "/api/v1/users/me/", updateBody, map[string]string{
		"Authorization": "Bearer " + newAccessToken,
	})

	if w.Code != http.StatusOK {
		t.Fatalf("UpdateProfile: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	// 7. Change password
	changePwdBody := map[string]string{
		"currentPassword": "StrongPass1!",
		"newPassword":     "NewStrongPass2@",
		"confirmPassword": "NewStrongPass2@",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/users/me/change-password", changePwdBody, map[string]string{
		"Authorization": "Bearer " + newAccessToken,
	})

	if w.Code != http.StatusOK {
		t.Fatalf("ChangePassword: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	// 8. Login with new password
	loginBody2 := map[string]string{
		"email":    "e2e-test@example.com",
		"password": "NewStrongPass2@",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/login", loginBody2, nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Login2: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	// 9. Logout
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/logout", nil, map[string]string{
		"Authorization": "Bearer " + newAccessToken,
	})

	if w.Code != http.StatusOK {
		t.Fatalf("Logout: expected 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var logoutResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&logoutResp)
	if logoutResp["message"] != "Logged out successfully" {
		t.Fatalf("Logout: unexpected message '%v'", logoutResp["message"])
	}

	// 10. Refresh with old (revoked) refresh token should fail
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/refresh", refreshBody, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Refresh-revoked: expected 401, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestE2E_RegisterDuplicateEmail(t *testing.T) {
	f := newE2EFixture(t)

	body := map[string]string{
		"email":       "duplicate-email@example.com",
		"password":    "StrongPass1!",
		"username":    "dupemail1",
		"displayName": "Duplicate Email",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", body, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("First register: expected 201, got %d", w.Code)
	}

	// Same email, different username
	body2 := map[string]string{
		"email":       "duplicate-email@example.com",
		"password":    "StrongPass1!",
		"username":    "dupemail2",
		"displayName": "Duplicate Email 2",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", body2, nil)
	if w.Code != http.StatusConflict {
		t.Fatalf("Duplicate email: expected 409, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestE2E_LoginInvalidCredentials(t *testing.T) {
	f := newE2EFixture(t)

	body := map[string]string{
		"email":    "nonexistent@example.com",
		"password": "wrongpassword",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/login", body, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Expected 401, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestE2E_UnauthenticatedAccess(t *testing.T) {
	f := newE2EFixture(t)

	// Get profile without token
	w := e2eRequest(t, f.Router, http.MethodGet, "/api/v1/users/me/", nil, nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Expected 401, got %d", w.Code)
	}

	// Logout without token
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/logout", nil, nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Expected 401, got %d", w.Code)
	}
}

func TestE2E_RefreshInvalidToken(t *testing.T) {
	f := newE2EFixture(t)

	body := map[string]string{
		"token": "invalid-refresh-token-value",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/refresh", body, nil)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Expected 401, got %d. Body: %s", w.Code, w.Body.String())
	}
}

func TestE2E_AccountLocked_RateLimit(t *testing.T) {
	f := newE2EFixture(t)
	email := "ratelimit-test@example.com"

	// Register user
	registerBody := map[string]string{
		"email":       email,
		"password":    "StrongPass1!",
		"username":    "ratelimit1",
		"displayName": "Rate Limit Test",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", registerBody, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("Register: expected 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Set rate-limit counter to 5 in Redis (simulating 5 prior failed attempts)
	redisKey := "rate-limit:login" + email
	if err := testRedis.Set(context.Background(), redisKey, "5", 0).Err(); err != nil {
		t.Fatalf("Failed to set rate-limit key in Redis: %v", err)
	}

	// Login with valid credentials — should be blocked by rate limit
	loginBody := map[string]string{
		"email":    email,
		"password": "StrongPass1!",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/login", loginBody, nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 (rate-limited), got %d. Body: %s", w.Code, w.Body.String())
	}

	var errResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&errResp)
	if errResp["message"] != "[AUTH_007] account is inactive" {
		t.Fatalf("Expected account locked error message, got: %v", errResp["message"])
	}

	// Clean up Redis key
	testRedis.Del(context.Background(), redisKey)
}

func TestE2E_AccountLocked_Inactive(t *testing.T) {
	f := newE2EFixture(t)
	email := "inactive-test@example.com"

	// Register user
	registerBody := map[string]string{
		"email":       email,
		"password":    "StrongPass1!",
		"username":    "inactivet1",
		"displayName": "Inactive Test",
	}
	w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", registerBody, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("Register: expected 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	var regResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&regResp)
	userMap := regResp["user"].(map[string]interface{})
	userID := userMap["id"].(string)

	// Deactivate the user directly in the database
	_, err := testDB.Exec(context.Background(), "UPDATE users SET is_active = false WHERE id = $1", userID)
	if err != nil {
		t.Fatalf("Failed to deactivate user: %v", err)
	}

	// Login attempt should now return 403 (inactive account)
	loginBody := map[string]string{
		"email":    email,
		"password": "StrongPass1!",
	}
	w = e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/login", loginBody, nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("Expected 403 (inactive account), got %d. Body: %s", w.Code, w.Body.String())
	}

	var errResp map[string]interface{}
	json.NewDecoder(w.Body).Decode(&errResp)
	if errResp["message"] != "[AUTH_007] account is inactive" {
		t.Fatalf("Expected account locked error message, got: %v", errResp["message"])
	}
}

func TestE2E_RegisterInvalidFields(t *testing.T) {
	f := newE2EFixture(t)

	tests := []struct {
		name       string
		body       map[string]string
		wantStatus int
	}{
		{
			name:       "missing password",
			body:       map[string]string{"email": "test@example.com", "password": "", "username": "testuser1", "displayName": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing email",
			body:       map[string]string{"email": "", "password": "StrongPass1!", "username": "testuser2", "displayName": "Test User"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing display name",
			body:       map[string]string{"email": "test3@example.com", "password": "StrongPass1!", "username": "testuser3", "displayName": ""},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := e2eRequest(t, f.Router, http.MethodPost, "/api/v1/auth/register", tt.body, nil)
			if w.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d. Body: %s", tt.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}
