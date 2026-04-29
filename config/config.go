package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration loaded from environment variables.
// Values are intentionally explicit to keep dependencies between layers clear.
type Config struct {
	Port string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	BaseURL string // e.g. http://localhost:8080

	JWTSecret          string
	JWTExpiresIn       time.Duration
	ShortCodeLength    int
	ShortCodeMaxTries  int
	PasswordBcryptCost int
}

func Load() (*Config, error) {
	// Load local .env in dev; no-op if missing.
	_ = godotenv.Load()

	cfg := &Config{
		Port: getEnv("PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "url_shortener"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		BaseURL: getEnv("BASE_URL", "http://localhost:8080"),

		JWTSecret: getEnv("JWT_SECRET", ""),

		ShortCodeLength:    getEnvInt("SHORT_CODE_LENGTH", 7),
		ShortCodeMaxTries:  getEnvInt("SHORT_CODE_MAX_TRIES", 5),
		PasswordBcryptCost: getEnvInt("BCRYPT_COST", 12),
	}

	expStr := getEnv("JWT_EXPIRES_IN", "24h")
	exp, err := time.ParseDuration(expStr)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRES_IN: %w", err)
	}
	cfg.JWTExpiresIn = exp

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	if cfg.ShortCodeLength < 6 || cfg.ShortCodeLength > 12 {
		return nil, fmt.Errorf("SHORT_CODE_LENGTH must be between 6 and 12")
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

