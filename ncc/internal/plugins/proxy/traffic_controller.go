package traffic

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type ProxyType string

const (
	ProxyIIS     ProxyType = "iis"
	ProxyTraefik ProxyType = "traefik"
	ProxyHAProxy ProxyType = "haproxy"
	ProxyApache  ProxyType = "apache"
	ProxyNginx   ProxyType = "nginx"
)

type ProxyConfig struct {
	ID         string    `json:"id" db:"id"`
	ServerID   string    `json:"server_id" db:"server_id"`
	ProxyType  string    `json:"proxy_type" db:"proxy_type"`
	ConfigPath string    `json:"config_path" db:"config_path"`
	ConfigHash string    `json:"config_hash" db:"config_hash"`
	BackupPath string    `json:"backup_path" db:"backup_path"`
	Status     string    `json:"status" db:"status"`
	Version    string    `json:"version" db:"version"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type RouteConfig struct {
	ID               int64           `json:"id" db:"id"`
	ProxyID          string          `json:"proxy_id" db:"proxy_id"`
	Domain           string          `json:"domain" db:"domain"`
	Path             string          `json:"path" db:"path"`
	TargetProtocol   string          `json:"target_protocol" db:"target_protocol"`
	TargetHost       string          `json:"target_host" db:"target_host"`
	TargetPort       int             `json:"target_port" db:"target_port"`
	SSLEnabled       bool            `json:"ssl_enabled" db:"ssl_enabled"`
	SSLCertificateID string          `json:"ssl_certificate_id" db:"ssl_certificate_id"`
	WebSocketSupport bool            `json:"websocket_support" db:"websocket_support"`
	LoadBalance      string          `json:"load_balance" db:"load_balance"`
	RateLimitRPS     int             `json:"rate_limit_rps" db:"rate_limit_rps"`
	Middlewares      json.RawMessage `json:"middlewares" db:"middlewares"`
	Status           string          `json:"status" db:"status"`
	Priority         int             `json:"priority" db:"priority"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

type Controller struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Controller {
	db.Exec(`CREATE TABLE IF NOT EXISTS traffic_proxies (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		server_id UUID NOT NULL,
		proxy_type VARCHAR(20) NOT NULL,
		config_path TEXT NOT NULL DEFAULT '',
		config_hash VARCHAR(64) DEFAULT '',
		backup_path TEXT DEFAULT '',
		status VARCHAR(20) DEFAULT 'unknown',
		version VARCHAR(20) DEFAULT '',
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS traffic_routes (
		id BIGSERIAL PRIMARY KEY,
		proxy_id UUID NOT NULL,
		domain VARCHAR(255) DEFAULT '',
		path VARCHAR(500) DEFAULT '/',
		target_protocol VARCHAR(10) DEFAULT 'http',
		target_host VARCHAR(255) NOT NULL,
		target_port INT NOT NULL,
		ssl_enabled BOOLEAN DEFAULT false,
		ssl_certificate_id VARCHAR(255) DEFAULT '',
		websocket_support BOOLEAN DEFAULT false,
		load_balance VARCHAR(20) DEFAULT 'round_robin',
		rate_limit_rps INT DEFAULT 0,
		middlewares JSONB DEFAULT '[]',
		status VARCHAR(20) DEFAULT 'active',
		priority INT DEFAULT 100,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		updated_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	return &Controller{db: db}
}

func (c *Controller) ListProxies(w http.ResponseWriter, r *http.Request) {
	var proxies []ProxyConfig
	c.db.Select(&proxies, `SELECT * FROM traffic_proxies ORDER BY created_at DESC`)
	respond(w, 200, map[string]interface{}{"data": proxies})
}

func (c *Controller) RegisterProxy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerID   string `json:"server_id"`
		ProxyType  string `json:"proxy_type"`
		ConfigPath string `json:"config_path"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	var p ProxyConfig
	err := c.db.Get(&p, `INSERT INTO traffic_proxies (server_id, proxy_type, config_path) VALUES ($1,$2,$3) RETURNING *`,
		req.ServerID, req.ProxyType, req.ConfigPath)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, map[string]interface{}{"data": p})
}

func (c *Controller) GetProxy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p ProxyConfig
	if err := c.db.Get(&p, `SELECT * FROM traffic_proxies WHERE id=$1`, id); err != nil {
		respond(w, 404, map[string]string{"error": "proxy not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": p})
}

func (c *Controller) ListRoutes(w http.ResponseWriter, r *http.Request) {
	proxyID := chi.URLParam(r, "id")
	var routes []RouteConfig
	c.db.Select(&routes, `SELECT * FROM traffic_routes WHERE proxy_id=$1 ORDER BY priority ASC`, proxyID)
	respond(w, 200, map[string]interface{}{"data": routes})
}

func (c *Controller) AddRoute(w http.ResponseWriter, r *http.Request) {
	proxyID := chi.URLParam(r, "id")
	var req RouteConfig
	json.NewDecoder(r.Body).Decode(&req)
	req.ProxyID = proxyID
	req.Middlewares = json.RawMessage("[]")

	err := c.db.Get(&req, `
		INSERT INTO traffic_routes (proxy_id, domain, path, target_protocol, target_host, target_port, ssl_enabled, ssl_certificate_id, websocket_support, load_balance, rate_limit_rps, status, priority)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING *
	`, proxyID, req.Domain, req.Path, req.TargetProtocol, req.TargetHost, req.TargetPort,
		req.SSLEnabled, req.SSLCertificateID, req.WebSocketSupport, req.LoadBalance, req.RateLimitRPS, "active", req.Priority)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}

	c.queueReload(proxyID, "route_added")
	log.Info().Str("proxy_id", proxyID).Str("domain", req.Domain).Msg("route added")
	respond(w, 201, map[string]interface{}{"data": req})
}

func (c *Controller) UpdateRoute(w http.ResponseWriter, r *http.Request) {
	routeID := chi.URLParam(r, "rid")
	var req struct {
		Domain     *string `json:"domain"`
		TargetPort *int    `json:"target_port"`
		SSLEnabled *bool   `json:"ssl_enabled"`
		Status     *string `json:"status"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Domain != nil {
		c.db.Exec(`UPDATE traffic_routes SET domain=$1, updated_at=NOW() WHERE id=$2`, *req.Domain, routeID)
	}
	if req.TargetPort != nil {
		c.db.Exec(`UPDATE traffic_routes SET target_port=$1, updated_at=NOW() WHERE id=$2`, *req.TargetPort, routeID)
	}
	if req.Status != nil {
		c.db.Exec(`UPDATE traffic_routes SET status=$1, updated_at=NOW() WHERE id=$2`, *req.Status, routeID)
	}

	respond(w, 200, map[string]string{"message": "route updated"})
}

func (c *Controller) DeleteRoute(w http.ResponseWriter, r *http.Request) {
	routeID := chi.URLParam(r, "rid")
	var proxyID string
	c.db.Get(&proxyID, `SELECT proxy_id FROM traffic_routes WHERE id=$1`, routeID)
	c.db.Exec(`DELETE FROM traffic_routes WHERE id=$1`, routeID)
	c.queueReload(proxyID, "route_deleted")
	respond(w, 200, map[string]string{"message": "route deleted"})
}

func (c *Controller) ReloadProxy(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	c.queueReload(id, "manual_reload")
	respond(w, 200, map[string]interface{}{"message": "reload command queued for proxy " + id})
}

func (c *Controller) BackupProxyConfig(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p ProxyConfig
	c.db.Get(&p, `SELECT * FROM traffic_proxies WHERE id=$1`, id)
	c.db.Exec(`UPDATE traffic_proxies SET backup_path=$1, updated_at=NOW() WHERE id=$2`,
		p.ConfigPath+".bak."+time.Now().Format("20060102-150405"), id)
	respond(w, 200, map[string]interface{}{"message": "proxy config backup triggered", "proxy_id": id})
}

func (c *Controller) queueReload(proxyID, reason string) {
	c.db.Exec(`INSERT INTO agent_commands (agent_id, command_type, params)
		SELECT a.id, 'proxy_reload:'||$2, jsonb_build_object('proxy_id', $1)
		FROM traffic_proxies tp JOIN agents a ON a.server_id = tp.server_id
		WHERE tp.id = $1 LIMIT 1`, proxyID, reason)
}

func (c *Controller) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/traffic", func(r chi.Router) {
		r.Get("/proxies", c.ListProxies)
		r.Post("/proxies", c.RegisterProxy)
		r.Get("/proxies/{id}", c.GetProxy)
		r.Get("/proxies/{id}/routes", c.ListRoutes)
		r.Post("/proxies/{id}/routes", c.AddRoute)
		r.Put("/proxies/{id}/routes/{rid}", c.UpdateRoute)
		r.Delete("/proxies/{id}/routes/{rid}", c.DeleteRoute)
		r.Post("/proxies/{id}/reload", c.ReloadProxy)
		r.Post("/proxies/{id}/backup", c.BackupProxyConfig)
	})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
