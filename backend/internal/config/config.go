package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	ServerPort         string
	DatabaseURL        string
	JWTSecret          string
	JWTTTL             time.Duration
	CookieSecure       bool
	CookieDomain       string
	CORSAllowedOrigins []string
	DBMaxOpenConns     int
	DBMaxIdleConns     int
	DBConnMaxLifetime  time.Duration
	SeedDefaultUser    bool
	SeedUserEmail      string
	SeedUserName       string
	SeedUserPassword   string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		JWTTTL:             time.Duration(getEnvInt("JWT_TTL_MINUTES", 1440)) * time.Minute,
		CookieSecure:       getEnvBool("COOKIE_SECURE", false),
		CookieDomain:       os.Getenv("COOKIE_DOMAIN"),
		CORSAllowedOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		DBMaxOpenConns:     getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:     getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime:  time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 30)) * time.Minute,
		SeedDefaultUser:    getEnvBool("SEED_DEFAULT_USER", false),
		SeedUserEmail:      getEnv("SEED_USER_EMAIL", "owner@example.com"),
		SeedUserName:       getEnv("SEED_USER_NAME", "Owner"),
		SeedUserPassword:   os.Getenv("SEED_USER_PASSWORD"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters")
	}
	if cfg.AppEnv == "production" {
		if cfg.SeedDefaultUser {
			return Config{}, errors.New("SEED_DEFAULT_USER cannot be enabled in production")
		}
		if !cfg.CookieSecure {
			return Config{}, errors.New("COOKIE_SECURE must be true in production")
		}
		for _, origin := range cfg.CORSAllowedOrigins {
			if origin == "*" {
				return Config{}, errors.New("CORS_ALLOWED_ORIGINS cannot contain * in production")
			}
		}
	}
	if cfg.SeedDefaultUser && len(cfg.SeedUserPassword) < 12 {
		return Config{}, errors.New("SEED_USER_PASSWORD must be at least 12 characters when SEED_DEFAULT_USER is true")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return value
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
