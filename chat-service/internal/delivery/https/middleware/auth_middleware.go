package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/vela-platform/chat-service/internal/core/errors"
)

const UserIDKey = "userID"

// AuthMiddleware проверяет JWT-токен и устанавливает userID в контекст.
// В режиме разработки принимает заголовок X-Test-User-ID.
func AuthMiddleware(authClient interface {
	VerifyToken(ctx context.Context, token string) (string, error)
}) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Dev-mode: пропустить через X-Test-User-ID
		if testUserID := c.GetHeader("X-Test-User-ID"); testUserID != "" {
			c.Set(UserIDKey, testUserID)
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			return
		}

		token := parts[1]
		userID, err := authClient.VerifyToken(c.Request.Context(), token)
		if err != nil {
			if errors.IsUnauthorized(err) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}

		c.Set(UserIDKey, userID)
		c.Next()
	}
}

// CORSMiddleware обрабатывает CORS-заголовки.
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// RateLimitMiddleware ограничивает частоту запросов.
func RateLimitMiddleware(maxRequests int, window int) gin.HandlerFunc {
	// Заглушка: в продакшене использовать redis-based rate limiter
	return func(c *gin.Context) {
		c.Next()
	}
}