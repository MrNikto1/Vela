package entities

import "time"

type IdentityProvider string

const (
	ProviderGoogle IdentityProvider = "google"
	ProviderGitHub IdentityProvider = "github"
)

func ValidProviders() []IdentityProvider {
	return []IdentityProvider{ProviderGoogle, ProviderGitHub}
}

func ParseProvider(s string) (IdentityProvider, bool) {
	switch IdentityProvider(s) {
	case ProviderGoogle, ProviderGitHub:
		return IdentityProvider(s), true
	default:
		return "", false
	}
}

type FederatedIdentity struct {
	ID           string
	UserID       string
	Provider     IdentityProvider
	ProviderID   string
	Email        string
	DisplayName  string
	AvatarURL    string
	AccessToken  string
	RefreshToken string
	ExpiresAt    *time.Time
	LinkedAt     time.Time
	LastUsedAt   *time.Time
}

func NewFederatedIdentity(userID string, provider IdentityProvider, providerID, email, displayName, avatarURL, accessToken, refreshToken string, expiresAt *time.Time) *FederatedIdentity {
	return &FederatedIdentity{
		ID:           "",
		UserID:       userID,
		Provider:     provider,
		ProviderID:   providerID,
		Email:        email,
		DisplayName:  displayName,
		AvatarURL:    avatarURL,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
		LinkedAt:     time.Now().UTC(),
	}
}
