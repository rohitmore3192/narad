# Narad Quick Reference Card

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026

---

## Table of Contents

1. [Common URLs and Endpoints](#1-common-urls-and-endpoints)
2. [Common CLI Commands](#2-common-cli-commands)
3. [Common API Calls](#3-common-api-calls)
4. [Status Codes Reference](#4-status-codes-reference)
5. [Configuration File Quick Reference](#5-configuration-file-quick-reference)
6. [Environment Variables Quick Reference](#6-environment-variables-quick-reference)
7. [Port Numbers Reference](#7-port-numbers-reference)
8. [Log File Locations](#8-log-file-locations)
9. [Important Paths](#9-important-paths)

---

## 1. Common URLs and Endpoints

### 1.1 Public Endpoints

| Endpoint | URL | Protocol | Auth Method |
|----------|-----|----------|-------------|
| NCC Dashboard | https://ncc.narad.io | HTTPS | OIDC/OAuth2 |
| SSOC Portal | https://ssoc.narad.io | HTTPS | OIDC/OAuth2 |
| Public API | https://api.narad.io/v1 | HTTPS | JWT / API Key |
| Admin API | https://admin.narad.io/v1 | HTTPS + mTLS | Client Certificate + JWT |
| Webhook Receiver | https://webhooks.narad.io | HTTPS | API Key + HMAC |
| Documentation | https://docs.narad.io | HTTPS | None (public) |
| Status Page | https://status.narad.io | HTTPS | None (public) |
| Grafana (Public) | https://monitoring.narad.io | HTTPS | OIDC |

### 1.2 Internal Endpoints (Cluster Network)

| Endpoint | URL | Protocol | Auth Method |
|----------|-----|----------|-------------|
| NCC gRPC | ncc-primary.narad.svc:9090 | gRPC + mTLS | SPIRE SVID |
| SSOC gRPC | ssoc-primary.narad.svc:9090 | gRPC + mTLS | SPIRE SVID |
| Service Registry | registry.narad.svc:8500 | gRPC + mTLS | SPIRE SVID |
| Tunnel Gateway | tunnel-gw.narad.svc:9091 | gRPC + mTLS | Agent SVID |
| SPIRE Server | spire-server.narad.svc:8081 | gRPC + mTLS | SPIRE Agent SVID |
| Vault | vault.narad.svc:8200 | HTTPS + mTLS | Vault Token / K8s Auth |
| PostgreSQL (Primary) | postgres-primary.narad.svc:5432 | TCP + mTLS | Dynamic DB Credentials |
| Redis (Primary) | redis-primary.narad.svc:6379 | TCP + TLS | Password (from Vault) |
| Kafka Bootstrap | kafka.narad.svc:9092 | TCP + mTLS | SPIRE SVID |
| Prometheus | prometheus.narad.svc:9090 | HTTPS | mTLS |
| Alertmanager | alertmanager.narad.svc:9093 | HTTPS | mTLS |
| Loki | loki.narad.svc:3100 | HTTPS | mTLS |
| Tempo (Traces) | tempo.narad.svc:4317 | gRPC + mTLS | SPIRE SVID |

### 1.3 Algo IQ Endpoints

| Endpoint | URL | Description |
|----------|-----|-------------|
| TalkDelta API | https://api.talkdelta.io/v1 | TalkDelta strategy engine |
| Ganesh API | https://api.ganesh.io/v1 | Ganesh risk management |
| Surya API | https://api.surya.io/v1 | Surya analytics engine |
| Market Data Feed | mktdata.narad.svc:9095 | Internal market data stream |
| Order Management | oms.narad.svc:9096 | Order routing service |

### 1.4 Health Check Endpoints

| Service | Health Endpoint | Readiness Endpoint |
|---------|----------------|-------------------|
| NCC | /health | /ready |
| SSOC | /health | /ready |
| API Gateway | /healthz | /readyz |
| Agent (Local) | http://localhost:9099/health | http://localhost:9099/ready |

---

## 2. Common CLI Commands

### 2.1 narad CLI - General

| Command | Purpose |
|---------|---------|
| `narad login` | Authenticate to NCC (opens browser for OIDC) |
| `narad login --method apikey` | Authenticate with API key |
| `narad logout` | Clear local credentials |
| `narad status` | Show connection status and version info |
| `narad version` | Show CLI and server version |
| `narad whoami` | Show current user identity and roles |
| `narad help` | Show help for any command |
| `narad config init` | Initialize local configuration |
| `narad config show` | Show current configuration |
| `narad config set <key> <value>` | Set configuration value |
| `narad context list` | List saved contexts (environments) |
| `narad context switch <name>` | Switch active context |

### 2.2 Agent Management

| Command | Purpose |
|---------|---------|
| `narad agent list` | List all registered agents |
| `narad agent get <id>` | Get agent details |
| `narad agent register --bootstrap-token <token>` | Register new agent |
| `narad agent deregister <id>` | Remove agent registration |
| `narad agent restart <id>` | Restart an agent remotely |
| `narad agent upgrade <id> --version <ver>` | Upgrade agent binary |
| `narad agent logs <id> --tail 100` | Stream agent logs |
| `narad agent health <id>` | Check agent health status |
| `narad agent label add <id> <key>=<value>` | Add label to agent |
| `narad agent label remove <id> <key>` | Remove label from agent |
| `narad agent token generate --agent-id <id>` | Generate bootstrap token |
| `narad agent token revoke <token-id>` | Revoke bootstrap token |

### 2.3 Tunnel Management

| Command | Purpose |
|---------|---------|
| `narad tunnel list` | List all tunnels |
| `narad tunnel get <id>` | Get tunnel details |
| `narad tunnel create --agent <id> --name <name>` | Create new tunnel |
| `narad tunnel delete <id>` | Delete a tunnel |
| `narad tunnel reconnect <id>` | Force tunnel reconnection |
| `narad tunnel metrics <id>` | View tunnel performance metrics |
| `narad tunnel route add <tunnel-id> --dest <cidr>` | Add route to tunnel |
| `narad tunnel route remove <tunnel-id> --dest <cidr>` | Remove route from tunnel |
| `narad tunnel config show <id>` | Show tunnel configuration |
| `narad tunnel config set <id> <key> <value>` | Update tunnel configuration |
| `narad tunnel health <id>` | Check tunnel health |

### 2.4 Service Management

| Command | Purpose |
|---------|---------|
| `narad service list` | List all registered services |
| `narad service get <id>` | Get service details |
| `narad service register --name <name> --port <port>` | Register a service |
| `narad service deregister <id>` | Deregister a service |
| `narad service deploy <id> --version <ver>` | Deploy service version |
| `narad service rollback <id> --version <ver>` | Rollback service version |
| `narad service scale <id> --replicas <n>` | Scale service replicas |
| `narad service metrics <id>` | View service metrics |
| `narad service logs <id> --tail 100` | Stream service logs |
| `narad service health <id>` | Check service health |
| `narad service endpoint add <id> --url <url>` | Add service endpoint |
| `narad service traffic split <id> --rules <json>` | Configure traffic splitting |

### 2.5 Connection Management

| Command | Purpose |
|---------|---------|
| `narad conn list` | List active connections |
| `narad conn get <id>` | Get connection details |
| `narad conn close <id>` | Close an active connection |
| `narad conn metrics <id>` | View connection metrics |

### 2.6 Certificate Management

| Command | Purpose |
|---------|---------|
| `narad cert list` | List all certificates |
| `narad cert get <serial>` | Get certificate details |
| `narad cert issue --type client --cn <name>` | Issue client certificate |
| `narad cert revoke <serial>` | Revoke a certificate |
| `narad cert renew <serial>` | Renew a certificate |
| `narad cert verify <file>` | Verify certificate validity |
| `narad cert rotate --type agent --all` | Rotate all agent certificates |
| `narad cert rotate --type server --server <id>` | Rotate server certificate |

### 2.7 User/RBAC Management

| Command | Purpose |
|---------|---------|
| `narad user list` | List all users |
| `narad user get <id>` | Get user details |
| `narad user invite --email <email> --role <role>` | Invite new user |
| `narad user deactivate <id>` | Deactivate a user |
| `narad user role add <user-id> <role>` | Assign role to user |
| `narad user role remove <user-id> <role>` | Remove role from user |
| `narad role list` | List all roles |
| `narad role get <name>` | Get role details |
| `narad role create --name <name> --perms <list>` | Create custom role |

### 2.8 Audit & Security

| Command | Purpose |
|---------|---------|
| `narad audit search --user <id> --from <ts> --to <ts>` | Search audit logs |
| `narad audit export --from <ts> --to <ts>` | Export audit logs |
| `narad security status` | Show security posture |
| `narad security scan` | Run security scan |
| `narad security policy list` | List security policies |
| `narad security event list --severity high` | List security events |
| `narad secret list` | List secrets (metadata only) |
| `narad secret create --name <name> --value <value>` | Create a secret |
| `narad secret rotate <name>` | Rotate a secret |
| `narad secret delete <name>` | Delete a secret |

### 2.9 Algo IQ Commands

| Command | Purpose |
|---------|---------|
| `narad algo strategy list` | List trading strategies |
| `narad algo strategy deploy <id>` | Deploy a strategy |
| `narad algo strategy stop <id>` | Stop a running strategy |
| `narad algo strategy backtest <id>` | Run backtest |
| `narad algo order list` | List orders |
| `narad algo order place --strategy <id> --symbol <sym> --qty <n>` | Place order |
| `narad algo order cancel <id>` | Cancel order |
| `narad algo position list` | List positions |
| `narad algo risk view` | View risk parameters |
| `narad algo risk set --param <key> --value <val>` | Set risk parameter |

### 2.10 Quick Shortcuts

| Shortcut | Equivalent To |
|----------|--------------|
| `narad a` | `narad agent` |
| `narad t` | `narad tunnel` |
| `narad s` | `narad service` |
| `narad c` | `narad conn` |
| `narad ctx` | `narad context` |
| `narad k` | `narad cert` (cert = K in some naming) |
| `narad ls` | `narad list` (in relevant context) |

---

## 3. Common API Calls

### 3.1 Authentication

| API Call | Method | Endpoint | Description |
|----------|--------|----------|-------------|
| Login (OIDC) | GET | `/api/v1/auth/login` | Initiate OIDC flow |
| Login (API Key) | POST | `/api/v1/auth/apikey-login` | Authenticate with API key |
| Refresh Token | POST | `/api/v1/auth/refresh` | Refresh JWT token |
| Logout | POST | `/api/v1/auth/logout` | Invalidate session |
| MFA Verify | POST | `/api/v1/auth/mfa/verify` | Verify MFA code |

### 3.2 Agents

| API Call | Method | Endpoint | Description |
|----------|--------|----------|-------------|
| List Agents | GET | `/api/v1/agents` | List all agents |
| Get Agent | GET | `/api/v1/agents/{id}` | Get agent details |
| Register Agent | POST | `/api/v1/agents` | Register new agent |
| Update Agent | PUT | `/api/v1/agents/{id}` | Update agent config |
| Deregister Agent | DELETE | `/api/v1/agents/{id}` | Remove agent |
| Agent Health | GET | `/api/v1/agents/{id}/health` | Get agent health |
| Agent Logs | GET | `/api/v1/agents/{id}/logs` | Stream agent logs |
| Agent Metrics | GET | `/api/v1/agents/{id}/metrics` | Get agent metrics |
| Bootstrap Token | POST | `/api/v1/agents/bootstrap-token` | Generate bootstrap token |
| Revoke Token | DELETE | `/api/v1/agents/bootstrap-token/{tid}` | Revoke token |

### 3.3 Tunnels

| API Call | Method | Endpoint | Description |
|----------|--------|----------|-------------|
| List Tunnels | GET | `/api/v1/tunnels` | List all tunnels |
| Get Tunnel | GET | `/api/v1/tunnels/{id}` | Get tunnel details |
| Create Tunnel | POST | `/api/v1/tunnels` | Create new tunnel |
| Update Tunnel | PUT | `/api/v1/tunnels/{id}` | Update tunnel config |
| Delete Tunnel | DELETE | `/api/v1/tunnels/{id}` | Delete tunnel |
| Tunnel Health | GET | `/api/v1/tunnels/{id}/health` | Get tunnel health |
| Tunnel Metrics | GET | `/api/v1/tunnels/{id}/metrics` | Get tunnel metrics |
| Tunnel Routes | GET `/api/v1/tunnels/{id}/routes` | List tunnel routes |
| Add Route | POST | `/api/v1/tunnels/{id}/routes` | Add route to tunnel |
| Remove Route | DELETE | `/api/v1/tunnels/{id}/routes/{rid}` | Remove route |

### 3.4 Services

| API Call | Method | Endpoint | Description |
|----------|--------|----------|-------------|
| List Services | GET | `/api/v1/services` | List all services |
| Get Service | GET | `/api/v1/services/{id}` | Get service details |
| Register Service | POST | `/api/v1/services` | Register service |
| Update Service | PUT | `/api/v1/services/{id}` | Update service |
| Deregister | DELETE | `/api/v1/services/{id}` | Remove service |
| Service Health | GET | `/api/v1/services/{id}/health` | Health check |
| Service Metrics | GET | `/api/v1/services/{id}/metrics` | Get metrics |
| Service Endpoints | GET | `/api/v1/services/{id}/endpoints` | List endpoints |

### 3.5 cURL Examples

```bash
# Login with API key
curl -X POST https://api.narad.io/v1/auth/apikey-login \
  -H "Content-Type: application/json" \
  -d '{"api_key": "nar_k_abc123..."}'

# List agents (with JWT)
curl -X GET https://api.narad.io/v1/agents \
  -H "Authorization: Bearer eyJhbGciOiJFUzI1NiIs..."

# Register agent (with API key)
curl -X POST https://api.narad.io/v1/agents \
  -H "X-API-Key: nar_k_abc123..." \
  -H "Content-Type: application/json" \
  -d '{"agent_id": "ag-prod-001", "labels": {"env": "prod"}}'

# Create tunnel
curl -X POST https://api.narad.io/v1/tunnels \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "prod-tunnel-1", "agent_id": "ag-prod-001", "protocol": "tcp"}'

# Get tunnel metrics
curl -X GET https://api.narad.io/v1/tunnels/tun-abc123/metrics \
  -H "Authorization: Bearer $TOKEN"

# Search audit logs
curl -X GET "https://api.narad.io/v1/audit/search?from=2026-07-01T00:00:00Z&to=2026-07-17T00:00:00Z&severity=high" \
  -H "Authorization: Bearer $TOKEN"

# Health check (no auth)
curl -X GET https://api.narad.io/v1/health
```

---

## 4. Status Codes Reference

### 4.1 HTTP Status Codes

| Code | Meaning | Typical Scenario |
|------|---------|-----------------|
| 200 | OK | Successful GET, PUT, PATCH |
| 201 | Created | Successful POST (resource created) |
| 202 | Accepted | Async operation started |
| 204 | No Content | Successful DELETE |
| 400 | Bad Request | Invalid input, validation error |
| 401 | Unauthorized | Missing or invalid credentials |
| 403 | Forbidden | Valid credentials but insufficient permissions |
| 404 | Not Found | Resource does not exist |
| 409 | Conflict | Resource already exists or version conflict |
| 422 | Unprocessable Entity | Valid JSON but semantic error |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Unexpected server error |
| 502 | Bad Gateway | Upstream service unavailable |
| 503 | Service Unavailable | Maintenance mode or overload |
| 504 | Gateway Timeout | Upstream service timeout |

### 4.2 gRPC Status Codes

| Code | Meaning | Typical Scenario |
|------|---------|-----------------|
| OK (0) | Success | Operation completed |
| CANCELLED (1) | Cancelled | Client cancelled request |
| UNKNOWN (2) | Unknown | Generic error |
| INVALID_ARGUMENT (3) | Invalid Argument | Bad input parameters |
| DEADLINE_EXCEEDED (4) | Deadline Exceeded | Operation timed out |
| NOT_FOUND (5) | Not Found | Resource not found |
| ALREADY_EXISTS (6) | Already Exists | Duplicate resource |
| PERMISSION_DENIED (7) | Permission Denied | Insufficient permissions |
| RESOURCE_EXHAUSTED (8) | Resource Exhausted | Rate limit or quota exceeded |
| FAILED_PRECONDITION (9) | Failed Precondition | System state prevents operation |
| ABORTED (10) | Aborted | Concurrency conflict |
| OUT_OF_RANGE (11) | Out of Range | Value out of valid range |
| UNIMPLEMENTED (12) | Unimplemented | Method not implemented |
| INTERNAL (13) | Internal | Internal server error |
| UNAVAILABLE (14) | Unavailable | Service unavailable |
| DATA_LOSS (15) | Data Loss | Unrecoverable data loss |
| UNAUTHENTICATED (16) | Unauthenticated | Missing or invalid credentials |

### 4.3 Narad-Specific Error Codes

| Error Code | Message | Description |
|-----------|---------|-------------|
| `ERR_AGENT_NOT_FOUND` | Agent not found | Agent ID does not exist |
| `ERR_AGENT_OFFLINE` | Agent is offline | Agent not connected to NCC |
| `ERR_AGENT_ALREADY_REGISTERED` | Agent already registered | Duplicate agent registration |
| `ERR_AGENT_HEARTBEAT_TIMEOUT` | Agent heartbeat timeout | Agent missed heartbeats |
| `ERR_TUNNEL_CREATE_FAILED` | Tunnel creation failed | Unable to establish tunnel |
| `ERR_TUNNEL_EXPIRED` | Tunnel expired | Tunnel TTL reached |
| `ERR_TUNNEL_BANDWIDTH_EXCEEDED` | Bandwidth limit exceeded | Tunnel throughput cap hit |
| `ERR_CERT_EXPIRED` | Certificate expired | mTLS certificate is expired |
| `ERR_CERT_REVOKED` | Certificate revoked | Certificate is on CRL |
| `ERR_CERT_INVALID` | Invalid certificate | Certificate validation failed |
| `ERR_AUTH_TOKEN_EXPIRED` | Token expired | JWT/API key has expired |
| `ERR_AUTH_TOKEN_INVALID` | Invalid token | Token signature or claims invalid |
| `ERR_AUTH_MFA_REQUIRED` | MFA required | MFA code not provided |
| `ERR_AUTH_SESSION_EXPIRED` | Session expired | User session expired |
| `ERR_RBAC_ACCESS_DENIED` | Access denied | Insufficient RBAC permissions |
| `ERR_RBAC_SCOPE_VIOLATION` | Scope violation | Access outside allowed scope |
| `ERR_RATE_LIMIT_EXCEEDED` | Rate limit exceeded | Too many requests |
| `ERR_QUOTA_EXCEEDED` | Quota exceeded | Resource quota reached |
| `ERR_VAULT_UNAVAILABLE` | Vault unavailable | Secrets service unreachable |
| `ERR_DB_CONNECTION_FAILED` | Database connection failed | DB unreachable |
| `ERR_VALIDATION_FAILED` | Validation failed | Input validation error |
| `ERR_BREAK_GLASS_ACTIVE` | Break-glass active | Emergency access mode |
| `ERR_MAINTENANCE_MODE` | Maintenance mode | System in maintenance |
| `ERR_SERVICE_NOT_FOUND` | Service not found | Service ID not in registry |
| `ERR_ORDER_REJECTED` | Order rejected | Order rejected by exchange/broker |
| `ERR_RISK_LIMIT_BREACHED` | Risk limit breached | Trading risk limit exceeded |

---

## 5. Configuration File Quick Reference

### 5.1 NCC Server Configuration (`/etc/narad/ncc-server.yaml`)

```yaml
server:
  name: ncc-primary
  listen_address: "0.0.0.0"
  grpc_port: 9090
  api_port: 8443
  metrics_port: 9091

tls:
  cert_file: /etc/narad/tls/ncc-server.crt
  key_file: /etc/narad/tls/ncc-server.key
  ca_file: /etc/narad/tls/trust-bundle.pem
  min_version: "1.3"

database:
  host: postgres-primary.narad.svc
  port: 5432
  name: narad_prod
  ssl_mode: verify-full
  max_connections: 100
  connection_timeout: 10s

vault:
  address: https://vault.narad.svc:8200
  auth_method: kubernetes
  role: ncc-server

spire:
  agent_socket: /run/spire/agent.sock
  trust_domain: narad.io

auth:
  jwt_issuer: https://auth.narad.io
  jwt_algorithms: ["ES256"]
  jwt_ttl: 15m
  refresh_token_ttl: 24h
  session_idle_timeout: 30m
  oidc_provider: https://login.microsoftonline.com/{tenant}/v2.0

rbac:
  opa_url: http://localhost:8181
  policy_bundle_path: /etc/narad/policies/rbac.rego
  cache_ttl: 1m

monitoring:
  metrics_enabled: true
  tracing_enabled: true
  tracing_endpoint: tempo.narad.svc:4317
  log_level: info
  log_format: json

rate_limiting:
  enabled: true
  default_rate: 100
  default_burst: 200

algo_iq:
  talkdelta_endpoint: talkdelta-api.narad.svc:9097
  ganesh_endpoint: ganesh-api.narad.svc:9098
  surya_endpoint: surya-api.narad.svc:9099
```

### 5.2 Agent Configuration (`/etc/narad/agent.yaml`)

```yaml
agent:
  id: ag-prod-west-001
  ncc_endpoint: ncc.narad.io:9090
  data_dir: /var/lib/narad-agent
  log_level: info

spire:
  server_address: spire-server.narad.svc
  server_port: 8081
  socket_path: /run/spire/agent.sock

tunnel:
  enabled: true
  default_protocol: tcp
  keepalive_interval: 30s
  keepalive_timeout: 90s
  max_connections_per_tunnel: 1000

service_proxy:
  enabled: true
  listen_address: "0.0.0.0"
  proxy_port_range: [10000, 10100]

monitoring:
  health_check_port: 9099
  metrics_enabled: true
  heartbeat_interval: 30s
  heartbeat_timeout: 90s
```

### 5.3 CLI Configuration (`~/.narad/config.yaml`)

```yaml
current_context: production

contexts:
  production:
    endpoint: https://api.narad.io
    auth_method: oidc
    default_environment: production
  staging:
    endpoint: https://api.staging.narad.io
    auth_method: oidc
    default_environment: staging
  development:
    endpoint: https://api.dev.narad.io
    auth_method: apikey
    api_key_env: NARAD_API_KEY_DEV
    default_environment: development

cli:
  output_format: table  # table, json, yaml
  color: true
  verify_ssl: true
  request_timeout: 30s
  log_level: warn
```

---

## 6. Environment Variables Quick Reference

### 6.1 Core Server Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_ENV` | `production` | Environment name (production, staging, development) |
| `NARAD_SERVER_NAME` | `ncc-primary` | Server instance name |
| `NARAD_LISTEN_ADDR` | `0.0.0.0` | Server listen address |
| `NARAD_GRPC_PORT` | `9090` | gRPC server port |
| `NARAD_API_PORT` | `8443` | HTTP API port |
| `NARAD_METRICS_PORT` | `9091` | Prometheus metrics port |
| `NARAD_LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `NARAD_LOG_FORMAT` | `json` | Log format (json, text) |

### 6.2 Database Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_DB_HOST` | `postgres-primary.narad.svc` | Database host |
| `NARAD_DB_PORT` | `5432` | Database port |
| `NARAD_DB_NAME` | `narad_prod` | Database name |
| `NARAD_DB_USER` | (from Vault) | Database username |
| `NARAD_DB_PASSWORD` | (from Vault) | Database password |
| `NARAD_DB_MAX_CONNS` | `100` | Max database connections |
| `NARAD_DB_SSL_MODE` | `verify-full` | SSL mode for DB connection |

### 6.3 Authentication Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_JWT_ISSUER` | `https://auth.narad.io` | JWT issuer URL |
| `NARAD_JWT_ALGORITHMS` | `ES256` | Allowed JWT signing algorithms |
| `NARAD_JWT_TTL` | `15m` | JWT token time-to-live |
| `NARAD_OIDC_PROVIDER` | (Azure AD) | OIDC provider URL |
| `NARAD_OIDC_CLIENT_ID` | - | OIDC client ID |
| `NARAD_OIDC_CLIENT_SECRET` | (from Vault) | OIDC client secret |
| `NARAD_SESSION_TIMEOUT` | `30m` | Session idle timeout |

### 6.4 Vault Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `VAULT_ADDR` | `https://vault.narad.svc:8200` | Vault server address |
| `VAULT_TOKEN` | (auto-obtained) | Vault authentication token |
| `VAULT_AUTH_METHOD` | `kubernetes` | Vault auth method |
| `VAULT_ROLE` | `ncc-server` | Vault Kubernetes auth role |

### 6.5 Agent Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_AGENT_ID` | - | Agent unique identifier |
| `NARAD_NCC_ENDPOINT` | `ncc.narad.io:9090` | NCC server endpoint |
| `NARAD_AGENT_DATA_DIR` | `/var/lib/narad-agent` | Agent data directory |
| `NARAD_AGENT_BOOTSTRAP_TOKEN` | - | Bootstrap token for registration |
| `NARAD_AGENT_TUNNEL_ENABLED` | `true` | Enable tunnel functionality |
| `NARAD_AGENT_HEARTBEAT_INTERVAL` | `30s` | Heartbeat interval |
| `NARAD_AGENT_LOG_LEVEL` | `info` | Agent log level |

### 6.6 CLI Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_API_KEY` | - | Default API key for authentication |
| `NARAD_ENDPOINT` | - | Override API endpoint |
| `NARAD_CONTEXT` | - | Override active context |
| `NARAD_OUTPUT` | `table` | Default output format |
| `NARAD_NO_COLOR` | `false` | Disable colored output |
| `NARAD_CERT_FILE` | - | Client certificate for mTLS |
| `NARAD_KEY_FILE` | - | Client key for mTLS |
| `NARAD_CA_FILE` | - | Custom CA bundle |

### 6.7 Algo IQ Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_ALGO_TALKDELTA_URL` | - | TalkDelta API URL |
| `NARAD_ALGO_GANESH_URL` | - | Ganesh API URL |
| `NARAD_ALGO_SURYA_URL` | - | Surya API URL |
| `NARAD_ALGO_RISK_ENABLED` | `true` | Enable risk controls |
| `NARAD_ALGO_MAX_POSITION` | (from risk config) | Maximum position size |

---

## 7. Port Numbers Reference

### 7.1 Service Ports

| Port | Service | Protocol | TLS | Scope |
|------|---------|----------|-----|-------|
| 443 | HTTPS (Public) | TCP | TLS 1.3 | External |
| 80 | HTTP (Redirect) | TCP | None | External |
| 8443 | NCC Admin API | TCP | TLS 1.3 (mTLS) | Internal |
| 9090 | NCC gRPC | gRPC | TLS 1.3 (mTLS) | Internal/Agent |
| 9091 | NCC Metrics | HTTP | TLS | Internal |
| 9092 | Kafka | TCP | TLS (mTLS) | Internal |
| 9093 | Alertmanager | HTTP | TLS | Internal |
| 9095 | Market Data Feed | gRPC | TLS (mTLS) | Internal |
| 9096 | Order Management | gRPC | TLS (mTLS) | Internal |
| 9097 | TalkDelta API | gRPC | TLS (mTLS) | Internal |
| 9098 | Ganesh API | gRPC | TLS (mTLS) | Internal |
| 9099 | Agent Health | HTTP | None | Localhost only |
| 9100 | SSOC gRPC | gRPC | TLS (mTLS) | Internal |
| 9101 | SSOC Metrics | HTTP | TLS | Internal |
| 9102 | SSOC API | TCP | TLS (mTLS) | Internal |
| 3100 | Loki Log Ingest | HTTP | TLS | Internal |
| 4317 | Tempo Trace Ingest | gRPC | TLS (mTLS) | Internal |
| 5432 | PostgreSQL | TCP | TLS (mTLS) | Internal |
| 6379 | Redis | TCP | TLS | Internal |
| 6380 | Redis TLS | TCP | TLS | Internal |
| 8081 | SPIRE Server | gRPC | TLS (mTLS) | Internal |
| 8200 | Vault API | HTTPS | TLS (mTLS) | Internal |
| 8500 | Service Registry | gRPC | TLS (mTLS) | Internal |
| 9090 | Prometheus | HTTP | TLS | Internal |
| 10000-10100 | Agent Proxy Range | TCP | Per-config | Agent local |

### 7.2 Port Allocation by Network Segment

| Network | CIDR | Allowed Ports |
|---------|------|---------------|
| DMZ | 10.0.1.0/24 | 443, 80 |
| Application | 10.0.2.0/24 | 8443, 9090-9102, 3100, 4317 |
| Data | 10.0.3.0/24 | 5432, 6379-6380 |
| Management | 10.0.99.0/24 | 22, 9090, 9093, 3100 |

---

## 8. Log File Locations

### 8.1 Server Logs

| Component | Log Path | Format | Rotation |
|-----------|----------|--------|----------|
| NCC Server | `/var/log/narad/ncc-server.log` | JSON | Daily, keep 30 days |
| NCC Error | `/var/log/narad/ncc-server-error.log` | JSON | Daily, keep 90 days |
| NCC Audit | `/var/log/narad/audit.log` | JSON | Hourly, keep 7 years (cold storage) |
| SSOC Server | `/var/log/narad/ssoc-server.log` | JSON | Daily, keep 30 days |
| SSOC Audit | `/var/log/narad/ssoc-audit.log` | JSON | Hourly, keep 7 years |
| API Gateway | `/var/log/narad/api-gateway.log` | JSON | Daily, keep 30 days |
| API Access | `/var/log/narad/api-access.log` | JSON | Daily, keep 90 days |

### 8.2 Agent Logs

| Component | Log Path | Format | Rotation |
|-----------|----------|--------|----------|
| Agent Core | `/var/log/narad/agent.log` | JSON | Daily, keep 7 days |
| Agent Tunnel | `/var/log/narad/agent-tunnel.log` | JSON | Daily, keep 7 days |
| Agent Proxy | `/var/log/narad/agent-proxy.log` | JSON | Daily, keep 7 days |
| SPIRE Agent | `/var/log/spire/agent.log` | Text | Daily, keep 7 days |

### 8.3 Infrastructure Logs

| Component | Log Path | Notes |
|-----------|----------|-------|
| PostgreSQL | `/var/log/postgresql/postgresql-*.log` | DB query logs |
| Redis | `/var/log/redis/redis-server.log` | Redis events |
| Vault | `/var/log/vault/audit.log` | Vault audit trail |
| SPIRE Server | `/var/log/spire/server.log` | SPIRE operations |
| Nginx / Kong | `/var/log/nginx/access.log`, `/var/log/nginx/error.log` | LB logs |
| cert-manager | `kubectl logs -n cert-manager deploy/cert-manager` | K8s pod logs |

### 8.4 Centralized Logging (Loki)

All logs are shipped to Loki for centralized querying:

```bash
# Query agent logs for last hour
logcli query '{app="narad-agent", env="production"}' --from=1h

# Query NCC errors
logcli query '{app="ncc-server"} |= "ERROR"' --limit=100

# Query audit logs
logcli query '{app="ncc-server", log_type="audit"} | json'
```

---

## 9. Important Paths

### 9.1 Filesystem Paths

| Path | Purpose | Owner |
|------|---------|-------|
| `/etc/narad/` | Server configuration directory | root |
| `/etc/narad/ncc-server.yaml` | NCC server configuration | root |
| `/etc/narad/agent.yaml` | Agent configuration | root |
| `/etc/narad/tls/` | TLS certificates directory | root |
| `/etc/narad/tls/ncc-server.crt` | NCC server certificate | root |
| `/etc/narad/tls/ncc-server.key` | NCC server private key (0600) | root |
| `/etc/narad/tls/trust-bundle.pem` | CA trust bundle | root |
| `/etc/narad/policies/` | OPA policy files | root |
| `/etc/narad/policies/rbac.rego` | RBAC Rego policy | root |
| `/var/lib/narad/` | Server data directory | narad |
| `/var/lib/narad-agent/` | Agent data directory | narad |
| `/var/log/narad/` | Server logs directory | narad |
| `/run/narad/` | Runtime files (PID, sockets) | narad |
| `/run/spire/` | SPIRE runtime files | root |
| `/run/spire/agent.sock` | SPIRE agent socket | root |
| `/run/vault-agent/` | Vault agent runtime | root |
| `/opt/narad/bin/` | Binary installation directory | root |
| `/opt/narad/bin/ncc-server` | NCC server binary | root |
| `/opt/narad/bin/narad-agent` | Agent binary | root |

### 9.2 User-Side Paths

| Path | Purpose |
|------|---------|
| `~/.narad/` | CLI configuration and cache |
| `~/.narad/config.yaml` | CLI configuration |
| `~/.narad/credentials` | Local credential cache |
| `~/.narad/certs/` | User-managed client certificates |
| `~/.narad/certs/client.crt` | User client certificate |
| `~/.narad/certs/client.key` | User client private key |
| `~/.narad/cache/` | CLI cache directory |
| `~/.narad/logs/` | CLI operation logs |

### 9.3 Kubernetes Namespaces

| Namespace | Purpose |
|-----------|---------|
| `narad-prod` | Production Narad components |
| `narad-staging` | Staging Narad components |
| `narad-dev` | Development Narad components |
| `narad-system` | System-level components (SPIRE, Vault, cert-manager) |
| `narad-monitoring` | Monitoring stack (Prometheus, Grafana, Loki) |
| `narad-data` | Data services (PostgreSQL, Redis, Kafka) |
| `algoiq-prod` | Algo IQ production components |
| `algoiq-staging` | Algo IQ staging components |

### 9.4 Kubernetes Secrets

| Secret Name | Namespace | Contents |
|------------|-----------|----------|
| `ncc-server-tls` | narad-prod | NCC server cert, key, CA |
| `vault-token` | narad-prod | Vault authentication token |
| `db-credentials` | narad-prod | Database username/password |
| `api-keys` | narad-prod | Internal API keys |
| `cert-manager-vault-token` | cert-manager | cert-manager Vault auth |
| `letsencrypt-prod-account-key` | narad-prod | Let's Encrypt account key |

### 9.5 Docker Container Paths

| Container Path | Purpose |
|---------------|---------|
| `/app/ncc-server` | NCC server binary |
| `/app/narad-agent` | Agent binary |
| `/etc/narad/` | Mounted config |
| `/etc/narad/tls/` | Mounted TLS certs |
| `/var/log/narad/` | Log volume |
| `/run/secrets/` | Kubernetes secrets mount point |

---

## Appendix: Quick Command Cheat Sheet

### Top 20 Commands (Most Used)

| # | Command | What It Does |
|---|---------|-------------|
| 1 | `narad login` | Authenticate to Narad |
| 2 | `narad status` | Show system status |
| 3 | `narad agent list` | List all agents |
| 4 | `narad agent get <id>` | Get agent details |
| 5 | `narad agent health <id>` | Check agent health |
| 6 | `narad tunnel list` | List all tunnels |
| 7 | `narad tunnel create --agent <id>` | Create a tunnel |
| 8 | `narad tunnel metrics <id>` | View tunnel performance |
| 9 | `narad service list` | List registered services |
| 10 | `narad service deploy <id> --version <v>` | Deploy a service |
| 11 | `narad conn list` | List active connections |
| 12 | `narad cert list` | List certificates |
| 13 | `narad cert issue --type client` | Issue client cert |
| 14 | `narad user list` | List users |
| 15 | `narad audit search` | Search audit logs |
| 16 | `narad secret list` | List secrets (metadata) |
| 17 | `narad config show` | Show configuration |
| 18 | `narad context switch <name>` | Switch environment |
| 19 | `narad algo strategy list` | List trading strategies |
| 20 | `narad help` | Get help |

---

**Document Maintainer:** Documentation Team
**Review Cycle:** Updated with each release
**Next Review:** With v2.1 release
