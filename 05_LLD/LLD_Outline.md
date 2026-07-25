# Narad - Low-Level Design (LLD) Outline

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Low-Level Design (LLD) |
| Version | 1.0.0 (Outline) |
| Status | Draft - Sections to be filled during design phase |
| Last Updated | 2026-07-17 |
| Reference | HLD v1.0.0, SRS v1.0.0, ERD v1.0.0 |

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Class and Struct Diagrams](#2-class-and-struct-diagrams)
3. [Sequence Diagrams](#3-sequence-diagrams)
4. [State Machines](#4-state-machines)
5. [Protocol Specifications](#5-protocol-specifications)
6. [Packet and Message Formats](#6-packet-and-message-formats)
7. [Data Structures](#7-data-structures)
8. [Algorithm Descriptions](#8-algorithm-descriptions)
9. [Database Schema Details](#9-database-schema-details)
10. [API Endpoint Details](#10-api-endpoint-details)
11. [WebSocket Communication Details](#11-websocket-communication-details)
12. [Error Handling](#12-error-handling)
13. [Configuration Specifications](#13-configuration-specifications)
14. [Security Implementation Details](#14-security-implementation-details)

---

## 1. Introduction

### 1.1 Purpose

> **[TO BE FILLED]** This document provides the low-level design for the Narad system, translating the HLD into implementable specifications. It covers class/struct designs, sequence diagrams, state machines, protocol specifications, data structures, algorithms, database schema, and API specifications.

### 1.2 Design Principles

| Principle | Description |
|---|---|
| **Interface Segregation** | Small, focused interfaces; no large monolithic interfaces |
| **Dependency Injection** | Dependencies passed via constructors; no global state |
| **Error Encapsulation** | Errors wrapped with context; never swallow errors silently |
| **Immutability** | Prefer value types and immutable structs where practical |
| **Concurrency Safety** | Use channels, mutexes, and context cancellation properly |
| **Testability** | Every component designed to be unit-testable in isolation |

### 1.3 Package Structure (Go)

> **[TO BE FILLED]**

```
narad/
├── cmd/
│   ├── narad-cc/           # Control Center entry point
│   │   └── main.go
│   └── narad-agent/        # Agent entry point
│       └── main.go
├── internal/
│   ├── cc/                 # Control Center application
│   │   ├── server/         # HTTP + WS server setup
│   │   ├── handler/        # HTTP handlers (REST)
│   │   ├── middleware/     # Auth, logging, rate limiting
│   │   ├── ws/             # WebSocket hub and client management
│   │   ├── domain/         # Domain/business logic
│   │   │   ├── server/
│   │   │   ├── agent/
│   │   │   ├── software/
│   │   │   ├── api/
│   │   │   ├── connection/
│   │   │   ├── tunnel/
│   │   │   ├── alert/
│   │   │   ├── rca/
│   │   │   ├── user/
│   │   │   ├── audit/
│   │   │   ├── metrics/
│   │   │   └── document/
│   │   ├── repository/     # Database access layer
│   │   ├── service/        # Application services
│   │   └── config/         # Configuration
│   ├── agent/              # Agent application
│   │   ├── connection/     # CC connection management
│   │   ├── collector/      # Metrics collection
│   │   ├── executor/       # Command execution
│   │   ├── tunnel/         # Tunnel management
│   │   ├── monitor/        # Software monitoring
│   │   └── config/         # Agent configuration
│   ├── common/             # Shared code
│   │   ├── types/          # Shared domain types
│   │   ├── crypto/         # Encryption utilities
│   │   ├── protocol/       # Message protocol definitions
│   │   └── logger/         # Structured logging
│   └── pkg/                # Public library code
├── web/                    # Frontend application
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   ├── services/
│   │   ├── stores/
│   │   └── types/
│   └── package.json
├── migrations/             # Database migrations
├── scripts/                # Build and deployment scripts
├── docker-compose.yml
├── Makefile
└── go.mod
```

---

## 2. Class and Struct Diagrams

### 2.1 Domain Model

> **[TO BE FILLED]** Comprehensive domain model showing all entities, their relationships, and behavior.

#### 2.1.1 Server Domain

> **[TO BE FILLED]**

```go
// Placeholder: Server domain struct
type Server struct {
    ID            int64     `json:"id" db:"id"`
    ServerID      string    `json:"server_id" db:"server_id"`
    Name          string    `json:"name" db:"name"`
    Environment   string    `json:"environment" db:"environment"`
    Location      *string   `json:"location" db:"location"`
    PublicIP      *string   `json:"public_ip" db:"public_ip"`
    PrivateIP     *string   `json:"private_ip" db:"private_ip"`
    OS            *string   `json:"os" db:"os"`
    CPUCores      *int      `json:"cpu_cores" db:"cpu_cores"`
    RAMGB         *int      `json:"ram_gb" db:"ram_gb"`
    StorageGB     *int      `json:"storage_gb" db:"storage_gb"`
    Owner         *string   `json:"owner" db:"owner"`
    Department    *string   `json:"department" db:"department"`
    NaradVersion  *string   `json:"narad_version" db:"narad_version"`
    Status        string    `json:"status" db:"status"`
    LastSeen      *time.Time `json:"last_seen" db:"last_seen"`
    CreatedAt     time.Time `json:"created_at" db:"created_at"`
    UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// ServerRepository defines the interface for server persistence
type ServerRepository interface {
    Create(ctx context.Context, server *Server) error
    GetByID(ctx context.Context, id int64) (*Server, error)
    GetByServerID(ctx context.Context, serverID string) (*Server, error)
    List(ctx context.Context, filter ServerFilter) ([]Server, int64, error)
    Update(ctx context.Context, server *Server) error
    Delete(ctx context.Context, id int64) error
    UpdateStatus(ctx context.Context, serverID string, status string, lastSeen time.Time) error
}

// ServerService defines the business logic interface
type ServerService interface {
    Register(ctx context.Context, req RegisterServerRequest) (*Server, error)
    GetServer(ctx context.Context, serverID string) (*Server, error)
    ListServers(ctx context.Context, filter ServerFilter) (*PaginatedResponse[Server], error)
    UpdateServer(ctx context.Context, serverID string, req UpdateServerRequest) (*Server, error)
    DecommissionServer(ctx context.Context, serverID string) error
    ProcessHeartbeat(ctx context.Context, serverID string, hb Heartbeat) error
}
```

#### 2.1.2 Agent Domain

> **[TO BE FILLED]**

#### 2.1.3 Software Domain

> **[TO BE FILLED]**

#### 2.1.4 API Domain

> **[TO BE FILLED]**

#### 2.1.5 Connection Domain

> **[TO BE FILLED]**

#### 2.1.6 Tunnel Domain

> **[TO BE FILLED]**

#### 2.1.7 Alert Domain

> **[TO BE FILLED]**

#### 2.1.8 RCA Report Domain

> **[TO BE FILLED]**

#### 2.1.9 User Domain

> **[TO BE FILLED]**

#### 2.1.10 Audit Log Domain

> **[TO BE FILLED]**

#### 2.1.11 Metrics Domain

> **[TO BE FILLED]**

#### 2.1.12 Document Domain

> **[TO BE FILLED]**

### 2.2 Service Layer Design

> **[TO BE FILLED]** Interface definitions and dependency injection structure.

### 2.3 Repository Layer Design

> **[TO BE FILLED]** Database-specific repository implementations.

### 2.4 WebSocket Layer Design

> **[TO BE FILLED]** Hub, Client, message routing architecture.

### 2.5 Agent Internal Component Design

> **[TO BE FILLED]** Collector, Executor, Tunnel manager class structures.

---

## 3. Sequence Diagrams

### 3.1 Agent Registration Sequence

> **[TO BE FILLED]** Full sequence diagram and description.

```
Agent          WS Hub        Auth Service    Agent Service    Server Service    DB
  │               │               │               │                │            │
  │──Connect─────▶│               │               │                │            │
  │──mTLS────────▶│               │               │                │            │
  │               │──VerifyCert──▶│               │                │            │
  │               │◀──OK─────────│               │                │            │
  │──Register────▶│               │               │                │            │
  │               │───────────────┼──Register────▶│                │            │
  │               │               │               │──FindOrCreate──▶│           │
  │               │               │               │◀──Server───────│           │
  │               │               │               │──CreateAgent──▶│           │
  │               │               │◀──Agent───────│◀───────────────│           │
  │               │◀──ACK────────│               │                │            │
  │◀──Registered─│               │               │                │            │
  │               │               │               │                │            │
  │──Heartbeat──▶│───────────────┼──────────────▶│──UpdateStatus──▶│           │
  │   (loop)     │               │               │◀──OK───────────│           │
```

### 3.2 Heartbeat Processing Sequence

> **[TO BE FILLED]**

### 3.3 Software Lifecycle Command Sequence

> **[TO BE FILLED]**

```
User       REST API    Software Service  WS Hub    Agent       Server
  │            │              │            │         │            │
  │─POST──────▶│              │            │         │            │
  │ /software/ │──────────────▶            │         │            │
  │ {id}/start │              │            │         │            │
  │            │              │──Validate──│         │            │
  │            │              │──SendCmd──▶│         │            │
  │            │              │            │──WS────▶│            │
  │            │              │            │         │──Execute──▶│
  │            │              │            │         │◀──Output──│
  │            │              │            │◀──WS────│            │
  │            │              │◀──Result──│         │            │
  │            │◀──200 OK────│            │         │            │
  │◀──Result──│              │            │         │            │
```

### 3.4 Tunnel Establishment Sequence

> **[TO BE FILLED]**

### 3.5 Alert Lifecycle Sequence

> **[TO BE FILLED]**

### 3.6 User Authentication Sequence

> **[TO BE FILLED]**

### 3.7 Metrics Ingestion Sequence

> **[TO BE FILLED]**

---

## 4. State Machines

### 4.1 Server State Machine

> **[TO BE FILLED]**

```
States: provisioning, online, offline, maintenance, error

Transitions:
  provisioning -> online     : Agent registers successfully
  online       -> offline    : Heartbeat timeout (2x heartbeat_interval)
  offline      -> online     : Heartbeat received
  online       -> maintenance: Admin sets maintenance mode
  maintenance  -> online     : Admin clears maintenance mode
  any          -> error      : Critical failure detected
  error        -> offline    : Error condition cleared
```

### 4.2 Agent State Machine

> **[TO BE FILLED]**

```
States: registering, online, offline, degraded, updating, unreachable
```

### 4.3 Tunnel State Machine

> **[TO BE FILLED]**

```
States: initializing, established, reconnecting, closed, error
```

### 4.4 Software State Machine

> **[TO BE FILLED]**

```
States: unknown, running, stopped, starting, stopping, error
```

### 4.5 Connection State Machine

> **[TO BE FILLED]**

```
States: disconnected, connecting, active, idle, error, reconnecting
```

### 4.6 Alert State Machine

> **[TO BE FILLED]**

```
States: triggered, acknowledged, resolved, suppressed
```

### 4.7 Document Workflow State Machine

> **[TO BE FILLED]**

```
States: draft, review, published, archived
```

---

## 5. Protocol Specifications

### 5.1 Agent-to-Control Center Protocol

> **[TO BE FILLED]**

#### 5.1.1 Transport Layer

| Aspect | Specification |
|---|---|
| Protocol | WebSocket Secure (WSS) |
| Encryption | TLS 1.3 with Mutual TLS (mTLS) |
| Port | 443 (configurable) |
| Authentication | X.509 client certificate |
| Keep-Alive | WebSocket ping/pong frames every 30 seconds |
| Compression | permessage-deflate (RFC 7692) |

#### 5.1.2 Message Framing

> **[TO BE FILLED]**

```
Each WebSocket message is a JSON-encoded frame with the structure:
{
  "type": "message_type",
  "id": "uuid-v4-message-id",
  "timestamp": "2026-07-17T14:30:00Z",
  "payload": { ... }
}
```

#### 5.1.3 Message Types

> **[TO BE FILLED]**

| Type | Direction | Description |
|---|---|---|
| `agent.hello` | Agent → CC | Initial connection greeting with agent metadata |
| `agent.heartbeat` | Agent → CC | Periodic health ping with metrics snapshot |
| `agent.register` | Agent → CC | First-time registration request |
| `cc.ack` | CC → Agent | Acknowledgment of a request |
| `cc.command` | CC → Agent | Execute a lifecycle command (start, stop, restart) |
| `agent.command_result` | Agent → CC | Result of a command execution |
| `cc.tunnel_request` | CC → Agent | Request to establish a tunnel to another agent |
| `agent.tunnel_status` | Agent → CC | Tunnel status update |
| `agent.metrics_push` | Agent → CC | Batch of collected metrics |
| `agent.software_report` | Agent → CC | Software inventory report |
| `agent.api_health_report` | Agent → CC | API health check results |
| `cc.error` | CC → Agent | Error response to a request |
| `agent.error` | Agent → CC | Error from agent |

### 5.2 Agent-to-Agent Tunnel Protocol

> **[TO BE FILLED]**

| Aspect | Specification |
|---|---|
| Negotiation | Via Control Center relay |
| Encryption | Configurable: TLS 1.3, WireGuard, AES-256-GCM |
| Compression | Configurable: gzip, zstd, lz4, none |
| Framing | Length-prefixed binary frames |
| Flow Control | Credit-based backpressure |
| Multiplexing | Multiple streams over single tunnel connection |

### 5.3 REST API Protocol

> **[TO BE FILLED]**

---

## 6. Packet and Message Formats

### 6.1 Heartbeat Message

> **[TO BE FILLED]**

```json
{
  "type": "agent.heartbeat",
  "id": "msg-uuid-here",
  "timestamp": "2026-07-17T14:30:00Z",
  "payload": {
    "agent_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "version": "2.1.0",
    "status": "online",
    "metrics_snapshot": {
      "cpu_usage": 45.2,
      "mem_usage": 62.1,
      "disk_usage": 55.0,
      "net_in_mbps": 12.5,
      "net_out_mbps": 3.2,
      "connections": 342,
      "process_count": 189,
      "load_avg": 2.1,
      "uptime_seconds": 1209600
    },
    "software_status": [
      {"name": "nginx", "status": "running", "version": "1.24.0"},
      {"name": "postgresql", "status": "running", "version": "15.3"}
    ],
    "active_tunnels": 3,
    "agent_uptime_seconds": 864000
  }
}
```

### 6.2 Command Message (CC → Agent)

> **[TO BE FILLED]**

### 6.3 Metrics Push Message

> **[TO BE FILLED]**

### 6.4 Alert Notification Message

> **[TO BE FILLED]**

### 6.5 Tunnel Control Messages

> **[TO BE FILLED]**

### 6.6 Binary Tunnel Frame Format

> **[TO BE FILLED]**

```
┌──────────────────────────────────────────────┐
│ Magic Number (4 bytes): 0x4E415241 ("NARA")  │
├──────────────────────────────────────────────┤
│ Version (1 byte): 0x01                       │
├──────────────────────────────────────────────┤
│ Flags (1 byte):                              │
│   Bit 0: Compressed                          │
│   Bit 1: Encrypted                           │
│   Bit 2: IsControl                           │
│   Bits 3-7: Reserved                         │
├──────────────────────────────────────────────┤
│ Stream ID (4 bytes): uint32 (big-endian)     │
├──────────────────────────────────────────────┤
│ Sequence Number (8 bytes): uint64 (big-endian)│
├──────────────────────────────────────────────┤
│ Payload Length (4 bytes): uint32 (big-endian)│
├──────────────────────────────────────────────┤
│ Payload (variable, up to 65535 bytes)        │
├──────────────────────────────────────────────┤
│ Checksum (4 bytes): CRC32 of payload         │
└──────────────────────────────────────────────┘
```

---

## 7. Data Structures

### 7.1 In-Memory Data Structures

> **[TO BE FILLED]**

#### 7.1.1 Agent Connection Registry (Control Center)

```go
type AgentConnectionRegistry struct {
    mu        sync.RWMutex
    agents    map[string]*AgentConnection  // agent_id -> connection
    byServer  map[int64]string             // server_id -> agent_id
}

type AgentConnection struct {
    AgentID       string
    ServerID      int64
    Conn          *websocket.Conn
    ConnectedAt   time.Time
    LastHeartbeat time.Time
    SendChan      chan []byte
    CloseChan     chan struct{}
    Status        string
}
```

#### 7.1.2 Metrics Buffer

```go
type MetricsBuffer struct {
    mu       sync.Mutex
    buffer   []MetricPoint
    maxSize  int
    flushCh  chan []MetricPoint
}

type MetricPoint struct {
    ServerID   int64
    MetricType string
    Value      float64
    Unit       string
    Timestamp  time.Time
}
```

#### 7.1.3 Alert Rule Engine

```go
type AlertRule struct {
    ID          string
    Name        string
    MetricType  string
    Condition   string  // ">", "<", ">=", "<=", "=="
    Threshold   float64
    Duration    time.Duration  // Sustained duration before alert
    Severity    string
    Channels    []string
    Enabled     bool
}
```

### 7.2 Serialization Formats

> **[TO BE FILLED]**

### 7.3 Cache Key Patterns

> **[TO BE FILLED]**

| Pattern | Example | TTL |
|---|---|---|
| `agent:status:{agent_id}` | `agent:status:b2c3d4e5-...` | Heartbeat interval |
| `server:{server_id}` | `server:a1b2c3d4-...` | 60s |
| `server:list:{filter_hash}` | `server:list:env=prod&page=1` | 30s |
| `dashboard:summary` | `dashboard:summary` | 10s |
| `user:session:{token_hash}` | `user:session:abc123` | Session TTL |

---

## 8. Algorithm Descriptions

### 8.1 Heartbeat Timeout Detection

> **[TO BE FILLED]**

```
Algorithm: DetectStaleAgents
Input: heartbeat_timeout_duration
Output: List of agent_ids marked as offline

1. Query database: SELECT agent_id, server_id, last_heartbeat
   FROM agents WHERE status = 'online'
2. For each agent:
   a. If now() - last_heartbeat > heartbeat_timeout_duration:
      - Update agent.status = 'offline'
      - Update server.status = 'offline'
      - Generate alert: AGENT_OFFLINE, severity=warning
      - Log audit entry
3. Return list of offline agent_ids
```

### 8.2 Alert Threshold Evaluation

> **[TO BE FILLED]**

```
Algorithm: EvaluateMetrics
Input: metric_point, alert_rules
Output: List of triggered alerts

1. For each rule in alert_rules where rule.metric_type == metric_point.type:
   a. Evaluate condition: metric_point.value {operator} rule.threshold
   b. If condition is TRUE:
      - Check if there is an active alert for this rule+server
      - If no active alert:
        - Create new alert with status 'triggered'
        - Send notification via configured channels
      - If active alert and sustained_duration >= rule.duration:
        - Escalate if needed
   c. If condition is FALSE and active alert exists:
      - Mark alert as resolved
      - Set resolved_at = now()
```

### 8.3 Tunnel NAT Traversal

> **[TO BE FILLED]**

```
Algorithm: EstablishTunnel
Input: source_agent_id, dest_agent_id, options
Output: Tunnel session or error

1. Validate both agents are online
2. Attempt direct connection (agents exchange IPs via CC)
   a. If direct connection succeeds: Use direct tunnel
   b. If direct connection fails:
      - Attempt UDP hole punching via STUN
      - If hole punch succeeds: Use P2P tunnel
3. If P2P fails: Establish relay tunnel via CC
4. Negotiate encryption and compression (prefer source agent's config)
5. Record tunnel in database with session_id
6. Start bytes_sent / bytes_received counters
7. Return tunnel session_id
```

### 8.4 Metrics Aggregation and Rollup

> **[TO BE FILLED]**

### 8.5 Password Hashing and Verification

> **[TO BE FILLED]**

```
Algorithm: HashPassword
Input: plaintext_password
Output: bcrypt_hash

1. Generate random salt (automatically handled by bcrypt)
2. Apply bcrypt with cost factor 12
3. Return hash string (includes algorithm version, cost, salt, digest)
```

### 8.6 JWT Token Generation

> **[TO BE FILLED]**

### 8.7 Rate Limiter (Token Bucket)

> **[TO BE FILLED]**

---

## 9. Database Schema Details

### 9.1 Full DDL

> **[TO BE FILLED]** Complete SQL DDL for all tables (referencing ERDiagram.md and DBDictionary.md).

*Reference*: See `06_Database/ERDiagram.md` for the complete entity relationship diagram and `06_Database/DBDictionary.md` for the full data dictionary with column-level details.

### 9.2 Query Patterns and Optimization

> **[TO BE FILLED]**

#### 9.2.1 Most Frequent Queries

| Query | Frequency | Optimization |
|---|---|---|
| Get server by server_id | Very High | UNIQUE index on `server_id` |
| List servers with filters | High | Composite index on `environment, status` |
| Get agent by agent_id | Very High | UNIQUE index on `agent_id` |
| Update agent heartbeat | Very High | PK lookup, in-place update |
| Insert metric point | Very High (bulk) | Batch insert; time-based partitioning |
| Get metrics by server+type+time range | High | Composite index `server_id, metric_type, recorded_at` |
| List unresolved alerts | High | Composite index `severity, acknowledged, resolved_at` |
| Search audit logs | Medium | Index on `created_at`; full-text search for details |

#### 9.2.2 Slow Query Mitigations

> **[TO BE FILLED]**

### 9.3 Partitioning Strategy

> **[TO BE FILLED]**

### 9.4 Migration Dependencies

> **[TO BE FILLED]**

| Migration Order | Table | Depends On |
|---|---|---|
| 1 | `users` | None |
| 2 | `servers` | None |
| 3 | `software` | `servers` |
| 4 | `apis` | `software` |
| 5 | `connections` | None (polymorphic) |
| 6 | `agents` | `servers` |
| 7 | `tunnels` | `agents` |
| 8 | `alerts` | `servers` |
| 9 | `rca_reports` | None |
| 10 | `audit_logs` | `users` |
| 11 | `monitoring_metrics` | `servers` |
| 12 | `documents` | None |

---

## 10. API Endpoint Details

### 10.1 REST API Endpoints

> **[TO BE FILLED]** Complete REST API specification with request/response schemas for every endpoint.

#### 10.1.1 Server Endpoints

| Method | Path | Description | Auth |
|---|---|---|---|
| `GET` | `/api/v1/servers` | List servers (paginated, filterable) | All |
| `POST` | `/api/v1/servers` | Register a new server (manual) | admin, operator |
| `GET` | `/api/v1/servers/{server_id}` | Get server by UUID | All |
| `PUT` | `/api/v1/servers/{server_id}` | Update server metadata | admin, operator |
| `DELETE` | `/api/v1/servers/{server_id}` | Decommission server | admin |
| `GET` | `/api/v1/servers/{server_id}/software` | List software on server | All |
| `GET` | `/api/v1/servers/{server_id}/metrics` | Get metrics for server | All |
| `GET` | `/api/v1/servers/{server_id}/alerts` | Get alerts for server | All |
| `GET` | `/api/v1/servers/{server_id}/connections` | Get connections for server | All |
| `GET` | `/api/v1/servers/{server_id}/agent` | Get agent info for server | All |

**Example: GET /api/v1/servers**

> **[TO BE FILLED]** Full request/response specification.

```
Request Query Parameters:
  page         integer  (default: 1)
  page_size    integer  (default: 20, max: 100)
  environment  string   (optional filter)
  status       string   (optional filter)
  search       string   (optional, search name and owner)
  sort_by      string   (default: "name", options: name, status, last_seen, created_at)
  sort_order   string   (default: "asc", options: asc, desc)

Response 200:
{
  "data": [
    {
      "id": 42,
      "server_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "prod-web-us-east-01",
      "environment": "prod",
      "location": "aws:us-east-1a",
      "public_ip": "203.0.113.42",
      "private_ip": "10.0.1.42",
      "os": "Ubuntu 22.04.3 LTS",
      "cpu_cores": 16,
      "ram_gb": 64,
      "storage_gb": 500,
      "owner": "platform-team",
      "department": "Platform Engineering",
      "narad_version": "2.1.0",
      "status": "online",
      "last_seen": "2026-07-17T14:30:00Z",
      "created_at": "2026-06-01T09:00:00Z",
      "updated_at": "2026-07-17T14:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 142,
    "total_pages": 8
  }
}
```

#### 10.1.2 Software Endpoints

> **[TO BE FILLED]**

#### 10.1.3 API Endpoints (API Catalog)

> **[TO BE FILLED]**

#### 10.1.4 Connection Endpoints

> **[TO BE FILLED]**

#### 10.1.5 Tunnel Endpoints

> **[TO BE FILLED]**

#### 10.1.6 Agent Endpoints

> **[TO BE FILLED]**

#### 10.1.7 Metrics Endpoints

> **[TO BE FILLED]**

#### 10.1.8 Alert Endpoints

> **[TO BE FILLED]**

#### 10.1.9 RCA Report Endpoints

> **[TO BE FILLED]**

#### 10.1.10 User Management Endpoints

> **[TO BE FILLED]**

#### 10.1.11 Auth Endpoints

> **[TO BE FILLED]**

| Method | Path | Description | Auth |
|---|---|---|---|
| `POST` | `/api/v1/auth/login` | User login | None |
| `POST` | `/api/v1/auth/logout` | User logout | All |
| `POST` | `/api/v1/auth/refresh` | Refresh access token | All |
| `GET` | `/api/v1/auth/me` | Get current user info | All |

#### 10.1.12 Audit Log Endpoints

> **[TO BE FILLED]**

#### 10.1.13 Document Endpoints

> **[TO BE FILLED]**

#### 10.1.14 Dashboard Endpoints

> **[TO BE FILLED]**

### 10.2 Common Response Patterns

> **[TO BE FILLED]**

### 10.3 Pagination Standard

> **[TO BE FILLED]**

### 10.4 Filtering Standard

> **[TO BE FILLED]**

### 10.5 Error Response Format

> **[TO BE FILLED]**

```json
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "Server with server_id 'invalid-id' not found",
    "details": {
      "server_id": "invalid-id"
    },
    "request_id": "req-uuid-here"
  }
}
```

| Error Code | HTTP Status | Description |
|---|---|---|
| `VALIDATION_ERROR` | 400 | Request payload validation failed |
| `AUTHENTICATION_REQUIRED` | 401 | Missing or invalid authentication |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `RESOURCE_NOT_FOUND` | 404 | Requested resource does not exist |
| `CONFLICT` | 409 | Resource already exists or state conflict |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Unexpected server error |

---

## 11. WebSocket Communication Details

### 11.1 WebSocket Hub Architecture

> **[TO BE FILLED]**

### 11.2 Connection Lifecycle

> **[TO BE FILLED]**

### 11.3 Message Routing

> **[TO BE FILLED]**

### 11.4 Reconnection Strategy

> **[TO BE FILLED]**

```
Agent reconnection backoff:
  Attempt 1: 1 second
  Attempt 2: 2 seconds
  Attempt 3: 5 seconds
  Attempt 4: 10 seconds
  Attempt 5: 30 seconds
  Attempt 6+: 60 seconds (capped)
  Max jitter: ±25% of current backoff
```

### 11.5 Subscription Model (UI Real-Time Updates)

> **[TO BE FILLED]**

---

## 12. Error Handling

### 12.1 Error Types

> **[TO BE FILLED]**

### 12.2 Error Propagation

> **[TO BE FILLED]**

### 12.3 Retry Policies

> **[TO BE FILLED]**

| Operation | Max Retries | Backoff Strategy |
|---|---|---|
| Agent → CC connection | Infinite | Exponential backoff with jitter (capped at 60s) |
| HTTP API calls (internal) | 3 | Linear: 100ms, 500ms, 1000ms |
| Database operations (transient) | 3 | Exponential: 10ms, 100ms, 1000ms |
| Notification delivery | 5 | Exponential with 30s cap |
| Tunnel reconnection | Infinite | Exponential with 5s cap |

### 12.4 Circuit Breaker Pattern

> **[TO BE FILLED]**

---

## 13. Configuration Specifications

### 13.1 Control Center Configuration

> **[TO BE FILLED]** Complete list of all configuration parameters with defaults, descriptions, and validation rules.

### 13.2 Agent Configuration

> **[TO BE FILLED]**

### 13.3 Environment Variables

> **[TO BE FILLED]** All environment variables (12-factor app style).

---

## 14. Security Implementation Details

### 14.1 mTLS Setup

> **[TO BE FILLED]**

### 14.2 JWT Implementation

> **[TO BE FILLED]**

### 14.3 RBAC Enforcement Points

> **[TO BE FILLED]**

### 14.4 Audit Logging Implementation

> **[TO BE FILLED]**

### 14.5 Input Sanitization

> **[TO BE FILLED]**

### 14.6 CORS Configuration

> **[TO BE FILLED]**

### 14.7 Security Headers

> **[TO BE FILLED]**

---

## Notes

- Sections marked with **>[TO BE FILLED]** are to be expanded during the detailed design phase after HLD approval.
- All Go code examples are illustrative; final implementation should follow team coding standards.
- API specifications should be finalized before implementation begins.
- This LLD should be used as the direct reference during sprint planning and implementation.
- Update this document as design decisions change during development.
