# Narad Administrator Guide

## Table of Contents

1. [System Requirements](#system-requirements)
2. [Installation and Initial Setup](#installation-and-initial-setup)
3. [User Management and RBAC](#user-management-and-rbac)
4. [Certificate Management](#certificate-management)
5. [Backup and Restore Procedures](#backup-and-restore-procedures)
6. [Monitoring Configuration](#monitoring-configuration)
7. [Alert Configuration](#alert-configuration)
8. [Performance Tuning](#performance-tuning)
9. [Security Hardening](#security-hardening)
10. [Troubleshooting](#troubleshooting)
11. [License Management](#license-management)
12. [Audit Log Management](#audit-log-management)

---

## System Requirements

### NCC Production Deployment

| Component | Minimum | Recommended (Up to 500 Agents) | Recommended (500–2000 Agents) | Recommended (2000–5000 Agents) |
|---|---|---|---|---|
| **vCPUs** | 4 | 8 | 16 | 32 |
| **RAM** | 8 GB | 16 GB | 32 GB | 64 GB |
| **Disk** | 50 GB SSD | 100 GB NVMe | 250 GB NVMe | 500 GB NVMe |
| **PostgreSQL** | 14+ | 15 (dedicated) | 15 (dedicated, 16 GB RAM) | 15 (dedicated, 32 GB RAM) |
| **Redis** | 6.2+ | 7.0 (dedicated) | 7.0 (dedicated, 4 GB RAM) | 7.0 (clustered, 8 GB RAM) |
| **Network** | 1 Gbps | 1 Gbps | 10 Gbps | 25 Gbps |

### HA NCC Deployment (3 Nodes)

| Node Role | vCPUs | RAM | Disk |
|---|---|---|---|
| **NCC App Node** (3x) | 8 | 16 GB | 100 GB NVMe |
| **PostgreSQL** (primary + standby) | 8 | 32 GB | 250 GB NVMe |
| **Redis** (3-node cluster) | 4 | 8 GB | 50 GB NVMe |
| **Load Balancer** (2x HAProxy/Nginx) | 2 | 4 GB | 20 GB |

### Supported Platforms

| Platform | Versions |
|---|---|
| **Ubuntu** | 20.04 LTS, 22.04 LTS, 24.04 LTS |
| **RHEL / Rocky / Alma** | 8.x, 9.x |
| **Debian** | 11 (Bullseye), 12 (Bookworm) |
| **Amazon Linux** | 2, 2023 |
| **Kubernetes** | 1.26+ (via Helm chart) |
| **Docker** | 24+ |

### Ports Reference

| Port | Protocol | Service | Direction |
|---|---|---|---|
| 443 | TCP | NCC Web UI + REST API | Inbound to NCC |
| 8443 | TCP | NCC Agent Gateway (gRPC) | Inbound to NCC |
| 5432 | TCP | PostgreSQL | Inbound to DB host (from NCC) |
| 6379 | TCP | Redis | Inbound to Redis host (from NCC) |
| 9090 | TCP | Prometheus Metrics (NCC) | Inbound to NCC (optional) |
| 9091 | TCP | Prometheus Metrics (Agent) | Inbound to Agent (optional) |

---

## Installation and Initial Setup

See the [Installation Guide](../12_Runbooks/InstallationGuide.md) for full
step-by-step installation procedures. This section covers the initial
administrative setup after installation.

### Post-Installation Setup Checklist

- [ ] **Change default admin password** — Log in and change immediately
- [ ] **Configure SMTP** — Required for password resets, alerts, notifications
- [ ] **Activate license** — `narad-ncc license activate --key "XXXX-XXXX-XXXX-XXXX"`
- [ ] **Configure authentication** — Set up LDAP/SAML if not using local auth
- [ ] **Create initial agent groups** — At minimum: `production`, `staging`, `development`
- [ ] **Define default agent tags** — Region, environment, criticality
- [ ] **Set up backup schedule** — Daily automated backups
- [ ] **Configure monitoring** — Prometheus integration, Grafana dashboards
- [ ] **Set up alert channels** — Email, Slack, PagerDuty

### Initial Configuration Template

```yaml
# /etc/narad/ncc.yaml — Production baseline
server:
  host: 0.0.0.0
  port: 443
  agent_port: 8443
  tls_cert: /etc/narad/certs/fullchain.pem
  tls_key: /etc/narad/certs/privkey.pem

database:
  driver: postgres
  host: db-primary.internal
  port: 5432
  name: narad_ncc
  user: narad
  password: "${DB_PASSWORD}"  # Use environment variable
  max_connections: 100
  max_idle_connections: 20
  connection_max_lifetime: 3600
  ssl_mode: require

redis:
  host: redis.internal
  port: 6379
  db: 0
  pool_size: 50
  min_idle_connections: 10

auth:
  jwt_secret: "${JWT_SECRET}"
  session_timeout: 3600
  refresh_token_timeout: 86400
  mfa_enabled: false
  lockout_policy:
    max_attempts: 5
    lockout_duration: 900
    reset_counter_after: 1800
  password_policy:
    min_length: 12
    require_uppercase: true
    require_lowercase: true
    require_number: true
    require_special: true
    max_age_days: 90
    prevent_reuse: 10

smtp:
  host: smtp.company.com
  port: 587
  username: alerts@company.com
  password: "${SMTP_PASSWORD}"
  use_tls: true
  from_address: narad-ncc@company.com

backup:
  schedule: "0 2 * * *"
  retention_days: 30
  destination: "s3://narad-backups/ncc/"
  encryption: true

agent_defaults:
  group: default
  auto_approve: false
  token_expiry: 86400
  max_agent_count: 1000

logging:
  level: info
  output: /var/log/narad/ncc.log
  format: json
  max_size_mb: 100
  max_backups: 10
  max_age_days: 30

rate_limiting:
  enabled: true
  api_requests_per_second: 1000
  login_attempts_per_minute: 10

performance:
  go_gc_percent: 100
  connection_offloading: false
  max_concurrent_connections: 5000
```

---

## User Management and RBAC

### Built-in Roles

| Role | Permissions |
|---|---|
| **superadmin** | All permissions. Only 1–2 users should have this role. |
| **admin** | User management, agent management, connection management, config management, view all, alert management. |
| **operator** | View all, manage connections, restart agents, acknowledge alerts. Cannot manage users or system config. |
| **readonly** | View all dashboards, agents, connections, alerts. No modifications. |
| **auditor** | View audit logs, view all configurations, view all resources. No modifications. |
| **connection_manager** | View all, create/edit/delete connections only. |
| **agent_manager** | View agents, register agents, configure agents. Cannot create connections. |

### Creating Custom Roles

```bash
narad-ncc role create \
  --name "devops_engineer" \
  --description "DevOps team — manage connections and view everything" \
  --permissions "agents:read,connections:*,alerts:acknowledge,logs:read,reports:generate"
```

### Permission Reference

| Permission | Scope |
|---|---|
| `agents:read` | View agent list and details |
| `agents:create` | Register new agents, generate tokens |
| `agents:manage` | Configure agents, restart, upgrade |
| `agents:delete` | Remove agents |
| `connections:read` | View connections |
| `connections:create` | Create new connections |
| `connections:manage` | Edit, enable/disable connections |
| `connections:delete` | Delete connections |
| `policies:read` | View access policies |
| `policies:manage` | Create, edit, delete policies |
| `users:read` | View user list |
| `users:manage` | Create, edit, disable users |
| `alerts:read` | View alerts |
| `alerts:acknowledge` | Acknowledge and resolve alerts |
| `alerts:manage` | Create, edit, delete alert rules |
| `logs:read` | View connection and audit logs |
| `reports:generate` | Generate and download reports |
| `system:config` | Modify NCC configuration |
| `system:license` | Manage license |
| `system:backup` | Manage backups |

### Managing Users

```bash
# Create user
narad-ncc user create \
  --username jsmith \
  --email jsmith@company.com \
  --display-name "Jane Smith" \
  --role operator \
  --temp-password "TempPass123!" \
  --require-password-change true

# Modify user
narad-ncc user update --username jsmith --role admin

# Disable user (revoke access)
narad-ncc user disable --username jsmith

# Enable user
narad-ncc user enable --username jsmith

# Reset password
narad-ncc user reset-password --username jsmith --temp-password "NewTemp456!"

# List users
narad-ncc user list --format table

# List inactive users (>90 days since last login)
narad-ncc user list --inactive-since 90d

# Delete user (caution — preserves audit trail)
narad-ncc user archive --username jsmith
```

### API Tokens

Users can create personal API tokens with scoped permissions:

```bash
# Create a token (as admin or user)
narad-ncc token create \
  --user jsmith \
  --name "CI/CD pipeline" \
  --permissions "connections:read,connections:create" \
  --expiry 90d

# List tokens for a user
narad-ncc token list --user jsmith

# Revoke a token
narad-ncc token revoke --id tok-abc123

# Revoke all tokens for a user
narad-ncc user tokens revoke --username jsmith
```

### Group-Based Access (Optional)

```bash
# Create a group
narad-ncc group create --name "platform-team" --description "Platform Engineering"

# Assign role to group
narad-ncc group role set --group platform-team --role operator

# Add users to group
narad-ncc group add-member --group platform-team --user jsmith
narad-ncc group add-member --group platform-team --user bjones

# Users inherit the group's role (in addition to individual role)
# Most permissive role wins
```

---

## Certificate Management

### Certificate Architecture

```
                      ┌─────────────────────┐
                      │    Narad Root CA    │ (auto-generated or provided)
                      └──────────┬──────────┘
                                 │
              ┌──────────────────┼──────────────────┐
              │                                     │
    ┌─────────▼─────────┐                 ┌─────────▼─────────┐
    │  NCC Certificate  │                 │  Agent Certificate │
    │ (TLS server cert) │                 │ (mTLS client cert) │
    │ CN=ncc.company... │                 │ CN=agent-uuid      │
    └───────────────────┘                 └───────────────────┘
```

### Using Custom Certificates

#### NCC Certificate

```bash
# Place your certificate files
sudo cp company-ncc.crt /etc/narad/certs/fullchain.pem
sudo cp company-ncc.key /etc/narad/certs/privkey.pem
sudo chmod 600 /etc/narad/certs/privkey.pem
sudo chown narad:narad /etc/narad/certs/*

# Update NCC config
sudo narad-ncc config set server.tls_cert /etc/narad/certs/fullchain.pem
sudo narad-ncc config set server.tls_key /etc/narad/certs/privkey.pem
sudo systemctl reload narad-ncc
```

#### Agent Certificate Authority

```bash
# If using a custom CA for agent certificates:
sudo narad-ncc config set agent.ca_cert /etc/narad/certs/agent-ca.pem
sudo narad-ncc config set agent.ca_key /etc/narad/certs/agent-ca-key.pem
sudo systemctl reload narad-ncc
```

### Certificate Auto-Rotation

```yaml
# In ncc.yaml
certificates:
  agent_cert_validity: 8760h       # 1 year
  agent_cert_renewal_buffer: 720h   # Renew 30 days before expiry
  auto_renew: true
  renewal_check_interval: 24h
```

Manual rotation:

```bash
# Rotate all agent certificates (in phases)
narad-ncc certificate rotate --phase 1 --percentage 25
# Wait 24 hours
narad-ncc certificate rotate --phase 2 --percentage 50
# Wait 24 hours
narad-ncc certificate rotate --phase 3 --percentage 100
```

### Certificate Revocation

```bash
# Revoke a specific agent's certificate
narad-ncc certificate revoke --agent prod-web-01

# The agent will be forced to re-register with a new certificate
# Revocation list is distributed to all agents via NCC
```

### Monitoring Certificate Expiry

```bash
# Check all certificate expiry dates
narad-ncc certificate list --format table
# | Type       | Subject              | Expires             | Days Left |
# |------------|----------------------|---------------------|-----------|
# | NCC Server | ncc.company.com      | 2026-03-15 00:00:00 | 241       |
# | Agent      | prod-web-01          | 2026-01-20 12:30:00 | 187       |
# | Agent      | prod-db-01           | 2026-01-22 08:15:00 | 189       |

# Set up alert for expiring certificates
narad-ncc alert create \
  --name "certificate-expiry-warning" \
  --metric certificate_expiry_days \
  --threshold "<30" \
  --severity warning \
  --channel slack-ops
```

---

## Backup and Restore Procedures

### Backup Types

| Type | What It Includes | Frequency |
|---|---|---|
| **Full** | Database, configs, certificates, Redis snapshot | Daily |
| **Incremental** | Database WAL segments only | Hourly |
| **Config-only** | NCC and agent configurations | On config change + daily |

### Automated Backup Configuration

```yaml
# In ncc.yaml
backup:
  enabled: true
  schedule: "0 2 * * *"            # 2 AM daily
  type: full
  destination:
    type: s3
    bucket: narad-backups
    prefix: ncc/production/
    region: us-east-1
    access_key: "${AWS_ACCESS_KEY}"
    secret_key: "${AWS_SECRET_KEY}"
  retention:
    daily: 7                       # Keep 7 daily backups
    weekly: 4                      # Keep 4 weekly backups
    monthly: 3                     # Keep 3 monthly backups
  encryption:
    enabled: true
    key: "${BACKUP_ENCRYPTION_KEY}"
  verification:
    enabled: true
    verify_after_backup: true
```

### Manual Backup

```bash
# Full backup
narad-ncc backup create --type full --label "pre-upgrade-3.6.0"

# List backups
narad-ncc backup list

# Verify a backup
narad-ncc backup verify --id backup-20250115-020000

# Download a backup
narad-ncc backup download --id backup-20250115-020000 --output /tmp/restore/
```

### Restore Procedure

```bash
# 1. Stop NCC
sudo systemctl stop narad-ncc

# 2. Restore database
PGPASSWORD="$DB_PASS" pg_restore \
  -h localhost -U narad -d narad_ncc \
  --clean --if-exists \
  --no-owner --no-privileges \
  /backups/ncc-backup-20250115.dump

# 3. Restore configuration
sudo tar -xzf /backups/ncc-config-20250115.tar.gz -C /

# 4. Restore Redis (if needed)
sudo systemctl stop redis-server
sudo cp /backups/redis-dump.rdb /var/lib/redis/dump.rdb
sudo systemctl start redis-server

# 5. Run any pending migrations
sudo narad-ncc migrate --direction up

# 6. Start NCC
sudo systemctl start narad-ncc

# 7. Verify
narad-ncc healthcheck
```

### Disaster Recovery (New Server)

```bash
# On a fresh server:
# 1. Install NCC (see Installation Guide)
# 2. Stop NCC
sudo systemctl stop narad-ncc

# 3. Download backup from S3
aws s3 cp s3://narad-backups/ncc/production/latest/full-backup.dump /tmp/

# 4. Restore as above
# 5. Update DNS to point to new NCC server
# 6. Start NCC
sudo systemctl start narad-ncc

# 7. Verify all agents reconnect
sleep 120
narad-ncc agent list --status online
```

---

## Monitoring Configuration

### Built-in Metrics

NCC exposes Prometheus metrics at `https://ncc.company.com/metrics`:

```
# NCC metrics
narad_ncc_agents_online{group,region}
narad_ncc_agents_total{group,region}
narad_ncc_connections_active
narad_ncc_connections_total
narad_ncc_connection_latency_seconds{quantile}
narad_ncc_tunnel_bytes_total{direction}
narad_ncc_api_requests_total{method,path,status}
narad_ncc_api_request_duration_seconds{quantile,method,path}
narad_ncc_db_connections_active
narad_ncc_db_queries_total
narad_ncc_redis_connections_active
narad_ncc_license_days_remaining

# Go runtime metrics
go_goroutines
go_memstats_alloc_bytes
go_memstats_gc_cpu_fraction
```

### Prometheus Configuration

```yaml
# prometheus.yml
scrape_configs:
  - job_name: narad-ncc
    scheme: https
    tls_config:
      insecure_skip_verify: false
      ca_file: /etc/prometheus/ca.pem
    basic_auth:
      username: prometheus
      password: "${PROMETHEUS_PASSWORD}"
    static_configs:
      - targets: ['ncc.company.com:443']
    metrics_path: /metrics

  - job_name: narad-agents
    scheme: https
    # Discover agents via NCC API
    http_sd_configs:
      - url: https://ncc.company.com/api/v1/prometheus/sd/agents
        basic_auth:
          username: prometheus
          password: "${PROMETHEUS_PASSWORD}"
        refresh_interval: 60s
```

### Grafana Dashboards

Pre-built dashboards are available at `https://grafana.com/grafana/dashboards/`:

| Dashboard ID | Description |
|---|---|
| 19001 | Narad — NCC Overview |
| 19002 | Narad — Agent Health |
| 19003 | Narad — Connection Performance |
| 19004 | Narad — Database & Redis |

Import a dashboard:

```bash
# Via Grafana API
curl -X POST https://grafana.company.com/api/dashboards/db \
  -H "Authorization: Bearer $GRAFANA_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"dashboard": {...}, "overwrite": true}'
```

### Health Check Endpoint

```
GET /api/v1/health

Response:
{
  "status": "healthy",          // "healthy" | "degraded" | "unhealthy"
  "version": "3.6.0",
  "uptime": "15d 4h 23m",
  "checks": {
    "database": {"status": "ok", "latency_ms": 2},
    "redis": {"status": "ok", "latency_ms": 1},
    "disk": {"status": "ok", "free_percent": 65},
    "memory": {"status": "ok", "used_percent": 42},
    "agents": {"status": "ok", "online": 247, "total": 250}
  }
}
```

---

## Alert Configuration

### Alert Rule Types

| Type | Description | Example Threshold |
|---|---|---|
| **agent.offline** | Agent has not checked in | Missing > 2 minutes |
| **agent.version_mismatch** | Agent version differs from expected | Any mismatch |
| **connection.dropped** | Connection unexpectedly terminated | Any drop |
| **connection.latency** | Tunnel latency exceeds threshold | p95 > 200ms for 5 minutes |
| **connection.throughput** | Throughput drops below threshold | < 1 Mbps for 10 minutes |
| **system.cpu** | NCC CPU usage too high | > 85% for 10 minutes |
| **system.memory** | NCC memory usage too high | > 90% for 5 minutes |
| **system.disk** | Disk space low | < 20% free |
| **system.certificate_expiry** | Certificate expiring soon | < 30 days |
| **system.license_expiry** | License expiring soon | < 60 days |
| **system.backup_failure** | Backup job failed | Any failure |
| **system.db_connection** | Database connection issues | Errors > 0 for 1 minute |
| **security.failed_login** | Excessive failed login attempts | > 10 in 5 minutes |
| **security.unauthorized_access** | Unauthorized access attempt | Any attempt |

### Creating Alerts

```bash
# Via CLI
narad-ncc alert create \
  --name "Production Agent Offline" \
  --description "Alert when any production agent goes offline" \
  --type agent.offline \
  --filter "group:production" \
  --duration 2m \
  --severity critical \
  --channels "pagerduty-ops,slack-alerts"

# Via API
curl -X POST https://ncc.company.com/api/v1/alerts \
  -H "Authorization: Bearer $API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Connection Latency",
    "type": "connection.latency",
    "filter": "tags.criticality:high",
    "threshold": "p95 > 200ms",
    "duration": "5m",
    "severity": "warning",
    "channels": ["slack-ops"]
  }'
```

### Alert Channel Configuration

```yaml
# In ncc.yaml
alert_channels:
  - name: slack-ops
    type: slack
    config:
      webhook_url: "${SLACK_WEBHOOK_URL}"
      channel: "#ops-alerts"

  - name: pagerduty-ops
    type: pagerduty
    config:
      routing_key: "${PD_ROUTING_KEY}"
      severity_mapping:
        critical: critical
        warning: warning
        info: info

  - name: email-ops
    type: email
    config:
      recipients:
        - ops-team@company.com
        - oncall@company.com

  - name: opsgenie-ops
    type: opsgenie
    config:
      api_key: "${OPSGENIE_API_KEY}"
```

### Alert Suppression (Maintenance Windows)

```bash
# Suppress alerts during maintenance
narad-ncc alert suppress \
  --filter "*" \
  --duration 2h \
  --reason "NCC upgrade to v3.6.0"

# Suppress alerts for specific agents
narad-ncc alert suppress \
  --filter "agent:prod-web-01,agent:prod-web-02" \
  --duration 1h \
  --reason "Server maintenance"
```

---

## Performance Tuning

### NCC Tuning

```yaml
# /etc/narad/ncc.yaml — Performance section
performance:
  # Go garbage collection: 100 = default, higher = less frequent GC, more memory
  go_gc_percent: 100

  # Maximum concurrent tunnel orchestrations
  max_concurrent_connections: 5000

  # How many agents can register simultaneously
  max_concurrent_agent_registrations: 50

  # Connection offloading (for high-bandwidth tunnels >1 Gbps)
  connection_offloading: false

  # gRPC settings
  grpc:
    max_concurrent_streams: 1000
    max_recv_msg_size: 16777216    # 16 MB
    max_send_msg_size: 16777216    # 16 MB
    keepalive_time: 60s
    keepalive_timeout: 20s

database:
  max_connections: 100
  max_idle_connections: 20
  connection_max_lifetime: 3600
  # If using PgBouncer, configure transaction pooling

redis:
  pool_size: 50
  min_idle_connections: 10
  max_retries: 5
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s
```

### Database Tuning

```ini
# postgresql.conf — Recommended settings for NCC
shared_buffers = '4GB'
effective_cache_size = '12GB'
maintenance_work_mem = '1GB'
work_mem = '64MB'
max_connections = 200
random_page_cost = 1.1          # For SSD
effective_io_concurrency = 200  # For SSD
wal_level = replica
max_wal_senders = 5
wal_keep_size = '1GB'
checkpoint_timeout = '15min'
```

### Kernel Tuning

```bash
# /etc/sysctl.d/99-narad.conf
net.core.somaxconn = 65535
net.core.netdev_max_backlog = 5000
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.ipv4.tcp_rmem = 4096 87380 134217728
net.ipv4.tcp_wmem = 4096 65536 134217728
net.ipv4.tcp_congestion_control = bbr
net.ipv4.tcp_fastopen = 3
net.ipv4.tcp_tw_reuse = 1
net.ipv4.tcp_fin_timeout = 15
net.ipv4.tcp_keepalive_time = 300
net.ipv4.tcp_keepalive_intvl = 60
net.ipv4.tcp_keepalive_probes = 5
net.ipv4.ip_local_port_range = 1024 65535

# Apply
sudo sysctl --system
```

### Agent Tuning

```yaml
# /etc/narad/agent.yaml — Performance section for high-throughput agents
tunnels:
  buffer_size: 131072           # 128 KB (up from 64 KB default)
  max_concurrent: 100           # Up from 50
  read_buffer_size: 65536       # TCP read buffer per connection
  write_buffer_size: 65536
  tcp_nodelay: true             # Disable Nagle's algorithm for low-latency
  compression: auto             # Auto-detect if compression helps
  compression_level: 3          # 1=fastest, 9=best compression

ncc:
  reconnect_interval: 5s
  reconnect_jitter: 0.5         # +/- 50% jitter to prevent thundering herd
```

### Benchmarking

```bash
# Run a performance benchmark
narad-ncc benchmark \
  --type connection-throughput \
  --source-agent perf-client-01 \
  --target-agent perf-server-01 \
  --duration 60s \
  --parallel 10

# Sample output:
# Connections: 10 parallel
# Duration: 60 seconds
# Total transferred: 45.2 GB
# Throughput per connection:
#   Min: 580 Mbps, Max: 890 Mbps, Avg: 753 Mbps
# Latency:
#   P50: 2.1ms, P95: 4.3ms, P99: 8.7ms
```

---

## Security Hardening

### Network Security

```bash
# Firewall — only expose necessary ports
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow 443/tcp
sudo ufw allow 8443/tcp
sudo ufw --force enable

# For HA deployments, also allow cluster communication
sudo ufw allow from 10.0.1.0/24 to any port 7946    # Gossip
sudo ufw allow from 10.0.1.0/24 to any port 8301    # RPC
```

### TLS Configuration

```yaml
# Enforce strong TLS settings
server:
  tls_min_version: "1.2"
  tls_max_version: "1.3"
  tls_cipher_suites:
    - TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384
    - TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256
  # Disable weak ciphers explicitly
  tls_prefer_server_cipher_suites: true
```

### Authentication Hardening

```yaml
auth:
  # Password policy
  password_policy:
    min_length: 12
    require_uppercase: true
    require_lowercase: true
    require_number: true
    require_special: true
    max_age_days: 90
    prevent_reuse: 10

  # Lockout policy
  lockout_policy:
    max_attempts: 5
    lockout_duration: 900
    reset_counter_after: 1800

  # Session security
  session_timeout: 3600
  refresh_token_timeout: 86400
  enforce_mfa: false             # Set to true to require MFA for all users

  # JWT security
  jwt_algorithm: "RS256"         # Use asymmetric signing
  jwt_private_key: /etc/narad/certs/jwt-private.pem
  jwt_public_key: /etc/narad/certs/jwt-public.pem
```

### Data Security

```yaml
# Encryption at rest for sensitive data
encryption:
  database_encryption_key: "${DB_ENCRYPTION_KEY}"
  encrypt_sensitive_fields: true  # Encrypts tokens, secrets in database

# Audit logging
audit:
  enabled: true
  log_body: false                # Don't log request bodies (may contain PII)
  retention_days: 365
  export_to_siem: true
  siem_endpoint: "https://splunk.company.com:8088"
  siem_token: "${SIEM_HEC_TOKEN}"
```

### File Permissions

```bash
# Secure configuration files
sudo chown root:narad /etc/narad/ncc.yaml /etc/narad/agent.yaml
sudo chmod 640 /etc/narad/ncc.yaml /etc/narad/agent.yaml

# Secure certificate private keys
sudo chown narad:narad /etc/narad/certs/privkey.pem
sudo chmod 600 /etc/narad/certs/privkey.pem

# Restrict log directory
sudo chown narad:narad /var/log/narad
sudo chmod 750 /var/log/narad
```

### SELinux / AppArmor

```bash
# SELinux (RHEL/Rocky)
sudo semanage fcontext -a -t httpd_sys_content_t "/etc/narad(/.*)?"
sudo restorecon -Rv /etc/narad
sudo setsebool -P httpd_can_network_connect 1

# AppArmor (Ubuntu)
sudo aa-enforce /etc/apparmor.d/usr.bin.narad-ncc
```

### Regular Security Tasks

| Task | Frequency |
|---|---|
| Review user access | Quarterly |
| Rotate API tokens | Every 90 days |
| Review audit logs for anomalies | Weekly |
| Update SSL/TLS certificates | Before expiry |
| Apply OS security patches | Monthly |
| Vulnerability scan NCC | Monthly |
| Review and update firewall rules | Quarterly |
| Penetration test | Annually |

---

## Troubleshooting

Common administrative issues and their resolutions:

### NCC Won't Start

```bash
# Check status
sudo systemctl status narad-ncc

# Check logs
sudo journalctl -u narad-ncc --since "5 min ago" --no-pager

# Validate config
sudo narad-ncc config validate

# Check port availability
sudo ss -tlnp | grep -E "443|8443"

# Check database connectivity
narad-ncc db ping

# Run with debug logging
sudo narad-ncc serve --config /etc/narad/ncc.yaml --log-level debug
```

### Database Migration Issues

```bash
# Check migration status
narad-ncc migrate --status

# If a migration failed partway, check what tables were created
PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d narad_ncc \
  -c "SELECT * FROM ncc.schema_migrations;"

# Force mark a migration as applied (use with caution!)
narad-ncc migrate --force --version 15

# Manually roll back a partially applied migration
narad-ncc migrate --direction down --version 14 --force
```

### High Memory Usage

```bash
# Check what's using memory
narad-ncc debug pprof heap --output /tmp/heap.pb.gz

# Check connection counts
narad-ncc connection list --status active --count

# Check active agent sessions
narad-ncc agent list --status online --count

# Reduce connection pool sizes temporarily
sudo narad-ncc config set database.max_connections 50
sudo narad-ncc config set redis.pool_size 10
sudo systemctl reload narad-ncc
```

For more issues, see the full [Troubleshooting Guide](../12_Runbooks/Troubleshooting.md).

---

## License Management

### License Types

| Edition | Max Agents | Features |
|---|---|---|
| **Community** | 10 | All features, no support SLA |
| **Standard** | Up to 250 | Core features, email support |
| **Premium** | Up to 1,000 | HA, SSO, advanced monitoring, priority support |
| **Enterprise** | Unlimited | All features, dedicated support, custom integrations |

### Activating a License

```bash
# Online activation
narad-ncc license activate --key "XXXX-XXXX-XXXX-XXXX"

# Offline activation (air-gapped environments)
narad-ncc license generate-request --output /tmp/license-request.json
# Send license-request.json to Narad support
# Receive license-response.json
narad-ncc license activate-offline --response /tmp/license-response.json
```

### Checking License Status

```bash
narad-ncc license status

# Sample output:
# License Key:      XXXX-XXXX-XXXX-XXXX
# Edition:          Enterprise
# Status:           Active
# Expiry Date:      2026-12-31
# Days Remaining:   538
# Agent Limit:      5000
# Agents Used:      247
# Features:
#   - HA:                Enabled
#   - SSO:               Enabled
#   - Custom Roles:      Enabled
#   - Audit Log Export:  Enabled
```

### License Expiry Handling

```bash
# 60 days before expiry — warning alert fires
# 30 days before expiry — critical alert fires
# On expiry — 30-day grace period begins
#   Days 1-15: Full functionality, banners displayed
#   Days 16-30: No new connections, existing tunnels work
#   After day 30: All operations suspended

# Renew license
narad-ncc license renew --key "YYYY-YYYY-YYYY-YYYY"
```

### Upgrading License Tiers

```bash
# Upgrade from Standard to Premium
narad-ncc license upgrade --key "NEW-PREMIUM-KEY"
# Features are unlocked immediately
# No disruption to existing connections
```

---

## Audit Log Management

### What Is Logged

| Event Category | Events Logged |
|---|---|
| **Authentication** | Login, logout, failed login, password change, MFA setup, token creation |
| **User Management** | User create/update/disable/delete, role changes, permission changes |
| **Agent Management** | Agent register/deregister, token generation, config changes, group/tag changes |
| **Connection Management** | Connection create/update/delete, tunnel establish/close, connection test |
| **Policy Management** | Policy create/update/delete, policy assignment |
| **System Configuration** | Config changes, maintenance mode, backup operations, license changes |
| **Alert Management** | Alert create/update/delete, alert acknowledge/resolve |

### Audit Log Format

```json
{
  "id": "audit-abc123",
  "timestamp": "2025-01-15T10:30:00Z",
  "actor": {
    "type": "user",
    "id": "user-jkl012",
    "username": "jsmith",
    "ip": "10.0.1.50"
  },
  "action": "connection.create",
  "resource": {
    "type": "connection",
    "id": "conn-ghi789",
    "name": "bastion-to-db"
  },
  "details": {
    "source_agent": "bastion-01",
    "target_agent": "db-01",
    "target_port": 5432,
    "protocol": "tcp"
  },
  "status": "success",
  "user_agent": "Mozilla/5.0 ...",
  "session_id": "sess-mno345"
}
```

### Querying Audit Logs

```bash
# Last 100 events
narad-ncc audit log --limit 100

# Events in a time range
narad-ncc audit log --since "2025-01-15 00:00:00" --until "2025-01-15 23:59:59"

# Events by user
narad-ncc audit log --user jsmith

# Events by action type
narad-ncc audit log --action "connection.create"

# Events by resource
narad-ncc audit log --resource-type agent --resource-id agent-abc123

# Failed events only
narad-ncc audit log --status failure

# Export to file
narad-ncc audit log --since "2025-01-01" --format csv --output audit-january.csv
```

### Audit Log Retention

```yaml
# In ncc.yaml
audit:
  retention_days: 365
  auto_purge: true
  purge_schedule: "0 3 * * 0"  # Weekly on Sunday at 3 AM
  archive_before_purge: true
  archive_destination: "s3://narad-audit-archive/"
```

### Manual Archive and Purge

```bash
# Archive audit logs older than 90 days to S3
narad-ncc audit archive --older-than 90d --destination s3://narad-audit-archive/

# Purge audit logs older than 365 days (after archiving)
narad-ncc audit purge --older-than 365d --confirm
```

### SIEM Integration

```yaml
# Stream audit events to SIEM in real-time
audit:
  siem_export:
    enabled: true
    endpoint: "https://splunk.company.com:8088/services/collector"
    token: "${SIEM_HEC_TOKEN}"
    source_type: "narad:audit"
    batch_size: 100
    flush_interval: 5s
```

---

## Related Documentation

- [Installation Guide](../12_Runbooks/InstallationGuide.md)
- [Upgrade Guide](../12_Runbooks/UpgradeGuide.md)
- [Troubleshooting](../12_Runbooks/Troubleshooting.md)
- [SOP](../12_Runbooks/SOP.md)
- [User Guide](../18_UserGuide/UserGuide.md)
