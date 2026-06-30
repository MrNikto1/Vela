package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	"github.com/vela-platform/auth-service/internal/api/handlers"
	"github.com/vela-platform/auth-service/internal/api/middleware"
	"github.com/vela-platform/auth-service/internal/domain/entities"
	"github.com/vela-platform/auth-service/internal/infrastructure/auth"
	"github.com/vela-platform/auth-service/internal/infrastructure/auth/federation"
	"github.com/vela-platform/auth-service/internal/infrastructure/cache"
	"github.com/vela-platform/auth-service/internal/infrastructure/config"
	"github.com/vela-platform/auth-service/internal/infrastructure/crypto"
	"github.com/vela-platform/auth-service/internal/infrastructure/db"
	"github.com/vela-platform/auth-service/internal/infrastructure/db/repositories"
	"github.com/vela-platform/auth-service/internal/infrastructure/email"

	"github.com/vela-platform/pkg/metrics"
)

//go:embed docs/*
var docsFS embed.FS

//go:embed web/dist/*
var webFS embed.FS

func main() {
	cfg := config.Load()

	ctx := context.Background()

	pool, err := db.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	uow := db.NewUnitOfWork(pool)

	userRepo := repositories.NewUserRepository(pool, uow)
	refreshRepo := repositories.NewRefreshTokenRepository(pool, uow)
	loginAttempt := repositories.NewLoginAttemptRepository(pool, uow)

	jwtSvc := auth.NewJWTService(auth.JWTConfig{
		Secret:                    cfg.JWT.Secret,
		Issuer:                    cfg.JWT.Issuer,
		Audience:                  cfg.JWT.Audience,
		AccessTokenExpirationMin:  cfg.JWT.AccessTokenExpirationMin,
		RefreshTokenExpirationDay: cfg.JWT.RefreshTokenExpirationDay,
	})

	passwordHasher := crypto.NewBcryptHasher(11)
	totpSvc := auth.NewTOTPService("Vela")
	emailSvc := email.NewEmailService(cfg.Email)
	redisCache := cache.NewRedisCache(cfg.Redis.Address, cfg.Redis.Password, cfg.Redis.DB)

	authHandler := handlers.NewAuthHandler(userRepo, refreshRepo, jwtSvc, passwordHasher, totpSvc, emailSvc, uow, redisCache, loginAttempt)
	userHandler := handlers.NewUserHandler(userRepo, passwordHasher)
	healthHandler := handlers.NewHealthHandler()

	fedProviders := map[entities.IdentityProvider]federation.OAuthProvider{
		entities.ProviderGoogle: federation.NewGoogleProvider(
			cfg.Federation.Google.ClientID,
			cfg.Federation.Google.ClientSecret,
			cfg.Federation.Google.RedirectURL,
			cfg.Federation.Google.Scopes,
		),
		entities.ProviderGitHub: federation.NewGitHubProvider(
			cfg.Federation.GitHub.ClientID,
			cfg.Federation.GitHub.ClientSecret,
			cfg.Federation.GitHub.RedirectURL,
			cfg.Federation.GitHub.Scopes,
		),
	}
	fedRepo := repositories.NewFederatedIdentityRepository(pool)
	fedHandler := handlers.NewFederationHandler(
		fedProviders, fedRepo, userRepo, refreshRepo, jwtSvc, passwordHasher, redisCache, cfg.Federation.FrontendURL,
	)
	authMiddleware := middleware.NewAuthMiddleware(jwtSvc)
	errorMiddleware := middleware.NewErrorHandlingMiddleware()

	promReg := metrics.MustRegister(metrics.Options{
		ServiceName: "auth-service",
		Subsystem:   "auth",
	})
	promMiddleware := metrics.NewChiMiddleware(promReg, metrics.Options{
		ServiceName: "auth-service",
		Subsystem:   "auth",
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

	// Static assets
	webSub, _ := fs.Sub(webFS, "web/dist")
	r.Handle("/assets/*", http.FileServer(http.FS(webSub)))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	// Swagger
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		data, err := docsFS.ReadFile("docs/swagger.html")
		if err != nil {
			http.Error(w, "Swagger UI not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})
	r.Get("/api/docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		data, err := docsFS.ReadFile("docs/openapi.yaml")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/x-yaml")
		w.Write(data)
	})

	// API routes
	r.Get("/api/health", healthHandler.Check)
	r.Get("/metrics", metrics.MetricsHandler(promReg).ServeHTTP)
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.RefreshToken)
		r.With(authMiddleware.Authenticate).Post("/logout", authHandler.Logout)
		r.With(authMiddleware.Authenticate).Post("/2fa/enable", authHandler.Enable2FA)
		r.With(authMiddleware.Authenticate).Post("/2fa/verify", authHandler.Verify2FA)
		r.Post("/verify", authHandler.VerifyToken)

		r.Get("/federate/{provider}", fedHandler.Begin)
		r.Get("/federate/{provider}/callback", fedHandler.Callback)
		r.With(authMiddleware.Authenticate).Post("/federate/link", fedHandler.Link)
		r.With(authMiddleware.Authenticate).Delete("/federate/link/{provider}", fedHandler.Unlink)
		r.With(authMiddleware.Authenticate).Get("/federate/identities", fedHandler.ListIdentities)
	})
	r.With(authMiddleware.Authenticate).Get("/api/v1/users/search", userHandler.SearchUsers)
	r.Route("/api/v1/users/me", func(r chi.Router) {
		r.Use(authMiddleware.Authenticate)
		r.Get("/", userHandler.GetProfile)
		r.Patch("/", userHandler.UpdateProfile)
		r.Post("/change-password", userHandler.ChangePassword)
		r.Post("/change-email", userHandler.ChangeEmail)
		r.Post("/avatar", userHandler.UploadAvatar)
	})

	// SPA fallback — all non-API routes serve index.html
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		data, err := webFS.ReadFile("web/dist/index.html")
		if err != nil {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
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
		log.Printf("Server starting on %s", addr)
		log.Printf("App:        http://localhost%s/", addr)
		log.Printf("Swagger:    http://localhost%s/swagger", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
