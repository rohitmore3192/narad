package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"time"
)

// CompressionMiddleware adds gzip compression for responses > 1KB
func CompressionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r); return
		}
		if strings.Contains(r.URL.Path, "/ws") {
			next.ServeHTTP(w, r); return
		}

		gw := gzip.NewWriter(w)
		defer gw.Close()

		gzw := &gzipResponseWriter{ResponseWriter: w, Writer: gw}
		gzw.Header().Set("Content-Encoding", "gzip")
		gzw.Header().Del("Content-Length")
		next.ServeHTTP(gzw, r)
	})
}

type gzipResponseWriter struct {
	http.ResponseWriter
	Writer io.Writer
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	if w.Header().Get("Content-Type") == "" {
		return w.Writer.Write(b)
	}
	return w.Writer.Write(b)
}

// CacheControlMiddleware adds Cache-Control headers for static resources
func CacheControlMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasPrefix(path, "/api/"):
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		case strings.HasPrefix(path, "/metrics"):
			w.Header().Set("Cache-Control", "max-age=10")
		case strings.HasPrefix(path, "/assets/"):
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		default:
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

// KeepAliveConfig configures connection keep-alive settings
func ConfigureKeepAlive(server *http.Server) {
	server.IdleTimeout = 120 * time.Second
	server.ReadTimeout = 30 * time.Second
	server.WriteTimeout = 30 * time.Second
	server.MaxHeaderBytes = 1 << 20 // 1MB
}

// RateLimitTier defines rate limits per endpoint category
type RateLimitTier struct {
	Path    string
	Rate    int
	Window  int // seconds
}

var DefaultRateLimitTiers = []RateLimitTier{
	{"/api/v1/auth/", 30, 60},      // Auth: 30/min
	{"/api/v1/ai/", 30, 60},         // AI: 30/min (expensive)
	{"/api/v1/servers", 300, 60},    // CRUD: 300/min
	{"/api/v1/health", 600, 60},     // Health: 600/min
	{"/api/v1/monitoring/", 300, 60},
	{"/api/v1/", 100, 60},           // Default: 100/min
	{"/metrics", 60, 60},            // Prometheus: 60/min
}

// TieredRateLimiter applies different rate limits per path prefix
func TieredRateLimiter(tiers []RateLimitTier) func(http.Handler) http.Handler {
	limiters := make(map[string]*RateLimiter)
	for _, t := range tiers {
		limiters[t.Path] = NewRateLimiter(t.Rate, time.Duration(t.Window)*time.Second)
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for prefix, limiter := range limiters {
				if strings.HasPrefix(r.URL.Path, prefix) {
					h := limiter.Middleware(next)
					h.ServeHTTP(w, r)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
