// Package config reads the API configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Environments supported by the API.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config holds every setting the API needs at startup.
type Config struct {
	AppEnv         string
	APIPort        string
	DatabaseURL    string
	AllowedOrigins []string      // sites allowed to call the API from a browser (CORS)
	SessionTTL     time.Duration // how long an admin stays signed in

	MailDriver               string   // how e-mails leave the API: only "console" for now
	MailFrom                 string   // sender address of every e-mail
	ClientNotificationEmails []string // the owner's addresses, notified of each request
}

// Mail drivers.
const (
	// MailConsole prints e-mails in the terminal. Development only.
	MailConsole = "console"
)

// Admin session lifetime: default and allowed range.
const (
	defaultSessionTTL = 12 * time.Hour
	minSessionTTL     = 15 * time.Minute
	maxSessionTTL     = 7 * 24 * time.Hour
)

// defaultDevOrigin is the Next.js development server.
const defaultDevOrigin = "http://localhost:3000"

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

	origins, err := parseOrigins(os.Getenv("ALLOWED_ORIGINS"), cfg.AppEnv == EnvProduction)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.AllowedOrigins = origins

	ttl, err := parseSessionTTL(os.Getenv("SESSION_TTL"))
	if err != nil {
		errs = append(errs, err)
	}
	cfg.SessionTTL = ttl

	errs = append(errs, readMail(cfg)...)

	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}
	return cfg, nil
}

// parseSessionTTL reads a Go duration such as "12h" or "90m".
func parseSessionTTL(raw string) (time.Duration, error) {
	if strings.TrimSpace(raw) == "" {
		return defaultSessionTTL, nil
	}
	ttl, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil || ttl < minSessionTTL || ttl > maxSessionTTL {
		return 0, fmt.Errorf("SESSION_TTL must be a duration between %v and %v, such as 12h", minSessionTTL, maxSessionTTL)
	}
	return ttl, nil
}

// parseOrigins reads a comma-separated list of origins such as
// "https://kidseducareacademy.com,https://www.kidseducareacademy.com".
// It is required in production, where only https origins are accepted.
func parseOrigins(raw string, production bool) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		if production {
			return nil, errors.New("ALLOWED_ORIGINS is required in production")
		}
		return []string{defaultDevOrigin}, nil
	}

	var origins []string
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		u, err := url.Parse(origin)
		valid := err == nil && u.Host != "" && u.Path == "" && u.RawQuery == "" &&
			u.Fragment == "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http")
		if !valid {
			return nil, fmt.Errorf("ALLOWED_ORIGINS: %q must look like https://example.com (no path, no trailing slash)", origin)
		}
		if production && u.Scheme != "https" {
			return nil, fmt.Errorf("ALLOWED_ORIGINS: %q must use https in production", origin)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}

// readMail fills the e-mail settings of cfg and returns what is wrong with them.
func readMail(cfg *Config) []error {
	var errs []error

	cfg.MailDriver = getOrDefault("MAIL_DRIVER", MailConsole)
	switch {
	case cfg.MailDriver != MailConsole:
		errs = append(errs, fmt.Errorf("MAIL_DRIVER %q is not supported yet (only %q)", cfg.MailDriver, MailConsole))
	case cfg.IsProduction():
		// Never go live believing e-mails are sent while they are only printed.
		errs = append(errs, errors.New("MAIL_DRIVER=console is not allowed in production"))
	}

	cfg.MailFrom = strings.TrimSpace(os.Getenv("MAIL_FROM"))
	if !isEmail(cfg.MailFrom) {
		errs = append(errs, errors.New("MAIL_FROM must be a valid e-mail address"))
	}

	for _, part := range strings.Split(os.Getenv("CLIENT_NOTIFICATION_EMAILS"), ",") {
		address := strings.TrimSpace(part)
		if address == "" {
			continue
		}
		if !isEmail(address) {
			errs = append(errs, fmt.Errorf("CLIENT_NOTIFICATION_EMAILS: %q is not a valid e-mail address", address))
			continue
		}
		cfg.ClientNotificationEmails = append(cfg.ClientNotificationEmails, address)
	}
	if len(cfg.ClientNotificationEmails) == 0 {
		errs = append(errs, errors.New("CLIENT_NOTIFICATION_EMAILS needs at least one address"))
	}
	return errs
}

// isEmail accepts a bare address such as "name@example.com".
func isEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s && strings.Contains(s[strings.LastIndex(s, "@"):], ".")
}

func getOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
