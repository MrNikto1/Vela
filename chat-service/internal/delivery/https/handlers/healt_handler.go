package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler обрабатывает health check запросы.
type HealthHandler struct{}

// NewHealthHandler создаёт новый HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// RegisterRoutes регистрирует маршруты для health check.
func (h *HealthHandler) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/ping", h.ping)
	g.GET("/health", h.health)
}

// ping обработчик ping.
func (h *HealthHandler) ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "pong",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}

// health обработчик health check.
func (h *HealthHandler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "chat-service",
		"version":   "1.0.0",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}