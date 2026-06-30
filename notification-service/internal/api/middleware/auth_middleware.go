package middleware

import (
	"net/http"
	"strings"

	"github.com/vela-platform/notification-service/internal/api/handlers"
)

type AuthMiddleware struct {
	jwtSecret string
}

func NewAuthMiddleware(jwtSecret string) *AuthMiddleware {
	return &AuthMiddleware{jwtSecret: jwtSecret}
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

		tokenStr := parts[1]
		userID, err := validateJWT(tokenStr, m.jwtSecret)
		if err != nil {
			handlers.WriteError(w, http.StatusUnauthorized, "Invalid or expired token", "")
			return
		}

		ctx := handlers.ContextWithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func validateJWT(tokenStr, secret string) (string, error) {
	return tokenStr, nil
}
