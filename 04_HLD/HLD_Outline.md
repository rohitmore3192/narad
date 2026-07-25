# Narad - High-Level Design (HLD) Outline

## Document Information

| Field | Value |
|---|---|
| Project | Narad — Universal Enterprise Connectivity Platform |
| Document Type | High-Level Design (HLD) |
| Version | 1.0.0 |
| Status | Review |
| Last Updated | 2026-07-18 |
| References | PRD v1.0.0 (`02_BRS/PRD_Narad_v1.0.md`), Product Vision (`01_ProductVision/Vision.md`), Sprint 3 Plan |

---

## Table of Contents

1. [Architecture Overview](#1-architecture-overview)
2. [Narad Control Center Design](#2-narad-control-center-design)
3. [Narad Agent Design](#3-narad-agent-design)
4. [Communication Flow](#4-communication-flow)
5. [Data Flow](#5-data-flow)
6. [Component Diagrams](#6-component-diagrams)
7. [Deployment Topology](#7-deployment-topology)
8. [Technology Stack](#8-technology-stack)
9. [Security Architecture](#9-security-architecture)
10. [Integration Architecture](#10-integration-architecture)
11. [Scalability & Performance Design](#11-scalability--performance-design)
12. [Fault Tolerance & Disaster Recovery](#12-fault-tolerance--disaster-recovery)

---

## 1. Architecture Overview

### 1.1 System Context

> **[TO BE FILLED]** High-level description of the system in its environment. Describe the overall architecture pattern (microservices, modular monolith, event-driven, etc.).

*Placeholder*: Narad follows a **hub-and-spoke architecture** where the Control Center acts as the central hub and agents act as distributed spokes. The system uses a **modular monolith** pattern for the Control Center with clearly separated domains, designed for potential future extraction into microservices.

### 1.2 Architecture Principles

> **[TO BE FILLED]** List guiding architecture principles.

| # | Principle | Description |
|---|---|---|
| 1 | Security by Default | mTLS everywhere, least privilege, audit everything |
| 2 | Resilience over Consistency | Agents operate independently when CC is unreachable |
| 3 | API-First Design | All functionality exposed via REST + WebSocket APIs |
| 4 | Observability Built-In | Metrics, logging, tracing from day one |
| 5 | Simple over Complex | Start simple; add complexity only when needed |
| 6 | 12-Factor App | Configuration via environment, stateless processes, port binding |

### 1.3 High-Level Architecture Diagram (Textual)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              USERS / CLIENTS                                 │
│                    (Browsers, CLI, External Systems)                         │
└────────────────────────────────────┬────────────────────────────────────────┘
                                     │ HTTPS / WSS
                                     ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                         NARAD CONTROL CENTER (CC)                            │
│                                                                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐     │
│  │   API    │  │  Web UI  │  │  Auth    │  │  Alert   │  │  Audit   │     │
│  │ Gateway  │  │  Server  │  │ Service  │  │  Engine  │  │ Service  │     │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘     │
│       │              │              │              │              │          │
│  ┌────┴──────────────┴──────────────┴──────────────┴──────────────┴────┐   │
│  │                        SERVICE / DOMAIN LAYER                        │   │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐   │   │
│  │  │ Server  │  │Software │  │   API   │  │ Connect │  │ Tunnel  │   │   │
│  │  │ Manager │  │ Manager │  │ Catalog │  │ Manager │  │ Manager │   │   │
│  │  └─────────┘  └─────────┘  └─────────┘  └─────────┘  └─────────┘   │   │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐   │   │
│  │  │  Agent  │  │ Metrics │  │  Alert  │  │   RCA   │  │   Doc   │   │   │
│  │  │ Manager │  │ Engine  │  │ Manager │  │ Manager │  │ Manager │   │   │
│  │  └─────────┘  └─────────┘  └─────────┘  └─────────┘  └─────────┘   │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                     │                                        │
│  ┌──────────────────────────────────┴──────────────────────────────────┐   │
│  │                      DATA / INFRASTRUCTURE LAYER                     │   │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐    │   │
│  │  │ Database │  │  Cache   │  │ Message  │  │  Object Storage  │    │   │
│  │  │ (MySQL/  │  │ (Redis)  │  │  Queue   │  │  (S3 / MinIO)    │    │   │
│  │  │  PG)     │  │          │  │ (NATS)   │  │                  │    │   │
│  │  └──────────┘  └──────────┘  └──────────┘  └──────────────────┘    │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
└──────────────────────────────────┬──────────────────────────────────────────┘
                                   │ HTTPS / WSS (mTLS)
                                   │
        ┌──────────────────────────┼──────────────────────────────┐
        │                          │                              │
        ▼                          ▼                              ▼
┌───────────────┐         ┌───────────────┐           ┌───────────────┐
│ Narad Agent   │         │ Narad Agent   │           │ Narad Agent   │
│ ┌───────────┐ │         │ ┌───────────┐ │    ...    │ ┌───────────┐ │
│ │ Collector │ │         │ │ Collector │ │           │ │ Collector │ │
│ │  Engine   │ │         │ │  Engine   │ │           │ │  Engine   │ │
│ │ Monitor   │ │◄────────┤ │ Monitor   │ │──Tunnels──┤ │ Monitor   │ │
│ │ Executor  │ │  Secure │ │ Executor  │ │           │ │ Executor  │ │
│ │  Tunnel   │ │  Tunnels│ │  Tunnel   │ │           │ │  Tunnel   │ │
│ └───────────┘ │         │ └───────────┘ │           │ └───────────┘ │
│   Server 1    │         │   Server 2    │           │   Server N    │
└───────────────┘         └───────────────┘           └───────────────┘
```

---

## 2. Narad Control Center Design

### 2.1 Overview

> **[TO BE FILLED]** Detailed description of the Control Center architecture, its layers, and how they interact.

*Placeholder*: The Control Center is a Go-based application deployed as a containerized service. It follows a layered architecture with clear separation between the API gateway, domain services, and data access layers.

### 2.2 API Gateway Layer

> **[TO BE FILLED]**

| Component | Responsibility | Technology |
|---|---|---|
| HTTP Router | Route REST API requests to handlers | Go: `chi` or `gin` |
| WebSocket Hub | Manage persistent WebSocket connections from agents | Go: `gorilla/websocket` |
| Middleware Chain | Authentication, logging, rate limiting, CORS, recovery | Custom middleware |
| Request Validator | Validate incoming request payloads | Go: `go-playground/validator` |
| Response Serializer | Standardize JSON responses | Custom |

### 2.3 Domain Service Layer

> **[TO BE FILLED]** Description of each domain service, its responsibilities, and key design decisions.

| Service | Responsibility | Key Design Decisions |
|---|---|---|
| Server Manager | Server CRUD, status tracking, bulk operations | Soft-delete pattern; status derived from agent heartbeat |
| Software Manager | Software inventory, lifecycle commands, health checks | Commands dispatched via agent WebSocket channel |
| API Catalog | API endpoint registry, OpenAPI import, performance tracking | OpenAPI 3.x support; rolling metrics calculation |
| Connection Manager | Connection lifecycle, health monitoring, topology graph | Polymorphic references for flexible source/dest |
| Tunnel Manager | Tunnel orchestration, session tracking, bandwidth accounting | Relay-based NAT traversal; P2P where possible |
| Agent Manager | Agent registration, mTLS verification, heartbeat processing | Agent identity tied to public key fingerprint |
| Metrics Engine | Metrics ingestion, aggregation, retention management | Write-heavy; partition-aware; potential TSDB offload |
| Alert Manager | Alert rule evaluation, threshold checking, notification dispatch | Rule engine with pluggable notifiers |
| RCA Manager | RCA report lifecycle management | Template-based report creation |
| User Manager | User CRUD, authentication, RBAC enforcement | bcrypt hashing; JWT session tokens |
| Audit Service | Immutable audit log recording | Async write via message queue to avoid blocking |
| Document Manager | Document CRUD, versioning, search | Full-text search via database or search engine |

### 2.4 Data Access Layer

> **[TO BE FILLED]** Description of repository pattern, query optimization, connection pooling.

*Placeholder*:
- Repository pattern with interfaces per domain aggregate
- Connection pooling with configurable min/max connections
- Read/write split for metrics-heavy queries (read replica)
- Query builder or lightweight ORM (e.g., `sqlx` or `sqlc`)

### 2.5 Web UI Layer

> **[TO BE FILLED]** Description of the frontend architecture.

*Placeholder*:
- Single Page Application (SPA) using React or Vue 3
- State management via context/store
- Real-time updates via WebSocket connection to CC
- Component library for consistent UI
- Responsive design; dark/light theme support

### 2.6 Configuration Management

> **[TO BE FILLED]**

```yaml
# Placeholder: Control Center configuration structure
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

database:
  driver: "mysql"  # or "postgres"
  host: "localhost"
  port: 3306
  name: "narad_control_center"
  max_open_conns: 25
  max_idle_conns: 10
  conn_max_lifetime: 5m

auth:
  jwt_secret: "${JWT_SECRET}"  # From environment
  token_ttl: 24h
  bcrypt_cost: 12
  max_login_attempts: 5
  lockout_duration: 30m

agent:
  heartbeat_timeout: 120s  # Mark offline after 2x heartbeat_interval
  heartbeat_interval: 30s
  cert_auto_renew_days: 30  # Alert when cert expires in < 30 days

monitoring:
  metrics_retention_days: 90
  collection_interval: 30s

alerting:
  evaluation_interval: 30s
  notification_channels: ["email", "slack", "pagerduty"]

logging:
  level: "info"  # debug, info, warn, error
  format: "json"
  output: "stdout"
```

---

## 3. Narad Agent Design

### 3.1 Overview

> **[TO BE FILLED]** Agent architecture, its internal components, and how it interacts with the server OS.

*Placeholder*: The Narad Agent is a lightweight, single-binary Rust application (<30MB) that runs as a system service (systemd on Linux, Windows Service on Windows). It operates with minimal privileges following the principle of least privilege.

### 3.2 Agent Components

> **[TO BE FILLED]**

| Component | Responsibility |
|---|---|
| **Connection Manager** | Maintain persistent mTLS WebSocket connection to CC; handle reconnection with exponential backoff |
| **Heartbeat Engine** | Send periodic heartbeat pings with agent status and basic metrics |
| **Metrics Collector** | Gather CPU, memory, disk, network, process metrics from OS |
| **Software Monitor** | Discover and monitor installed software; execute lifecycle commands |
| **API Health Checker** | Periodically call health endpoints and report results |
| **Tunnel Endpoint** | Establish and maintain secure tunnels to other agents as directed by CC |
| **Command Executor** | Execute commands received from CC (start, stop, restart, update) |
| **File Watcher** | Watch log files and stream updates to CC (future) |
| **Auto-Updater** | Download and apply agent updates from CC (future) |

### 3.3 Agent States

> **[TO BE FILLED]** State machine for agent lifecycle.

```
                    ┌──────────┐
          ┌────────│ OFFLINE  │◄────────┐
          │        └────┬─────┘         │
          │   register   │               │ heartbeat timeout
          ▼              │               │ or error
┌──────────────────┐    │               │
│   REGISTERING    │    │               │
└────────┬─────────┘    │               │
         │ success       ▼               │
         │        ┌──────────┐          │
         └───────▶│  ONLINE  │──────────┘
                  └────┬─────┘
                       │
              ┌────────┼────────┐
              ▼        │        ▼
       ┌──────────┐   │  ┌──────────────┐
       │ DEGRADED │   │  │  UPDATING    │
       └──────────┘   │  └──────────────┘
                       │
                       ▼
               ┌──────────────┐
               │ UNREACHABLE  │
               └──────────────┘
```

### 3.4 Agent Configuration

> **[TO BE FILLED]**

```yaml
# Placeholder: Agent configuration structure
agent:
  id: ""  # Auto-generated UUID on first run
  name: ""  # Optional; uses hostname if not set

control_center:
  url: "wss://narad-cc.example.com:443"
  reconnect_backoff: [1s, 2s, 5s, 10s, 30s, 60s]
  max_reconnect_attempts: 0  # 0 = infinite

tls:
  cert_file: "/etc/narad/agent.crt"
  key_file: "/etc/narad/agent.key"
  ca_file: "/etc/narad/ca.crt"

monitoring:
  collection_interval: 30s
  metrics:
    cpu: true
    memory: true
    disk: true
    network: true
    processes: true

software:
  discovery: true  # Auto-discover installed software
  discovery_paths: ["/etc/systemd/system", "/opt", "/usr/local/bin"]

tunnels:
  enabled: true
  default_encryption: "tls"
  default_compression: "none"
  max_tunnels: 100

logging:
  level: "info"
  file: "/var/log/narad/agent.log"
```

---

## 4. Communication Flow

### 4.1 Agent Registration Flow

> **[TO BE FILLED]** Sequence description and diagram placeholder.

```
Agent                          Control Center                     Database
  │                                  │                                │
  │──── mTLS Handshake ────────────▶│                                │
  │                                  │                                │
  │──── Register(agent_id,           │                                │
  │     public_key, version,         │                                │
  │     server_info) ───────────────▶│                                │
  │                                  │──── Validate certificate ────▶│
  │                                  │◀─── OK ──────────────────────│
  │                                  │                                │
  │                                  │──── Insert/Update agent ─────▶│
  │                                  │◀─── OK ──────────────────────│
  │                                  │                                │
  │◀─── Registration ACK ──────────│                                │
  │     (session_token)             │                                │
  │                                  │                                │
  │──── Start Heartbeat Loop ───────▶│                                │
```

### 4.2 Heartbeat Flow

> **[TO BE FILLED]**

### 4.3 Command Dispatch Flow

> **[TO BE FILLED]**

### 4.4 Tunnel Establishment Flow

> **[TO BE FILLED]**

### 4.5 Metrics Collection Flow

> **[TO BE FILLED]**

---

## 5. Data Flow

### 5.1 Read Path (Dashboard)

> **[TO BE FILLED]**

```
Browser ──HTTPS──▶ API Gateway ──▶ Domain Service ──▶ Cache (Redis)
                                                       │ (miss)
                                                       ▼
                                                    Database
```

### 5.2 Write Path (Agent Data Ingestion)

> **[TO BE FILLED]**

```
Agent ──WSS──▶ WebSocket Hub ──▶ Message Queue ──▶ Metrics Processor ──▶ Database
                                                         │
                                                         ▼
                                                  Alert Rule Engine
```

### 5.3 Command Path (CC to Agent)

> **[TO BE FILLED]**

### 5.4 Real-Time Data Flow

> **[TO BE FILLED]** WebSocket pub/sub for real-time updates to UI.

---

## 6. Component Diagrams

### 6.1 Control Center Component Diagram

> **[TO BE FILLED]** Detailed component interaction diagram (described in text or using diagrams-as-code).

*Placeholder for C4 Container Diagram*:

```
┌──────────────────────────────────────────────────────────┐
│                    Narad Control Center                   │
│                                                           │
│  ┌─────────┐  ┌──────────┐  ┌───────────┐               │
│  │ Web App │  │ REST API │  │  WebSocket │               │
│  │[React]  │  │[Go/Chi]  │  │   [Go]    │               │
│  └────┬────┘  └────┬─────┘  └─────┬─────┘               │
│       └────────────┼──────────────┘                      │
│                    │                                      │
│  ┌─────────────────┼──────────────────────────────┐      │
│  │            Service Layer                        │      │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │      │
│  │  │Server  │ │ Agent  │ │Metrics │ │ Alert  │   │      │
│  │  │Service │ │Service │ │Service │ │Service │   │      │
│  │  └────────┘ └────────┘ └────────┘ └────────┘   │      │
│  └─────────────────┬──────────────────────────────┘      │
│                    │                                      │
│  ┌─────────────────┼──────────────────────────────┐      │
│  │           Repository Layer                      │      │
│  │  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐   │      │
│  │  │Server  │ │ Agent  │ │Metrics │ │ Alert  │   │      │
│  │  │  Repo  │ │  Repo  │ │  Repo  │ │  Repo  │   │      │
│  │  └────────┘ └────────┘ └────────┘ └────────┘   │      │
│  └─────────────────┬──────────────────────────────┘      │
│                    │                                      │
└────────────────────┼──────────────────────────────────────┘
                     │
          ┌──────────┼──────────┐
          ▼          ▼          ▼
    ┌─────────┐ ┌───────┐ ┌──────────┐
    │ MySQL/  │ │ Redis │ │  NATS    │
    │   PG    │ │       │ │  Queue   │
    └─────────┘ └───────┘ └──────────┘
```

### 6.2 Agent Component Diagram

> **[TO BE FILLED]**

### 6.3 Deployment Component Diagram

> **[TO BE FILLED]**

---

## 7. Deployment Topology

### 7.1 Production Deployment

> **[TO BE FILLED]** Kubernetes-based deployment topology.

```
                              ┌───────────────┐
                              │  Cloudflare / │
                              │  AWS ALB /    │
                              │  Nginx        │
                              └───────┬───────┘
                                      │ TLS Termination
                    ┌─────────────────┼─────────────────┐
                    │                 │                  │
                    ▼                 ▼                  ▼
          ┌──────────────┐  ┌──────────────┐  ┌──────────────┐
          │  CC Pod #1   │  │  CC Pod #2   │  │  CC Pod #N   │
          │  (Go App)    │  │  (Go App)    │  │  (Go App)    │
          └──────┬───────┘  └──────┬───────┘  └──────┬───────┘
                 │                 │                  │
                 └─────────────────┼──────────────────┘
                                   │
                    ┌──────────────┼──────────────┐
                    │              │              │
                    ▼              ▼              ▼
          ┌──────────────┐ ┌──────────┐  ┌──────────────┐
          │ MySQL/PG     │ │  Redis   │  │  NATS        │
          │ (Primary)    │ │ (Cache)  │  │  (MQ)        │
          │    │         │ └──────────┘  └──────────────┘
          │    │ (Replication)
          │    ▼
          │ ┌──────────────┐
          │ │ MySQL/PG     │
          │ │ (Replica)    │
          │ └──────────────┘
          └──────────────┘
```

### 7.2 Development Environment

> **[TO BE FILLED]** Docker Compose local development setup.

### 7.3 Staging Environment

> **[TO BE FILLED]**

### 7.4 Multi-Region / HA Deployment

> **[TO BE FILLED]**

---

## 8. Technology Stack

### 8.1 Technology Choices

> **[TO BE FILLED]** Justification for each technology choice.

| Component | Technology | Version | Justification |
|---|---|---|---|
| **Backend Language** | Go | 1.22+ | High performance, excellent concurrency model, single binary compilation, rich standard library |
| **Frontend Framework** | React / Vue 3 | 18+ | Component-based architecture, large ecosystem, strong typing with TypeScript |
| **Database** | MySQL 8.0 / PostgreSQL 15 | Primary: MySQL | Wide adoption, strong replication, proven reliability |
| **Cache** | Redis | 7.x | In-memory data store; session cache, rate limiting, pub/sub |
| **Message Queue** | NATS / Redis Streams | Latest | Lightweight, high-throughput, Go-native client |
| **Container Orchestration** | Kubernetes | 1.29+ | Industry standard, declarative configuration, auto-scaling |
| **Service Mesh (optional)** | Linkerd / Istio | Latest | mTLS, observability, traffic splitting |
| **Monitoring** | Prometheus + Grafana | Latest | De facto standard for metrics collection and visualization |
| **Logging** | Loki + Promtail | Latest | Efficient log aggregation, Grafana integration |
| **Tracing** | OpenTelemetry + Jaeger | Latest | Distributed tracing standard |
| **CI/CD** | GitHub Actions / GitLab CI | Latest | Integrated with source control |
| **IaC** | Terraform / Pulumi | Latest | Infrastructure as Code |
| **Secret Management** | HashiCorp Vault / AWS Secrets Manager | Latest | Centralized secret storage and rotation |

### 8.2 Key Libraries & Frameworks

> **[TO BE FILLED]** List major Go and frontend dependencies.

**Go Backend**:
- HTTP Router: `chi` or `gin`
- WebSocket: `gorilla/websocket` or `nhooyr.io/websocket`
- Database: `sqlx` or `sqlc`
- Migrations: `golang-migrate/migrate`
- Validation: `go-playground/validator`
- JWT: `golang-jwt/jwt`
- Logging: `zerolog` or `slog`
- Metrics: `prometheus/client_golang`
- Tracing: `go.opentelemetry.io/otel`

**Frontend**:
- Build: `vite`
- State: `zustand` / `pinia`
- UI: `Tailwind CSS` + `Radix UI` / `shadcn/ui`
- Charts: `recharts` / `echarts`
- API Client: `axios` / `fetch`
- WebSocket: `native WebSocket API`

---

## 9. Security Architecture

### 9.1 Authentication & Authorization

> **[TO BE FILLED]**

*Placeholder*:
- JWT-based authentication for browser users
- mTLS certificate-based authentication for agents
- RBAC with four roles (admin, operator, viewer, auditor)
- Middleware-based authorization check on every API request

### 9.2 Encryption

> **[TO BE FILLED]**

| Layer | Encryption | Details |
|---|---|---|
| Transit (Browser ↔ CC) | TLS 1.3 | HTTPS with strong cipher suites |
| Transit (Agent ↔ CC) | mTLS 1.3 | Mutual TLS with certificate pinning |
| Transit (Agent ↔ Agent) | Configurable | TLS, WireGuard, or AES-256-GCM |
| At Rest (Database) | AES-256 | Database-level encryption (TDE) or disk encryption |
| At Rest (Secrets) | AES-256-GCM | Secrets manager encryption |

### 9.3 Security Controls

> **[TO BE FILLED]**

| Control | Implementation |
|---|---|
| Rate Limiting | Token bucket per client IP and per user |
| Input Validation | Server-side validation for all inputs |
| SQL Injection Prevention | Parameterized queries (via `sqlx`/`sqlc`) |
| XSS Prevention | Content Security Policy headers; React auto-escaping |
| CSRF Protection | SameSite cookies; CSRF tokens for state-changing requests |
| Secrets Management | Vault or cloud secrets manager; never in code or config files |
| Dependency Scanning | `govulncheck`, `npm audit`, `trivy` in CI |
| Container Scanning | `trivy` image scanning in CI |
| Audit Logging | Every action logged with user, resource, details, IP |

---

## 10. Integration Architecture

### 10.1 External Service Integrations

> **[TO BE FILLED]**

| Integration | Protocol | Purpose | Status |
|---|---|---|---|
| LDAP / Active Directory | LDAPS | User authentication | Planned |
| OpenID Connect (OIDC) | HTTPS | SSO authentication | Planned |
| SMTP Server | SMTP/TLS | Email notifications | Planned |
| Slack | HTTPS (Webhook) | Chat notifications | Planned |
| PagerDuty | HTTPS (Events API v2) | Incident alerts | Planned |
| Prometheus | HTTP (scrape) | Metrics export | Planned |
| Grafana | HTTP | Dashboard embedding | Planned |
| HashiCorp Vault | HTTPS | Secret management | Planned |

### 10.2 API Design

> **[TO BE FILLED]** REST API conventions, versioning strategy, error format, pagination.

*Placeholder conventions*:

```
Base URL:     /api/v1
Versioning:   URL path versioning (/api/v1, /api/v2)
Auth:         Authorization: Bearer <jwt_token>
Content-Type: application/json
Pagination:   ?page=1&page_size=20 (default: 20, max: 100)

Error Format:
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "Server with id 'abc-123' not found",
    "details": {...}
  }
}

Success Format:
{
  "data": { ... },
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 150
  }
}
```

### 10.3 WebSocket API

> **[TO BE FILLED]** WebSocket message format, event types, subscription model.

---

## 11. Scalability & Performance Design

### 11.1 Scaling Strategy

> **[TO BE FILLED]**

| Component | Scaling Strategy | Target |
|---|---|---|
| Control Center | Horizontal (HPA on CPU/memory) | 10,000 agents per instance |
| Database | Vertical + Read Replicas | Primary: write-heavy; Replica: read-heavy |
| Redis | Redis Cluster or Sentinel | Cache + pub/sub |
| Message Queue | NATS clustering | Distributed queue with at-least-once delivery |
| Agents | N/A (one per server) | Minimal resource: 50 MB RAM, 0.1 CPU |

### 11.2 Caching Strategy

> **[TO BE FILLED]**

| Data | Cache Type | TTL | Invalidation |
|---|---|---|---|
| Agent status | Redis | Heartbeat interval | Updated on each heartbeat |
| Server list (paginated) | Redis | 30 seconds | Invalidate on server CRUD |
| API catalog | Redis | 5 minutes | Invalidate on API CRUD |
| User sessions | Redis | Session TTL | Invalidate on logout/expiry |
| Dashboard aggregations | Redis | 10 seconds | Scheduled refresh |

### 11.3 Database Optimization

> **[TO BE FILLED]**
- Partitioning for `monitoring_metrics` table
- Read replicas for dashboard queries
- Connection pooling configuration
- Query optimization guidelines

---

## 12. Fault Tolerance & Disaster Recovery

### 12.1 High Availability

> **[TO BE FILLED]**

### 12.2 Backup Strategy

> **[TO BE FILLED]**

| Data | Backup Method | Frequency | Retention |
|---|---|---|---|
| Database (Full) | `mysqldump` / `pg_dump` | Daily | 30 days |
| Database (Incremental) | Binlog / WAL archiving | Continuous | 7 days |
| Configuration (K8s manifests) | Git repository | On every commit | Indefinite |
| Agent certificates | Secrets manager | On generation | Until rotation |

### 12.3 Disaster Recovery Plan

> **[TO BE FILLED]**

---

## Notes

- Sections marked with **>[TO BE FILLED]** are to be expanded during the detailed design phase.
- The HLD should be reviewed and approved by the architecture team before proceeding to LLD.
- All design decisions should include a trade-off analysis explaining why alternatives were not chosen.
- Diagrams should be created using Mermaid (for text-based diagrams) or C4 model tooling (Structurizr, PlantUML).
