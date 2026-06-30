package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/vela-platform/config-service/internal/api/handlers"
	"github.com/vela-platform/config-service/internal/bootstrap"
	cfg "github.com/vela-platform/config-service/internal/infrastructure/config"
	"github.com/vela-platform/config-service/internal/infrastructure/store"
	"github.com/vela-platform/pkg/metrics"
)

func main() {
	config := cfg.Load()

	memStore := store.NewMemoryStore()
	ctx := context.Background()
	bootstrap.SeedDefaults(ctx, memStore)

	configHandler := handlers.NewConfigHandler(memStore)

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "config-service",
		Subsystem:   "config",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "config-service",
		Subsystem:   "config",
	})

	r := chi.NewRouter()
	r.Use(promMiddleware.Wrap)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/api/health", configHandler.Health)
	r.Get("/metrics", metrics.MetricsHandler(promReg).ServeHTTP)

	r.Route("/api/v1/config", func(r chi.Router) {
		r.Use(configHandler.AuthMiddleware)

		r.Get("/instances", configHandler.ListInstances)
		r.Post("/instances", configHandler.UpsertInstance)
		r.Get("/instances/{name}", configHandler.GetInstance)
		r.Delete("/instances/{name}", configHandler.DeleteInstance)
	})

	addr := config.Server.Host + ":" + config.Server.Port
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("config-service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("stopped")
}
