package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/vela-platform/voice-video-service/internal/api/handlers"
)

type AuthMiddleware struct {
	authClient interface {
		VerifyToken(ctx context.Context, token string) (string, error)
	}
}

func NewAuthMiddleware(authClient interface {
	VerifyToken(ctx context.Context, token string) (string, error)
}) *AuthMiddleware {
	return &AuthMiddleware{authClient: authClient}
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

		userID, err := m.authClient.VerifyToken(r.Context(), parts[1])
		if err != nil {
			handlers.WriteError(w, http.StatusUnauthorized, "Invalid or expired token", "")
			return
		}

		ctx := handlers.ContextWithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
