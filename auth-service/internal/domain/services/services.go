package services

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    string
}

type TokenService interface {
	GenerateTokens(user *entities.User) (TokenPair, error)
	ValidateToken(token string) (string, error)
	RefreshTokens(refreshToken string) (TokenPair, error)
}

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	VerifyPassword(hash, password string) bool
}

type TwoFAService interface {
	GenerateSecret(email string) (secret, qrCodeURL string)
	VerifyCode(secret, code string) bool
	GenerateBackupCodes() []string
}

type EmailService interface {
	SendWelcomeEmail(ctx context.Context, email, username, displayName string) error
	SendPasswordResetEmail(ctx context.Context, email, resetLink string) error
	Send2FACodeEmail(ctx context.Context, email, code string) error
}

type TemplateService interface {
	RenderTemplate(templateName string, data map[string]interface{}) (string, error)
}

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl int) error
	Delete(ctx context.Context, key string) error
}
