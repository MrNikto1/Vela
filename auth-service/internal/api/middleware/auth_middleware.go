package middleware

import (
	"net/http"
	"strings"

	"github.com/vela-platform/auth-service/internal/api/handlers"
	"github.com/vela-platform/auth-service/internal/domain/services"
)

type AuthMiddleware struct {
	tokenService services.TokenService
}

func NewAuthMiddleware(tokenService services.TokenService) *AuthMiddleware {
	return &AuthMiddleware{tokenService: tokenService}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			handlers.WriteError(w, http.StatusUnauthorized, "Missing authorization header", "")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			handlers.WriteError(w, http.StatusUnauthorized, "Invalid authorization format", "")
			return
		}

		userID, err := m.tokenService.ValidateToken(parts[1])
		if err != nil {
			handlers.WriteError(w, http.StatusUnauthorized, "Invalid or expired token", "")
			return
		}

		ctx := handlers.ContextWithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
