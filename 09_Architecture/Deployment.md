# Narad Deployment Guide

## Table of Contents

1. [System Requirements](#system-requirements)
2. [Installation Methods](#installation-methods)
3. [Docker Compose Setup](#docker-compose-setup)
4. [Kubernetes Deployment](#kubernetes-deployment)
5. [Bare Metal Installation](#bare-metal-installation)
6. [Environment Variables Reference](#environment-variables-reference)
7. [Configuration File Reference](#configuration-file-reference)
8. [Post-Installation Verification](#post-installation-verification)
9. [Health Endpoint Verification](#health-endpoint-verification)
10. [Firewall Requirements](#firewall-requirements)
11. [OS Support](#os-support)

---

## System Requirements

### Narad Control Center (NCC)

| Resource | Minimum | Recommended |
|----------|---------|-------------|
| **CPU** | 4 vCPUs (x86_64) | 8 vCPUs (x86_64) |
| **RAM** | 8 GB | 16 GB |
| **Disk** | 50 GB SSD | 100 GB NVMe SSD |
| **Network** | 1 Gbps | 10 Gbps |
| **OS** | Ubuntu 22.04 LTS / RHEL 9 / Rocky Linux 9 | Ubuntu 24.04 LTS |
| **Database** | PostgreSQL 15+ | PostgreSQL 16+ (dedicated instance) |
| **Cache** | Redis 7+ | Redis 7+ (cluster mode) |

### Narad Agent

| Resource | Minimum | Recommended |
|----------|---------|-------------|
| **CPU** | 1 vCPU (x86_64 or ARM64) | 2 vCPUs |
| **RAM** | 512 MB | 2 GB |
| **Disk** | 5 GB | 20 GB SSD |
| **Network** | 100 Mbps | 1 Gbps |
| **OS** | Linux (Ubuntu 20.04+, RHEL 8+, Debian 11+) | Ubuntu 24.04 LTS |
| **OS (Windows)** | Windows Server 2019 / Windows 10 21H2+ | Windows Server 2022 / Windows 11 |

### Database (External PostgreSQL)

| Resource | Minimum | Recommended |
|----------|---------|-------------|
| **CPU** | 2 vCPUs | 4 vCPUs |
| **RAM** | 4 GB | 8 GB |
| **Disk** | 100 GB SSD | 500 GB NVMe SSD (with IOPS provisioning) |
| **Version** | PostgreSQL 15 | PostgreSQL 16 |

---

## Installation Methods

Narad supports three primary deployment methods:

| Method | Use Case | Complexity |
|--------|----------|------------|
| **Docker Compose** | Development, small-scale production, PoC | Low |
| **Kubernetes (Helm)** | Production, multi-node, auto-scaling | Medium |
| **Bare Metal** | Air-gapped environments, custom infrastructure | High |

---

## Docker Compose Setup

### Prerequisites

- Docker Engine 24.0+
- Docker Compose v2.20+
- Git

### Quick Start

```bash
git clone https://github.com/narad/narad-deployment.git
cd narad-deployment/docker

cp .env.example .env
nano .env

docker compose up -d
```

### Docker Compose Service Architecture

The Docker Compose stack includes the following services:

| Service | Container Name | Port | Description |
|---------|---------------|------|-------------|
| `narad-ncc` | narad-ncc | 8080, 8443 | Narad Control Center API and UI |
| `narad-postgres` | narad-db | 5432 | PostgreSQL database |
| `narad-redis` | narad-cache | 6379 | Redis cache and message broker |
| `narad-minio` | narad-storage | 9000, 9001 | S3-compatible object storage (artifacts, logs) |
| `narad-prometheus` | narad-metrics | 9090 | Metrics collection |
| `narad-grafana` | narad-dashboards | 3000 | Monitoring dashboards |

### Volume Mounts

| Volume | Mount Path | Purpose |
|--------|-----------|---------|
| `narad_postgres_data` | `/var/lib/postgresql/data` | Database persistence |
| `narad_redis_data` | `/data` | Redis persistence |
| `narad_minio_data` | `/data` | Object storage persistence |
| `narad_ncc_config` | `/etc/narad` | NCC configuration files |
| `narad_ncc_logs` | `/var/log/narad` | NCC application logs |
| `narad_certs` | `/etc/narad/certs` | TLS certificates |

### Network Configuration

```yaml
networks:
  narad-backend:
    driver: bridge
    internal: true
    ipam:
      config:
        - subnet: 172.20.0.0/16
  narad-frontend:
    driver: bridge
    ipam:
      config:
        - subnet: 172.21.0.0/16
```

- `narad-backend`: Internal network for inter-service communication (PostgreSQL, Redis, MinIO). Not exposed to host.
- `narad-frontend`: External-facing network for NCC, Prometheus, Grafana.

### Health Checks

Each service includes Docker health checks:

| Service | Health Check Type | Interval | Timeout | Retries |
|---------|------------------|----------|---------|---------|
| narad-ncc | HTTP GET `/api/v1/health` | 30s | 5s | 3 |
| narad-postgres | `pg_isready -U narad` | 10s | 5s | 5 |
| narad-redis | `redis-cli ping` | 10s | 5s | 3 |
| narad-minio | HTTP GET `/minio/health/live` | 30s | 5s | 3 |

### Resource Limits

```yaml
narad-ncc:
  deploy:
    resources:
      limits:
        cpus: '4'
        memory: '8g'
      reservations:
        cpus: '2'
        memory: '4g'

narad-postgres:
  deploy:
    resources:
      limits:
        cpus: '2'
        memory: '4g'
      reservations:
        cpus: '1'
        memory: '2g'

narad-redis:
  deploy:
    resources:
      limits:
        cpus: '1'
        memory: '2g'
      reservations:
        cpus: '0.5'
        memory: '512m'
```

### Logging Configuration

```yaml
logging:
  driver: "json-file"
  options:
    max-size: "100m"
    max-file: "10"
    compress: "true"
    tag: "narad-{{.Name}}"
```

### Starting and Stopping

```bash
docker compose up -d

docker compose ps

docker compose logs -f narad-ncc

docker compose down

docker compose down -v
```

---

## Kubernetes Deployment

### Helm Chart Overview

The Narad Helm chart (`narad-helm`) is hosted in a Helm repository and supports the following structure:

```
narad-helm/
├── Chart.yaml
├── values.yaml
├── values-prod.yaml
├── values-staging.yaml
├── templates/
│   ├── ncc/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── ingress.yaml
│   │   ├── configmap.yaml
│   │   ├── secrets.yaml
│   │   ├── hpa.yaml
│   │   ├── pdb.yaml
│   │   └── serviceaccount.yaml
│   ├── postgres/
│   │   ├── statefulset.yaml
│   │   ├── service.yaml
│   │   └── configmap.yaml
│   ├── redis/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── configmap.yaml
│   ├── agent/
│   │   ├── daemonset.yaml
│   │   └── deployment.yaml
│   ├── monitoring/
│   │   ├── servicemonitor.yaml
│   │   └── prometheusrule.yaml
│   ├── ingress.yaml
│   └── _helpers.tpl
└── crds/
    └── narad-agent-crd.yaml
```

### Installation Commands

```bash
helm repo add narad https://charts.narad.io
helm repo update

helm upgrade --install narad narad/narad-helm \
  --namespace narad \
  --create-namespace \
  --values values-prod.yaml \
  --set ncc.replicas=3 \
  --set global.domain=narad.example.com \
  --timeout 10m
```

### Key Kubernetes Manifests

#### NCC Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: narad-ncc
  namespace: narad
  labels:
    app: narad
    component: ncc
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: narad
      component: ncc
  template:
    metadata:
      labels:
        app: narad
        component: ncc
    spec:
      serviceAccountName: narad-ncc
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
      containers:
        - name: ncc
          image: "narad/ncc:{{ .Chart.AppVersion }}"
          imagePullPolicy: IfNotPresent
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP
            - name: https
              containerPort: 8443
              protocol: TCP
            - name: agent-grpc
              containerPort: 9090
              protocol: TCP
          envFrom:
            - configMapRef:
                name: narad-ncc-config
            - secretRef:
                name: narad-ncc-secrets
          resources:
            requests:
              cpu: "2"
              memory: "4Gi"
            limits:
              cpu: "4"
              memory: "8Gi"
          livenessProbe:
            httpGet:
              path: /api/v1/health
              port: 8080
            initialDelaySeconds: 30
            periodSeconds: 10
            timeoutSeconds: 5
            failureThreshold: 3
          readinessProbe:
            httpGet:
              path: /api/v1/health/ready
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 5
            timeoutSeconds: 3
            failureThreshold: 3
          volumeMounts:
            - name: config
              mountPath: /etc/narad
              readOnly: true
            - name: logs
              mountPath: /var/log/narad
      volumes:
        - name: config
          configMap:
            name: narad-ncc-files
        - name: logs
          emptyDir: {}
```

#### HPA (Horizontal Pod Autoscaler)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: narad-ncc-hpa
  namespace: narad
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: narad-ncc
  minReplicas: 3
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
        - type: Percent
          value: 50
          periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 60
      policies:
        - type: Percent
          value: 100
          periodSeconds: 30
```

#### Agent DaemonSet

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: narad-agent
  namespace: narad
  labels:
    app: narad
    component: agent
spec:
  selector:
    matchLabels:
      app: narad
      component: agent
  template:
    metadata:
      labels:
        app: narad
        component: agent
    spec:
      hostNetwork: false
      hostPID: false
      containers:
        - name: agent
          image: "narad/agent:{{ .Chart.AppVersion }}"
          securityContext:
            privileged: false
            capabilities:
              add: ["NET_BIND_SERVICE", "SYS_PTRACE"]
          env:
            - name: NCC_ENDPOINT
              value: "narad-ncc.narad.svc.cluster.local:9090"
            - name: AGENT_TOKEN
              valueFrom:
                secretKeyRef:
                  name: narad-agent-secrets
                  key: token
            - name: NODE_NAME
              valueFrom:
                fieldRef:
                  fieldPath: spec.nodeName
          resources:
            requests:
              cpu: "200m"
              memory: "256Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          volumeMounts:
            - name: docker-sock
              mountPath: /var/run/docker.sock
              readOnly: true
            - name: agent-config
              mountPath: /etc/narad-agent
      volumes:
        - name: docker-sock
          hostPath:
            path: /var/run/docker.sock
        - name: agent-config
          configMap:
            name: narad-agent-config
```

#### Priority Classes and PDB

```yaml
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: narad-high-priority
value: 1000000
globalDefault: false
description: "Priority class for Narad NCC critical pods"
---
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: narad-ncc-pdb
  namespace: narad
spec:
  minAvailable: 2
  selector:
    matchLabels:
      app: narad
      component: ncc
```

#### Network Policy

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: narad-ncc-network-policy
  namespace: narad
spec:
  podSelector:
    matchLabels:
      app: narad
      component: ncc
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: ingress-nginx
      ports:
        - protocol: TCP
          port: 8080
        - protocol: TCP
          port: 8443
    - from:
        - podSelector:
            matchLabels:
              app: narad
              component: agent
      ports:
        - protocol: TCP
          port: 9090
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: narad
              component: postgres
      ports:
        - protocol: TCP
          port: 5432
    - to:
        - podSelector:
            matchLabels:
              app: narad
              component: redis
      ports:
        - protocol: TCP
          port: 6379
```

---

## Bare Metal Installation

### Prerequisites

- Ubuntu 22.04 LTS (or equivalent RHEL 9)
- Root or sudo access
- OpenSSL 3.0+
- Systemd

### Step 1: Install System Dependencies

```bash
sudo apt-get update
sudo apt-get install -y \
  curl wget gnupg lsb-release ca-certificates \
  build-essential libssl-dev zlib1g-dev \
  libreadline-dev libpq-dev \
  postgresql-16 postgresql-client-16 \
  redis-server \
  nginx certbot python3-certbot-nginx
```

### Step 2: Create Narad System User

```bash
sudo useradd --system --no-create-home --shell /bin/false narad
sudo groupadd --system narad
sudo usermod -a -G narad narad
```

### Step 3: Create Directory Structure

```bash
sudo mkdir -p /opt/narad/{bin,config,certs,logs,data}
sudo mkdir -p /etc/narad
sudo mkdir -p /var/log/narad
sudo chown -R narad:narad /opt/narad /var/log/narad
sudo chmod 750 /opt/narad /var/log/narad
```

### Step 4: Download and Install Binaries

```bash
NARAD_VERSION="1.0.0"
ARCH="amd64"

curl -LO "https://releases.narad.io/${NARAD_VERSION}/narad-ncc-${NARAD_VERSION}-linux-${ARCH}.tar.gz"
curl -LO "https://releases.narad.io/${NARAD_VERSION}/narad-agent-${NARAD_VERSION}-linux-${ARCH}.tar.gz"

tar -xzf narad-ncc-${NARAD_VERSION}-linux-${ARCH}.tar.gz -C /opt/narad/bin/
tar -xzf narad-agent-${NARAD_VERSION}-linux-${ARCH}.tar.gz -C /opt/narad/bin/

chmod +x /opt/narad/bin/narad-ncc /opt/narad/bin/narad-agent
```

### Step 5: Configure PostgreSQL

```bash
sudo -u postgres psql <<EOF
CREATE USER narad WITH PASSWORD '${NARAD_DB_PASSWORD}' CREATEDB;
CREATE DATABASE narad OWNER narad ENCODING 'UTF8' LC_COLLATE 'en_US.UTF-8' LC_CTYPE 'en_US.UTF-8';
GRANT ALL PRIVILEGES ON DATABASE narad TO narad;
\c narad
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";
EOF
```

### Step 6: Configure Redis

Edit `/etc/redis/redis.conf`:

```conf
bind 127.0.0.1
port 6379
requirepass ${REDIS_PASSWORD}
maxmemory 512mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
dir /var/lib/redis
logfile /var/log/redis/redis-server.log
```

```bash
sudo systemctl enable redis-server
sudo systemctl restart redis-server
```

### Step 7: Create narad.yaml Configuration

Place at `/etc/narad/narad.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  tls_port: 8443
  grpc_port: 9090
  read_timeout: 30s
  write_timeout: 60s
  max_header_bytes: 1048576

database:
  host: "127.0.0.1"
  port: 5432
  name: "narad"
  user: "narad"
  password_env: "NARAD_DB_PASSWORD"
  ssl_mode: "require"
  max_open_conns: 100
  max_idle_conns: 10
  conn_max_lifetime: 3600s
  log_level: "warn"

redis:
  host: "127.0.0.1"
  port: 6379
  password_env: "REDIS_PASSWORD"
  db: 0
  pool_size: 50
  min_idle_conns: 10
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s

auth:
  jwt:
    secret_env: "NARAD_JWT_SECRET"
    access_token_ttl: 15m
    refresh_token_ttl: 24h
    issuer: "narad"

logging:
  level: "info"
  format: "json"
  output: "/var/log/narad/ncc.log"
  max_size: 100
  max_backups: 10
  max_age: 30
  compress: true

agent:
  heartbeat_interval: 30s
  heartbeat_timeout: 90s
  reconnect_backoff: 5s
  max_reconnect_attempts: 10

tasks:
  max_concurrent: 20
  default_timeout: 3600s
  cleanup_interval: 3600s
  retry_max_attempts: 3
  retry_backoff_base: 5s
  retry_backoff_max: 300s

monitoring:
  metrics:
    enabled: true
    path: "/metrics"
    port: 9091
  tracing:
    enabled: false
    endpoint: ""

tls:
  enabled: true
  cert_file: "/etc/narad/certs/server.crt"
  key_file: "/etc/narad/certs/server.key"
  min_version: "1.2"
  cipher_suites:
    - "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"
    - "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"

rate_limit:
  enabled: true
  requests_per_second: 1000
  burst: 2000

cors:
  allowed_origins:
    - "https://narad.example.com"
  allowed_methods:
    - "GET"
    - "POST"
    - "PUT"
    - "PATCH"
    - "DELETE"
  allowed_headers:
    - "Authorization"
    - "Content-Type"
    - "X-Request-ID"
  max_age: 3600s
```

### Step 8: Create Systemd Service

Create `/etc/systemd/system/narad-ncc.service`:

```ini
[Unit]
Description=Narad Control Center
Documentation=https://docs.narad.io
After=network-online.target postgresql.service redis-server.service
Wants=network-online.target
Requires=postgresql.service redis-server.service

[Service]
Type=simple
User=narad
Group=narad
ExecStart=/opt/narad/bin/narad-ncc --config /etc/narad/narad.yaml
ExecReload=/bin/kill -HUP $MAINPID
Restart=always
RestartSec=10
TimeoutStopSec=30
KillMode=mixed
KillSignal=SIGTERM

EnvironmentFile=/etc/narad/environment

LimitNOFILE=65536
LimitNPROC=32768
LimitCORE=infinity
MemoryMax=8G
CPUQuota=400%
TasksMax=512

NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ReadOnlyPaths=/
ReadWritePaths=/opt/narad/data /var/log/narad

[Install]
WantedBy=multi-user.target
```

### Step 9: Create Environment File

Create `/etc/narad/environment`:

```ini
NARAD_DB_PASSWORD=<database-password>
REDIS_PASSWORD=<redis-password>
NARAD_JWT_SECRET=<random-64-char-string>
NARAD_ENCRYPTION_KEY=<random-32-byte-base64>
```

Set permissions:

```bash
sudo chmod 600 /etc/narad/environment
sudo chown narad:narad /etc/narad/environment
```

### Step 10: Configure TLS Certificates

```bash
sudo certbot certonly --standalone \
  -d narad.example.com \
  --email admin@example.com \
  --agree-tos \
  --non-interactive

sudo cp /etc/letsencrypt/live/narad.example.com/fullchain.pem /etc/narad/certs/server.crt
sudo cp /etc/letsencrypt/live/narad.example.com/privkey.pem /etc/narad/certs/server.key
sudo chown narad:narad /etc/narad/certs/*.pem
sudo chmod 600 /etc/narad/certs/server.key
```

### Step 11: Start Services

```bash
sudo systemctl daemon-reload
sudo systemctl enable narad-ncc
sudo systemctl start narad-ncc
sudo systemctl status narad-ncc
```

### Step 12: Configure Nginx Reverse Proxy

Create `/etc/nginx/sites-available/narad`:

```nginx
upstream narad_backend {
    least_conn;
    server 127.0.0.1:8080 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name narad.example.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name narad.example.com;

    ssl_certificate /etc/letsencrypt/live/narad.example.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/narad.example.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    client_max_body_size 100m;
    proxy_read_timeout 300s;
    proxy_send_timeout 300s;

    location / {
        proxy_pass http://narad_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Request-ID $request_id;
    }

    location /api/v1/agents/ws {
        proxy_pass http://narad_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 86400s;
    }
}
```

```bash
sudo ln -s /etc/nginx/sites-available/narad /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

---

## Environment Variables Reference

### Core Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_ENV` | No | `production` | Environment: `development`, `staging`, `production` |
| `NARAD_LOG_LEVEL` | No | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `NARAD_LOG_FORMAT` | No | `json` | Log format: `json`, `text` |

### Database

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_DB_HOST` | Yes | - | PostgreSQL host |
| `NARAD_DB_PORT` | No | `5432` | PostgreSQL port |
| `NARAD_DB_NAME` | Yes | - | Database name |
| `NARAD_DB_USER` | Yes | - | Database user |
| `NARAD_DB_PASSWORD` | Yes | - | Database password |
| `NARAD_DB_SSLMODE` | No | `require` | SSL mode: `disable`, `require`, `verify-ca`, `verify-full` |
| `NARAD_DB_MAX_OPEN_CONNS` | No | `100` | Maximum open connections |
| `NARAD_DB_MAX_IDLE_CONNS` | No | `10` | Maximum idle connections |
| `NARAD_DB_CONN_MAX_LIFETIME` | No | `3600` | Connection max lifetime (seconds) |

### Redis

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_REDIS_HOST` | Yes | - | Redis host |
| `NARAD_REDIS_PORT` | No | `6379` | Redis port |
| `NARAD_REDIS_PASSWORD` | No | - | Redis password |
| `NARAD_REDIS_DB` | No | `0` | Redis database number |
| `NARAD_REDIS_POOL_SIZE` | No | `50` | Connection pool size |

### Authentication & Security

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_JWT_SECRET` | Yes | - | JWT signing secret (min 32 chars) |
| `NARAD_JWT_ACCESS_TTL` | No | `15m` | Access token TTL |
| `NARAD_JWT_REFRESH_TTL` | No | `24h` | Refresh token TTL |
| `NARAD_ENCRYPTION_KEY` | Yes | - | AES-256 encryption key (base64-encoded) |
| `NARAD_BCRYPT_COST` | No | `12` | Bcrypt hashing cost |
| `NARAD_RATE_LIMIT_RPS` | No | `1000` | Rate limit requests per second |
| `NARAD_RATE_LIMIT_BURST` | No | `2000` | Rate limit burst |

### TLS

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_TLS_ENABLED` | No | `true` | Enable TLS |
| `NARAD_TLS_CERT_FILE` | Yes* | - | TLS certificate path (*if TLS enabled) |
| `NARAD_TLS_KEY_FILE` | Yes* | - | TLS key path (*if TLS enabled) |
| `NARAD_TLS_MIN_VERSION` | No | `1.2` | Minimum TLS version |

### Agent Communication

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `NARAD_AGENT_GRPC_PORT` | No | `9090` | gRPC port for agent connections |
| `NARAD_AGENT_HEARTBEAT_INTERVAL` | No | `30s` | Agent heartbeat interval |
| `NARAD_AGENT_HEARTBEAT_TIMEOUT` | No | `90s` | Agent heartbeat timeout |
| `NARAD_AGENT_TOKEN_SECRET` | Yes | - | Shared secret for agent authentication |

---

## Configuration File Reference (narad.yaml)

See the [full example](#step-7-create-naradyaml-configuration) in the bare metal installation section above.

Key configuration sections:

| Section | Description |
|---------|-------------|
| `server` | HTTP/gRPC server settings |
| `database` | PostgreSQL connection parameters |
| `redis` | Redis connection parameters |
| `auth` | JWT and authentication settings |
| `logging` | Log output configuration |
| `agent` | Agent heartbeat and timeouts |
| `tasks` | Task execution limits and retries |
| `monitoring` | Metrics and tracing endpoints |
| `tls` | TLS certificate configuration |
| `rate_limit` | API rate limiting |
| `cors` | Cross-Origin Resource Sharing settings |

---

## Post-Installation Verification

### Verification Checklist

| # | Check | Command/Method | Expected Result |
|---|-------|---------------|-----------------|
| 1 | Service status | `systemctl status narad-ncc` | `active (running)` |
| 2 | Port binding | `ss -tlnp \| grep 8080` | Port 8080 listening |
| 3 | Database connectivity | `psql -U narad -h 127.0.0.1 -d narad -c "SELECT 1"` | Returns `1` |
| 4 | Redis connectivity | `redis-cli -a $REDIS_PASSWORD ping` | `PONG` |
| 5 | NCC API accessible | `curl -k https://localhost:8443/api/v1/health` | `{"status":"healthy"}` |
| 6 | Agent registration | Via NCC UI: Agents > Register | Agent appears in list |
| 7 | Task execution | Via NCC UI: Tasks > Run | Task completes successfully |
| 8 | Log output | `tail -f /var/log/narad/ncc.log` | Logs with expected format |
| 9 | TLS valid | `openssl s_client -connect narad.example.com:443` | TLS 1.2/1.3 handshake OK |
| 10 | Metrics endpoint | `curl http://localhost:9091/metrics` | Prometheus metrics output |

### Docker Compose Verification

```bash
docker compose ps

docker compose exec narad-ncc curl -s http://localhost:8080/api/v1/health

docker compose logs --tail=50 narad-ncc
```

### Kubernetes Verification

```bash
kubectl get pods -n narad -o wide

kubectl get svc -n narad

kubectl logs -n narad deployment/narad-ncc --tail=50

kubectl port-forward -n narad svc/narad-ncc 8080:8080
curl -s http://localhost:8080/api/v1/health

kubectl describe ingress -n narad
```

---

## Health Endpoint Verification

### Endpoints

| Endpoint | Port | Description |
|----------|------|-------------|
| `GET /api/v1/health` | 8080 | Overall service health |
| `GET /api/v1/health/ready` | 8080 | Readiness probe (includes dependency checks) |
| `GET /api/v1/health/live` | 8080 | Liveness probe (basic process check) |
| `GET /metrics` | 9091 | Prometheus metrics endpoint |
| `GET /api/v1/health/deep` | 8080 | Deep health check (database, Redis, agents) |

### Expected Responses

**Liveness** (`/api/v1/health/live`):
```json
{
  "status": "alive",
  "timestamp": "2026-07-17T10:30:00Z"
}
```

**Readiness** (`/api/v1/health/ready`):
```json
{
  "status": "ready",
  "timestamp": "2026-07-17T10:30:00Z",
  "checks": {
    "database": "ok",
    "redis": "ok",
    "disk_space": "ok",
    "memory": "ok"
  }
}
```

**Deep Health** (`/api/v1/health/deep`):
```json
{
  "status": "healthy",
  "timestamp": "2026-07-17T10:30:00Z",
  "uptime_seconds": 86400,
  "version": "1.0.0",
  "checks": {
    "database": {
      "status": "ok",
      "latency_ms": 2.3
    },
    "redis": {
      "status": "ok",
      "latency_ms": 0.8
    },
    "agents_connected": {
      "status": "ok",
      "count": 42,
      "threshold": 1
    },
    "disk_usage_percent": {
      "status": "ok",
      "value": 45.2
    },
    "memory_usage_percent": {
      "status": "ok",
      "value": 62.1
    },
    "goroutines": {
      "status": "ok",
      "count": 156
    }
  }
}
```

### Health Check Script

```bash
#!/bin/bash
set -euo pipefail

NCC_URL="${NCC_URL:-https://localhost:8443}"
TIMEOUT=5

check_health() {
    local endpoint=$1
    local description=$2

    response=$(curl -sk --max-time "$TIMEOUT" -w "\n%{http_code}" "$NCC_URL$endpoint" 2>/dev/null)
    http_code=$(echo "$response" | tail -1)
    body=$(echo "$response" | sed '$d')

    if [ "$http_code" -eq 200 ]; then
        echo "PASS: $description (HTTP $http_code)"
        echo "  Response: $body"
    else
        echo "FAIL: $description (HTTP $http_code)"
        exit 1
    fi
}

echo "=== Narad Health Verification ==="
check_health "/api/v1/health/live" "Liveness Check"
check_health "/api/v1/health/ready" "Readiness Check"
check_health "/api/v1/health/deep" "Deep Health Check"
check_health "/metrics" "Metrics Endpoint"
echo "=== All checks passed ==="
```

---

## Firewall Requirements

### Inbound Rules (NCC Server)

| Port | Protocol | Source | Destination | Purpose |
|------|----------|--------|-------------|---------|
| 22 | TCP | Admin CIDR | NCC server | SSH administration |
| 443 | TCP | 0.0.0.0/0 | NCC server | HTTPS (NCC UI and API) |
| 9090 | TCP | Agent subnets | NCC server | Agent gRPC connections |
| 8443 | TCP | (optional) | NCC server | Direct TLS (if no reverse proxy) |

### Inbound Rules (Agent Nodes)

| Port | Protocol | Source | Destination | Purpose |
|------|----------|--------|-------------|---------|
| 22 | TCP | Admin CIDR | Agent nodes | SSH administration |

### Outbound Rules (NCC Server)

| Port | Protocol | Source | Destination | Purpose |
|------|----------|--------|-------------|---------|
| 5432 | TCP | NCC server | PostgreSQL host | Database connection |
| 6379 | TCP | NCC server | Redis host | Cache connection |
| 443 | TCP | NCC server | 0.0.0.0/0 | External API calls, updates |
| 587 | TCP | NCC server | SMTP server | Email notifications |
| 53 | TCP/UDP | NCC server | DNS server | DNS resolution |

### Outbound Rules (Agent Nodes)

| Port | Protocol | Source | Destination | Purpose |
|------|----------|--------|-------------|---------|
| 9090 | TCP | Agent nodes | NCC server | Agent gRPC connection to NCC |
| 443 | TCP | Agent nodes | 0.0.0.0/0 | Artifact downloads |
| 53 | TCP/UDP | Agent nodes | DNS server | DNS resolution |

### iptables Example

```bash
sudo iptables -A INPUT -p tcp --dport 22 -s 10.0.0.0/8 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 443 -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 9090 -s 10.1.0.0/16 -j ACCEPT
sudo iptables -A INPUT -m state --state ESTABLISHED,RELATED -j ACCEPT
sudo iptables -A INPUT -j DROP

sudo iptables -A OUTPUT -p tcp --dport 5432 -d <postgres_host> -j ACCEPT
sudo iptables -A OUTPUT -p tcp --dport 6379 -d <redis_host> -j ACCEPT
sudo iptables -A OUTPUT -p tcp --dport 443 -j ACCEPT
sudo iptables -A OUTPUT -p udp --dport 53 -j ACCEPT
sudo iptables -A OUTPUT -m state --state ESTABLISHED,RELATED -j ACCEPT
sudo iptables -A OUTPUT -j DROP
```

### Security Group Rules (AWS Example)

```json
{
  "NCCSecurityGroup": {
    "Ingress": [
      {"Port": 443, "Protocol": "tcp", "Source": "0.0.0.0/0", "Description": "HTTPS API"},
      {"Port": 9090, "Protocol": "tcp", "Source": "sg-agent-nodes", "Description": "Agent gRPC"},
      {"Port": 22, "Protocol": "tcp", "Source": "sg-bastion", "Description": "SSH"}
    ],
    "Egress": [
      {"Port": 5432, "Protocol": "tcp", "Destination": "sg-database", "Description": "PostgreSQL"},
      {"Port": 6379, "Protocol": "tcp", "Destination": "sg-redis", "Description": "Redis"},
      {"Port": 443, "Protocol": "tcp", "Destination": "0.0.0.0/0", "Description": "Outbound HTTPS"}
    ]
  }
}
```

---

## OS Support

### Linux (Primary)

| Distribution | Version | NCC Support | Agent Support | Notes |
|-------------|---------|-------------|---------------|-------|
| Ubuntu | 22.04 LTS | Full | Full | Primary supported OS |
| Ubuntu | 24.04 LTS | Full | Full | Recommended |
| Ubuntu | 20.04 LTS | Limited | Full | EOL for NCC: 2025-04 |
| RHEL | 9.x | Full | Full | SELinux supported |
| RHEL | 8.x | Full | Full | |
| Rocky Linux | 9.x | Full | Full | RHEL-compatible |
| Rocky Linux | 8.x | Full | Full | RHEL-compatible |
| AlmaLinux | 9.x | Full | Full | RHEL-compatible |
| Debian | 12 (Bookworm) | Full | Full | |
| Debian | 11 (Bullseye) | Full | Full | |
| Amazon Linux | 2023 | Full | Full | AWS-optimized |
| Amazon Linux | 2 | Limited | Full | |
| SUSE Linux Enterprise | 15 SP5+ | Supported | Supported | |
| Flatcar Container Linux | Stable | - | Full | Agent via container only |
| Fedora CoreOS | Stable | - | Full | Agent via container only |

### Windows (Agent Support)

| Edition | Version | Architecture | Agent Support |
|---------|---------|-------------|---------------|
| Windows Server | 2025 | x86_64 | Full |
| Windows Server | 2022 | x86_64 | Full |
| Windows Server | 2019 | x86_64 | Full |
| Windows 11 | 23H2+ | x86_64, ARM64 | Full |
| Windows 10 | 22H2 | x86_64 | Full |
| Windows 10 | 21H2 | x86_64 | Limited (EOL) |

### Kernel Requirements

| Feature | Minimum Kernel Version |
|---------|----------------------|
| Linux namespaces | 4.4+ |
| cgroups v2 | 5.2+ |
| eBPF (optional, for advanced monitoring) | 5.10+ |
| OverlayFS | 4.0+ |

### Windows Agent Prerequisites

- .NET Runtime 8.0+
- PowerShell 7.2+
- Docker Desktop (optional, for container management)
- Administrator privileges for installation
- Windows Firewall rule to allow outbound gRPC (port 9090)

### Unsupported Operating Systems

- macOS (neither NCC nor Agent)
- FreeBSD (neither NCC nor Agent)
- Windows (NCC is not supported; Agent is supported)
- ARM32 / 32-bit operating systems
