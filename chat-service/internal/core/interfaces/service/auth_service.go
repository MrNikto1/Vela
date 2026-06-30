package service

import (
	"context"
)

// AuthService определяет интерфейс для проверки подлинности пользователей.
type AuthService interface {
	// VerifyToken проверяет JWT-токен и возвращает userID.
	VerifyToken(ctx context.Context, token string) (string, error)
	// GetUserPermissions возвращает права пользователя.
	GetUserPermissions(ctx context.Context, userID string) ([]string, error)
	// ValidateAccess проверяет доступ пользователя к ресурсу.
	ValidateAccess(ctx context.Context, userID, resourceID, action string) (bool, error)
}