package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	NATS     NATSConfig
	Auth     AuthConfig
	Logging  LoggingConfig
}

type ServerConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	CORS            CORSConfig
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
	MaxAge         int
}

type DatabaseConfig struct {
	Driver          string
	Host            string
	Port            int
	Name            string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type NATSConfig struct {
	URL string
}

type AuthConfig struct {
	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	BcryptCost         int
	MaxLoginAttempts   int
	LockoutDuration    time.Duration
}

type LoggingConfig struct {
	Level  string
	Format string
}

func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Host:            getEnv("NARAD_SERVER_HOST", "0.0.0.0"),
			Port:            getEnvInt("NARAD_SERVER_PORT", 9099),
			ReadTimeout:     getEnvDuration("NARAD_SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout:    getEnvDuration("NARAD_SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:     getEnvDuration("NARAD_SERVER_IDLE_TIMEOUT", 120*time.Second),
			ShutdownTimeout: getEnvDuration("NARAD_SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
			CORS: CORSConfig{
				AllowedOrigins: []string{"http://localhost:5173"},
				AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
				AllowedHeaders: []string{"Authorization", "Content-Type"},
				MaxAge:         86400,
			},
		},
		Database: DatabaseConfig{
			Driver:          getEnv("NARAD_DB_DRIVER", "postgres"),
			Host:            getEnv("NARAD_DB_HOST", "localhost"),
			Port:            getEnvInt("NARAD_DB_PORT", 5432),
			Name:            getEnv("NARAD_DB_NAME", "narad"),
			User:            getEnv("NARAD_DB_USER", "narad"),
			Password:        getEnv("NARAD_DB_PASSWORD", "narad"),
			SSLMode:         getEnv("NARAD_DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("NARAD_DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("NARAD_DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvDuration("NARAD_DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			Host:     getEnv("NARAD_REDIS_HOST", "localhost"),
			Port:     getEnvInt("NARAD_REDIS_PORT", 6379),
			Password: getEnv("NARAD_REDIS_PASSWORD", ""),
			DB:       getEnvInt("NARAD_REDIS_DB", 0),
		},
		NATS: NATSConfig{
			URL: getEnv("NARAD_NATS_URL", "nats://localhost:4222"),
		},
		Auth: AuthConfig{
			JWTSecret:        getEnv("NARAD_JWT_SECRET", "changeme-in-production"),
			AccessTokenTTL:   getEnvDuration("NARAD_ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL:  getEnvDuration("NARAD_REFRESH_TOKEN_TTL", 7*24*time.Hour),
			BcryptCost:       getEnvInt("NARAD_BCRYPT_COST", 12),
			MaxLoginAttempts: getEnvInt("NARAD_MAX_LOGIN_ATTEMPTS", 5),
			LockoutDuration:  getEnvDuration("NARAD_LOCKOUT_DURATION", 30*time.Minute),
		},
		Logging: LoggingConfig{
			Level:  getEnv("NARAD_LOG_LEVEL", "info"),
			Format: getEnv("NARAD_LOG_FORMAT", "json"),
		},
	}

	if cfg.Auth.JWTSecret == "changeme-in-production" {
		fmt.Fprintln(os.Stderr, "WARNING: Using default JWT secret. Set NARAD_JWT_SECRET in production.")
	}

	return cfg, nil
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
