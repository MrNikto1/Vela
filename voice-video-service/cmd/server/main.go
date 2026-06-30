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

	"github.com/vela-platform/pkg/metrics"
	"github.com/vela-platform/voice-video-service/internal/api/handlers"
	"github.com/vela-platform/voice-video-service/internal/api/middleware"
	authclient "github.com/vela-platform/voice-video-service/internal/infrastructure/clients/auth"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/cache"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/config"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/db"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/db/repositories"
	"github.com/vela-platform/voice-video-service/internal/infrastructure/webrtc"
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

	callRepo := repositories.NewCallRepository(pool, uow)
	participantRepo := repositories.NewParticipantRepository(pool, uow)
	turnRepo := repositories.NewTURNRepository(pool, uow)
	redisCache := cache.NewRedisCache(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)
	turnSvc := webrtc.NewTURNService(cfg.TURN)
	signalSvc := webrtc.NewSignalingService(redisCache)

	authClient := authclient.NewAuthClient("http://localhost:8010")

	callHandler := handlers.NewCallHandler(callRepo, participantRepo, turnRepo, turnSvc, signalSvc, uow, redisCache)
	healthHandler := handlers.NewHealthHandler()
	authMiddleware := middleware.NewAuthMiddleware(authClient)
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "voice-video-service",
		Subsystem:   "voicevideo",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "voice-video-service",
		Subsystem:   "voicevideo",
	})

	r := chi.NewRouter()

	r.Use(promMiddleware.Wrap)
	r.Use(errorMiddleware.Handle)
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

	r.Route("/api/v1/voice", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)

		r.Get("/channels/{channelId}/active", callHandler.GetActiveCall)
		r.Post("/calls", callHandler.Create)
		r.Post("/calls/{callId}/join", callHandler.Join)
		r.Post("/calls/{callId}/leave", callHandler.Leave)
		r.Post("/calls/{callId}/end", callHandler.End)

		r.Patch("/calls/{callId}/participants/me/audio", callHandler.ToggleAudio)
		r.Patch("/calls/{callId}/participants/me/video", callHandler.ToggleVideo)
		r.Patch("/calls/{callId}/participants/me/screen", callHandler.ToggleScreenShare)

		r.Get("/turn/credentials", callHandler.GetTURNCredentials)

		r.Post("/calls/{callId}/signal", callHandler.Signal)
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
		log.Printf("Voice/Video service starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down voice/video service...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Voice/Video service stopped")
}
