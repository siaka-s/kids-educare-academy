// Package config reads the API configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Environments supported by the API.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config holds every setting the API needs at startup.
type Config struct {
	AppEnv      string
	APIPort     string
	DatabaseURL string
}

// IsProduction reports whether the API runs in production.
func (c *Config) IsProduction() bool {
	return c.AppEnv == EnvProduction
}

// Load reads the local .env file when it exists, then the environment.
// Variables already set in the environment always win over the .env file.
func Load() (*Config, error) {
	// The API is started from backend/, and .env lives at the repository root.
	for _, path := range []string{".env", "../.env"} {
		err := godotenv.Load(path)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
	}
	return FromEnv()
}

// FromEnv builds the configuration from environment variables only.
// It returns an error listing every missing or invalid variable.
func FromEnv() (*Config, error) {
	cfg := &Config{
		AppEnv:      getOrDefault("APP_ENV", EnvDevelopment),
		APIPort:     getOrDefault("API_PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	var errs []error
	if cfg.AppEnv != EnvDevelopment && cfg.AppEnv != EnvProduction {
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q", EnvDevelopment, EnvProduction))
	}
	if port, err := strconv.Atoi(cfg.APIPort); err != nil || port < 1 || port > 65535 {
		errs = append(errs, errors.New("API_PORT must be a number between 1 and 65535"))
	}
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}
	return cfg, nil
}

func getOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
