# Narad Docker Deployment Specification

## Table of Contents

1. [Narad Control Center Dockerfile](#narad-control-center-dockerfile)
2. [Narad Agent Dockerfile](#narad-agent-dockerfile)
3. [Docker Compose Multi-Service Setup](#docker-compose-multi-service-setup)
4. [Volume Mounts for Persistence](#volume-mounts-for-persistence)
5. [Network Configuration](#network-configuration)
6. [Environment Variable Injection](#environment-variable-injection)
7. [Health Check Configuration](#health-check-configuration)
8. [Resource Limits](#resource-limits)
9. [Logging Driver Configuration](#logging-driver-configuration)
10. [Image Tagging Strategy](#image-tagging-strategy)
11. [CI/CD Build Pipeline Overview](#cicd-build-pipeline-overview)

---

## Narad Control Center Dockerfile

### Multi-Stage Build Strategy

The NCC Dockerfile uses a three-stage build process:

- **Stage 1 (Builder):** Compiles Go binary with optimizations
- **Stage 2 (Assets):** Builds frontend static assets (React/Vue)
- **Stage 3 (Runtime):** Minimal production image with security hardening

### Dockerfile

```dockerfile
# Stage 1: Build Go Binary
FROM golang:1.23-alpine3.20 AS builder

ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown

RUN apk add --no-cache \
    git ca-certificates make gcc musl-dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -installsuffix cgo \
    -ldflags="-s -w \
      -X main.Version=${VERSION} \
      -X main.Commit=${COMMIT} \
      -X main.BuildDate=${BUILD_DATE}" \
    -o /bin/narad-ncc \
    ./cmd/ncc

# Stage 2: Build Frontend Assets
FROM node:20-alpine AS assets

WORKDIR /app

COPY web/package.json web/package-lock.json ./
RUN npm ci --production=false

COPY web/ ./
RUN npm run build

# Stage 3: Production Runtime
FROM alpine:3.20.3

LABEL org.opencontainers.image.title="Narad Control Center"
LABEL org.opencontainers.image.description="Narad Control Center - Centralized management for distributed agent operations"
LABEL org.opencontainers.image.vendor="Narad Inc."
LABEL org.opencontainers.image.version="${VERSION}"
LABEL org.opencontainers.image.source="https://github.com/narad/narad"

RUN apk add --no-cache \
    ca-certificates tzdata curl \
    && addgroup -g 1000 narad \
    && adduser -u 1000 -G narad -s /sbin/nologin -D narad \
    && mkdir -p /etc/narad /var/log/narad /opt/narad/data \
    && chown -R narad:narad /etc/narad /var/log/narad /opt/narad/data

COPY --from=builder /bin/narad-ncc /usr/local/bin/narad-ncc
COPY --from=assets /app/dist /opt/narad/web
COPY docker/ncc/entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /usr/local/bin/entrypoint.sh && \
    chmod +x /usr/local/bin/narad-ncc

USER narad

EXPOSE 8080 8443 9090

HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD curl -fs http://localhost:8080/api/v1/health/live || exit 1

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["narad-ncc", "--config", "/etc/narad/narad.yaml"]
```

### Entrypoint Script

```bash
#!/bin/sh
set -e

echo "=== Narad NCC Starting ==="
echo "Version: ${NARAD_VERSION:-unknown}"
echo "Environment: ${NARAD_ENV:-production}"
echo "Timestamp: $(date -u +"%Y-%m-%dT%H:%M:%SZ")"

if [ -f "/etc/narad/narad.yaml" ]; then
    echo "Using configuration file: /etc/narad/narad.yaml"
else
    echo "No configuration file found. Using environment variables."
fi

exec "$@"
```

### Build Arguments

| Argument | Default | Description |
|----------|---------|-------------|
| `VERSION` | `dev` | Semantic version of the build |
| `COMMIT` | `unknown` | Git commit SHA |
| `BUILD_DATE` | `unknown` | ISO 8601 build timestamp |

---

## Narad Agent Dockerfile

```dockerfile
# Stage 1: Build Go Binary
FROM golang:1.23-alpine3.20 AS builder

ARG VERSION=dev
ARG COMMIT=unknown
ARG TARGETOS=linux
ARG TARGETARCH=amd64

RUN apk add --no-cache git ca-certificates make gcc musl-dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -a -installsuffix cgo \
    -ldflags="-s -w \
      -X main.Version=${VERSION} \
      -X main.Commit=${COMMIT}" \
    -o /bin/narad-agent \
    ./cmd/agent

# Stage 2: Runtime
FROM alpine:3.20.3

RUN apk add --no-cache \
    ca-certificates tzdata curl \
    docker-cli git openssh-client \
    && addgroup -g 1000 narad \
    && adduser -u 1000 -G narad -s /sbin/nologin -D narad

COPY --from=builder /bin/narad-agent /usr/local/bin/narad-agent
COPY docker/agent/entrypoint.sh /usr/local/bin/entrypoint.sh

RUN chmod +x /usr/local/bin/entrypoint.sh /usr/local/bin/narad-agent

USER narad

EXPOSE 9100 9101

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD curl -fs http://localhost:9100/health || exit 1

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["narad-agent"]
```

### Agent Entrypoint Script

```bash
#!/bin/sh
set -e

echo "=== Narad Agent Starting ==="
echo "Agent ID: ${AGENT_ID:-auto-assigned}"
echo "NCC Endpoint: ${NCC_ENDPOINT}"
echo "Timestamp: $(date -u +"%Y-%m-%dT%H:%M:%SZ")"

if [ -n "${AGENT_REGISTRATION_TOKEN}" ]; then
    narad-agent register \
        --ncc-endpoint "${NCC_ENDPOINT}" \
        --token "${AGENT_REGISTRATION_TOKEN}" \
        --tags "${AGENT_TAGS:-docker}" \
        --labels "${AGENT_LABELS:-}" || true
fi

exec "$@"
```

---

## Docker Compose Multi-Service Setup

### Full `docker-compose.yml`

```yaml
version: "3.9"

x-logging: &default-logging
  driver: json-file
  options:
    max-size: "100m"
    max-file: "5"
    compress: "true"
    tag: "narad-{{.Name}}"

x-healthcheck-defaults: &healthcheck-defaults
  interval: 30s
  timeout: 5s
  retries: 3
  start_period: 30s

services:
  narad-postgres:
    image: postgres:16-alpine
    container_name: narad-db
    restart: unless-stopped
    environment:
      POSTGRES_DB: narad
      POSTGRES_USER: narad
      POSTGRES_PASSWORD: ${NARAD_DB_PASSWORD}
      POSTGRES_INITDB_ARGS: "--encoding=UTF8 --locale=en_US.UTF-8"
      PGDATA: /var/lib/postgresql/data/pgdata
    volumes:
      - narad_postgres_data:/var/lib/postgresql/data
      - ./init-scripts:/docker-entrypoint-initdb.d:ro
    networks:
      - narad-backend
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U narad -d narad"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 20s
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: "4g"
        reservations:
          cpus: "1"
          memory: "2g"
    logging: *default-logging

  narad-redis:
    image: redis:7-alpine
    container_name: narad-cache
    restart: unless-stopped
    command: >
      redis-server
      --requirepass ${NARAD_REDIS_PASSWORD}
      --maxmemory 512mb
      --maxmemory-policy allkeys-lru
      --save 900 1
      --save 300 10
      --save 60 10000
      --appendonly yes
      --appendfsync everysec
      --loglevel notice
    volumes:
      - narad_redis_data:/data
    networks:
      - narad-backend
    healthcheck:
      test: ["CMD", "redis-cli", "--no-auth-warning", "-a", "${NARAD_REDIS_PASSWORD}", "ping"]
      interval: 10s
      timeout: 5s
      retries: 3
    deploy:
      resources:
        limits:
          cpus: "1"
          memory: "2g"
        reservations:
          cpus: "0.5"
          memory: "512m"
    logging: *default-logging

  narad-minio:
    image: minio/minio:RELEASE.2024-01-01T00-00-00Z
    container_name: narad-storage
    restart: unless-stopped
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: ${NARAD_MINIO_USER}
      MINIO_ROOT_PASSWORD: ${NARAD_MINIO_PASSWORD}
    volumes:
      - narad_minio_data:/data
    ports:
      - "9000:9000"
      - "9001:9001"
    networks:
      - narad-backend
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9000/minio/health/live"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 20s
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: "2g"
        reservations:
          cpus: "1"
          memory: "1g"
    logging: *default-logging

  narad-ncc:
    image: narad/ncc:${NARAD_VERSION:-latest}
    container_name: narad-ncc
    restart: unless-stopped
    depends_on:
      narad-postgres:
        condition: service_healthy
      narad-redis:
        condition: service_healthy
      narad-minio:
        condition: service_healthy
    environment:
      - NARAD_ENV=${NARAD_ENV:-production}
      - NARAD_LOG_LEVEL=${NARAD_LOG_LEVEL:-info}
      - NARAD_DB_HOST=narad-postgres
      - NARAD_DB_PORT=5432
      - NARAD_DB_NAME=narad
      - NARAD_DB_USER=narad
      - NARAD_DB_PASSWORD=${NARAD_DB_PASSWORD}
      - NARAD_DB_SSLMODE=disable
      - NARAD_REDIS_HOST=narad-redis
      - NARAD_REDIS_PORT=6379
      - NARAD_REDIS_PASSWORD=${NARAD_REDIS_PASSWORD}
      - NARAD_JWT_SECRET=${NARAD_JWT_SECRET}
      - NARAD_ENCRYPTION_KEY=${NARAD_ENCRYPTION_KEY}
      - NARAD_S3_ENDPOINT=narad-minio:9000
      - NARAD_S3_ACCESS_KEY=${NARAD_MINIO_USER}
      - NARAD_S3_SECRET_KEY=${NARAD_MINIO_PASSWORD}
      - NARAD_S3_BUCKET=narad-artifacts
      - NARAD_S3_USE_SSL=false
    ports:
      - "8080:8080"
      - "8443:8443"
      - "9090:9090"
      - "9091:9091"
    volumes:
      - narad_ncc_config:/etc/narad
      - narad_ncc_logs:/var/log/narad
      - narad_ncc_data:/opt/narad/data
      - narad_certs:/etc/narad/certs
      - /etc/localtime:/etc/localtime:ro
      - /etc/timezone:/etc/timezone:ro
    networks:
      - narad-backend
      - narad-frontend
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/api/v1/health/live"]
      <<: *healthcheck-defaults
    deploy:
      resources:
        limits:
          cpus: "4"
          memory: "8g"
        reservations:
          cpus: "2"
          memory: "4g"
    logging: *default-logging
    ulimits:
      nofile:
        soft: 65536
        hard: 65536

  narad-prometheus:
    image: prom/prometheus:v2.52.0
    container_name: narad-metrics
    restart: unless-stopped
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--storage.tsdb.retention.time=15d'
      - '--web.console.libraries=/usr/share/prometheus/console_libraries'
      - '--web.console.templates=/usr/share/prometheus/consoles'
      - '--web.enable-lifecycle'
      - '--storage.tsdb.max-block-duration=2h'
      - '--storage.tsdb.min-block-duration=2h'
    volumes:
      - narad_prometheus_data:/prometheus
      - ./prometheus/prometheus.yml:/etc/prometheus/prometheus.yml:ro
      - ./prometheus/rules:/etc/prometheus/rules:ro
    ports:
      - "9093:9090"
    networks:
      - narad-backend
      - narad-frontend
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:9090/-/healthy"]
      interval: 30s
      timeout: 10s
      retries: 3
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: "2g"
        reservations:
          cpus: "0.5"
          memory: "512m"
    logging: *default-logging

  narad-grafana:
    image: grafana/grafana:11.0.0
    container_name: narad-dashboards
    restart: unless-stopped
    environment:
      GF_SECURITY_ADMIN_USER: ${GRAFANA_ADMIN_USER:-admin}
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_ADMIN_PASSWORD:-admin}
      GF_AUTH_ANONYMOUS_ENABLED: "false"
      GF_INSTALL_PLUGINS: ""
      GF_SERVER_ROOT_URL: "https://narad.example.com/grafana"
      GF_SERVER_SERVE_FROM_SUB_PATH: "true"
    volumes:
      - narad_grafana_data:/var/lib/grafana
      - ./grafana/dashboards:/etc/grafana/provisioning/dashboards:ro
      - ./grafana/datasources:/etc/grafana/provisioning/datasources:ro
    ports:
      - "3000:3000"
    networks:
      - narad-backend
      - narad-frontend
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3000/api/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    deploy:
      resources:
        limits:
          cpus: "1"
          memory: "1g"
        reservations:
          cpus: "0.5"
          memory: "256m"
    logging: *default-logging

  narad-loki:
    image: grafana/loki:3.1.0
    container_name: narad-logs
    restart: unless-stopped
    command: -config.file=/etc/loki/loki-config.yaml
    volumes:
      - narad_loki_data:/loki
      - ./loki/loki-config.yaml:/etc/loki/loki-config.yaml:ro
    ports:
      - "3100:3100"
    networks:
      - narad-backend
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:3100/ready"]
      interval: 30s
      timeout: 10s
      retries: 3
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: "2g"
        reservations:
          cpus: "0.5"
          memory: "512m"
    logging: *default-logging

  narad-agent:
    image: narad/agent:${NARAD_VERSION:-latest}
    container_name: narad-agent-local
    restart: unless-stopped
    depends_on:
      narad-ncc:
        condition: service_healthy
    environment:
      - NCC_ENDPOINT=narad-ncc:9090
      - AGENT_TOKEN=${AGENT_TOKEN}
      - AGENT_ID=${AGENT_ID:-local-agent}
      - AGENT_TAGS=docker,local,executor
      - AGENT_LOG_LEVEL=${AGENT_LOG_LEVEL:-info}
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - narad_agent_data:/opt/narad-agent/data
      - narad_agent_workspace:/opt/narad-agent/workspace
      - /etc/localtime:/etc/localtime:ro
    networks:
      - narad-backend
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9100/health"]
      interval: 30s
      timeout: 5s
      retries: 3
      start_period: 15s
    deploy:
      resources:
        limits:
          cpus: "2"
          memory: "2g"
        reservations:
          cpus: "0.5"
          memory: "256m"
    logging: *default-logging

volumes:
  narad_postgres_data:
    name: narad_postgres_data
    driver: local
  narad_redis_data:
    name: narad_redis_data
    driver: local
  narad_minio_data:
    name: narad_minio_data
    driver: local
  narad_ncc_config:
    name: narad_ncc_config
    driver: local
  narad_ncc_logs:
    name: narad_ncc_logs
    driver: local
  narad_ncc_data:
    name: narad_ncc_data
    driver: local
  narad_certs:
    name: narad_certs
    driver: local
  narad_prometheus_data:
    name: narad_prometheus_data
    driver: local
  narad_grafana_data:
    name: narad_grafana_data
    driver: local
  narad_loki_data:
    name: narad_loki_data
    driver: local
  narad_agent_data:
    name: narad_agent_data
    driver: local
  narad_agent_workspace:
    name: narad_agent_workspace
    driver: local

networks:
  narad-backend:
    name: narad-backend
    driver: bridge
    internal: true
    ipam:
      config:
        - subnet: 172.20.0.0/16
    driver_opts:
      com.docker.network.bridge.name: narad-backend
  narad-frontend:
    name: narad-frontend
    driver: bridge
    ipam:
      config:
        - subnet: 172.21.0.0/16
    driver_opts:
      com.docker.network.bridge.name: narad-frontend
```

### `.env` File Template

```ini
NARAD_VERSION=1.0.0
NARAD_ENV=production
NARAD_LOG_LEVEL=info

NARAD_DB_PASSWORD=change-me-db-password-32-chars
NARAD_REDIS_PASSWORD=change-me-redis-password-32-chars

NARAD_MINIO_USER=narad-admin
NARAD_MINIO_PASSWORD=change-me-minio-password-32-chars

NARAD_JWT_SECRET=change-me-jwt-secret-at-least-64-chars-long-random-string
NARAD_ENCRYPTION_KEY=change-me-base64-encoded-32-byte-key

GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=change-me-grafana-password

AGENT_TOKEN=change-me-agent-registration-token
AGENT_ID=local-agent
AGENT_LOG_LEVEL=info
```

---

## Volume Mounts for Persistence

### Volume Overview

| Volume Name | Mount Path | Size (Recommended) | Content | Backup |
|-------------|-----------|-------------------|---------|--------|
| `narad_postgres_data` | `/var/lib/postgresql/data` | 100 GB+ | All database tables and indexes | Critical |
| `narad_redis_data` | `/data` | 10 GB | Redis AOF/RDB persistence files | Low |
| `narad_minio_data` | `/data` | 200 GB+ | Artifact binaries, logs, uploads | Critical |
| `narad_ncc_config` | `/etc/narad` | 10 MB | narad.yaml, environment files | Critical |
| `narad_ncc_logs` | `/var/log/narad` | 50 GB | NCC application logs | Medium |
| `narad_ncc_data` | `/opt/narad/data` | 10 GB | Runtime data, temp files | Low |
| `narad_certs` | `/etc/narad/certs` | 1 MB | TLS certificates and keys | Critical |
| `narad_prometheus_data` | `/prometheus` | 100 GB | Prometheus TSDB metrics | Medium |
| `narad_grafana_data` | `/var/lib/grafana` | 1 GB | Dashboards, users, preferences | Medium |
| `narad_loki_data` | `/loki` | 200 GB+ | Aggregated log data | Medium |
| `narad_agent_data` | `/opt/narad-agent/data` | 10 GB | Agent state, checkpoints | Low |
| `narad_agent_workspace` | `/opt/narad-agent/workspace` | 50 GB | Task workspaces, cloned repos | Low |

### Data Persistence Strategy

```yaml
# Named volumes are managed by Docker and survive container recreation
volumes:
  narad_postgres_data:
    driver: local
    driver_opts:
      type: none
      o: bind
      device: /data/narad/postgres

  narad_minio_data:
    driver: local
    driver_opts:
      type: none
      o: bind
      device: /data/narad/minio
```

For production, volumes should be:
1. Backed by host bind mounts to specific disk paths (not `/var/lib/docker/volumes`)
2. Placed on dedicated storage volumes (EBS, NFS, local SSD)
3. Included in backup schedules
4. Monitored for disk usage with alerts at 80% and 90%

### Volume Backup Script

```bash
#!/bin/bash
BACKUP_DIR="/backups/narad"
DATE=$(date +%Y%m%d_%H%M%S)
RETENTION_DAYS=30

mkdir -p "$BACKUP_DIR"

docker run --rm \
  -v narad_postgres_data:/data:ro \
  -v "$BACKUP_DIR":/backup \
  alpine tar czf "/backup/narad-postgres-${DATE}.tar.gz" -C /data .

docker run --rm \
  -v narad_minio_data:/data:ro \
  -v "$BACKUP_DIR":/backup \
  alpine tar czf "/backup/narad-minio-${DATE}.tar.gz" -C /data .

docker run --rm \
  -v narad_ncc_config:/data:ro \
  -v "$BACKUP_DIR":/backup \
  alpine tar czf "/backup/narad-config-${DATE}.tar.gz" -C /data .

find "$BACKUP_DIR" -name "*.tar.gz" -mtime +$RETENTION_DAYS -delete
```

---

## Network Configuration

### Dual Network Topology

```
┌─────────────────────────────────────────────────────┐
│                   Host Machine                       │
│                                                      │
│  ┌─── narad-frontend (172.21.0.0/16) ────────────┐  │
│  │                                                  │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │  │
│  │  │ narad-ncc│  │prometheus│  │   grafana    │  │  │
│  │  │ :8080    │  │ :9090    │  │   :3000      │  │  │
│  │  │ :8443    │  │          │  │              │  │  │
│  │  │ :9090    │  │          │  │              │  │  │
│  │  └────┬─────┘  └────┬─────┘  └──────┬───────┘  │  │
│  │       │              │               │           │  │
│  └───────┼──────────────┼───────────────┼───────────┘  │
│          │              │               │               │
│  ┌───────┼──────────────┼───────────────┼───────────┐  │
│  │  ┌────▼─────┐  ┌─────▼────┐  ┌──────▼───────┐  │  │
│  │  │postgres  │  │  redis   │  │    minio     │  │  │
│  │  │ :5432    │  │  :6379   │  │ :9000/:9001  │  │  │
│  │  └──────────┘  └──────────┘  └──────────────┘  │  │
│  │                                                  │  │
│  │  ┌──────────┐  ┌──────────┐                     │  │
│  │  │narad-agent│  │   loki   │                     │  │
│  │  │ :9100    │  │  :3100   │                     │  │
│  │  └──────────┘  └──────────┘                     │  │
│  │                                                  │  │
│  └─── narad-backend (172.20.0.0/16) ──────────────┘  │
│                                                      │
└─────────────────────────────────────────────────────┘
```

### Network Policies

| Network | Internal | Purpose | Connected Services |
|---------|----------|---------|-------------------|
| `narad-backend` | Yes | Secure inter-service communication | postgres, redis, minio, agent, loki, ncc, prometheus, grafana |
| `narad-frontend` | No | External-facing services | ncc, prometheus, grafana |

The `narad-backend` network has `internal: true`, meaning containers on this network cannot access the internet. Only services on `narad-frontend` can reach external networks.

---

## Environment Variable Injection

### Injection Methods

Environment variables are injected via:

1. **`.env` file** — Docker Compose reads `.env` automatically
2. **`environment:` block** in docker-compose.yml — explicit per-service
3. **`env_file:` directive** — references external environment files
4. **Secrets (Docker Swarm/Compose v3.9+)** — For sensitive values

### Environment File Hierarchy

```
.env                       # Root .env (all shared variables)
├── .env.production        # Production overrides
├── .env.staging           # Staging overrides
└── .env.local             # Local development overrides (gitignored)
```

### Secrets Management (Recommended for Production)

For production deployments, use Docker Secrets:

```yaml
version: "3.9"

secrets:
  narad_db_password:
    external: true
  narad_jwt_secret:
    external: true
  narad_encryption_key:
    external: true

services:
  narad-ncc:
    secrets:
      - narad_db_password
      - narad_jwt_secret
      - narad_encryption_key
    environment:
      - NARAD_DB_PASSWORD_FILE=/run/secrets/narad_db_password
      - NARAD_JWT_SECRET_FILE=/run/secrets/narad_jwt_secret
      - NARAD_ENCRYPTION_KEY_FILE=/run/secrets/narad_encryption_key
```

Create secrets:

```bash
echo "super-secret-db-password" | docker secret create narad_db_password -
openssl rand -base64 64 | docker secret create narad_jwt_secret -
openssl rand -base64 32 | docker secret create narad_encryption_key -
```

### Environment Validation

The NCC entrypoint validates required environment variables at startup:

```bash
validate_env() {
    local REQUIRED_VARS="NARAD_DB_PASSWORD NARAD_JWT_SECRET NARAD_ENCRYPTION_KEY"

    for var in $REQUIRED_VARS; do
        eval value=\$$var
        if [ -z "$value" ]; then
            if [ -f "/run/secrets/${var,,}" ]; then
                export $var=$(cat /run/secrets/${var,,})
            else
                echo "ERROR: Required environment variable $var is not set"
                exit 1
            fi
        fi
    done

    if [ ${#NARAD_JWT_SECRET} -lt 32 ]; then
        echo "ERROR: NARAD_JWT_SECRET must be at least 32 characters"
        exit 1
    fi
}

validate_env
```

---

## Health Check Configuration

### NCC Health Check

```yaml
healthcheck:
  test:
    [
      "CMD-SHELL",
      "curl -sf http://localhost:8080/api/v1/health/live || exit 1"
    ]
  interval: 30s
  timeout: 5s
  retries: 3
  start_period: 60s
```

| Parameter | Value | Rationale |
|-----------|-------|-----------|
| `interval` | 30s | Balances load with detection speed |
| `timeout` | 5s | Health checks should be fast |
| `retries` | 3 | Avoids flapping from transient issues |
| `start_period` | 60s | Allows database migrations and startup |

### PostgreSQL Health Check

```yaml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U narad -d narad"]
  interval: 10s
  timeout: 5s
  retries: 5
  start_period: 20s
```

### Redis Health Check

```yaml
healthcheck:
  test:
    [
      "CMD",
      "redis-cli",
      "--no-auth-warning",
      "-a",
      "${NARAD_REDIS_PASSWORD}",
      "ping"
    ]
  interval: 10s
  timeout: 5s
  retries: 3
```

### MinIO Health Check

```yaml
healthcheck:
  test: ["CMD", "curl", "-f", "http://localhost:9000/minio/health/live"]
  interval: 30s
  timeout: 5s
  retries: 3
  start_period: 20s
```

### Service Dependency Chain

```
narad-postgres (healthy)
    └── narad-ncc (waits for postgres, redis, minio)
narad-redis (healthy)
    └── narad-ncc
narad-minio (healthy)
    └── narad-ncc
narad-ncc (healthy)
    └── narad-agent (waits for ncc)
narad-ncc (healthy)
    └── narad-prometheus (independent, scrapes ncc metrics)
```

---

## Resource Limits

### Resource Limit Matrix

| Service | CPU Limit | CPU Reservation | Memory Limit | Memory Reservation | Rationale |
|---------|-----------|----------------|--------------|-------------------|-----------|
| narad-ncc | 4 CPUs | 2 CPUs | 8 GB | 4 GB | API handling, task scheduling, gRPC |
| narad-postgres | 2 CPUs | 1 CPU | 4 GB | 2 GB | Query execution, connections |
| narad-redis | 1 CPU | 0.5 CPU | 2 GB | 512 MB | In-memory cache, pub/sub |
| narad-minio | 2 CPUs | 1 CPU | 2 GB | 1 GB | Object storage I/O |
| narad-prometheus | 2 CPUs | 0.5 CPU | 2 GB | 512 MB | TSDB compaction, queries |
| narad-grafana | 1 CPU | 0.5 CPU | 1 GB | 256 MB | Dashboard rendering |
| narad-loki | 2 CPUs | 0.5 CPU | 2 GB | 512 MB | Log ingestion and indexing |
| narad-agent | 2 CPUs | 0.5 CPU | 2 GB | 256 MB | Task execution |

### Docker Compose Resource Syntax

```yaml
deploy:
  resources:
    limits:
      cpus: "4"
      memory: "8g"
    reservations:
      cpus: "2"
      memory: "4g"
    devices:
      - driver: nvidia
        count: 1
        capabilities: [gpu]
```

### Ulimits

```yaml
ulimits:
  nofile:
    soft: 65536
    hard: 65536
  nproc:
    soft: 32768
    hard: 32768
```

### Memory Monitoring

Set memory limits with alerts:

```yaml
# Prometheus alert rule
groups:
  - name: container_memory
    rules:
      - alert: ContainerMemoryNearLimit
        expr: |
          (container_memory_usage_bytes{name=~"narad-.*"} /
           container_spec_memory_limit_bytes{name=~"narad-.*"}) > 0.85
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Container {{ $labels.name }} memory usage > 85%"
```

---

## Logging Driver Configuration

### JSON-File Driver (Default)

```yaml
x-logging: &default-logging
  driver: json-file
  options:
    max-size: "100m"
    max-file: "5"
    compress: "true"
    tag: "narad-{{.Name}}"
```

| Option | Value | Description |
|--------|-------|-------------|
| `max-size` | 100m | Maximum size of each log file before rotation |
| `max-file` | 5 | Number of rotated log files to retain |
| `compress` | true | Compress rotated log files |
| `tag` | narad-{{.Name}} | Prefix for log entries |

### Loki Driver (Recommended for Production)

```yaml
services:
  narad-ncc:
    logging:
      driver: loki
      options:
        loki-url: "http://narad-loki:3100/loki/api/v1/push"
        loki-batch-size: "400"
        loki-retries: "3"
        loki-timeout: "10s"
        loki-external-labels: "container_name={{.Name}},environment=production,service=ncc"
        mode: non-blocking
        max-buffer-size: "4m"
```

### GELF Driver (Graylog Integration)

```yaml
services:
  narad-ncc:
    logging:
      driver: gelf
      options:
        gelf-address: "udp://graylog.example.com:12201"
        tag: "narad-ncc"
        labels: "environment,service"
        env: "NARAD_ENV"
```

### Logging Driver Comparison

| Driver | Use Case | Pros | Cons |
|--------|----------|------|------|
| `json-file` | Development, small deployments | Simple, no dependencies | Disk only, no search |
| `loki` | Production with Loki | Structured, searchable, low cost | Requires Loki service |
| `gelf` | Graylog users | Full-featured log management | Requires Graylog |
| `fluentd` | Enterprise logging pipeline | Highly flexible | Complex setup |
| `syslog` | Legacy systems | Standard protocol | Limited features |

### Application Log Output

The NCC writes structured JSON logs:

```json
{
  "level": "info",
  "ts": "2026-07-17T10:30:00.123Z",
  "caller": "api/handler.go:42",
  "msg": "Request completed",
  "method": "GET",
  "path": "/api/v1/tasks",
  "status": 200,
  "duration_ms": 45.2,
  "request_id": "abc-123-xyz",
  "user_id": "user-456"
}
```

---

## Image Tagging Strategy

### Tag Format

```
narad/ncc:<version>-<platform>-<variant>
```

### Tag Types

| Tag Pattern | Example | Mutability | Use Case |
|-------------|---------|-----------|----------|
| `latest` | `narad/ncc:latest` | Mutable | Development only (never in production) |
| `v<major>.<minor>.<patch>` | `narad/ncc:v1.2.3` | Immutable | Production pinned version |
| `v<major>.<minor>` | `narad/ncc:v1.2` | Mutable | Minor version auto-update |
| `v<major>` | `narad/ncc:v1` | Mutable | Major version auto-update |
| `<branch>-<sha>` | `narad/ncc:main-a1b2c3d` | Immutable | CI/CD per-commit images |
| `<sha>` | `narad/ncc:a1b2c3d` | Immutable | Exact build reference |
| `dev` | `narad/ncc:dev` | Mutable | Nightly development builds |
| `alpine` | `narad/ncc:v1.2.3-alpine` | Immutable | Alpine-based variant |
| `slim` | `narad/ncc:v1.2.3-slim` | Immutable | Minimal image variant |

### Multi-Architecture Tags

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  --tag narad/ncc:v1.0.0 \
  --tag narad/ncc:latest \
  --push \
  .
```

Supports:
- `linux/amd64` (x86_64)
- `linux/arm64` (ARM64 / Graviton / Apple Silicon)

### Release Pipeline

```
git tag v1.0.0
  └── CI triggers build
       └── Builds multiplatform images
            └── Tags: v1.0.0, v1.0, v1
                 └── Pushes to registries (Docker Hub, ECR, GCR)
                      └── Updates Helm chart with new version
                           └── Creates GitHub Release
```

### Image Provenance (SBOM + Attestation)

```bash
docker buildx build \
  --attest type=sbom,generator=syft \
  --attest type=provenance,mode=max \
  --provenance=true \
  --sbom=true \
  -t narad/ncc:v1.0.0 \
  .
```

---

## CI/CD Build Pipeline Overview

### Pipeline Stages

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│  Source  │───▶│   Test   │───▶│  Build   │───▶│  Publish │───▶│  Deploy  │
│  (Git)   │    │  (CI)    │    │  (Docker)│    │ (Registry│    │  (CD)    │
└──────────┘    └──────────┘    └──────────┘    └──────────┘    └──────────┘
```

### GitHub Actions Workflow

```yaml
name: Build and Publish Docker Images

on:
  push:
    branches: [main, develop]
    tags: ["v*"]
  pull_request:
    branches: [main]

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: narad/ncc

jobs:
  test:
    name: Test
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - run: go test -race -coverprofile=coverage.out ./...
      - run: go vet ./...
      - name: SonarQube Scan
        uses: sonarsource/sonarqube-scan-action@v2
        env:
          SONAR_TOKEN: ${{ secrets.SONAR_TOKEN }}

  build:
    name: Build and Push
    needs: test
    runs-on: ubuntu-24.04
    permissions:
      contents: read
      packages: write
      id-token: write
      attestations: write

    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: Set up QEMU
        uses: docker/setup-qemu-action@v3

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Login to GitHub Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Docker Metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=ref,event=branch
            type=ref,event=pr
            type=semver,pattern={{version}}
            type=semver,pattern={{major}}.{{minor}}
            type=semver,pattern={{major}}
            type=sha,prefix=,format=short
            type=raw,value=latest,enable={{is_default_branch}}

      - name: Build and Push NCC
        uses: docker/build-push-action@v6
        with:
          context: .
          file: ./Dockerfile.ncc
          platforms: linux/amd64,linux/arm64
          push: ${{ github.event_name != 'pull_request' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
          build-args: |
            VERSION=${{ steps.meta.outputs.version }}
            COMMIT=${{ github.sha }}
            BUILD_DATE=${{ github.event.head_commit.timestamp }}

      - name: Build and Push Agent
        uses: docker/build-push-action@v6
        with:
          context: .
          file: ./Dockerfile.agent
          platforms: linux/amd64,linux/arm64
          push: ${{ github.event_name != 'pull_request' }}
          tags: |
            ${{ env.REGISTRY }}/narad/agent:${{ steps.meta.outputs.version }}
            ${{ env.REGISTRY }}/narad/agent:latest
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

      - name: Run Trivy Vulnerability Scan
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ steps.meta.outputs.version }}
          format: sarif
          output: trivy-results.sarif
          severity: CRITICAL,HIGH
        continue-on-error: true

      - name: SBOM Generation
        uses: anchore/sbom-action@v0
        with:
          image: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ steps.meta.outputs.version }}

      - name: Sign Images (Cosign)
        if: startsWith(github.ref, 'refs/tags/v')
        uses: sigstore/cosign-installer@v3
        with:
          cosign-release: v2.4.0
        run: |
          cosign sign --yes \
            ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}@${{ steps.build.outputs.digest }}

  deploy-dev:
    name: Deploy to Development
    needs: build
    if: github.ref == 'refs/heads/main'
    runs-on: ubuntu-24.04
    environment: development
    steps:
      - uses: actions/checkout@v4
      - name: Update Helm values
        run: |
          yq -i ".ncc.image.tag = \"${{ github.sha }}\"" charts/narad/values-dev.yaml
      - name: Deploy
        run: |
          helm upgrade --install narad ./charts/narad \
            -f charts/narad/values-dev.yaml \
            --namespace narad-dev --create-namespace

  deploy-staging:
    name: Deploy to Staging
    needs: build
    if: startsWith(github.ref, 'refs/tags/v') && !contains(github.ref, 'rc')
    runs-on: ubuntu-24.04
    environment: staging
    steps:
      - name: Deploy to Staging
        run: |
          helm upgrade --install narad ./charts/narad \
            -f charts/narad/values-staging.yaml \
            --set ncc.image.tag=${{ steps.meta.outputs.version }} \
            --namespace narad-staging --create-namespace

  deploy-production:
    name: Deploy to Production
    needs: deploy-staging
    if: startsWith(github.ref, 'refs/tags/v')
    runs-on: ubuntu-24.04
    environment: production
    steps:
      - name: Deploy to Production (Canary)
        run: |
          helm upgrade --install narad ./charts/narad \
            -f charts/narad/values-prod.yaml \
            --set ncc.image.tag=${{ steps.meta.outputs.version }} \
            --namespace narad-prod --create-namespace \
            --set ncc.canary.enabled=true \
            --set ncc.canary.weight=10
      - name: Wait for Canary Validation
        run: sleep 600
      - name: Full Production Rollout
        run: |
          helm upgrade --install narad ./charts/narad \
            -f charts/narad/values-prod.yaml \
            --set ncc.image.tag=${{ steps.meta.outputs.version }} \
            --namespace narad-prod \
            --set ncc.canary.enabled=false
```

### Build Pipeline Triggers

| Trigger | Action | Environment |
|---------|--------|-------------|
| Pull Request to `main` | Build + Test + Scan (no push) | CI only |
| Push to `main` | Build + Push `:latest` + Deploy to Dev | Development |
| Push to `develop` | Build + Push `:dev` | - |
| Git Tag `v*` | Build + Push versioned + Deploy to Staging | Staging |
| Git Tag `v*` (approved) | Deploy to Production | Production |

### Image Scanning

| Scanner | Stage | Purpose |
|---------|-------|---------|
| Trivy | Build | Container vulnerability scanning (CVE) |
| SonarQube | Test | SAST (Static Application Security Testing) |
| Syft | Build | SBOM (Software Bill of Materials) generation |
| Cosign | Publish | Image signing and attestation |
| Dockle | Build | Dockerfile best practice linting |
| Hadolint | Pre-build | Dockerfile linting |

### Registry Configuration

```yaml
# Production registries
registries:
  - name: ghcr.io
    url: ghcr.io/narad
    use_case: "Internal development and staging"
  - name: docker.io
    url: docker.io/narad
    use_case: "Public distribution"
  - name: ecr
    url: <account-id>.dkr.ecr.<region>.amazonaws.com/narad
    use_case: "AWS production deployments"
  - name: acr
    url: narad.azurecr.io
    use_case: "Azure production deployments"
```
