# Narad V3 — Architecture Improvement Plan

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Architecture Improvement Plan |
| **Version** | v3.0.0 |
| **Status** | Draft |
| **Author** | Chief Software Architect |
| **Previous Version** | v2.0.0 (Current Implementation) |
| **Target Readiness** | 95%+ Production Ready |
| **Classification** | Internal - Confidential |

---

## Executive Summary

The Narad V2 audit revealed a platform with excellent documentation and architecture but only ~38% implementation completeness. Critical security features (mTLS) are non-functional, the agent lacks real tunnel capabilities, and 10 major modules are missing entirely. This plan transforms Narad from a connectivity orchestrator into a complete **Infrastructure Operating System** while preserving all existing working modules.

**Core Architectural Principle**: Narad is a **controller**, not a replacement. It controls PM2, IIS, Docker, Reverse Proxies, Tunnels, and Ports — it does not reimplement them. All execution flows through the Agent. The NCC is the brain; the Agent is the muscle.

---

# PART 1: COMPREHENSIVE GAP ANALYSIS (V2 vs V3)

---

## 1.1 Classification Legend

| Classification | Definition | Count |
|---|---|---|
| **Production Ready** | Fully functional, tested, secure | 12 modules |
| **Needs Improvement** | Works but has gaps or bugs | 8 modules |
| **Missing Module** | Entirely absent | 10 modules |
| **Prototype** | Functional skeleton, not production | 5 modules |
| **Stub** | Placeholder code, non-functional | 7 modules |
| **Technical Debt** | Works but violates standards | 4 items |
| **Architecture Debt** | Design flaw requiring refactor | 3 items |
| **Security Debt** | Security feature missing/broken | 4 items |
| **Performance Debt** | Scaling/performance issue | 3 items |

---

## 1.2 Module-by-Module Classification

### PRODUCTION READY (Preserve as-is)

| Module | Component | Location | Notes |
|---|---|---|---|
| Server Registry | Full CRUD + Agent Auto-Registration | `server_handler.go`, `agent.rs` | Keep |
| Org/Env/Site Management | Hierarchy + Scoped RBAC | `org_handler.go` | Keep |
| Connection Manager | Multi-protocol CRUD + Health | `connection_handler.go` | Keep |
| Service Registry | Discovery + Instance Tracking | `service_handler.go`, `discovery_handler.go` | Keep |
| Software Registry | CRUD + Health Checks | `software_handler.go` | Keep |
| API Registry | CRUD + OpenAPI Import | `api_handler.go` | Keep |
| Auth System | JWT + RBAC + TOTP 2FA | `auth/` package | Keep |
| WebSocket Hub | Channel-based Broadcasting | `websocket.go` | Keep |
| NATS Event Bus | Domain Event Publishing | `events.go` | Keep |
| Redis Client | Connection + Health Check | `infra.go` | Keep |
| Config System | Env-var Based + Validation | `config.go` | Keep |
| Database Schema | 12 Tables + Migrations | `06_Database/` | Keep |

### NEEDS IMPROVEMENT (Enhance, don't rewrite)

| Module | Current State | Required Improvement |
|---|---|---|
| **Agent Heartbeat** | Opens new stream per heartbeat instead of persistent stream | Convert to true bidirectional persistent gRPC stream |
| **Agent Command Dispatch** | `restart`/`stop`/`update` only log — no execution | Implement real command execution via OS process control |
| **Dashboard** | Static cards + hardcoded demo data | Connect to live APIs, remove fake numbers, add real charts |
| **Topology Page** | 13 hardcoded nodes, 20-iteration physics | Replace with live data from API + D3.js/vis.js force graph |
| **Alert Engine** | Rules + CRUD functional, delivery broken | Fix notification delivery (see Critical Fixes) |
| **RCA Engine** | Incidents + timeline functional, reports basic | Enhance with real dependency graph traversal |
| **Log Search** | ILIKE-based, no full-text indexing | Add PostgreSQL full-text search (tsvector/GIN) |
| **AI Orchestrator** | Event loop solid, scheduler imprecise (`Minute()%10`) | Use proper cron library (robfig/cron) |

### MISSING MODULE (Build from scratch)

| # | Module | Specification |
|---|---|---|
| 1 | **PM2 Manager** | Auto-discover, full lifecycle, logs, cluster, env vars, deploy |
| 2 | **Port Manager** | Scan, reserve, allocate, conflict detect, history, analytics |
| 3 | **Hosting Manager** | NodeJS, NextJS, React, ASP.NET, Python, Java, Go, Docker |
| 4 | **Reverse Proxy Controller** | IIS, Traefik, HAProxy, Apache, Nginx config management |
| 5 | **Tunnel Manager V3** | SSH, WireGuard, Tailscale, Cloudflare, FRP, OpenVPN, Mesh |
| 6 | **Infrastructure Manager** | Unified view of servers/apps/processes/ports/services/DBs |
| 7 | **Deployment Manager** | Git integration, one-click deploy, rollback, queue, analytics |
| 8 | **Infrastructure Monitoring** | Extended: GPU, temperature, swap, bandwidth, per-process |
| 9 | **AI Infrastructure Brain** | Predictive: CPU spike, memory leak, tunnel failure, scaling |
| 10 | **Infrastructure Digital Twin** | Live topology, tunnel map, port map, process graph, traffic |

### PROTOTYPE (Needs hardening)

| Module | Current State | Required Action |
|---|---|---|
| AI Agents (5 core) | Sentinel + TunnelMaster + LatencyOptimizer + ServiceGuardian + DependencyAnalyzer | Hardening: fix stub handlers, add retry logic, proper error handling |
| AI Agents (8 extended) | LogIntelligence + RCA + SelfHealing + CapacityPlanner + SecuritySentinel + KnowledgeManager + OperationsAnalyst + ConnectorManager | Hardening: real growth rates, remove hardcoded MTTR/uptime |
| LLM Router | DeepSeek + OpenAI + Claude + Local, all functional | Hardening: add connection pooling, circuit breaker for LLM calls |
| Governance Engine | Advisory/Approval/Autonomous modes, approval workflow | Hardening: add approval SLA timers, auto-escalation |
| Digital Twin | Snapshot + 3 simulations | Hardening: expand to 20+ simulation scenarios |

### STUB (Replace with real implementation)

| Component | Current Stub | Required Implementation |
|---|---|---|
| **Notifier (Email)** | Constructs email, attempts SMTP to hardcoded host | Configurable SMTP with TLS, template engine, retry |
| **Notifier (Slack)** | Builds JSON, discards payload (`_ = payload`) | Real HTTP POST to Slack webhook URL |
| **Notifier (Teams/WhatsApp/Telegram/SMS/Webhook/PagerDuty)** | `default` case returns nil | Full channel implementations with provider APIs |
| **Backup Restore** | Placeholder string "Ready to restore" | Real config serialization + DB dump orchestration + restore pipeline |
| **Prometheus UpdateMetrics()** | Empty function body | Real DB queries to update all 4 gauges every 15s |
| **Capacity Forecasts** | 6 hardcoded forecast strings | Real trend analysis from time-series data |
| **Sysinfo Disk Metrics** | `disk_total_gb: 0.0, disk_used_gb: 0.0` | Real disk usage via `sysinfo` crate API |

### TECHNICAL DEBT

| # | Debt Item | Impact | Resolution |
|---|---|---|---|
| TD-1 | Rust agent has **zero tests** | High risk of regressions | Add unit + integration test suite |
| TD-2 | Dashboard hardcodes demo data (40 servers, 38 online, 147 APIs, 13 agents) | Misleading to users | Replace with live API data, `0` fallback |
| TD-3 | Go backend has no integration tests | DB logic untested | Add testcontainers-based integration tests |
| TD-4 | Agent binary is Windows-only `.exe` | No Linux deployment possible | Cross-compile for linux/amd64, linux/arm64 |

### ARCHITECTURE DEBT

| # | Debt Item | Impact | Resolution |
|---|---|---|---|
| AD-1 | gRPC service methods written but **not registered** — unreachable | Agent communication broken | Generate `.proto` stubs, call `Register*Server()` |
| AD-2 | TLS config loaded then discarded (`_ = tlsCfg`) | HTTPS non-functional | Wire TLS into HTTP server; add auto-redirect HTTP→HTTPS |
| AD-3 | Redis cache + NATS pub initialized then discarded | Caching/events non-functional | Wire into middleware and handlers |

### SECURITY DEBT

| # | Debt Item | Severity | Resolution |
|---|---|---|---|
| SD-1 | Agent connects to NCC via **plaintext gRPC** (no TLS) | **CRITICAL** | Configure `rustls` on tonic channel using existing TLS config fields |
| SD-2 | NCC HTTP server runs plain HTTP (TLS loaded, discarded) | **CRITICAL** | Enable TLS on chi server, auto-redirect HTTP |
| SD-3 | JWT secret default is `dev-secret-change-in-production` | **CRITICAL** | Enforce non-default secret on startup, fail if unchanged |
| SD-4 | Agent tunnel requests create DB records but **no encrypted tunnel** | **HIGH** | Implement WireGuard tunnel establishment on agent |

### PERFORMANCE DEBT

| # | Debt Item | Impact | Resolution |
|---|---|---|---|
| PD-1 | Agent heartbeat opens new gRPC stream every 250ms | Network overhead 4x higher than persistent stream | Convert to long-lived bidirectional stream |
| PD-2 | No connection pooling for LLM HTTP calls | Latency spike per AI query | Add `http.Client` with connection pooling |
| PD-3 | Event bus channel capacity 1000, drops on overflow silently | Event loss under high load | Buffer to DB/NATS on overflow, add backpressure |

---

# PART 2: CRITICAL FIXES — SPRINT 1-4 (Weeks 1-8)

---

## Fix 1: mTLS Everywhere (Sprint 1 — Week 1-2)

### Agent Side (`agent/narad-agent/src/agent.rs`)

```
Current:  let channel = Channel::from_shared(cc_url)?.connect().await?;
Target:   let tls = ClientTlsConfig::new()
              .domain_name("ncc.narad.io")
              .ca_certificate(Certificate::from_pem(&config.tls.ca_file))
              .identity(Identity::from_pem(&config.tls.cert_file, &config.tls.key_file));
          let channel = Channel::from_shared(cc_url)?
              .tls_config(tls)?
              .connect().await?;
```

### NCC Side (`ncc/internal/grpcserver/grpc.go`)

```
Current:  grpc.NewServer()
Target:   grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{...})))
```

### NCC HTTP Server (`ncc/cmd/ncc/main.go`)

```
Current:  http.ListenAndServe(addr, r)
Target:   http.ListenAndServeTLS(addr, tlsCfg.CertFile, tlsCfg.KeyFile, r)
          // Also add HTTP→HTTPS redirect server on :80
```

### Acceptance Criteria
- [ ] Agent→NCC gRPC encrypted with TLS 1.3
- [ ] Browser→NCC HTTPS with valid certificate
- [ ] Plaintext connections rejected
- [ ] Certificate rotation works without restart

---

## Fix 2: Real Tunnel Implementation (Sprint 1-2 — Week 1-4)

### Architecture: Agent-Side Tunnel Manager

```
agent/src/tunnel/
├── mod.rs           # TunnelManager struct, Tunnel trait
├── wireguard.rs     # WireGuard tunnel implementation
├── ssh.rs           # SSH reverse tunnel implementation
├── frp.rs           # FRP client tunnel
├── cloudflare.rs    # Cloudflare Tunnel (cloudflared)
├── tailscale.rs     # Tailscale integration
├── openvpn.rs       # OpenVPN client management
├── mesh.rs          # Mesh networking (Nebula/Netmaker)
├── monitor.rs       # Tunnel health: latency, packet loss, bandwidth
└── failover.rs      # Automatic failover to backup tunnel
```

### WireGuard Implementation (Primary)

```
Agent creates WireGuard interface:
1. Generate private/public keypair
2. Send public key to NCC via gRPC
3. NCC allocates IP from tunnel subnet (100.64.0.0/10)
4. NCC returns peer config (NCC public key, endpoint, allowed IPs)
5. Agent configures wg0 interface via OS commands:
   - Linux: `wg set wg0 private-key /etc/wireguard/privatekey peer <ncc_pubkey> endpoint <ncc_ip>:51820 allowed-ips 100.64.0.0/10`
   - Windows: `wireguard /installtunnelservice C:\path\to\wg0.conf`
6. Agent monitors tunnel health via ICMP ping + wg show stats
7. On failure: exponential backoff reconnect, switch to backup tunnel
```

### Acceptance Criteria
- [ ] Agent can establish WireGuard tunnel to NCC
- [ ] Agent can establish WireGuard tunnel Agent→Agent (NCC-mediated)
- [ ] Tunnel auto-reconnects on failure
- [ ] Backup tunnel activates when primary fails
- [ ] Latency, packet loss, bandwidth monitored
- [ ] SSH tunnel option available as fallback
- [ ] Cloudflare Tunnel option for NAT traversal

---

## Fix 3: Notification Delivery (Sprint 2 — Week 3-4)

### Notifier Rewrite (`ncc/internal/notifier/`)

```
notifier/
├── notifier.go       # Notifier interface + router
├── email.go          # SMTP with TLS, templated emails
├── slack.go          # Slack Webhook/API
├── teams.go          # Microsoft Teams connector
├── whatsapp.go       # WhatsApp Business API (Twilio/360dialog)
├── telegram.go       # Telegram Bot API
├── sms.go            # Twilio/Vonage SMS
├── webhook.go        # Generic webhook with HMAC signing
├── pagerduty.go      # PagerDuty Events API v2
├── discord.go        # Discord Webhook
├── templates/        # Go html/template for each channel
└── notifier_test.go  # Tests with mock SMTP/webhook servers
```

### Acceptance Criteria
- [ ] Email delivered via configurable SMTP with TLS
- [ ] Slack message posted to configured webhook
- [ ] All 8 channels functional
- [ ] Retry with exponential backoff (3 attempts)
- [ ] Channel-level enable/disable
- [ ] Template customization per channel

---

## Fix 4: Disk + Network Metrics (Sprint 2 — Week 3-4)

### Agent `metrics.rs`

```
Current (stub):
  disk_total_gb: 0.0,
  disk_used_gb: 0.0,

Target:
  let disks = sysinfo::Disks::new_with_refreshed_list();
  let mut total = 0u64;
  let mut used = 0u64;
  for disk in disks.list() {
      total += disk.total_space();
      used += disk.total_space() - disk.available_space();
  }
  disk_total_gb: total as f64 / 1_073_741_824.0,
  disk_used_gb: used as f64 / 1_073_741_824.0,
```

```
Add network metrics:
  let networks = sysinfo::Networks::new_with_refreshed_list();
  let mut rx = 0u64;
  let mut tx = 0u64;
  for (_, net) in networks.iter() {
      rx += net.received();
      tx += net.transmitted();
  }
  // Compare with previous reading to calculate rates
```

### Acceptance Criteria
- [ ] Disk total/used reported accurately
- [ ] Network Rx/Tx bytes + rates reported
- [ ] Per-interface network stats available
- [ ] Bandwidth utilization calculated

---

## Fix 5: Prometheus Metrics Wiring (Sprint 3 — Week 5-6)

### `ncc/internal/infra/infra.go`

```
func UpdateMetrics(db *sqlx.DB) {
    var online int
    db.Get(&online, "SELECT COUNT(*) FROM servers WHERE status='online'")
    metrics.ServersOnline.Set(float64(online))
    
    var connections int
    db.Get(&connections, "SELECT COUNT(*) FROM connections WHERE status='connected'")
    metrics.ActiveConnections.Set(float64(connections))
    
    var tunnels int
    db.Get(&tunnels, "SELECT COUNT(*) FROM tunnels WHERE status='established'")
    metrics.ActiveTunnels.Set(float64(tunnels))
    
    var alerts int
    db.Get(&alerts, "SELECT COUNT(*) FROM alerts WHERE status='active'")
    metrics.ActiveAlerts.Set(float64(alerts))
}
```

### Acceptance Criteria
- [ ] All 4 Prometheus gauges updated every 15s
- [ ] Histogram + Counter collected by HTTP middleware
- [ ] Grafana dashboard shows live data
- [ ] AlertManager rules evaluate against real metrics

---

## Fix 6: Agent gRPC Service Registration (Sprint 3 — Week 5-6)

### Generate Protobuf Stubs

```
agent/proto/agent.proto → tonic-build → generated code
ncc/api/proto/agent/v1/agent.proto → protoc-gen-go-grpc → generated code
```

### `ncc/internal/grpcserver/grpc.go`

```
import pb "github.com/algoiq/narad/ncc/api/proto/agent/v1"

func NewAgentServer(db *sqlx.DB, addr string) *AgentServer {
    s := &AgentServer{db: db}
    lis, _ := net.Listen("tcp", addr)
    grpcServer := grpc.NewServer(grpc.Creds(tlsCreds))
    pb.RegisterAgentServiceServer(grpcServer, s)  // <-- THIS WAS MISSING
    reflection.Register(grpcServer)
    go grpcServer.Serve(lis)
    return s
}
```

### Acceptance Criteria
- [ ] Agent.RegisterAgent() callable via gRPC
- [ ] Agent.HeartbeatStream() bidirectional streaming works
- [ ] Agent.RequestTunnel() callable via gRPC
- [ ] gRPC reflection enabled for debugging

---

## Fix 7: Backup & Restore (Sprint 4 — Week 7-8)

### `ncc/internal/server/backup_handler.go` Rewrite

```
CreateBackup():
  1. Dump NCC config to JSON
  2. pg_dump narad database → compressed SQL file
  3. Tar both into timestamped archive
  4. Store metadata in backups table with file path + checksum
  5. Optionally upload to S3/MinIO

RestoreBackup(id):
  1. Fetch backup metadata by ID
  2. Validate archive integrity (checksum)
  3. Extract config + SQL dump
  4. Stop NCC (maintenance mode)
  5. pg_restore database
  6. Apply config
  7. Start NCC
  8. Verify health
  9. Log result

ScheduledBackup:
  - Cron-based: daily full, hourly incremental (WAL archiving)
  - Retention: 7 daily, 4 weekly, 3 monthly
```

### Acceptance Criteria
- [ ] Backup captures full NCC state (config + DB)
- [ ] Restore successfully recovers to backup point
- [ ] Backup integrity verified via SHA-256
- [ ] Scheduled backups run automatically
- [ ] Backup retention policy enforced

---

## Fix 8: Remove Hardcoded Demo Data (Sprint 4 — Week 7-8)

### Dashboard Changes

| Page | Current | Target |
|---|---|---|
| HomePage Stats | `total \|\| '40'`, `online \|\| '38'` | `total \|\| '0'` |
| Dashboard | Server count with `??` fallback | Real API data only |
| TopologyPage | 13 hardcoded nodes | Live data from `/api/v1/topology` |
| AlertsPage | Full API integration already | Keep, verify |
| LogsPage | 7 hardcoded log lines | Live data from `/api/v1/logs` |
| OrgList | 1 hardcoded org | Live API data |
| UserList | 1 hardcoded user | Live API data |
| ConnectionManager | Already live API | Keep |

### Acceptance Criteria
- [ ] Zero hardcoded numeric data displayed to users
- [ ] All pages gracefully handle empty state (0 servers, 0 connections)
- [ ] Skeleton loaders shown during API fetch
- [ ] Error states shown on API failure

---

# PART 3: V3 ENTERPRISE ARCHITECTURE

---

## 3.1 V3 Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        NARAD V3 ARCHITECTURE                            │
│                   "Infrastructure Operating System"                      │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│  ┌──────────────────────────────────────────────────────────────┐      │
│  │                    DASHBOARD (React/TS)                        │      │
│  │  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────┐  │      │
│  │  │Digital   │ │Topology  │ │Monitor   │ │AI Command Center │  │      │
│  │  │Twin      │ │Explorer  │ │Dashboard │ │+ Infrastructure  │  │      │
│  │  │          │ │          │ │          │ │Brain             │  │      │
│  │  └─────────┘ └──────────┘ └──────────┘ └──────────────────┘  │      │
│  └──────────────────────────┬───────────────────────────────────┘      │
│                             │ HTTPS + WSS (TLS 1.3 + JWT)              │
│  ┌──────────────────────────▼───────────────────────────────────┐      │
│  │              NCC — NARAD CONTROL CENTER (Go)                  │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │REST API  │ │WebSocket │ │gRPC Agent│ │AI Orchestrator│   │      │
│  │  │(chi)     │ │Hub       │ │Server    │ │+ LLM Router   │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │PM2       │ │Port      │ │Tunnel    │ │Deployment     │   │      │
│  │  │Controller│ │Manager   │ │Orch      │ │Orchestrator   │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │Reverse   │ │Hosting   │ │Backup/DR │ │Infra          │   │      │
│  │  │Proxy Ctrl│ │Manager   │ │Service   │ │Monitoring     │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  │                                                              │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │PostgreSQL│ │Redis     │ │NATS      │ │Prometheus     │   │      │
│  │  │(State)   │ │(Cache)   │ │(Events)  │ │(Metrics)      │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  └──────────────────────────┬───────────────────────────────────┘      │
│                             │ gRPC (mTLS 1.3)                          │
│  ┌──────────────────────────▼───────────────────────────────────┐      │
│  │              NARAD AGENT (Rust) — One per server               │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │PM2       │ │Port      │ │Tunnel    │ │Deployment     │   │      │
│  │  │Executor  │ │Scanner   │ │Manager   │ │Executor       │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │Monitoring│ │Reverse   │ │Windows   │ │IIS            │   │      │
│  │  │Collector │ │Proxy Mgr │ │Svc Mgr   │ │Manager        │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │      │
│  │  │Log       │ │Security  │ │Docker    │ │Host OS        │   │      │
│  │  │Collector │ │Enforcer  │ │Manager   │ │Interface      │   │      │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │      │
│  └──────────────────────────────────────────────────────────────┘      │
│                                                                         │
│  ┌──────────────────────────────────────────────────────────────┐      │
│  │              MANAGED INFRASTRUCTURE (external)                 │      │
│  │  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────────┐ │      │
│  │  │PM2   │ │IIS   │ │Docker│ │Wire- │ │Traefik│ │Windows   │ │      │
│  │  │      │ │      │ │      │ │Guard │ │/HAProxy│ │Services  │ │      │
│  │  └──────┘ └──────┘ └──────┘ └──────┘ └──────┘ └──────────┘ │      │
│  └──────────────────────────────────────────────────────────────┘      │
└─────────────────────────────────────────────────────────────────────────┘
```

### Key Architectural Principles

1. **NCC is the Brain** — All intelligence, scheduling, decision-making lives here
2. **Agent is the Muscle** — All execution, monitoring, OS interaction happens here
3. **Narad is a Controller** — Controls PM2/IIS/Docker/Tunnels; never replaces them
4. **Agent-First Execution** — NCC never runs commands directly on servers
5. **mTLS Everywhere** — All NCC↔Agent communication encrypted with TLS 1.3
6. **Event-Driven** — NATS as central event bus; all state changes published
7. **AI-Augmented** — 13+ AI agents monitor, predict, and self-heal

---

## 3.2 V3 Agent Architecture (Expanded)

```
agent/
├── Cargo.toml
├── proto/
│   ├── agent.proto           # Core agent gRPC (existing, enhanced)
│   ├── pm2.proto             # PM2 management commands
│   ├── port.proto            # Port scan/management commands
│   ├── hosting.proto         # Hosting/deployment commands
│   ├── tunnel.proto          # Tunnel management commands
│   ├── reverseproxy.proto    # Reverse proxy config commands
│   └── monitoring.proto      # Extended monitoring data
├── narad-agent/
│   ├── Cargo.toml
│   └── src/
│       ├── main.rs           # Entry point (existing, enhanced)
│       ├── config.rs         # Config (existing, enhanced)
│       ├── agent.rs          # Core agent lifecycle (existing, enhanced)
│       ├── metrics.rs        # System metrics collection (existing, fixed)
│       ├── ncc_client.rs     # gRPC client to NCC (existing, enhanced)
│       ├── heartbeat.rs      # Persistent heartbeat stream (NEW)
│       ├── command.rs        # Command dispatch + execution (NEW)
│       ├── pm2/              # PM2 Manager module (NEW)
│       │   ├── mod.rs
│       │   ├── discovery.rs  # Auto-discover PM2 processes
│       │   ├── lifecycle.rs  # Start/stop/restart/reload/delete
│       │   ├── logs.rs       # Log streaming
│       │   └── deploy.rs     # PM2 deploy command
│       ├── port/             # Port Manager module (NEW)
│       │   ├── mod.rs
│       │   ├── scanner.rs    # Port scanning (lsof/netstat/ss)
│       │   ├── reserve.rs    # Port reservation
│       │   └── monitor.rs    # Port usage monitoring
│       ├── hosting/          # Hosting Manager module (NEW)
│       │   ├── mod.rs
│       │   ├── nodejs.rs     # Node.js app management
│       │   ├── python.rs     # Python app management
│       │   ├── dotnet.rs     # ASP.NET management
│       │   ├── java.rs       # Java/JAR management
│       │   ├── go_bin.rs     # Go binary management
│       │   ├── rust_bin.rs   # Rust binary management
│       │   └── docker.rs     # Docker container management
│       ├── tunnel/           # Tunnel Manager module (NEW — see Fix 2)
│       │   ├── mod.rs
│       │   ├── wireguard.rs
│       │   ├── ssh.rs
│       │   ├── frp.rs
│       │   ├── cloudflare.rs
│       │   ├── tailscale.rs
│       │   ├── openvpn.rs
│       │   ├── mesh.rs
│       │   ├── monitor.rs
│       │   └── failover.rs
│       ├── reverseproxy/     # Reverse Proxy Controller (NEW)
│       │   ├── mod.rs
│       │   ├── iis.rs        # IIS via appcmd/WebAdministration
│       │   ├── traefik.rs    # Traefik YAML/TOML config
│       │   ├── haproxy.rs    # HAProxy config
│       │   ├── apache.rs     # Apache httpd config
│       │   └── nginx.rs      # Nginx config
│       ├── windows/          # Windows-specific management (NEW)
│       │   ├── mod.rs
│       │   ├── service.rs    # Windows Service Manager (sc.exe)
│       │   ├── iis.rs        # IIS Manager (appcmd)
│       │   └── registry.rs   # Windows Registry
│       ├── linux/            # Linux-specific management (NEW)
│       │   ├── mod.rs
│       │   ├── systemd.rs    # systemd service management
│       │   └── init.rs       # Init script management
│       ├── deployment/       # Deployment Executor (NEW)
│       │   ├── mod.rs
│       │   ├── git.rs        # Git clone/pull/checkout
│       │   ├── npm.rs        # npm/yarn/pnpm
│       │   ├── pip.rs        # pip/poetry
│       │   └── build.rs      # Build step execution
│       ├── monitoring/       # Extended monitoring (NEW)
│       │   ├── mod.rs
│       │   ├── gpu.rs        # GPU metrics (NVML)
│       │   ├── temperature.rs# CPU/GPU temp sensors
│       │   ├── process.rs    # Per-process CPU/RAM
│       │   └── bandwidth.rs  # Network bandwidth monitoring
│       └── security/         # Security Enforcer (NEW)
│           ├── mod.rs
│           ├── firewall.rs   # iptables/nftables/Windows Firewall
│           └── compliance.rs # CIS benchmark checks
└── narad-proto/              # Generated protobuf code
    ├── Cargo.toml
    ├── build.rs
    └── src/lib.rs
```

---

## 3.3 V3 NCC Architecture (Expanded)

```
ncc/
├── cmd/ncc/main.go                    # Entry point (existing, enhanced)
├── internal/
│   ├── server/                        # HTTP handlers (existing)
│   │   ├── server.go
│   │   ├── server_handler.go
│   │   ├── auth_handler.go
│   │   ├── user_handler.go
│   │   ├── org_handler.go
│   │   ├── software_handler.go
│   │   ├── service_handler.go
│   │   ├── connection_handler.go
│   │   ├── tunnel_handler.go          # Enhanced for V3 tunnels
│   │   ├── discovery_handler.go
│   │   ├── connector_handler.go
│   │   ├── observability_handler.go
│   │   ├── operations_handler.go
│   │   ├── backup_handler.go          # Rewritten
│   │   ├── enterprise_handler.go
│   │   ├── websocket.go
│   │   ├── events.go
│   │   ├── middleware.go
│   │   ├── cache.go
│   │   ├── seed.go
│   │   ├── pm2_handler.go             # NEW
│   │   ├── port_handler.go            # NEW
│   │   ├── hosting_handler.go         # NEW
│   │   ├── reverseproxy_handler.go    # NEW
│   │   ├── deployment_handler.go      # NEW
│   │   ├── infra_handler.go           # NEW
│   │   ├── tunnel_v3_handler.go       # NEW — WireGuard/SSH/etc.
│   │   ├── digitaltwin_handler.go     # NEW — Live topology
│   │   └── aibrain_handler.go         # NEW — Predictive AI
│   ├── auth/                          # Auth (existing)
│   ├── config/                        # Config (existing, enhanced)
│   ├── database/                      # Database (existing, enhanced)
│   ├── grpcserver/                    # gRPC (existing, fixed)
│   │   ├── grpc.go                    # Agent gRPC server
│   │   ├── pm2_server.go              # NEW — PM2 gRPC
│   │   ├── port_server.go             # NEW — Port gRPC
│   │   ├── tunnel_server.go           # NEW — Tunnel gRPC
│   │   └── hosting_server.go          # NEW — Hosting gRPC
│   ├── aiops/                         # AI (existing, enhanced)
│   │   ├── agents.go
│   │   ├── agents_ext.go
│   │   ├── handler.go
│   │   ├── intelligence.go
│   │   ├── llm.go
│   │   ├── orchestrator.go
│   │   ├── predictive.go              # NEW — Predictive analytics
│   │   └── advisor.go                 # NEW — Infra advisor
│   ├── infra/                         # Infrastructure (existing, fixed)
│   ├── notifier/                      # Notifier (existing, rewritten)
│   ├── pm2/                           # PM2 Controller (NEW)
│   │   └── pm2.go                     # PM2 orchestration logic
│   ├── port/                          # Port Manager (NEW)
│   │   ├── port.go                    # Port allocation logic
│   │   └── scanner.go                 # Scan orchestration
│   ├── hosting/                       # Hosting Manager (NEW)
│   │   └── hosting.go                 # Hosting orchestration
│   ├── reverseproxy/                  # Reverse Proxy Controller (NEW)
│   │   └── reverseproxy.go            # Proxy config management
│   ├── deployment/                    # Deployment Manager (NEW)
│   │   ├── deployment.go              # Deployment orchestration
│   │   └── git.go                     # Git integration
│   ├── tunnelv3/                      # Tunnel V3 Orchestrator (NEW)
│   │   ├── tunnel.go                  # Multi-tunnel orchestration
│   │   ├── wireguard.go               # WireGuard subnet management
│   │   └── failover.go                # Cross-tunnel failover
│   └── digitaltwin/                   # Digital Twin Engine (NEW)
│       ├── twin.go                    # Real-time infrastructure snapshot
│       ├── topology.go                # Live topology computation
│       └── simulation.go              # What-if simulation engine
├── api/proto/                         # Protobuf definitions (expanded)
│   └── agent/v1/
│       ├── agent.proto                # Existing, fixed
│       ├── pm2.proto                  # NEW
│       ├── port.proto                 # NEW
│       ├── tunnel.proto               # NEW
│       └── hosting.proto              # NEW
└── migrations/                        # DB migrations (expanded)
    ├── 000001_initialize_schema.up.sql
    ├── 000002_pm2_tables.up.sql       # NEW
    ├── 000003_port_tables.up.sql      # NEW
    ├── 000004_hosting_tables.up.sql   # NEW
    ├── 000005_tunnel_v3_tables.up.sql # NEW
    ├── 000006_deployment_tables.up.sql# NEW
    └── 000007_digitaltwin_tables.up.sql# NEW
```

---

# PART 4: NEW MODULE DESIGNS

---

## MODULE 1: PM2 Manager

### Philosophy: Narad controls PM2, does not replace it

```
┌─────────────────────────────────────────────────────┐
│                    NCC — PM2 Controller              │
│  ┌───────────────────────────────────────────────┐  │
│  │ PM2 Orchestrator                              │  │
│  │ • Multi-server PM2 dashboard aggregation      │  │
│  │ • Cross-server start/stop/restart             │  │
│  │ • Centralized log streaming                   │  │
│  │ • Deployment orchestration                    │  │
│  │ • AI-powered anomaly detection                │  │
│  └───────────────────┬───────────────────────────┘  │
│                      │ gRPC (mTLS)                  │
│  ┌───────────────────▼───────────────────────────┐  │
│  │ AGENT — PM2 Executor                          │  │
│  │ • `pm2 jlist` — parse JSON process list       │  │
│  │ • `pm2 start/stop/restart/reload/delete`      │  │
│  │ • `pm2 logs --json` — stream logs             │  │
│  │ • `pm2 deploy` — execute ecosystem deploy      │  │
│  │ • Parse `ecosystem.config.js`                 │  │
│  └───────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘

DATA FLOW:
1. NCC polls Agent for PM2 process list (every 5s via gRPC)
2. Agent executes `pm2 jlist`, parses JSON, returns structured data
3. NCC stores in pm2_processes table, broadcasts via WebSocket
4. User action (start/stop/etc) → NCC → Agent gRPC command → Agent runs `pm2 <action> <name>`
5. Agent streams PM2 logs to NCC via gRPC stream
6. NCC broadcasts logs to Dashboard via WebSocket
```

### Database: `pm2_processes`

```sql
CREATE TABLE pm2_processes (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    pm2_id INTEGER NOT NULL,          -- PM2 internal ID
    name VARCHAR(255) NOT NULL,
    namespace VARCHAR(100) DEFAULT 'default',
    status VARCHAR(50) NOT NULL,      -- online/stopping/stopped/launching/errored
    pid INTEGER,
    cpu_percent FLOAT DEFAULT 0,
    memory_mb FLOAT DEFAULT 0,
    uptime_seconds BIGINT DEFAULT 0,
    restarts INTEGER DEFAULT 0,
    unstable_restarts INTEGER DEFAULT 0,
    exec_mode VARCHAR(20),            -- fork_mode/cluster_mode
    instances INTEGER DEFAULT 1,
    node_version VARCHAR(20),
    script_path TEXT,
    exec_interpreter VARCHAR(255),
    watch BOOLEAN DEFAULT false,
    env JSONB DEFAULT '{}',
    axm_monitor JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(server_id, pm2_id)
);

CREATE TABLE pm2_logs (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    pm2_process_id BIGINT REFERENCES pm2_processes(id),
    stream VARCHAR(10) NOT NULL,      -- out/err
    message TEXT NOT NULL,
    timestamp TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE pm2_deployments (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    process_name VARCHAR(255) NOT NULL,
    version VARCHAR(50),
    branch VARCHAR(100),
    commit_hash VARCHAR(40),
    status VARCHAR(50),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### API Endpoints

```
GET    /api/v1/pm2/processes?server_id={id}     — List PM2 processes
GET    /api/v1/pm2/processes/{pm2_id}           — Get process detail
POST   /api/v1/pm2/processes/{pm2_id}/start     — Start process
POST   /api/v1/pm2/processes/{pm2_id}/stop      — Stop process
POST   /api/v1/pm2/processes/{pm2_id}/restart   — Restart process
POST   /api/v1/pm2/processes/{pm2_id}/reload    — Reload process
DELETE /api/v1/pm2/processes/{pm2_id}           — Delete process
GET    /api/v1/pm2/processes/{pm2_id}/logs      — Stream logs (SSE/WS)
GET    /api/v1/pm2/processes/{pm2_id}/env       — Get environment variables
PUT    /api/v1/pm2/processes/{pm2_id}/env       — Update env vars
POST   /api/v1/pm2/processes/{pm2_id}/scale     — Scale instances
POST   /api/v1/pm2/deploy                       — Trigger deployment
GET    /api/v1/pm2/deployments                  — Deployment history
```

---

## MODULE 2: Port Manager

### Philosophy: Central port intelligence for the entire infrastructure

```
┌─────────────────────────────────────────────────────┐
│                    NCC — Port Manager                │
│  ┌───────────────────────────────────────────────┐  │
│  │ Port Intelligence Engine                       │  │
│  │ • Global port allocation registry              │  │
│  │ • Conflict detection across servers            │  │
│  │ • Dynamic free port assignment                 │  │
│  │ • Port reservation with TTL                    │  │
│  │ • Port-to-application mapping                  │  │
│  │ • Historical usage analytics                   │  │
│  └───────────────────┬───────────────────────────┘  │
│                      │                              │
│  ┌───────────────────▼───────────────────────────┐  │
│  │ AGENT — Port Scanner                           │  │
│  │ • Linux: lsof -i, ss -tlnp, netstat          │  │
│  │ • Windows: netstat -ano, Get-NetTCPConnection  │  │
│  │ • Scan: TCP connect, SYN, UDP                  │  │
│  │ • Reserve port via OS (bind mock listener)     │  │
│  │ • Monitor port usage changes (inotify/polling)│  │
│  └───────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
```

### Database

```sql
CREATE TABLE port_allocations (
    id BIGSERIAL PRIMARY KEY,
    port_number INTEGER NOT NULL,
    protocol VARCHAR(10) NOT NULL CHECK (protocol IN ('tcp','udp')),
    server_id UUID REFERENCES servers(server_id),
    application_name VARCHAR(255),
    application_type VARCHAR(50),
    pm2_process_id BIGINT REFERENCES pm2_processes(id),
    allocated_by VARCHAR(100),           -- 'manual', 'narad_auto', 'pm2', 'docker'
    reserved_until TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    released_at TIMESTAMPTZ
);

CREATE TABLE port_scans (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    scan_type VARCHAR(20) NOT NULL,      -- 'full', 'quick', 'range'
    port_range_start INTEGER,
    port_range_end INTEGER,
    total_ports INTEGER,
    open_ports INTEGER,
    duration_ms INTEGER,
    scan_result JSONB,
    scanned_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE port_conflicts (
    id BIGSERIAL PRIMARY KEY,
    port_number INTEGER NOT NULL,
    protocol VARCHAR(10) NOT NULL,
    server_id_1 UUID REFERENCES servers(server_id),
    process_1 VARCHAR(255),
    server_id_2 UUID REFERENCES servers(server_id),
    process_2 VARCHAR(255),
    detected_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolution VARCHAR(50)               -- 'killed_old', 'reassigned', 'ignored'
);
```

### API Endpoints

```
POST   /api/v1/ports/scan?server_id={id}            — Trigger port scan
GET    /api/v1/ports?server_id={id}                  — List ports
GET    /api/v1/ports/conflicts                        — List conflicts
POST   /api/v1/ports/allocate                        — Allocate free port
POST   /api/v1/ports/{port}/reserve                  — Reserve specific port
DELETE /api/v1/ports/{port}/reserve                  — Release reservation
GET    /api/v1/ports/history?server_id={id}          — Port usage history
GET    /api/v1/ports/analytics                        — Global port analytics
```

---

## MODULE 3: Hosting Manager

### Supported Runtimes

| Runtime | Agent Implementation | Deploy Method |
|---|---|---|
| **Node.js** | `node app.js` or PM2 | `npm install && npm run build` |
| **Next.js** | `next start` | `npm install && npm run build` |
| **React (SPA)** | `npx serve -s build` | `npm install && npm run build` |
| **ASP.NET** | `dotnet run` or IIS | `dotnet publish` |
| **Python** | `python app.py` or `gunicorn` | `pip install -r requirements.txt` |
| **Java** | `java -jar app.jar` | `mvn package` or `gradle build` |
| **Go** | Binary execution | `go build -o app` |
| **Rust** | Binary execution | `cargo build --release` |
| **Docker** | `docker compose up` | `docker compose build` |

### Deployment Flow

```
User clicks "Deploy" →
  1. NCC creates deployment record (status: queued)
  2. NCC sends deploy command to Agent via gRPC
  3. Agent:
     a. git clone/pull (if git repo configured)
     b. Detect runtime (package.json, requirements.txt, Dockerfile, etc.)
     c. Execute build steps
     d. Assign port (via Port Manager)
     e. Start application (via PM2 Manager or direct process)
     f. Health check: HTTP GET /health (retry 5x, 2s interval)
     g. If health check passes: status = running
     h. If fails: status = failed, rollback to previous version
  4. NCC notifies user via WebSocket
```

### Database

```sql
CREATE TABLE hosted_applications (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    name VARCHAR(255) NOT NULL,
    runtime VARCHAR(50) NOT NULL,         -- nodejs, nextjs, react, dotnet, python, java, go, rust, docker
    git_url TEXT,
    git_branch VARCHAR(100) DEFAULT 'main',
    build_command TEXT,
    start_command TEXT,
    port INTEGER,
    env_vars JSONB DEFAULT '{}',
    health_check_url VARCHAR(500),
    status VARCHAR(50) DEFAULT 'stopped', -- running/stopped/deploying/failed
    current_version VARCHAR(50),
    pm2_process_id BIGINT REFERENCES pm2_processes(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE deployments (
    id BIGSERIAL PRIMARY KEY,
    application_id BIGINT NOT NULL REFERENCES hosted_applications(id),
    server_id UUID NOT NULL REFERENCES servers(server_id),
    version VARCHAR(50),
    commit_hash VARCHAR(40),
    branch VARCHAR(100),
    status VARCHAR(50),                   -- queued/building/deploying/running/failed/rolled_back
    strategy VARCHAR(20) DEFAULT 'direct', -- direct/blue_green/canary
    build_log TEXT,
    deploy_log TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    rolled_back_from BIGINT REFERENCES deployments(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### API Endpoints

```
GET    /api/v1/hosting/applications                  — List all hosted apps
POST   /api/v1/hosting/applications                  — Create application config
GET    /api/v1/hosting/applications/{id}             — Get application detail
PUT    /api/v1/hosting/applications/{id}             — Update config
DELETE /api/v1/hosting/applications/{id}             — Remove hosting
POST   /api/v1/hosting/applications/{id}/start       — Start application
POST   /api/v1/hosting/applications/{id}/stop        — Stop application
POST   /api/v1/hosting/applications/{id}/restart     — Restart application
POST   /api/v1/hosting/applications/{id}/deploy      — Trigger deployment
POST   /api/v1/hosting/applications/{id}/rollback    — Rollback to previous
GET    /api/v1/hosting/applications/{id}/deployments — Deployment history
GET    /api/v1/hosting/applications/{id}/logs        — Application logs stream
```

---

## MODULE 4: Reverse Proxy Controller

### Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                   NCC — Reverse Proxy Controller                  │
│                                                                    │
│  ┌───────────────────────────────────────────────────────────┐   │
│  │ Reverse Proxy Config Manager                               │   │
│  │ • Multi-proxy abstraction layer                            │   │
│  │ • Config read/modify/validate/backup/reload                │   │
│  │ • Route CRUD with domain mapping                           │   │
│  │ • SSL binding management                                   │   │
│  │ • Health check integration                                 │   │
│  └───────────────────────┬───────────────────────────────────┘   │
│                          │ gRPC                                  │
│  ┌───────────────────────▼───────────────────────────────────┐   │
│  │ AGENT — Reverse Proxy Manager                              │   │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐  │   │
│  │ │IIS Mgr   │ │Traefik   │ │HAProxy   │ │Apache/Nginx  │  │   │
│  │ │appcmd    │ │YAML/TOML │ │Config    │ │Config Files  │  │   │
│  │ └──────────┘ └──────────┘ └──────────┘ └──────────────┘  │   │
│  │ • Read config  • Modify  • Validate  • Backup  • Reload   │   │
│  └───────────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

### Supported Reverse Proxies

| Proxy | Agent Command/File | Config Format | Reload Command |
|---|---|---|---|
| **IIS** | `appcmd list sites`, `appcmd set site` | XML (applicationHost.config) | `iisreset`, `appcmd stop/start site` |
| **Traefik** | File provider: `/etc/traefik/dynamic.yml` | YAML/TOML | API: `PUT /api/providers/rest` or SIGHUP |
| **HAProxy** | `/etc/haproxy/haproxy.cfg` | HAProxy CFG | `haproxy -f cfg -sf $(pidof haproxy)` |
| **Apache** | `/etc/apache2/sites-enabled/*.conf` | Apache Config | `apache2ctl graceful` or `systemctl reload apache2` |
| **Nginx** | `/etc/nginx/sites-enabled/*.conf` | Nginx Config | `nginx -s reload` |

### Database

```sql
CREATE TABLE reverse_proxies (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    proxy_type VARCHAR(20) NOT NULL,       -- iis, traefik, haproxy, apache, nginx
    config_path TEXT NOT NULL,
    backup_path TEXT,
    status VARCHAR(20) DEFAULT 'unknown',  -- running/stopped/error
    version VARCHAR(20),
    last_config_hash VARCHAR(64),
    last_backup_at TIMESTAMPTZ,
    last_reload_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE proxy_routes (
    id BIGSERIAL PRIMARY KEY,
    proxy_id BIGINT NOT NULL REFERENCES reverse_proxies(id),
    domain VARCHAR(255),
    path VARCHAR(500) DEFAULT '/',
    target_host VARCHAR(255) NOT NULL,
    target_port INTEGER NOT NULL,
    protocol VARCHAR(10) DEFAULT 'http',    -- http/https/ws/wss/tcp
    ssl_enabled BOOLEAN DEFAULT false,
    ssl_cert_path TEXT,
    ssl_key_path TEXT,
    websocket_support BOOLEAN DEFAULT false,
    health_check_path VARCHAR(500),
    status VARCHAR(20) DEFAULT 'active',
    priority INTEGER DEFAULT 100,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
```

### API Endpoints

```
GET    /api/v1/reverse-proxy/proxies                     — List proxies
POST   /api/v1/reverse-proxy/proxies                     — Register proxy
GET    /api/v1/reverse-proxy/proxies/{id}/routes         — List routes
POST   /api/v1/reverse-proxy/proxies/{id}/routes         — Add route
PUT    /api/v1/reverse-proxy/proxies/{id}/routes/{rid}   — Update route
DELETE /api/v1/reverse-proxy/proxies/{id}/routes/{rid}   — Delete route
POST   /api/v1/reverse-proxy/proxies/{id}/reload         — Reload config
POST   /api/v1/reverse-proxy/proxies/{id}/backup         — Backup config
POST   /api/v1/reverse-proxy/proxies/{id}/ssl/bind       — Bind SSL cert to domain
GET    /api/v1/reverse-proxy/proxies/{id}/health          — Check proxy health
```

---

## MODULE 5: Tunnel Manager V3

### Multi-Tunnel Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    NCC — Tunnel Orchestrator V3                   │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Tunnel Controller                                            │ │
│  │ • Tunnel type registry (WireGuard, SSH, FRP, etc.)          │ │
│  │ • Tunnel lifecycle: create → establish → monitor → failover │ │
│  │ • IP subnet allocation (100.64.0.0/10 for WireGuard)        │ │
│  │ • Key exchange mediation                                     │ │
│  │ • Latency/PacketLoss/Bandwidth monitoring                    │ │
│  │ • AI-powered anomaly detection + auto-healing                │ │
│  └─────────────────────┬───────────────────────────────────────┘ │
│                        │ gRPC                                    │
│  ┌─────────────────────▼───────────────────────────────────────┐ │
│  │ AGENT — Tunnel Manager                                       │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐  │ │
│  │ │WireGuard │ │SSH       │ │FRP       │ │Cloudflare/TS   │  │ │
│  │ │wg-quick  │ │ssh -R/-L │ │frpc      │ │cloudflared     │  │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └────────────────┘  │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐  │ │
│  │ │OpenVPN   │ │Mesh      │ │Monitor   │ │Failover        │  │ │
│  │ │openvpn   │ │Nebula/   │ │ping/iperf│ │auto-switch     │  │ │
│  │ │          │ │Netmaker  │ │          │ │                │  │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └────────────────┘  │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘

TUNNEL HIERARCHY (per agent pair):
  Primary:   WireGuard (lowest latency, highest throughput)
  Secondary: SSH Reverse Tunnel (always available, no extra software)
  Tertiary:  Cloudflare Tunnel (NAT traversal, no open ports needed)
  Fallback:  FRP (for complex NAT scenarios)
  Mesh:      Tailscale/Nebula (for mesh network topology)
```

### Database

```sql
CREATE TABLE tunnels_v3 (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    tunnel_type VARCHAR(20) NOT NULL,      -- wireguard, ssh, frp, cloudflare, tailscale, openvpn, nebula
    source_agent_id UUID NOT NULL REFERENCES agents(agent_id),
    dest_agent_id UUID NOT NULL REFERENCES agents(agent_id),
    status VARCHAR(20) DEFAULT 'created',   -- created/establishing/established/degraded/failed/closed
    
    -- WireGuard specific
    wg_interface VARCHAR(20),
    wg_source_ip INET,
    wg_dest_ip INET,
    wg_source_pubkey TEXT,
    wg_dest_pubkey TEXT,
    wg_listen_port INTEGER,
    
    -- Common
    encryption VARCHAR(20) DEFAULT 'wireguard', -- wireguard/aes256gcm/chacha20
    compression BOOLEAN DEFAULT true,
    
    -- Metrics
    latency_avg_ms FLOAT,
    latency_p95_ms FLOAT,
    packet_loss_percent FLOAT,
    bandwidth_mbps FLOAT,
    bytes_sent BIGINT DEFAULT 0,
    bytes_received BIGINT DEFAULT 0,
    reconnect_count INTEGER DEFAULT 0,
    
    -- Failover
    is_primary BOOLEAN DEFAULT false,
    backup_tunnel_id BIGINT REFERENCES tunnels_v3(id),
    failover_priority INTEGER DEFAULT 0,
    
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_active_at TIMESTAMPTZ,
    established_at TIMESTAMPTZ
);

CREATE TABLE tunnel_events (
    id BIGSERIAL PRIMARY KEY,
    tunnel_id BIGINT NOT NULL REFERENCES tunnels_v3(id),
    event_type VARCHAR(50) NOT NULL,       -- established/failed/reconnected/degraded/closed/latency_spike
    metrics JSONB,
    message TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE tunnel_subnets (
    id BIGSERIAL PRIMARY KEY,
    subnet CIDR NOT NULL,
    gateway_ip INET,
    allocated_ips JSONB DEFAULT '[]',
    total_ips INTEGER,
    available_ips INTEGER,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## MODULE 6: Infrastructure Manager

### Unified Infrastructure View

```
┌─────────────────────────────────────────────────────────────────┐
│                NCC — Infrastructure Manager                      │
│                                                                   │
│  Single unified API that aggregates:                              │
│  ┌──────────┐ ┌───────────┐ ┌──────────┐ ┌────────────────────┐ │
│  │ Servers  │→│ Software  │→│ Services │→│ Connections        │ │
│  │ (existing)│ │ (existing) │ │(existing)│ │ (existing)         │ │
│  └──────────┘ └───────────┘ └──────────┘ └────────────────────┘ │
│  ┌──────────┐ ┌───────────┐ ┌──────────┐ ┌────────────────────┐ │
│  │ PM2      │→│ Ports     │→│ Hosting  │→│ Reverse Proxies    │ │
│  │ (NEW)    │ │ (NEW)     │ │ (NEW)    │ │ (NEW)              │ │
│  └──────────┘ └───────────┘ └──────────┘ └────────────────────┘ │
│  ┌──────────┐ ┌───────────┐ ┌──────────┐ ┌────────────────────┐ │
│  │ Tunnels  │→│ Deployments│→│Windows  │→│ Docker             │ │
│  │ (NEW)    │ │ (NEW)     │ │Svcs (NEW)│ │ (NEW)              │ │
│  └──────────┘ └───────────┘ └──────────┘ └────────────────────┘ │
│                                                                   │
│  API: GET /api/v1/infra/overview → Unified JSON for entire infra │
└─────────────────────────────────────────────────────────────────┘
```

### API Endpoints

```
GET    /api/v1/infra/overview?server_id={id}         — Unified view per server
GET    /api/v1/infra/overview?server_id={id}&deep    — Recursive: server→software→ports→pm2→tunnels
GET    /api/v1/infra/global                           — Global infrastructure summary
GET    /api/v1/infra/search?q={query}                 — Full-text search across all entities
```

---

## MODULE 7: Deployment Manager

### Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                  NCC — Deployment Orchestrator                    │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Deployment Pipeline                                          │ │
│  │ 1. Webhook received (GitHub/GitLab/Azure DevOps/Bitbucket)  │ │
│  │ 2. Queue deployment (respect priority, server capacity)     │ │
│  │ 3. Select strategy: Direct / Blue-Green / Canary            │ │
│  │ 4. Send deploy command to Agent                             │ │
│  │ 5. Agent executes: git pull → build → health check          │ │
│  │ 6. On failure: auto-rollback                                │ │
│  │ 7. Record deployment analytics                              │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### API Endpoints

```
GET    /api/v1/deployments                              — List deployments
POST   /api/v1/deployments                              — Create deployment (manual trigger)
POST   /api/v1/deployments/webhook/github               — GitHub webhook
POST   /api/v1/deployments/webhook/gitlab               — GitLab webhook
POST   /api/v1/deployments/webhook/azure                — Azure DevOps webhook
POST   /api/v1/deployments/webhook/bitbucket            — Bitbucket webhook
POST   /api/v1/deployments/{id}/rollback                — Rollback deployment
GET    /api/v1/deployments/{id}/status                  — Deployment status (SSE)
GET    /api/v1/deployments/analytics                    — Deployment frequency, success rate, MTTR
```

---

## MODULE 8: Infrastructure Monitoring

### Extended Metrics Collection

```
Agent Monitoring Collector:
├── cpu.rs           — Per-core CPU, temperature (existing, enhanced)
├── memory.rs        — RAM + Swap (existing, enhanced)
├── disk.rs          — Disk usage + IOPS (existing, fixed)
├── network.rs       — Per-interface bandwidth (NEW)
├── gpu.rs           — GPU utilization + memory + temp (NEW — NVML/nvidia-smi)
├── temperature.rs   — CPU/GPU/System temp sensors (NEW — lm-sensors/OpenHardwareMonitor)
├── process.rs       — Per-process CPU/RAM/IO (NEW)
├── pm2_monitor.rs    — PM2 process metrics (NEW)
├── iis_monitor.rs    — IIS app pool metrics (NEW)
├── windows_svc.rs    — Windows Service status (NEW)
├── docker_monitor.rs — Docker container metrics (NEW)
├── tunnel_monitor.rs  — Tunnel latency/packetloss/bandwidth (NEW)
├── database_monitor.rs — PostgreSQL/Redis/MySQL metrics (NEW)
└── custom.rs         — Custom script-based metrics (NEW)
```

### Database

```sql
CREATE TABLE extended_metrics (
    id BIGSERIAL PRIMARY KEY,
    server_id UUID NOT NULL REFERENCES servers(server_id),
    metric_type VARCHAR(50) NOT NULL,
    metric_name VARCHAR(100) NOT NULL,
    value FLOAT NOT NULL,
    unit VARCHAR(20),
    tags JSONB DEFAULT '{}',
    recorded_at TIMESTAMPTZ DEFAULT NOW()
);

-- Hypertable (TimescaleDB) or partitioned by month
CREATE INDEX idx_ext_metrics_server_type_time 
    ON extended_metrics(server_id, metric_type, recorded_at DESC);
```

---

## MODULE 9: AI Infrastructure Brain

### Predictive AI Agents

```
AI Infrastructure Brain:
├── CapacityForecaster    — Trend analysis from time-series, NOT hardcoded growth rates
├── MemoryLeakDetector    — Linear regression on memory over time, detect upward slope
├── CPUSpikePredictor     — Pattern matching against historical CPU spikes
├── TunnelFailurePredictor — Latency/packet loss trend → predict failure before it happens
├── PortConflictDetector  — Predict port conflicts before deployment
├── DeploymentAdvisor     — Suggest optimal deploy window based on traffic patterns
├── ScalingAdvisor        — Recommend scale-up/down based on usage trends
├── AnomalyDetector       — Unsupervised anomaly detection on all metrics
├── CostOptimizer         — Identify idle resources, suggest right-sizing
└── InfrastructureAdvisor — Natural language Q&A about infrastructure state
```

### Database

```sql
CREATE TABLE ai_predictions (
    id BIGSERIAL PRIMARY KEY,
    agent_name VARCHAR(50) NOT NULL,
    prediction_type VARCHAR(50) NOT NULL,
    entity_type VARCHAR(50),              -- server/service/tunnel/port
    entity_id VARCHAR(255),
    prediction JSONB NOT NULL,            -- { "type": "cpu_spike", "probability": 0.85, "eta_hours": 2 }
    confidence FLOAT DEFAULT 0.0,
    was_correct BOOLEAN,                  -- feedback loop: did prediction come true?
    created_at TIMESTAMPTZ DEFAULT NOW(),
    verified_at TIMESTAMPTZ
);
```

---

## MODULE 10: Infrastructure Digital Twin

### Live Visualization

```
Digital Twin Engine:
├── TopologyEngine       — Force-directed graph of all servers/services/connections
├── TunnelMapEngine      — Geographic + logical tunnel topology
├── PortMapEngine        — Server→Port→Application mapping
├── ProcessGraphEngine   — Server→PM2 Process→Dependency graph
├── TrafficFlowEngine    — Real-time traffic overlay on topology
├── DependencyEngine     — Full dependency graph with blast radius analysis
└── TimelineEngine       — Replay infrastructure changes over time
```

### API Endpoints

```
GET    /api/v1/digital-twin/topology                    — Live topology JSON (nodes + edges)
GET    /api/v1/digital-twin/tunnels                     — Live tunnel map
GET    /api/v1/digital-twin/ports                       — Live port map
GET    /api/v1/digital-twin/processes                   — Live process graph
GET    /api/v1/digital-twin/traffic                     — Live traffic overlay
GET    /api/v1/digital-twin/dependencies?entity={id}    — Dependency graph for entity
WS     /api/v1/digital-twin/stream                      — Real-time topology updates
POST   /api/v1/digital-twin/simulate                    — Run what-if simulation
GET    /api/v1/digital-twin/timeline?from={t}&to={t}    — Infrastructure change timeline
```

---

# PART 5: DATABASE CHANGES SUMMARY

### New Tables (9)

| Table | Purpose | Rows Est. |
|---|---|---|
| `pm2_processes` | PM2 process inventory | 100-1000/server |
| `pm2_logs` | PM2 log aggregation | 10K-1M/day |
| `pm2_deployments` | PM2 deployment history | 10-100/day |
| `port_allocations` | Global port registry | 100-10000 |
| `port_scans` | Port scan history | 1-10/day/server |
| `port_conflicts` | Port conflict detection | 0-10 |
| `hosted_applications` | Application hosting config | 10-100/server |
| `deployments` | Deployment history | 10-100/day |
| `reverse_proxies` | Proxy configuration | 1-5/server |
| `proxy_routes` | Proxy routing rules | 10-100/proxy |
| `tunnels_v3` | Multi-type tunnel management | 10-100/server |
| `tunnel_events` | Tunnel event history | 100-1000/day |
| `tunnel_subnets` | WireGuard IP allocation | 1-10 |
| `extended_metrics` | All new metric types | 1M-100M/day |
| `ai_predictions` | AI prediction records | 100-1000/day |

### Modified Tables (3)

| Table | Change |
|---|---|
| `servers` | Add `os_arch`, `total_swap_gb`, `gpu_info JSONB`, `temperature_celsius FLOAT` |
| `agents` | Add `wireguard_pubkey TEXT`, `tunnel_types TEXT[]`, `supported_runtimes TEXT[]` |
| `system_metrics` | Add `swap_used_gb`, `network_rx_bytes`, `network_tx_bytes`, `gpu_percent`, `temperature_celsius` |

---

# PART 6: 40-SPRINT DEVELOPMENT ROADMAP

## Phase A: Critical Fixes (Sprints 1-4, Weeks 1-8)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **1** | Security Foundation | mTLS on Agent↔NCC gRPC; mTLS on NCC HTTP; WireGuard tunnel in agent; Disk metrics fix |
| **2** | Critical Completion | WireGuard agent→agent tunnels; Notifier rewrite (all 8 channels); Network metrics; gRPC service registration |
| **3** | Observability | Prometheus metrics wiring; Grafana dashboards; Agent persistent heartbeat stream; Hardcoded data removal from all UI pages |
| **4** | Data Integrity | Backup/Restore rewrite; Live API integration for dashboard; Agent Linux cross-compilation; Agent test suite foundation |

**Milestone: All CRITICAL audit findings resolved. Readiness Score: 38% → 65%**

---

## Phase B: Foundation Modules (Sprints 5-10, Weeks 9-20)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **5** | Port Manager | Agent port scanner (lsof/netstat); NCC port allocation engine; Port conflict detection; UI: Port dashboard |
| **6** | Port Manager Complete | Port reservation with TTL; Port analytics; Port-to-app mapping; UI: Port history + analytics |
| **7** | PM2 Manager | Agent PM2 executor (jlist + start/stop/restart); NCC PM2 aggregator; UI: Multi-server PM2 dashboard |
| **8** | PM2 Manager Complete | PM2 log streaming; PM2 deployment; PM2 cluster scale; UI: PM2 log viewer + deploy UI |
| **9** | Hosting Manager | Agent runtime detectors; Node.js/Python deployment; One-click deploy flow; UI: Application hosting dashboard |
| **10** | Hosting Manager Complete | ASP.NET/Java/Go/Rust/Docker hosting; Blue-green deployment; Rollback; UI: Deployment history + analytics |

**Milestone: Core management modules complete. Readiness Score: 65% → 78%**

---

## Phase C: Advanced Infrastructure (Sprints 11-16, Weeks 21-32)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **11** | Reverse Proxy Controller | IIS Manager (appcmd); Traefik config manager; UI: Proxy dashboard |
| **12** | Reverse Proxy Complete | HAProxy/Apache/Nginx managers; SSL binding; Domain mapping; Route CRUD |
| **13** | Tunnel Manager V3 | SSH tunnel; Cloudflare Tunnel; FRP client; Mesh networking (Nebula) |
| **14** | Tunnel Manager V3 Complete | Tailscale integration; OpenVPN; Tunnel analytics; AI tunnel monitoring |
| **15** | Infrastructure Monitoring | GPU metrics; Temperature sensors; Per-process monitoring; Docker monitoring |
| **16** | Deployment Manager | GitHub/GitLab webhooks; Deployment queue; Deployment analytics; Canary deployments |

**Milestone: Advanced infrastructure complete. Readiness Score: 78% → 85%**

---

## Phase D: AI Intelligence (Sprints 17-22, Weeks 33-44)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **17** | AI Brain Foundation | Capacity forecaster (real trends); Memory leak detector; CPU spike predictor |
| **18** | Predictive AI | Anomaly detection; Tunnel failure prediction; Port conflict prediction |
| **19** | AI Advisors | Scaling advisor; Deployment advisor; Cost optimizer; Natural language infra Q&A |
| **20** | Digital Twin Foundation | Live topology engine (D3.js); Real-time WebSocket topology updates; Interactive explorer |
| **21** | Digital Twin Complete | Tunnel map; Port map; Process graph; Traffic overlay; Dependency graph with blast radius |
| **22** | AI Hardening | Agent hardening (retry, error handling, tests); LLM connection pooling; Governance SLA timers; AI feedback loop (prediction accuracy tracking) |

**Milestone: AI platform complete. Readiness Score: 85% → 92%**

---

## Phase E: Enterprise Hardening (Sprints 23-30, Weeks 45-60)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **23** | Performance | Agent benchmark (100+ agents); DB query optimization; Connection pooling audit |
| **24** | Security Hardening | CIS benchmark compliance checks; Firewall rule management; Secret rotation automation |
| **25** | HA & DR | Active-active NCC (Raft); PostgreSQL streaming replication; Redis Sentinel; Multi-DC agent registration |
| **26** | HA & DR Complete | Disaster recovery drill automation; Cross-DC failover; Backup to S3/MinIO |
| **27** | Testing | Agent integration test suite; Go integration tests (testcontainers); E2E tests (Playwright) |
| **28** | Documentation | Admin guide update; User guide; API docs generation; Runbook update |
| **29** | Polish | UI accessibility audit (WCAG 2.1 AA); Mobile responsive pass; Loading/error/empty state audit |
| **30** | Release | Production readiness review; Performance benchmarking report; Security audit; GA release |

**Milestone: V3 Production Release. Readiness Score: 92% → 97%**

---

## Phase F: Post-Release (Sprints 31-40, Weeks 61-80)

| Sprint | Focus | Key Deliverables |
|---|---|---|
| **31-32** | Kubernetes Support | K8s agent operator; Helm chart; K8s-native service discovery |
| **33-34** | Multi-Tenancy | Tenant isolation; Quota management; Billing integration |
| **35-36** | Mobile App | React Native mobile dashboard; Push notifications |
| **37-38** | Marketplace | Connector marketplace; Plugin API for third-party connectors |
| **39-40** | Global Scale | 10K+ agent benchmark; Geo-distributed NCC federation; Edge agent support |

**Milestone: V3.5 Enterprise Platform. Readiness Score: 97% → 99%**

---

# PART 7: STRATEGIES

---

## 7.1 Testing Strategy

### Test Pyramid

```
         ┌──────┐
         │ E2E  │  5%  — Playwright (critical user journeys)
         ├──────┤
         │ Int  │  15% — testcontainers (Go DB), mock agent (Rust)
         ├──────┤
         │ Unit │  80% — per-package tests, >80% coverage
         └──────┘
```

### Coverage Targets

| Component | Unit | Integration | E2E |
|---|---|---|---|
| **NCC Go (critical paths)** | 85% | 90% | — |
| **NCC Go (handlers)** | 80% | 85% | 60% |
| **Agent Rust** | 80% | 70% | — |
| **Dashboard React** | 70% | — | 70% |

### Testing Tools

- **Go:** `testing` stdlib + `testify` + `testcontainers-go` + `httptest`
- **Rust:** `cargo test` + `mockall` + `wiremock`
- **Dashboard:** `vitest` + `@testing-library/react` + `playwright`

---

## 7.2 DevOps Strategy

### CI/CD Pipeline (GitHub Actions)

```
on: push/pull_request
  ├── Lint (golangci-lint, clippy, eslint)
  ├── Test (go test, cargo test, vitest)
  ├── Security Scan (trivy, gosec, cargo-audit, npm audit)
  ├── Build (go build, cargo build --release, vite build)
  ├── Docker Build (multi-arch: amd64, arm64)
  ├── Push to Registry
  └── Deploy to Staging (auto on main branch)
```

### Infrastructure as Code

- **Terraform:** NCC deployment (K8s/VM)
- **Ansible:** Agent mass deployment
- **Helm:** K8s deployment chart

---

## 7.3 Security Strategy

### V3 Security Requirements

| Layer | Requirement |
|---|---|
| **Transport** | TLS 1.3 (mTLS) everywhere — NO plaintext anywhere |
| **Authentication** | JWT RS256 (15min access, 7d refresh), mTLS X.509 for agents, TOTP MFA |
| **Authorization** | 6-role RBAC, OPA/Rego policy evaluation per request |
| **Secrets** | HashiCorp Vault integration, NO secrets in env vars/configs/git |
| **Data at Rest** | AES-256-GCM on PostgreSQL, Redis AOF encryption |
| **Audit** | Immutable append-only audit log with HMAC chaining |
| **Network** | IP whitelisting for admin endpoints, rate limiting per tier |
| **CI/CD** | SAST (gosec), DAST, dependency scanning, container scanning |
| **Compliance** | SOC 2 Type II, ISO 27001, SEBI (for trading) |

---

## 7.4 Disaster Recovery Strategy

| Component | RPO | RTO | Method |
|---|---|---|---|
| **PostgreSQL** | < 5 min | < 15 min | Streaming replication + WAL archiving |
| **Redis** | < 1 min | < 5 min | AOF + RDB snapshots to S3 |
| **NATS** | Event loss acceptable | < 1 min | NATS clustering (3 nodes) |
| **NCC Config** | < 1 hour | < 15 min | Config backup + GitOps |
| **Agent State** | Agent is stateless | < 1 min | Agent re-registers on NCC reconnect |

---

## 7.5 Performance Targets

| Metric | Target |
|---|---|
| **API p50** | < 20ms |
| **API p95** | < 100ms |
| **API p99** | < 200ms |
| **Agent heartbeat** | 250ms interval |
| **Agent CPU overhead** | < 2% |
| **Agent RAM** | < 50 MB |
| **Agent binary size** | < 30 MB |
| **Tunnel throughput** | > 5 Gbps (WireGuard) |
| **Tunnel latency overhead** | < 100μs |
| **Max agents per NCC** | 5,000 |
| **Max servers** | 10,000 |
| **Dashboard bundle** | < 500 KB gzipped |
| **Time to interactive** | < 2s |

---

## 7.6 Scalability Plan

| Scale | Servers | Agents | Strategy |
|---|---|---|---|
| **Small** | 1-10 | 1-10 | Single NCC instance, Docker Compose |
| **Medium** | 10-100 | 10-100 | NCC HA (2 nodes), PostgreSQL replica, Redis Sentinel |
| **Large** | 100-1,000 | 100-1,000 | NCC cluster (3+ nodes), PostgreSQL cluster, Redis Cluster, NATS cluster |
| **Enterprise** | 1,000-10,000 | 1,000-5,000 | NCC sharded by org, geo-distributed, multi-DC |

---

## 7.7 Migration Strategy (V2 → V3)

### Backward Compatibility Principles

1. **Database migrations are additive only** — No column drops, no table renames
2. **API endpoints are versioned** — V2 endpoints at `/api/v1` remain; V3 adds `/api/v2`
3. **Agent protocol is versioned** — NCC supports V2 and V3 agents simultaneously
4. **Config format is backward compatible** — New fields have sensible defaults
5. **Dashboard updates are seamless** — New pages added, existing pages enhanced

### Migration Steps

```
Phase 1: Deploy NCC V3 alongside V2 (same DB, different port)
Phase 2: Upgrade agents one server at a time (canary: 10% → 50% → 100%)
Phase 3: Verify all V2 functionality works on V3
Phase 4: Switch dashboard traffic to V3 NCC
Phase 5: Enable new V3 modules (PM2, Port, Hosting, etc.)
Phase 6: Decommission V2 NCC after 30-day verification period
```

---

## 7.8 Backward Compatibility Matrix

| Component | V2 | V3 | Compatible? |
|---|---|---|---|
| **Agent V2 ↔ NCC V3** | Works (legacy gRPC) | Works (new gRPC + legacy) | Yes |
| **Agent V3 ↔ NCC V2** | N/A | Not supported | No — upgrade NCC first |
| **Dashboard V2 ↔ NCC V3** | `/api/v1` endpoints preserved | `/api/v1` + `/api/v2` | Yes |
| **Dashboard V3 ↔ NCC V2** | Partial (new pages fail gracefully) | N/A | Yes — graceful degradation |
| **DB Schema V2 → V3** | All V2 tables + new tables | Full V3 schema | Yes — additive migrations |
| **Config V2 → V3** | Old env vars still work | New env vars have defaults | Yes |

---

# PART 8: READINESS TRACKER

| Sprint | Phase | Readiness | Critical Issues | New Modules | Tests | Docs |
|---|---|---|---|---|---|---|
| 0 (V2) | — | **38%** | 8 CRITICAL | 0 of 10 | 0% agent, 40% Go | 90% |
| 4 | A | **65%** | 0 | 0 | 30% agent, 60% Go | 90% |
| 10 | B | **78%** | 0 | 4 of 10 | 50% agent, 70% Go | 88% |
| 16 | C | **85%** | 0 | 7 of 10 | 65% agent, 75% Go | 86% |
| 22 | D | **92%** | 0 | 10 of 10 | 75% agent, 80% Go | 84% |
| 30 | E | **97%** | 0 | 10 of 10 | 85% agent, 85% Go | 92% |
| 40 | F | **99%** | 0 | 10 of 10 | 90% agent, 90% Go | 95% |

---

# PART 9: DELIVERABLES TRACKING

| # | Deliverable | Status | Location |
|---|---|---|---|
| 1 | Updated Enterprise Architecture | Complete (this document) | `00_Project/` |
| 2 | BRS | Refer to existing `02_BRS/` + new modules above |
| 3 | SRS | Each module spec above serves as mini-SRS |
| 4 | HLD | Section 3: V3 Enterprise Architecture |
| 5 | LLD | Module sections 4.x with DB schemas + API specs |
| 6 | Database Changes | Section 5: 15 new tables, 3 modified |
| 7 | API Design | Per-module API endpoint tables |
| 8 | UI Design | Dashboard: 10 new page components needed |
| 9 | Folder Structure | Section 3.2 (Agent) + 3.3 (NCC) |
| 10 | Development Roadmap | Section 6: 40 sprints across 6 phases |
| 11 | Sprint Planning | Section 6: Per-sprint deliverables |
| 12 | Testing Strategy | Section 7.1 |
| 13 | DevOps Strategy | Section 7.2 |
| 14 | Security Strategy | Section 7.3 |
| 15 | Disaster Recovery | Section 7.4 |
| 16 | Performance Targets | Section 7.5 |
| 17 | Scalability Plan | Section 7.6 |
| 18 | Migration Strategy | Section 7.7 |
| 19 | Backward Compatibility | Section 7.8 |
| 20 | Readiness Score | Section 8 (tracked per sprint) |

---

## Final Architecture Decision Records (ADR)

| ADR # | Decision | Rationale |
|---|---|---|
| **ADR-001** | Agent executes, NCC orchestrates | NCC never runs commands directly on servers. All execution flows through gRPC to agents. |
| **ADR-002** | Narad controls tools, doesn't replace them | PM2, IIS, Docker, WireGuard, Reverse Proxies are controlled — not reimplemented. |
| **ADR-003** | Rust for Agent, Go for NCC, TypeScript for Dashboard | Language best-fit: Rust for systems-level agent (performance, safety), Go for API server (concurrency, ecosystem), TypeScript for UI (React ecosystem). |
| **ADR-004** | gRPC for Agent↔NCC, REST+WS for Dashboard↔NCC | gRPC for high-frequency bidirectional agent communication. REST for standard CRUD. WebSocket for real-time updates. |
| **ADR-005** | mTLS 1.3 everywhere | No plaintext communication anywhere in the system. Agent identity verified via X.509 certificates. |
| **ADR-006** | PostgreSQL as primary DB, Redis for cache, NATS for events | Best-of-breed tools. PostgreSQL for ACID state. Redis for sub-ms cache. NATS for lightweight pub/sub. |
| **ADR-007** | WireGuard as primary tunnel protocol | Lowest latency (kernel-level), highest throughput, simplest configuration, built into Linux kernel 5.6+. |

---

*Document Version: v3.0.0*
*Status: Architecture Improvement Plan — Ready for Implementation*
*Next Review: Per sprint cycle (Sprint Planning every 2 weeks)*
*Target Completion: Sprint 30 (Week 60) for GA Release*
