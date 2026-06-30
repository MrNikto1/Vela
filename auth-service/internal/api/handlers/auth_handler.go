package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vela-platform/auth-service/internal/api"
	"github.com/vela-platform/auth-service/internal/api/requests"
	"github.com/vela-platform/auth-service/internal/api/responses"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	domainerrors "github.com/vela-platform/auth-service/internal/domain/errors"
	"github.com/vela-platform/auth-service/internal/domain/events"
	"github.com/vela-platform/auth-service/internal/domain/interfaces"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

type AuthHandler struct {
	userRepo         interfaces.UserRepository
	refreshRepo      interfaces.RefreshTokenRepository
	tokenService     services.TokenService
	passwordHasher   services.PasswordHasher
	twoFAService     services.TwoFAService
	emailService     services.EmailService
	uow              interfaces.UnitOfWork
	cacheService     services.CacheService
	loginAttemptRepo interfaces.LoginAttemptRepository
}

func NewAuthHandler(
	userRepo interfaces.UserRepository,
	refreshRepo interfaces.RefreshTokenRepository,
	tokenService services.TokenService,
	passwordHasher services.PasswordHasher,
	twoFAService services.TwoFAService,
	emailService services.EmailService,
	uow interfaces.UnitOfWork,
	cacheservice services.CacheService,
	loginAttemptRepo interfaces.LoginAttemptRepository,
) *AuthHandler {
	return &AuthHandler{
		userRepo:         userRepo,
		refreshRepo:      refreshRepo,
		tokenService:     tokenService,
		passwordHasher:   passwordHasher,
		twoFAService:     twoFAService,
		emailService:     emailService,
		uow:              uow,
		cacheService:     cacheservice,
		loginAttemptRepo: loginAttemptRepo,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req requests.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if req.Email == "" || req.Password == "" || req.DisplayName == "" {
		WriteError(w, http.StatusBadRequest, "Email, password and display name are required", "")
		return
	}

	ctx := r.Context()
	exists, err := h.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		log.Printf("Error checking email existence: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to check email", "")
		return
	}
	if exists {
		WriteError(w, http.StatusConflict, domainerrors.UserAlreadyExistsError{Identifier: req.Email}.Error(), "AUTH_002")
		return
	}

	exists, err = h.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to check username", "")
		return
	}
	if exists {
		WriteError(w, http.StatusConflict, domainerrors.UserAlreadyExistsError{Identifier: req.Username}.Error(), "AUTH_002")
		return
	}

	passwordHash, err := h.passwordHasher.HashPassword(req.Password)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to process password", "")
		return
	}

	userType := entities.UserTypeUser
	if req.UserType != "" {
		userType = entities.UserType(req.UserType)
	}

	if req.Username == "" {
		req.Username = req.Email[:strings.Index(req.Email, "@")]
	}
	user := entities.NewUser(req.Email, req.Username, req.DisplayName, passwordHash, userType)
	user.ID = uuid.New().String()
	user.AddDomainEvent(events.NewUserRegisteredEvent(user.ID, user.Email))

	if err := h.userRepo.Create(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to create user", "")

		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = h.emailService.SendWelcomeEmail(ctx, req.Email, req.Username, req.DisplayName)
	}()

	tokens, err := h.tokenService.GenerateTokens(user)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate tokens", "")
		return
	}

	now := time.Now().UTC()
	refreshToken := entities.NewRefreshToken(user.ID, tokens.RefreshToken, now.AddDate(0, 0, 7), strPtr("web"), strPtr("device_default"), now)
	refreshToken.ID = uuid.New().String()
	if err := h.refreshRepo.Create(ctx, refreshToken); err != nil {
		log.Printf("Error creating refresh token during registration: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to save refresh token", "")
		return
	}

	resp := responses.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
		User: responses.UserProfileDTO{
			ID:          user.ID,
			Email:       user.Email,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			UserType:    string(user.UserType),
			MFAEnabled:  user.MfaEnabled,
			CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		},
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req requests.LoginRequest
	_ = api.ClientIP(r)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}
	if req.Email == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "Email and password are required", "")
		return
	}

	key := "rate-limit:login" + req.Email
	val, err := h.cacheService.Get(r.Context(), key)
	if err == nil && val != "" {
		count, _ := strconv.Atoi(val)
		if count >= 5 {
			WriteError(w, http.StatusForbidden, domainerrors.AccountLockedError{}.Error(), "AUTH_007")
			return
		}
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByEmail(ctx, req.Email)
	if err != nil || user == nil || !h.passwordHasher.VerifyPassword(user.PasswordHash, req.Password) {
		WriteError(w, http.StatusUnauthorized, domainerrors.InvalidCredentialsError{}.Error(), "AUTH_001")

		key := "rate-limit:login" + req.Email
		val, _ = h.cacheService.Get(ctx, key)
		count, _ := strconv.Atoi(val)
		count++
		h.cacheService.Set(ctx, key, strconv.Itoa(count), 9000)

		ip := api.ClientIP(r)
		uid := ""
		if user != nil {
			uid = user.ID
		}
		h.loginAttemptRepo.Create(ctx, &entities.LoginAttempt{
			ID:            uuid.New().String(),
			UserID:        uid,
			Email:         &req.Email,
			UserAgent:     strPtr(r.UserAgent()),
			FailureReason: strPtr("invalid_credentials"),
			AttemptAt:     time.Now().UTC(),
			IPAddress:     ip,
			Success:       false,
		})

		if count >= 5 && user != nil {
			user.AddDomainEvent(events.NewAccountLockedEvent(user.ID, req.Email, "brute_force"))
		}
		return
	}
	if !user.IsActive {
		WriteError(w, http.StatusForbidden, domainerrors.AccountLockedError{}.Error(), "AUTH_007")
		return
	}
	if user.MfaEnabled {
		writeJSON(w, http.StatusOK, responses.LoginResponse{
			Success:       false,
			Requires2FA:   true,
			AuthSessionID: strPtr(uuid.New().String()),
		})
		return
	}

	tokens, err := h.tokenService.GenerateTokens(user)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate tokens", "")
		return
	}

	now := time.Now().UTC()
	refreshToken := entities.NewRefreshToken(user.ID, tokens.RefreshToken, now.AddDate(0, 0, 7), strPtr("web"), strPtr("device_default"), now)
	refreshToken.ID = uuid.New().String()
	if err := h.refreshRepo.Create(ctx, refreshToken); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to save refresh token", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.LoginResponse{
		Success:     true,
		Requires2FA: false,
		Authentication: &responses.AuthResponse{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
			ExpiresAt:    tokens.ExpiresAt,
			User: responses.UserProfileDTO{
				ID:          user.ID,
				Email:       user.Email,
				Username:    user.Username,
				DisplayName: user.DisplayName,
				UserType:    string(user.UserType),
				MFAEnabled:  user.MfaEnabled,
				CreatedAt:   user.CreatedAt.Format(time.RFC3339),
			},
		},
	})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req requests.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	ctx := r.Context()
	refreshToken, err := h.refreshRepo.GetByToken(ctx, req.Token)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, domainerrors.InvalidTokenError{}.Error(), "AUTH_003")
		return
	}
	if refreshToken == nil {
		WriteError(w, http.StatusUnauthorized, domainerrors.InvalidTokenError{}.Error(), "AUTH_003")
		return
	}
	if !refreshToken.IsActive() {
		if refreshToken.IsExpired() {
			WriteError(w, http.StatusUnauthorized, domainerrors.TokenExpiredError{}.Error(), "AUTH_004")
		} else {
			WriteError(w, http.StatusUnauthorized, domainerrors.TokenRevokedError{}.Error(), "AUTH_005")
		}
		return
	}

	user, err := h.userRepo.GetByID(ctx, refreshToken.UserID)
	if err != nil || user == nil || !user.IsActive {
		WriteError(w, http.StatusUnauthorized, domainerrors.UserNotFoundError{UserID: refreshToken.UserID}.Error(), "AUTH_006")
		return
	}

	reason := "Used for refresh"
	refreshToken.Revoke(&reason)
	_ = h.refreshRepo.Update(ctx, refreshToken)

	tokens, err := h.tokenService.GenerateTokens(user)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate tokens", "")
		return
	}

	now := time.Now().UTC()
	newRefreshToken := entities.NewRefreshToken(user.ID, tokens.RefreshToken, now.AddDate(0, 0, 7), strPtr("web"), strPtr("device_default"), now)
	newRefreshToken.ID = uuid.New().String()
	if err := h.refreshRepo.Create(ctx, newRefreshToken); err != nil {
		log.Printf("Error creating refresh token during refresh: %v", err)
		WriteError(w, http.StatusInternalServerError, "Failed to save refresh token", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
		User: responses.UserProfileDTO{
			ID:          user.ID,
			Email:       user.Email,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			UserType:    string(user.UserType),
			MFAEnabled:  user.MfaEnabled,
			CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		},
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	ctx := r.Context()
	if err := h.refreshRepo.RevokeAllForUser(ctx, userID, "User logout"); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to logout", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.SuccessResponse{Message: "Logged out successfully"})
}

func (h *AuthHandler) Enable2FA(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, domainerrors.UserNotFoundError{UserID: userID}.Error(), "AUTH_006")
		return
	}

	secret, qrCodeURL := h.twoFAService.GenerateSecret(user.Email)
	backupCodes := h.twoFAService.GenerateBackupCodes()

	user.EnableTwoFactorAuthentication(secret)
	if err := h.userRepo.Update(ctx, user); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to update user", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.Enable2FAResponse{
		Secret:      secret,
		QrCodeURL:   qrCodeURL,
		BackupCodes: backupCodes,
	})
}

func (h *AuthHandler) VerifyToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	if req.Token == "" {
		WriteError(w, http.StatusBadRequest, "Token is required", "")
		return
	}

	userID, err := h.tokenService.ValidateToken(req.Token)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "Invalid token", "AUTH_401")
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusNotFound, "User not found", "AUTH_404")
		return
	}
	if user == nil {
		WriteError(w, http.StatusNotFound, "User not found", "AUTH_404")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "token verified",
		"data": map[string]interface{}{
			"valid":  true,
			"userId": user.ID,
			"email":  user.Email,
		},
	})
}

func (h *AuthHandler) Verify2FA(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	if userID == "" {
		WriteError(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	var req requests.Verify2FARequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body", "")
		return
	}

	ctx := r.Context()
	user, err := h.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		WriteError(w, http.StatusNotFound, domainerrors.UserNotFoundError{UserID: userID}.Error(), "AUTH_006")
		return
	}

	if !user.MfaEnabled || user.MfaSecret == nil {
		WriteError(w, http.StatusBadRequest, domainerrors.TwoFactorRequiredError{}.Error(), "AUTH_008")
		return
	}

	if req.Code == "" || !h.twoFAService.VerifyCode(*user.MfaSecret, req.Code) {
		WriteError(w, http.StatusUnauthorized, domainerrors.Invalid2FACodeError{}.Error(), "AUTH_009")
		return
	}

	tokens, err := h.tokenService.GenerateTokens(user)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate tokens", "")
		return
	}

	now := time.Now().UTC()
	refreshToken := entities.NewRefreshToken(user.ID, tokens.RefreshToken, now.AddDate(0, 0, 7), strPtr("web"), strPtr("device_default"), now)
	refreshToken.ID = uuid.New().String()
	if err := h.refreshRepo.Create(ctx, refreshToken); err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to save refresh token", "")
		return
	}

	writeJSON(w, http.StatusOK, responses.AuthResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
		User: responses.UserProfileDTO{
			ID:          user.ID,
			Email:       user.Email,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			UserType:    string(user.UserType),
			MFAEnabled:  user.MfaEnabled,
			CreatedAt:   user.CreatedAt.Format(time.RFC3339),
		},
	})
}
