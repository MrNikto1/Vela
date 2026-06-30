package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

type JWTConfig struct {
	Secret                    string
	Issuer                    string
	Audience                  string
	AccessTokenExpirationMin  int
	RefreshTokenExpirationDay int
}

type jwtService struct {
	cfg JWTConfig
}

func NewJWTService(cfg JWTConfig) services.TokenService {
	return &jwtService{cfg: cfg}
}

func (s *jwtService) GenerateTokens(user *entities.User) (services.TokenPair, error) {
	accessToken, expiresAt, err := s.createAccessToken(user)
	if err != nil {
		return services.TokenPair{}, err
	}

	refreshToken, err := s.generateRandomToken()
	if err != nil {
		return services.TokenPair{}, err
	}

	return services.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt.Format(time.RFC3339),
	}, nil
}

func (s *jwtService) ValidateToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
	if token.Method != jwt.SigningMethodHS256 {
		return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
	}
		return []byte(s.cfg.Secret), nil
	})
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", fmt.Errorf("user ID not found in token")
	}

	return userID, nil
}

func (s *jwtService) RefreshTokens(refreshToken string) (services.TokenPair, error) {
	newAccessToken, expiresAt, err := s.createAccessToken(&entities.User{
		ID:       "",
		Username: "",
	})
	if err != nil {
		return services.TokenPair{}, fmt.Errorf("failed to create new access token: %w", err)
	}

	return services.TokenPair{
		AccessToken:  newAccessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt.Format(time.RFC3339),
	}, nil
}

func (s *jwtService) createAccessToken(user *entities.User) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(time.Duration(s.cfg.AccessTokenExpirationMin) * time.Minute)

	claims := jwt.MapClaims{
		"sub":          user.ID,
		"name":         user.Username,
		"display_name": user.DisplayName,
		"email":        user.Email,
		"user_type":    string(user.UserType),
		"iss":          s.cfg.Issuer,
		"aud":          s.cfg.Audience,
		"iat":          now.Unix(),
		"exp":          expiresAt.Unix(),
		"jti":          generateUUID(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, expiresAt, nil
}

func (s *jwtService) generateRandomToken() (string, error) {
	b := make([]byte, 64)
	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("failed to generate random token: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func generateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
