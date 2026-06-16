package config

import "os"

type Config struct {
	DatabaseURL    string
	Port           string
	AuthServiceURL string
}

func Load() *Config {
	return &Config{
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:password@localhost:5432/payouts_db"),
		Port:           getEnv("PORT", "8001"),
		AuthServiceURL: getEnv("AUTH_SERVICE_URL", "http://localhost:8000"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
