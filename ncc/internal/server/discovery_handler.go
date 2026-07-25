package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Discovery ──────────────────────────────────

type DiscoveryEngine struct {
	db *sqlx.DB
}

func NewDiscoveryEngine(db *sqlx.DB) *DiscoveryEngine {
	return &DiscoveryEngine{db: db}
}

type DiscoveredService struct {
	Name      string `json:"name" db:"name"`
	Type      string `json:"type" db:"type"`
	Instances []DiscoveredInstance `json:"instances"`
}

type DiscoveredInstance struct {
	ID       string `json:"id" db:"id"`
	Host     string `json:"host" db:"host"`
	Port     int    `json:"port" db:"port"`
	Status   string `json:"status" db:"status"`
	IsReady  bool   `json:"is_ready" db:"is_ready"`
	ServerID string `json:"server_id,omitempty" db:"server_id"`
}

func (d *DiscoveryEngine) Resolve(w http.ResponseWriter, r *http.Request) {
	serviceName := chi.URLParam(r, "name")

	var svc struct {
		ID   string `db:"id"`
		Name string `db:"name"`
		Type string `db:"type"`
	}
	err := d.db.Get(&svc, `SELECT id, name, type FROM services WHERE name = $1`, serviceName)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "service not found"})
		return
	}

	var instances []DiscoveredInstance
	healthFilter := r.URL.Query().Get("healthy")
	if healthFilter == "true" {
		d.db.Select(&instances, `
			SELECT si.id, COALESCE(si.host, s.private_ip, s.name) as host,
			       COALESCE(si.port, 0) as port, si.status, si.is_ready,
			       COALESCE(si.server_id::text, '') as server_id
			FROM service_instances si
			LEFT JOIN servers s ON s.id = si.server_id
			WHERE si.service_id = $1 AND si.status IN ('healthy', 'degraded') AND si.is_ready = true
		`, svc.ID)
	} else {
		d.db.Select(&instances, `
			SELECT si.id, COALESCE(si.host, s.private_ip, s.name) as host,
			       COALESCE(si.port, 0) as port, si.status, si.is_ready,
			       COALESCE(si.server_id::text, '') as server_id
			FROM service_instances si
			LEFT JOIN servers s ON s.id = si.server_id
			WHERE si.service_id = $1
		`, svc.ID)
	}

	resp := DiscoveredService{
		Name:      svc.Name,
		Type:      svc.Type,
		Instances: instances,
	}

	respond(w, http.StatusOK, map[string]interface{}{"data": resp})
}

func (d *DiscoveryEngine) ListAll(w http.ResponseWriter, r *http.Request) {
	type result struct {
		Name  string `db:"name" json:"name"`
		Type  string `db:"type" json:"type"`
		Count int    `db:"instance_count" json:"instance_count"`
	}

	var services []result
	d.db.Select(&services, `
		SELECT s.name, s.type, COUNT(si.id) as instance_count
		FROM services s
		LEFT JOIN service_instances si ON si.service_id = s.id
		GROUP BY s.name, s.type
		ORDER BY s.name
	`)

	respond(w, http.StatusOK, map[string]interface{}{"data": services})
}

func (d *DiscoveryEngine) DiscoverByCapability(w http.ResponseWriter, r *http.Request) {
	capability := r.URL.Query().Get("capability")

	var results []struct {
		ServiceName string `db:"service_name" json:"service_name"`
		Capability  string `db:"capability" json:"capability"`
		Version     string `db:"version" json:"version,omitempty"`
		Protocol    string `db:"protocol" json:"protocol,omitempty"`
		Endpoint    string `db:"endpoint" json:"endpoint,omitempty"`
	}

	d.db.Select(&results, `
		SELECT s.name as service_name, sc.capability,
		       COALESCE(sc.version, '') as version,
		       COALESCE(sc.protocol, '') as protocol,
		       COALESCE(sc.endpoint, '') as endpoint
		FROM service_capabilities sc
		JOIN services s ON s.id = sc.service_id
		WHERE sc.capability ILIKE $1
		ORDER BY s.name, sc.capability
	`, "%"+capability+"%")

	respond(w, http.StatusOK, map[string]interface{}{"data": results})
}

// ─── Routing Engine ─────────────────────────────

type RoutingEngine struct {
	db *sqlx.DB
}

func NewRoutingEngine(db *sqlx.DB) *RoutingEngine {
	return &RoutingEngine{db: db}
}

type RouteEntry struct {
	ServiceName   string   `json:"service_name"`
	Instances     []RouteTarget `json:"instances"`
	Strategy      string   `json:"strategy"`
	PrimaryDC     string   `json:"primary_dc"`
}

type RouteTarget struct {
	InstanceID string  `json:"instance_id"`
	Host       string  `json:"host"`
	Port       int     `json:"port"`
	Weight     int     `json:"weight"`
	Status     string  `json:"status"`
	LatencyMs  float64 `json:"latency_ms"`
}

type RoutePolicy struct {
	ID             string `json:"id" db:"id"`
	ServiceName    string `json:"service_name" db:"service_name"`
	Strategy       string `json:"strategy" db:"strategy"`
	PrimaryDC      string `json:"primary_dc" db:"primary_dc"`
	FailoverDC     string `json:"failover_dc" db:"failover_dc"`
	MaxRetries     int    `json:"max_retries" db:"max_retries"`
	RetryBackoff   string `json:"retry_backoff" db:"retry_backoff"`
	TimeoutMs      int    `json:"timeout_ms" db:"timeout_ms"`
	CircuitBreaker bool   `json:"circuit_breaker" db:"circuit_breaker"`
	FailoverChain  string `json:"failover_chain" db:"failover_chain"`
}

func (r *RoutingEngine) ComputeRoute(w http.ResponseWriter, req *http.Request) {
	serviceName := chi.URLParam(req, "name")

	var svcID string
	err := r.db.Get(&svcID, `SELECT id FROM services WHERE name = $1`, serviceName)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "service not found"})
		return
	}

	var instances []struct {
		ID     string  `db:"id"`
		Host   string  `db:"host"`
		Port   int     `db:"port"`
		Status string  `db:"status"`
	}

	r.db.Select(&instances, `
		SELECT si.id, COALESCE(si.host, s.private_ip, s.name) as host,
		       COALESCE(si.port, 0) as port, si.status
		FROM service_instances si
		LEFT JOIN servers s ON s.id = si.server_id
		WHERE si.service_id = $1 AND si.status IN ('healthy', 'degraded') AND si.is_ready = true
	`, svcID)

	policy := r.getPolicy(serviceName)

	targets := make([]RouteTarget, len(instances))
	for i, inst := range instances {
		targets[i] = RouteTarget{
			InstanceID: inst.ID,
			Host:       inst.Host,
			Port:       inst.Port,
			Weight:     100 / len(instances),
			Status:     inst.Status,
		}
		if len(instances) == 0 {
			targets[i].Weight = 0
		}
	}

	route := RouteEntry{
		ServiceName: serviceName,
		Instances:   targets,
		Strategy:    policy.Strategy,
		PrimaryDC:   policy.PrimaryDC,
	}

	respond(w, http.StatusOK, map[string]interface{}{"data": route})
}

func (r *RoutingEngine) ListStrategies(w http.ResponseWriter, req *http.Request) {
	strategies := []map[string]string{
		{"id": "round_robin", "name": "Round Robin", "description": "Distributes requests evenly across all healthy instances"},
		{"id": "weighted", "name": "Weighted", "description": "Distributes based on configured weight per instance"},
		{"id": "least_connections", "name": "Least Connections", "description": "Routes to instance with fewest active connections"},
		{"id": "least_latency", "name": "Least Latency", "description": "Routes to instance with lowest response time"},
		{"id": "consistent_hash", "name": "Consistent Hash", "description": "Routes based on hash of request key for sticky sessions"},
		{"id": "geo_preferred", "name": "Geographic Preferred", "description": "Routes to nearest data center; falls back to remote"},
		{"id": "random", "name": "Random", "description": "Randomly selects a healthy instance"},
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": strategies})
}

func (r *RoutingEngine) GetPolicy(w http.ResponseWriter, req *http.Request) {
	serviceName := chi.URLParam(req, "name")
	policy := r.getPolicy(serviceName)
	respond(w, http.StatusOK, map[string]interface{}{"data": policy})
}

func (r *RoutingEngine) SetPolicy(w http.ResponseWriter, req *http.Request) {
	serviceName := chi.URLParam(req, "name")

	var p RoutePolicy
	if err := json.NewDecoder(req.Body).Decode(&p); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	p.ServiceName = serviceName

	err := r.db.QueryRow(`
		INSERT INTO route_policies (service_name, strategy, primary_dc, failover_dc,
			max_retries, retry_backoff, timeout_ms, circuit_breaker, failover_chain)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (service_name) DO UPDATE SET
			strategy=$2, primary_dc=$3, failover_dc=$4, max_retries=$5,
			retry_backoff=$6, timeout_ms=$7, circuit_breaker=$8, failover_chain=$9
		RETURNING id
	`, serviceName, p.Strategy, p.PrimaryDC, p.FailoverDC,
		p.MaxRetries, p.RetryBackoff, p.TimeoutMs, p.CircuitBreaker, p.FailoverChain,
	).Scan(&p.ID)

	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "policy save failed"})
		return
	}

	log.Info().Str("service", serviceName).Str("strategy", p.Strategy).Msg("routing policy updated")
	respond(w, http.StatusOK, map[string]interface{}{"data": p})
}

func (r *RoutingEngine) getPolicy(serviceName string) RoutePolicy {
	var p RoutePolicy
	err := r.db.Get(&p, `
		SELECT * FROM route_policies WHERE service_name = $1
	`, serviceName)
	if err != nil {
		return RoutePolicy{
			ServiceName:   serviceName,
			Strategy:      "round_robin",
			MaxRetries:    3,
			RetryBackoff:  "exponential",
			TimeoutMs:     30000,
		}
	}
	return p
}

// ─── SDK Manager ────────────────────────────────

type SDKManager struct {
	db *sqlx.DB
}

func NewSDKManager(db *sqlx.DB) *SDKManager {
	return &SDKManager{db: db}
}

type SDKClient struct {
	ID         string `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	Language   string `json:"language" db:"language"`
	Version    string `json:"version" db:"version"`
	APIKey     string `json:"api_key,omitempty" db:"api_key"`
	IsActive   bool   `json:"is_active" db:"is_active"`
	LastSeen   *string `json:"last_seen,omitempty" db:"last_seen"`
	CreatedAt  string `json:"created_at" db:"created_at"`
}

func (s *SDKManager) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Language string `json:"language"`
		Version  string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	validLangs := map[string]bool{"go": true, "python": true, "nodejs": true, "java": true, "cpp": true, "dotnet": true}
	if !validLangs[req.Language] {
		respond(w, http.StatusBadRequest, map[string]string{"error": "unsupported language"})
		return
	}

	apiKey := generateUUID()[:32]

	var client SDKClient
	err := s.db.QueryRow(`
		INSERT INTO sdk_clients (name, language, version, api_key)
		VALUES ($1,$2,$3,$4)
		RETURNING id, api_key, created_at
	`, req.Name, req.Language, req.Version, apiKey,
	).Scan(&client.ID, &client.APIKey, &client.CreatedAt)

	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "register failed"})
		return
	}

	client.Name = req.Name
	client.Language = req.Language
	client.Version = req.Version
	client.IsActive = true

	log.Info().Str("client_id", client.ID).Str("language", req.Language).Msg("SDK client registered")
	respond(w, http.StatusCreated, map[string]interface{}{"data": client})
}

func (s *SDKManager) List(w http.ResponseWriter, r *http.Request) {
	var clients []SDKClient
	s.db.Select(&clients, `SELECT * FROM sdk_clients WHERE is_active = true ORDER BY created_at DESC`)
	respond(w, http.StatusOK, map[string]interface{}{"data": clients})
}

func (s *SDKManager) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var client SDKClient
	err := s.db.Get(&client, `SELECT * FROM sdk_clients WHERE id = $1`, id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "client not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": client})
}

func (s *SDKManager) RegenerateKey(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	newKey := generateUUID()[:32]

	_, err := s.db.Exec(`UPDATE sdk_clients SET api_key = $1 WHERE id = $2`, newKey, id)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "key rotation failed"})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]string{"api_key": newKey},
	})
}

func (s *SDKManager) Deactivate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s.db.Exec(`UPDATE sdk_clients SET is_active = false WHERE id = $1`, id)
	respond(w, http.StatusOK, map[string]string{"message": "deactivated"})
}

func (s *SDKManager) Versions(w http.ResponseWriter, r *http.Request) {
	versions := map[string]interface{}{
		"narad": "0.1.0",
		"sdk": map[string]string{
			"go":     "0.1.0",
			"python": "0.1.0",
			"nodejs": "0.1.0",
			"java":   "0.1.0",
			"cpp":    "0.1.0",
			"dotnet": "0.1.0",
		},
		"api_version": "v1",
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": versions})
}

var _ = strings.TrimSpace
var _ = fmt.Sprintf
