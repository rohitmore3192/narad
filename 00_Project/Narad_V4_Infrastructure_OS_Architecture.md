# Narad V4 — Infrastructure Operating System Architecture

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Enterprise Architecture Specification |
| **Version** | v4.0.0 |
| **Status** | Architectural Blueprint |
| **Author** | Chief Software Architect |
| **Foundation** | Narad V2 (Current) → V3 Plan → V4 IOS |
| **Target** | Infrastructure Operating System |
| **Classification** | Internal — Confidential |

---

## 1. EXECUTIVE SUMMARY

Narad V4 transforms the platform from a connectivity orchestrator into a true **Infrastructure Operating System (IOS)** — analogous to how an OS manages processes, memory, and I/O on a single machine, Narad manages applications, resources, and connectivity across an entire server fleet.

**The core metaphor:** Narad is to your infrastructure what an operating system is to a computer. The NCC is the kernel. The Agent is the device driver. The Registry is the filesystem. Applications are processes. Tunnels are network interfaces. Ports are file descriptors.

---

## 2. INFRASTRUCTURE KERNEL ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                     NARAD V4 — INFRASTRUCTURE OPERATING SYSTEM               │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                    INFRASTRUCTURE KERNEL (NCC)                          │ │
│  │                                                                         │ │
│  │  ┌──────────────────────────────────────────────────────────────────┐  │ │
│  │  │                      CONTROL PLANE                                │  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │SCHEDULER │ │RESOURCE  │ │DESIRED   │ │CONFIGURATION       │  │  │ │
│  │  │  │          │ │MANAGER   │ │STATE     │ │MANAGER             │  │  │ │
│  │  │  │Priority  │ │CPU/RAM/  │ │ENGINE    │ │Global config       │  │  │ │
│  │  │  │queue,    │ │Disk/Port │ │Desired   │ │Feature flags       │  │  │ │
│  │  │  │parallel, │ │allocator │ │vs Actual │ │Policy engine       │  │  │ │
│  │  │  │retry     │ │          │ │reconcile │ │                    │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │EVENT BUS │ │REGISTRY  │ │AI ENGINE │ │SECURITY            │  │  │ │
│  │  │  │Pub/Sub   │ │Single    │ │LLM Router│ │MANAGER             │  │  │ │
│  │  │  │NATS      │ │Source of │ │13 Agents │ │mTLS,RBAC,Audit     │  │  │ │
│  │  │  │          │ │Truth     │ │Predictive│ │                    │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  └──────────────────────────────────────────────────────────────────┘  │ │
│  │                                                                         │ │
│  │  ┌──────────────────────────────────────────────────────────────────┐  │ │
│  │  │                      DATA PLANE                                   │  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │REST API  │ │WebSocket │ │gRPC Agent│ │NATS Event          │  │  │ │
│  │  │  │Gateway   │ │Gateway   │ │Gateway   │ │Gateway             │  │  │ │
│  │  │  │(chi)     │ │          │ │          │ │                    │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  └──────────────────────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                      │                                       │
│                                      │ gRPC (mTLS 1.3)                       │
│                                      ▼                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                     AGENT RUNTIME (per server)                          │ │
│  │                                                                         │ │
│  │  ┌──────────────────────────────────────────────────────────────────┐  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │PM2       │ │PORT      │ │TUNNEL    │ │DEPLOYMENT          │  │  │ │
│  │  │  │EXECUTOR  │ │MANAGER   │ │MANAGER   │ │EXECUTOR            │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │MONITORING│ │TRAFFIC   │ │WINDOWS   │ │DOCKER              │  │  │ │
│  │  │  │COLLECTOR │ │CONTRL EXE│ │SVC MGR   │ │RUNTIME             │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────────┐  │  │ │
│  │  │  │LOG       │ │HEARTBEAT │ │MANIFEST  │ │STATE               │  │  │ │
│  │  │  │STREAMER  │ │STREAM    │ │READER    │ │REPORTER            │  │  │ │
│  │  │  └──────────┘ └──────────┘ └──────────┘ └────────────────────┘  │  │ │
│  │  └──────────────────────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                     INFRASTRUCTURE REGISTRY                             │ │
│  │                                                                         │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐ │ │
│  │  │Servers   │ │Apps      │ │Ports     │ │Tunnels   │ │Certificates  │ │ │
│  │  │(existing)│ │(hosted)  │ │(managed) │ │(V3 multi)│ │(SSL/TLS)     │ │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────────┘ │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐ │ │
│  │  │Domains   │ │PM2       │ │Windows   │ │Docker    │ │Deployments   │ │ │
│  │  │(mapped)  │ │Processes │ │Services  │ │Containers│ │(history)     │ │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────────┘ │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐ │ │
│  │  │Traffic   │ │Depend-   │ │Resources │ │Events    │ │Audit         │ │ │
│  │  │Routes    │ │encies    │ │(alloc)   │ │(stream)  │ │(immutable)   │ │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────────┘ │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │                     INFRASTRUCTURE OBJECT MODEL                         │ │
│  │                                                                         │ │
│  │  Every object inherits from InfraObject:                                │ │
│  │  { id, type, name, owner, state, health, dependencies[],                │ │
│  │    events[], metrics{}, audit_history[], created_at, updated_at }       │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.1 Kernel Subsystem Responsibilities

| Subsystem | Role | Analogy (OS) |
|---|---|---|
| **Scheduler** | Queues, prioritizes, executes infrastructure operations | Process Scheduler |
| **Resource Manager** | Allocates CPU/RAM/Disk/Ports across fleet | Memory Manager |
| **Desired State Engine** | Continuously reconciles desired vs actual state | Init/Systemd |
| **Configuration Manager** | Global configuration, feature flags, policies | Registry/Sysctl |
| **Event Bus** | Module-to-module communication | Signals/IPC |
| **Registry** | Single source of truth for all infrastructure state | Filesystem |
| **AI Engine** | Predicts, analyzes, self-heals | Scheduler heuristics |
| **Security Manager** | Authentication, authorization, audit | Kernel Security Module |

### 2.2 Infrastructure Object Model

```go
// Every entity in Narad implements this interface
type InfraObject interface {
    ID()          string
    Type()        string        // server, application, pm2_process, port, tunnel, etc.
    State()       ObjectState   // pending, provisioning, deploying, starting, healthy, warning, degraded, recovering, failed, maintenance, archived
    Health()      HealthStatus  // healthy, degraded, unhealthy, unknown
    Owner()       string
    Dependencies() []Dependency
    Events()      []Event
    Metrics()     map[string]float64
    AuditHistory() []AuditEntry
}

type ObjectState string
const (
    StatePending      ObjectState = "pending"
    StateProvisioning ObjectState = "provisioning"
    StateDeploying    ObjectState = "deploying"
    StateStarting     ObjectState = "starting"
    StateHealthy      ObjectState = "healthy"
    StateWarning      ObjectState = "warning"
    StateDegraded     ObjectState = "degraded"
    StateRecovering   ObjectState = "recovering"
    StateFailed       ObjectState = "failed"
    StateMaintenance  ObjectState = "maintenance"
    StateArchived     ObjectState = "archived"
)

type HealthStatus string
const (
    HealthHealthy   HealthStatus = "healthy"
    HealthDegraded  HealthStatus = "degraded"
    HealthUnhealthy HealthStatus = "unhealthy"
    HealthUnknown   HealthStatus = "unknown"
)
```

### 2.3 Infrastructure Object Hierarchy

```
InfraObject
├── Server
│   ├── CPU, RAM, Disk, Network, GPU, Temperature
│   └── Hosts: [Application, Process, Port, Tunnel, DockerContainer]
├── Application (Managed)
│   ├── Runtime (nodejs, python, dotnet, java, go, rust, docker)
│   ├── Ports: [Port]
│   ├── Dependencies: [Database, Redis, Queue, ExternalAPI]
│   └── Deployments: [Deployment]
├── PM2Process
│   ├── CPU, Memory, Uptime, Restarts
│   ├── Cluster: [PM2Instance]
│   └── Logs: [LogEntry]
├── WindowsService
│   ├── Status, StartupType, ProcessID
│   └── Dependencies: [Service, Database]
├── DockerContainer
│   ├── Image, Ports, Volumes, Networks
│   └── Health: CheckResult
├── Port
│   ├── Protocol (tcp/udp), Number, State (open/closed/reserved)
│   └── Owner: Application | PM2Process | DockerContainer
├── Tunnel
│   ├── Type (wireguard/ssh/frp/cloudflare/tailscale/openvpn)
│   ├── Latency, PacketLoss, Bandwidth
│   └── Backup: Tunnel
├── TrafficRoute (Reverse Proxy Route)
│   ├── Domain, Path, Target, Protocol
│   └── SSL: Certificate
├── Certificate
│   ├── Type (ssl/tls/mtls), Expiry, SANs
│   └── AutoRenew: Boolean
├── Domain
│   ├── FQDN, Provider, Records: [DNSRecord]
│   └── SSL: Certificate
├── Database
│   ├── Type (postgresql/redis/mysql/sqlserver), Version
│   └── Connections: [Connection]
├── Redis
│   ├── Version, Memory, Keys, Clients
│   └── Replication: Role (master/slave/sentinel)
├── Queue
│   ├── Type (nats/kafka/rabbitmq), Topics
│   └── Messages: Rate, Lag
├── NetworkInterface
│   ├── Name, IP, MAC, Speed
│   └── Traffic: RxBytes, TxBytes
└── Deployment
    ├── Application, Version, Commit, Strategy
    └── Status: queued → building → deploying → running → failed → rolled_back
```

---

## 3. REGISTRY DESIGN (Single Source of Truth)

### 3.1 Architecture

```
┌───────────────────────────────────────────────────────────────┐
│                     INFRASTRUCTURE REGISTRY                     │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐  │
│  │ Registry API (REST + gRPC)                               │  │
│  │ • Register(entity)    • Get(id)     • List(filter)       │  │
│  │ • Update(entity)      • Delete(id)  • Search(query)      │  │
│  │ • GetState(id)        • GetHealth(id) • GetDeps(id)      │  │
│  │ • GetMetrics(id)      • GetEvents(id) • GetAudit(id)     │  │
│  └───────────────────────┬─────────────────────────────────┘  │
│                          │                                     │
│  ┌───────────────────────▼─────────────────────────────────┐  │
│  │ Registry Store (PostgreSQL + Redis Cache)                │  │
│  │ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌────────────────┐  │  │
│  │ │Entities │ │States   │ │Deps     │ │Metrics         │  │  │
│  │ │Table    │ │Table    │ │Graph    │ │Timeseries      │  │  │
│  │ └─────────┘ └─────────┘ └─────────┘ └────────────────┘  │  │
│  │ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌────────────────┐  │  │
│  │ │Events   │ │Audit    │ │Configs  │ │Versions        │  │  │
│  │ │Stream   │ │Log      │ │Table    │ │History         │  │  │
│  │ └─────────┘ └─────────┘ └─────────┘ └────────────────┘  │  │
│  └─────────────────────────────────────────────────────────┘  │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐  │
│  │ Registry Watchers                                        │  │
│  │ • StateChangeWatcher → Event Bus                         │  │
│  │ • HealthWatcher → Alert Engine                           │  │
│  │ • DependencyWatcher → Impact Analyzer                    │  │
│  │ • DriftWatcher → Desired State Engine                    │  │
│  └─────────────────────────────────────────────────────────┘  │
└───────────────────────────────────────────────────────────────┘
```

### 3.2 Registry Database Tables

```sql
-- Core registry table: polymorphic entity store
CREATE TABLE registry_entities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type VARCHAR(50) NOT NULL,     -- server, application, pm2_process, port, tunnel, etc.
    entity_name VARCHAR(255) NOT NULL,
    owner_id UUID,
    parent_id UUID REFERENCES registry_entities(id),
    state VARCHAR(20) NOT NULL DEFAULT 'pending',
    health VARCHAR(20) NOT NULL DEFAULT 'unknown',
    metadata JSONB DEFAULT '{}',         -- Type-specific fields
    labels JSONB DEFAULT '{}',           -- Key-value tags
    annotations JSONB DEFAULT '{}',      -- Non-identifying metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ               -- Soft delete
);

-- Dependencies: directed graph of entity relationships
CREATE TABLE registry_dependencies (
    id BIGSERIAL PRIMARY KEY,
    source_id UUID NOT NULL REFERENCES registry_entities(id),
    target_id UUID NOT NULL REFERENCES registry_entities(id),
    dependency_type VARCHAR(50) NOT NULL, -- requires, hosts, connects_to, runs_on, exposes
    is_critical BOOLEAN DEFAULT false,    -- If true, failure of target cascades to source
    metadata JSONB DEFAULT '{}',
    UNIQUE(source_id, target_id, dependency_type)
);

-- Resource allocations tracked per entity
CREATE TABLE registry_resources (
    id BIGSERIAL PRIMARY KEY,
    entity_id UUID NOT NULL REFERENCES registry_entities(id),
    resource_type VARCHAR(50) NOT NULL,   -- cpu_cores, ram_mb, disk_gb, port, bandwidth_mbps
    allocated_value FLOAT NOT NULL,
    used_value FLOAT DEFAULT 0,
    unit VARCHAR(20) NOT NULL,
    server_id UUID REFERENCES servers(server_id), -- Which server the resource is on
    allocated_at TIMESTAMPTZ DEFAULT NOW(),
    released_at TIMESTAMPTZ
);

-- State transitions logged immutably
CREATE TABLE registry_state_transitions (
    id BIGSERIAL PRIMARY KEY,
    entity_id UUID NOT NULL REFERENCES registry_entities(id),
    from_state VARCHAR(20),
    to_state VARCHAR(20) NOT NULL,
    reason TEXT,
    triggered_by VARCHAR(100),           -- 'user', 'agent', 'scheduler', 'ai', 'auto'
    triggered_by_id VARCHAR(255),
    transitioned_at TIMESTAMPTZ DEFAULT NOW()
);

-- Entity versions for rollback/history
CREATE TABLE registry_versions (
    id BIGSERIAL PRIMARY KEY,
    entity_id UUID NOT NULL REFERENCES registry_entities(id),
    version INTEGER NOT NULL,
    snapshot JSONB NOT NULL,             -- Full entity state at this version
    change_summary TEXT,
    created_by VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(entity_id, version)
);
```

### 3.3 Registry API

```
POST   /api/v2/registry/entities                  — Register new entity
GET    /api/v2/registry/entities/{id}              — Get entity
PUT    /api/v2/registry/entities/{id}              — Update entity
DELETE /api/v2/registry/entities/{id}              — Archive entity
GET    /api/v2/registry/entities?type={t}&state={s}— List with filters
GET    /api/v2/registry/entities/{id}/state        — Get current state
PUT    /api/v2/registry/entities/{id}/state        — Transition state
GET    /api/v2/registry/entities/{id}/health       — Get health
GET    /api/v2/registry/entities/{id}/dependencies  — Get deps graph (upstream + downstream)
GET    /api/v2/registry/entities/{id}/resources     — Get resource allocations
GET    /api/v2/registry/entities/{id}/events        — Get event history
GET    /api/v2/registry/entities/{id}/audit         — Get audit trail
GET    /api/v2/registry/entities/{id}/versions      — Get version history
POST   /api/v2/registry/entities/{id}/rollback      — Rollback to previous version
GET    /api/v2/registry/search?q={query}            — Full-text search
GET    /api/v2/registry/impact?entity={id}          — Blast radius analysis
```

---

## 4. RESOURCE MANAGER DESIGN

### 4.1 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      RESOURCE MANAGER                             │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Resource Allocator                                           │ │
│  │ • Receives resource requests from Scheduler                  │ │
│  │ • Checks available capacity per server                       │ │
│  │ • Reserves resources atomically                              │ │
│  │ • Releases resources on decommission                         │ │
│  │ • Prevents over-allocation (hard reject)                     │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Resource Types                                               │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐  │ │
│  │ │CPU Cores │ │RAM (MB)  │ │Disk (GB) │ │Port Numbers    │  │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └────────────────┘  │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐  │ │
│  │ │Bandwidth │ │File      │ │Process   │ │IP Addresses    │  │ │
│  │ │(Mbps)    │ │Handles   │ │Slots     │ │                │  │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └────────────────┘  │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Capacity Planning                                            │ │
│  │ • Per-server capacity: total, allocated, used, free          │ │
│  │ • Per-fleet capacity: aggregate across all servers           │ │
│  │ • Forecasts: when will we run out of capacity?               │ │
│  │ • Recommendations: which server to deploy to?                │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Allocation Rules                                             │ │
│  │ • Hard limits: never exceed physical capacity                │ │
│  │ • Soft limits: warn at 80% utilization                       │ │
│  │ • Overcommit: allowed for CPU (x4), not for RAM/Disk/Port    │ │
│  │ • Affinity: prefer same-DC, then same-region, then any       │ │
│  │ • Anti-affinity: spread replicas across servers              │ │
│  │ • Quota: per-tenant/per-team limits                          │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 4.2 Resource Allocation Flow

```
DeployRequest arrives
    │
    ▼
ResourceManager.Allocate(request)
    │
    ├── Parse narad.yaml → extract resource requirements
    │
    ├── Query Registry for server capacities
    │   └── SELECT server_id, SUM(allocated) FROM registry_resources
    │       WHERE resource_type IN ('cpu_cores','ram_mb','disk_gb','port')
    │       GROUP BY server_id
    │
    ├── FindBestServer(requirements, constraints)
    │   ├── Filter: servers with enough free capacity
    │   ├── Score: affinity, current load, proximity
    │   └── Select: highest-scored server
    │
    ├── IF no server found:
    │   └── Return error: "Insufficient resources. Need: X CPU, Y RAM, Z Disk, W Ports"
    │
    ├── ReserveResources(server, requirements)  -- Atomic transaction
    │   └── BEGIN
    │       INSERT INTO registry_resources (entity_id, server_id, resource_type, allocated_value, unit)
    │       VALUES ($1, $2, 'cpu_cores', 2, 'cores'),
    │              ($1, $2, 'ram_mb', 512, 'mb'),
    │              ($1, $2, 'disk_gb', 10, 'gb'),
    │              ($1, $2, 'port', 3000, 'tcp/3000');
    │       COMMIT
    │
    └── Return AllocationResult { server, resources[], reservation_id }
```

### 4.3 Resource Manager API

```
GET    /api/v2/resources/servers/{id}/capacity     — Server capacity: total/free/used
GET    /api/v2/resources/fleet/capacity             — Fleet-wide capacity summary
POST   /api/v2/resources/allocate                   — Allocate resources (called by Scheduler)
POST   /api/v2/resources/release/{reservation_id}   — Release reservation
GET    /api/v2/resources/forecast                   — Capacity forecast
GET    /api/v2/resources/recommend                  — Deployment server recommendation
```

---

## 5. SCHEDULER DESIGN

### 5.1 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         SCHEDULER                                 │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Job Queue                                                    │ │
│  │ ┌──────────────────────────────────────────────────────┐    │ │
│  │ │ Priority 1 (CRITICAL): Security patches, cert renew  │    │ │
│  │ │ Priority 2 (HIGH):     Production deployments        │    │ │
│  │ │ Priority 3 (MEDIUM):   Staging deployments           │    │ │
│  │ │ Priority 4 (LOW):      Dev deployments, maintenance  │    │ │
│  │ │ Priority 5 (BATCH):    Backups, scans, reports       │    │ │
│  │ └──────────────────────────────────────────────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Job Lifecycle                                                │ │
│  │                                                               │ │
│  │  QUEUED → VALIDATING → APPROVED → DISPATCHING → RUNNING      │ │
│  │     │                     │           │            │          │ │
│  │     │                     ▼           │            ▼          │ │
│  │     │                  REJECTED       │      ┌──────────┐    │ │
│  │     │                                 │      │ RETRYING │    │ │
│  │     │                                 │      └────┬─────┘    │ │
│  │     │                                 │           │          │ │
│  │     ▼                                 ▼           ▼          │ │
│  │  CANCELLED ←──────────────────── FAILED      COMPLETED       │ │
│  │                                       \                      │ │
│  │                                        └──→ ROLLED_BACK      │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Scheduling Policies                                          │ │
│  │ • FIFO within same priority                                  │ │
│  │ • Max concurrent jobs per server (default: 3)                │ │
│  │ • Max concurrent jobs fleet-wide (default: 50)               │ │
│  │ • Maintenance windows: blackout periods for deployments      │ │
│  │ • Dependency ordering: deploy Redis before app that uses it  │ │
│  │ • Health gate: don't deploy to unhealthy server              │ │
│  │ • Retry: 3 attempts with exponential backoff                 │ │
│  │ • Timeout: kill job after configurable deadline              │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 5.2 Job Types

```go
type JobType string
const (
    JobDeploy        JobType = "deploy"         // Application deployment
    JobRollback      JobType = "rollback"       // Deployment rollback
    JobRestart       JobType = "restart"        // Application/PM2 restart
    JobStop          JobType = "stop"           // Application/PM2 stop
    JobScale         JobType = "scale"          // Scale PM2 instances
    JobTunnelCreate  JobType = "tunnel_create"  // Create tunnel
    JobTunnelRepair  JobType = "tunnel_repair"  // Repair broken tunnel
    JobCertRenew     JobType = "cert_renew"     // Certificate renewal
    JobBackup        JobType = "backup"         // Scheduled backup
    JobRestore       JobType = "restore"        // Restore from backup
    JobScan          JobType = "scan"           // Port/security scan
    JobMaintenance   JobType = "maintenance"    // Server maintenance mode
    JobHeal          JobType = "heal"           // AI-initiated self-heal
)
```

### 5.3 Scheduler API

```
POST   /api/v2/scheduler/jobs                       — Submit job
GET    /api/v2/scheduler/jobs                        — List jobs (filter by status/type/server)
GET    /api/v2/scheduler/jobs/{id}                   — Get job detail + logs
POST   /api/v2/scheduler/jobs/{id}/cancel            — Cancel pending job
POST   /api/v2/scheduler/jobs/{id}/retry             — Retry failed job
POST   /api/v2/scheduler/jobs/{id}/approve           — Approve job (if approval required)
POST   /api/v2/scheduler/jobs/{id}/reject            — Reject job
GET    /api/v2/scheduler/queue                        — Current queue status
GET    /api/v2/scheduler/policies                     — Scheduling policies
```

---

## 6. EVENT BUS DESIGN

### 6.1 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         EVENT BUS (NATS)                          │
│                                                                   │
│  PUBLISHERS                    SUBJECTS                SUBSCRIBERS│
│  ┌──────────┐           narad.events.server.>    ┌────────────┐  │
│  │Scheduler │──┐        narad.events.app.>       │Monitoring  │  │
│  └──────────┘  │        narad.events.deploy.>    └────────────┘  │
│  ┌──────────┐  │     narad.events.tunnel.>       ┌────────────┐  │
│  │Resource  │──┤     narad.events.port.>         │AlertEngine │  │
│  │Manager   │  │    narad.events.pm2.>           └────────────┘  │
│  └──────────┘  │    narad.events.cert.>          ┌────────────┐  │
│  ┌──────────┐  │   narad.events.security.>       │Notifier    │  │
│  │Desired   │──┤─── narad.events.health.>  ──────└────────────┘  │
│  │State Eng │  │     narad.events.audit.>        ┌────────────┐  │
│  └──────────┘  │     narad.events.config.>       │AuditLogger │  │
│  ┌──────────┐  │   narad.events.maintenance.>    └────────────┘  │
│  │AI Engine │──┤      narad.events.drift.>       ┌────────────┐  │
│  └──────────┘  │  narad.events.traffic.>         │AI Engine   │  │
│  ┌──────────┐  │                                 └────────────┘  │
│  │Agent     │──┘                                 ┌────────────┐  │
│  │Heartbeat │                                    │Dashboard   │  │
│  └──────────┘                                    │(WebSocket) │  │
│                                                  └────────────┘  │
│  EVENT ENVELOPE:                                                  │
│  { id, type, source, timestamp, correlation_id,                  │
│    entity_type, entity_id, payload, severity }                    │
└─────────────────────────────────────────────────────────────────┘
```

### 6.2 Event Catalog

```go
// Standard event types (all modules publish/subscribe)
const (
    // Server events
    EventServerOnline      = "server.online"
    EventServerOffline     = "server.offline"
    EventServerDegraded    = "server.degraded"
    EventServerMaintenance = "server.maintenance"

    // Application events
    EventAppDeployStarted   = "app.deploy.started"
    EventAppDeployCompleted = "app.deploy.completed"
    EventAppDeployFailed    = "app.deploy.failed"
    EventAppDeployRollback  = "app.deploy.rolled_back"
    EventAppStarted         = "app.started"
    EventAppStopped         = "app.stopped"
    EventAppCrashed         = "app.crashed"
    EventAppRestarted       = "app.restarted"
    EventAppScaled          = "app.scaled"

    // Health events
    EventHealthChanged      = "health.changed"
    EventHealthCheckFailed  = "health.check_failed"
    EventHealthCheckPassed  = "health.check_passed"

    // Tunnel events
    EventTunnelCreated      = "tunnel.created"
    EventTunnelEstablished  = "tunnel.established"
    EventTunnelFailed       = "tunnel.failed"
    EventTunnelDegraded     = "tunnel.degraded"
    EventTunnelRecovered    = "tunnel.recovered"
    EventTunnelFailover     = "tunnel.failover"

    // Resource events
    EventResourceAllocated  = "resource.allocated"
    EventResourceReleased   = "resource.released"
    EventResourceThreshold  = "resource.threshold_exceeded"
    EventResourceExhausted  = "resource.exhausted"

    // Port events
    EventPortAllocated      = "port.allocated"
    EventPortReleased       = "port.released"
    EventPortConflict       = "port.conflict_detected"

    // Certificate events
    EventCertExpiring       = "cert.expiring"
    EventCertExpired        = "cert.expired"
    EventCertRenewed        = "cert.renewed"

    // Security events
    EventUnauthorizedAccess = "security.unauthorized"
    EventLoginFailed        = "security.login_failed"
    EventRBACChanged        = "security.rbac_changed"

    // Drift events
    EventDriftDetected      = "drift.detected"
    EventDriftAutoRepaired  = "drift.auto_repaired"
    EventDriftManualNeeded  = "drift.manual_intervention"

    // Config events
    EventConfigChanged      = "config.changed"
    EventConfigReloaded     = "config.reloaded"

    // AI events
    EventAIPrediction       = "ai.prediction"
    EventAIRecommendation   = "ai.recommendation"
    EventAISelfHeal         = "ai.self_heal_initiated"
    EventAISelfHealComplete = "ai.self_heal_completed"

    // Audit events
    EventAuditLogCreated    = "audit.log_created"
    EventAuditAnomaly       = "audit.anomaly_detected"
)
```

### 6.2 Event Data Flow Example

```
PM2 process crashes on server-5
    │
    ▼
Agent detects crash
    │
    ▼
Agent publishes: narad.events.app.crashed
    { entity_type: "pm2_process", entity_id: "pm2-gateway-01",
      payload: { exit_code: 1, signal: "SIGTERM", last_log: "..." } }
    │
    ├──→ Monitoring Service: Records metric, updates health
    ├──→ Alert Engine: Evaluates rules → creates alert if threshold exceeded
    ├──→ Notifier: Sends Slack/Email if alert is CRITICAL
    ├──→ AI Engine: LogIntelligence analyzes crash, RCAInvestigator correlates
    ├──→ Desired State Engine: Compares desired state → RESTART REQUIRED
    │       │
    │       ▼
    │   Desired State Engine → Scheduler
    │       │
    │       ▼
    │   Scheduler creates Job{ type: "restart", entity: "pm2-gateway-01" }
    │       │
    │       ▼
    │   Scheduler dispatches to Agent on server-5
    │       │
    │       ▼
    │   Agent executes: pm2 restart gateway-01
    │       │
    │       ▼
    │   Agent publishes: narad.events.app.restarted
    │       │
    │       ├──→ Monitoring: Health restored
    │       ├──→ Alert Engine: Auto-resolves alert
    │       ├──→ Audit: Records self-heal action
    │       └──→ Dashboard: Updates live status
    │
    └──→ Dashboard (WebSocket): Real-time status update
    └──→ Audit Logger: Records immutable event
```

---

## 7. DESIRED STATE ENGINE DESIGN

### 7.1 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                   DESIRED STATE ENGINE                            │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ State Sources                                                │ │
│  │                                                               │ │
│  │ DESIRED STATE                    ACTUAL STATE                │ │
│  │ ┌──────────────────┐            ┌──────────────────┐        │ │
│  │ │Registry          │            │Agent Heartbeats  │        │ │
│  │ │(declared by user │            │(reported every    │        │ │
│  │ │ or manifest)     │            │ 250ms per server) │        │ │
│  │ └────────┬─────────┘            └────────┬─────────┘        │ │
│  │          │                               │                   │ │
│  │          └───────────┬───────────────────┘                   │ │
│  │                      ▼                                       │ │
│  │          ┌──────────────────────┐                            │ │
│  │          │  RECONCILIATION LOOP │  (runs every 5 seconds)    │ │
│  │          │                      │                            │ │
│  │          │  FOR EACH entity:    │                            │ │
│  │          │    desired = Registry.GetDesired(entity)          │ │
│  │          │    actual  = Agent.GetActual(entity)              │ │
│  │          │                                                    │ │
│  │          │    IF desired == actual:                          │ │
│  │          │      → No action                                  │ │
│  │          │                                                    │ │
│  │          │    IF desired != actual:                          │ │
│  │          │      → Publish EventDriftDetected                 │ │
│  │          │      → Compute diff                               │ │
│  │          │      → IF auto_repairable:                        │ │
│  │          │          → Scheduler.Submit(RepairJob)            │ │
│  │          │      → ELSE:                                      │ │
│  │          │          → Publish EventDriftManualNeeded         │ │
│  │          │          → Alert operator                         │ │
│  │          └──────────────────────┘                            │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Repair Actions (Auto-Heal)                                   │ │
│  │                                                               │ │
│  │ DRIFT DETECTED             AUTO REPAIR ACTION                │ │
│  │ ─────────────              ─────────────────                 │ │
│  │ PM2 process stopped      → pm2 restart <name>               │ │
│  │ PM2 wrong instances      → pm2 scale <name> <desired>       │ │
│  │ Tunnel disconnected      → reconnect tunnel                  │ │
│  │ Tunnel degraded          → activate backup tunnel            │ │
│  │ Port conflict            → reassign port                     │ │
│  │ Cert expiring (<7 days)  → auto-renew certificate            │ │
│  │ Config drift             → reapply desired config            │ │
│  │ Windows service stopped  → Start-Service <name>             │ │
│  │ Docker container down    → docker start <name>              │ │
│  │ CPU > 95% for 5min       → Alert (can't auto-fix CPU)       │ │
│  │ Disk > 95%               → Alert + rotate logs              │ │
│  │ Memory leak detected     → Alert + scheduled restart         │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Auto-Repair Policies (per entity)                            │ │
│  │                                                               │ │
│  │ policy:                                                       │ │
│  │   auto_repair: true|false          # Enable auto-heal        │ │
│  │   max_auto_repairs_per_hour: 3     # Rate limit              │ │
│  │   cooldown_seconds: 300            # Wait between repairs    │ │
│  │   escalation_after_failures: 3     # Escalate to human       │ │
│  │   repair_strategy: restart|recreate|failover|notify_only     │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 7.2 Desired State API

```
GET    /api/v2/state/desired?entity={id}           — Get desired state
PUT    /api/v2/state/desired?entity={id}           — Set desired state
GET    /api/v2/state/actual?entity={id}            — Get actual state (from agent)
GET    /api/v2/state/diff?entity={id}              — Compute desired vs actual diff
GET    /api/v2/state/drifts                         — List all current drifts
POST   /api/v2/state/reconcile?entity={id}         — Force reconciliation
PUT    /api/v2/state/policies?entity={id}           — Set auto-repair policy
```

---

## 8. TRAFFIC CONTROLLER DESIGN

### 8.1 Architecture (Replaces "Reverse Proxy Manager")

```
┌─────────────────────────────────────────────────────────────────┐
│                     TRAFFIC CONTROLLER                             │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Route Manager                                                │ │
│  │ • Route CRUD (domain → target)                              │ │
│  │ • SSL termination binding                                    │ │
│  │ • WebSocket upgrade support                                  │ │
│  │ • Health check integration                                   │ │
│  │ • Load balancing rules                                       │ │
│  │ • Rate limiting rules                                        │ │
│  │ • Middleware chain (auth, cors, compress)                    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Proxy Drivers (Agent-side)                                   │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────────────┐  │ │
│  │ │IIS Driver│ │Traefik   │ │HAProxy   │ │Apache Driver   │  │ │
│  │ │appcmd    │ │Driver    │ │Driver    │ │                │  │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └────────────────┘  │ │
│  │ ┌──────────────────────────────────────────────────────────┐│ │
│  │ │Nginx Driver (future)                                     ││ │
│  │ └──────────────────────────────────────────────────────────┘│ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Config Lifecycle                                             │ │
│  │                                                               │ │
│  │  READ ──→ MODIFY ──→ VALIDATE ──→ BACKUP ──→ APPLY ──→ RELOAD│ │
│  │                                                               │ │
│  │  On failure: RESTORE from backup                               │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 8.2 Traffic Controller API

```
GET    /api/v2/traffic/proxies                         — List registered proxies
POST   /api/v2/traffic/proxies                         — Register proxy
GET    /api/v2/traffic/proxies/{id}/config              — Read current config
PUT    /api/v2/traffic/proxies/{id}/config              — Update config
POST   /api/v2/traffic/proxies/{id}/validate            — Validate config syntax
POST   /api/v2/traffic/proxies/{id}/reload              — Apply + reload
POST   /api/v2/traffic/proxies/{id}/rollback            — Restore previous config
GET    /api/v2/traffic/proxies/{id}/routes              — List routes
POST   /api/v2/traffic/proxies/{id}/routes              — Add route
PUT    /api/v2/traffic/proxies/{id}/routes/{rid}        — Update route
DELETE /api/v2/traffic/proxies/{id}/routes/{rid}        — Delete route
POST   /api/v2/traffic/proxies/{id}/ssl/bind            — Bind SSL cert
POST   /api/v2/traffic/proxies/{id}/ssl/unbind          — Unbind SSL cert
GET    /api/v2/traffic/proxies/{id}/health              — Proxy health
```

---

## 9. PLATFORM RUNTIME DESIGN

### 9.1 What is a Managed Application?

A **Managed Application** is any application registered with Narad that automatically receives the full platform runtime — monitoring, logging, health checks, restart policies, backups, and lifecycle management.

```
┌─────────────────────────────────────────────────────────────────┐
│                    MANAGED APPLICATION                            │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ narad.yaml (Application Manifest)                            │ │
│  │ ──────────────────────────────────────────────────────────── │ │
│  │ name: "payment-api"                                          │ │
│  │ runtime: nodejs                                              │ │
│  │ framework: express                                           │ │
│  │ version: "2.3.1"                                             │ │
│  │ repository: "github.com/algoiq/payment-api"                  │ │
│  │ build: "npm ci && npm run build"                             │ │
│  │ start: "npm start"                                           │ │
│  │ health: "/health"                                            │ │
│  │ resources:                                                   │ │
│  │   cpu: 2                                                     │ │
│  │   ram: "512MB"                                               │ │
│  │   disk: "10GB"                                               │ │
│  │ ports:                                                       │ │
│  │   - 3000/tcp                                                 │ │
│  │ ssl:                                                         │ │
│  │   enabled: true                                              │ │
│  │   provider: letsencrypt                                      │ │
│  │ domain: "payments.algoiq.com"                                │ │
│  │ restart_policy:                                              │ │
│  │   max_restarts: 3                                            │ │
│  │   restart_delay: "5s"                                        │ │
│  │ deployment:                                                  │ │
│  │   strategy: blue_green                                       │ │
│  │   health_check_retries: 5                                    │ │
│  │   health_check_interval: "2s"                                │ │
│  │   rollback_on_failure: true                                  │ │
│  │ scaling:                                                     │ │
│  │   min_instances: 2                                           │ │
│  │   max_instances: 8                                           │ │
│  │   cpu_threshold: 70                                          │ │
│  │ dependencies:                                                │ │
│  │   - type: postgresql                                         │ │
│  │     name: "payment-db"                                       │ │
│  │   - type: redis                                              │ │
│  │     name: "payment-cache"                                    │ │
│  │ monitoring:                                                  │ │
│  │   metrics_port: 9090                                         │ │
│  │   alert_cpu_threshold: 90                                    │ │
│  │   alert_memory_threshold: 85                                 │ │
│  │   alert_error_rate: 5                                        │ │
│  │ backup:                                                      │ │
│  │   schedule: "0 2 * * *"                                      │ │
│  │   retention: "7d"                                            │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  AUTOMATICALLY PROVISIONED:                                       │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ ✓ CPU monitoring        ✓ RAM monitoring                    │ │
│  │ ✓ Disk monitoring       ✓ Network monitoring                │ │
│  │ ✓ Health checks         ✓ Auto-restart                      │ │
│  │ ✓ Log aggregation       ✓ Metrics export                    │ │
│  │ ✓ Port assignment       ✓ SSL certificate                   │ │
│  │ ✓ Domain mapping        ✓ Traffic routing                   │ │
│  │ ✓ Deployment history    ✓ Version tracking                  │ │
│  │ ✓ Dependency graph      ✓ Impact analysis                   │ │
│  │ ✓ Backup schedule       ✓ Recovery procedure                │ │
│  │ ✓ AI anomaly detection  ✓ Self-healing                      │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 9.2 Platform Runtime API

```
POST   /api/v2/apps                                   — Register application (from manifest)
GET    /api/v2/apps/{id}                              — Get application + all provisioned resources
PUT    /api/v2/apps/{id}                              — Update manifest
DELETE /api/v2/apps/{id}                              — Decommission application
POST   /api/v2/apps/{id}/deploy                       — Deploy
POST   /api/v2/apps/{id}/rollback                     — Rollback
POST   /api/v2/apps/{id}/restart                      — Restart
POST   /api/v2/apps/{id}/scale/{n}                    — Scale to N instances
GET    /api/v2/apps/{id}/status                       — Current status
GET    /api/v2/apps/{id}/logs                         — Log stream (SSE)
GET    /api/v2/apps/{id}/metrics                      — Metrics
GET    /api/v2/apps/{id}/dependencies                  — Dependency graph
POST   /api/v2/apps/{id}/validate                     — Validate manifest
```

---

## 10. APPLICATION MANIFEST SPECIFICATION (`narad.yaml`)

### 10.1 Full Schema

```yaml
# narad.yaml — Application Manifest v1.0
apiVersion: narad.io/v1
kind: Application

metadata:
  name: string              # Required: Unique application name
  namespace: string         # Optional: Team/project namespace
  labels: map[string]string # Optional: Key-value tags
  annotations: map[string]string # Optional: Non-identifying metadata
  description: string       # Optional: Human-readable description

spec:
  runtime:
    type: enum              # nodejs | nextjs | react | dotnet | python | java | go | rust | docker | custom
    version: string         # Runtime version constraint (e.g., ">=18.0.0")
    framework: string       # Optional: express, fastify, django, spring, gin, actix, etc.

  source:
    repository: string      # Git URL
    branch: string          # Default: main
    buildCommand: string    # Shell command to build
    startCommand: string    # Shell command to start
    workingDirectory: string # Relative path in repo

  resources:
    cpu:
      min: float            # Minimum CPU cores
      max: float            # Maximum CPU cores
    memory:
      min: string           # Minimum RAM (e.g., "256MB")
      max: string           # Maximum RAM (e.g., "1GB")
    disk:
      size: string          # Required disk (e.g., "10GB")
      type: enum            # ssd | hdd
    gpu:
      count: integer        # Optional: GPU count
      type: string          # Optional: GPU type

  networking:
    ports:
      - port: integer
        protocol: enum      # tcp | udp
        name: string        # Optional: port name
        public: boolean     # Default: false
    domain: string          # Optional: FQDN
    ssl:
      enabled: boolean
      provider: enum        # letsencrypt | manual | vault
      certificateId: string # Optional: existing cert ID
    ingress:
      enabled: boolean
      proxy: string         # Optional: specific proxy ID
      rules:
        - path: string
          targetPort: integer
      middlewares:
        - name: string
          config: map

  scaling:
    minInstances: integer   # Default: 1
    maxInstances: integer   # Default: 1
    targetCPU: integer      # CPU % to trigger scale-up
    targetMemory: integer   # Memory % to trigger scale-up
    scaleDownDelay: string  # Default: "5m"

  deployment:
    strategy: enum          # direct | blue_green | canary | rolling
    canaryPercent: integer  # For canary: % of traffic to new version
    healthCheck:
      path: string          # e.g., "/health"
      port: integer
      interval: string      # Default: "5s"
      timeout: string       # Default: "3s"
      retries: integer      # Default: 3
      initialDelay: string  # Default: "10s"
    rollbackOnFailure: boolean # Default: true
    maxHistory: integer     # Default: 5 (keep last N deployments)

  dependencies:
    - name: string          # Dependency name
      type: enum            # postgresql | redis | mysql | sqlserver | nats | kafka | rabbitmq | external
      required: boolean     # Default: true
      connectionString: string # Optional: override connection

  health:
    liveness:
      path: string
      port: integer
    readiness:
      path: string
      port: integer
    startupProbe:
      path: string
      port: integer

  restartPolicy:
    maxRestarts: integer    # Default: 5
    restartDelay: string    # Default: "5s"
    backoffMultiplier: float # Default: 2.0
    maxRestartDelay: string # Default: "60s"

  monitoring:
    metricsPort: integer    # Prometheus metrics endpoint
    alerts:
      - metric: enum        # cpu | memory | disk | error_rate | latency
        threshold: float
        operator: enum      # gt | lt | gte | lte
        severity: enum      # critical | warning | info
        cooldown: string    # Default: "5m"
        channels: [string]  # email, slack, teams, pagerduty

  backup:
    enabled: boolean
    schedule: string        # Cron expression
    retention: string       # e.g., "7d" or "30d"
    type: enum              # full | incremental
    storage: string         # Optional: S3 bucket, etc.

  logging:
    format: enum            # json | text
    level: enum             # debug | info | warn | error
    redactFields: [string]  # Fields to redact from logs

  security:
    runAsNonRoot: boolean   # Default: true
    readOnlyRootFilesystem: boolean
    capabilities: [string]  # Linux capabilities
    seccompProfile: string  # Path to seccomp profile
    env:
      secrets: [string]     # Keys to fetch from Vault at runtime

  maintenance:
    gracePeriodSeconds: integer # Default: 30
    preStopCommand: string  # Command before stopping
    postStartCommand: string # Command after starting

  autoRepair:
    enabled: boolean        # Default: true
    maxRepairsPerHour: integer # Default: 3
    cooldownSeconds: integer # Default: 300
    escalationAfterFailures: integer # Default: 3
    strategy: enum          # restart | recreate | failover | notify_only
```

---

## 11. DIGITAL TWIN DESIGN

### 11.1 Live Infrastructure Map

```
┌─────────────────────────────────────────────────────────────────┐
│                     DIGITAL TWIN — LIVE TOPOLOGY                   │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Layer 1: Physical                                            │ │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐    │ │
│  │ │Mumbai DC │ │Delhi DC  │ │Cloud     │ │Edge Sites    │    │ │
│  │ │5 servers │ │3 servers │ │AWS/GCP   │ │2 locations   │    │ │
│  │ └──────────┘ └──────────┘ └──────────┘ └──────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Layer 2: Network                                             │ │
│  │ ┌──────────────────────────────────────────────────────┐    │ │
│  │ │ WireGuard Tunnels (green = healthy, yellow = degraded)│    │ │
│  │ │ SSH Backup Tunnels (dashed lines)                     │    │ │
│  │ │ Cloudflare Tunnels (blue arcs)                        │    │ │
│  │ └──────────────────────────────────────────────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Layer 3: Applications                                        │ │
│  │ ┌──────────────────────────────────────────────────────┐    │ │
│  │ │ PM2 Processes (circles, size = CPU%)                 │    │ │
│  │ │ Docker Containers (hexagons)                          │    │ │
│  │ │ Windows Services (squares)                            │    │ │
│  │ │ IIS App Pools (rounded rectangles)                    │    │ │
│  │ └──────────────────────────────────────────────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Layer 4: Dependencies                                        │ │
│  │ ┌──────────────────────────────────────────────────────┐    │ │
│  │ │ App → Redis → PostgreSQL (directed edges)             │    │ │
│  │ │ App → NATS → App (pub/sub graph)                      │    │ │
│  │ │ App → Tunnel → App (cross-server connections)         │    │ │
│  │ └──────────────────────────────────────────────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Layer 5: Traffic                                             │ │
│  │ ┌──────────────────────────────────────────────────────┐    │ │
│  │ │ Animated traffic flow lines (thickness = requests/sec)│    │ │
│  │ │ Color gradient: green (low) → yellow → red (high)     │    │ │
│  │ └──────────────────────────────────────────────────────┘    │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  INTERACTIONS:                                                    │
│  • Click any node → expand detail panel                          │
│  • Click any edge → show connection metrics                      │
│  • Double-click → zoom to entity                                 │
│  • Drag → pan canvas                                             │
│  • Search bar → highlight + focus entity                         │
│  • Filter panel → show/hide layers                               │
│  • Time slider → replay infrastructure changes                   │
│  • Right-click → contextual actions (restart, view logs, etc.)   │
└─────────────────────────────────────────────────────────────────┘
```

### 11.2 Digital Twin API

```
GET    /api/v2/digital-twin/topology                  — Full topology JSON (all layers)
GET    /api/v2/digital-twin/topology?layer=physical    — Single layer
GET    /api/v2/digital-twin/topology?entity={id}       — Subgraph centered on entity
WS     /api/v2/digital-twin/stream                     — Real-time topology updates
POST   /api/v2/digital-twin/simulate                   — What-if simulation
GET    /api/v2/digital-twin/timeline                   — Change timeline
GET    /api/v2/digital-twin/impact?entity={id}         — Blast radius analysis
```

---

## 12. V4 DATABASE SCHEMA (Incremental from V2)

### 12.1 New Tables (V4-specific)

```sql
-- Core registry (Section 3)
CREATE TABLE registry_entities (...);
CREATE TABLE registry_dependencies (...);
CREATE TABLE registry_resources (...);
CREATE TABLE registry_state_transitions (...);
CREATE TABLE registry_versions (...);

-- Scheduler
CREATE TABLE scheduler_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_type VARCHAR(50) NOT NULL,
    priority INTEGER DEFAULT 3,
    status VARCHAR(20) DEFAULT 'queued',
    entity_type VARCHAR(50),
    entity_id UUID,
    target_server_id UUID,
    payload JSONB NOT NULL,
    result JSONB,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    timeout_seconds INTEGER DEFAULT 300,
    scheduled_for TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_by VARCHAR(100),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Desired State
CREATE TABLE desired_states (
    entity_id UUID PRIMARY KEY REFERENCES registry_entities(id),
    desired_state VARCHAR(20) NOT NULL,
    desired_config JSONB NOT NULL DEFAULT '{}',
    auto_repair_enabled BOOLEAN DEFAULT true,
    max_repairs_per_hour INTEGER DEFAULT 3,
    cooldown_seconds INTEGER DEFAULT 300,
    escalation_after_failures INTEGER DEFAULT 3,
    repair_strategy VARCHAR(20) DEFAULT 'restart',
    last_reconciled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE drift_events (
    id BIGSERIAL PRIMARY KEY,
    entity_id UUID NOT NULL REFERENCES registry_entities(id),
    drift_type VARCHAR(50) NOT NULL,
    desired_value JSONB,
    actual_value JSONB,
    auto_repaired BOOLEAN DEFAULT false,
    repair_job_id UUID REFERENCES scheduler_jobs(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Traffic Controller
CREATE TABLE traffic_proxies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    server_id UUID NOT NULL REFERENCES servers(server_id),
    proxy_type VARCHAR(20) NOT NULL,
    config_path TEXT NOT NULL,
    config_hash VARCHAR(64),
    backup_path TEXT,
    status VARCHAR(20) DEFAULT 'unknown',
    version VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE traffic_routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    proxy_id UUID NOT NULL REFERENCES traffic_proxies(id),
    domain VARCHAR(255),
    path VARCHAR(500) DEFAULT '/',
    target_protocol VARCHAR(10) DEFAULT 'http',
    target_host VARCHAR(255) NOT NULL,
    target_port INTEGER NOT NULL,
    ssl_enabled BOOLEAN DEFAULT false,
    ssl_certificate_id UUID,
    websocket_support BOOLEAN DEFAULT false,
    load_balance VARCHAR(20) DEFAULT 'round_robin',
    rate_limit_rps INTEGER,
    middlewares JSONB DEFAULT '[]',
    status VARCHAR(20) DEFAULT 'active',
    priority INTEGER DEFAULT 100,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Application Manifest storage
CREATE TABLE application_manifests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL REFERENCES registry_entities(id),
    manifest_version VARCHAR(20) DEFAULT 'v1',
    raw_yaml TEXT NOT NULL,
    parsed_spec JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Digital Twin materialized view (computed every 5s)
-- Not an actual materialized view — computed in-memory by twin engine
-- But we cache the last computed state:
CREATE TABLE digital_twin_cache (
    id SERIAL PRIMARY KEY,
    topology_json JSONB NOT NULL,
    node_count INTEGER,
    edge_count INTEGER,
    computed_at TIMESTAMPTZ DEFAULT NOW()
);
```

### 12.2 Total V4 Tables

| Category | Tables | Status |
|---|---|---|
| **V2 Existing** | 12 tables | Preserved (servers, software, apis, connections, tunnels, agents, alerts, rca_reports, users, audit_logs, monitoring_metrics, documents) |
| **V3 Additions** | 15 tables | New (pm2, port, hosting, deployment, reverse_proxy, tunnels_v3, etc.) |
| **V4 Core** | 12 tables | New (registry, scheduler, state, traffic, manifests, twin) |
| **Total V4** | **39 tables** | |

---

## 13. V4 API ENDPOINTS SUMMARY

| Module | Endpoint Count | Prefix |
|---|---|---|
| Registry | 14 | `/api/v2/registry/` |
| Resource Manager | 5 | `/api/v2/resources/` |
| Scheduler | 8 | `/api/v2/scheduler/` |
| Desired State | 6 | `/api/v2/state/` |
| Traffic Controller | 11 | `/api/v2/traffic/` |
| Platform Runtime | 10 | `/api/v2/apps/` |
| Digital Twin | 6 | `/api/v2/digital-twin/` |
| PM2 Manager (V3) | 10 | `/api/v2/pm2/` |
| Port Manager (V3) | 7 | `/api/v2/ports/` |
| Hosting Manager (V3) | 9 | `/api/v2/hosting/` |
| Deployment (V3) | 7 | `/api/v2/deployments/` |
| Tunnel V3 (V3) | 8 | `/api/v2/tunnels/` |
| Auth (V2) | 6 | `/api/v1/auth/` |
| Servers (V2) | 6 | `/api/v1/servers/` |
| Monitoring (V2) | 6 | `/api/v1/monitoring/` |
| Alerts (V2) | 10 | `/api/v1/alerts/` |
| AI (V2) | 15 | `/api/v1/ai/` |
| **Total** | **144** | |

---

## 14. V4 AGENT DESIGN (Expanded)

```
agent/
├── Cargo.toml
├── proto/
│   ├── agent.proto              # Core (existing, fixed)
│   ├── registry.proto           # V4: Registry sync
│   ├── scheduler.proto          # V4: Job execution
│   ├── manifest.proto           # V4: Manifest parsing
│   └── traffic.proto            # V4: Traffic controller
├── narad-agent/
│   └── src/
│       ├── main.rs
│       ├── config.rs
│       ├── agent.rs             # Core lifecycle (existing, enhanced)
│       ├── kernel/              # V4: Agent Kernel
│       │   ├── mod.rs
│       │   ├── heartbeat.rs     # Persistent 250ms bidirectional stream
│       │   ├── registry.rs      # Local registry cache + sync to NCC
│       │   ├── scheduler.rs     # Job receiver + executor (V4)
│       │   ├── state.rs         # Actual state reporter (V4)
│       │   └── manifest.rs      # narad.yaml reader + validator (V4)
│       ├── pm2/                 # V3: PM2 Manager
│       ├── port/                # V3: Port Manager
│       ├── hosting/             # V3: Hosting Manager
│       ├── tunnel/              # V3/V4: Tunnel Manager
│       ├── traffic/             # V4: Traffic Controller Drivers
│       │   ├── mod.rs
│       │   ├── iis.rs
│       │   ├── traefik.rs
│       │   ├── haproxy.rs
│       │   ├── apache.rs
│       │   └── nginx.rs
│       ├── deployment/          # V3: Deployment Executor
│       ├── monitoring/          # V3: Extended Monitoring
│       ├── windows/             # V3: Windows Services
│       ├── docker/              # V3: Docker Manager
│       ├── security/            # V3: Security Enforcer
│       └── metrics.rs           # Existing, fixed
```

---

## 15. 40-SPRINT V4 IMPLEMENTATION PLAN

| Phase | Sprints | Focus | Readiness |
|---|---|---|---|
| **A: Critical Fixes** | 1-4 | mTLS, WireGuard tunnels, notifier, metrics, gRPC, backup, hardcoded data | 38% → 65% |
| **B: Infrastructure Kernel** | 5-8 | Registry, Resource Manager, Scheduler, Event Bus, Desired State Engine | 65% → 72% |
| **C: Core Modules** | 9-14 | PM2, Port, Hosting, Tunnel V3 | 72% → 80% |
| **D: Traffic & Deploy** | 15-18 | Traffic Controller, Deployment Manager, Platform Runtime | 80% → 85% |
| **E: AI & Digital Twin** | 19-24 | AI Brain, Predictions, Digital Twin, Operations Center | 85% → 92% |
| **F: Enterprise** | 25-30 | HA, DR, Multi-DC, Security, Testing, Docs, GA Release | 92% → 97% |
| **G: Post-GA** | 31-40 | K8s, Multi-tenant, Mobile, Marketplace, 10K scale | 97% → 99% |

---

## 16. AUDIT CLOSURE — V4 vs V2 Critical Issues

| V2 Audit Finding | Severity | V4 Resolution | Sprint |
|---|---|---|---|
| **Agent plaintext gRPC (no mTLS)** | CRITICAL | mTLS 1.3 wired on all Agent↔NCC communication | Sprint 1 |
| **No real tunnel in Agent** | CRITICAL | WireGuard + SSH + FRP + Cloudflare + Tailscale drivers | Sprint 1-4 |
| **Notifier all stubs** | CRITICAL | Full rewrite with 8 functional channels | Sprint 2 |
| **Disk metrics hardcoded 0.0** | HIGH | Real sysinfo Disks API | Sprint 2 |
| **Network metrics missing** | HIGH | Real sysinfo Networks API with rate calculation | Sprint 2 |
| **gRPC handlers not registered** | HIGH | Generated proto stubs + Register*Server call | Sprint 3 |
| **Prometheus gauges empty** | HIGH | UpdateMetrics() wired with real DB queries | Sprint 3 |
| **Backup restore is stub** | HIGH | Real pg_dump + config capture + restore pipeline | Sprint 4 |
| **Hardcoded demo data** | MEDIUM | All UI pages use live API with 0 fallback | Sprint 4 |
| **PM2 missing entirely** | MISSING | PM2 Manager: full lifecycle management | Sprint 9-10 |
| **Port management missing** | MISSING | Port Manager: scan, allocate, reserve, detect conflicts | Sprint 7-8 |
| **Reverse proxy missing** | MISSING | Traffic Controller: IIS/Traefik/HAProxy/Apache drivers | Sprint 15-16 |
| **Deployment missing** | MISSING | Deployment Manager: Git webhooks, queue, strategies | Sprint 17-18 |
| **Hosting missing** | MISSING | Platform Runtime: manifest-based, all runtimes | Sprint 11-14 |
| **Rust agent has 0 tests** | DEBT | Test suite: unit + integration | Sprint 25-27 |
| **No race condition protection** | DEBT | Scheduler provides serialized job execution per server | Sprint 5-6 |
| **No resource enforcement** | DEBT | Resource Manager hard-rejects over-allocation | Sprint 5-6 |
| **No desired state enforcement** | DEBT | Desired State Engine continuously reconciles | Sprint 7-8 |

---

## 17. PRODUCTION READINESS CHECKLIST

- [ ] mTLS 1.3 on all Agent↔NCC channels
- [ ] TLS 1.3 on all Browser↔NCC channels
- [ ] All 8 notification channels functional with retry
- [ ] WireGuard tunnels auto-establish + auto-recover
- [ ] Registry is single source of truth (no module maintains own state)
- [ ] Scheduler respects priority queue + resource limits
- [ ] Resource Manager rejects over-allocation
- [ ] Desired State Engine reconciles every 5 seconds
- [ ] Event bus handles 10K events/sec without loss
- [ ] Agent CPU usage < 2%, RAM < 50 MB
- [ ] Agent compiled for linux/amd64 + linux/arm64 + windows/amd64
- [ ] NCC handles 5K concurrent agents
- [ ] Dashboard loads in < 2 seconds
- [ ] All pages have loading, empty, and error states
- [ ] All pages work on mobile (< 960px)
- [ ] WCAG 2.1 AA compliance
- [ ] PostgreSQL streaming replication configured
- [ ] Redis Sentinel (3 nodes) configured
- [ ] Backup runs daily, restore tested weekly
- [ ] DR failover tested monthly
- [ ] Agent test coverage > 80%
- [ ] NCC Go test coverage > 85% (critical paths)
- [ ] E2E tests cover 10 critical user journeys
- [ ] All audit findings resolved or accepted
- [ ] Documentation updated (admin, user, dev, API, runbooks)

---

*Document Version: v4.0.0*
*Status: Architectural Blueprint — Awaiting Implementation Approval*
*Target GA: Sprint 30 (Week 60)*
*Final Readiness Target: 97% (GA), 99% (V4.5)*
