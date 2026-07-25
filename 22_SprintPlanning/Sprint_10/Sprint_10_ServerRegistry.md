# Sprint 10: Server Registry

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 10 / 30 |
| **Phase** | Phase 2 — Core Build |
| **Sprint Name** | Server Registry |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **86 Hours** |
| **Start Date** | Week 19, Day 1 |
| **End Date** | Week 20, Day 10 |

## Objectives

1. Implement the Server Registry Service backend for server registration, lifecycle management, and metadata storage.
2. Implement the agent heartbeat protocol: periodic heartbeats with metrics payload, configurable intervals, and missed-heartbeat detection.
3. Build the real-time server health tracking system with status computation (healthy, degraded, unhealthy, unknown) and alerting triggers.
4. Implement server labeling and metadata management for flexible server grouping and filtering.
5. Build the Server Registry frontend: server list with status indicators, server detail view with metrics history, registration wizard.
6. Implement the server agent configuration push mechanism for remote agent management.
7. Design and implement the server metrics snapshot storage with time-series data and retention policies.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| Server Registry API specification (OpenAPI) | Sprint 05 | Must be complete |
| Server Registry database schema (servers, heartbeats, metrics, labels) | Sprint 04 | Must be complete |
| Design System components (Figma library) | Sprint 02 | Must be complete |
| Server Registry wireframes (Figma screens) | Sprint 02 | Must be complete |
| Org Service (for site-server assignment validation) | Sprint 09 | Should be complete (parallel) |
| Auth Service (JWT + API Key auth for agents) | Sprint 07 | Must be complete |
| RBAC system (servers:* permissions) | Sprint 08 | Must be complete |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP10-T01** | Scaffold Server Registry Service NestJS project — module structure, TypeORM/Prisma integration, entities (Server, ServerHeartbeat, ServerLabel, ServerMetricsSnapshot, AgentConfiguration). Set up heartbeat table partitioning (monthly by received_at). Migration execution | Development | 6h | Sr. Backend Engineer |
| **SP10-T02** | Implement Server Registration Flow — `POST /servers/register`: Agent sends registration request with server details (hostname, ip_address, os_type, os_version, agent_version, labels[], metadata JSONB). Service generates server UUID, creates server record with `status: pending`, returns server UUID + API key (JWT with `sub: server_id, role: agent, permissions: [servers:self]`). Registration validation: check hostname uniqueness within org, validate IP format. `PATCH /servers/{id}`: update server metadata | Development | 10h | Sr. Backend Engineer |
| **SP10-T03** | Implement Agent Heartbeat Protocol — `POST /servers/{id}/heartbeat`: Agent sends heartbeat with payload: `{ timestamp, cpu_percent, memory_percent, disk_percent, network_rx_bytes, network_tx_bytes, process_count, agent_uptime_seconds, custom_metrics: {} }`. Service: validate agent auth (API key JWT), insert heartbeat record, update server.last_heartbeat_at + server.status, insert metrics snapshot (batched: every 5th heartbeat), detect missed heartbeats (cron: every 60s check for servers with last_heartbeat > interval * 2) | Development | 12h | Sr. Backend Engineer |
| **SP10-T04** | Implement Server Health Status Computation — Status states: `healthy` (heartbeat received within interval), `degraded` (heartbeat delayed but within 2x interval, or metrics indicate high resource usage), `unhealthy` (no heartbeat for > 2x interval), `unknown` (newly registered, no heartbeats yet), `offline` (agent explicitly sent shutdown). Status transitions trigger events: `server.status.changed` published to RabbitMQ. Health scoring algorithm: weighted average of CPU (30%), memory (30%), disk (20%), heartbeat freshness (20%) | Development | 8h | Backend Engineer |
| **SP10-T05** | Implement Server Labeling & Metadata — `POST /servers/{id}/labels`: add labels (key-value pairs, e.g., `{env: production, team: backend, region: us-east-1}`). `DELETE /servers/{id}/labels/{key}`: remove label. `GET /servers?labels[env]=production&labels[team]=backend`: filter servers by labels. Labels stored in EAV (Entity-Attribute-Value) pattern in `server_labels` table with GIN index on key+value for fast filtering. Metadata: JSONB field on server for unstructured data | Development | 6h | Backend Engineer |
| **SP10-T06** | Implement Server List & Detail APIs — `GET /servers`: list servers with pagination, filtering (status, labels, site_id, environment_id, agent_version, os_type), sorting (hostname, status, last_heartbeat_at, cpu_percent). `GET /servers/{id}`: server detail including latest metrics, recent heartbeats (last 10), labels, assigned sites, agent config. `GET /servers/{id}/metrics`: metrics history with time range parameters (`from`, `to`, `interval` for downsampling). `DELETE /servers/{id}`: soft-delete server (agent can no longer heartbeat), hard delete after 30d grace period | Development | 8h | Backend Engineer |
| **SP10-T07** | Implement Agent Configuration Push — `GET /servers/{id}/config`: agent polls for configuration (pull model, interval: 5min). Returns: `{ heartbeat_interval_seconds: 30, metrics_collection_interval_seconds: 60, log_level: info, enabled_plugins: [], custom_config: {} }`. `PATCH /servers/{id}/config`: admin updates agent config. Config version tracking: increment version on update, agent sends current version with heartbeat, server signals if update available. Deferred: push-based config update via WebSocket (Sprint 12) | Development | 8h | Backend Engineer |
| **SP10-T08** | Build Server Registry Frontend — Pages: `/servers` (server list with status filters, search, label chips, metrics summary), `/servers/{id}` (server detail: overview card, metrics charts, heartbeat timeline, labels manager, site assignments, agent config editor). Components: `ServerList`, `ServerCard`, `ServerDetailOverview`, `ServerMetricsChart` (CPU, memory, disk line charts using Recharts), `HeartbeatTimeline`, `LabelManager`, `AgentConfigEditor`, `RegisterServerDialog` (wizard: Step 1 details, Step 2 labels, Step 3 confirm) | Development | 14h | Frontend Engineer |
| **SP10-T09** | Implement Server Metrics Charts — Time-series charts for CPU, memory, disk, network. Use Recharts with `AreaChart` for resource usage. Support zoom (time range selector: 1h, 6h, 24h, 7d, 30d). Downsampling: server-side aggregation for large time ranges (average per minute for 1h, per 5min for 24h, per hour for 30d). Real-time updates: poll or WebSocket for latest metrics. Threshold indicators: horizontal lines at warning (80%) and critical (95%) levels | Development | 8h | Frontend Engineer |
| **SP10-T10** | Integration Testing — Test server registration flow: register → get API key → heartbeat → verify status. Test heartbeat processing: multiple heartbeats → verify metric aggregation → verify status transitions. Test missed-heartbeat detection: stop sending → status becomes unhealthy. Test labeling: add labels → filter by labels → verify results. Test agent config: update config → agent polls → receives updated config. Test server deletion: soft delete → agent heartbeat rejected → hard delete after grace period. Test concurrent heartbeat processing (1000 concurrent agents) | Testing | 10h | QA Engineer |

> **Total: 86 Hours** across 10 tasks. Staffed by Sr. Backend Engineer, 2x Backend Engineer, 2x Frontend Engineer, QA Engineer.

---

## Deliverables

### Primary Deliverables

- **Server Registry Service Backend (NestJS)**
  - Server registration endpoint with API key generation for agents
  - Agent heartbeat ingestion endpoint with metrics payload processing
  - Health status computation engine with configurable thresholds
  - Heartbeat missed-detection cron job
  - Server listing with advanced filtering (status, labels, metadata, OS, agent version)
  - Metrics history API with time-range and downsampling
  - Label management (add, remove, filter)
  - Agent configuration management (poll-based)
  - Server soft-delete with grace period
  - Partitioned heartbeat table for performance
  - Real-time status change events via RabbitMQ

- **Server Registry Frontend (Next.js)**
  - `/servers` — Server list with: status indicators (colored dots), search by hostname, filter chips (status, OS, labels, environment), sort by name/status/last seen, bulk selection, pagination
  - `/servers/{id}` — Server detail with tabs:
    - **Overview**: hostname, IP, OS, agent version, status badge, last heartbeat, uptime, resource gauges (CPU, memory, disk)
    - **Metrics**: Time-series charts (CPU, memory, disk, network) with time range selector
    - **Activity**: Heartbeat timeline (last 100 events with status transitions)
    - **Labels**: Tag-style label chips with add/remove functionality
    - **Sites**: List of assigned sites with environment context
    - **Configuration**: Agent config editor with version indicator
  - `RegisterServerDialog` — 3-step wizard modal

- **Agent Heartbeat Protocol**
  - Defined payload schema (documented in OpenAPI)
  - Interval: default 30 seconds, configurable per server
  - Metrics batching: every 5th heartbeat stored as full metrics snapshot
  - Missed heartbeat threshold: 2x configured interval
  - Agent auth: API key JWT with `servers:self` scope

- **Health Status Computation Engine**
  - States: `pending` → `healthy` / `degraded` / `unhealthy` / `unknown` → `offline`
  - Health scoring: 0-100 based on weighted resource metrics
  - Transition events emitted to RabbitMQ
  - Status history logged for audit

- **Integration Tests**
  - Registration flow end-to-end
  - Heartbeat processing at scale (1000 concurrent agent simulation)
  - Missed-heartbeat detection
  - Status transition accuracy
  - Label filtering correctness
  - Agent config update/poll cycle

### Secondary / Supporting Artifacts

- Server Registry Service README with setup instructions
- Swagger UI auto-generated documentation
- Agent SDK reference implementation (TypeScript) — minimal agent that registers, heartbeats, and polls config
- Load test results (heartbeat ingestion throughput)
- Heartbeat data retention and downsampling policy document

---

## Exit Criteria (Checklist)

- [ ] Server registration works: agent sends registration → gets server UUID + API key → record created with `pending` status
- [ ] Agent heartbeat ingestion works: POST heartbeat → processed → `last_heartbeat_at` updated → status transitions to `healthy`
- [ ] Heartbeat processing throughput: minimum 500 heartbeats/second sustained
- [ ] Metrics snapshots are stored correctly (every 5th heartbeat) with all payload fields
- [ ] Health status computation is accurate: `healthy`, `degraded`, `unhealthy`, `unknown` correctly assigned
- [ ] Missed heartbeat detection works: no heartbeat for > 2x interval → status becomes `unhealthy`
- [ ] Status change events are emitted to RabbitMQ with correct payload
- [ ] Server list API supports all filter combinations: status, labels, site_id, env_id, OS, agent_version
- [ ] Server labels can be added, filtered, and removed correctly
- [ ] Agent configuration is returned on poll and updates are reflected on next poll
- [ ] Server soft-delete works: agent heartbeat rejected; hard delete scheduled after 30d
- [ ] Server Registry frontend pages render correctly and match Figma wireframes
- [ ] Metrics charts render with correct data and time range selection
- [ ] Registration wizard guides user through 3 steps successfully
- [ ] Integration tests pass with 80%+ endpoint coverage
- [ ] Concurrent heartbeat processing test passes (1000 agents)
- [ ] Design review: frontend matches design specifications
- [ ] Sprint retrospective completed; findings logged in KB

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Sr. Backend Engineer | TBD | 100% (80h) | Registration flow, heartbeat protocol, health computation, API key auth |
| Backend Engineer (1) | TBD | 100% (80h) | Scaffolding, server list/detail APIs, labeling, partitioning |
| Backend Engineer (2) | TBD | 75% (60h) | Agent config, metrics history, status events, stale server cleanup |
| Frontend Engineer (1) | TBD | 100% (80h) | Server list, server detail overview, registration wizard |
| Frontend Engineer (2) | TBD | 75% (60h) | Metrics charts, heartbeat timeline, label manager, agent config editor |
| QA Engineer | TBD | 60% (48h) | Integration tests, load tests, concurrent heartbeat simulation |
| DevOps Lead | TBD | 10% (8h) | Review heartbeat partitioning strategy, load test infrastructure |
| UX Lead | TBD | 10% (8h) | Design review of server registry frontend |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | Heartbeat ingestion cannot handle required throughput (1000+ agents at 30s intervals = 33+ heartbeats/sec sustained) | Medium | High | Use batch inserts for heartbeats; implement in-memory buffer before DB write; use partitioned table (monthly) for heartbeat data; load test early (Day 3) |
| R02 | Missed heartbeat detection cron job has race conditions with heartbeat processing | Low | Medium | Use database row-level locking (`SELECT ... FOR UPDATE SKIP LOCKED`) for heartbeat gap detection; process servers in batches |
| R03 | Metrics snapshot storage grows unbounded, causing disk space and query performance issues | Medium | High | Implement downsampling: keep raw metrics for 7 days, 5-minute aggregates for 30 days, 1-hour aggregates for 1 year, drop beyond 1 year. Automate via cron + materialized views |
| R04 | Server registration generates duplicate entries due to network retries from agent | Medium | Medium | Use idempotency key (agent-generated UUID) on registration; check existing server by hostname+org before creating; return existing server if duplicate |
| R05 | Agent configuration push model (polling) causes unnecessary load at scale | Low | Low | Accept polling for Sprint 10; document WebSocket push as Sprint 12 enhancement; optimize poll endpoint with ETag/If-None-Match caching |
| R06 | Frontend metrics charts cannot handle large datasets (30 days of per-minute data = 43,200 points) | Medium | Medium | Implement server-side downsampling; limit chart data points to 500; use canvas-based charting (Recharts/visx) for performance |

---

## Timeline (2-Week Breakdown)

### Week 1: Backend — Core Registry & Heartbeat

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Scaffolding | Sprint planning; NestJS scaffolding; entity definitions; heartbeat table partitioning setup; migration |
| Day 2 | Server Registration | Registration endpoint; API key generation; server entity; validation; idempotency handling |
| Day 3 | Heartbeat Protocol | Heartbeat endpoint; payload validation; metrics snapshot batching; `last_heartbeat_at` update; load testing |
| Day 4 | Health Status Computation | Status state machine; health scoring algorithm; missed-heartbeat detection cron; status transition events |
| Day 5 | Labels + List/Detail APIs | Labeling CRUD + filtering; server list with all filter combinations; server detail with metrics; agent config endpoints |

### Week 2: Frontend & Testing

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Frontend — Server List | Server list page with status filters, search, label chips, pagination; registration wizard |
| Day 7 | Frontend — Server Detail | Overview tab with resource gauges; activity timeline; labels manager; sites panel |
| Day 8 | Frontend — Metrics Charts | CPU, memory, disk charts with Recharts; time range selector; downsampling; threshold indicators |
| Day 9 | Integration Testing | Registration + heartbeat flow; status transitions; label filtering; metrics history; agent config cycle |
| Day 10 | Polish, Load Test & Retro | Concurrent heartbeat load test (1000 agents); bug fixes; code review; design review; sprint retrospective |

---

## Detailed Expansion: Agent Registration Flow

### Registration Sequence

```
┌──────────┐          ┌──────────────────┐          ┌──────────┐
│  Agent   │          │  Server Registry  │          │   Auth   │
│          │          │     Service       │          │  Service │
└────┬─────┘          └────────┬─────────┘          └────┬─────┘
     │                         │                         │
     │  1. POST /servers/register                        │
     │  { hostname, labels[], os_type, agent_version }   │
     │─────────────────────────>                         │
     │                         │                         │
     │                         │  2. Validate input      │
     │                         │  3. Check hostname      │
     │                         │     uniqueness (org)    │
     │                         │  4. Generate server UUID│
     │                         │  5. Create server record │
     │                         │     (status: pending)   │
     │                         │                         │
     │                         │  6. Generate API Key    │
     │                         │  (JWT with sub=server_id│
     │                         │   role=agent)           │
     │                         │─────────────────────────>
     │                         │                         │
     │  7. Response:                                     │
     │  { server_id, api_key,                            │
     │    config: { heartbeat_interval, ... } }          │
     │<─────────────────────────                         │
     │                         │                         │
     │  8. Store api_key securely                        │
     │  9. Begin heartbeat loop                          │
     │                         │                         │
     │  POST /servers/{id}/heartbeat (every 30s)         │
     │─────────────────────────>                         │
     │                         │                         │
     │                         │  10. Validate API Key   │
     │                         │  11. Process heartbeat  │
     │                         │  12. Update status      │
     │                         │      → healthy          │
     │<─────────────────────────                         │
     │  200 OK                                          │
     │                         │                         │
```

### Heartbeat Payload Schema

```typescript
interface HeartbeatPayload {
  timestamp: string;            // ISO 8601, agent's local time
  agent_uptime_seconds: number; // Seconds since agent started
  system: {
    cpu_percent: number;        // 0-100
    memory_percent: number;     // 0-100
    disk_percent: number;       // 0-100 (root volume)
    disk_total_bytes: number;
    disk_used_bytes: number;
    network_rx_bytes: number;   // Cumulative since boot
    network_tx_bytes: number;
    process_count: number;      // Total running processes
  };
  agent: {
    version: string;            // Agent version
    memory_bytes: number;       // Agent process memory
    cpu_percent: number;        // Agent process CPU
  };
  custom_metrics?: Record<string, number>; // User-defined metrics
  sequence_number: number;      // Monotonically increasing, for gap detection
}
```

### Health Status State Machine

```
                    ┌──────────┐
          ┌────────>│  healthy │<────────┐
          │         └─────┬────┘         │
          │               │              │
          │    heartbeat  │  heartbeat   │
          │    delayed    │  missed      │
          │    (1x-2x     │  (>2x        │
          │     interval) │   interval)  │
          │               │              │
   ┌──────┴───┐    ┌──────┴───┐    ┌─────┴──────┐
   │ degraded │    │unhealthy │    │  unknown   │
   └──────────┘    └──────────┘    └────────────┘
          │               │              │
          │  heartbeat    │  heartbeat   │  first heartbeat
          │  restored     │  restored    │  received
          │               │              │
          └───────────────┴──────────────┘
                   │
                   │  agent shutdown signal
                   ▼
             ┌──────────┐
             │  offline  │
             └──────────┘

Initial State (on registration): pending
First heartbeat received: pending → healthy
Heartbeat delayed > 1x interval: healthy → degraded
Heartbeat delayed > 2x interval: healthy/degraded → unhealthy
Heartbeat restored: degraded/unhealthy → healthy
Agent sends shutdown: any → offline
```

### Health Scoring Formula

```
Score = 100 - (
  (cpu_percent * 0.30) +
  (memory_percent * 0.30) +
  (disk_percent * 0.20) +
  (heartbeat_freshness_penalty * 0.20)
)

Where:
  heartbeat_freshness_penalty = min(100, (seconds_since_last_heartbeat / expected_interval) * 50)

Score Ranges:
  80-100 → healthy
  50-79  → degraded
  0-49   → unhealthy
```

---

## Notes

1. **API Key for Agents**: Server agents authenticate using a JWT-based API key issued during registration. The JWT has claims: `sub: server_id`, `role: agent`, `permissions: [servers:self, servers:heartbeat]`, `org_id: org_id`. This limits the agent to only accessing its own resources. API keys do not expire but can be rotated (POST /servers/{id}/rotate-key).
2. **Heartbeat Partitioning**: The `server_heartbeats` table is partitioned by RANGE on `received_at` (monthly). This enables efficient data cleanup: detach partitions older than 7 days and drop them. Metrics snapshots are stored in a separate `server_metrics_snapshots` table with longer retention.
3. **Downsampling Strategy**: Raw heartbeats (30s intervals) are kept for 7 days. After 7 days, data is aggregated to 5-minute averages and stored for 30 days. After 30 days, aggregated to 1-hour averages and stored for 1 year. Implemented via PostgreSQL materialized views refreshed by a cron job.
4. **Stale Server Cleanup**: A daily cron job identifies servers with no heartbeat for > 30 days and marks them as `archived`. After 90 days of no activity, the server record is hard-deleted. Admins can manually override this.
5. **Concurrent Heartbeat Processing**: Use PostgreSQL's `INSERT ... ON CONFLICT DO NOTHING` for idempotent heartbeat inserts. Buffer heartbeats in-memory (Node.js event loop) and batch-insert every 1 second to reduce DB write load. For extremely high throughput (>1000 heartbeats/sec), consider using a dedicated ingest service with Redis Streams or Kafka.
6. **WebSocket for Real-Time Agent Communication**: In Sprint 10, agent configuration uses a pull model (poll every 5 minutes). In Sprint 12, this will be enhanced with a WebSocket-based push model for immediate config updates and command execution.
7. **Agent Reference Implementation**: Provide a minimal TypeScript agent (in `tools/narad-agent/`) that demonstrates registration, heartbeat loop, config polling, and graceful shutdown. This serves as a reference for SDK users building agents in other languages.

---

*Document Version: 1.0 | Last Updated: Sprint 10 Planning | Author: Tech Lead*
