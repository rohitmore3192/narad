# Narad V4.5 — Runtime Abstraction Layer (RAL) Architecture

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Core Architecture Specification |
| **Version** | v4.5.0 |
| **Status** | Architectural Blueprint |
| **Author** | Chief Software Architect |
| **Principle** | Technology-agnostic. Capability-driven. Plugin-extensible. |
| **Classification** | Internal — Confidential |

---

## 1. ARCHITECTURAL PIVOT

### Before (V4)

```
Narad knows technologies directly:
  Narad → PM2
  Narad → IIS
  Narad → Docker
  Narad → WireGuard
```

Every new technology required new Narad code. The platform became technology-aware instead of technology-agnostic.

### After (V4.5)

```
Narad knows capabilities only:
  Narad → Runtime Abstraction Layer (RAL)
              │
              ├── Runtime Plugins (implement unified contract)
              │   ├── Node Runtime → (PM2 | systemd | Docker)
              │   ├── .NET Runtime → (IIS | Kestrel | Windows Service)
              │   ├── Python Runtime → (Gunicorn | systemd | Docker)
              │   ├── Java Runtime → (Tomcat | systemd | Docker)
              │   ├── Go Runtime → (Binary | systemd | Docker)
              │   ├── PHP Runtime → (PHP-FPM | Apache | NGINX)
              │   └── Container Runtime → (Docker | Containerd | Podman | K8s)
              │
              ├── Database Plugins (implement unified contract)
              │   ├── PostgreSQL Plugin
              │   ├── MySQL / MariaDB Plugin
              │   ├── SQL Server Plugin
              │   ├── Redis Plugin
              │   ├── MongoDB Plugin
              │   └── Elasticsearch Plugin
              │
              └── Infrastructure Plugins (implement unified contract)
                  ├── Reverse Proxy Plugin → (IIS | Traefik | HAProxy | Apache | NGINX)
                  ├── Tunnel Plugin → (WireGuard | SSH | Cloudflare | FRP | Tailscale)
                  └── Monitor Plugin → (Prometheus | Grafana | Node Exporter)
```

---

## 2. THE UNIFIED MANAGEMENT CONTRACT

Every managed entity in Narad — regardless of technology — implements this exact interface:

```go
// ManagedEntity is the universal contract.
// Every application, database, service, and plugin implements this.
type ManagedEntity interface {
    // ─── Identity ──────────────────────────
    ID()           string
    Name()         string
    Type()         EntityType      // application | database | proxy | tunnel | service
    Runtime()      string          // dotnet | nodejs | python | java | go | rust | php | container
    Version()      string

    // ─── Lifecycle ────────────────────────
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    Restart(ctx context.Context) error
    Status(ctx context.Context) (EntityStatus, error)

    // ─── Deployment ───────────────────────
    Deploy(ctx context.Context, req DeployRequest) (*DeployResult, error)
    Rollback(ctx context.Context, version string) error
    DeploymentHistory(ctx context.Context) ([]Deployment, error)

    // ─── Health ───────────────────────────
    Health(ctx context.Context) (*HealthReport, error)
    HealthCheck(ctx context.Context) error

    // ─── Observability ────────────────────
    Metrics(ctx context.Context) (*MetricsSnapshot, error)
    Logs(ctx context.Context, opts LogOptions) (<-chan LogEntry, error)

    // ─── Configuration ────────────────────
    GetConfig(ctx context.Context) (*EntityConfig, error)
    UpdateConfig(ctx context.Context, cfg EntityConfig) error
    EnvVars(ctx context.Context) (map[string]string, error)

    // ─── Resources ────────────────────────
    Ports(ctx context.Context) ([]PortBinding, error)
    Resources(ctx context.Context) (*ResourceUsage, error)

    // ─── Dependencies ─────────────────────
    Dependencies(ctx context.Context) ([]Dependency, error)
    Dependents(ctx context.Context) ([]string, error)

    // ─── Backup & Recovery ────────────────
    Backup(ctx context.Context, opts BackupOptions) (*BackupResult, error)
    Restore(ctx context.Context, backupID string) error

    // ─── Security ─────────────────────────
    SSL(ctx context.Context) (*SSLBinding, error)
    BindSSL(ctx context.Context, cert Certificate) error

    // ─── Auto-repair ──────────────────────
    AutoRepairPolicy() AutoRepairPolicy
}
```

### Entity Types

```go
type EntityType string
const (
    TypeApplication EntityType = "application"  // Any app: Node.js, .NET, Python, etc.
    TypeDatabase    EntityType = "database"     // PostgreSQL, MySQL, Redis, etc.
    TypeProxy       EntityType = "proxy"        // IIS, Traefik, HAProxy, NGINX
    TypeTunnel      EntityType = "tunnel"       // WireGuard, SSH, Cloudflare, FRP
    TypeService     EntityType = "service"      // Windows Service, systemd unit
)

type EntityStatus struct {
    State      string    // running | stopped | deploying | failed | degraded
    Healthy    bool
    Uptime     time.Duration
    PID        int
    StartedAt  time.Time
}

type MetricsSnapshot struct {
    CPUPercent    float64
    MemoryMB      float64
    DiskMB        float64
    NetworkRxBps  float64
    NetworkTxBps  float64
    RequestRate   float64
    ErrorRate     float64
    LatencyP95Ms  float64
}

type ResourceUsage struct {
    CPUsAllocated    float64
    CPUsUsed         float64
    MemoryAllocatedMB float64
    MemoryUsedMB     float64
    DiskAllocatedGB  float64
    DiskUsedGB       float64
    Ports            []PortBinding
    FileDescriptors  int
}

type PortBinding struct {
    Port      int
    Protocol  string    // tcp | udp
    State     string    // listening | established | closed
    Process   string
}

type HealthReport struct {
    Status       string    // healthy | degraded | unhealthy
    Score        int       // 0-100
    Checks       []HealthCheck
    LastChecked  time.Time
}

type DeployRequest struct {
    Version     string
    ArtifactURL string
    Strategy    string    // direct | blue_green | canary | rolling
    Metadata    map[string]string
}

type AutoRepairPolicy struct {
    Enabled              bool
    MaxRestartsPerHour   int
    CooldownSeconds      int
    EscalationAfterFail  int
    Strategy             string    // restart | recreate | failover | notify_only
}
```

### This is the contract. Every plugin must satisfy it. Narad code never reaches past this interface.

---

## 3. PLUGIN ARCHITECTURE

### 3.1 Plugin Interface

```go
// Plugin is the interface every Runtime/Database/Infra plugin implements.
// A plugin wraps a technology and exposes it through the ManagedEntity contract.
type Plugin interface {
    // ─── Identity ──────────────────────────
    Name()         string
    Version()      string
    Category()     PluginCategory    // runtime | database | proxy | tunnel | monitor

    // ─── Capabilities ─────────────────────
    Capabilities() []Capability

    // ─── Detection ────────────────────────
    CanManage(path string) bool      // Can this plugin manage this project?
    DetectRuntime(path string) (*RuntimeInfo, error)

    // ─── Factory ──────────────────────────
    // Creates a ManagedEntity from a manifest
    Create(ctx context.Context, manifest EntityManifest) (ManagedEntity, error)

    // Creates a ManagedEntity wrapping an existing resource
    Adopt(ctx context.Context, resourceID string) (ManagedEntity, error)
}

type Capability string
const (
    CapDeploy      Capability = "deploy"
    CapStart       Capability = "start"
    CapStop        Capability = "stop"
    CapRestart     Capability = "restart"
    CapLogs        Capability = "logs"
    CapMetrics     Capability = "metrics"
    CapHealth      Capability = "health"
    CapBackup      Capability = "backup"
    CapRestore     Capability = "restore"
    CapConfig      Capability = "config"
    CapEnvVars     Capability = "env_vars"
    CapScale       Capability = "scale"
    CapSSL         Capability = "ssl"
    CapRollback    Capability = "rollback"
    CapAutoRepair  Capability = "auto_repair"
    CapMonitoring  Capability = "monitoring"
    CapVersioning  Capability = "versioning"
)

type PluginCategory string
const (
    CategoryRuntime    PluginCategory = "runtime"
    CategoryDatabase   PluginCategory = "database"
    CategoryProxy      PluginCategory = "proxy"
    CategoryTunnel     PluginCategory = "tunnel"
    CategoryMonitor    PluginCategory = "monitor"
    CategoryStorage    PluginCategory = "storage"
    CategoryMessaging  PluginCategory = "messaging"
)
```

### 3.2 Plugin Registry

```go
// PluginRegistry loads, validates, and routes to plugins.
// NCC interacts only with PluginRegistry, never with individual plugins.
type PluginRegistry struct {
    plugins map[string]Plugin
}

func (pr *PluginRegistry) Register(p Plugin) error
func (pr *PluginRegistry) ResolveRuntime(path string) (Plugin, *RuntimeInfo, error)
func (pr *PluginRegistry) ResolveDatabase(engine string) (Plugin, error)
func (pr *PluginRegistry) ResolveProxy(proxyType string) (Plugin, error)
func (pr *PluginRegistry) ListCapabilities() []Capability
func (pr *PluginRegistry) GetByCapability(cap Capability) []Plugin

// Standard plugins registered at startup:
func RegisterStandardPlugins(pr *PluginRegistry) {
    pr.Register(NewNodeRuntimePlugin())       // PM2 | systemd | Docker
    pr.Register(NewDotNetRuntimePlugin())     // IIS | Kestrel | Windows Service
    pr.Register(NewPythonRuntimePlugin())     // Gunicorn | systemd | Docker
    pr.Register(NewJavaRuntimePlugin())       // Tomcat | systemd | Docker
    pr.Register(NewGoRuntimePlugin())         // Binary | systemd
    pr.Register(NewRustRuntimePlugin())       // Binary | systemd
    pr.Register(NewPHPRuntimePlugin())        // PHP-FPM | Apache
    pr.Register(NewContainerRuntimePlugin())   // Docker | Containerd | Podman
    pr.Register(NewPostgreSQLPlugin())        // Database
    pr.Register(NewMySQLPlugin())             // Database
    pr.Register(NewSQLServerPlugin())         // Database
    pr.Register(NewRedisPlugin())             // Database
    pr.Register(NewMongoDBPlugin())           // Database
    pr.Register(NewIISProxyPlugin())          // Proxy
    pr.Register(NewTraefikProxyPlugin())      // Proxy
    pr.Register(NewHAProxyPlugin())           // Proxy
    pr.Register(NewApacheProxyPlugin())       // Proxy
    pr.Register(NewWireGuardTunnelPlugin())   // Tunnel
    pr.Register(NewSSHTunnelPlugin())         // Tunnel
    pr.Register(NewCloudflareTunnelPlugin())  // Tunnel
}
```

---

## 4. RUNTIME ABSTRACTION LAYER (RAL)

The RAL is the single entry point for all infrastructure operations in Narad.

```go
// RAL is THE interface between Narad NCC and all managed entities.
// No NCC code calls PM2, IIS, Docker, or any technology directly.
// Everything goes through RAL → Plugin → Technology.
type RuntimeAbstractionLayer struct {
    registry     *PluginRegistry
    nir          *nir.Registry
    scheduler    *Scheduler
    eventBus     *EventBus
}

// ─── Entity Management ────────────────────

func (ral *RAL) Deploy(ctx context.Context, manifest EntityManifest) (*ManagedEntity, error)
func (ral *RAL) Start(ctx context.Context, entityID string) error
func (ral *RAL) Stop(ctx context.Context, entityID string) error
func (ral *RAL) Restart(ctx context.Context, entityID string) error
func (ral *RAL) Status(ctx context.Context, entityID string) (*EntityStatus, error)
func (ral *RAL) Delete(ctx context.Context, entityID string) error

// ─── Discovery ────────────────────────────

func (ral *RAL) Detect(path string) (*RuntimeInfo, error)
func (ral *RAL) ScanServer(serverID string) ([]RuntimeInfo, error)

// ─── Unified Operations ───────────────────

func (ral *RAL) Backup(ctx context.Context, entityID string) (*BackupResult, error)
func (ral *RAL) Restore(ctx context.Context, entityID string, backupID string) error
func (ral *RAL) GetLogs(ctx context.Context, entityID string, opts LogOptions) (<-chan LogEntry, error)
func (ral *RAL) GetMetrics(ctx context.Context, entityID string) (*MetricsSnapshot, error)
func (ral *RAL) HealthCheck(ctx context.Context, entityID string) (*HealthReport, error)

// ─── SSL ──────────────────────────────────

func (ral *RAL) GetSSL(ctx context.Context, entityID string) (*SSLBinding, error)
func (ral *RAL) BindSSL(ctx context.Context, entityID string, cert Certificate) error

// ─── Config ───────────────────────────────

func (ral *RAL) GetConfig(ctx context.Context, entityID string) (*EntityConfig, error)
func (ral *RAL) UpdateConfig(ctx context.Context, entityID string, cfg EntityConfig) error
```

### Deploy Flow Through RAL

```
User clicks "Deploy" in Dashboard
    │
    ▼
NCC → RAL.Deploy(manifest)
    │
    ├── 1. RAL → PluginRegistry.ResolveRuntime(manifest.Runtime.Type)
    │       → Returns: NodeRuntimePlugin
    │
    ├── 2. RAL → Plugin.DetectRuntime(manifest.Source.Path)
    │       → Confirms: Node.js v22, Express framework Vite backend
    │
    ├── 3. RAL → Scheduler.Submit(DeployJob)
    │       → Validates resources, queues, dispatches to Agent
    │
    ├── 4. Agent → RAL.Create(manifest) via gRPC
    │       → Plugin creates ManagedEntity wrapping PM2 process
    │
    ├── 5. ManagedEntity.Deploy()
    │       → git pull → npm install → npm run build → pm2 start
    │
    ├── 6. ManagedEntity.HealthCheck()
    │       → GET /health → 200 OK
    │
    ├── 7. RAL → NIR.Register(entity)
    │       → Records in Infrastructure Registry
    │
    ├── 8. RAL → EventBus.Publish(EntityDeployed)
    │       → Monitoring, Notifications, Dashboard update
    │
    └── 9. Return ManagedEntity to caller
```

---

## 5. AUTO-DETECTION SYSTEM

```go
type Detector struct {
    registry *PluginRegistry
}

// Detect scans a project directory and returns the runtime info.
// It tries every registered plugin's CanManage() until one matches.
func (d *Detector) Detect(projectPath string) (*RuntimeInfo, error) {
    for _, plugin := range d.registry.Plugins() {
        if plugin.CanManage(projectPath) {
            return plugin.DetectRuntime(projectPath)
        }
    }
    return nil, ErrUnknownRuntime
}
```

### Detection Rules Per Runtime

```
PROJECT FILES            → RUNTIME      → FRAMEWORK
────────────────────────────────────────────────────
.csproj                  → .NET         → Check <TargetFramework>
.sln                     → .NET         → Parse solution
package.json             → Node.js      → Check dependencies
  ├── next.config.*      → Next.js
  ├── vite.config.*      → React Vite
  ├── angular.json       → Angular
  ├── vue.config.*       → Vue.js
  ├── express in deps    → Express
  └── nest in deps       → NestJS
requirements.txt         → Python       → Check for flask/django/fastapi
pyproject.toml           → Python       → Check [tool.poetry]
Pipfile                  → Python
pom.xml                  → Java         → Check <packaging>jar/war
build.gradle             → Java
go.mod                   → Go           → Single binary
Cargo.toml               → Rust         → Single binary
composer.json            → PHP          → Check for laravel/codeigniter
Dockerfile               → Container    → Check FROM + EXPOSE
docker-compose.yml       → Container    → Parse services
```

### RuntimeInfo Response

```go
type RuntimeInfo struct {
    Runtime       string            // dotnet | nodejs | python | java | go | rust | php | container
    Framework     string            // aspnetcore | express | flask | springboot | gin | actix | laravel
    Version       string            // net8.0 | 22.0.0 | 3.12 | 21.0.0 | 1.22
    Language      string            // csharp | javascript | python | java | go | rust | php
    Ports         []int             // Detected port bindings from config files
    Dependencies  []string          // Detected dependency names
    BuildCommand  string            // Extracted from config: dotnet publish, npm run build, etc.
    StartCommand  string            // Extracted from config
    EnvFiles      []string          // .env, .env.production, appsettings.json, etc.
    StaticOutput  string            // build/ | dist/ | target/ | public/
    HasDatabase   bool              // True if database driver detected in deps
    DatabaseType  string            // postgresql | mysql | sqlserver | redis | mongodb | sqlite
    DBConnectionString string      // Extracted connection string (masked)
    FrameworkConfig map[string]string // Framework-specific: IIS site name, PM2 ecosystem file, etc.
}
```

---

## 6. EXPANDED MANIFEST (`narad.yaml`)

```yaml
apiVersion: narad.io/v4
kind: Application

metadata:
  name: TalkOptions
  description: Multi-leg Options Strategy Builder
  team: derivatives
  owner: quant-team@algoiq.com
  labels:
    tier: frontend
    criticality: high

spec:
  # ─── Runtime (detected automatically or declared) ──
  runtime:
    type: dotnet              # dotnet | nodejs | python | java | go | rust | php | container
    framework: aspnetcore     # aspnetcore | express | flask | springboot | gin | actix | laravel
    version: net8.0
    language: csharp

  # ─── Source ────────────────────────────────────────
  source:
    repository: github.com/algoiq/talkoptions
    branch: main
    buildCommand: dotnet publish -c Release -o ./publish
    startCommand: dotnet TalkOptions.dll
    workingDirectory: ./src/TalkOptions.Web

  # ─── Hosting ───────────────────────────────────────
  hosting:
    type: iis                 # iis | pm2 | systemd | docker | kestrel | gunicorn | tomcat
    siteName: TalkOptions
    appPool: TalkOptionsPool
    bindings:
      - protocol: https
        port: 443
        hostname: talkoptions.algoiq.com

  # ─── Frontend (if SPA is embedded) ────────────────
  frontend:
    framework: react-vite     # react-vite | nextjs | angular | vue | svelte
    buildCommand: npm run build
    outputDir: ClientApp/dist
    staticServing: iis        # iis | nginx | cdn | cloudflare | vercel

  # ─── Database ─────────────────────────────────────
  database:
    engine: mariadb           # postgresql | mysql | mariadb | sqlserver | sqlite | redis | mongodb
    version: "11.4"
    name: TalkOptionsDB
    connectionString: "Server=localhost;Database=TalkOptionsDB;..."

  # ─── Networking ────────────────────────────────────
  networking:
    ports:
      - 443/tcp
      - 80/tcp
    domain: talkoptions.algoiq.com
    ssl:
      enabled: true
      provider: letsencrypt
      autoRenew: true
    ingress:
      proxy: iis
      middlewares:
        - name: cors
        - name: rate-limit
          config:
            requestsPerSecond: 100

  # ─── Resources ────────────────────────────────────
  resources:
    cpu:
      min: 2
      max: 8
    memory:
      min: 512MB
      max: 4GB
    disk:
      size: 20GB
      type: ssd

  # ─── Scaling ─────────────────────────────────────
  scaling:
    minInstances: 2
    maxInstances: 8
    targetCPU: 70
    targetMemory: 80
    scaleDownDelay: 5m

  # ─── Deployment ───────────────────────────────────
  deployment:
    strategy: blue_green
    healthCheck:
      path: /health
      port: 443
      interval: 5s
      timeout: 3s
      retries: 5
    rollbackOnFailure: true
    maxHistory: 5
    maintenanceWindow: "Sun 02:00-04:00 UTC"

  # ─── Dependencies ─────────────────────────────────
  dependencies:
    - name: TalkDelta
      type: service
      required: true
    - name: Redis-Cache
      type: redis
      required: true

  # ─── Monitoring ───────────────────────────────────
  monitoring:
    metricsPort: 9090
    alerts:
      - metric: cpu
        threshold: 90
        severity: critical
        channel: [email, slack, pagerduty]
      - metric: error_rate
        threshold: 5
        severity: warning
        channel: [slack]

  # ─── Backup ───────────────────────────────────────
  backup:
    enabled: true
    schedule: "0 2 * * *"
    retention: 7d
    type: full
    include:
      - database
      - config
      - logs

  # ─── Auto-Repair ─────────────────────────────────
  autoRepair:
    enabled: true
    maxRestartsPerHour: 3
    cooldownSeconds: 300
    escalationAfterFailures: 3
    strategy: restart

  # ─── Environment ──────────────────────────────────
  environment:
    ASPNETCORE_ENVIRONMENT: Production
    LOG_LEVEL: Information
    secrets:
      - TALKDELTA_API_KEY
      - REDIS_PASSWORD
      - CONNECTION_STRING
```

---

## 7. TECHNOLOGY COMPATIBILITY MATRIX (Enterprise Support)

### Languages & Frameworks

| Technology | Version | Runtime Plugin | Detection |
|---|---|---|---|
| ASP.NET Framework | 4.8 | .NET Runtime | `.csproj` + `packages.config` |
| ASP.NET Core | 6.0–9.0 | .NET Runtime | `.csproj` with `<TargetFramework>netX.0</TargetFramework>` |
| Node.js | 18–22 | Node Runtime | `package.json` |
| Express.js | 4.x | Node Runtime | `express` in `package.json` dependencies |
| Fastify | 4.x–5.x | Node Runtime | `fastify` in deps |
| NestJS | 10.x–11.x | Node Runtime | `@nestjs/core` in deps |
| React (CRA) | — | Node Runtime → Static Serve via IIS/NGINX | `react-scripts` in deps |
| React (Vite) | — | Node Runtime → Static Serve | `vite` + `react` in deps |
| Next.js | 14–15 | Node Runtime | `next` in deps |
| Angular | 17–19 | Node Runtime | `@angular/core` in deps |
| Vue.js | 3.x | Node Runtime | `vue` in deps |
| Python | 3.10–3.13 | Python Runtime | `requirements.txt` / `pyproject.toml` |
| Flask | 3.x | Python Runtime | `flask` in deps |
| Django | 4.x–5.x | Python Runtime | `django` in deps |
| FastAPI | 0.110+ | Python Runtime | `fastapi` in deps |
| Java | 17–21 | Java Runtime | `pom.xml` / `build.gradle` |
| Spring Boot | 3.x | Java Runtime | `spring-boot-starter` in deps |
| Go | 1.21–1.24 | Go Runtime | `go.mod` |
| Rust | 1.75+ | Rust Runtime | `Cargo.toml` |
| PHP | 8.2–8.4 | PHP Runtime | `composer.json` |
| Laravel | 11.x | PHP Runtime | `laravel/framework` in deps |

### Runtime Managers

| Manager | OS | Capabilities |
|---|---|---|
| PM2 | Linux, Windows | Start, Stop, Restart, Logs, Metrics, Scale, Deploy, Env Vars |
| IIS | Windows | Start, Stop, Restart, Logs, SSL, Domain Binding, App Pool Management |
| Windows Services | Windows | Start, Stop, Restart, Status, Logs |
| systemd | Linux | Start, Stop, Restart, Status, Logs, Enable/Disable |
| Docker | Linux, Windows | Start, Stop, Restart, Logs, Metrics, Build, Compose Up/Down |
| Kestrel | Linux, Windows | Direct process management for ASP.NET Core |
| Gunicorn | Linux | Worker management for Python WSGI |
| Tomcat | Linux, Windows | WAR deployment, context management |

### Databases

| Database | Version | Capabilities |
|---|---|---|
| PostgreSQL | 14–17 | Backup, Restore, Monitoring, Replication, Connection Pooling |
| MySQL | 8.0–8.4 | Backup, Restore, Monitoring, Replication |
| MariaDB | 10.11–11.x | Backup, Restore, Monitoring, Replication |
| SQL Server | 2019–2022 | Backup, Restore, Monitoring, Always-On |
| SQLite | 3.x | File-based, embedded |
| Redis | 6.2–7.x | Backup, Restore, Monitoring, Sentinel, Cluster |
| MongoDB | 7.x | Backup, Restore, Monitoring, Replica Set |
| Elasticsearch | 8.x | Backup, Restore, Monitoring, Cluster Health |

### Reverse Proxies & Web Servers

| Proxy | OS | Config | Capabilities |
|---|---|---|---|
| IIS | Windows | XML (applicationHost.config) | Sites, Bindings, SSL, App Pools, URL Rewrite |
| Traefik | Linux, Windows | YAML/TOML | Routes, Middleware, SSL (ACME), Health Checks |
| HAProxy | Linux | CFG | Frontends, Backends, SSL, Health Checks, ACLs |
| Apache | Linux, Windows | Conf | VirtualHosts, SSL, ProxyPass, Rewrite |
| NGINX | Linux, Windows | Conf | Server Blocks, SSL, ProxyPass, Upstream, Rate Limiting |

### Tunnels

| Tunnel | Protocol | Capabilities |
|---|---|---|
| WireGuard | UDP | Kernel-level, <100μs overhead, 5Gbps throughput, mesh support |
| SSH Tunnel | TCP | Reverse/forward, no extra software |
| Cloudflare Tunnel | QUIC | NAT traversal, no open ports, DDoS protection |
| FRP | TCP/UDP | NAT traversal, dashboard, encryption |
| Tailscale | WireGuard | Mesh networking, ACLs, MagicDNS |
| OpenVPN | TCP/UDP | Site-to-site, certificate-based auth |

### Operating Systems

| OS | Agent | Native Managers |
|---|---|---|
| Windows Server 2019/2022 | ✅ | IIS, Windows Services, Docker |
| Windows 10/11 | ✅ | IIS, Docker |
| Ubuntu 22.04/24.04 | ✅ | systemd, Docker, PM2 |
| Debian 12 | ✅ | systemd, Docker, PM2 |
| RHEL 9.x / Rocky 9.x | ✅ | systemd, Docker, PM2 |
| Oracle Linux 9.x | ✅ | systemd, Docker, PM2 |

---

## 8. FOLDER STRUCTURE — PLUGIN SYSTEM

```
ncc/
├── internal/
│   ├── ral/                           # Runtime Abstraction Layer
│   │   ├── ral.go                     # RAL entry point
│   │   ├── contract.go                # ManagedEntity + Plugin interfaces
│   │   ├── registry.go                # PluginRegistry
│   │   ├── detector.go                # Auto-detection system
│   │   ├── manifest.go                # narad.yaml parser + validator
│   │   └── orchestrator.go            # Deploy workflow through RAL
│   │
│   ├── plugins/                       # All plugins
│   │   ├── runtime/                   # Runtime plugins
│   │   │   ├── node_runtime.go
│   │   │   ├── dotnet_runtime.go
│   │   │   ├── python_runtime.go
│   │   │   ├── java_runtime.go
│   │   │   ├── go_runtime.go
│   │   │   ├── rust_runtime.go
│   │   │   ├── php_runtime.go
│   │   │   └── container_runtime.go
│   │   ├── database/                  # Database plugins
│   │   │   ├── postgresql.go
│   │   │   ├── mysql.go
│   │   │   ├── sqlserver.go
│   │   │   ├── redis.go
│   │   │   ├── mongodb.go
│   │   │   └── elasticsearch.go
│   │   ├── proxy/                     # Reverse proxy plugins
│   │   │   ├── iis_proxy.go
│   │   │   ├── traefik_proxy.go
│   │   │   ├── haproxy.go
│   │   │   ├── apache.go
│   │   │   └── nginx.go
│   │   └── tunnel/                    # Tunnel plugins
│   │       ├── wireguard.go
│   │       ├── ssh_tunnel.go
│   │       ├── cloudflare.go
│   │       ├── frp.go
│   │       └── tailscale.go
```

---

## 9. AGENT — PLUGIN EXECUTION

The agent doesn't know about PM2, IIS, or any technology.

```rust
// agent/narad-agent/src/ral/
pub trait RuntimePlugin: Send + Sync {
    fn name(&self) -> &str;
    fn capabilities(&self) -> Vec<Capability>;
    fn can_manage(&self, path: &str) -> bool;
    fn detect(&self, path: &str) -> Result<RuntimeInfo>;
    fn create(&self, manifest: &Manifest) -> Result<Box<dyn ManagedEntity>>;
    fn adopt(&self, resource_id: &str) -> Result<Box<dyn ManagedEntity>>;
}

// Agent just dispatches to the right plugin.
// It doesn't know what PM2 or IIS are.
pub struct AgentPluginDispatcher {
    plugins: HashMap<String, Box<dyn RuntimePlugin>>,
}

impl AgentPluginDispatcher {
    pub fn dispatch_deploy(&self, manifest: &Manifest) -> Result<DeployResult> {
        let plugin = self.resolve(&manifest.spec.runtime.r#type)?;
        let entity = plugin.create(manifest)?;
        entity.deploy()
    }

    pub fn dispatch_start(&self, entity_id: &str) -> Result<()> {
        let entity = self.resolve_entity(entity_id)?;
        entity.start()
    }
}
```

---

## 10. SUMMARY: THE ARCHITECTURAL PRINCIPLE

```
BEFORE (Technology-Aware):          AFTER (Capability-Driven):
─────────────────────────           ─────────────────────────
Narad → PM2                         Narad → RAL
Narad → IIS                              │
Narad → Docker                     ┌──────┼──────┐
Narad → WireGuard                  │      │      │
Narad → Redis                   Runtime  DB   Infra
Narad → PostgreSQL               Plugin  Plugin Plugin
                                    │      │      │
New tech = new Narad code        PM2    PgSQL   WG
                                 IIS    MySQL   SSH
                                Docker  Redis   FRP
                                K8s     Mongo   CF

Every entity is a ManagedEntity.
Every technology is behind a plugin.
Narad speaks capabilities, not technologies.
```

---

*Document Version: v4.5.0*
*Status: Core Architecture — This is the foundation everything else is built on*
*Principle: Technology-agnostic. Capability-driven. Plugin-extensible.*
