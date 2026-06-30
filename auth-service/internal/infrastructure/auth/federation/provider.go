package federation

import (
	"context"

	"github.com/vela-platform/auth-service/internal/domain/entities"
)

type ProviderUserInfo struct {
	Provider    entities.IdentityProvider
	ProviderID  string
	Email       string
	DisplayName string
	AvatarURL   string
}

type TokenResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    int64
}

type OAuthProvider interface {
	Name() entities.IdentityProvider
	AuthURL(state string) string
	ExchangeCode(ctx context.Context, code string) (*TokenResult, error)
	FetchUserInfo(ctx context.Context, token *TokenResult) (*ProviderUserInfo, error)
}
