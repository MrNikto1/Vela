package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/vela-platform/api-gateway/internal/auth"
	"github.com/vela-platform/api-gateway/internal/config"
	"github.com/vela-platform/api-gateway/internal/discovery"
	"github.com/vela-platform/api-gateway/internal/gateway"
	"github.com/vela-platform/api-gateway/internal/handler"
	"github.com/vela-platform/api-gateway/internal/middleware"
	"github.com/vela-platform/pkg/metrics"
)

func main() {
	cfg := config.Load()
	
	discoverer := discovery.NewStaticDiscovery(cfg.Services)

	verifier := auth.NewLocalVerifier(cfg.Auth.JWTSecret)

	authMW := middleware.NewAuthMiddleware(verifier)
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.RequestsPerMin, cfg.RateLimit.Burst)

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "api-gateway",
		Subsystem:   "gateway",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "api-gateway",
		Subsystem:   "gateway",
	})

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Request-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(promMiddleware.Wrap)

	r.Get("/api/health", handler.HealthCheck)
	r.Get("/api/health/ready", handler.ReadinessCheck(discoverer))
	r.Get("/metrics", metrics.MetricsHandler(promReg).ServeHTTP)

	r.Get("/api/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/openapi.yaml")
	})
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "swagger.html")
	})

	r.Get("/api/v1/auth/federate/{provider}", gateway.ReverseProxy(discoverer, "auth-service"))
	r.Get("/api/v1/auth/federate/{provider}/callback", gateway.ReverseProxy(discoverer, "auth-service"))

	// Публичные эндпоинты (без JWT)
	r.Post("/api/v1/auth/register", gateway.ReverseProxy(discoverer, "auth-service"))
	r.Post("/api/v1/auth/login", gateway.ReverseProxy(discoverer, "auth-service"))
	r.Post("/api/v1/auth/refresh", gateway.ReverseProxy(discoverer, "auth-service"))

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(authMW.Authenticate)
		r.Use(rateLimiter.Limit)

		r.Route("/auth", func(r chi.Router) {
			r.Post("/logout", gateway.ReverseProxy(discoverer, "auth-service"))
			r.Post("/2fa/enable", gateway.ReverseProxy(discoverer, "auth-service"))
			r.Post("/2fa/verify", gateway.ReverseProxy(discoverer, "auth-service"))
			r.Post("/federate/link", gateway.ReverseProxy(discoverer, "auth-service"))
			r.Delete("/federate/link/{provider}", gateway.ReverseProxy(discoverer, "auth-service"))
			r.Get("/federate/identities", gateway.ReverseProxy(discoverer, "auth-service"))
		})

		r.Get("/users/search", gateway.ReverseProxy(discoverer, "auth-service"))
		r.HandleFunc("/users/me", gateway.ReverseProxy(discoverer, "auth-service"))
		r.HandleFunc("/users/me/*", gateway.ReverseProxy(discoverer, "auth-service"))
		r.HandleFunc("/users/search", gateway.ReverseProxy(discoverer, "auth-service"))
		r.HandleFunc("/users/search/*", gateway.ReverseProxy(discoverer, "auth-service"))

		r.Route("/chats", func(r chi.Router) {
			r.HandleFunc("/*", gateway.ReverseProxy(discoverer, "chat-service"))
		})
		r.Route("/uploads", func(r chi.Router) {
			r.HandleFunc("/*", gateway.ReverseProxy(discoverer, "chat-service"))
		})

		r.Route("/voice", func(r chi.Router) {
			r.HandleFunc("/*", gateway.ReverseProxy(discoverer, "voice-video-service"))
		})

		r.Route("/notifications", func(r chi.Router) {
			r.HandleFunc("/*", gateway.ReverseProxy(discoverer, "notification-service"))
		})

		r.Route("/analytics", func(r chi.Router) {
			r.HandleFunc("/*", gateway.ReverseProxy(discoverer, "analytics-service"))
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"Not Found","message":"Route not found"}`, http.StatusNotFound)
	})

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("API Gateway starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down API Gateway...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("API Gateway stopped")
}
