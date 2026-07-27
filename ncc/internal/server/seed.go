package server

import (
	"context"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type SeedService struct {
	db *sqlx.DB
}

func NewSeedService(db *sqlx.DB) *SeedService {
	return &SeedService{db: db}
}

func (s *SeedService) LoadSeedData(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	loaded := []string{}

	// Users
	var userCount int
	s.db.Get(&userCount, `SELECT COUNT(*) FROM users`)
	if userCount == 0 {
		s.db.Exec(`INSERT INTO users (email, password_hash, display_name, role, is_active, is_email_verified) VALUES
			('admin@narad.ai', '$2a$12$OsHsj1W7G1WVN8Nnyr9j4Oac4BdKZgsEqCZNKQZbiOeT5/7o2nLNi', 'Narad Admin', 'super_admin', true, true),
			('admin', '$2a$12$OsHsj1W7G1WVN8Nnyr9j4Oac4BdKZgsEqCZNKQZbiOeT5/7o2nLNi', 'Administrator', 'super_admin', true, true),
			('operator@narad.ai', '$2a$12$OsHsj1W7G1WVN8Nnyr9j4Oac4BdKZgsEqCZNKQZbiOeT5/7o2nLNi', 'Platform Operator', 'operator', true, true)
		ON CONFLICT (email) DO NOTHING`)
		loaded = append(loaded, "2 users")
	}

	// Organization
	var orgCount int
	s.db.Get(&orgCount, `SELECT COUNT(*) FROM organizations`)
	if orgCount == 0 {
		s.db.Exec(`INSERT INTO organizations (name, slug, description) VALUES ('AlgoIQ Software Solutions', 'algoiq', 'Primary organization for Narad platform') ON CONFLICT (slug) DO NOTHING`)
		s.db.Exec(`INSERT INTO environments (organization_id, name, type, color, is_default, sort_order) SELECT id, 'Production', 'production', '#43A047', true, 1 FROM organizations WHERE slug='algoiq' ON CONFLICT DO NOTHING`)
		s.db.Exec(`INSERT INTO environments (organization_id, name, type, color, sort_order) SELECT id, 'Staging', 'staging', '#F9A825', 2 FROM organizations WHERE slug='algoiq' ON CONFLICT DO NOTHING`)
		s.db.Exec(`INSERT INTO environments (organization_id, name, type, color, sort_order) SELECT id, 'Development', 'development', '#1E88E5', 3 FROM organizations WHERE slug='algoiq' ON CONFLICT DO NOTHING`)
		loaded = append(loaded, "1 org + 3 environments")
	}

	// Servers
	var serverCount int
	s.db.Get(&serverCount, `SELECT COUNT(*) FROM servers`)
	if serverCount == 0 {
		s.db.Exec(`INSERT INTO servers (name, environment, public_ip, private_ip, os, cpu_cores, ram_gb, storage_gb, owner, status) VALUES
			('web-prod-01', 'Production', '203.0.113.10', '10.0.1.10', 'Ubuntu 22.04 LTS', 8, 32, 500, 'platform-team', 'online'),
			('web-prod-02', 'Production', '203.0.113.11', '10.0.1.11', 'Ubuntu 22.04 LTS', 8, 32, 500, 'platform-team', 'online'),
			('db-prod-01', 'Production', NULL, '10.0.2.10', 'Ubuntu 22.04 LTS', 16, 64, 2000, 'data-team', 'online'),
			('db-prod-02', 'Production', NULL, '10.0.2.11', 'Ubuntu 22.04 LTS', 16, 64, 2000, 'data-team', 'degraded'),
			('cache-prod-01', 'Production', NULL, '10.0.3.10', 'Ubuntu 22.04 LTS', 4, 16, 200, 'platform-team', 'online')
		`)
		loaded = append(loaded, "5 servers")
	}

	// Services
	var svcCount int
	s.db.Get(&svcCount, `SELECT COUNT(*) FROM services`)
	if svcCount == 0 {
		s.db.Exec(`INSERT INTO services (name, type, description, owner_team, criticality) VALUES
			('payment-api', 'api', 'Payment processing REST API', 'payments-team', 'critical'),
			('order-service', 'api', 'Order management service', 'orders-team', 'critical'),
			('ganesh-engine', 'engine', 'Market data analytics engine', 'analytics-team', 'critical'),
			('lakshmi-engine', 'engine', 'Data ingestion engine', 'data-team', 'high'),
			('surya-engine', 'engine', 'Order execution engine', 'trading-team', 'critical')
		`)
		loaded = append(loaded, "5 services")
	}

	// Alert Rules
	var ruleCount int
	s.db.Get(&ruleCount, `SELECT COUNT(*) FROM alert_rules`)
	if ruleCount == 0 {
		s.db.Exec(`INSERT INTO alert_rules (name, metric, condition, threshold, duration, severity, channels) VALUES
			('CPU Critical', 'cpu_percent', 'gt', 90, '5m', 'critical', 'email,slack'),
			('Memory Warning', 'ram_percent', 'gt', 85, '10m', 'warning', 'slack'),
			('Disk Space Low', 'disk_percent', 'gt', 90, '5m', 'critical', 'email,slack'),
			('Service Down', 'service_status', 'eq', 0, '1m', 'critical', 'email,slack,pagerduty'),
			('High Latency', 'latency_ms', 'gt', 500, '5m', 'warning', 'slack'),
			('Certificate Expiry', 'cert_days_remaining', 'lt', 30, '24h', 'warning', 'email')
		`)
		loaded = append(loaded, "6 alert rules")
	}

	// Connection Templates
	var tmplCount int
	s.db.Get(&tmplCount, `SELECT COUNT(*) FROM connection_templates`)
	if tmplCount == 0 {
		s.db.Exec(`INSERT INTO connection_templates (name, description, protocol, auth_type, encryption) VALUES
			('REST API', 'Standard REST API with TLS', 'https', 'bearer', 'tls'),
			('gRPC Service', 'gRPC with mTLS', 'grpc', 'mtls', 'mtls'),
			('PostgreSQL', 'Database connection', 'tcp', 'password', 'tls'),
			('Redis Cache', 'Cache connection', 'tcp', 'password', 'tls'),
			('FIX Protocol', 'Financial exchange', 'fix', 'ssl', 'ssl'),
			('Kafka Broker', 'Message broker', 'kafka', 'ssl', 'ssl'),
			('NATS Messaging', 'Message bus', 'tcp', 'none', 'tls'),
			('WebSocket Stream', 'Real-time stream', 'ws', 'bearer', 'tls')
		`)
		loaded = append(loaded, "8 connection templates")
	}

	_ = ctx
	log.Info().Strs("loaded", loaded).Msg("seed data loaded")
	respond(w, http.StatusOK, map[string]interface{}{
		"message": "Seed data loaded successfully",
		"loaded":  loaded,
	})
}

func (s *SeedService) SeedStatus(w http.ResponseWriter, r *http.Request) {
	var users, orgs, servers, services, rules, templates int
	s.db.Get(&users, `SELECT COUNT(*) FROM users`)
	s.db.Get(&orgs, `SELECT COUNT(*) FROM organizations`)
	s.db.Get(&servers, `SELECT COUNT(*) FROM servers`)
	s.db.Get(&services, `SELECT COUNT(*) FROM services`)
	s.db.Get(&rules, `SELECT COUNT(*) FROM alert_rules`)
	s.db.Get(&templates, `SELECT COUNT(*) FROM connection_templates`)

	respond(w, http.StatusOK, map[string]interface{}{"data": map[string]int{
		"users": users, "organizations": orgs, "servers": servers,
		"services": services, "alert_rules": rules, "connection_templates": templates,
	}})
}
