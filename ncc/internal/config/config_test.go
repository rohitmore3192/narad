package config

import (
	"os"
	"testing"
	"time"
)

func TestConfigLoad(t *testing.T) {
	os.Setenv("NARAD_SERVER_PORT", "9090")
	os.Setenv("NARAD_DB_PORT", "2022")
	os.Setenv("NARAD_DB_NAME", "testdb")
	os.Setenv("NARAD_JWT_SECRET", "test-secret")
	defer func() {
		os.Unsetenv("NARAD_SERVER_PORT")
		os.Unsetenv("NARAD_DB_PORT")
		os.Unsetenv("NARAD_DB_NAME")
		os.Unsetenv("NARAD_JWT_SECRET")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Database.Port != 2022 {
		t.Errorf("expected db port 2022, got %d", cfg.Database.Port)
	}
	if cfg.Database.Name != "testdb" {
		t.Errorf("expected testdb, got %s", cfg.Database.Name)
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("default host should be 0.0.0.0")
	}
	if cfg.Database.Driver != "postgres" {
		t.Errorf("default driver should be postgres")
	}
	if cfg.Redis.Host != "localhost" {
		t.Errorf("default redis host should be localhost")
	}
	if cfg.Logging.Level != "info" {
		t.Errorf("default log level should be info")
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "db.example.com",
		Port:     5432,
		User:     "app",
		Password: "secret",
		Name:     "narad",
		SSLMode:  "require",
	}
	dsn := cfg.DSN()
	if dsn == "" {
		t.Error("DSN should not be empty")
	}
	expected := "host=db.example.com port=5432 user=app password=secret dbname=narad sslmode=require"
	if dsn != expected {
		t.Errorf("DSN mismatch: got %s", dsn)
	}
}

func TestRedisAddr(t *testing.T) {
	r := RedisConfig{Host: "cache.local", Port: 6380}
	if r.Addr() != "cache.local:6380" {
		t.Errorf("expected cache.local:6380, got %s", r.Addr())
	}
}

func TestGetEnv(t *testing.T) {
	os.Setenv("TEST_ENV_VAR", "hello")
	defer os.Unsetenv("TEST_ENV_VAR")

	if v := getEnv("TEST_ENV_VAR", "fallback"); v != "hello" {
		t.Errorf("expected hello, got %s", v)
	}
	if v := getEnv("MISSING_VAR", "default"); v != "default" {
		t.Errorf("expected default, got %s", v)
	}
}

func TestGetEnvInt(t *testing.T) {
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	if v := getEnvInt("TEST_INT", 10); v != 42 {
		t.Errorf("expected 42, got %d", v)
	}
	if v := getEnvInt("MISSING", 15); v != 15 {
		t.Errorf("expected 15, got %d", v)
	}
}

func TestGetEnvDuration(t *testing.T) {
	os.Setenv("TEST_DUR", "5m")
	defer os.Unsetenv("TEST_DUR")

	if v := getEnvDuration("TEST_DUR", time.Second); v != 5*time.Minute {
		t.Errorf("expected 5m, got %v", v)
	}
	if v := getEnvDuration("MISSING", 10*time.Second); v != 10*time.Second {
		t.Errorf("expected 10s, got %v", v)
	}
}

func TestSecurityConfig(t *testing.T) {
	os.Setenv("NARAD_ENV", "production")
	defer os.Unsetenv("NARAD_ENV")

	cfg := LoadSecurityConfig()
	if !cfg.ProductionMode {
		t.Error("production mode should be enabled when NARAD_ENV=production")
	}
	if cfg.HSTSMaxAge != 31536000 {
		t.Errorf("HSTS max age should be 31536000")
	}
}

func TestTLSConfig(t *testing.T) {
	os.Setenv("NARAD_TLS_ENABLED", "true")
	defer os.Unsetenv("NARAD_TLS_ENABLED")

	cfg := LoadTLSConfig()
	if !cfg.Enabled {
		t.Error("TLS should be enabled")
	}
	if cfg.Port != 8443 {
		t.Errorf("default TLS port should be 8443")
	}
}

func TestTLSConfig_IsEnabled_True(t *testing.T) {
	os.Setenv("NARAD_TLS_ENABLED", "true")
	defer os.Unsetenv("NARAD_TLS_ENABLED")

	cfg := LoadTLSConfig()
	if !cfg.IsEnabled() {
		t.Error("IsEnabled should return true when TLS enabled and cert/key files are set")
	}
}

func TestTLSConfig_IsEnabled_False_WhenEnvNotSet(t *testing.T) {
	// Ensure env vars are not set
	os.Unsetenv("NARAD_TLS_ENABLED")
	os.Unsetenv("NARAD_TLS_CERT_FILE")
	os.Unsetenv("NARAD_TLS_KEY_FILE")

	cfg := LoadTLSConfig()
	if cfg.IsEnabled() {
		t.Error("IsEnabled should return false when TLS not explicitly enabled")
	}
}

func TestSecurityConfig_ProductionMode_Flag(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		expected bool
	}{
		{
			name:     "NARAD_ENV=production",
			env:      map[string]string{"NARAD_ENV": "production"},
			expected: true,
		},
		{
			name:     "NARAD_PRODUCTION_MODE=true",
			env:      map[string]string{"NARAD_PRODUCTION_MODE": "true"},
			expected: true,
		},
		{
			name:     "not production",
			env:      map[string]string{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Unsetenv("NARAD_ENV")
			os.Unsetenv("NARAD_PRODUCTION_MODE")
			for k, v := range tt.env {
				os.Setenv(k, v)
			}
			defer func() {
				for k := range tt.env {
					os.Unsetenv(k)
				}
			}()

			cfg := LoadSecurityConfig()
			if cfg.ProductionMode != tt.expected {
				t.Errorf("ProductionMode = %v, want %v", cfg.ProductionMode, tt.expected)
			}
		})
	}
}
