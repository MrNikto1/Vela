package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server    ServerConfig
	Auth      AuthConfig
	RateLimit RateLimitConfig
	Redis     RedisConfig
	Services  map[string]string
}

type ServerConfig struct {
	Port           string
	AllowedOrigins []string
}

type AuthConfig struct {
	JWTSecret       string
	PublicKey       string
	AuthServiceURL  string
	TokenCacheTTLSec int
}

type RateLimitConfig struct {
	RequestsPerMin int
	Burst          int
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:           getEnv("GATEWAY_PORT", "8080"),
			AllowedOrigins: getEnvAsSlice("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:5173"}),
		},
		Auth: AuthConfig{
			JWTSecret:        getEnv("JWT_SECRET", "gateway-secret"),
			PublicKey:        getEnv("JWT_PUBLIC_KEY", ""),
			AuthServiceURL:   getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
			TokenCacheTTLSec: getEnvAsInt("TOKEN_CACHE_TTL_SEC", 300),
		},
		RateLimit: RateLimitConfig{
			RequestsPerMin: getEnvAsInt("RATE_LIMIT_REQUESTS", 60),
			Burst:          getEnvAsInt("RATE_LIMIT_BURST", 10),
		},
		Redis: RedisConfig{
			Address:  getEnv("REDIS_ADDRESS", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		Services: map[string]string{
			"auth-service":          getEnv("SERVICE_AUTH", "http://localhost:8081"),
			"user-profile-service":  getEnv("SERVICE_USER_PROFILE", "http://localhost:8020"),
			"voice-video-service":   getEnv("SERVICE_VOICE_VIDEO", "http://localhost:8030"),
			"notification-service":  getEnv("SERVICE_NOTIFICATION", "http://localhost:8040"),
			"chat-service":          getEnv("SERVICE_CHAT", "http://localhost:8082"),
			"analytics-service":     getEnv("SERVICE_ANALYTICS", "http://localhost:8050"),
		},
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvAsSlice(key string, defaultVal []string) []string {
	if val := os.Getenv(key); val != "" {
		return strings.Split(val, ",")
	}
	return defaultVal
}
