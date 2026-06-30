package tests

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

type MockUserRepo struct {
	GetByIDFunc              func(ctx context.Context, id string) (*entities.User, error)
	GetByEmailFunc           func(ctx context.Context, email string) (*entities.User, error)
	GetByEmailWithRolesFunc  func(ctx context.Context, email string) (*entities.User, error)
	GetByUsernameFunc        func(ctx context.Context, username string) (*entities.User, error)
	GetByEmailOrUsernameFunc func(ctx context.Context, emailOrUsername string) (*entities.User, error)
	ExistsByEmailFunc        func(ctx context.Context, email string) (bool, error)
	ExistsByUsernameFunc     func(ctx context.Context, username string) (bool, error)
	CreateFunc               func(ctx context.Context, user *entities.User) error
	UpdateFunc               func(ctx context.Context, user *entities.User) error
	SearchByQueryFunc        func(ctx context.Context, query string, limit int) ([]entities.User, error)
}

func (m *MockUserRepo) SearchByQuery(ctx context.Context, query string, limit int) ([]entities.User, error) {
	if m.SearchByQueryFunc != nil {
		return m.SearchByQueryFunc(ctx, query, limit)
	}
	return nil, nil
}

func (m *MockUserRepo) GetByID(ctx context.Context, id string) (*entities.User, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockUserRepo) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	if m.GetByEmailFunc != nil {
		return m.GetByEmailFunc(ctx, email)
	}
	return nil, nil
}

func (m *MockUserRepo) GetByEmailWithRoles(ctx context.Context, email string) (*entities.User, error) {
	if m.GetByEmailWithRolesFunc != nil {
		return m.GetByEmailWithRolesFunc(ctx, email)
	}
	return nil, nil
}

func (m *MockUserRepo) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	if m.GetByUsernameFunc != nil {
		return m.GetByUsernameFunc(ctx, username)
	}
	return nil, nil
}

func (m *MockUserRepo) GetByEmailOrUsername(ctx context.Context, emailOrUsername string) (*entities.User, error) {
	if m.GetByEmailOrUsernameFunc != nil {
		return m.GetByEmailOrUsernameFunc(ctx, emailOrUsername)
	}
	return nil, nil
}

func (m *MockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	if m.ExistsByEmailFunc != nil {
		return m.ExistsByEmailFunc(ctx, email)
	}
	return false, nil
}

func (m *MockUserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	if m.ExistsByUsernameFunc != nil {
		return m.ExistsByUsernameFunc(ctx, username)
	}
	return false, nil
}

func (m *MockUserRepo) Create(ctx context.Context, user *entities.User) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, user)
	}
	return nil
}

func (m *MockUserRepo) Update(ctx context.Context, user *entities.User) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, user)
	}
	return nil
}

type MockRefreshRepo struct {
	GetByTokenFunc        func(ctx context.Context, token string) (*entities.RefreshToken, error)
	GetActiveByUserIDFunc func(ctx context.Context, userID string) ([]*entities.RefreshToken, error)
	CreateFunc            func(ctx context.Context, token *entities.RefreshToken) error
	UpdateFunc            func(ctx context.Context, token *entities.RefreshToken) error
	RevokeAllForUserFunc  func(ctx context.Context, userID, reason string) error
}

func (m *MockRefreshRepo) GetByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	if m.GetByTokenFunc != nil {
		return m.GetByTokenFunc(ctx, token)
	}
	return nil, nil
}

func (m *MockRefreshRepo) GetActiveByUserID(ctx context.Context, userID string) ([]*entities.RefreshToken, error) {
	if m.GetActiveByUserIDFunc != nil {
		return m.GetActiveByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *MockRefreshRepo) Create(ctx context.Context, token *entities.RefreshToken) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, token)
	}
	return nil
}

func (m *MockRefreshRepo) Update(ctx context.Context, token *entities.RefreshToken) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, token)
	}
	return nil
}

func (m *MockRefreshRepo) RevokeAllForUser(ctx context.Context, userID, reason string) error {
	if m.RevokeAllForUserFunc != nil {
		return m.RevokeAllForUserFunc(ctx, userID, reason)
	}
	return nil
}

type MockLoginAttemptRepo struct {
	CreateFunc func(ctx context.Context, attempt *entities.LoginAttempt) error
}

func (m *MockLoginAttemptRepo) Create(ctx context.Context, attempt *entities.LoginAttempt) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, attempt)
	}
	return nil
}

type MockUnitOfWork struct {
	BeginFunc    func(ctx context.Context) error
	CommitFunc   func(ctx context.Context) error
	RollbackFunc func(ctx context.Context) error
}

func (m *MockUnitOfWork) Begin(ctx context.Context) error {
	if m.BeginFunc != nil {
		return m.BeginFunc(ctx)
	}
	return nil
}

func (m *MockUnitOfWork) Commit(ctx context.Context) error {
	if m.CommitFunc != nil {
		return m.CommitFunc(ctx)
	}
	return nil
}

func (m *MockUnitOfWork) Rollback(ctx context.Context) error {
	if m.RollbackFunc != nil {
		return m.RollbackFunc(ctx)
	}
	return nil
}

type MockTokenService struct {
	GenerateTokensFunc func(user *entities.User) (services.TokenPair, error)
	ValidateTokenFunc  func(token string) (string, error)
	RefreshTokensFunc  func(refreshToken string) (services.TokenPair, error)
}

func (m *MockTokenService) GenerateTokens(user *entities.User) (services.TokenPair, error) {
	if m.GenerateTokensFunc != nil {
		return m.GenerateTokensFunc(user)
	}
	return services.TokenPair{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		ExpiresAt:    "2026-06-13T12:00:00Z",
	}, nil
}

func (m *MockTokenService) ValidateToken(token string) (string, error) {
	if m.ValidateTokenFunc != nil {
		return m.ValidateTokenFunc(token)
	}
	return token, nil
}

func (m *MockTokenService) RefreshTokens(refreshToken string) (services.TokenPair, error) {
	if m.RefreshTokensFunc != nil {
		return m.RefreshTokensFunc(refreshToken)
	}
	return services.TokenPair{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		ExpiresAt:    "2026-06-13T12:00:00Z",
	}, nil
}

type MockPasswordHasher struct {
	HashPasswordFunc   func(password string) (string, error)
	VerifyPasswordFunc func(hash, password string) bool
}

func (m *MockPasswordHasher) HashPassword(password string) (string, error) {
	if m.HashPasswordFunc != nil {
		return m.HashPasswordFunc(password)
	}
	return "hashed-password", nil
}

func (m *MockPasswordHasher) VerifyPassword(hash, password string) bool {
	if m.VerifyPasswordFunc != nil {
		return m.VerifyPasswordFunc(hash, password)
	}
	return false
}

type MockTwoFAService struct {
	GenerateSecretFunc      func(email string) (secret, qrCodeURL string)
	VerifyCodeFunc          func(secret, code string) bool
	GenerateBackupCodesFunc func() []string
}

func (m *MockTwoFAService) GenerateSecret(email string) (string, string) {
	if m.GenerateSecretFunc != nil {
		return m.GenerateSecretFunc(email)
	}
	return "totp-secret", "otpauth://totp/Vela:test@example.com"
}

func (m *MockTwoFAService) VerifyCode(secret, code string) bool {
	if m.VerifyCodeFunc != nil {
		return m.VerifyCodeFunc(secret, code)
	}
	return true
}

func (m *MockTwoFAService) GenerateBackupCodes() []string {
	if m.GenerateBackupCodesFunc != nil {
		return m.GenerateBackupCodesFunc()
	}
	return []string{"1234-5678", "9012-3456"}
}

type MockEmailService struct {
	SendWelcomeEmailFunc       func(ctx context.Context, email, username, displayName string) error
	SendPasswordResetEmailFunc func(ctx context.Context, email, resetLink string) error
	Send2FACodeEmailFunc       func(ctx context.Context, email, code string) error
}

func (m *MockEmailService) SendWelcomeEmail(ctx context.Context, email, username, displayName string) error {
	if m.SendWelcomeEmailFunc != nil {
		return m.SendWelcomeEmailFunc(ctx, email, username, displayName)
	}
	return nil
}

func (m *MockEmailService) SendPasswordResetEmail(ctx context.Context, email, resetLink string) error {
	if m.SendPasswordResetEmailFunc != nil {
		return m.SendPasswordResetEmailFunc(ctx, email, resetLink)
	}
	return nil
}

func (m *MockEmailService) Send2FACodeEmail(ctx context.Context, email, code string) error {
	if m.Send2FACodeEmailFunc != nil {
		return m.Send2FACodeEmailFunc(ctx, email, code)
	}
	return nil
}

type MockCacheService struct {
	GetFunc    func(ctx context.Context, key string) (string, error)
	SetFunc    func(ctx context.Context, key, value string, ttl int) error
	DeleteFunc func(ctx context.Context, key string) error
}

func (m *MockCacheService) Get(ctx context.Context, key string) (string, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, key)
	}
	return "", nil
}

func (m *MockCacheService) Set(ctx context.Context, key, value string, ttl int) error {
	if m.SetFunc != nil {
		return m.SetFunc(ctx, key, value, ttl)
	}
	return nil
}

func (m *MockCacheService) Delete(ctx context.Context, key string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, key)
	}
	return nil
}
