# Narad Configuration Model

## Document Information

| Field | Value |
|---|---|
| Document Type | Configuration Model |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

The Narad Configuration Model defines how the Narad Control Center (NCC) and Narad Agents are configured across environments. It follows a hierarchical configuration resolution strategy: **defaults → config file → environment variables → runtime overrides**, ensuring a clear separation of configuration from code.

---

## 2. Configuration Hierarchy

```
Priority (highest wins):
  1. CLI flags / Runtime API overrides
  2. Environment variables (NARAD_ prefix)
  3. Environment-specific config file (.env.{environment})
  4. Base config file (narad.yaml)
  5. Built-in defaults
```

### 2.1 Resolution Example

```yaml
# Built-in default
server.port: 8080

# narad.yaml (base config)
server:
  port: 8443

# .env.production (env-specific override)
NARAD_SERVER_PORT=443

# Result: server runs on port 443
```

---

## 3. NCC Configuration

### 3.1 Complete Configuration Schema

```yaml
# narad.yaml — Narad Control Center Configuration

server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 120s
  shutdown_timeout: 30s
  cors:
    enabled: true
    allowed_origins: ["https://narad.algoiq.com"]
    allowed_methods: ["GET", "POST", "PUT", "DELETE", "PATCH"]
    allowed_headers: ["Authorization", "Content-Type"]
    max_age: 86400

database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  name: "narad"
  user: "narad"
  password: "${NARAD_DB_PASSWORD}"  # From env var or Vault
  ssl_mode: "require"
  pool:
    max_open_conns: 25
    max_idle_conns: 10
    conn_max_lifetime: 5m
    conn_max_idle_time: 2m
    health_check_interval: 30s

redis:
  host: "localhost"
  port: 6379
  password: "${NARAD_REDIS_PASSWORD}"
  db: 0
  pool_size: 20
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s
  sentinel:
    enabled: false
    master_name: "mymaster"
    addresses: []

nats:
  url: "nats://localhost:4222"
  credentials_file: ""
  max_reconnects: 10
  reconnect_wait: 2s
  connect_timeout: 10s

vault:
  enabled: false
  address: "https://vault.algoiq.com:8200"
  role_id: "${NARAD_VAULT_ROLE_ID}"
  secret_id: "${NARAD_VAULT_SECRET_ID}"
  mount_path: "secret/narad"
  pki_path: "pki/narad"
  token_renewal_interval: 30m

auth:
  jwt:
    algorithm: "RS256"
    private_key_file: "/etc/narad/jwt-private.pem"
    public_key_file: "/etc/narad/jwt-public.pem"
    access_token_ttl: 15m
    refresh_token_ttl: 7d
    issuer: "narad.algoiq.com"
  bcrypt_cost: 12
  max_login_attempts: 5
  lockout_duration: 30m
  mfa:
    enabled: false
    issuer: "Narad"
  oidc:
    enabled: false
    provider_url: ""
    client_id: ""
    client_secret: ""

agent:
  heartbeat_interval: 250ms
  heartbeat_timeout: 10s      # Mark offline after 10s without heartbeat
  cert_auto_renew_before: 30d # Renew certs expiring within 30 days
  max_agents_per_instance: 5000
  reconnect_backoff: [1s, 2s, 5s, 10s, 30s, 60s]

tunnel:
  enabled: true
  default_compression: "zstd"
  compression_level: 3
  keepalive_interval: 60s
  keepalive_timeout: 180s
  max_channels_per_tunnel: 10000
  channel_buffer_size: 65536  # 64KB

monitoring:
  metrics:
    enabled: true
    path: "/metrics"
    port: 9090
  health:
    enabled: true
    path: "/health"
  prometheus:
    retention_days: 30
    remote_write_url: ""

alerting:
  evaluation_interval: 30s
  notification_cooldown: 5m
  channels:
    email:
      enabled: false
      smtp_host: "smtp.algoiq.com"
      smtp_port: 587
      from_address: "narad@algoiq.com"
    slack:
      enabled: false
      webhook_url: ""
    teams:
      enabled: false
      webhook_url: ""
    whatsapp:
      enabled: false
      api_key: ""

logging:
  level: "info"       # trace, debug, info, warn, error
  format: "json"      # json, text
  output: "stdout"    # stdout, file
  file_path: "/var/log/narad/ncc.log"
  max_size_mb: 100
  max_backups: 5
  max_age_days: 30

audit:
  enabled: true
  retention_days: 365
  log_all_queries: false

documentation:
  enabled: true
  storage:
    type: "local"     # local, s3, minio
    path: "/var/narad/docs"
  search:
    backend: "postgres"  # postgres, elasticsearch
  max_upload_size_mb: 50

ai_assistant:
  enabled: false
  provider: "openai"  # openai, anthropic, self-hosted
  api_key: "${NARAD_AI_API_KEY}"
  model: "gpt-4"
  max_tokens: 4096
  temperature: 0.1

feature_flags:
  provider: "built-in"  # built-in, launchdarkly, unleash
  refresh_interval: 30s
```

### 3.2 Environment Variables Mapping

| Env Variable | Config Path | Required | Default |
|---|---|---|---|
| `NARAD_SERVER_PORT` | `server.port` | No | `8080` |
| `NARAD_DB_HOST` | `database.host` | No | `localhost` |
| `NARAD_DB_PASSWORD` | `database.password` | Yes | — |
| `NARAD_REDIS_PASSWORD` | `redis.password` | No | — |
| `NARAD_VAULT_ROLE_ID` | `vault.role_id` | If vault enabled | — |
| `NARAD_VAULT_SECRET_ID` | `vault.secret_id` | If vault enabled | — |
| `NARAD_JWT_PRIVATE_KEY` | `auth.jwt.private_key` | Yes (inline or file path) | — |
| `NARAD_LOG_LEVEL` | `logging.level` | No | `info` |
| `NARAD_ENV` | Environment identifier | No | `development` |

---

## 4. Agent Configuration

```yaml
# narad-agent.yaml — Narad Agent Configuration

agent:
  id: ""                     # Auto-generated UUID on first run
  name: ""                   # Uses hostname if empty
  environment: ""            # Override agent environment

control_center:
  url: "grpcs://narad-cc.algoiq.com:8443"
  server_name_override: ""   # For TLS SNI verification

tls:
  cert_file: "/etc/narad/agent.crt"
  key_file: "/etc/narad/agent.key"
  ca_file: "/etc/narad/ca.crt"
  insecure_skip_verify: false

heartbeat:
  interval: 250ms
  metrics:
    cpu: true
    memory: true
    disk: true
    network: true
    processes: true

software:
  discovery: true
  scan_interval: 5m
  discovery_paths:
    - "/etc/systemd/system"
    - "/opt"
    - "/usr/local/bin"
    - "C:\\Program Files"        # Windows

tunnel:
  enabled: true
  listen_port_range: [10000, 11000]
  compression: "zstd"
  compression_level: 3
  max_channels: 10000
  channel_buffer_size: 65536

proxy:
  enabled: true
  listen_address: "127.0.0.1:9000"
  max_connections: 1000
  connection_timeout: 30s

logging:
  level: "info"
  format: "json"
  file: "/var/log/narad/agent.log"
  max_size_mb: 50
  max_backups: 3

resources:
  max_memory_mb: 256
  max_cpu_percent: 5
  max_file_descriptors: 10000
```

---

## 5. Configuration Management Pattern

### 5.1 Configuration Loading (Go NCC)

```go
type Config struct {
    Server     ServerConfig
    Database   DatabaseConfig
    Redis      RedisConfig
    NATS       NATSConfig
    Vault      VaultConfig
    Auth       AuthConfig
    Agent      AgentConfig
    Tunnel     TunnelConfig
    Monitoring MonitoringConfig
    Alerting   AlertingConfig
    Logging    LoggingConfig
    Audit      AuditConfig
}

func LoadConfig(path string) (*Config, error) {
    cfg := DefaultConfig()

    // 1. Load YAML file
    if path != "" {
        if err := loadYAML(path, cfg); err != nil {
            return nil, err
        }
    }

    // 2. Apply environment-specific overrides
    env := os.Getenv("NARAD_ENV")
    if env != "" {
        envFile := fmt.Sprintf(".env.%s", env)
        loadYAML(envFile, cfg)
    }

    // 3. Override with environment variables
    applyEnvOverrides(cfg)

    // 4. Load secrets from Vault (if enabled)
    if cfg.Vault.Enabled {
        if err := loadVaultSecrets(cfg); err != nil {
            return nil, err
        }
    }

    // 5. Validate
    if err := cfg.Validate(); err != nil {
        return nil, err
    }

    return cfg, nil
}
```

### 5.2 Hot Reload

Configuration changes detected via file watcher (fsnotify) are broadcast via NATS to all subscribers. Services subscribe to relevant config sections and apply changes without restart.

```go
func WatchConfig(path string, bus *nats.Conn, current *Config) {
    watcher, _ := fsnotify.NewWatcher()
    watcher.Add(path)

    for event := range watcher.Events {
        if event.Op&fsnotify.Write == fsnotify.Write {
            newCfg, err := LoadConfig(path)
            if err != nil {
                log.Error("invalid config change", "error", err)
                continue
            }
            diff := computeDiff(current, newCfg)
            bus.Publish("config.changed", diff)
            *current = *newCfg
        }
    }
}
```

---

## 6. Feature Flags

| Flag | Type | Default | Description |
|---|---|---|---|
| `narad.ai_assistant` | Release | `false` | Enable AI Assistant feature |
| `narad.rca_engine` | Release | `false` | Enable RCA Engine |
| `narad.dark_mode` | Experiment | `true` | Enable dark mode in dashboard |
| `narad.tunnel_compression` | Operational | `true` | Enable zstd compression on tunnels |
| `narad.agent_auto_update` | Operational | `false` | Auto-update agents to latest version |
| `narad.max_agents_per_tenant` | Permission | `5000` | Agent limit per tenant |

---

## 7. Environment Configurations

### 7.1 Development (Docker Compose)

| Setting | Value |
|---|---|
| `database.host` | `localhost` (docker: `postgres`) |
| `redis.host` | `localhost` (docker: `redis`) |
| `logging.level` | `debug` |
| `logging.format` | `text` |
| `vault.enabled` | `false` |
| `ai_assistant.enabled` | `false` |
| `feature_flags.provider` | `built-in` |

### 7.2 Production

| Setting | Value |
|---|---|
| `database.ssl_mode` | `require` |
| `vault.enabled` | `true` |
| `logging.level` | `info` |
| `logging.format` | `json` |
| `auth.mfa.enabled` | `true` |
| `tunnel.keepalive_interval` | `60s` |
| `agent.heartbeat_timeout` | `10s` |

---

*Document Status: Review*
