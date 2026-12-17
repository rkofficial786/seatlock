package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port         int
	Env          string
	LogLevel     string
	DATABASE_URL string
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)

	if val != "" {
		return val
	}
	return fallback
}

func Load() (Config, error) {

	portStr := getEnv("PORT", "8080")

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return Config{}, fmt.Errorf("invalid PORT %q: %w", portStr, err)
	}
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid PORT %d: must be between 1 and 65535", port)
	}

	environment := getEnv("APP_ENV", "dev")

	if environment != "dev" && environment != "prod" {
		return Config{}, fmt.Errorf("invalid APP_ENV %q: must be dev or prod", environment)
	}

	logLevel := getEnv("LOG_LEVEL", "info")
	if logLevel != "debug" && logLevel != "info" && logLevel != "warn" && logLevel != "error" {
		return Config{}, fmt.Errorf("invalid LOG_LEVEL %q: must be debug, info, warn or error", logLevel)
	}
	db_url := getEnv("DATABASE_URL", "")

	if db_url == "" {
		return Config{}, fmt.Errorf("Database url is required")
	}

	cfg := Config{
		Port:         port,
		Env:          environment,
		LogLevel:     logLevel,
		DATABASE_URL: db_url,
	}
	return cfg, nil

}
