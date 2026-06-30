package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/vela-platform/auth-service/internal/domain/entities"
	domainerrors "github.com/vela-platform/auth-service/internal/domain/errors"
	"github.com/vela-platform/auth-service/internal/domain/events"
	"github.com/vela-platform/auth-service/internal/domain/interfaces"
	"github.com/vela-platform/auth-service/internal/domain/services"
	"github.com/vela-platform/auth-service/internal/infrastructure/auth/federation"
)

type FederationHandler struct {
	providers      map[entities.IdentityProvider]federation.OAuthProvider
	fedRepo        interfaces.FederatedIdentityRepository
	userRepo       interfaces.UserRepository
	refreshRepo    interfaces.RefreshTokenRepository
	tokenService   services.TokenService
	passwordHasher services.PasswordHasher
	cacheService   services.CacheService
	frontendURL    string
}

func NewFederationHandler(
	providers map[entities.IdentityProvider]federation.OAuthProvider,
	fedRepo interfaces.FederatedIdentityRepository,
	userRepo interfaces.UserRepository,
	refreshRepo interfaces.RefreshTokenRepository,
	tokenService services.TokenService,
	passwordHasher services.PasswordHasher,
	cacheService services.CacheService,
	frontendURL string,
) *FederationHandler {
	return &FederationHandler{
		providers:      providers,
		fedRepo:        fedRepo,
		userRepo:       userRepo,
		refreshRepo:    refreshRepo,
		tokenService:   tokenService,
		passwordHasher: passwordHasher,
		cacheService:   cacheService,
		frontendURL:    frontendURL,
	}
}

func (h *FederationHandler) getProvider(name entities.IdentityProvider) (federation.OAuthProvider, error) {
	p, ok := h.providers[name]
	if !ok {
		return nil, domainerrors.ProviderNotFoundError{Provider: string(name)}
	}
	return p, nil
}

func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (h *FederationHandler) Begin(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	provider, ok := entities.ParseProvider(providerName)
	if !ok {
		WriteError(w, http.StatusBadRequest, domainerrors.ProviderNotFoundError{Provider: providerName}.Error(), "AUTH_011")
		return
	}

	p, err := h.getProvider(provider)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error(), "AUTH_011")
		return
	}

	state, err := generateState()
	if err != nil {
		log.Printf("Error generating OAuth state: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to initiate login", "")
		return
	}

	if err := h.cacheService.Set(r.Context(), "oauth:state:"+state, providerName, 600); err != nil {
		log.Printf("Error caching OAuth state: %v", err)
	}

	authURL := p.AuthURL(state)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *FederationHandler) Callback(w http.ResponseWriter, r *http.Request) {
	providerName := chi.URLParam(r, "provider")
	provider, ok := entities.ParseProvider(providerName)
	if !ok {
		WriteError(w, http.StatusBadRequest, domainerrors.ProviderNotFoundError{Provider: providerName}.Error(), "AUTH_011")
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		WriteError(w, http.StatusBadRequest, "Missing authorization code", "")
		return
	}

	state := r.URL.Query().Get("state")
	if state == "" {
		WriteError(w, http.StatusBadRequest, "Missing state parameter", "")
		return
	}

	cachedProvider, err := h.cacheService.Get(r.Context(), "oauth:state:"+state)
	if err != nil || cachedProvider == "" {
		WriteError(w, http.StatusUnauthorized, domainerrors.OAuthStateMismatchError{}.Error(), "AUTH_014")
		return
	}
	h.cacheService.Delete(r.Context(), "oauth:state:"+state)

	p, err := h.getProvider(provider)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error(), "AUTH_011")
		return
	}

	ctx := r.Context()

	token, err := p.ExchangeCode(ctx, code)
	if err != nil {
		log.Printf("Token exchange failed for %s: %v", providerName, err)
		WriteError(w, http.StatusBadGateway, "Failed to authenticate with provider", "")
		return
	}

	userInfo, err := p.FetchUserInfo(ctx, token)
	if err != nil {
		log.Printf("Failed to fetch user info from %s: %v", providerName, err)
		WriteError(w, http.StatusBadGateway, "Failed to fetch user info", "")
		return
	}

	existing, err := h.fedRepo.GetByProvider(ctx, provider, userInfo.ProviderID)
	if err != nil {
		log.Printf("Error checking federated identity: %v", err)
	}

	var user *entities.User

	if existing != nil {
		user, err = h.userRepo.GetByID(ctx, existing.UserID)
		if err != nil || user == nil || !user.IsActive {
			WriteError(w, http.StatusUnauthorized, "User account not found or inactive", "AUTH_006")
			return
		}
	} else {
		if userInfo.Email != "" {
			user, err = h.userRepo.GetByEmail(ctx, userInfo.Email)
			if err == nil && user != nil {
				if !user.IsActive {
					WriteError(w, http.StatusForbidden, "User account is inactive", "AUTH_007")
					return
				}
			}
		}

		if user == nil {
			passwordHash, hashErr := h.passwordHasher.HashPassword(uuid.New().String())
			if hashErr != nil {
				WriteError(w, http.StatusInternalServerError, "Failed to create user", "")
				return
			}

			username := userInfo.DisplayName
			if username == "" {
				username = "user_" + uuid.New().String()[:8]
			}

			user = entities.NewUser(userInfo.Email, username, userInfo.DisplayName, passwordHash, entities.UserTypeUser)
			user.ID = uuid.New().String()
			user.IsVerified = true
			user.EmailVerified = userInfo.Email != ""

			if err := h.userRepo.Create(ctx, user); err != nil {
				log.Printf("Failed to create user from federation: %v", err)
				WriteError(w, http.StatusInternalServerError, "Failed to create user", "")
				return
			}

			user.AddDomainEvent(events.NewUserRegisteredEvent(user.ID, user.Email))
		}

		fedIdentity := entities.NewFederatedIdentity(
			user.ID, provider, userInfo.ProviderID, userInfo.Email,
			userInfo.DisplayName, userInfo.AvatarURL,
			token.AccessToken, token.RefreshToken, nil,
		)
		fedIdentity.ID = uuid.New().String()

		if err := h.fedRepo.Create(ctx, fedIdentity); err != nil {
			log.Printf("Failed to save federated identity: %v", err)
			WriteError(w, http.StatusInternalServerError, "Failed to link account", "")
			return
		}

		user.AddDomainEvent(events.NewFederatedAccountLinkedEvent(user.ID, string(provider), userInfo.ProviderID, userInfo.Email))
	}

	if user == nil {
		WriteError(w, http.StatusInternalServerError, "Failed to resolve user", "")
		return
	}

	tokens, err := h.tokenService.GenerateTokens(user)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate tokens", "")
		return
	}

	now := time.Now().UTC()
	refreshToken := entities.NewRefreshToken(user.ID, tokens.RefreshToken, now.AddDate(0, 0, 7), strPtr("web"), strPtr("oauth_"+string(provider)), now)
	refreshToken.ID = uuid.New().String()
	if err := h.refreshRepo.Create(ctx, refreshToken); err != nil {
		log.Printf("Error creating refresh token: %v", err)
	}

	redirectURL := h.frontendURL + "/auth/callback?access_token=" + tokens.AccessToken +
		"&refresh_token=" + tokens.RefreshToken +
		"&expires_at=" + tokens.ExpiresAt
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

type linkProviderRequest struct {
	Provider string `json:"provider"`
	Code     string `json:"code"`
	State    string `json:"state"`
}

func (h *FederationHandler) Link(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	var req linkProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	provider, ok := entities.ParseProvider(req.Provider)
	if !ok {
		WriteError(w, http.StatusBadRequest, domainerrors.ProviderNotFoundError{Provider: req.Provider}.Error(), "AUTH_011")
		return
	}

	p, err := h.getProvider(provider)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error(), "AUTH_011")
		return
	}

	ctx := r.Context()

	cachedProvider, cacheErr := h.cacheService.Get(ctx, "oauth:state:"+req.State)
	if cacheErr != nil || cachedProvider == "" {
		WriteError(w, http.StatusBadRequest, "Invalid or expired state parameter", "AUTH_014")
		return
	}
	h.cacheService.Delete(ctx, "oauth:state:"+req.State)

	token, err := p.ExchangeCode(ctx, req.Code)
	if err != nil {
		log.Printf("Token exchange failed for link %s: %v", req.Provider, err)
		WriteError(w, http.StatusBadGateway, "Failed to authenticate with provider", "")
		return
	}

	userInfo, err := p.FetchUserInfo(ctx, token)
	if err != nil {
		log.Printf("Failed to fetch user info for link %s: %v", req.Provider, err)
		WriteError(w, http.StatusBadGateway, "Failed to fetch user info", "")
		return
	}

	existing, _ := h.fedRepo.GetByProvider(ctx, provider, userInfo.ProviderID)
	if existing != nil {
		if existing.UserID != userID {
			WriteError(w, http.StatusConflict, "This provider account is already linked to another user", "")
			return
		}
		WriteError(w, http.StatusConflict, domainerrors.FederatedIdentityAlreadyLinkedError{Provider: req.Provider}.Error(), "AUTH_012")
		return
	}

	fedIdentity := entities.NewFederatedIdentity(
		userID, provider, userInfo.ProviderID, userInfo.Email,
		userInfo.DisplayName, userInfo.AvatarURL,
		token.AccessToken, token.RefreshToken, nil,
	)
	fedIdentity.ID = uuid.New().String()

	if err := h.fedRepo.Create(ctx, fedIdentity); err != nil {
		log.Printf("Failed to link federated identity: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to link account", "")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message":  "Provider linked successfully",
		"provider": req.Provider,
		"email":    userInfo.Email,
	})
}

func (h *FederationHandler) Unlink(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	providerName := chi.URLParam(r, "provider")
	provider, ok := entities.ParseProvider(providerName)
	if !ok {
		WriteError(w, http.StatusBadRequest, domainerrors.ProviderNotFoundError{Provider: providerName}.Error(), "AUTH_011")
		return
	}

	ctx := r.Context()
	identities, err := h.fedRepo.ListByUserID(ctx, userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list identities", "")
		return
	}

	if len(identities) <= 1 {
		refreshTokens, _ := h.refreshRepo.GetActiveByUserID(ctx, userID)
		if len(refreshTokens) == 0 {
			user, _ := h.userRepo.GetByID(ctx, userID)
			if user != nil && user.PasswordHash == "" {
				WriteError(w, http.StatusBadRequest, "Cannot unlink only authentication method", "")
				return
			}
		}
	}

	var target *entities.FederatedIdentity
	for _, id := range identities {
		if id.Provider == provider {
			target = id
			break
		}
	}

	if target == nil {
		WriteError(w, http.StatusNotFound, domainerrors.FederatedIdentityNotFoundError{Provider: providerName}.Error(), "AUTH_013")
		return
	}

	if err := h.fedRepo.Delete(ctx, target.ID); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to unlink provider", "")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message":  "Provider unlinked successfully",
		"provider": providerName,
	})
}

func (h *FederationHandler) ListIdentities(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	identities, err := h.fedRepo.ListByUserID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to list identities", "")
		return
	}

	type identityDTO struct {
		Provider    string `json:"provider"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
		AvatarURL   string `json:"avatarUrl"`
		LinkedAt    string `json:"linkedAt"`
	}

	result := make([]identityDTO, 0, len(identities))
	for _, id := range identities {
		result = append(result, identityDTO{
			Provider:    string(id.Provider),
			Email:       id.Email,
			DisplayName: id.DisplayName,
			AvatarURL:   id.AvatarURL,
			LinkedAt:    id.LinkedAt.Format(time.RFC3339),
		})
	}

	writeJSON(w, http.StatusOK, result)
}
