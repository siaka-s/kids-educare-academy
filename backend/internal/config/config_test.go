package config

import (
	"strings"
	"testing"
	"time"
)

// validEnv is a complete development configuration; each test changes a part.
func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":               "postgres://u:p@localhost/db",
		"MAIL_FROM":                  "no-reply@kidseducareacademy.com",
		"CLIENT_NOTIFICATION_EMAILS": "owner1@example.com, owner2@example.com",
	}
}

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	// Start from a clean environment for every variable we read.
	for _, key := range []string{"APP_ENV", "API_PORT", "DATABASE_URL", "ALLOWED_ORIGINS",
		"MAIL_DRIVER", "MAIL_FROM", "CLIENT_NOTIFICATION_EMAILS", "SESSION_TTL"} {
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
	if cfg.SessionTTL != 12*time.Hour {
		t.Errorf("SessionTTL = %v, want 12h", cfg.SessionTTL)
	}
	if cfg.MailDriver != MailConsole || cfg.MailFrom != "no-reply@kidseducareacademy.com" {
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
			"APP_ENV": "production", "ALLOWED_ORIGINS": "https://kidseducareacademy.com",
		}, "MAIL_DRIVER=console is not allowed in production"},
		{"unknown mail driver", map[string]string{"MAIL_DRIVER": "pigeon"}, "not supported yet"},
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
		{"two production origins", "https://kidseducareacademy.com, https://www.kidseducareacademy.com", true,
			[]string{"https://kidseducareacademy.com", "https://www.kidseducareacademy.com"}, ""},
		{"http refused in production", "http://kidseducareacademy.com", true, nil, "must use https"},
		{"http allowed in development", "http://localhost:3000", false, []string{"http://localhost:3000"}, ""},
		{"trailing slash", "https://kidseducareacademy.com/", true, nil, "no trailing slash"},
		{"path", "https://kidseducareacademy.com/api", true, nil, "no trailing slash"},
		{"wildcard", "*", false, nil, "must look like"},
		{"no scheme", "kidseducareacademy.com", false, nil, "must look like"},
		{"other scheme", "ftp://kidseducareacademy.com", false, nil, "must look like"},
		{"empty item", "https://kidseducareacademy.com,", true, nil, "must look like"},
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
