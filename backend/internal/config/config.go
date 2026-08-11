package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	FrontendURL   string
	JWTSecret     string
	Port          string
	AdminEmail    string
	AdminPassword string
}

// Load reads .env file (if exists) then environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error — .env is optional

	cfg := &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=traceability port=5432 sslmode=disable"),
		FrontendURL:   getEnv("FRONTEND_URL", "http://localhost:3000"),
		JWTSecret:     getEnv("JWT_SECRET", "dev-secret-do-not-use-in-production"),
		Port:          getEnv("PORT", "8080"),
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@sta.com"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
