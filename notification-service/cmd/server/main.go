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

	"github.com/vela-platform/notification-service/internal/api/handlers"
	"github.com/vela-platform/notification-service/internal/api/middleware"
	"github.com/vela-platform/notification-service/internal/infrastructure/cache"
	"github.com/vela-platform/notification-service/internal/infrastructure/config"
	"github.com/vela-platform/notification-service/internal/infrastructure/db"
	"github.com/vela-platform/notification-service/internal/infrastructure/db/repositories"
	"github.com/vela-platform/notification-service/internal/infrastructure/providers"
	"github.com/vela-platform/pkg/metrics"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()

	pool, err := db.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	uow := db.NewUnitOfWork(pool)

	notifRepo := repositories.NewNotificationRepository(pool, uow)
	prefRepo := repositories.NewPreferenceRepository(pool, uow)

	redisCache := cache.NewRedisCache(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)

	inAppSvc := providers.NewInAppService(redisCache)

	notifHandler := handlers.NewNotificationHandler(notifRepo, prefRepo, inAppSvc, uow, redisCache)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(cfg.Server.JWTSecret)
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "notification-service",
		Subsystem:   "notification",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "notification-service",
		Subsystem:   "notification",
	})

	r := chi.NewRouter()

	r.Use(errorMiddleware.Handle)
	r.Use(promMiddleware.Wrap)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", healthHandler.Check)
	r.Get("/metrics", metrics.MetricsHandler(promReg).ServeHTTP)

	r.Route("/api/v1/notifications", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)

		r.Get("/", notifHandler.List)
		r.Put("/preferences", notifHandler.UpdatePreferences)
		r.Get("/preferences", notifHandler.GetPreferences)
		r.Post("/{id}/read", notifHandler.MarkAsRead)
		r.Post("/read-all", notifHandler.MarkAllAsRead)
	})

	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Notification service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down notification service...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Notification service stopped")
}
