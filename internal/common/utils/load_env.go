package utils

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// LoadEnv loads the .env file in development. In production (Docker) the env
// vars are injected by docker-compose, so a missing .env file is fine.
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}
}

// GetEnv reads a string env var, falling back to the given default if unset.
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// GetEnvDuration reads a duration env var (e.g. "24h", "30m"), falling back
// to the given default if unset or unparseable.
func GetEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
		log.Printf("invalid %s, using default %s", key, fallback)
	}
	return fallback
}
