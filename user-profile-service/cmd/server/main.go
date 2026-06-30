package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/vela-platform/user-profile-service/internal/api/handlers"
	"github.com/vela-platform/user-profile-service/internal/api/middleware"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/cache"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/config"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/db"
	"github.com/vela-platform/user-profile-service/internal/infrastructure/db/repositories"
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

	profileRepo := repositories.NewUserProfileRepository(pool, uow)
	privacyRepo := repositories.NewPrivacyRepository(pool, uow)
	friendRepo := repositories.NewFriendRepository(pool, uow)

	redisCache := cache.NewRedisCache(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)
	defer redisCache.Close()

	profileHandler := handlers.NewProfileHandler(profileRepo)
	privacyHandler := handlers.NewPrivacyHandler(privacyRepo)
	friendHandler := handlers.NewFriendHandler(friendRepo)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(cfg.Auth.JWTSecret)
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "user-profile-service",
		Subsystem:   "userprofile",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "user-profile-service",
		Subsystem:   "userprofile",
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

	r.Route("/api/v1/users", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)

		r.Get("/me", profileHandler.GetMe)
		r.Patch("/me", profileHandler.UpdateMe)
		r.Post("/me/avatar", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotImplemented)
			json.NewEncoder(w).Encode(map[string]string{"error": "Not Implemented"})
		})
		r.Put("/me/status", profileHandler.UpdateStatus)
		r.Get("/me/settings", privacyHandler.GetSettings)
		r.Put("/me/settings", privacyHandler.UpdateSettings)
		r.Get("/me/privacy", privacyHandler.GetSettings)
		r.Put("/me/privacy", privacyHandler.UpdateSettings)
		r.Get("/me/friends", friendHandler.List)
		r.Post("/me/friends", friendHandler.Add)
		r.Get("/me/friends/requests", friendHandler.ListRequests)
		r.Post("/me/friends/{friendId}", friendHandler.HandleRequest)
		r.Delete("/me/friends/{friendId}", friendHandler.Remove)
		r.Get("/search", profileHandler.Search)
		r.Get("/{id}", profileHandler.GetByID)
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
		log.Printf("User profile service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down user profile service...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("User profile service stopped")
}
