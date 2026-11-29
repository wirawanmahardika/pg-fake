package config

import (
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port          string
	BaseURL       string
	DBPath        string
	AdminUser     string
	AdminPassword string
	SessionSecret string
}

// Load reads environment variables and applies sensible local defaults.
func Load() Config {
	port := getEnv("PORT", "8080")
	baseURL := strings.TrimRight(getEnv("BASE_URL", "http://localhost:"+port), "/")

	return Config{
		Port:          port,
		BaseURL:       baseURL,
		DBPath:        getEnv("DB_PATH", "pg-fake.db"),
		AdminUser:     getEnv("ADMIN_USER", "admin"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
		SessionSecret: getEnv("SESSION_SECRET", "pg-fake-dev-secret-change-me"),
	}
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
