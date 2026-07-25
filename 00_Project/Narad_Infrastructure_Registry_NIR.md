# Narad Infrastructure Registry (NIR)

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Core Component Architecture |
| **Component** | Narad Infrastructure Registry |
| **Version** | v1.0.0 |
| **Importance** | FOUNDATION — All other modules depend on this |
| **Analogy** | etcd in Kubernetes · Windows Registry · LDAP · DNS |

---

## 1. POSITION IN ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                      │
│   EVERY MODULE READS AND WRITES THROUGH ONE PLACE: NIR               │
│                                                                      │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │
│   │SCHEDULER │  │RESOURCE  │  │DESIRED   │  │AI ENGINE         │   │
│   │          │  │MANAGER   │  │STATE ENG │  │                  │   │
│   └────┬─────┘  └────┬─────┘  └────┬─────┘  └────────┬─────────┘   │
│        │              │              │                 │             │
│        └──────────────┼──────────────┼─────────────────┘             │
│                       │              │                               │
│                       ▼              ▼                               │
│              ┌────────────────────────────┐                         │
│              │                            │                         │
│              │   NARAD INFRASTRUCTURE      │                         │
│              │   REGISTRY (NIR)            │                         │
│              │                            │                         │
│              │   Single Source of Truth    │                         │
│              │   for the entire infra      │                         │
│              │                            │                         │
│              └────────────┬───────────────┘                         │
│                           │                                         │
│        ┌──────────────────┼──────────────────┐                     │
│        │                  │                  │                      │
│   ┌────▼─────┐  ┌─────────▼──────┐  ┌───────▼────────┐            │
│   │MONITORING│  │TRAFFIC         │  │DEPLOYMENT      │            │
│   │          │  │CONTROLLER      │  │MANAGER         │            │
│   └──────────┘  └────────────────┘  └────────────────┘            │
│                                                                      │
│   ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │
│   │DASHBOARD │  │NOTIFIER  │  │AUDIT     │  │SECURITY          │   │
│   │          │  │          │  │LOGGER    │  │MANAGER           │   │
│   └────┬─────┘  └────┬─────┘  └────┬─────┘  └────────┬─────────┘   │
│        │              │              │                 │             │
│        └──────────────┼──────────────┼─────────────────┘             │
│                       │              │                               │
│                       ▼              ▼                               │
│              ┌────────────────────────────┐                         │
│              │         NIR                 │                         │
│              └────────────────────────────┘                         │
│                                                                      │
│   ┌─────────────────────────────────────────────────────────────┐   │
│   │                    AGENTS (per server)                        │   │
│   │  Read their desired state from NIR                           │   │
│   │  Write their actual state to NIR                             │   │
│   │  Write metrics, logs, events to NIR                          │   │
│   └─────────────────────────────────────────────────────────────┘   │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

**The rule is absolute:**
- No module maintains its own independent state database
- No module communicates state directly to another module
- Every read goes through NIR
- Every write goes through NIR
- NIR publishes change events → Event Bus → all subscribers update

---

## 2. WHAT NIR STORES — Complete Object Catalog

```
NARAD INFRASTRUCTURE REGISTRY
═══════════════════════════════════════════════════════════════

SERVERS                          ENVIRONMENTS
├── server_id                    ├── env_id
├── hostname                     ├── name (Production/Staging/Dev)
├── fqdn                         ├── organization_id
├── os_type / os_version         └── sites[]
├── cpu_cores / cpu_model
├── ram_total_gb                 ORGANIZATIONS
├── disk_total_gb / disk_type    ├── org_id
├── gpu_info                     ├── name
├── network_interfaces[]         └── environments[]
├── public_ip / private_ip
├── narad_agent_version          AGENTS
├── status (online/degraded/     ├── agent_id
│           offline/maintenance) ├── server_id
├── health_score (0-100)         ├── version
├── tags / labels                ├── wireguard_pubkey
├── last_heartbeat_at            ├── tunnel_types[]
└── metadata JSONB               ├── supported_runtimes[]
                                 ├── capabilities[]
APPLICATIONS (Managed)           ├── status
├── app_id                       ├── last_heartbeat_at
├── name                         ├── certificate_expiry
├── runtime (nodejs/python/etc.) └── metadata JSONB
├── framework
├── git_repository               PM2 PROCESSES
├── current_version              ├── pm2_process_id
├── desired_version              ├── server_id → agent_id
├── status                       ├── pm2_internal_id
├── health                       ├── name
├── server_id (host)             ├── namespace
├── allocated_resources          ├── status (online/stopped/errored)
│   ├── cpu_cores                ├── pid
│   ├── ram_mb                   ├── cpu_percent
│   └── disk_gb                  ├── memory_mb
├── allocated_ports[]            ├── uptime_seconds
├── domain                       ├── restarts / unstable_restarts
├── ssl_certificate_id           ├── exec_mode (fork/cluster)
├── dependencies[]               ├── instances
├── deployment_history[]         ├── node_version
└── manifest_ref (narad.yaml)    ├── script_path
                                 ├── watch_enabled
IIS SITES                        ├── env_vars JSONB
├── iis_site_id                  ├── auto_restart_policy
├── server_id                    ├── deployment_history[]
├── site_name                    └── log_stream_ref
├── application_pool
├── physical_path                WINDOWS SERVICES
├── bindings[]                   ├── service_id
│   ├── protocol (http/https)    ├── server_id
│   ├── ip_address               ├── service_name
│   ├── port                     ├── display_name
│   └── hostname                 ├── status (running/stopped/paused)
├── ssl_certificate_id           ├── startup_type (automatic/manual/
├── status                                          disabled)
├── app_pool_status              ├── process_id
└── last_request_at              ├── executable_path
                                 ├── dependencies[]
DOCKER CONTAINERS                └── last_status_change_at
├── container_id
├── server_id                    TRAFFIC ROUTES (Reverse Proxy)
├── container_name               ├── route_id
├── image_name:tag               ├── proxy_id
├── status (running/stopped)     ├── proxy_type (iis/traefik/haproxy)
├── ports[]                      ├── domain
├── volumes[]                    ├── path
├── networks[]                   ├── target_protocol
├── cpu_percent                  ├── target_host (application_id)
├── memory_mb                    ├── target_port
├── health_check_result          ├── websocket_enabled
└── compose_file_ref             ├── ssl_certificate_id
                                 ├── load_balance_strategy
PORTS                            ├── rate_limit_rps
├── port_id                      ├── middlewares[]
├── server_id                    ├── status
├── port_number                  └── last_config_hash
├── protocol (tcp/udp)
├── state (open/closed/reserved/ DOMAINS
│          allocated/conflict)   ├── domain_id
├── process_name                 ├── fqdn
├── process_pid                  ├── dns_provider
├── application_id (owner)       ├── records[]
├── allocated_at                 │   ├── type (A/CNAME/TXT/MX)
├── reserved_until               │   ├── name
└── last_scanned_at              │   ├── value
                                 │   └── ttl
TUNNELS                          ├── ssl_certificate_id
├── tunnel_id                    └── mapped_to (application_id)
├── tunnel_type (wireguard/ssh/
│   frp/cloudflare/tailscale/ SSL CERTIFICATES
│   openvpn/nebula)             ├── certificate_id
├── source_agent_id              ├── domain
├── dest_agent_id                ├── type (letsencrypt/manual/vault)
├── status                       ├── issuer
│   (created/establishing/       ├── serial_number
│    established/degraded/       ├── fingerprint_sha256
│    failed/closed)              ├── valid_from
├── subnet (WireGuard)           ├── valid_until
├── source_ip / dest_ip          ├── auto_renew_enabled
├── source_pubkey / dest_pubkey  ├── renewal_threshold_days
├── listen_port                  ├── private_key_path
├── encryption_type              ├── certificate_path
├── compression_enabled          ├── chain_path
├── latency_avg_ms               ├── bound_to (route_ids[])
├── latency_p95_ms               └── expiry_status
├── packet_loss_percent
├── bandwidth_mbps               ENVIRONMENT VARIABLES
├── bytes_sent / bytes_received  ├── env_id
├── reconnect_count              ├── scope (global/server/app/pm2)
├── is_primary                   ├── scope_id
├── backup_tunnel_id             ├── key
├── failover_priority            ├── value (encrypted if secret)
└── established_at               ├── is_secret (references Vault)
                                 └── version
SECRETS (references to Vault)
├── secret_id                    RESOURCE ALLOCATIONS
├── vault_path                   ├── allocation_id
├── key_name                     ├── entity_id (application/server)
├── entity_id (who uses it)      ├── resource_type (cpu/ram/disk/port)
├── rotation_policy              ├── allocated_value
├── last_rotated_at              ├── used_value
└── next_rotation_at             ├── unit
                                 ├── server_id
DEPLOYMENTS                      ├── allocated_at
├── deployment_id                └── released_at
├── application_id
├── version                      HEALTH STATUS
├── commit_hash                  ├── entity_id
├── branch                       ├── entity_type
├── strategy (direct/blue_green/ ├── health (healthy/degraded/
│            canary/rolling)     │          unhealthy/unknown)
├── status (queued/building/     ├── last_check_at
│   deploying/running/failed/   ├── last_healthy_at
│   rolled_back)                ├── consecutive_failures
├── triggered_by                 ├── check_type (http/tcp/process)
├── build_log                    ├── check_endpoint
├── deploy_log                   ├── response_time_ms
├── started_at                   ├── status_code
├── completed_at                 └── error_message
├── rolled_back_from
└── metadata JSONB               METRICS (recent — hot window)
                                 ├── metric_id
HEALTH CHECKS                    ├── entity_id
├── check_id                     ├── entity_type
├── entity_id                    ├── metric_name
├── entity_type                  ├── value
├── check_type (http/tcp/process/├── unit
│              script/docker)    ├── tags JSONB
├── check_config JSONB           ├── recorded_at
├── interval_seconds             └── retention_days
├── timeout_seconds
├── healthy_threshold            EVENTS (recent — hot window)
├── unhealthy_threshold          ├── event_id
├── status (passing/failing)     ├── event_type
├── last_result                  ├── source_module
├── last_checked_at              ├── entity_id
└── consecutive_failures         ├── entity_type
                                 ├── severity
                                 ├── payload JSONB
                                 ├── correlation_id
                                 ├── created_at
                                 └── ttl (auto-expiry)

CONFIGURATIONS
├── config_id
├── scope (global/server/tenant)
├── scope_id
├── key
├── value JSONB
├── version
├── last_modified_by
└── last_modified_at
```

---

## 3. NIR API — The Only Way In

```
═══════════════════════════════════════════════════════════════
                    NIR REST API (v2)
         Every module MUST use this API for all state
═══════════════════════════════════════════════════════════════

REGISTER / DEREGISTER
─────────────────────
POST   /api/v2/nir/register
       → Register any infrastructure object
       → Body: { type, name, metadata, parent_id, ... }
       → Returns: entity_id (UUID)
       → Publishes: narad.nir.entity.created

DELETE /api/v2/nir/{entity_id}
       → Soft-delete (archive) an entity
       → Publishes: narad.nir.entity.deleted

READ
────
GET    /api/v2/nir/{entity_id}
       → Get full entity by ID

GET    /api/v2/nir/{entity_id}/state
       → Get current state only (lightweight, cached)

GET    /api/v2/nir/{entity_id}/health
       → Get health status only

GET    /api/v2/nir/{entity_id}/resources
       → Get allocated resources for entity

GET    /api/v2/nir/{entity_id}/dependencies
       → Get upstream + downstream dependency graph

GET    /api/v2/nir/{entity_id}/children
       → Get child entities (e.g., server → pm2 processes)

QUERY
─────
GET    /api/v2/nir/query?type={entity_type}
       → List all entities of a type
       → ?server_id=X  — scope to server
       → ?status=Y     — filter by status
       → ?health=Z     — filter by health
       → ?labels=K=V   — filter by label
       → ?search=text  — full-text search

GET    /api/v2/nir/query?dependency_of={entity_id}
       → Find all entities that depend on X

GET    /api/v2/nir/query?depends_on={entity_id}
       → Find all entities X depends on

UPDATE
──────
PUT    /api/v2/nir/{entity_id}
       → Update entity metadata, labels, annotations
       → Publishes: narad.nir.entity.updated

PUT    /api/v2/nir/{entity_id}/state
       → Transition entity state
       → Body: { state: "deploying", reason: "...", triggered_by: "scheduler" }
       → Atomic: checks current state, rejects invalid transitions
       → Publishes: narad.nir.state.changed

PUT    /api/v2/nir/{entity_id}/health
       → Update health status (written by Agent/Monitoring)
       → Publishes: narad.nir.health.changed

PUT    /api/v2/nir/{entity_id}/metrics
       → Write metrics snapshot (written by Agent)
       → Batched: accepts array of metrics
       → Publishes: narad.nir.metrics.updated

PUT    /api/v2/nir/{entity_id}/resources
       → Update resource allocation (written by Resource Manager)
       → Publishes: narad.nir.resources.changed

DEPENDENCIES
────────────
POST   /api/v2/nir/dependencies
       → Declare dependency: source_id → target_id
       → Body: { source_id, target_id, type, is_critical }

DELETE /api/v2/nir/dependencies/{dep_id}
       → Remove dependency

GET    /api/v2/nir/impact/{entity_id}
       → Blast radius analysis
       → Returns: { direct_impact[], indirect_impact[], severity }

WATCH (WebSocket / SSE)
───────────────────────
WS     /api/v2/nir/watch
       → Real-time entity changes
       → Query: ?type=server,application&event=state.changed,health.changed
       → Streams: { entity_id, event_type, before, after, timestamp }

WS     /api/v2/nir/watch/{entity_id}
       → Watch a single entity for any change

BATCH
─────
POST   /api/v2/nir/batch
       → Atomic batch operations
       → Body: { operations: [{ method, path, body }...] }
       → All or nothing (transactional)

POST   /api/v2/nir/bulk-register
       → Register many entities at once (agent startup, bulk import)
       → Body: { entities: [...] }
       → Returns: { registered: N, failed: [], entity_ids: [] }

VERSIONING
──────────
GET    /api/v2/nir/{entity_id}/versions
       → List version history

GET    /api/v2/nir/{entity_id}/versions/{version}
       → Get entity snapshot at version N

POST   /api/v2/nir/{entity_id}/rollback?version=N
       → Rollback to previous version
       → Publishes: narad.nir.entity.rollback

SYNC (Agent → NIR)
──────────────────
POST   /api/v2/nir/sync
       → Agent reports full actual state snapshot
       → Body: { server_id, entities: [...], timestamp }
       → NIR compares with stored state, computes diff
       → Publishes: narad.nir.sync.complete + drift events if any

HEALTH SUMMARY
──────────────
GET    /api/v2/nir/summary
       → Global infrastructure summary
       → Returns: {
           servers: { total, online, degraded, offline },
           applications: { total, running, stopped, failed },
           pm2_processes: { total, online, errored },
           ports: { total, open, allocated, conflicts },
           tunnels: { total, established, degraded, failed },
           certificates: { total, valid, expiring_30d, expired },
           deployments: { total, running, failed, last_24h },
           overall_health_score: 0-100
         }

EXPORT / IMPORT
───────────────
GET    /api/v2/nir/export
       → Export entire registry as JSON (for backup/migration)
       → Query: ?type=server,application  (filter by type)

POST   /api/v2/nir/import
       → Import registry JSON
       → Conflict resolution: skip | overwrite | merge
```

---

## 4. NIR INTERNAL ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────────┐
│                    NIR INTERNAL ARCHITECTURE                          │
│                                                                       │
│  ┌───────────────────────────────────────────────────────────────┐  │
│  │                      API LAYER                                  │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐  │  │
│  │  │REST      │  │gRPC      │  │WebSocket │  │Authorization │  │  │
│  │  │Gateway   │  │Gateway   │  │Gateway   │  │Layer (RBAC)  │  │  │
│  │  └────┬─────┘  └────┬─────┘  └────┬─────┘  └──────┬───────┘  │  │
│  │       └──────────────┼─────────────┼───────────────┘          │  │
│  │                      │             │                           │  │
│  │  ┌───────────────────▼─────────────▼───────────────────────┐  │  │
│  │  │                   VALIDATION ENGINE                      │  │  │
│  │  │  • Schema validation (JSON Schema per entity type)      │  │  │
│  │  │  • State transition validation (allowed transitions)    │  │  │
│  │  │  • Dependency cycle detection                           │  │  │
│  │  │  • Resource conflict detection                          │  │  │
│  │  │  • Referential integrity check                          │  │  │
│  │  └───────────────────────────┬─────────────────────────────┘  │  │
│  │                              │                                 │  │
│  │  ┌───────────────────────────▼─────────────────────────────┐  │  │
│  │  │                   CACHE LAYER (Redis)                     │  │  │
│  │  │  • Hot entity cache (most accessed 10K entities)         │  │  │
│  │  │  • Health status cache (updated every 250ms by agents)   │  │  │
│  │  │  • Summary cache (recomputed every 5s)                   │  │  │
│  │  │  • Query result cache (TTL: 30s for lists)               │  │  │
│  │  │  • Watch subscription registry                           │  │  │
│  │  └───────────────────────────┬─────────────────────────────┘  │  │
│  │                              │                                 │  │
│  │  ┌───────────────────────────▼─────────────────────────────┐  │  │
│  │  │                   PERSISTENCE LAYER (PostgreSQL)         │  │  │
│  │  │  • registry_entities — polymorphic entity store          │  │  │
│  │  │  • registry_dependencies — directed graph               │  │  │
│  │  │  • registry_resources — allocation ledger               │  │  │
│  │  │  • registry_state_transitions — immutable history       │  │  │
│  │  │  • registry_versions — versioned snapshots              │  │  │
│  │  │  • registry_metrics — recent metrics (partitioned)      │  │  │
│  │  │  • registry_events — recent events (partitioned)        │  │  │
│  │  │  • registry_secrets_refs — Vault references             │  │  │
│  │  │  • registry_configs — key-value configuration           │  │  │
│  │  └───────────────────────────┬─────────────────────────────┘  │  │
│  │                              │                                 │  │
│  │  ┌───────────────────────────▼─────────────────────────────┐  │  │
│  │  │                   EVENT EMITTER                           │  │  │
│  │  │  After every write:                                      │  │  │
│  │  │  → Publish to NATS: narad.nir.{entity_type}.{event}     │  │  │
│  │  │  → Push to WebSocket watchers                            │  │  │
│  │  │  → Invalidate relevant cache keys                        │  │  │
│  │  │  → Record in audit log                                   │  │  │
│  │  └───────────────────────────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────────────────────────────┘  │
│                                                                       │
│  ┌──────────────────────────────────────────────────────────────────┐  │
│  │                      BACKGROUND JOBS                              │  │
│  │  • Health Aggregator: computes entity health from children       │  │
│  │  • Dependency Validator: checks graph integrity                  │  │
│  │  • Stale Entity Detector: flags entities with no recent heartbeat│  │
│  │  • Certificate Expiry Scanner: checks certs every hour           │  │
│  │  • Metrics Compactor: rolls up old metrics, purges expired       │  │
│  │  • Event Compactor: archives old events, purges expired          │  │
│  │  • Version Pruner: keeps last N versions per entity              │  │
│  └──────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

---

## 5. STATE TRANSITION RULES (Enforced by NIR)

```
                     ┌──────────┐
                     │ PENDING  │
                     └────┬─────┘
                          │
              ┌───────────┼───────────┐
              ▼           │           ▼
       ┌──────────┐      │    ┌──────────────┐
       │PROVISION-│      │    │QUEUED        │ ← deployment queued
       │ING       │      │    │(for deploy)  │
       └────┬─────┘      │    └──────┬───────┘
            │            │           │
            ▼            │           ▼
       ┌──────────┐      │    ┌──────────────┐
       │DEPLOYING │◄─────┘    │BUILDING      │
       └────┬─────┘           └──────┬───────┘
            │                       │
            ▼                       ▼
       ┌──────────┐           ┌──────────────┐
       │ STARTING │           │DEPLOYING     │
       └────┬─────┘           └──────┬───────┘
            │                       │
            ▼                       ▼
   ┌────────────────────────────────────────┐
   │              HEALTHY                   │ ◄── TARGET STATE
   └───┬───────────┬───────────┬───────────┘
       │           │           │
       ▼           ▼           ▼
  ┌────────┐ ┌──────────┐ ┌──────────┐
  │WARNING │ │DEGRADED  │ │RECOVERING│
  └───┬────┘ └────┬─────┘ └────┬─────┘
      │           │            │
      │           ▼            │
      │     ┌──────────┐       │
      │     │ FAILED   │       │
      │     └────┬─────┘       │
      │          │             │
      │          ▼             │
      │     ┌──────────┐       │
      │     │ARCHIVED  │       │
      │     └──────────┘       │
      │                        │
      └────────────────────────┘
               │
               ▼
         ┌──────────┐
         │MAINTENANCE│
         └──────────┘

ALLOWED TRANSITIONS (enforced):
────────────────────────────────
pending       → provisioning, queued, archived
provisioning  → deploying, failed, archived
queued        → building, archived
building      → deploying, failed
deploying     → starting, failed
starting      → healthy, failed
healthy       → warning, degraded, maintenance, recovering, archived
warning       → healthy, degraded, recovering
degraded      → recovering, failed, healthy
recovering    → healthy, degraded, failed
failed        → archived, recovering
maintenance   → healthy, archived
archived      → (terminal — no further transitions)

INVALID TRANSITIONS (rejected):
────────────────────────────────
healthy    → failed     (must go through degraded first)
archived   → healthy    (must re-register as new entity)
deploying  → healthy    (must go through starting)
starting   → degraded   (must go through healthy first)
```

---

## 6. NIR INTEGRATION CONTRACT

Every module that integrates with NIR must follow this contract:

```
═══════════════════════════════════════════════════════════════
                    NIR INTEGRATION CONTRACT
═══════════════════════════════════════════════════════════════

1. NO LOCAL STATE
   Modules SHALL NOT maintain independent databases for
   infrastructure state. All state reads/writes go through NIR.

2. REGISTER ON CREATE
   When a module creates something (e.g., Scheduler deploys an app),
   it MUST register the entity in NIR BEFORE execution.

3. UPDATE STATE ON CHANGE
   When a module changes state (e.g., PM2 process stops),
   it MUST update state in NIR within 1 second.

4. WATCH FOR CHANGES
   Modules MUST subscribe to NIR watches for entities they care about.
   No polling. Use WebSocket/SSE watch streams.

5. USE ENTITY ID
   Every entity gets a UUID from NIR. All cross-module references
   use this UUID. No module-generated IDs.

6. RESPECT STATE MACHINE
   Only transition entities through allowed state paths.
   Invalid transitions are rejected by NIR.

7. READ HEALTH, DON'T COMPUTE
   Modules read health from NIR. Only Monitoring writes health.

8. DECLARE DEPENDENCIES
   If Module A creates Entity X that depends on Entity Y,
   it MUST register the dependency in NIR.

9. EMIT EVENTS THROUGH NIR
   When important things happen, write an event to NIR.
   NIR publishes it to the Event Bus. Don't publish directly.

10. BATCH WHEN POSSIBLE
    Bulk operations (agent sync, deployments) use batch endpoints.
    Reduces round trips by 100x.

═══════════════════════════════════════════════════════════════
```

---

## 7. NIR READ/WRITE PATTERNS

### 7.1 Agent Heartbeat → NIR

```
Every 250ms, Agent sends:
POST /api/v2/nir/sync
{
  server_id: "srv-abc123",
  timestamp: "2026-07-24T10:30:00.250Z",
  entities: [
    {
      entity_id: "pm2-gateway-01",
      type: "pm2_process",
      status: "online",
      health: "healthy",
      metrics: { cpu_percent: 12.5, memory_mb: 256, uptime_seconds: 86400 }
    },
    {
      entity_id: "wg-tunnel-01",
      type: "tunnel",
      status: "established",
      health: "healthy",
      metrics: { latency_avg_ms: 2.3, packet_loss_percent: 0, bandwidth_mbps: 450 }
    },
    {
      entity_id: "port-3000",
      type: "port",
      state: "open",
      process_name: "node",
      process_pid: 12345
    }
  ]
}

NIR Response:
{
  accepted: 3,
  drifts_detected: 1,
  drifts: [
    {
      entity_id: "pm2-gateway-01",
      desired_status: "online",
      actual_status: "online",
      desired_instances: 4,
      actual_instances: 3,
      action: "auto_repair_scheduled",
      repair_job_id: "job-xyz789"
    }
  ]
}
```

### 7.2 Scheduler Deploy Flow → NIR

```
1. SCHEDULER receives DeployRequest
2. SCHEDULER reads NIR:
   GET /api/v2/nir/{application_id}        → get current state
   GET /api/v2/nir/{server_id}/resources   → check capacity
3. SCHEDULER registers deployment in NIR:
   POST /api/v2/nir/register
   { type: "deployment", app_id: "...", version: "2.3.1", status: "queued" }
   → Returns: deployment_id = "dep-456"
4. RESOURCE MANAGER allocates in NIR:
   POST /api/v2/nir/batch
   [
     { method: "PUT", path: "/nir/{app_id}/state", body: { state: "deploying" } },
     { method: "POST", path: "/nir/resources", body: { entity_id, cpu: 2, ram: 512, port: 3000 } },
     { method: "PUT", path: "/nir/dep-456/state", body: { state: "building" } }
   ]
5. SCHEDULER dispatches to Agent
6. AGENT reports status → NIR:
   PUT /api/v2/nir/dep-456/state  → "deploying"
   PUT /api/v2/nir/dep-456/state  → "running"
   PUT /api/v2/nir/{app_id}/health → "healthy"
7. NIR publishes event → Event Bus → Dashboard updates
```

### 7.3 AI Self-Heal Flow → NIR

```
1. AI ENGINE detects anomaly (via NIR metrics watch):
   WS /api/v2/nir/watch?type=pm2_process&event=health.changed
   → Receives: { entity_id: "pm2-gateway-01", health: "unhealthy" }
2. AI ENGINE queries NIR for context:
   GET /api/v2/nir/{entity_id}              → entity details
   GET /api/v2/nir/{entity_id}/dependencies  → what does this affect?
   GET /api/v2/nir/{entity_id}/versions      → recent changes?
3. AI ENGINE decides: RESTART
4. AI ENGINE writes event to NIR:
   POST /api/v2/nir/{entity_id}/events
   { type: "ai.self_heal_initiated", reason: "health degraded", action: "restart" }
5. AI ENGINE submits job to Scheduler:
   POST /api/v2/scheduler/jobs
   { type: "restart", entity_id: "pm2-gateway-01", triggered_by: "ai" }
6. Scheduler → Agent executes → Agent reports → NIR updated
7. NIR publishes: narad.nir.pm2_process.health.changed → "healthy"
8. AI ENGINE verifies: health restored → writes closure event
```

---

## 8. PERFORMANCE CHARACTERISTICS

| Metric | Target | Strategy |
|---|---|---|
| **Read latency (p50)** | < 5ms | Redis cache for hot entities |
| **Read latency (p95)** | < 20ms | PostgreSQL for cache misses |
| **Write latency (p50)** | < 10ms | Async event publish, sync DB write |
| **Write throughput** | 50K writes/sec | Batch API, connection pooling |
| **Watch propagation delay** | < 100ms | NATS + WebSocket push |
| **Agent sync (100 entities)** | < 50ms | Batch endpoint, single round trip |
| **Entity count** | 1M+ | Partitioned tables, indexed queries |
| **Cache hit ratio** | > 95% | LRU eviction, 10K hot entities |
| **Availability** | 99.99% | PostgreSQL HA + Redis Sentinel |

---

## 9. SECURITY

```
NIR ACCESS CONTROL:
───────────────────
• All NIR writes require authentication (JWT or mTLS)
• Read access scoped by RBAC role:
  - super_admin: read/write all
  - admin: read/write org-scoped
  - operator: read all, write health/metrics only
  - viewer: read only (non-secret fields)
  - auditor: read all (including secrets metadata, not values)
  - agent: write own server's entities only (mTLS identity)
• Secret values NEVER stored in NIR — only Vault path references
• State transitions validated server-side (no client-side trust)
• All writes produce immutable audit log entries
• Rate limited per role: agent 1000/min, user 300/min
```

---

## 10. SUMMARY — Why NIR Matters

| Without NIR | With NIR |
|---|---|
| Each module has own state DB | Single source of truth |
| Inconsistent state across modules | All modules see same state |
| Module A can't answer "what depends on X?" | Impact analysis is one query |
| AI guesses from fragmented data | AI has complete infrastructure graph |
| Drift detection is impossible | Desired vs Actual is one comparison |
| Hard to audit who changed what | Every state transition logged |
| Bulk operations are N+1 queries | Batch API does 100 writes in 1 call |
| Rollback is unreliable | Every entity has versioned snapshots |
| New developers can't understand system | NIR is the map of everything |
