package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration.
type Config struct {
	AppPort  string
	DB       DBConfig
	LogLevel slog.Level
}

// DBConfig holds PostgreSQL connection settings.
type DBConfig struct {
	Host    string
	Port    string
	User    string
	Pass    string
	Name    string
	SSLMode string
}

// DSN returns a PostgreSQL connection string.
func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Pass, d.Name, d.SSLMode,
	)
}

// Load reads configuration from .env file and environment variables.
func Load() (*Config, error) {
	// .env is optional (in Docker the vars are injected directly)
	_ = godotenv.Load()

	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DB: DBConfig{
			Host:    getEnv("DB_HOST", "localhost"),
			Port:    getEnv("DB_PORT", "5432"),
			User:    getEnv("DB_USER", "sub_user"),
			Pass:    getEnv("DB_PASS", "sub_pass"),
			Name:    getEnv("DB_NAME", "subscriptions"),
			SSLMode: getEnv("DB_SSLMODE", "disable"),
		},
		LogLevel: parseLogLevel(getEnv("LOG_LEVEL", "info")),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseLogLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// MigrationsURL returns a postgres:// URL suitable for golang-migrate.
func (d DBConfig) MigrationsURL() string {
	_ = strconv.Itoa // keep import tidy
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Pass, d.Host, d.Port, d.Name, d.SSLMode,
	)
}
