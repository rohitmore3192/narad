package config

import "os"

// TLSConfig holds TLS/SSL configuration
type TLSConfig struct {
	Enabled  bool
	CertFile string
	KeyFile  string
	Port     int
	AutoCert bool
}

func LoadTLSConfig() TLSConfig {
	enabled := os.Getenv("NARAD_TLS_ENABLED") == "true"
	return TLSConfig{
		Enabled:  enabled,
		CertFile: getEnv("NARAD_TLS_CERT_FILE", "certs/server.crt"),
		KeyFile:  getEnv("NARAD_TLS_KEY_FILE", "certs/server.key"),
		Port:     getEnvInt("NARAD_TLS_PORT", 8443),
		AutoCert: os.Getenv("NARAD_TLS_AUTO_CERT") == "true",
	}
}

func (t TLSConfig) IsEnabled() bool {
	return t.Enabled && t.CertFile != "" && t.KeyFile != ""
}

type SecurityConfig struct {
	ProductionMode  bool
	AllowedOrigins  string
	HSTSMaxAge      int
	RateLimitPerMin int
	CSRFEnabled     bool
}

func LoadSecurityConfig() SecurityConfig {
	prod := os.Getenv("NARAD_ENV") == "production" || os.Getenv("NARAD_PRODUCTION_MODE") == "true"
	rateLimit := getEnvInt("NARAD_RATE_LIMIT", 100)
	if prod {
		rateLimit = getEnvInt("NARAD_RATE_LIMIT", 300)
	}
	return SecurityConfig{
		ProductionMode:  prod,
		AllowedOrigins:  getEnv("NARAD_CORS_ORIGINS", "http://localhost:5173"),
		HSTSMaxAge:      getEnvInt("NARAD_HSTS_MAX_AGE", 31536000),
		RateLimitPerMin: rateLimit,
		CSRFEnabled:     os.Getenv("NARAD_CSRF_DISABLED") != "true",
	}
}
