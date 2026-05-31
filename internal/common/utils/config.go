package utils

import "time"

// Config holds all app configuration loaded from the environment.
type Config struct {
	AppEnv      string // "development" or "production"
	Port        string
	DatabaseURL string
	RedisURL    string
	JWTSecret   string
	JWTTTL      time.Duration
}

// Load reads configuration from environment variables. It loads the .env file
// first (in development) so the values are available via the env helpers.
func Load() *Config {
	LoadEnv()

	return &Config{
		AppEnv:      GetEnv("APP_ENV", "development"),
		Port:        GetEnv("PORT", "8080"),
		DatabaseURL: GetEnv("DATABASE_URL", ""),
		RedisURL:    GetEnv("REDIS_URL", ""),
		JWTSecret:   GetEnv("JWT_SECRET", ""),
		JWTTTL:      GetEnvDuration("JWT_TTL", 24*time.Hour),
	}
}

// IsProduction reports whether the app runs in production mode.
func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}
