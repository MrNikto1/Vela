package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/vela-platform/chat-service/internal/delivery/https/handlers"
)

// Router настраивает HTTP-маршрутизатор.
func Router(
	chatHandler *handlers.ChatHandler,
	uploadHandler *handlers.UploadHandler,
	healthHandler *handlers.HealthHandler,
	authMiddleware gin.HandlerFunc,
) *gin.Engine {
	r := gin.New()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Health check (без аутентификации)
	healthHandler.RegisterRoutes(r.Group(""))

	// Защищённые маршруты
	api := r.Group("/api/v1")
	api.Use(authMiddleware)
	{
		chatHandler.RegisterRoutes(api.Group("/chats"))
		uploadHandler.RegisterRoutes(api.Group(""))
	}

	return r
}