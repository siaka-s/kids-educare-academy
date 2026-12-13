package config

import (
	"strings"
	"testing"
)

func TestFromEnv(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		wantErr  string
		wantPort string
		wantEnv  string
		wantProd bool
	}{
		{
			name:     "defaults when only DATABASE_URL is set",
			env:      map[string]string{"DATABASE_URL": "postgres://u:p@localhost/db"},
			wantPort: "8080",
			wantEnv:  EnvDevelopment,
		},
		{
			name: "production",
			env: map[string]string{
				"DATABASE_URL": "postgres://u:p@localhost/db",
				"APP_ENV":      "production",
				"API_PORT":     "9000",
			},
			wantPort: "9000",
			wantEnv:  EnvProduction,
			wantProd: true,
		},
		{
			name:    "missing DATABASE_URL",
			env:     map[string]string{},
			wantErr: "DATABASE_URL is required",
		},
		{
			name:    "invalid APP_ENV",
			env:     map[string]string{"DATABASE_URL": "x", "APP_ENV": "staging"},
			wantErr: "APP_ENV must be",
		},
		{
			name:    "invalid API_PORT",
			env:     map[string]string{"DATABASE_URL": "x", "API_PORT": "abc"},
			wantErr: "API_PORT must be",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a clean environment for the variables we read.
			for _, key := range []string{"APP_ENV", "API_PORT", "DATABASE_URL"} {
				t.Setenv(key, "")
			}
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			cfg, err := FromEnv()

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.APIPort != tt.wantPort {
				t.Errorf("APIPort = %q, want %q", cfg.APIPort, tt.wantPort)
			}
			if cfg.AppEnv != tt.wantEnv {
				t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, tt.wantEnv)
			}
			if cfg.IsProduction() != tt.wantProd {
				t.Errorf("IsProduction() = %v, want %v", cfg.IsProduction(), tt.wantProd)
			}
		})
	}
}
