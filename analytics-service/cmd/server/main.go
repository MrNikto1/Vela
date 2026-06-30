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

	"github.com/vela-platform/analytics-service/internal/api/handlers"
	"github.com/vela-platform/analytics-service/internal/api/middleware"
	"github.com/vela-platform/analytics-service/internal/infrastructure/config"
	"github.com/vela-platform/analytics-service/internal/infrastructure/postgres"
	"github.com/vela-platform/analytics-service/internal/infrastructure/postgres/repositories"
	"github.com/vela-platform/analytics-service/internal/infrastructure/redis"
	"github.com/vela-platform/pkg/metrics"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := postgres.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	redisCache := redis.NewCache(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)
	defer redisCache.Close()

	eventRepo := repositories.NewAnalyticsEventRepository(pool)
	activityRepo := repositories.NewUserActivityRepository(pool)
	channelRepo := repositories.NewChannelDailyActivityRepository(pool)
	userMetricRepo := repositories.NewUserDailyMetricRepository(pool)
	dailyMetricRepo := repositories.NewPlatformDailyMetricRepository(pool)
	weeklyMetricRepo := repositories.NewPlatformWeeklyMetricRepository(pool)
	monthlyMetricRepo := repositories.NewPlatformMonthlyMetricRepository(pool)

	analyticsHandler := handlers.NewAnalyticsHandler(eventRepo, activityRepo, channelRepo, userMetricRepo, dailyMetricRepo)
	metricsHandler := handlers.NewMetricsHandler(dailyMetricRepo, weeklyMetricRepo, monthlyMetricRepo)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(os.Getenv("API_KEY"))
	loggingMiddleware := middleware.NewLoggingMiddleware()

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "analytics-service",
		Subsystem:   "analytics",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "analytics-service",
		Subsystem:   "analytics",
	})

	r := chi.NewRouter()

	r.Use(loggingMiddleware.Log)
	r.Use(promMiddleware.Wrap)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Server.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-API-Key"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/api/health", healthHandler.Check)
	r.Get("/metrics", metrics.MetricsHandler(promReg).ServeHTTP)

	r.Route("/api/v1/analytics", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Post("/events/ingest", analyticsHandler.IngestEvent)
		r.Get("/events", analyticsHandler.ListEvents)
		r.Get("/events/{id}", analyticsHandler.GetEventByID)
		r.Get("/users/{userID}/activities", analyticsHandler.GetUserActivities)
		r.Get("/users/{userID}/metrics", analyticsHandler.GetUserDailyMetrics)
		r.Get("/channels/{channelID}/activity", analyticsHandler.GetChannelActivity)
	})

	r.Route("/api/v1/metrics", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Get("/dau", metricsHandler.GetDAU)
		r.Get("/wau", metricsHandler.GetWAU)
		r.Get("/mau", metricsHandler.GetMAU)
		r.Get("/global", metricsHandler.GetGlobalStats)
		r.Get("/platform/latest", analyticsHandler.GetLatestPlatformMetrics)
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
		log.Printf("Analytics service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down analytics service...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Analytics service stopped")
}
