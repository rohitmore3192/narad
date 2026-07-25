package infra

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

// ─── Redis ───────────────────────────────────────

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient(host string, port int, password string, db int) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis connect: %w", err)
	}

	log.Info().Str("addr", rdb.Options().Addr).Msg("Redis connected")
	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) Close() error {
	return r.Client.Close()
}

// ─── NATS ────────────────────────────────────────

type NATSClient struct {
	Conn *nats.Conn
}

func NewNATSClient(url string) (*NATSClient, error) {
	nc, err := nats.Connect(url,
		nats.ReconnectWait(2*time.Second),
		nats.MaxReconnects(10),
		nats.Timeout(10*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	log.Info().Str("url", url).Msg("NATS connected")
	return &NATSClient{Conn: nc}, nil
}

func (n *NATSClient) Publish(subject string, data []byte) error {
	return n.Conn.Publish(subject, data)
}

func (n *NATSClient) Subscribe(subject string, handler func([]byte)) (*nats.Subscription, error) {
	return n.Conn.Subscribe(subject, func(m *nats.Msg) {
		handler(m.Data)
	})
}

func (n *NATSClient) Close() {
	n.Conn.Close()
}

// ─── Prometheus Metrics ──────────────────────────

var (
	HttpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "narad_http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HttpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "narad_http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	ServersOnlineGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "narad_servers_online",
		Help: "Number of online servers",
	})

	ActiveConnectionsGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "narad_active_connections",
		Help: "Number of active connections",
	})

	ActiveTunnelsGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "narad_active_tunnels",
		Help: "Number of active tunnels",
	})

	ActiveAlertsGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "narad_active_alerts",
		Help: "Number of active alerts",
	})
)

func InitMetrics() {
	prometheus.MustRegister(
		HttpRequestsTotal, HttpRequestDuration,
		ServersOnlineGauge, ActiveConnectionsGauge, ActiveTunnelsGauge, ActiveAlertsGauge,
	)
}

func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func UpdateMetrics(db *sqlx.DB) {
	var online int
	if err := db.Get(&online, "SELECT COUNT(*) FROM servers WHERE status = 'online'"); err != nil {
		log.Warn().Err(err).Msg("failed to query online servers")
	} else {
		ServersOnlineGauge.Set(float64(online))
	}

	var connections int
	if err := db.Get(&connections, "SELECT COUNT(*) FROM connections WHERE status = 'connected'"); err != nil {
		log.Warn().Err(err).Msg("failed to query active connections")
	} else {
		ActiveConnectionsGauge.Set(float64(connections))
	}

	var tunnels int
	if err := db.Get(&tunnels, "SELECT COUNT(*) FROM tunnels WHERE status = 'established'"); err != nil {
		log.Warn().Err(err).Msg("failed to query active tunnels")
	} else {
		ActiveTunnelsGauge.Set(float64(tunnels))
	}

	var alerts int
	if err := db.Get(&alerts, "SELECT COUNT(*) FROM alerts WHERE status = 'active'"); err != nil {
		log.Warn().Err(err).Msg("failed to query active alerts")
	} else {
		ActiveAlertsGauge.Set(float64(alerts))
	}
}

func StartMetricsUpdater(db *sqlx.DB, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			UpdateMetrics(db)
		}
	}()
	log.Info().Dur("interval", interval).Msg("Prometheus metrics updater started")
}
