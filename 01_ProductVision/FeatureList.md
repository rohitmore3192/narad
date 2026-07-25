# Narad Feature List with MoSCoW Prioritization

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Feature List (MoSCoW Prioritized) |
| **Version** | v1.0.0 |
| **Status** | Approved |
| **Owner** | Product Manager |
| **Last Updated** | 2026-07-18 |
| **Classification** | Internal - Confidential |

---

## MoSCoW Definitions

| Priority | Symbol | Meaning | Sprints |
|---|---|---|---|
| **Must** | `[M]` | Non-negotiable for launch. Platform cannot function without it. | 1-12 (Phase 1-2) |
| **Should** | `[S]` | Important but not critical. Includes workaround or can be deferred by 1 phase. | 13-18 (Phase 3) |
| **Could** | `[C]` | Desirable but not necessary. Included if time and resources permit. | 19-26 (Phase 4-5) |
| **Won't** | `[W]` | Explicitly excluded for now. Planned for future phases or releases. | 27-30 (Phase 6+) |

---

## 1. Core Platform (Sprints 7-12)

### 1.1 Authentication & RBAC

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-001 | User authentication (login, logout, token refresh) | Must | 7 |
| F-002 | RBAC with roles, permissions, and role assignments | Must | 8 |
| F-003 | OIDC/SAML integration with enterprise IdPs | Should | 8 |
| F-004 | Agent authentication (certificate + token) | Must | 7 |
| F-005 | Multi-factor authentication (MFA) for human users | Should | 8 |
| F-006 | Session management with configurable timeout | Must | 7 |
| F-007 | Service account management for machine-to-machine | Must | 8 |

### 1.2 Organization / Environment / Site Management

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-008 | Organization CRUD with multi-level hierarchy | Must | 9 |
| F-009 | Environment management (Dev, Staging, UAT, Prod) | Must | 9 |
| F-010 | Site/data center management | Should | 9 |
| F-011 | Environment-specific configuration overrides | Must | 9 |
| F-012 | Cross-environment visibility with RBAC | Should | 9 |

### 1.3 Server Registry

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-013 | Server CRUD with full metadata (hostname, IP, OS, HW) | Must | 10 |
| F-014 | Agent-based auto-registration and discovery | Must | 10 |
| F-015 | Server hardware inventory collection (CPU, RAM, Disk, Network) | Must | 10 |
| F-016 | Server health heartbeat and reachability tracking | Must | 10 |
| F-017 | Server grouping by environment, cluster, tags | Should | 10 |
| F-018 | Bulk server import/export (CSV, JSON) | Should | 10 |
| F-019 | Server change history and audit log | Must | 10 |
| F-020 | Agentless discovery via SSH/WinRM | Could | 10 |

### 1.4 Software Registry

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-021 | Software CRUD (name, version, vendor, path, ports) | Must | 11 |
| F-022 | Agent-side software discovery (process/port scanning) | Must | 11 |
| F-023 | Windows EXE registration | Must | 11 |
| F-024 | Windows Service registration | Must | 11 |
| F-025 | Linux Service (systemd) registration | Must | 11 |
| F-026 | Docker container registration | Should | 11 |
| F-027 | Kubernetes workload registration | Should | 11 |
| F-028 | Software version tracking and history | Must | 11 |
| F-029 | Software health checks (HTTP, TCP, Process) | Must | 11 |
| F-030 | Software dependency mapping | Should | 11 |
| F-031 | Drift detection (actual vs expected state) | Could | 11 |
| F-032 | Software lifecycle (start/stop/restart commands) | Could | 11 |

### 1.5 Service Registry

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-033 | Service CRUD with type, endpoints, health, metadata | Must | 12 |
| F-034 | Internal engine registration (Ganesh, Lakshmi, Surya, etc.) | Must | 12 |
| F-035 | API endpoint registration | Must | 12 |
| F-036 | Database service registration | Must | 12 |
| F-037 | AI service registration | Could | 12 |
| F-038 | Third-party system registration | Should | 12 |
| F-039 | Service-to-server and service-to-software mapping | Must | 12 |
| F-040 | Service health aggregation from all instances | Must | 12 |

---

## 2. Connectivity Platform (Sprints 13-18)

### 2.1 Connection Registry

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-041 | Connection CRUD (source, destination, protocol, auth) | Must | 13 |
| F-042 | Multi-protocol support (REST, WS, gRPC, TCP, Kafka, FIX) | Must | 13 |
| F-043 | Connection templates for common patterns | Should | 13 |
| F-044 | Connection wizard (step-by-step guided setup) | Should | 13 |
| F-045 | Connection health checks per protocol type | Must | 13 |
| F-046 | Connection priority and QoS | Could | 13 |
| F-047 | Connection topology visualization | Should | 13 |

### 2.2 Tunnel Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-048 | Persistent encrypted tunnels between agents | Must | 14 |
| F-049 | mTLS 1.3 with certificate pinning | Must | 14 |
| F-050 | Session multiplexing (10,000+ channels per tunnel) | Must | 14 |
| F-051 | Binary frame protocol (magic, version, type, CRC32) | Must | 14 |
| F-052 | Compression (zstd, configurable level) | Should | 14 |
| F-053 | Flow control (credit-based, per-channel backpressure) | Should | 14 |
| F-054 | Auto-reconnection with inflight message replay | Must | 14 |
| F-055 | NAT traversal (STUN/TURN) | Could | 14 |
| F-056 | WireGuard integration | Could | 14 |

### 2.3 Heartbeat & Health Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-057 | Bidirectional gRPC streaming heartbeat (250ms) | Must | 15 |
| F-058 | System metrics in heartbeat (CPU, RAM, Disk, Network) | Must | 15 |
| F-059 | Health status model (Healthy, Degraded, Unhealthy, Unknown) | Must | 15 |
| F-060 | Active health checks (HTTP, TCP, gRPC, Script) | Must | 15 |
| F-061 | Passive health checks from live traffic | Should | 15 |
| F-062 | Health score aggregation (0-100) | Must | 15 |
| F-063 | Dependency-aware health status | Should | 15 |
| F-064 | SLI/SLO definition and tracking | Should | 15 |

### 2.4 Service Discovery

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-065 | Agent-side dynamic service discovery | Must | 16 |
| F-066 | Central service registry with instance tracking | Must | 16 |
| F-067 | Capability exchange between services | Should | 16 |
| F-068 | Health-aware discovery (only healthy instances) | Must | 16 |
| F-069 | Built-in DNS server for name resolution | Should | 16 |
| F-070 | Discovery cache with push invalidation | Must | 16 |
| F-071 | Multi-DC discovery (prefer local, fallback remote) | Could | 16 |

### 2.5 Routing Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-072 | Smart routing computation from registry + topology + health | Must | 17 |
| F-073 | Load balancing (RoundRobin, Weighted, LeastConn, ConsistentHash) | Must | 17 |
| F-074 | Failover with configurable chains | Must | 17 |
| F-075 | Retry policies with backoff, idempotency, budgets | Must | 17 |
| F-076 | Geographic routing (prefer same DC/region) | Should | 17 |
| F-077 | Canary deployments with automatic rollback | Could | 17 |
| F-078 | Route analytics per route (latency, errors, throughput) | Should | 17 |

### 2.6 Narad Bridge SDK

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-079 | Go SDK (primary implementation language) | Must | 18 |
| F-080 | Python SDK | Should | 18 |
| F-081 | Node.js SDK | Should | 18 |
| F-082 | Java SDK | Should | 18 |
| F-083 | .NET SDK | Could | 18 |
| F-084 | C++ SDK | Could | 18 |

---

## 3. Product Connectors (Sprints 19-22)

### 3.1 EXE Connector Framework

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-085 | Named Pipes connector for Windows EXEs | Must | 19 |
| F-086 | Shared Memory connector | Should | 19 |
| F-087 | TCP connector fallback | Must | 19 |
| F-088 | REST connector wrapper | Should | 19 |
| F-089 | TalkDelta connector | Must | 19 |
| F-090 | Vega connector | Must | 19 |
| F-091 | TalkOffice connector | Should | 19 |
| F-092 | EXE process health monitoring | Must | 19 |

### 3.2 Engine Connector Framework

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-093 | Ganesh (analytics engine) connector | Must | 20 |
| F-094 | Lakshmi (data engine) connector | Must | 20 |
| F-095 | Surya (execution engine) connector | Must | 20 |
| F-096 | Chitragupta (audit engine) connector | Must | 20 |
| F-097 | OMS connector | Must | 20 |
| F-098 | RMS connector | Must | 20 |
| F-099 | Kavach (security engine) connector | Should | 20 |
| F-100 | Manthan (ML engine) connector | Should | 20 |
| F-101 | Generic engine adapter for future engines | Should | 20 |

### 3.3 Database Connector Framework

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-102 | PostgreSQL connector | Must | 21 |
| F-103 | Redis connector | Must | 21 |
| F-104 | SQL Server connector | Should | 21 |
| F-105 | SQLite connector | Could | 21 |
| F-106 | MySQL connector | Should | 21 |

### 3.4 External Connector Marketplace

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-107 | FIX protocol connector | Must | 22 |
| F-108 | XTS trading platform connector | Must | 22 |
| F-109 | Kafka connector | Should | 22 |
| F-110 | NATS connector | Should | 22 |
| F-111 | RabbitMQ connector | Should | 22 |
| F-112 | Zerodha broker connector | Could | 22 |
| F-113 | Angel One broker connector | Could | 22 |
| F-114 | TradingView connector | Could | 22 |
| F-115 | Connector plugin API for third-party development | Should | 22 |

---

## 4. Observability (Sprints 23-26)

### 4.1 Monitoring Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-116 | System metrics collection (CPU, RAM, Disk, Network) | Must | 23 |
| F-117 | API metrics (latency, request rate, error rate) | Must | 23 |
| F-118 | Tunnel metrics (bytes, channels, compression ratio) | Must | 23 |
| F-119 | Prometheus metrics export | Must | 23 |
| F-120 | Grafana dashboard auto-provisioning | Should | 23 |
| F-121 | Real-time metrics streaming via WebSocket | Should | 23 |
| F-122 | Trend analysis (1h/6h/24h/7d/30d) | Should | 23 |
| F-123 | Anomaly detection on metrics | Could | 23 |

### 4.2 Logging Platform

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-124 | Centralized log collection from all agents | Must | 24 |
| F-125 | Full-text log search with field filters | Must | 24 |
| F-126 | Audit trail (immutable, append-only) | Must | 24 |
| F-127 | Log viewer with infinite scroll | Must | 24 |
| F-128 | Live log tail via WebSocket | Should | 24 |
| F-129 | Log retention policies (system 30d, security 90d, audit 1y) | Must | 24 |
| F-130 | Log export (CSV, JSON) | Could | 24 |
| F-131 | Correlation ID propagation across all services | Must | 24 |

### 4.3 Alert Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-132 | Alert rule engine (metric thresholds, state changes, log patterns) | Must | 25 |
| F-133 | Email notification channel | Must | 25 |
| F-134 | WhatsApp notification channel | Should | 25 |
| F-135 | Telegram notification channel | Should | 25 |
| F-136 | Slack notification channel | Must | 25 |
| F-137 | Microsoft Teams notification channel | Should | 25 |
| F-138 | SMS notification channel | Could | 25 |
| F-139 | Alert grouping and inhibition | Should | 25 |
| F-140 | Escalation policies (multi-tier, time-based) | Must | 25 |
| F-141 | Maintenance window scheduling | Should | 25 |
| F-142 | Alert templates (per-channel customizable messages) | Should | 25 |

### 4.4 RCA Engine

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-143 | Event correlation (alerts, logs, metrics, topology changes) | Must | 26 |
| F-144 | Dependency graph traversal for failure propagation | Must | 26 |
| F-145 | Incident timeline reconstruction | Must | 26 |
| F-146 | Probable root cause ranking with confidence scores | Should | 26 |
| F-147 | Remediation suggestion generation | Should | 26 |
| F-148 | Auto-generated RCA reports | Should | 26 |
| F-149 | Knowledge Base linking for known issues | Should | 26 |

---

## 5. Enterprise Platform (Sprints 27-30)

### 5.1 AI Assistant

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-150 | Natural language chat interface | Should | 27 |
| F-151 | RAG over Knowledge Base and documentation | Should | 27 |
| F-152 | AI-assisted log analysis | Could | 27 |
| F-153 | AI-assisted RCA | Could | 27 |
| F-154 | Natural language knowledge search | Should | 27 |
| F-155 | AI health analysis and recommendations | Could | 27 |

### 5.2 Security Platform

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-156 | mTLS enforcement across all internal traffic | Must | 28 |
| F-157 | HashiCorp Vault integration | Must | 28 |
| F-158 | Automated certificate lifecycle management | Must | 28 |
| F-159 | Centralized secret management | Must | 28 |
| F-160 | Audit policies and compliance reporting | Must | 28 |
| F-161 | Connection authorization policies | Should | 28 |

### 5.3 High Availability

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-162 | Active-active control plane with leader election | Should | 29 |
| F-163 | Raft consensus for critical state | Should | 29 |
| F-164 | Redundant tunnel paths | Should | 29 |
| F-165 | Disaster recovery (automated backup/restore, configurable RPO/RTO) | Should | 29 |
| F-166 | Multi-site/multi-DC support | Should | 29 |
| F-167 | Zero-downtime rolling upgrades | Should | 29 |

### 5.4 Release Candidate

| ID | Feature | Priority | Sprint |
|---|---|---|---|
| F-168 | Full regression testing | Must | 30 |
| F-169 | Performance benchmarking | Must | 30 |
| F-170 | Security audit (penetration testing, SAST, dependency scan) | Must | 30 |
| F-171 | Documentation freeze and final review | Must | 30 |
| F-172 | User manual | Must | 30 |
| F-173 | Administrator guide | Must | 30 |
| F-174 | Developer guide | Must | 30 |
| F-175 | API documentation | Must | 30 |
| F-176 | Release notes | Must | 30 |
| F-177 | Installation guide | Must | 30 |
| F-178 | Training material | Should | 30 |
| F-179 | Production readiness review | Must | 30 |

---

## Summary

| Priority | Count | Percentage |
|---|---|---|
| **Must** | 98 | 54.7% |
| **Should** | 55 | 30.7% |
| **Could** | 26 | 14.5% |
| **Won't (deferred)** | 0 | 0% |
| **Total** | **179** | **100%** |

---

## Priority Distribution by Phase

| Phase | Must | Should | Could | Total |
|---|---|---|---|---|
| Phase 1: Foundation (Sprints 1-6) | — | — | — | Documentation only |
| Phase 2: Core Platform (Sprints 7-12) | 27 | 11 | 5 | 43 |
| Phase 3: Connectivity (Sprints 13-18) | 21 | 14 | 5 | 40 |
| Phase 4: Connectors (Sprints 19-22) | 17 | 10 | 9 | 36 |
| Phase 5: Observability (Sprints 23-26) | 17 | 12 | 3 | 32 |
| Phase 6: Enterprise (Sprints 27-30) | 16 | 8 | 4 | 28 |
| **Total** | **98** | **55** | **26** | **179** |

---

*Document Status: Approved*
*Next Review: Per sprint review cycle*
