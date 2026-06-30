package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/vela-platform/chat-service/internal/application/usecases/chat"
	"github.com/vela-platform/chat-service/internal/application/usecases/message"
	"github.com/vela-platform/chat-service/internal/application/usecases/presence"
	authhttp "github.com/vela-platform/chat-service/internal/infrastructure/clients/auth_http"
	"github.com/vela-platform/chat-service/internal/infrastructure/persistence/memory"
	"github.com/vela-platform/chat-service/internal/infrastructure/persistence/postgres"
	persistenceRedis "github.com/vela-platform/chat-service/internal/infrastructure/persistence/redis"
	"github.com/vela-platform/chat-service/internal/infrastructure/storage"
	"github.com/vela-platform/chat-service/internal/delivery/https/handlers"
	"github.com/vela-platform/chat-service/internal/delivery/https/middleware"
	"github.com/vela-platform/chat-service/internal/delivery/websocket"
	"github.com/vela-platform/pkg/client"
	"github.com/vela-platform/pkg/metrics"
)

type Config struct {
	HTTPPort string
	WSPort   string
	PGDSN    string
	RedisURL string
	AuthURL  string
	Env      string
}

func main() {
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	log := slog.New(logHandler)
	slog.SetDefault(log)

	cfg := loadConfig()
	log.Info("Configuration loaded", "env", cfg.Env)

	sqlDB, err := initPostgres(cfg)
	if err != nil {
		log.Error("PostgreSQL connection failed", "error", err)
		os.Exit(1)
	}
	defer sqlDB.Close()
	log.Info("PostgreSQL connected")

	redisClient := initRedis(cfg)
	defer redisClient.Close()
	log.Info("Redis connected")

	chatRepo := postgres.NewChatRepository(sqlDB)
	messageRepo := memory.NewMessageRepository()
	presenceRepo := persistenceRedis.NewPresenceRepository(redisClient)

	createChatUC := chat.NewCreateChatUseCase(chatRepo)
	getChatInfoUC := chat.NewGetChatInfoUseCase(chatRepo)
	addMemberUC := chat.NewAddMemberUseCase(chatRepo, presenceRepo)
	deleteChatUC := chat.NewDeleteChatUseCase(chatRepo)

	sendMessageUC := message.NewSendMessageUseCase(messageRepo, presenceRepo, nil)
	getHistoryUC := message.NewGetHistoryUseCase(messageRepo)

	setOnlineUC := presence.NewSetOnlineUseCase(presenceRepo)
	handleTypingUC := presence.NewHandleTypingUseCase(presenceRepo)

	authClient := authhttp.NewAuthHTTPClient(
		cfg.AuthURL,
		client.WithTimeout(10*time.Second),
		client.WithMaxRetries(2),
	)

	listChatsUC := chat.NewListChatsUseCase(chatRepo)
	getChatMembersUC := chat.NewGetChatMembersUseCase(chatRepo)

	chatHandler := handlers.NewChatHandler(createChatUC, listChatsUC, getChatInfoUC, addMemberUC, getChatMembersUC, deleteChatUC, chatRepo, log)
	healthHandler := handlers.NewHealthHandler()

	allowedTypes := map[string]bool{
		"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
		"video/mp4": true, "video/webm": true,
		"audio/ogg": true, "audio/mpeg": true, "audio/wav": true, "audio/flac": true, "audio/mp4": true,
		"application/pdf": true, "application/zip": true, "application/x-tar": true, "application/gzip": true,
		"text/plain": true, "text/csv": true,
	}
	voiceAllowedTypes := map[string]bool{
		"audio/ogg": true, "audio/opus": true, "audio/webm": true,
	}
	storageCfg := storage.StorageConfig{
		UploadPath:          "/tmp/uploads",
		BaseURL:             "http://localhost:8082",
		MaxSize:             50 << 20,
		VoiceMaxSize:        10 << 20,
		VoiceMaxDurationSec: 300,
		AllowedTypes:        allowedTypes,
		VoiceAllowedTypes:   voiceAllowedTypes,
	}
	if v := os.Getenv("UPLOAD_PATH"); v != "" {
		storageCfg.UploadPath = v
	}
	storageService := storage.NewStorageService(storageCfg)
	uploadHandler := handlers.NewUploadHandler(storageService, sendMessageUC, log)

	wsHub := websocket.NewHub()
	go wsHub.Run()

	wsHandler := websocket.NewWSEventHandler(wsHub, log, nil)
	wsHandler.SetAuthClient(authClient)
	wsHandler.SetPresenceUseCase(setOnlineUC)
	wsHandler.SetTypingUseCase(handleTypingUC)
	wsHandler.SetMessageUseCase(sendMessageUC)
	wsHandler.SetHistoryUseCase(getHistoryUC)
	wsHandler.SetCallRepository(presenceRepo)

	authMid := middleware.AuthMiddleware(authClient)

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "chat-service",
		Subsystem:   "chat",
	})
	promGinMW := metrics.NewGinMiddleware(promReg, metrics.Options{
		ServiceName: "chat-service",
		Subsystem:   "chat",
	})

	router := middleware.Router(chatHandler, uploadHandler, healthHandler, authMid)
	router.Use(promGinMW.Wrap())
	router.GET("/metrics", gin.WrapH(metrics.MetricsHandler(promReg)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		addr := fmt.Sprintf(":%s", cfg.HTTPPort)
		log.Info("HTTP server started", "addr", addr)
		if err := http.ListenAndServe(addr, router); err != nil {
			log.Error("HTTP server error", "error", err)
		}
	}()

	go func() {
		wsAddr := fmt.Sprintf(":%s", cfg.WSPort)
		log.Info("WebSocket server started", "addr", wsAddr)
		if err := startWSServer(wsAddr, wsHandler, wsHub); err != nil {
			log.Error("WebSocket server error", "error", err)
		}
	}()

	log.Info("Chat Service started", "http_port", cfg.HTTPPort, "ws_port", cfg.WSPort)

	<-ctx.Done()
	log.Info("Shutting down Chat Service...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	wsHub.Stop()
	_ = shutdownCtx
	log.Info("Chat Service stopped")
}

func loadConfig() *Config {
	return &Config{
		HTTPPort: getEnv("HTTP_PORT", "8082"),
		WSPort:   getEnv("WS_PORT", "8081"),
		PGDSN:    getEnv("PG_DSN", "host=localhost port=5432 user=postgres password=postgres dbname=chat-service sslmode=disable"),
		RedisURL: getEnv("REDIS_URL", "redis://localhost:6379/0"),
		AuthURL:  getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		Env:      getEnv("ENV", "development"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func initPostgres(cfg *Config) (*sql.DB, error) {
	return postgres.NewDB(cfg.PGDSN)
}

func initRedis(cfg *Config) *redis.Client {
	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		opts = &redis.Options{Addr: "localhost:6379"}
	}
	return redis.NewClient(opts)
}
