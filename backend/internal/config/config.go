// Package config reads the API configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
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
	SiteURL        string        // public address of the site, for links in e-mails (no trailing slash)
	TrustedProxies []string      // reverse proxies whose X-Forwarded-For is believed (IPs or CIDR ranges)

	MailDriver               string   // how e-mails leave the API: "console" or "smtp"
	MailFrom                 string   // sender address of every e-mail
	MailFromName             string   // name shown to recipients next to MailFrom
	ClientNotificationEmails []string // the owner's addresses, notified of each request

	// SMTP provider (Resend), used when MailDriver is "smtp".
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string // secret: never logged
}

// Mail drivers.
const (
	// MailConsole prints e-mails in the terminal. Development only.
	MailConsole = "console"
	// MailSMTP sends e-mails through an SMTP provider (Resend).
	MailSMTP = "smtp"
)

// Mail defaults.
const (
	defaultMailFromName = "Kids Educare Academy"
	defaultSMTPPort     = 587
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

	siteURL, err := parseSiteURL(os.Getenv("SITE_URL"), cfg.AppEnv == EnvProduction)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.SiteURL = siteURL

	proxies, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		errs = append(errs, err)
	}
	cfg.TrustedProxies = proxies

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

// parseSiteURL reads the public address of the site, such as
// "https://kidseducareacademy.net". Required (and https) in production;
// in development it defaults to the local Next.js site.
func parseSiteURL(raw string, production bool) (string, error) {
	site := strings.TrimSuffix(strings.TrimSpace(raw), "/")
	if site == "" {
		if production {
			return "", errors.New("SITE_URL is required in production")
		}
		return defaultDevOrigin, nil
	}
	u, err := url.Parse(site)
	valid := err == nil && u.Host != "" && u.Path == "" && u.RawQuery == "" &&
		u.Fragment == "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http")
	if !valid {
		return "", fmt.Errorf("SITE_URL: %q must look like https://example.com (no path)", site)
	}
	if production && u.Scheme != "https" {
		return "", fmt.Errorf("SITE_URL: %q must use https in production", site)
	}
	return site, nil
}

// parseOrigins reads a comma-separated list of origins such as
// "https://kidseducareacademy.net,https://www.kidseducareacademy.net".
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

// parseTrustedProxies reads a comma-separated list of IPs or CIDR ranges.
// Empty means no proxy is trusted: the client IP is the connecting address.
// Only the reverse proxy belongs here: anyone listed can choose the IP the
// rate limiter sees.
func parseTrustedProxies(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var proxies []string
	for _, part := range strings.Split(raw, ",") {
		entry := strings.TrimSpace(part)
		if _, _, err := net.ParseCIDR(entry); err != nil && net.ParseIP(entry) == nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q must be an IP address or a CIDR range like 172.30.0.0/24", entry)
		}
		proxies = append(proxies, entry)
	}
	return proxies, nil
}

// readMail fills the e-mail settings of cfg and returns what is wrong with them.
func readMail(cfg *Config) []error {
	var errs []error

	cfg.MailDriver = getOrDefault("MAIL_DRIVER", MailConsole)
	switch cfg.MailDriver {
	case MailConsole:
		if cfg.IsProduction() {
			// Never go live believing e-mails are sent while they are only printed.
			errs = append(errs, errors.New("MAIL_DRIVER=console is not allowed in production"))
		}
	case MailSMTP:
		errs = append(errs, readSMTP(cfg)...)
	default:
		errs = append(errs, fmt.Errorf("MAIL_DRIVER must be %q or %q", MailConsole, MailSMTP))
	}

	cfg.MailFromName = strings.TrimSpace(getOrDefault("MAIL_FROM_NAME", defaultMailFromName))
	if strings.ContainsAny(cfg.MailFromName, "\r\n") {
		errs = append(errs, errors.New("MAIL_FROM_NAME must fit on one line"))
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

// readSMTP fills the SMTP settings of cfg and returns what is wrong with them.
func readSMTP(cfg *Config) []error {
	var errs []error
	cfg.SMTPHost = strings.TrimSpace(os.Getenv("SMTP_HOST"))
	if cfg.SMTPHost == "" {
		errs = append(errs, errors.New("SMTP_HOST is required when MAIL_DRIVER=smtp"))
	}
	cfg.SMTPPort = defaultSMTPPort
	if raw := strings.TrimSpace(os.Getenv("SMTP_PORT")); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			errs = append(errs, errors.New("SMTP_PORT must be a number between 1 and 65535 (usually 587)"))
		}
		cfg.SMTPPort = port
	}
	cfg.SMTPUsername = strings.TrimSpace(os.Getenv("SMTP_USERNAME"))
	if cfg.SMTPUsername == "" {
		errs = append(errs, errors.New("SMTP_USERNAME is required when MAIL_DRIVER=smtp"))
	}
	// The password is kept as is: spaces may be part of it.
	cfg.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	if cfg.SMTPPassword == "" {
		errs = append(errs, errors.New("SMTP_PASSWORD is required when MAIL_DRIVER=smtp"))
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
