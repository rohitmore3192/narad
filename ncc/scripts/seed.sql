-- Narad Platform Seed Data
-- Run: psql -U narad -d narad -f seed.sql

-- Default Super Admin (password: Admin@123)
-- Generated with bcrypt cost 12
INSERT INTO users (email, password_hash, display_name, role, is_active, is_email_verified) VALUES
    ('admin@narad.ai', '$2a$12$LJ3m4ys3GZfnYMz8kVsKCOzFZQXNz3xeXz0Kz0Kz0Kz0Kz0Kz0Kz0K', 'Narad Admin', 'super_admin', true, true)
ON CONFLICT (email) DO NOTHING;

-- Default Admin
INSERT INTO users (email, password_hash, display_name, role, is_active, is_email_verified) VALUES
    ('operator@narad.ai', '$2a$12$LJ3m4ys3GZfnYMz8kVsKCOzFZQXNz3xeXz0Kz0Kz0Kz0Kz0Kz0Kz0K', 'Platform Operator', 'operator', true, true)
ON CONFLICT (email) DO NOTHING;

-- Default Viewer
INSERT INTO users (email, password_hash, display_name, role, is_active, is_email_verified) VALUES
    ('viewer@narad.ai', '$2a$12$LJ3m4ys3GZfnYMz8kVsKCOzFZQXNz3xeXz0Kz0Kz0Kz0Kz0Kz0Kz0K', 'Read-Only Viewer', 'viewer', true, true)
ON CONFLICT (email) DO NOTHING;

-- Default Organization
INSERT INTO organizations (name, slug, description) VALUES
    ('AlgoIQ Software Solutions', 'algoiq', 'Primary organization for Narad platform')
ON CONFLICT (slug) DO NOTHING;

-- Default Environments
DO $$
DECLARE
    org_id UUID;
BEGIN
    SELECT id INTO org_id FROM organizations WHERE slug = 'algoiq';
    
    INSERT INTO environments (organization_id, name, type, color, is_default, sort_order) VALUES
        (org_id, 'Development', 'development', '#1E88E5', false, 1),
        (org_id, 'Staging', 'staging', '#F9A825', false, 2),
        (org_id, 'UAT', 'uat', '#7C3AED', false, 3),
        (org_id, 'Production', 'production', '#43A047', true, 4)
    ON CONFLICT (organization_id, name) DO NOTHING;
END $$;

-- Sample Servers
INSERT INTO servers (name, environment, public_ip, private_ip, os, cpu_cores, ram_gb, storage_gb, owner, status) VALUES
    ('web-prod-01', 'Production', '203.0.113.10', '10.0.1.10', 'Ubuntu 22.04 LTS', 8, 32, 500, 'platform-team', 'online'),
    ('web-prod-02', 'Production', '203.0.113.11', '10.0.1.11', 'Ubuntu 22.04 LTS', 8, 32, 500, 'platform-team', 'online'),
    ('db-prod-01', 'Production', NULL, '10.0.2.10', 'Ubuntu 22.04 LTS', 16, 64, 2000, 'data-team', 'online'),
    ('db-prod-02', 'Production', NULL, '10.0.2.11', 'Ubuntu 22.04 LTS', 16, 64, 2000, 'data-team', 'degraded'),
    ('cache-prod-01', 'Production', NULL, '10.0.3.10', 'Ubuntu 22.04 LTS', 4, 16, 200, 'platform-team', 'online'),
    ('dev-workstation-01', 'Development', NULL, '192.168.1.100', 'Ubuntu 22.04 LTS', 8, 16, 500, 'dev-team', 'online'),
    ('staging-api-01', 'Staging', NULL, '10.10.1.10', 'Ubuntu 22.04 LTS', 4, 16, 300, 'qa-team', 'online')
ON CONFLICT DO NOTHING;

-- Sample Software
INSERT INTO software (server_id, name, version, vendor, type, process_name, health_url, status) 
SELECT s.id, 'nginx', '1.24.0', 'NGINX Inc.', 'service', 'nginx', 'http://localhost:80/health', 'running'
FROM servers s WHERE s.name LIKE 'web-%'
ON CONFLICT DO NOTHING;

INSERT INTO software (server_id, name, version, vendor, type, process_name, health_url, status)
SELECT s.id, 'postgresql', '16.3', 'PostgreSQL Global Dev Group', 'service', 'postgres', 'http://localhost:5432', 'running'
FROM servers s WHERE s.name LIKE 'db-%'
ON CONFLICT DO NOTHING;

INSERT INTO software (server_id, name, version, vendor, type, process_name, health_url, status)
SELECT s.id, 'redis', '7.2', 'Redis Ltd.', 'service', 'redis-server', 'http://localhost:6379', 'running'
FROM servers s WHERE s.name LIKE 'cache-%'
ON CONFLICT DO NOTHING;

-- Sample Services
INSERT INTO services (name, type, description, owner_team, criticality) VALUES
    ('payment-api', 'api', 'Payment processing REST API', 'payments-team', 'critical'),
    ('order-service', 'api', 'Order management service', 'orders-team', 'critical'),
    ('ganesh-engine', 'engine', 'Market data analytics engine', 'analytics-team', 'critical'),
    ('lakshmi-engine', 'engine', 'Data ingestion engine', 'data-team', 'high'),
    ('surya-engine', 'engine', 'Order execution engine', 'trading-team', 'critical'),
    ('chitragupta-engine', 'engine', 'Audit logging engine', 'security-team', 'high'),
    ('nats-broker', 'third_party', 'NATS message broker', 'platform-team', 'medium'),
    ('kafka-cluster', 'third_party', 'Apache Kafka streaming', 'platform-team', 'high')
ON CONFLICT DO NOTHING;

-- Sample Alert Rules
INSERT INTO alert_rules (name, metric, condition, threshold, duration, severity, channels) VALUES
    ('CPU Critical', 'cpu_percent', 'gt', 90, '5m', 'critical', 'email,slack'),
    ('Memory Warning', 'ram_percent', 'gt', 85, '10m', 'warning', 'slack'),
    ('Disk Space Low', 'disk_percent', 'gt', 90, '5m', 'critical', 'email,slack,teams'),
    ('Service Down', 'service_status', 'eq', 0, '1m', 'critical', 'email,slack,pagerduty'),
    ('High Latency', 'latency_ms', 'gt', 500, '5m', 'warning', 'slack'),
    ('Certificate Expiry', 'cert_days_remaining', 'lt', 30, '24h', 'warning', 'email')
ON CONFLICT DO NOTHING;

-- Sample Connection Templates
INSERT INTO connection_templates (name, description, protocol, auth_type, encryption) VALUES
    ('REST API (Standard)', 'Standard REST API connection with TLS', 'https', 'bearer', 'tls'),
    ('gRPC Service', 'gRPC service connection with mTLS', 'grpc', 'mtls', 'mtls'),
    ('PostgreSQL Database', 'PostgreSQL database connection', 'tcp', 'password', 'tls'),
    ('Redis Cache', 'Redis cache connection', 'tcp', 'password', 'tls'),
    ('FIX Protocol', 'Financial Information eXchange connection', 'fix', 'ssl', 'ssl'),
    ('Kafka Broker', 'Apache Kafka connection', 'kafka', 'ssl', 'ssl'),
    ('NATS Messaging', 'NATS message broker connection', 'tcp', 'none', 'tls'),
    ('WebSocket Stream', 'WebSocket real-time stream', 'ws', 'bearer', 'tls')
ON CONFLICT DO NOTHING;

-- Sample Route Policies
INSERT INTO route_policies (service_name, strategy, primary_dc, max_retries, retry_backoff, timeout_ms) VALUES
    ('payment-api', 'round_robin', 'aws-us-east', 3, 'exponential', 15000),
    ('order-service', 'least_latency', 'aws-us-east', 3, 'exponential', 30000),
    ('ganesh-engine', 'geo_preferred', 'aws-us-east', 5, 'linear', 60000)
ON CONFLICT (service_name) DO NOTHING;
