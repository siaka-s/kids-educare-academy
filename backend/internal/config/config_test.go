package config

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// validEnv is a complete development configuration; each test changes a part.
func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":               "postgres://u:p@localhost/db",
		"MAIL_FROM":                  "no-reply@kidseducareacademy.net",
		"CLIENT_NOTIFICATION_EMAILS": "owner1@example.com, owner2@example.com",
	}
}

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	// Start from a clean environment for every variable we read.
	for _, key := range []string{"APP_ENV", "API_PORT", "DATABASE_URL", "ALLOWED_ORIGINS",
		"MAIL_DRIVER", "MAIL_FROM", "MAIL_FROM_NAME", "CLIENT_NOTIFICATION_EMAILS", "SESSION_TTL", "SITE_URL",
		"SMTP_HOST", "SMTP_PORT", "SMTP_USERNAME", "SMTP_PASSWORD"} {
		t.Setenv(key, "")
	}
	for key, value := range env {
		t.Setenv(key, value)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	setEnv(t, validEnv())
	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIPort != "8080" || cfg.AppEnv != EnvDevelopment || cfg.IsProduction() {
		t.Errorf("APIPort = %q, AppEnv = %q", cfg.APIPort, cfg.AppEnv)
	}
	if cfg.SiteURL != "http://localhost:3000" {
		t.Errorf("SiteURL = %q, want the local site", cfg.SiteURL)
	}
	if cfg.SessionTTL != 12*time.Hour {
		t.Errorf("SessionTTL = %v, want 12h", cfg.SessionTTL)
	}
	if cfg.MailDriver != MailConsole || cfg.MailFrom != "no-reply@kidseducareacademy.net" {
		t.Errorf("MailDriver = %q, MailFrom = %q", cfg.MailDriver, cfg.MailFrom)
	}
	if strings.Join(cfg.ClientNotificationEmails, "|") != "owner1@example.com|owner2@example.com" {
		t.Errorf("ClientNotificationEmails = %v", cfg.ClientNotificationEmails)
	}
}

func TestFromEnvErrors(t *testing.T) {
	tests := []struct {
		name    string
		change  map[string]string
		wantErr string
	}{
		{"missing DATABASE_URL", map[string]string{"DATABASE_URL": ""}, "DATABASE_URL is required"},
		{"invalid APP_ENV", map[string]string{"APP_ENV": "staging"}, "APP_ENV must be"},
		{"invalid API_PORT", map[string]string{"API_PORT": "abc"}, "API_PORT must be"},
		{"SESSION_TTL not a duration", map[string]string{"SESSION_TTL": "12"}, "SESSION_TTL must be"},
		{"SESSION_TTL too short", map[string]string{"SESSION_TTL": "5m"}, "SESSION_TTL must be"},
		{"SESSION_TTL too long", map[string]string{"SESSION_TTL": "720h"}, "SESSION_TTL must be"},
		{"console e-mails in production", map[string]string{
			"APP_ENV": "production", "ALLOWED_ORIGINS": "https://kidseducareacademy.net",
		}, "MAIL_DRIVER=console is not allowed in production"},
		{"unknown mail driver", map[string]string{"MAIL_DRIVER": "pigeon"}, `MAIL_DRIVER must be "console" or "smtp"`},
		{"smtp without host", smtpEnv("SMTP_HOST", ""), "SMTP_HOST is required"},
		{"smtp without username", smtpEnv("SMTP_USERNAME", ""), "SMTP_USERNAME is required"},
		{"smtp without password", smtpEnv("SMTP_PASSWORD", ""), "SMTP_PASSWORD is required"},
		{"smtp port not a number", smtpEnv("SMTP_PORT", "abc"), "SMTP_PORT must be"},
		{"smtp port out of range", smtpEnv("SMTP_PORT", "70000"), "SMTP_PORT must be"},
		{"sender name on two lines", map[string]string{"MAIL_FROM_NAME": "Kids\nBcc: x@y.com"}, "MAIL_FROM_NAME must fit on one line"},
		{"SITE_URL with a path", map[string]string{"SITE_URL": "https://kidseducareacademy.net/home"}, "SITE_URL:"},
		{"SITE_URL not a web address", map[string]string{"SITE_URL": "javascript:alert(1)"}, "SITE_URL:"},
		{"SITE_URL missing in production", map[string]string{
			"APP_ENV": "production", "ALLOWED_ORIGINS": "https://kidseducareacademy.net",
		}, "SITE_URL is required in production"},
		{"SITE_URL over http in production", map[string]string{
			"APP_ENV": "production", "ALLOWED_ORIGINS": "https://kidseducareacademy.net", "SITE_URL": "http://kidseducareacademy.net",
		}, "must use https in production"},
		{"missing MAIL_FROM", map[string]string{"MAIL_FROM": ""}, "MAIL_FROM must be"},
		{"invalid MAIL_FROM", map[string]string{"MAIL_FROM": "Kids <a@b.com>"}, "MAIL_FROM must be"},
		{"no owner address", map[string]string{"CLIENT_NOTIFICATION_EMAILS": " , "}, "at least one address"},
		{"invalid owner address", map[string]string{"CLIENT_NOTIFICATION_EMAILS": "ok@example.com,nope"}, `"nope" is not a valid`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			for key, value := range tt.change {
				env[key] = value
			}
			setEnv(t, env)

			_, err := FromEnv()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

// smtpEnv is a complete SMTP setup with one variable changed.
func smtpEnv(key, value string) map[string]string {
	env := map[string]string{
		"MAIL_DRIVER": "smtp", "SMTP_HOST": "smtp.resend.com",
		"SMTP_USERNAME": "resend", "SMTP_PASSWORD": "re_secret",
	}
	env[key] = value
	return env
}

func TestFromEnvSMTP(t *testing.T) {
	env := validEnv()
	for key, value := range smtpEnv("APP_ENV", "production") {
		env[key] = value
	}
	env["ALLOWED_ORIGINS"] = "https://kidseducareacademy.net"
	env["SITE_URL"] = "https://kidseducareacademy.net"
	setEnv(t, env)

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.MailDriver != MailSMTP || cfg.SMTPHost != "smtp.resend.com" || cfg.SMTPPort != 587 ||
		cfg.SMTPUsername != "resend" || cfg.SMTPPassword != "re_secret" {
		t.Errorf("SMTP settings = %q %q %d %q", cfg.MailDriver, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername)
	}
	if cfg.MailFromName != "Kids Educare Academy" {
		t.Errorf("MailFromName = %q, want the default", cfg.MailFromName)
	}

	t.Setenv("SMTP_PORT", "465")
	t.Setenv("MAIL_FROM_NAME", "KEA Etna")
	cfg, err = FromEnv()
	if err != nil || cfg.SMTPPort != 465 || cfg.MailFromName != "KEA Etna" {
		t.Errorf("SMTPPort = %d, MailFromName = %q, err = %v", cfg.SMTPPort, cfg.MailFromName, err)
	}
}

func TestFromEnvCustomPort(t *testing.T) {
	env := validEnv()
	env["API_PORT"] = "9000"
	setEnv(t, env)

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIPort != "9000" {
		t.Errorf("APIPort = %q, want 9000", cfg.APIPort)
	}
}

func TestParseOrigins(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		production bool
		want       []string
		wantErr    string
	}{
		{"development default", "", false, []string{"http://localhost:3000"}, ""},
		{"required in production", "  ", true, nil, "required in production"},
		{"two production origins", "https://kidseducareacademy.net, https://www.kidseducareacademy.net", true,
			[]string{"https://kidseducareacademy.net", "https://www.kidseducareacademy.net"}, ""},
		{"http refused in production", "http://kidseducareacademy.net", true, nil, "must use https"},
		{"http allowed in development", "http://localhost:3000", false, []string{"http://localhost:3000"}, ""},
		{"trailing slash", "https://kidseducareacademy.net/", true, nil, "no trailing slash"},
		{"path", "https://kidseducareacademy.net/api", true, nil, "no trailing slash"},
		{"wildcard", "*", false, nil, "must look like"},
		{"no scheme", "kidseducareacademy.net", false, nil, "must look like"},
		{"other scheme", "ftp://kidseducareacademy.net", false, nil, "must look like"},
		{"empty item", "https://kidseducareacademy.net,", true, nil, "must look like"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOrigins(tt.raw, tt.production)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Errorf("origins = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFromEnvSessionTTL(t *testing.T) {
	env := validEnv()
	env["SESSION_TTL"] = "90m"
	setEnv(t, env)
	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SessionTTL != 90*time.Minute {
		t.Errorf("SessionTTL = %v, want 1h30m", cfg.SessionTTL)
	}
}

// A trailing slash is removed, so links can be built as SiteURL + "/admin".
func TestFromEnvSiteURL(t *testing.T) {
	env := validEnv()
	env["SITE_URL"] = " https://kidseducareacademy.net/ "
	setEnv(t, env)
	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SiteURL != "https://kidseducareacademy.net" {
		t.Errorf("SiteURL = %q", cfg.SiteURL)
	}
}

func TestParseTrustedProxies(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"empty trusts none", "", nil, false},
		{"docker network range", "172.30.0.0/24", []string{"172.30.0.0/24"}, false},
		{"ip and range", " 127.0.0.1 , 10.0.0.0/8", []string{"127.0.0.1", "10.0.0.0/8"}, false},
		{"ipv6", "::1", []string{"::1"}, false},
		{"hostname refused", "caddy", nil, true},
		{"bad range", "172.30.0.0/99", nil, true},
		{"empty item", "10.0.0.0/8,", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseTrustedProxies(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
