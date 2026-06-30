package config

import (
	"os"
)

type Config struct {
	Server   ServerConfig
	Auth     AuthConfig
	Store    StoreConfig
}

type ServerConfig struct {
	Host string
	Port string
}

type AuthConfig struct {
	ServiceURL string
	Enabled    bool
}

type StoreConfig struct {
	Type string
	Path string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host: getEnv("CONFIG_SERVER_HOST", "0.0.0.0"),
			Port: getEnv("CONFIG_SERVER_PORT", "8090"),
		},
		Auth: AuthConfig{
			ServiceURL: getEnv("AUTH_SERVICE_URL", "http://auth-service:8080"),
			Enabled:    getEnv("AUTH_ENABLED", "true") == "true",
		},
		Store: StoreConfig{
			Type: getEnv("CONFIG_STORE_TYPE", "memory"),
			Path: getEnv("CONFIG_STORE_PATH", "/etc/vela/config.yaml"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
