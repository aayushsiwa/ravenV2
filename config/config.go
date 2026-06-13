package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                       string
	FrontendURL                string
	AuthSecret                 string
	AuthIssuer                 string
	AuthAccessTokenTTLSeconds  int
	AuthRefreshTokenTTLSeconds int
	RedisURL                   string
	PostgresDSN                string
	RateLimitWindowSeconds     int
	RateLimitMax               int
	ShutdownTimeout            time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	cfg.Port = getEnvDefault("PORT", "8080")
	cfg.FrontendURL = strings.TrimRight(getEnvDefault("FRONTEND_URL", "http://localhost:5173"), "/")

	cfg.AuthSecret = getEnvDefault("AUTH_SECRET", "dev-insecure-auth-secret-change-me")
	cfg.AuthIssuer = getEnvDefault("AUTH_ISSUER", "ravenV2-api")
	cfg.AuthAccessTokenTTLSeconds = getEnvIntDefault("AUTH_ACCESS_TOKEN_TTL_SECONDS", 604800)
	cfg.AuthRefreshTokenTTLSeconds = getEnvIntDefault("AUTH_REFRESH_TOKEN_TTL_SECONDS", 2592000)

	cfg.RedisURL = os.Getenv("REDIS_URL")
	if cfg.RedisURL == "" {
		redisPassword := os.Getenv("REDIS_PASSWORD")
		cfg.RedisURL = fmt.Sprintf("redis://:%s@127.0.0.1:6379/1", redisPassword)
	}

	cfg.PostgresDSN = os.Getenv("POSTGRES_DSN")
	if cfg.PostgresDSN == "" {
		host := getEnvDefault("POSTGRES_HOST", "localhost")
		port := getEnvDefault("POSTGRES_PORT", "5432")
		user := os.Getenv("POSTGRES_USER")
		pass := os.Getenv("POSTGRES_PASSWORD")
		db := getEnvDefault("POSTGRES_DATABASE", "ravenV2")
		cfg.PostgresDSN = fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, db)
	}

	cfg.RateLimitWindowSeconds = getEnvIntDefault("RATE_LIMIT_WINDOW", 1)
	cfg.RateLimitMax = getEnvIntDefault("RATE_LIMIT_MAX", 100)
	cfg.ShutdownTimeout = 10 * time.Second

	if cfg.AuthSecret == "" {
		return nil, errors.New("missing AUTH_SECRET")
	}
	return cfg, nil
}

func getEnvDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvIntDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvFloatDefault(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBoolDefault(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
