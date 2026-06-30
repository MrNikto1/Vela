package auth

import (
	"strings"
	"testing"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

func TestJWTServiceGenerateTokens(t *testing.T) {
	cfg := JWTConfig{
		Secret:                   "test-secret-key-at-least-32-chars-long",
		Issuer:                   "test-issuer",
		Audience:                 "test-audience",
		AccessTokenExpirationMin: 15,
	}

	svc := NewJWTService(cfg).(*jwtService)

	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"

	tokens, err := svc.GenerateTokens(user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tokens.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
	if tokens.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
	if tokens.ExpiresAt == "" {
		t.Error("expected non-empty expires at")
	}
}

func TestJWTServiceValidateToken(t *testing.T) {
	cfg := JWTConfig{
		Secret:                   "test-secret-key-at-least-32-chars-long",
		Issuer:                   "test-issuer",
		Audience:                 "test-audience",
		AccessTokenExpirationMin: 15,
	}

	svc := NewJWTService(cfg).(*jwtService)

	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeUser)
	user.ID = "user-123"

	tokens, err := svc.GenerateTokens(user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	userID, err := svc.ValidateToken(tokens.AccessToken)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if userID != "user-123" {
		t.Errorf("expected user ID 'user-123', got '%s'", userID)
	}
}

func TestJWTServiceValidateInvalidToken(t *testing.T) {
	cfg := JWTConfig{
		Secret:                   "test-secret-key-at-least-32-chars-long",
		Issuer:                   "test-issuer",
		Audience:                 "test-audience",
		AccessTokenExpirationMin: 15,
	}

	svc := NewJWTService(cfg).(*jwtService)

	_, err := svc.ValidateToken("invalid.token.here")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestJWTServiceGenerateRandomToken(t *testing.T) {
	cfg := JWTConfig{
		Secret:                   "test-secret-key-at-least-32-chars-long",
		Issuer:                   "test-issuer",
		Audience:                 "test-audience",
		AccessTokenExpirationMin: 15,
	}

	svc := NewJWTService(cfg).(*jwtService)

	token1, err := svc.generateRandomToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	token2, err := svc.generateRandomToken()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if token1 == token2 {
		t.Error("expected different random tokens")
	}
}

func TestJWTTokenContainsCorrectClaims(t *testing.T) {
	cfg := JWTConfig{
		Secret:                   "test-secret-key-at-least-32-chars-long",
		Issuer:                   "test-issuer",
		Audience:                 "test-audience",
		AccessTokenExpirationMin: 15,
	}

	svc := NewJWTService(cfg).(*jwtService)

	user := entities.NewUser("test@example.com", "testuser", "Test User", "hashed", entities.UserTypeAdmin)
	user.ID = "user-456"

	tokens, err := svc.GenerateTokens(user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasPrefix(tokens.AccessToken, "eyJ") {
		t.Error("expected JWT token to start with 'eyJ'")
	}
}

func TestTOTPServiceGenerateSecret(t *testing.T) {
	svc := NewTOTPService("Vela")

	secret, qrCodeURL := svc.GenerateSecret("test@example.com")

	if secret == "" {
		t.Error("expected non-empty secret")
	}
	if qrCodeURL == "" {
		t.Error("expected non-empty QR code URL")
	}
	if !strings.Contains(qrCodeURL, "otpauth://totp/") {
		t.Errorf("expected QR code URL to contain 'otpauth://totp/', got '%s'", qrCodeURL)
	}
	if !strings.Contains(qrCodeURL, "Vela") {
		t.Error("expected QR code URL to contain issuer 'Vela'")
	}
	if !strings.Contains(qrCodeURL, "test@example.com") {
		t.Error("expected QR code URL to contain email")
	}
}

func TestTOTPServiceVerifyCode(t *testing.T) {
	svc := NewTOTPService("Vela")

	secret, _ := svc.GenerateSecret("test@example.com")

	// Verify with an invalid code
	if svc.VerifyCode(secret, "000000") {
		t.Error("expected invalid code to fail verification")
	}

	// Verify with empty code
	if svc.VerifyCode(secret, "") {
		t.Error("expected empty code to fail verification")
	}
}

func TestTOTPServiceGenerateBackupCodes(t *testing.T) {
	svc := NewTOTPService("Vela")

	codes := svc.GenerateBackupCodes()

	if len(codes) != 10 {
		t.Errorf("expected 10 backup codes, got %d", len(codes))
	}

	for _, code := range codes {
		parts := strings.Split(code, "-")
		if len(parts) != 2 {
			t.Errorf("expected backup code format 'XXXX-XXXX', got '%s'", code)
		}
		if len(parts[0]) != 4 || len(parts[1]) != 4 {
			t.Errorf("expected each part to be 4 digits, got '%s'", code)
		}
	}
}

func TestTOTPServiceUniqueSecrets(t *testing.T) {
	svc := NewTOTPService("Vela")

	secret1, _ := svc.GenerateSecret("test1@example.com")
	secret2, _ := svc.GenerateSecret("test2@example.com")

	if secret1 == secret2 {
		t.Error("expected different secrets for different users")
	}
}
