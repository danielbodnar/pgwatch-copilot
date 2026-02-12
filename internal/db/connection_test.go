package db

import (
	"testing"
)

func TestConfigConnectionString(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected string
	}{
		{
			name: "default config",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "pgwatch",
				Password: "pgwatchadmin",
				DBName:   "pgwatch_metrics",
				SSLMode:  "disable",
			},
			expected: "postgres://pgwatch:pgwatchadmin@localhost:5432/pgwatch_metrics?sslmode=disable",
		},
		{
			name: "custom host and port",
			config: Config{
				Host:     "db.example.com",
				Port:     5433,
				User:     "admin",
				Password: "secret",
				DBName:   "testdb",
				SSLMode:  "require",
			},
			expected: "postgres://admin:secret@db.example.com:5433/testdb?sslmode=require",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connStr := tt.config.ConnectionString()
			if connStr != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, connStr)
			}
		})
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "pgwatch",
		Password: "pgwatchadmin",
		DBName:   "pgwatch_metrics",
		SSLMode:  "disable",
	}

	if cfg.Host != "localhost" {
		t.Errorf("unexpected host: %s", cfg.Host)
	}
	if cfg.Port != 5432 {
		t.Errorf("unexpected port: %d", cfg.Port)
	}
}
