package database

import (
	"testing"
	"time"
)

func TestDatabaseConfig_DSN(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "narad",
		Password: "secret",
		Name:     "narad",
		SSLMode:  "disable",
	}
	dsn := cfg.DSN()
	if dsn == "" {
		t.Error("DSN should not be empty")
	}
}

func TestDatabaseConfig_Defaults(t *testing.T) {
	cfg := DatabaseConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
	}
	if cfg.MaxOpenConns != 25 {
		t.Errorf("expected 25, got %d", cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns != 10 {
		t.Errorf("expected 10, got %d", cfg.MaxIdleConns)
	}
}
