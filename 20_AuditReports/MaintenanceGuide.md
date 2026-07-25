# Narad Platform — Master Maintenance & Operations Guide

> **Status:** Approved | **Version:** 1.0 | **Date:** 19-Jul-2026  
> **Audience:** Developers, SRE, DevOps, QA, Architects  
> **Purpose:** Single source of truth for maintaining, debugging, deploying, and extending Narad

---

## TABLE OF CONTENTS

1. [Architecture Overview](#architecture-overview)
2. [Project Structure](#project-structure)
3. [Prerequisites & Dependencies](#prerequisites--dependencies)
4. [Quick Start — Development](#quick-start--development)
5. [Quick Start — Production](#quick-start--production)
6. [Environment Variables](#environment-variables)
7. [Database](#database)
8. [API Reference](#api-reference)
9. [Frontend Guide](#frontend-guide)
10. [Testing Strategy](#testing-strategy)
11. [Deployment](#deployment)
12. [Monitoring & Operations](#monitoring--operations)
13. [Security](#security)
14. [Performance & Optimization](#performance--optimization)
15. [Troubleshooting](#troubleshooting)
16. [Roadmap & Gaps](#roadmap--gaps)
17. [Support Contacts](#support-contacts)

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                   Narad Dashboard                        │
│          React 18 · TypeScript · Tailwind · 30 routes   │
│                     Port: 5173                           │
└───────────────────────┬─────────────────────────────────┘
                        │ REST API (JWT Bearer)
┌───────────────────────▼─────────────────────────────────┐
│              Narad Control Center (NCC)                  │
│           Go 1.24 · chi router · 147 endpoints           │
│     gRPC server (8443) · WebSocket (ws://8080/ws)      │
│     13 AI Agents · Ops Engine · Prometheus metrics     │
│                       Port: 8080                         │
└───────┬───────────────┬───────────────┬─────────────────┘
        │               │               │
   ┌────▼────┐   ┌──────▼──────┐  ┌────▼────┐
   │PostgreSQL│  │  Redis 7    │  │ NATS 2  │
   │  (2022) │  │  (6379)    │  │ (4222)  │
   └─────────┘  └─────────────┘  └─────────┘
        │
┌───────▼─────────────────────────────────────────────────┐
│              Narad Agent (Rust 1.97)                     │
│      < 30MB binary · 250ms heartbeat · gRPC client      │
│         Service discovery · Tunnel management           │
└─────────────────────────────────────────────────────────┘
```

### Technology Stack

| Layer | Technology | Language | Port | Binary Size |
|-------|-----------|----------|------|------------|
| Frontend | React 18 + Vite 5 | TypeScript 5.5 | 5173 | 762 KB (220 KB gzip) |
| Backend | chi router + sqlx + zerolog | Go 1.24 | 8080 | 27.6 MB |
| Agent | tonic + tokio + prost | Rust 1.97 | 8443 | 3.7 MB |
| Database | PostgreSQL 18 | SQL | 2022 | — |
| Cache | Redis 7 | — | 6379 | — |
| Message Bus | NATS 2 | — | 4222/8222 | — |
| Metrics | Prometheus client | — | /metrics | — |

---

## Project Structure

```
narad/
├── ncc/                          # NCC Backend (Go)
│   ├── cmd/ncc/main.go           # Entry point — 550 lines
│   ├── internal/
│   │   ├── aiops/                # AI Orchestrator, 13 agents, LLM router
│   │   │   ├── orchestrator.go   # Event loop, scheduling, task management
│   │   │   ├── agents.go         # 5 core agents (Sentinel, TunnelMaster, etc.)
│   │   │   ├── agents_ext.go     # 8 extended agents
│   │   │   ├── llm.go            # Multi-LLM router (DeepSeek/OpenAI/Claude/Local)
│   │   │   ├── intelligence.go   # Governance, Digital Twin, Knowledge Graph
│   │   │   └── handler.go        # AI HTTP handlers
│   │   ├── auth/                 # Auth (JWT, MFA, RBAC)
│   │   ├── config/               # Configuration (env vars)
│   │   ├── database/             # DB connection, migration (40+ tables)
│   │   ├── grpcserver/           # gRPC agent server (RegisterAgent, Heartbeat, Tunnel)
│   │   ├── infra/                # Redis, NATS, Prometheus clients
│   │   ├── notifier/             # 8-channel notification system
│   │   └── server/               # HTTP handlers, repositories, middleware (32 files)
│   ├── api/proto/agent/          # Protobuf definitions
│   └── scripts/seed.sql          # Seed data
│
├── agent/                        # Agent (Rust)
│   ├── narad-agent/src/          # agent.rs, config.rs, metrics.rs, main.rs
│   ├── narad-proto/src/          # Generated protobuf client + lib.rs
│   └── proto/agent.proto         # Agent gRPC service definition
│
├── dashboard/                    # Frontend (React/TypeScript)
│   ├── src/
│   │   ├── main.tsx              # Entry point (16 lines)
│   │   ├── App.tsx               # 30-route React Router app
│   │   ├── api/                  # API client modules (6 files)
│   │   ├── auth/                 # AuthContext provider
│   │   ├── components/           # Shared components (AppShell, CommandPalette, HelpSidebar, Skeleton)
│   │   ├── pages/                # 29 page components
│   │   └── data/                 # Static KB data
│   └── dist/                     # Built output
│
├── bin/                          # Compiled binaries
│   ├── ncc.exe                   # NCC (27.6 MB)
│   └── narad-agent.exe           # Agent (3.7 MB)
│
├── deploy/                       # Deployment configs
│   ├── kubernetes/
│   ├── windows/install-config.json
│   └── linux/
│
├── docker/                       # Dockerfiles
├── docker-compose.yml            # Dev stack (postgres, redis, nats, ncc, dashboard, prometheus, grafana)
├── docker-compose.prod.yml       # Production stack (resource limits, health checks)
├── .env                          # Current environment
├── .env.example                  # Template
├── .env.production               # Production template
├── Makefile                      # Build/test/lint/fmt/run targets
├── scripts/                      # bootstrap.sh, smoke-test.sh
│
└── [00-23]_*/                    # Knowledge Base (200+.md files, 24 folders)
```

### File Counts

| Type | Count | Lines (approx) |
|------|-------|---------------|
| Go source | 46 files | ~8,000 |
| Go test | 4 files | ~500 |
| TypeScript/TSX | 36 files | ~4,200 |
| Rust source | 9 files | ~600 |
| Markdown (KB) | 200+ files | ~15,000 |
| API endpoints | ~147 | — |
| DB tables | 40+ | — |

---

## Prerequisites & Dependencies

### Development

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.22+ | `winget install GoLang.Go` |
| Rust | 1.80+ | `winget install Rustlang.Rustup` |
| Node.js | 20 LTS | `winget install OpenJS.NodeJS.LTS` |
| protoc | 25+ | `winget install Google.Protobuf` |
| Docker | 24+ | `winget install Docker.DockerDesktop` |
| PostgreSQL | 15+ | Native or Docker |
| Redis | 7+ | `winget install Redis.Redis` |
| NATS | 2+ | `go install github.com/nats-io/nats-server/v2@latest` |

### Production

| Requirement | Minimum | Recommended |
|------------|---------|------------|
| CPU | 4 vCPU | 8+ vCPU |
| RAM | 8 GB | 16+ GB |
| Disk | 50 GB SSD | 100+ GB NVMe |
| PostgreSQL | 15+ | 16 with replication |
| Redis | 7+ | 7 with Sentinel |
| NATS | 2+ | 2.10+ with clustering |

---

## Quick Start — Development

```powershell
# 1. Start infrastructure (choose one)
# Option A: Docker (if WSL2 available)
docker compose up -d postgres redis nats

# Option B: Native (if Docker unavailable)
redis-server &
nats-server -p 4222 -m 8222 -js &
# PostgreSQL should already be running

# 2. Build all components
cd ncc && go build -o ../bin/ncc.exe ./cmd/ncc
cd agent && cargo build --release -p narad-agent
cd dashboard && npm ci && npm run build

# 3. Set environment
$env:NARAD_DB_PORT=2022
$env:NARAD_DB_HOST=localhost
$env:NARAD_DB_NAME=narad
$env:NARAD_DB_USER=narad
$env:NARAD_DB_PASSWORD=narad
$env:NARAD_JWT_SECRET=dev-secret-change-in-production

# 4. Start NCC
.\bin\ncc.exe

# 5. Start dashboard (separate terminal)
cd dashboard && npm run dev

# 6. Verify
curl http://localhost:8080/api/v1/health
# Open http://localhost:5173
```

---

## Quick Start — Production

```bash
# 1. Copy and configure
cp .env.production .env
# Edit .env with your values
# Set NARAD_ENV=production, NARAD_JWT_SECRET=strong-secret
# Set NARAD_TLS_ENABLED=true, NARAD_DEEPSEEK_KEY=sk-...

# 2. Start with production compose
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d

# 3. Verify
curl -k https://localhost:8443/api/v1/health
curl -k https://localhost:8443/metrics
```

---

## Environment Variables (26 total)

| Variable | Default | Description |
|----------|---------|-------------|
| `NARAD_SERVER_PORT` | 8080 | HTTP server port |
| `NARAD_SERVER_HOST` | 0.0.0.0 | Bind address |
| `NARAD_DB_HOST` | localhost | Database host |
| `NARAD_DB_PORT` | 5432 | Database port |
| `NARAD_DB_NAME` | narad | Database name |
| `NARAD_DB_USER` | narad | Database user |
| `NARAD_DB_PASSWORD` | narad | Database password |
| `NARAD_DB_SSLMODE` | disable | SSL mode (require for prod) |
| `NARAD_DB_MAX_OPEN_CONNS` | 25 | Connection pool max |
| `NARAD_REDIS_HOST` | localhost | Redis host |
| `NARAD_REDIS_PORT` | 6379 | Redis port |
| `NARAD_NATS_URL` | nats://localhost:4222 | NATS URL |
| `NARAD_JWT_SECRET` | changeme-in-production | JWT signing key |
| `NARAD_ACCESS_TOKEN_TTL` | 15m | Access token TTL |
| `NARAD_REFRESH_TOKEN_TTL` | 168h | Refresh token TTL |
| `NARAD_BCRYPT_COST` | 12 | Password hash cost |
| `NARAD_MAX_LOGIN_ATTEMPTS` | 5 | Before lockout |
| `NARAD_LOG_LEVEL` | info | debug/info/warn/error |
| `NARAD_LOG_FORMAT` | json | json/text |
| `NARAD_ENV` | — | Set to "production" for hardening |
| `NARAD_TLS_ENABLED` | false | Enable TLS |
| `NARAD_TLS_CERT_FILE` | certs/server.crt | TLS cert path |
| `NARAD_TLS_KEY_FILE` | certs/server.key | TLS key path |
| `NARAD_RATE_LIMIT` | 100 | Requests/min per IP |
| `NARAD_CORS_ORIGINS` | http://localhost:5173 | Allowed origins |
| `NARAD_DEEPSEEK_KEY` | — | DeepSeek API key (AI) |
| `NARAD_OPENAI_KEY` | — | OpenAI API key |
| `NARAD_CLAUDE_KEY` | — | Claude API key |

---

## Database

### Connection

PostgreSQL 18 on port 2022 (dev) or 5432 (docker).

```bash
psql -h localhost -p 2022 -U narad -d narad
```

### Tables (40+)

| Table | Purpose | Rows (typical) |
|-------|---------|---------------|
| users | Authentication | 5-50 |
| sessions | Active sessions | 0-100 |
| servers | Server inventory | 10-10,000 |
| agents | Narad agents | 10-10,000 |
| software | Software registry | 50-50,000 |
| services | Service registry | 20-1,000 |
| apis | API endpoints | 20-500 |
| connections | Inter-service connections | 50-5,000 |
| tunnels | Encrypted tunnels | 10-1,000 |
| alerts | Triggered alerts | 0-1,000 |
| audit_logs | Immutable audit trail | 1,000-1,000,000 |
| documents | KB documents | 100-200 |

### Migration

Auto-migration runs on NCC start. Schema is idempotent (uses `CREATE TABLE IF NOT EXISTS`).

```bash
# Manual migration check
psql -h localhost -p 2022 -U narad -d narad -c "\dt"

# Backup
pg_dump -h localhost -p 2022 -U narad -d narad -F c -f narad-backup.dump

# Restore
pg_restore -h localhost -p 2022 -U narad -d narad narad-backup.dump
```

---

## API Reference

### Base URL: `http://localhost:8080/api/v1`

**16 API Domains with ~147 endpoints:**

| Domain | Prefix | Endpoints | Auth |
|--------|--------|-----------|------|
| Health | `/health`, `/monitoring/health` | 4 | Public |
| Auth | `/auth/` | 8 | Mixed |
| Servers | `/servers/` | 10 | JWT |
| Software | `/software/`, `/servers/{id}/software` | 10 | JWT |
| Services | `/services/` | 8 | JWT |
| APIs | `/apis/` | 9 | JWT |
| Connections | `/connections/` | 10 | JWT |
| Tunnels | `/tunnels/` | 6 | JWT |
| Connectors | `/connectors/` | 7 | JWT |
| Discovery | `/discovery/` | 3 | JWT |
| Routing | `/routing/` | 4 | JWT |
| SDK | `/sdk/` | 6 | JWT |
| Monitoring | `/monitoring/`, `/logs/` | 7 | JWT |
| Alerts | `/alerts/` | 7 | JWT |
| RCA | `/incidents/` | 7 | JWT |
| AI | `/ai/` | 16 | JWT |
| Security | `/security/` | 4 | JWT |
| HA | `/ha/` | 5 | JWT |
| Operations | `/operations/` | 9 | JWT |
| Organizations | `/organizations/` | 8 | JWT |
| System | `/system/` | 8 | JWT |

### Auth Flow
```
POST /auth/register  → Create user
POST /auth/login     → Get JWT + refresh token
GET  /auth/me        → Verify token (requires Bearer)
POST /auth/refresh   → Rotate tokens
POST /auth/logout    → Invalidate
```

### gRPC (Agent Communication)
```protobuf
service AgentService {
  rpc RegisterAgent(RegisterAgentRequest) returns (RegisterAgentResponse);
  rpc HeartbeatStream(stream Heartbeat) returns (stream HeartbeatResponse);
  rpc RequestTunnel(TunnelRequest) returns (TunnelResponse);
}
```
Port: 8443 (mTLS)

### WebSocket
```
ws://localhost:8080/ws
Messages: subscribe, ping/pong, event broadcast
Channels: servers, alerts, topology
```

---

## Frontend Guide

### Entry Point

`main.tsx` → BrowserRouter → AuthProvider → QueryClientProvider → App

### Routes (30)

| Path | Component | Auth | Description |
|------|-----------|------|-------------|
| `/login` | LoginPage | No | JWT + hardcoded fallback |
| `/` | HomePage | Yes | Stats, server count, shortcuts |
| `/dashboard` | Dashboard | Yes | Health gauge, servers, activity |
| `/servers` | ServerList | Yes | CRUD with filters, API-backed |
| `/connections` | ConnectionManager | Yes | Protocol filter, API-backed |
| `/ai` | AIPage | Yes | AI Command Center |
| `/ai-ask` | AIAskPage | Yes | Chat with Narad AI |
| `/ai-insight` | AIInsightPage | Yes | Predictions & trends |
| `/ai-search` | AISearchPage | Yes | KB semantic search |
| `/topology` | TopologyPage | Yes | Force-directed graph |
| `/organizations` | OrgList | Yes | Multi-tenancy |
| `/users` | UserList | Yes | User management |
| `/alerts` | AlertsPage | Yes | Alert lifecycle |
| `/logs` | LogsPage | Yes | Log viewer |
| `/rca` | RCAPage | Yes | Incident management |
| `/docs` | DocsPage | Yes | Documentation index |
| `/settings` | SettingsPage | Yes | Platform config |
| `/kb-dashboard` | InteractiveKBDashboard | Admin | KB stats |
| `/knowledge-base` | KBViewerPage | Admin | File tree + markdown |
| `/architecture` | ArchitectureExplorer | Admin | Tree explorer |
| `/agent-explorer` | AgentExplorerPage | Admin | AI agent details |
| `/faq` | FAQPage | Admin | Expandable FAQ |
| `/terminology` | TerminologyPage | Admin | Term dictionary |
| `/troubleshooting` | TroubleshootingPage | Admin | Error guides |
| `/setup` | SetupWizard | Admin | 14-step installer |
| `/exec-cc` | ExecCommandCenter | Admin | BOD/EOD dashboard |
| `/command-center` | CommandCenter | Admin | Digital Twin |
| `/diagnostics` | DiagnosticsPage | Admin | Health checks |

### API Integration

6 API modules in `src/api/`:
- `client.ts` — Base fetch wrapper with JWT
- `auth.ts` — Login, register, refresh, me
- `servers.ts` — Server CRUD + health
- `connections.ts` — Connection CRUD + test
- `software.ts` — Software CRUD
- `monitoring.ts` — Health, alerts, dashboard summary
- `ai.ts` — AI analyze, search

React Query for server state with skeleton loaders.

---

## Testing Strategy

### Go Tests

```bash
cd ncc
go test ./internal/... -cover -count=1
```

| Package | Coverage | Tests |
|---------|----------|-------|
| config | 96% | 10 tests (Load, DSN, Env, Security, TLS) |
| infra | 47.4% | 3 tests (InitMetrics, Redis/NATS) |
| auth | 24.2% | 12 tests (JWT, Password, TOTP, RBAC, Middleware) |
| server | 2.8% | 12 tests (Rate Limit, CSRF, Security Headers, UUID, Respond) |
| aiops | 2.8% | 6 tests (LLM Router, Truncate) |
| database | 7.7% | 2 tests (DSN, Config) |
| grpcserver | 0% | Type-level only (needs DB) |

### Smoke Tests

```bash
bash scripts/smoke-test.sh http://localhost:8080
```

12 checks: Health, Register, Login, Me, Server CRUD, API CRUD, AI, Metrics, Unauthorized, 404

### Frontend

```bash
cd dashboard
npx tsc --noEmit   # TypeScript check (0 errors)
npx vite build     # Production build
```

---

## Deployment

### Windows (Native) — Verified Working

All services running natively:
- PostgreSQL 18 on :2022
- Redis on :6379
- NATS on :4222
- NCC on :8080
- Dashboard on :5173 (dev) or via `dist/` (static)

### Docker — Requires WSL2 Reboot

```bash
docker compose up -d
```

### Kubernetes

```bash
kubectl apply -f deploy/kubernetes/
```

---

## Monitoring & Operations

### Health Endpoints

| URL | Returns |
|-----|---------|
| `/api/v1/health` | Basic health |
| `/api/v1/monitoring/health` | System health + scores |
| `/api/v1/monitoring/dashboard` | Dashboard summary |
| `/api/v1/servers/{id}/health` | Per-server health |

### Prometheus Metrics

```
GET /metrics
```

6 custom metrics: `narad_http_requests_total`, `narad_http_request_duration_seconds`, `narad_servers_online`, `narad_active_connections`, `narad_active_tunnels`, `narad_active_alerts`

### BOD/EOD Automation

12 scheduled tasks in OpsEngine (60s scheduler):
- Verify All Servers Online, Agent Health, Tunnel Connectivity (5m)
- Database/Redis Connectivity (1m), API Endpoints (5m)
- Certificate Expiry (EOD), Disk Capacity (1h), Backup Completion (EOD)
- AI Agent Health (5m), Notification Channels (BOD), Daily Report (EOD)

### Logs

Structured JSON via zerolog. Levels: debug, info, warn, error. Format: text (dev) or json (prod).

---

## Security

### Authentication
- JWT (HS256) with 15-min access tokens
- Refresh token rotation with family invalidation
- MFA via TOTP (RFC 6238)
- Account lockout: 5 failed attempts → 30 min

### Authorization
- 6 roles: super_admin, admin, operator, developer, viewer, auditor
- 36 granular permissions
- Middleware-based enforcement on every endpoint

### Network Security
- CSRF tokens on all mutating non-API routes
- Rate limiting: IP-based, 100 req/min (300 in production)
- Input sanitization (HTML escaping, SQL injection detection)
- Security headers: CSP, HSTS, X-Frame-Options, X-Content-Type-Options
- Body size limit: 10 MB
- ProductionMode: stricter CSP, HSTS max-age=31536000

### TLS
- Supported via `NARAD_TLS_ENABLED=true`
- Auto-cert via `NARAD_TLS_AUTO_CERT=true`

---

## Performance & Optimization

### Current Benchmarks
- NCC startup: ~2s
- NCC memory: ~16 MB RSS
- API health response: < 5ms
- User registration: ~50ms (bcrypt)
- Agent binary: 3.7 MB
- Dashboard bundle: 762 KB (220 KB gzip)

### Chunk Splitting (Implemented)
```
vendor.js    162 KB  (React, ReactDOM, Router)
index.js     245 KB  (App code — down from 762 KB)
motion.js    129 KB  (Framer Motion)
markdown.js  157 KB  (React Markdown)
query.js      40 KB  (React Query)
icons.js      30 KB  (Lucide Icons)
```

### Caching
- Redis for server list caching (TTL-based)
- No API response caching (add Redis TTL per endpoint)

### Database
- Connection pooling: 25 max open, 10 idle
- Indexes: 30+ across all tables
- No query optimization hints (EXPLAIN ANALYZE recommended for slow queries)

---

## Troubleshooting

### Common Issues

| Symptom | Cause | Fix |
|---------|-------|-----|
| NCC fails to start | DB unreachable | Check PostgreSQL: `pg_isready -h localhost -p 2022` |
| Dashboard blank page | NCC down or CORS | Check browser console, verify NCC running |
| Login rejected | Wrong credentials | Use `admin@narad.local` / `Narad@2026!` or hardcoded ALGOIQ/301105 |
| API returns 500 | DB pool exhausted | Increase `NARAD_DB_MAX_OPEN_CONNS` |
| Redis unavailable | Redis not running | `redis-cli ping` → should return PONG |
| NATS not connected | NATS not running | `nats-server -p 4222` |
| Agent can't register | Port 8443 blocked | Check firewall, verify NCC gRPC server |
| TypeScript errors | Node modules stale | `rm -rf node_modules && npm ci` |
| "server not found" on health | Normal — no servers configured | Add servers via Setup Wizard or API |

### Log Locations
- NCC: stdout (structured JSON)
- Agent: stdout
- PostgreSQL: `E:\PostGresDB\data\log\`
- Redis: stdout
- NATS: stdout

---

## Roadmap & Gaps

### Completed (Sprints 1-12)
- Full NCC backend with 147 endpoints
- 3 compiled binaries (NCC, Agent, Dashboard)
- 30-route React dashboard
- 13 AI agents with multi-LLM router
- 40+ DB tables with auto-migration
- 200+ KB documents
- Enterprise SetupWizard (14 steps)
- System Diagnostics + Backup/Restore
- ProductionMode security hardening
- Vite chunk splitting

### Pending (Reach 90+)

| Priority | Task | Effort |
|----------|------|--------|
| P0 | Docker/WSL2 verification (reboot needed) | 0.5 day |
| P0 | Test database for integration tests | 1 day |
| P1 | API response compression (gzip/brotli) | 0.5 day |
| P1 | Redis caching for API endpoints | 1 day |
| P1 | gRPC bidirectional heartbeat (true streaming) | 1 day |
| P2 | OpenTelemetry tracing | 1 day |
| P2 | Light mode theme | 1 day |
| P2 | Accessibility audit + fixes | 2 days |
| P2 | Database query optimization (EXPLAIN ANALYZE) | 1 day |
| P3 | Vault integration for secrets | 2 days |
| P3 | Load testing (10K connections) | 2 days |
| P3 | Penetration testing | 2 days |

---

## Support Contacts

| Role | Contact |
|------|---------|
| Engineering Lead | engineering@algoiq.com |
| SRE | sre@algoiq.com |
| Security | security@algoiq.com |
| KB Admin | kb-admins@algoiq.com |

---

> **Maintained by:** Engineering & Architecture Teams  
> **Last Updated:** 19-Jul-2026  
> **KB Location:** `20_AuditReports/MaintenanceGuide.md`
