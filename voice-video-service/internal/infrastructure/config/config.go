package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	TURN     TURNConfig
}

type ServerConfig struct {
	Port           string
	AllowedOrigins []string
	JWTSecret      string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func (c *DatabaseConfig) DSN() string {
	return "postgres://" + c.User + ":" + c.Password + "@" + c.Host + ":" + c.Port + "/" + c.DBName + "?sslmode=" + c.SSLMode
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
}

type TURNConfig struct {
	Secret     string
	TTLSec     int32
	ServerURLs []string
	Realm      string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:           getEnv("SERVER_PORT", "8030"),
			AllowedOrigins: getEnvAsSlice("ALLOWED_ORIGINS", []string{"*"}),
			JWTSecret:      getEnv("JWT_SECRET", "voice-video-service-secret"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "vela"),
			Password: getEnv("DB_PASSWORD", "vela"),
			DBName:   getEnv("DB_NAME", "vela_voice"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Address:  getEnv("REDIS_ADDRESS", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		TURN: TURNConfig{
			Secret:     getEnv("TURN_SECRET", "turn-secret"),
			TTLSec:     int32(getEnvAsInt("TURN_TTL_SEC", 3600)),
			ServerURLs: getEnvAsSlice("TURN_URLS", []string{"turn:turn.vela.app:3478", "turns:turn.vela.app:5349"}),
			Realm:      getEnv("TURN_REALM", "vela.app"),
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
