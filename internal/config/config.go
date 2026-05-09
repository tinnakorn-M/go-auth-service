package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName               string
	AppEnv                string
	AppPort               string
	BaseURL               string
	DBHost                string
	DBUser                string
	DBPassword            string
	DBName                string
	DBPort                string
	DBSSLMode             string
	JWTSecret             string
	AccessTokenSecret     string
	RefreshTokenSecret    string
	AccessTokenTTL        time.Duration
	RefreshTokenTTL       time.Duration
	RateLimitRequests     int
	RateLimitWindow       time.Duration
	UploadDir             string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	PrometheusEnabled     bool
	LogLevel              string
	ShutdownTimeout       time.Duration
	TrustedProxyAddresses []string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppName:            getEnv("APP_NAME", "travel-together-api"),
		AppEnv:             getEnv("APP_ENV", "development"),
		AppPort:            getEnv("APP_PORT", "8080"),
		BaseURL:            getEnv("BASE_URL", "http://localhost:8080"),
		DBHost:             getEnv("DB_HOST", "localhost"),
		DBUser:             getEnv("DB_USER", "postgres"),
		DBPassword:         getEnv("DB_PASSWORD", "postgres"),
		DBName:             getEnv("DB_NAME", "travel_together"),
		DBPort:             getEnv("DB_PORT", "5432"),
		DBSSLMode:          getEnv("DB_SSLMODE", "disable"),
		JWTSecret:          getEnv("JWT_SECRET", "change-me-in-production"),
		AccessTokenSecret:  getEnv("ACCESS_TOKEN_SECRET", getEnv("JWT_SECRET", "change-me-in-production")),
		RefreshTokenSecret: getEnv("REFRESH_TOKEN_SECRET", getEnv("JWT_SECRET", "change-me-in-production")),
		AccessTokenTTL:     getEnvDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:    getEnvDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
		RateLimitRequests:  getEnvInt("RATE_LIMIT_REQUESTS", 120),
		RateLimitWindow:    getEnvDuration("RATE_LIMIT_WINDOW", time.Minute),
		UploadDir:          getEnv("UPLOAD_DIR", "uploads"),
		RedisAddr:          os.Getenv("REDIS_ADDR"),
		RedisPassword:      os.Getenv("REDIS_PASSWORD"),
		RedisDB:            getEnvInt("REDIS_DB", 0),
		PrometheusEnabled:  getEnvBool("PROMETHEUS_ENABLED", true),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		ShutdownTimeout:    getEnvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
	}

	if proxies := os.Getenv("TRUSTED_PROXIES"); proxies != "" {
		cfg.TrustedProxyAddresses = splitCommaSeparated(proxies)
	}

	return cfg
}

func (c *Config) Address() string {
	return ":" + c.AppPort
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		c.DBHost,
		c.DBUser,
		c.DBPassword,
		c.DBName,
		c.DBPort,
		c.DBSSLMode,
	)
}

func getEnv(key string, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		log.Printf("invalid integer for %s: %q, using default %d", key, value, defaultValue)
		return defaultValue
	}

	return parsed
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		log.Printf("invalid boolean for %s: %q, using default %t", key, value, defaultValue)
		return defaultValue
	}

	return parsed
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("invalid duration for %s: %q, using default %s", key, value, defaultValue)
		return defaultValue
	}

	return parsed
}

func splitCommaSeparated(raw string) []string {
	values := make([]string, 0)
	current := ""

	for _, char := range raw {
		if char == ',' {
			if current != "" {
				values = append(values, current)
				current = ""
			}
			continue
		}

		if char == ' ' || char == '\t' || char == '\n' {
			continue
		}

		current += string(char)
	}

	if current != "" {
		values = append(values, current)
	}

	return values
}
