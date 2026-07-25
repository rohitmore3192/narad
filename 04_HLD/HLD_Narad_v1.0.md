# Narad — High-Level Design (HLD)

## Document Information

| Field | Value |
|---|---|
| Project | Narad — Universal Enterprise Connectivity Platform |
| Document Type | High-Level Design (HLD) |
| Version | v1.0.0 |
| Status | Review |
| Last Updated | 2026-07-18 |
| References | PRD v1.0.0, Product Vision, Sprint 3 Plan |

---

## 1. Architecture Overview

Narad follows a **hub-and-spoke architecture** with clear Control Plane / Data Plane separation. The Narad Control Center (NCC — Go) is the central hub managing registries, orchestration, and observability. Narad Agents (Rust) are lightweight binaries on every managed server providing service discovery, health reporting, and tunnel management.

### 1.1 Architecture Principles

| # | Principle | Description |
|---|-----------|-------------|
| 1 | Zero Trust by Default | mTLS 1.3 everywhere; no implicit trust between any two components |
| 2 | Resilience over Consistency | Agents operate independently when NCC is unreachable; local cache for routing |
| 3 | API-First Design | All functionality exposed via REST (OpenAPI 3.1) + gRPC + WebSocket |
| 4 | Observability Built-In | Structured logging, Prometheus metrics, correlation IDs from day zero |
| 5 | Documentation First | Every component documented before or alongside implementation |
| 6 | Extensible | Plugable protocol handlers, auth modules, notification channels |

### 1.2 High-Level System Context (C4 Level 1)

```
┌──────────────┐   ┌──────────────┐   ┌──────────────┐
│Administrators│   │  Developers  │   │   SRE Team   │
│ (Web UI/CLI) │   │ (Bridge SDK) │   │ (Alerts/Ops) │
└──────┬───────┘   └──────┬───────┘   └──────┬───────┘
       │ HTTPS            │ SDK               │ Notifications
       ▼                  ▼                   ▼
┌──────────────────────────────────────────────────────────┐
│              NARAD CONTROL CENTER (NCC)                    │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │
│  │ Server   │ │Software  │ │ Service  │ │  API     │    │
│  │ Registry │ │ Registry │ │ Registry │ │ Registry │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │
│  │Connection│ │ Tunnel   │ │ Routing  │ │ Discovery│    │
│  │ Manager  │ │ Engine   │ │ Engine   │ │ Service  │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │
│  │ Health   │ │ Alert    │ │   RCA    │ │  Audit   │    │
│  │ Monitor  │ │ Engine   │ │ Engine   │ │ Service  │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │
│  │   Auth   │ │  Docs/KB │ │   AI     │ │Settings  │    │
│  │ Service  │ │  Module  │ │Assistant │ │ Manager  │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │
└─────────────────────┬────────────────────────────────────┘
       │ gRPC Bidirectional Stream (mTLS 1.3, 250ms heartbeat)
       │
  ┌────┴──────┐    ┌────┴──────┐    ┌────┴──────┐
  │  Agent   │    │  Agent   │    │  Agent   │
  │ Server 1 │◄═══╪══════════╪═══▶│ Server N │
  │          │    │ Server 2 │    │          │
  └──────────┘    └──────────┘    └──────────┘
  ◄════ Data Tunnels (mTLS, multiplexed, zstd compressed) ════►
```

---

## 2. Narad Control Center (NCC) Design

### 2.1 Overview

The NCC is a **Go-based modular monolith** deployed as a container. It follows a layered architecture:

```
┌─────────────────────────────────────────────────┐
│  API Layer                                       │
│  ┌──────────┐ ┌──────────┐ ┌──────────────────┐ │
│  │ REST API │ │ gRPC API │ │ WebSocket/SSE    │ │
│  │ (chi)    │ │ (agent)  │ │ (real-time)      │ │
│  └────┬─────┘ └────┬─────┘ └───────┬──────────┘ │
├───────┼────────────┼───────────────┼─────────────┤
│  Service Layer                                  │
│  ┌────┴────┐ ┌────┴────┐ ┌───────┴───────┐      │
│  │Registry │ │Connect. │ │Health/Alert   │      │
│  │Services │ │Manager  │ │Engine         │      │
│  └────┬────┘ └────┬────┘ └───────┬───────┘      │
├───────┼────────────┼───────────────┼─────────────┤
│  Data Access Layer                              │
│  ┌────┴────────────┴───────────────┴───────┐    │
│  │  Repository Interfaces + Implementations │    │
│  │  (sqlx, Redis client, NATS client)       │    │
│  └────────────────────┬────────────────────┘    │
├───────────────────────┼─────────────────────────┤
│  Infrastructure      │                          │
│  ┌────────────────────┴────────────────────┐    │
│  │ PostgreSQL │ Redis │ NATS │ Vault │ S3  │    │
│  └─────────────────────────────────────────┘    │
└─────────────────────────────────────────────────┘
```

### 2.2 Domain Services

| Service | Responsibility | Key Design Decisions |
|---|---|---|
| Server Registry | CRUD, status tracking, bulk operations, hardware inventory | Status derived from agent heartbeat; soft-delete |
| Software Registry | Software inventory, version tracking, health checks | Agent-side discovery; drift detection via heartbeat |
| Service Registry | Service lifecycle, instance tracking, capability exchange | Health-aware; instance-based (liveness + readiness) |
| API Registry | API catalog, OpenAPI import/export, schema versioning | OpenAPI 3.0/3.1 support; breaking change detection |
| Connection Manager | Connection lifecycle, health, templates, wizard | Polymorphic source/dest; multi-protocol config |
| Tunnel Orchestrator | Tunnel lifecycle, agent pairing, route push | NCC computes; agents execute; relay for NAT |
| Routing Engine | Route computation, distribution, analytics | Incremental config deltas; health-aware routing |
| Service Discovery | Agent reporting, DNS interface, cache invalidation | Health-filtered; push invalidation on change |
| Health Monitor | Active/passive checks, health aggregation, SLI/SLO | Pluggable check types; dependency-aware scoring |
| Alert Engine | Rule evaluation, multi-channel notification, escalation | Rule expression engine; pluggable notifier channels |
| RCA Engine | Event correlation, dependency traversal, report generation | Timeline reconstruction; confidence-scored causes |
| Auth Service | User auth (JWT), agent auth (mTLS), RBAC enforcement | bcrypt hashing; OIDC/SAML integration points |
| Audit Service | Immutable audit trail, change history | Async write via message queue; append-only storage |
| Docs/KB Module | Markdown docs, versioning, full-text search, approval workflow | Git-backed versioning; Mermaid.js rendering |
| AI Assistant | RAG over KB + registry data, natural language chat | LLM-abstracted; read-only safe actions |

### 2.3 Data Flow Patterns

**Read Path (Dashboard):**
```
Browser → HTTPS → API Gateway → Service Layer → Redis (cache)
                                                    │ (miss)
                                                    ▼
                                               PostgreSQL
```

**Write Path (Agent Data):**
```
Agent → gRPC Stream → Agent Manager → NATS → Metrics Processor → PostgreSQL
                                                │
                                                ▼
                                         Alert Rule Engine
```

**Command Path (NCC → Agent):**
```
Dashboard → API → Service Layer → Agent Manager → gRPC Stream → Agent
```

---

## 3. Narad Agent Design

### 3.1 Overview

The Narad Agent is a **Rust-based lightweight binary** (< 30 MB statically linked, < 50 MB RAM idle) that runs as a system service (systemd on Linux, Windows Service on Windows).

### 3.2 Agent Components

| Component | Responsibility | Technology |
|---|---|---|
| **Connection Manager** | Maintain persistent mTLS gRPC stream to NCC; exponential backoff reconnect | tonic, rustls |
| **Heartbeat Engine** | 250ms bidirectional streaming heartbeat with system metrics | tokio interval, sysinfo |
| **Metrics Collector** | CPU, RAM, Disk, Network, process metrics via OS APIs | sysinfo crate |
| **Software Monitor** | Discover installed software, services, running processes | procfs, Windows registry |
| **Service Scanner** | Scan listening ports, protocol detection (HTTP/gRPC) | tokio TcpStream probe |
| **Tunnel Manager** | Establish/maintain encrypted tunnels to peer agents | TLS 1.3, zstd, custom framing |
| **Local Proxy** | Sidecar proxy on localhost forwarding to remote via tunnels | tokio TcpListener |
| **Command Executor** | Execute lifecycle commands (start, stop, restart) | std::process::Command |
| **Config Manager** | Load YAML config, apply NCC deltas without restart | serde, notify (fsnotify) |

### 3.3 Agent State Machine

```
                    ┌──────────┐
          ┌─────────│  OFFLINE │◄────────┐
          │         └────┬─────┘         │
          │  register    │               │ heartbeat timeout
          ▼              │               │ or unreachable
┌──────────────────┐    │               │
│   REGISTERING    │    │               │
└────────┬─────────┘    │               │
         │ success      ▼               │
         │         ┌──────────┐         │
         └────────▶│  READY   │─────────┘
                   └────┬─────┘
                        │
              ┌─────────┼─────────┐
              ▼         │         ▼
       ┌──────────┐    │   ┌──────────┐
       │ DEGRADED │    │   │ UPDATING │
       │(partial) │    │   │(in-place)│
       └──────────┘    │   └──────────┘
                        │
                        ▼
                ┌──────────────┐
                │  SHUTDOWN    │
                │(graceful)    │
                └──────────────┘
```

---

## 4. Communication Flow

### 4.1 Agent Registration & Authentication

```
Agent                              NCC                              Database
  │                                  │                                  │
  │── TLS Handshake ────────────────▶│                                  │
  │── RegisterAgent(agent_id,        │                                  │
  │     cert, version, host_info) ──▶│                                  │
  │                                  │── Validate Certificate ─────────▶│
  │                                  │◀── OK ─────────────────────────│
  │                                  │── Insert/Update Agent ──────────▶│
  │                                  │◀── OK ─────────────────────────│
  │◀── RegisterResponse(             │                                  │
  │     session_token,               │                                  │
  │     initial_config,              │                                  │
  │     route_table_snapshot) ──────│                                  │
  │                                  │                                  │
  │── Start Heartbeat Stream ───────▶│                                  │
```

### 4.2 Heartbeat Flow

```
Agent (250ms loop)                  NCC
  │                                   │
  │── Heartbeat {                     │
  │     status: READY,                │
  │     cpu: 23.5, ram: 67.2,         │
  │     disk: 45.1,                   │
  │     active_connections: 12,       │
  │     active_tunnels: 4,            │
  │     uptime: 86400                 │
  │   } ─────────────────────────────▶│
  │                                   │── Update agent status
  │                                   │── Check health thresholds
  │                                   │── Update dashboard cache
  │◀── HeartbeatResponse {            │
  │     config_delta: { ... },        │
  │     commands: [],                 │
  │     route_delta: { ... }          │
  │   } ─────────────────            │
  │                                   │
```

### 4.3 Tunnel Establishment

```
Agent A            NCC                   Agent B
  │                  │                      │
  │── RequestTunnel  │                      │
  │   (target: B) ──▶│                      │
  │                  │── Authorize peer ────▶│
  │                  │◀── Approved ─────────│
  │◀── TunnelConfig  │                      │
  │   (B_addr, cert, │                      │
  │    session_key)  │                      │
  │                  │                      │
  │── TLS Connect ──────────────────────────▶│
  │── Auth Handshake ───────────────────────▶│
  │◀── Session Established ─────────────────│
  │══ Data Stream (multiplexed) ════════════│
```

---

## 5. Deployment Models

### 5.1 Single Node (Dev / POC)

```
┌─────────────────────────────────────────────┐
│  Docker Compose                              │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐     │
│  │   NCC    │ │PostgreSQL│ │  Redis   │     │
│  │  :8080   │ │  :5432   │ │  :6379   │     │
│  └──────────┘ └──────────┘ └──────────┘     │
│  ┌──────────┐ ┌──────────┐                  │
│  │  NATS    │ │ Prometheus│                  │
│  │  :4222   │ │  :9090   │                  │
│  └──────────┘ └──────────┘                  │
│  + Agent on same host for testing           │
└─────────────────────────────────────────────┘
```

### 5.2 Production (Kubernetes)

```
┌─────────────────────────────────────────────────────┐
│  Kubernetes Cluster (3+ nodes)                       │
│                                                      │
│  ┌────────────────┐  ┌────────────────┐              │
│  │  NCC Pod x3    │  │  Dashboard Pod │              │
│  │  (Go, HPA)     │  │  (React, Nginx)│              │
│  └────────────────┘  └────────────────┘              │
│                                                      │
│  ┌────────────────┐  ┌────────────────┐              │
│  │ PostgreSQL     │  │  Redis Cluster │              │
│  │ (Primary+Rep)  │  │  (Sentinel)    │              │
│  └────────────────┘  └────────────────┘              │
│                                                      │
│  ┌────────────────┐  ┌────────────────────────┐      │
│  │ NATS Cluster   │  │ Vault (PKI + Secrets)  │      │
│  └────────────────┘  └────────────────────────┘      │
│                                                      │
│  ┌──────────────────────────────────────────┐        │
│  │ Prometheus + Grafana + Loki (Observability)│       │
│  └──────────────────────────────────────────┘        │
└─────────────────────────────────────────────────────┘
                          │
         ┌────────────────┼────────────────┐
         ▼                ▼                ▼
    ┌─────────┐     ┌─────────┐     ┌─────────┐
    │ Agent   │     │ Agent   │     │ Agent   │
    │Server 1 │     │Server 2 │     │Server N │
    └─────────┘     └─────────┘     └─────────┘
```

### 5.3 HA / Multi-Site

- Active-active NCC with Raft consensus for critical state
- Cross-DC service discovery with geo-preference routing
- Tunnel mesh between DCs for encrypted inter-DC traffic
- Backup tunnels for failover

---

## 6. Technology Stack

| Component | Technology | Justification |
|---|---|---|
| **NCC Backend** | Go 1.22+ | High concurrency, single binary, excellent gRPC support, AlgoIQ primary language |
| **Agent** | Rust | Zero-cost abstractions, memory safety, < 30 MB binary, < 50 MB RAM |
| **Database** | PostgreSQL 16 | ACID, JSONB for flexible metadata, full-text search, row-level security |
| **Cache** | Redis 7 | Sub-ms latency, pub/sub, rate limiting, session store |
| **Message Bus** | NATS | Lightweight, high-throughput, Go-native, at-least-once |
| **PKI / Secrets** | HashiCorp Vault | Certificate lifecycle, secret rotation, encryption-as-a-service |
| **Dashboard** | React + TypeScript | Component ecosystem, TypeScript safety, large community |
| **API Gateway** | Built-in (Go chi/gin) | Single binary deployment, no external dependency |
| **Metrics** | Prometheus + Grafana | Industry standard, rich ecosystem |
| **Logs** | Loki (via OpenTelemetry) | Efficient log aggregation with Grafana integration |
| **Containers** | Docker + Kubernetes | Industry standard orchestration |
| **gRPC** | tonic (Rust), google.golang.org/grpc (Go) | Bidirectional streaming, protobuf, performance |

---

## 7. Security Architecture

| Layer | Mechanism | Details |
|---|---|---|
| Agent ↔ NCC | mTLS 1.3 | X.509 certificates issued by Vault CA; pinning |
| Agent ↔ Agent | mTLS 1.3 + zstd | Per-tunnel certificates; session key rotation |
| Browser ↔ NCC | TLS 1.3 + JWT | OIDC/SAML integration points; MFA support |
| Secrets at Rest | AES-256-GCM | Vault transit encryption |
| Database at Rest | AES-256 | PostgreSQL TDE or disk encryption |
| Authentication (Human) | JWT (RS256) + Refresh Tokens | Stateless; refresh rotation; configurable TTL |
| Authorization | RBAC | Roles: super_admin, admin, operator, viewer, auditor |
| Audit | Immutable append-only | Every mutating action recorded with actor, target, diff |

---

## 8. Scalability Targets

| Component | Strategy | Target |
|---|---|---|
| NCC | Horizontal (HPA) | 10,000 agents per NCC instance |
| Database | Read replicas + partitioning | 10 TB operational data |
| Redis | Cluster / Sentinel | 100K ops/sec |
| Agents | One per server | 5,000 concurrent agents per NCC cluster |
| Tunnels | Per-agent limit | 10,000 channels per tunnel |

---

## 9. Fault Tolerance

- Agents operate with local cache when NCC unreachable
- Agent reconnection with exponential backoff (1s → 60s cap)
- NCC stateless design — session state in Redis; any instance can serve
- Database streaming replication with automated failover
- Graceful degradation: health monitoring continues with last-known state
- Circuit breakers on all external calls

---

## 10. Communication Protocol Summary

| Path | Protocol | Encryption | Pattern |
|---|---|---|---|
| Agent → NCC (control) | gRPC bidirectional stream | mTLS 1.3 | Persistent, 250ms heartbeat |
| Agent → Agent (data) | Custom binary over TCP | mTLS 1.3 | Multiplexed, compressed |
| Browser → NCC | REST + WebSocket | TLS 1.3 | Request-response + push |
| SDK → NCC | gRPC | mTLS 1.3 | Client streaming |
| NCC → External (SMTP, Slack) | HTTPS | TLS 1.3 | Outbound webhooks |

---

*Document Status: Review*
*Next Review: 2026-08-01*
