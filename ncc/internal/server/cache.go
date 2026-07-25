package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

type CacheService struct {
	client *redis.Client
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{client: client}
}

func (c *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func (c *CacheService) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *CacheService) Invalidate(ctx context.Context, pattern string) error {
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}

func (c *CacheService) GetServerList(ctx context.Context, env, status string) ([]map[string]interface{}, error) {
	key := fmt.Sprintf("narad:servers:%s:%s", env, status)
	var servers []map[string]interface{}
	err := c.Get(ctx, key, &servers)
	if err == nil {
		log.Debug().Str("key", key).Int("count", len(servers)).Msg("cache hit")
		return servers, nil
	}
	log.Debug().Str("key", key).Msg("cache miss")
	return nil, err
}

func (c *CacheService) SetServerList(ctx context.Context, env, status string, servers []map[string]interface{}) error {
	key := fmt.Sprintf("narad:servers:%s:%s", env, status)
	return c.Set(ctx, key, servers, 30*time.Second)
}

// CacheResponse caches GET API responses in Redis
func (c *CacheService) CacheResponse(ctx context.Context, key string, data interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, data, ttl)
}

// GetCachedResponse retrieves cached API response
func (c *CacheService) GetCachedResponse(ctx context.Context, key string, dest interface{}) error {
	return c.Get(ctx, key, dest)
}

// ResponseCacheMiddleware caches GET responses for 5 minutes
func ResponseCacheMiddleware(cache *CacheService, ttl time.Duration, paths ...string) func(http.Handler) http.Handler {
	if cache == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" {
				next.ServeHTTP(w, r); return
			}
			shouldCache := false
			for _, p := range paths {
				if strings.HasPrefix(r.URL.Path, p) {
					shouldCache = true; break
				}
			}
			if !shouldCache {
				next.ServeHTTP(w, r); return
			}

			key := "narad:cache:" + r.URL.Path + ":" + r.URL.RawQuery
			ctx := r.Context()

			var cached map[string]interface{}
			if err := cache.GetCachedResponse(ctx, key, &cached); err == nil {
				w.Header().Set("X-Cache", "HIT")
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(cached)
				return
			}

			w.Header().Set("X-Cache", "MISS")
			crw := &cacheResponseWriter{ResponseWriter: w, body: &bytes.Buffer{}}
			next.ServeHTTP(crw, r)

			if crw.status == 200 && crw.body.Len() > 0 {
				var data map[string]interface{}
				if json.Unmarshal(crw.body.Bytes(), &data) == nil {
					cache.CacheResponse(ctx, key, data, ttl)
				}
			}
		})
	}
}

type cacheResponseWriter struct {
	http.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (w *cacheResponseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *cacheResponseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
