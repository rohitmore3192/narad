package database

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func Connect(cfg DatabaseConfig) (*sqlx.DB, error) {
	db, err := sqlx.Connect(cfg.Driver, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("database connect: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping: %w", err)
	}

	return db, nil
}

func Migrate(db *sqlx.DB, driver string) error {
	schema := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		display_name VARCHAR(100) NOT NULL,
		role VARCHAR(50) NOT NULL DEFAULT 'viewer',
		is_active BOOLEAN NOT NULL DEFAULT true,
		is_email_verified BOOLEAN NOT NULL DEFAULT false,
		mfa_enabled BOOLEAN NOT NULL DEFAULT false,
		mfa_secret VARCHAR(255) NOT NULL DEFAULT '',
		failed_login_attempts INT NOT NULL DEFAULT 0,
		locked_until TIMESTAMPTZ,
		last_login_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		refresh_token VARCHAR(255) NOT NULL,
		user_agent TEXT DEFAULT '',
		ip_address VARCHAR(45) DEFAULT '',
		expires_at TIMESTAMPTZ NOT NULL,
		is_revoked BOOLEAN NOT NULL DEFAULT false,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS refresh_tokens (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		family VARCHAR(64) NOT NULL,
		token_hash VARCHAR(64) NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		is_used BOOLEAN NOT NULL DEFAULT false,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS servers (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		environment VARCHAR(50) NOT NULL DEFAULT 'development',
		public_ip VARCHAR(45),
		private_ip VARCHAR(45),
		os VARCHAR(255),
		cpu_cores INT,
		ram_gb INT,
		storage_gb INT,
		owner VARCHAR(255),
		status VARCHAR(50) NOT NULL DEFAULT 'offline',
		last_seen TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS agents (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		server_id UUID REFERENCES servers(id) ON DELETE SET NULL,
		agent_version VARCHAR(50),
		hostname VARCHAR(255),
		os_type VARCHAR(100),
		os_version VARCHAR(100),
		cpu_model VARCHAR(255),
		status VARCHAR(50) NOT NULL DEFAULT 'offline',
		last_heartbeat TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS connections (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		source_id UUID NOT NULL,
		source_type VARCHAR(50) NOT NULL,
		dest_id UUID NOT NULL,
		dest_type VARCHAR(50) NOT NULL,
		protocol VARCHAR(50) NOT NULL DEFAULT 'tcp',
		port INT,
		auth_type VARCHAR(50) NOT NULL DEFAULT 'none',
		encryption VARCHAR(50) NOT NULL DEFAULT 'tls',
		compression VARCHAR(50) DEFAULT 'none',
		priority INT NOT NULL DEFAULT 5,
		retry_attempts INT NOT NULL DEFAULT 3,
		timeout_ms INT NOT NULL DEFAULT 30000,
		status VARCHAR(50) NOT NULL DEFAULT 'unknown',
		latency_ms DOUBLE PRECISION,
		throughput_mbps DOUBLE PRECISION,
		is_template BOOLEAN NOT NULL DEFAULT false,
		template_name VARCHAR(255),
		config JSONB,
		last_tested_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS connection_templates (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		description TEXT,
		protocol VARCHAR(50) NOT NULL,
		auth_type VARCHAR(50) NOT NULL DEFAULT 'none',
		encryption VARCHAR(50) NOT NULL DEFAULT 'tls',
		compression VARCHAR(50) DEFAULT 'none',
		config JSONB,
		use_count INT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS tunnels (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		source_agent_id UUID NOT NULL,
		dest_agent_id UUID NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'establishing',
		encryption VARCHAR(50) NOT NULL DEFAULT 'mtls',
		compression VARCHAR(50) DEFAULT 'zstd',
		compression_level INT NOT NULL DEFAULT 3,
		active_channels INT NOT NULL DEFAULT 0,
		bytes_sent BIGINT NOT NULL DEFAULT 0,
		bytes_received BIGINT NOT NULL DEFAULT 0,
		reconnect_count INT NOT NULL DEFAULT 0,
		uptime_seconds BIGINT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		last_active_at TIMESTAMPTZ
	);

	CREATE INDEX IF NOT EXISTS idx_connections_status ON connections(status);
	CREATE INDEX IF NOT EXISTS idx_connections_protocol ON connections(protocol);
	CREATE INDEX IF NOT EXISTS idx_tunnels_agent ON tunnels(source_agent_id);

	CREATE TABLE IF NOT EXISTS route_policies (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		service_name VARCHAR(255) UNIQUE NOT NULL,
		strategy VARCHAR(50) NOT NULL DEFAULT 'round_robin',
		primary_dc VARCHAR(255),
		failover_dc VARCHAR(255),
		max_retries INT NOT NULL DEFAULT 3,
		retry_backoff VARCHAR(50) NOT NULL DEFAULT 'exponential',
		timeout_ms INT NOT NULL DEFAULT 30000,
		circuit_breaker BOOLEAN NOT NULL DEFAULT true,
		failover_chain TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS sdk_clients (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		language VARCHAR(50) NOT NULL,
		version VARCHAR(50),
		api_key VARCHAR(64) UNIQUE NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT true,
		last_seen TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_route_policies_service ON route_policies(service_name);

	CREATE TABLE IF NOT EXISTS connectors (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		category VARCHAR(50) NOT NULL,
		sub_category VARCHAR(100),
		type VARCHAR(100) NOT NULL,
		protocol VARCHAR(100) NOT NULL,
		version VARCHAR(50),
		host VARCHAR(255),
		port INT,
		config JSONB,
		status VARCHAR(50) NOT NULL DEFAULT 'registered',
		health_url TEXT,
		last_tested TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_connectors_category ON connectors(category);

	CREATE TABLE IF NOT EXISTS system_metrics (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		server_id UUID NOT NULL,
		cpu_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
		ram_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
		disk_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
		network_rx_bytes BIGINT NOT NULL DEFAULT 0,
		network_tx_bytes BIGINT NOT NULL DEFAULT 0,
		recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS logs (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		level VARCHAR(20) NOT NULL,
		source VARCHAR(255) NOT NULL,
		message TEXT NOT NULL,
		correlation_id UUID,
		server_id UUID,
		metadata JSONB,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS audit_logs (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		actor VARCHAR(255) NOT NULL,
		action VARCHAR(100) NOT NULL,
		resource VARCHAR(100) NOT NULL,
		resource_id VARCHAR(255),
		old_value JSONB,
		new_value JSONB,
		ip_address VARCHAR(45),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS alert_rules (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		metric VARCHAR(100) NOT NULL,
		condition VARCHAR(50) NOT NULL,
		threshold DOUBLE PRECISION NOT NULL,
		duration VARCHAR(20) NOT NULL DEFAULT '5m',
		severity VARCHAR(20) NOT NULL DEFAULT 'warning',
		channels TEXT NOT NULL DEFAULT 'email',
		enabled BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS alerts (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		rule_id UUID REFERENCES alert_rules(id),
		message TEXT NOT NULL,
		source VARCHAR(255),
		status VARCHAR(20) NOT NULL DEFAULT 'active',
		acknowledged_by VARCHAR(255),
		resolved_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS incidents (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		title VARCHAR(500) NOT NULL,
		severity VARCHAR(20) NOT NULL DEFAULT 'major',
		status VARCHAR(20) NOT NULL DEFAULT 'open',
		affected_services TEXT,
		started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		resolved_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS incident_timeline (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
		event_type VARCHAR(50) NOT NULL,
		message TEXT NOT NULL,
		source VARCHAR(255),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS rca_reports (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		incident_id UUID NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
		root_cause TEXT NOT NULL,
		impact TEXT,
		resolution TEXT NOT NULL,
		prevention TEXT,
		confidence DOUBLE PRECISION DEFAULT 0.0,
		created_by VARCHAR(255),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_system_metrics_server ON system_metrics(server_id, recorded_at);
	CREATE INDEX IF NOT EXISTS idx_logs_level ON logs(level);
	CREATE INDEX IF NOT EXISTS idx_logs_source ON logs(source);
	CREATE INDEX IF NOT EXISTS idx_logs_created ON logs(created_at);
	CREATE INDEX IF NOT EXISTS idx_audit_resource ON audit_logs(resource, resource_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_status ON alerts(status);
	CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status);
	CREATE INDEX IF NOT EXISTS idx_timeline_incident ON incident_timeline(incident_id);

	CREATE TABLE IF NOT EXISTS certificates (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		domain VARCHAR(255) NOT NULL,
		issuer VARCHAR(255) NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'active',
		auto_renew BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS backup_tunnels (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		primary_tunnel_id UUID NOT NULL,
		source_agent_id UUID NOT NULL,
		dest_agent_id UUID NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'standby',
		last_tested TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS documents (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		title VARCHAR(500) NOT NULL,
		content TEXT NOT NULL,
		category VARCHAR(100),
		status VARCHAR(20) NOT NULL DEFAULT 'published',
		author VARCHAR(255),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_certificates_expires ON certificates(expires_at);
	CREATE INDEX IF NOT EXISTS idx_certificates_status ON certificates(status);
	CREATE INDEX IF NOT EXISTS idx_backup_tunnels_primary ON backup_tunnels(primary_tunnel_id);

	CREATE TABLE IF NOT EXISTS scheduled_tasks (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		category VARCHAR(100) NOT NULL,
		schedule VARCHAR(50) NOT NULL DEFAULT 'bod',
		max_retries INT NOT NULL DEFAULT 3,
		retry_delay_sec INT NOT NULL DEFAULT 30,
		escalation VARCHAR(255) DEFAULT '',
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		last_run TIMESTAMPTZ,
		last_result TEXT,
		next_run TIMESTAMPTZ,
		enabled BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS checklist_results (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		task_name VARCHAR(255) NOT NULL,
		category VARCHAR(100) NOT NULL,
		result VARCHAR(50) NOT NULL,
		evidence TEXT DEFAULT '',
		retry_count INT NOT NULL DEFAULT 0,
		executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS escalation_events (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		task_id UUID,
		task_name VARCHAR(255) NOT NULL,
		level INT NOT NULL DEFAULT 1,
		channel VARCHAR(100) NOT NULL,
		message TEXT,
		acknowledged_by VARCHAR(255),
		acknowledged_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_checklist_executed ON checklist_results(executed_at);
	CREATE INDEX IF NOT EXISTS idx_escalation_pending ON escalation_events(acknowledged_at) WHERE acknowledged_at IS NULL;

	-- Full-text search
	ALTER TABLE documents ADD COLUMN IF NOT EXISTS search_vector tsvector;
	CREATE INDEX IF NOT EXISTS idx_documents_search ON documents USING GIN(search_vector);

	-- Update trigger for documents
	CREATE OR REPLACE FUNCTION documents_search_update() RETURNS trigger AS $$
	BEGIN
		NEW.search_vector := setweight(to_tsvector('english', COALESCE(NEW.title, '')), 'A') || setweight(to_tsvector('english', COALESCE(NEW.content, '')), 'B');
		RETURN NEW;
	END
	$$ LANGUAGE plpgsql;

	DROP TRIGGER IF EXISTS trg_documents_search ON documents;
	CREATE TRIGGER trg_documents_search BEFORE INSERT OR UPDATE ON documents FOR EACH ROW EXECUTE FUNCTION documents_search_update();

	CREATE TABLE IF NOT EXISTS ai_tasks (
		id VARCHAR(100) PRIMARY KEY,
		agent VARCHAR(100) NOT NULL,
		action VARCHAR(100) NOT NULL,
		priority INT NOT NULL DEFAULT 5,
		status VARCHAR(50) NOT NULL DEFAULT 'assigned',
		result TEXT,
		confidence DOUBLE PRECISION DEFAULT 0.0,
		approval_required BOOLEAN DEFAULT false,
		approved_by VARCHAR(255),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		completed_at TIMESTAMPTZ
	);

	CREATE TABLE IF NOT EXISTS approval_requests (
		id VARCHAR(100) PRIMARY KEY,
		task_id VARCHAR(100),
		agent VARCHAR(100) NOT NULL,
		action VARCHAR(100) NOT NULL,
		reason TEXT,
		risk VARCHAR(50) DEFAULT 'medium',
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS agent_commands (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		agent_id UUID NOT NULL,
		command_type VARCHAR(100) NOT NULL,
		params JSONB DEFAULT '{}',
		executed BOOLEAN NOT NULL DEFAULT false,
		executed_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS organizations (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		slug VARCHAR(100) UNIQUE NOT NULL,
		description TEXT,
		logo_url TEXT,
		is_active BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS environments (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
		name VARCHAR(100) NOT NULL,
		type VARCHAR(20) NOT NULL DEFAULT 'development',
		color VARCHAR(7),
		description TEXT,
		is_default BOOLEAN NOT NULL DEFAULT false,
		sort_order INT NOT NULL DEFAULT 0,
		UNIQUE(organization_id, name),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS sites (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		environment_id UUID NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
		name VARCHAR(255) NOT NULL,
		location VARCHAR(255),
		provider VARCHAR(50),
		region VARCHAR(100),
		description TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS site_server_assignments (
		site_id UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
		server_id UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
		assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (site_id, server_id)
	);

	CREATE TABLE IF NOT EXISTS software (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		server_id UUID NOT NULL REFERENCES servers(id) ON DELETE CASCADE,
		name VARCHAR(255) NOT NULL,
		version VARCHAR(100),
		vendor VARCHAR(255),
		type VARCHAR(50) NOT NULL DEFAULT 'service',
		install_path TEXT,
		port_bindings JSONB,
		process_name VARCHAR(255),
		service_name VARCHAR(255),
		health_url TEXT,
		docs_url TEXT,
		start_cmd TEXT,
		stop_cmd TEXT,
		status VARCHAR(50) NOT NULL DEFAULT 'unknown',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS software_versions (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		software_id UUID NOT NULL REFERENCES software(id) ON DELETE CASCADE,
		version VARCHAR(100) NOT NULL,
		release_date DATE,
		changelog TEXT,
		deployed_by VARCHAR(255),
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS software_dependencies (
		software_id UUID NOT NULL REFERENCES software(id) ON DELETE CASCADE,
		depends_on_id UUID NOT NULL REFERENCES software(id) ON DELETE CASCADE,
		dependency_type VARCHAR(50) NOT NULL DEFAULT 'required',
		PRIMARY KEY (software_id, depends_on_id)
	);

	CREATE TABLE IF NOT EXISTS software_health_checks (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		software_id UUID NOT NULL REFERENCES software(id) ON DELETE CASCADE,
		type VARCHAR(50) NOT NULL DEFAULT 'http',
		endpoint TEXT,
		port INT,
		interval_sec INT NOT NULL DEFAULT 30,
		timeout_sec INT NOT NULL DEFAULT 5,
		threshold INT NOT NULL DEFAULT 3,
		enabled BOOLEAN NOT NULL DEFAULT true,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS services (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		type VARCHAR(50) NOT NULL,
		description TEXT,
		owner_team VARCHAR(255),
		criticality VARCHAR(20) NOT NULL DEFAULT 'medium',
		sla_target DECIMAL(5,4),
		documentation_url TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS service_instances (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
		server_id UUID REFERENCES servers(id) ON DELETE SET NULL,
		software_id UUID REFERENCES software(id) ON DELETE SET NULL,
		host VARCHAR(255),
		port INT,
		status VARCHAR(50) NOT NULL DEFAULT 'starting',
		is_ready BOOLEAN NOT NULL DEFAULT false,
		last_heartbeat TIMESTAMPTZ,
		metadata JSONB,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS service_capabilities (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
		capability VARCHAR(255) NOT NULL,
		version VARCHAR(50),
		protocol VARCHAR(50),
		endpoint VARCHAR(500),
		metadata JSONB,
		UNIQUE(service_id, capability)
	);

	CREATE TABLE IF NOT EXISTS apis (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		base_url TEXT NOT NULL,
		method VARCHAR(10) NOT NULL DEFAULT 'GET',
		auth_type VARCHAR(50) DEFAULT 'none',
		headers TEXT,
		timeout_ms INT DEFAULT 5000,
		retry_policy TEXT,
		version VARCHAR(50) DEFAULT 'v1',
		openapi_spec TEXT,
		software_id UUID REFERENCES software(id) ON DELETE SET NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'active',
		avg_response_ms DECIMAL(10,2) DEFAULT 0,
		availability_pct DECIMAL(5,2) DEFAULT 100,
		error_rate DECIMAL(5,2) DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS api_versions (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		api_id UUID NOT NULL REFERENCES apis(id) ON DELETE CASCADE,
		version VARCHAR(50) NOT NULL,
		spec TEXT,
		changelog TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_apis_software ON apis(software_id);
	CREATE INDEX IF NOT EXISTS idx_apis_method ON apis(method);
	CREATE INDEX IF NOT EXISTS idx_apis_status ON apis(status);
	CREATE INDEX IF NOT EXISTS idx_api_versions_api ON api_versions(api_id);

	CREATE INDEX IF NOT EXISTS idx_software_server ON software(server_id);
	CREATE INDEX IF NOT EXISTS idx_software_type ON software(type);
	CREATE INDEX IF NOT EXISTS idx_service_instances_service ON service_instances(service_id);
	CREATE INDEX IF NOT EXISTS idx_service_capabilities_service ON service_capabilities(service_id);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_hash ON refresh_tokens(token_hash);
	CREATE INDEX IF NOT EXISTS idx_refresh_tokens_family ON refresh_tokens(family);
	CREATE INDEX IF NOT EXISTS idx_servers_status ON servers(status);
	CREATE INDEX IF NOT EXISTS idx_servers_environment ON servers(environment);
	CREATE INDEX IF NOT EXISTS idx_servers_name ON servers(name);
	CREATE INDEX IF NOT EXISTS idx_agents_server_id ON agents(server_id);
	CREATE INDEX IF NOT EXISTS idx_agents_status ON agents(status);
	CREATE INDEX IF NOT EXISTS idx_environments_org ON environments(organization_id);
	CREATE INDEX IF NOT EXISTS idx_sites_env ON sites(environment_id);

	-- ============================================================
	-- NIR: Narad Infrastructure Registry Tables (V4 Foundation)
	-- ============================================================

	CREATE TABLE IF NOT EXISTS registry_entities (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		entity_type VARCHAR(50) NOT NULL,
		entity_name VARCHAR(255) NOT NULL,
		parent_id UUID,
		state VARCHAR(20) NOT NULL DEFAULT 'pending',
		health VARCHAR(20) NOT NULL DEFAULT 'unknown',
		metadata JSONB DEFAULT '{}',
		labels JSONB DEFAULT '{}',
		annotations JSONB DEFAULT '{}',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		deleted_at TIMESTAMPTZ
	);

	CREATE TABLE IF NOT EXISTS registry_dependencies (
		id BIGSERIAL PRIMARY KEY,
		source_id UUID NOT NULL REFERENCES registry_entities(id) ON DELETE CASCADE,
		target_id UUID NOT NULL REFERENCES registry_entities(id) ON DELETE CASCADE,
		dependency_type VARCHAR(50) NOT NULL DEFAULT 'requires',
		is_critical BOOLEAN NOT NULL DEFAULT false,
		metadata JSONB DEFAULT '{}',
		UNIQUE(source_id, target_id, dependency_type)
	);

	CREATE TABLE IF NOT EXISTS registry_resources (
		id BIGSERIAL PRIMARY KEY,
		entity_id UUID NOT NULL REFERENCES registry_entities(id) ON DELETE CASCADE,
		resource_type VARCHAR(50) NOT NULL,
		allocated_value DOUBLE PRECISION NOT NULL,
		used_value DOUBLE PRECISION NOT NULL DEFAULT 0,
		unit VARCHAR(20) NOT NULL,
		allocated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		released_at TIMESTAMPTZ
	);

	CREATE TABLE IF NOT EXISTS registry_state_transitions (
		id BIGSERIAL PRIMARY KEY,
		entity_id UUID NOT NULL REFERENCES registry_entities(id) ON DELETE CASCADE,
		from_state VARCHAR(20),
		to_state VARCHAR(20) NOT NULL,
		reason TEXT,
		triggered_by VARCHAR(100) NOT NULL DEFAULT 'system',
		transitioned_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS registry_versions (
		id BIGSERIAL PRIMARY KEY,
		entity_id UUID NOT NULL REFERENCES registry_entities(id) ON DELETE CASCADE,
		version INTEGER NOT NULL,
		snapshot JSONB NOT NULL,
		change_summary TEXT,
		created_by VARCHAR(100) NOT NULL DEFAULT 'system',
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		UNIQUE(entity_id, version)
	);

	CREATE INDEX IF NOT EXISTS idx_registry_entities_type ON registry_entities(entity_type);
	CREATE INDEX IF NOT EXISTS idx_registry_entities_state ON registry_entities(state);
	CREATE INDEX IF NOT EXISTS idx_registry_entities_health ON registry_entities(health);
	CREATE INDEX IF NOT EXISTS idx_registry_entities_parent ON registry_entities(parent_id);
	CREATE INDEX IF NOT EXISTS idx_registry_deps_source ON registry_dependencies(source_id);
	CREATE INDEX IF NOT EXISTS idx_registry_deps_target ON registry_dependencies(target_id);
	CREATE INDEX IF NOT EXISTS idx_registry_resources_entity ON registry_resources(entity_id);
	CREATE INDEX IF NOT EXISTS idx_registry_transitions_entity ON registry_state_transitions(entity_id);
	CREATE INDEX IF NOT EXISTS idx_registry_versions_entity ON registry_versions(entity_id);

	-- ============================================================
	-- PM2 Manager Tables
	-- ============================================================

	CREATE TABLE IF NOT EXISTS pm2_processes (
		id BIGSERIAL PRIMARY KEY,
		server_id UUID REFERENCES servers(id) ON DELETE CASCADE,
		pm2_internal_id INTEGER NOT NULL,
		name VARCHAR(255) NOT NULL,
		namespace VARCHAR(100) DEFAULT 'default',
		status VARCHAR(50) NOT NULL DEFAULT 'unknown',
		pid INTEGER,
		cpu_percent DOUBLE PRECISION DEFAULT 0,
		memory_mb DOUBLE PRECISION DEFAULT 0,
		uptime_seconds BIGINT DEFAULT 0,
		restarts INTEGER DEFAULT 0,
		unstable_restarts INTEGER DEFAULT 0,
		exec_mode VARCHAR(20) DEFAULT 'fork',
		instances INTEGER DEFAULT 1,
		node_version VARCHAR(50),
		script_path TEXT,
		exec_interpreter VARCHAR(255),
		watch_enabled BOOLEAN DEFAULT false,
		env_vars JSONB DEFAULT '{}',
		axm_monitor JSONB DEFAULT '{}',
		last_synced_at TIMESTAMPTZ DEFAULT NOW(),
		UNIQUE(server_id, pm2_internal_id)
	);

	CREATE TABLE IF NOT EXISTS pm2_logs (
		id BIGSERIAL PRIMARY KEY,
		server_id UUID REFERENCES servers(id) ON DELETE CASCADE,
		pm2_process_name VARCHAR(255) NOT NULL,
		stream VARCHAR(10) NOT NULL DEFAULT 'out',
		message TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE INDEX IF NOT EXISTS idx_pm2_processes_server ON pm2_processes(server_id);
	CREATE INDEX IF NOT EXISTS idx_pm2_processes_status ON pm2_processes(status);
	CREATE INDEX IF NOT EXISTS idx_pm2_logs_server_time ON pm2_logs(server_id, created_at DESC);
	`

	_, err := db.Exec(schema)
	return err
}

type DatabaseConfig struct {
	Driver       string
	Host         string
	Port         int
	Name         string
	User         string
	Password     string
	SSLMode      string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLifetime time.Duration
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}
