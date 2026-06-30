package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	Email      EmailConfig
	Redis      RedisConfig
	Federation FederationConfig
}

type ProviderConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type FederationConfig struct {
	FrontendURL          string
	Google               ProviderConfig
	GitHub               ProviderConfig
}

type ServerConfig struct {
	Port           string
	AllowedOrigins []string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret                    string
	Issuer                    string
	Audience                  string
	AccessTokenExpirationMin  int
	RefreshTokenExpirationDay int
}

type EmailConfig struct {
	UseMock       bool
	FromEmail     string
	FromName      string
	SupportEmail  string
	APIKey        string
	TemplatesPath string
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:           getEnv("SERVER_PORT", "8080"),
			AllowedOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "danil_admin"),
			Password: getEnv("DB_PASSWORD", "18m10m03a"),
			DBName:   getEnv("DB_NAME", "AuthServiceDb"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:                    getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			Issuer:                    getEnv("JWT_ISSUER", "vela-auth"),
			Audience:                  getEnv("JWT_AUDIENCE", "vela-platform"),
			AccessTokenExpirationMin:  parseInt(getEnv("JWT_ACCESS_EXPIRATION_MIN", "15"), 15),
			RefreshTokenExpirationDay: parseInt(getEnv("JWT_REFRESH_EXPIRATION_DAYS", "7"), 7),
		},
		Email: EmailConfig{
			UseMock:       getEnv("EMAIL_USE_MOCK", "true") == "true",
			FromEmail:     getEnv("EMAIL_FROM", "noreply@vela.com"),
			FromName:      getEnv("EMAIL_FROM_NAME", "Vela"),
			SupportEmail:  getEnv("EMAIL_SUPPORT", "support@vela.com"),
			APIKey:        getEnv("SENDGRID_API_KEY", ""),
			TemplatesPath: getEnv("EMAIL_TEMPLATES_PATH", "templates/email"),
		},
		Redis: RedisConfig{
			Address:  getEnv("REDIS_ADDRESS", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       parseInt(getEnv("REDIS_DB", "0"), 0),
		},
		Federation: FederationConfig{
			FrontendURL: getEnv("FEDERATION_FRONTEND_URL", "http://localhost:3000"),
			Google: ProviderConfig{
				ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
				ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
				RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/federate/google/callback"),
				Scopes:       []string{"openid", "email", "profile"},
			},
			GitHub: ProviderConfig{
				ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
				ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
				RedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/api/v1/auth/federate/github/callback"),
				Scopes:       []string{"read:user", "user:email"},
			},
		},
	}
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseInt(s string, fallback int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
