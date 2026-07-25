# Server Registry — Design Specification

## Document Information

| Field | Value |
|---|---|
| Document Type | Module Design |
| Version | v1.0.0 |
| Status | Review |
| Sprint | 10 |
| Owner | Sr. Backend Engineer |

---

## 1. Overview

The Server Registry is the central inventory of all physical and virtual servers managed by Narad. It provides CRUD operations, agent-based auto-registration, hardware inventory collection, health tracking, and bulk import/export.

## 2. Data Model

See `06_Database/DBDictionary.md` Section 1 for complete table specification:

- `servers` — server records (name, IP, OS, CPU, RAM, status, environment, tags)
- `server_hardware` — hardware inventory (CPU details, memory, disks, network interfaces)
- `server_tags` — key-value tags for categorization
- `server_labels` — arbitrary JSONB metadata

## 3. Server Lifecycle

```
[Provisioning] → [Online] → [Degraded] → [Offline] → [Decommissioned]
                     ↑            ↑           │
                     └────────────┴───────────┘
                        (auto-recovery)
```

| State | Trigger | Description |
|---|---|---|
| `provisioning` | Server registered, agent not yet connected | Initial state |
| `online` | Agent heartbeat received | Healthy, operational |
| `degraded` | Health score < 70 or partial failures | Partially operational |
| `offline` | Heartbeat timeout (> 10s) | Unreachable |
| `maintenance` | Manual maintenance mode | Planned downtime |
| `decommissioned` | Soft-deleted | Retired, historical |

## 4. Server Registration Flows

### 4.1 Agent-Based (Auto)

```
1. Agent installed on server
2. Agent connects to NCC with mTLS
3. NCC validates certificate
4. Agent reports hostname, OS, hardware
5. NCC creates/updates server record
6. Server status → "online"
```

### 4.2 Manual Registration

```
1. User fills server form (name, IP, environment)
2. Optional: hardware details
3. System generates agent install command
4. User installs agent on server
5. Agent auto-connects → server goes online
```

### 4.3 Bulk Import

```
1. User uploads CSV/JSON
2. System validates rows
3. Valid rows → created; invalid rows → error report
4. Progress notification via WebSocket
```

## 5. Agent Registration gRPC API

```protobuf
service AgentService {
  rpc RegisterAgent(RegisterAgentRequest) returns (RegisterAgentResponse);
  rpc HeartbeatStream(stream Heartbeat) returns (stream HeartbeatResponse);
}

message RegisterAgentRequest {
  string agent_id = 1;
  string hostname = 2;
  string os_type = 3;
  string os_version = 4;
  string agent_version = 5;
  HardwareInfo hardware = 6;
  repeated string ip_addresses = 7;
}

message RegisterAgentResponse {
  string session_token = 1;
  ConfigSnapshot initial_config = 2;
  RouteTable route_table = 3;
}
```

## 6. API Endpoints

See `07_APIs/APICatalog.md` Section 4 for complete REST API specification (10 endpoints).

---

*Document Status: Review*
