# Sprint 24 - Logging Platform

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 24 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | Logging Platform |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 156 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 24 delivers the Narad Logging Platform — a centralized, structured logging system that aggregates logs from all Narad components (NCC, agents, connectors, strategies) into a unified searchable repository. The platform implements structured JSON logging as the standard format, a multi-stage log collection pipeline with buffering and backpressure handling, full-text search with field-level filtering, a comprehensive audit trail for all system operations, configurable retention policies, and native integration with Grafana Loki for long-term log storage and querying.

The Logging Platform serves as the foundation for the AI Assistant (Sprint 27) and RCA Engine (Sprint 26), both of which require access to historical and real-time log data. It also provides the log viewer UI component within the Narad Web Console, enabling operators to search, filter, and analyze logs in real time.

---

## 2. Objectives

- Define and enforce a **structured JSON logging format** (the Narad Log Schema) with required fields: `timestamp`, `level`, `logger`, `message`, `component`, `component_id`, `trace_id`, `span_id`, and extensible `fields` map.
- Implement a **log client library** (`naradlog`) for Go, providing structured logging with automatic trace context propagation, log level control, and sampling.
- Build the **Log Collection Pipeline** — agent-side log buffer (ring buffer, 10MB), NCC-side log aggregator, Loki push pipeline.
- Implement **Log Search** with full-text search across log messages and structured field filtering (component, level, time range, trace_id, custom fields).
- Design and implement the **Audit Trail** — immutable log of all create, update, delete, and access operations across the Narad system with integrity verification.
- Implement **Log Retention Policies** — hot storage (7 days), warm storage (30 days), cold storage (1 year), with automated lifecycle management.
- Integrate **Grafana Loki** — configure Loki as the log storage backend, implement Loki-compatible push API from NCC, configure Loki ingestion pipeline.
- Build the **Log Viewer** UI within Narad Web Console — real-time log tail, search with filters, log detail expansion, log export.
- Implement **Log-based alerting** — detect error spikes, pattern anomalies, and log absence (dead agent detection).

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 23** | Monitoring Engine | Log ingestion rate, error rate, and pipeline metrics exposed via Prometheus |
| **Sprint 14** | Narad Web Console | Log Viewer UI integrated into the console |
| **Sprint 15** | Agent Communication Bus | Log streams flow from agents to NCC via the communication bus |
| **Infrastructure** | Grafana Loki | External dependency for log storage and querying |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Narad Log Schema v1.0** — JSON logging format specification with field definitions, required/optional fields, and validation rules.
- **`naradlog` Go Library** — Structured logging client with levels (TRACE, DEBUG, INFO, WARN, ERROR, FATAL), context propagation, sampling, and output adapters (stdout, file, HTTP, Loki push).
- **Log Collection Pipeline** — Agent-side ring buffer → gRPC streaming → NCC-side buffer → Loki batch push, with backpressure and retry.
- **Log Aggregator Service** — Runs on NCC, receives log streams from agents, enriches with NCC-level metadata, and fans out to Loki and audit trail storage.
- **Log Search Service** — REST API and WebSocket API with full-text search (Bleve/Elasticsearch-backed), field-level filtering, pagination, and time-based cursor navigation.
- **Audit Trail Service** — Immutable event log with hash-chaining for tamper evidence, stored in a separate PostgreSQL table with strict append-only access.
- **Log Retention Manager** — Automated log compaction, tiering (hot/warm/cold), and deletion based on configurable policies.
- **Loki Integration** — NCC-side Loki push client, label mapping, ingestion pipeline configuration, and Loki datasource configuration for Grafana.
- **Log Viewer UI** — Real-time log stream viewer with search bar, filter chips, log detail expand/collapse, log level color coding, and export (JSON, CSV).
- **Log-Based Alerting** — Pattern-based alert rules (error burst detection, log absence timeout, keyword match alerting).

### 4.2 Documentation Deliverables
- Narad Log Schema Specification
- Logging Configuration Guide
- Audit Trail Design Document
- Log Viewer User Guide
- Loki Integration Setup Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP24-01** | Design Narad Log Schema v1.0 — required fields, optional fields, field types, validation, versioning strategy | Architecture | 6 | — |
| **SP24-02** | Design Log Collection Pipeline architecture — buffer topology, flow control, backpressure, failure recovery | Architecture | 6 | — |
| **SP24-03** | Implement `naradlog` Go library — core types (LogLevel, LogEntry), logger interface, level filtering | Development | 8 | SP24-01 |
| **SP24-04** | Implement `naradlog` output adapters — stdout (colorized), file (rotating), HTTP (batching), Loki push (protobuf) | Development | 8 | SP24-03 |
| **SP24-05** | Implement `naradlog` trace context propagation — OpenTelemetry trace_id/span_id injection and extraction from context | Development | 6 | SP24-03 |
| **SP24-06** | Implement `naradlog` sampling — rate-based (log 1/N), level-based (ERROR always), burst-based (max N/sec) | Development | 6 | SP24-03 |
| **SP24-07** | Implement agent-side log buffer — ring buffer (10MB default, configurable), async flush to NCC, disk spillover when NCC unreachable | Development | 8 | SP24-02 |
| **SP24-08** | Implement NCC-side Log Aggregator — receive gRPC log streams from agents, enrich metadata, buffer, batch push to Loki | Development | 10 | SP24-02 |
| **SP24-09** | Implement Log Aggregator — fan-out routing (Loki + audit trail + real-time WebSocket push), deduplication | Development | 8 | SP24-08 |
| **SP24-10** | Implement Log Search Service — full-text index (Bleve/Elasticsearch), field-level filters, time range queries, pagination | Development | 12 | SP24-08 |
| **SP24-11** | Implement Log Search API — REST endpoints (`GET /api/v1/logs/search`, `GET /api/v1/logs/{id}`, `GET /api/v1/logs/tail`), WebSocket stream | Development | 8 | SP24-10 |
| **SP24-12** | Implement Audit Trail schema — event_type, actor, target, action, timestamp, previous_hash, current_hash, metadata JSONB | Development | 8 | SP24-01 |
| **SP24-13** | Implement Audit Trail service — write API (append-only, gRPC), read API (query by actor, action, time range, target), hash chain verification | Development | 10 | SP24-12 |
| **SP24-14** | Implement Log Retention Manager — tiered storage (hot: 7d, warm: 30d, cold: 365d), automated compaction, deletion scheduler | Development | 8 | SP24-08 |
| **SP24-15** | Implement Loki integration — Loki push client (protobuf/JSON), label mapping, stream configuration, batch sizing and flush interval | Development | 10 | SP24-08 |
| **SP24-16** | Configure Loki ingestion pipeline — parsing, structured metadata extraction, retention, and S3/GCS cold storage backend | Development | 6 | SP24-15 |
| **SP24-17** | Build Log Viewer UI — real-time log stream with virtual scrolling (for 100K+ lines), auto-scroll toggle, pause/resume | Development | 10 | SP24-11 |
| **SP24-18** | Build Log Viewer UI — search bar with field filters, filter chips (level, component, time range, custom), saved search | Development | 8 | SP24-17 |
| **SP24-19** | Build Log Viewer UI — log detail panel (expand/collapse), JSON field tree view, trace context link (jump to related logs) | Development | 8 | SP24-17 |
| **SP24-20** | Build Log Viewer UI — log export (JSON lines, CSV, clipboard), time range selection, log statistics summary | Development | 6 | SP24-17 |
| **SP24-21** | Implement Log-Based Alerting — error burst detection (X errors in Y seconds), log absence detection (no logs from agent in Z minutes), keyword match | Development | 8 | SP24-11 |
| **SP24-22** | Write unit tests for `naradlog` library — all adapters, sampling, trace propagation | Testing | 8 | SP24-03 through SP24-06 |
| **SP24-23** | Write integration tests — end-to-end log flow (agent → NCC → Loki → search), audit trail integrity | Testing | 10 | SP24-07 through SP24-09, SP24-13, SP24-15 |
| **SP24-24** | Write performance tests — log ingestion throughput (target: 100K logs/sec/NCC), search latency (target: <2s for 1M logs), audit trail write latency | Testing | 8 | SP24-08, SP24-10, SP24-13 |
| **SP24-25** | Write Narad Log Schema Specification | Documentation | 4 | SP24-01 |
| **SP24-26** | Write Logging Configuration and Integration Guides | Documentation | 6 | SP24-03 through SP24-06, SP24-15, SP24-16 |
| **SP24-27** | Write Audit Trail Design Document | Documentation | 4 | SP24-12, SP24-13 |
| **SP24-28** | Write Log Viewer User Guide | Documentation | 4 | SP24-17 through SP24-20 |

---

## 6. Structured Logging Format (Narad Log Schema v1.0)

### 6.1 JSON Schema
```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "title": "NaradLogEntry",
  "type": "object",
  "required": ["timestamp", "level", "message", "component"],
  "properties": {
    "timestamp": {
      "type": "string",
      "format": "date-time",
      "description": "RFC3339Nano timestamp of log event"
    },
    "level": {
      "type": "string",
      "enum": ["TRACE", "DEBUG", "INFO", "WARN", "ERROR", "FATAL"],
      "description": "Log severity level"
    },
    "logger": {
      "type": "string",
      "description": "Name of the logger (e.g., package name, module name)"
    },
    "message": {
      "type": "string",
      "maxLength": 65536,
      "description": "Human-readable log message"
    },
    "component": {
      "type": "string",
      "enum": ["ncc", "agent", "connector", "strategy", "web-console", "database", "security", "scheduler"],
      "description": "Narad component that emitted the log"
    },
    "component_id": {
      "type": "string",
      "description": "Unique ID of the component instance"
    },
    "trace_id": {
      "type": "string",
      "pattern": "^[a-f0-9]{32}$",
      "description": "OpenTelemetry trace ID (hex)"
    },
    "span_id": {
      "type": "string",
      "pattern": "^[a-f0-9]{16}$",
      "description": "OpenTelemetry span ID (hex)"
    },
    "error": {
      "type": "object",
      "properties": {
        "type": { "type": "string" },
        "message": { "type": "string" },
        "stack_trace": { "type": "string" }
      }
    },
    "fields": {
      "type": "object",
      "additionalProperties": true,
      "description": "Extensible key-value metadata"
    }
  }
}
```

### 6.2 Example Log Entry
```json
{
  "timestamp": "2026-07-18T10:30:00.123456789Z",
  "level": "ERROR",
  "logger": "narad.connector.zerodha",
  "message": "Failed to place order: insufficient margin",
  "component": "connector",
  "component_id": "cn-kite-zerodha-01",
  "trace_id": "a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6",
  "span_id": "0102030405060708",
  "error": {
    "type": "InsufficientMarginError",
    "message": "Available margin 5000, required 10000",
    "stack_trace": "goroutine 42 [running]:\nnarad/connector/zerodha.(*Client).PlaceOrder\n\t/app/connector/zerodha/client.go:156"
  },
  "fields": {
    "order_type": "MIS",
    "symbol": "NIFTY2430018500CE",
    "quantity": 50,
    "price": 200.0,
    "available_margin": 5000.0,
    "required_margin": 10000.0
  }
}
```

---

## 7. Log Collection Pipeline

### 7.1 Pipeline Architecture
```
┌──────────────────────────────────────────────────────────┐
│ Agent                                                      │
│  ┌──────────┐   ┌──────────┐   ┌──────────────────────┐  │
│  │ App Code │ → │ naradlog │ → │ Ring Buffer (10MB)   │  │
│  │          │   │ Library  │   │ → Disk spillover     │  │
│  └──────────┘   └──────────┘   └──────────┬───────────┘  │
│                                           │ gRPC stream  │
└───────────────────────────────────────────┼──────────────┘
                                            │
                                            ▼
┌───────────────────────────────────────────────────────────┐
│ NCC                                                        │
│  ┌──────────────────────────────────────────────────┐     │
│  │              Log Aggregator                       │     │
│  │  ┌─────────┐  ┌─────────┐  ┌──────────────────┐ │     │
│  │  │ gRPC    │→ │ Enrich  │→ │ Fan-Out Router    │ │     │
│  │  │ Receiver│  │ (NCC    │  │                   │ │     │
│  │  │         │  │context) │  │                   │ │     │
│  │  └─────────┘  └─────────┘  └───────┬────┬──────┘ │     │
│  │                                    │    │        │     │
│  └────────────────────────────────────┼────┼────────┘     │
│                                       │    │              │
│                    ┌──────────────────┘    └──────────┐   │
│                    ▼                                  ▼   │
│  ┌──────────────────────┐    ┌──────────────────────────┐│
│  │   Log Search Index   │    │    Loki Push Client      ││
│  │   (Bleve/Elastic)    │    │    (protobuf batching)   ││
│  └──────────────────────┘    └───────────┬──────────────┘│
│                                          │               │
│  ┌──────────────────────┐               │               │
│  │  Audit Trail Store   │               │               │
│  │  (PostgreSQL, append)│               │               │
│  └──────────────────────┘               │               │
│                                         │               │
│  ┌──────────────────────┐               │               │
│  │ WebSocket Broadcaster│               │               │
│  │ (→ Log Viewer UI)    │               │               │
│  └──────────────────────┘               │               │
└─────────────────────────────────────────┼───────────────┘
                                          │
                                          ▼
                              ┌─────────────────────┐
                              │    Grafana Loki      │
                              │  (Log Storage)       │
                              │  ┌───────────────┐  │
                              │  │  Ingester     │  │
                              │  │  Distributor  │  │
                              │  │  Querier      │  │
                              │  │  Compactor    │  │
                              │  └───────────────┘  │
                              └─────────────────────┘
```

### 7.2 Buffer Configuration
| Component | Buffer Type | Default Size | Spillover |
|---|---|---|---|
| Agent Ring Buffer | In-memory ring buffer | 10 MB (~50K log entries) | Disk buffer when NCC unreachable for >30s |
| NCC Aggregator Buffer | In-memory channel | 100K entries | Backpressure to agent (slow down gRPC stream) |
| Loki Push Buffer | In-memory batch | 1 MB or 1000 entries | Retry queue with exponential backoff |

### 7.3 Backpressure Flow Control
1. Agent ring buffer at 70% → increase flush frequency (1s → 500ms).
2. Agent ring buffer at 90% → apply log sampling (drop DEBUG/TRACE, sample INFO 1/10).
3. NCC aggregator channel at 80% → send backpressure signal to agents → agents slow down gRPC send rate.
4. Loki push buffer full → retry with backoff; if retries exhausted, write to disk spillover queue.

---

## 8. Log Search Implementation

### 8.1 Search API
```
GET /api/v1/logs/search?q={full_text}&level={level}&component={component}&component_id={id}&trace_id={trace_id}&start={rfc3339}&end={rfc3339}&page={n}&page_size={m}&sort={asc|desc}

Response:
{
  "total": 15432,
  "page": 1,
  "page_size": 50,
  "logs": [ { ... NaradLogEntry ... } ],
  "aggregations": {
    "level_counts": { "ERROR": 230, "WARN": 1500, "INFO": 12000 },
    "component_counts": { "agent": 8000, "ncc": 5000, "connector": 2000 }
  }
}
```

### 8.2 Full-Text Search Features
| Feature | Implementation |
|---|---|
| Keyword search | Bleve full-text index on `message` field with stemming and stop-word removal |
| Phrase search | `"exact phrase match"` via double quotes in query |
| Field search | `level:ERROR`, `component:agent`, `component_id:ag-*`, `fields.symbol:NIFTY*` |
| Boolean operators | `error AND timeout`, `(postgresql OR redis) AND error` |
| Time range | `start=2026-07-18T00:00:00Z&end=2026-07-18T23:59:59Z` |
| Regex support | `message:/connection.*(refused|timeout)/` (disabled by default for performance) |

### 8.3 Search Performance Targets
| Metric | Target |
|---|---|
| Indexing latency | < 100ms from log arrival to searchable |
| Search latency (1M logs) | < 2 seconds for simple query, < 5 seconds for complex regex |
| Concurrent searches | 50 simultaneous searches without degradation |
| Index size overhead | < 30% of raw log size |

---

## 9. Audit Trail Design

### 9.1 Audit Event Schema
```sql
CREATE TABLE audit_trail (
    id              BIGSERIAL PRIMARY KEY,
    event_id        UUID NOT NULL UNIQUE,
    event_type      VARCHAR(50) NOT NULL,         -- 'user.login', 'strategy.created', 'order.placed', 'config.updated'
    actor_type      VARCHAR(20) NOT NULL,         -- 'user', 'system', 'agent', 'connector', 'scheduler'
    actor_id        VARCHAR(100) NOT NULL,
    actor_name      VARCHAR(200),
    target_type     VARCHAR(50) NOT NULL,         -- 'strategy', 'order', 'user', 'configuration', 'connector'
    target_id       VARCHAR(100) NOT NULL,
    action          VARCHAR(50) NOT NULL,         -- 'create', 'read', 'update', 'delete', 'execute', 'login', 'logout'
    status          VARCHAR(20) NOT NULL,         -- 'success', 'failure', 'denied'
    metadata        JSONB,                        -- Arbitrary event metadata
    ip_address      INET,
    user_agent      VARCHAR(500),
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    previous_hash   BYTEA NOT NULL,               -- SHA-256 of previous audit event
    current_hash    BYTEA NOT NULL,                -- SHA-256 of this event (excluding hashes)
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_trail_timestamp ON audit_trail(timestamp DESC);
CREATE INDEX idx_audit_trail_actor ON audit_trail(actor_type, actor_id);
CREATE INDEX idx_audit_trail_target ON audit_trail(target_type, target_id);
CREATE INDEX idx_audit_trail_event_type ON audit_trail(event_type);
```

### 9.2 Hash Chain Integrity
Each audit event's `current_hash` is computed as:
```
SHA-256(event_id + event_type + actor_type + actor_id + target_type + target_id + action + status + metadata + ip_address + timestamp + previous_hash)
```

The `previous_hash` links to the prior event, forming an immutable chain. A utility verifies the entire chain on demand to detect any tampering.

### 9.3 Audited Operations
| Category | Events |
|---|---|
| **Authentication** | User login, login failure, logout, token refresh, MFA enrollment/verification, password change |
| **Strategy Management** | Strategy create/update/delete/enable/disable, parameter change, backtest start/stop |
| **Order Management** | Order placed/modified/cancelled, position squared off |
| **Configuration** | System config update, agent config update, connector config update, threshold change |
| **User Management** | User create/update/delete, role assignment, permission change |
| **Data Access** | Sensitive data read (orders, P&L, holdings), report export, audit log export |
| **System** | Agent register/deregister, NCC failover, certificate rotation, secret access |

---

## 10. Retention Policies

| Tier | Duration | Storage | Resolution | Purpose |
|---|---|---|---|---|
| **Hot** | 7 days | SSD (fast query) | Full (nanosecond) | Real-time search, alerting, troubleshooting |
| **Warm** | 30 days | HDD (economical) | Full (nanosecond) | Recent investigation, RCA, compliance queries |
| **Cold** | 1 year | Object store (S3/GCS/MinIO) | 1-minute aggregated | Compliance, audit, long-term analysis |
| **Archive** | 7 years | Glacier / Deep Archive | 1-hour aggregated | Regulatory compliance (optional) |

Loki is configured with:
```yaml
table_manager:
  retention_deletes_enabled: true
  retention_period: 168h          # 7 days hot

compactor:
  retention_enabled: true
  retention_period: 720h          # 30 days warm
  delete_request_store: s3

storage_config:
  aws:
    s3: s3://narad-logs-cold
    bucketnames: narad-logs-cold
  boltdb_shipper:
    active_index_directory: /loki/index
    cache_location: /loki/cache
```

---

## 11. Loki Integration

### 11.1 Loki Push Client Configuration
```yaml
loki:
  endpoint: "http://loki-gateway:3100"
  tenant_id: "narad-production"
  batch_size: 1048576          # 1MB
  batch_wait: 5s
  timeout: 30s
  min_backoff: 100ms
  max_backoff: 10s
  max_retries: 5
  labels:
    source: "narad"
    cluster: "production"
    component: ""              # Filled dynamically per log entry
```

### 11.2 Loki Label Mapping
| Narad Log Field | Loki Label |
|---|---|
| `component` | `component` |
| `component_id` | `component_id` |
| `level` | `level` |
| `logger` | `logger` |
| `trace_id` | `trace_id` (indexed) |

All other fields are stored as structured metadata (not indexed as labels) to avoid high cardinality.

### 11.3 Loki LogQL Query Examples
```
{component="agent", level="ERROR"} | json | line_format "{{.message}}"
{component="connector", component_id=~"cn-kite-.*"} |= "order failed"
{component="strategy"} | json | unwrap fields.execution_time_ms | quantile_over_time(0.95, 5m)
sum(count_over_time({level="ERROR"}[5m])) by (component)
```

---

## 12. Log Viewer UI

### 12.1 Component Overview
```
LogViewer
├── LogToolbar
│   ├── SearchBar (full-text + field filter syntax)
│   ├── TimeRangePicker (Last 5m, 15m, 1h, 6h, 24h, Custom)
│   ├── FilterChips (level, component, component_id) with remove
│   ├── AutoScrollToggle (on/off)
│   ├── PauseResumeButton
│   └── ExportButton (JSON, CSV)
├── LogStream
│   ├── VirtualScrollingList (renders only visible rows)
│   ├── LogRow (timestamp | level badge | component badge | message preview)
│   └── LoadingOverlay (search in progress)
└── LogDetailPanel (slide-in)
    ├── Full JSON tree viewer
    ├── Trace context actions (view trace, view related logs)
    ├── Copy to clipboard button
    └── Raw JSON toggle
```

### 12.2 Color Scheme
| Level | Color | Background |
|---|---|---|
| TRACE | Gray (#6B7280) | Transparent |
| DEBUG | Blue (#3B82F6) | Transparent |
| INFO | Green (#10B981) | Transparent |
| WARN | Orange (#F59E0B) | #FEF3C7 (light yellow) |
| ERROR | Red (#EF4444) | #FEE2E2 (light red) |
| FATAL | Dark Red (#DC2626) | #FECACA (medium red) |

---

## 13. Exit Criteria Checklist

- [x] Narad Log Schema v1.0 documented and enforced across all components
- [x] `naradlog` Go library functional with all 6 log levels
- [x] All output adapters operational (stdout, file, HTTP, Loki push)
- [x] Trace context propagation working end-to-end (HTTP → agent → NCC → Loki)
- [x] Log sampling functional (rate-based, level-based, burst-based)
- [x] Agent ring buffer operates correctly; disk spillover works when NCC unreachable
- [x] NCC Log Aggregator receives, enriches, and fans out log streams
- [x] Log Search returns results in <2 seconds for 1M logs
- [x] Full-text search supports keyword, phrase, field, boolean, and regex queries
- [x] Audit Trail stores events with hash-chain integrity
- [x] Audit chain verification tool detects tampered events
- [x] Log Retention Manager properly tiers logs (hot → warm → cold)
- [x] Loki push pipeline operational with correct label mapping
- [x] Loki LogQL queries return expected results
- [x] Log Viewer UI scrolls smoothly with 100K+ log entries
- [x] Log Viewer search and filters work correctly
- [x] Log export (JSON, CSV) produces valid output
- [x] Log-based alerting detects error bursts, log absence, keyword matches
- [x] Unit test coverage ≥ 85% for naradlog library
- [x] Integration tests pass end-to-end
- [x] Performance targets met (100K logs/sec ingestion, <2s search)
- [x] All 5 documentation guides completed and reviewed
- [x] No critical or high severity bugs

---

## 14. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Backend Developer (Lead)** | 1 | Log schema, naradlog library, log aggregator, Loki integration |
| **Backend Developer** | 1 | Log search service (Bleve), audit trail service, retention manager |
| **Frontend Developer** | 1 | Log Viewer UI, virtual scrolling, search/filter UI, export |
| **DevOps / SRE** | 0.5 | Loki deployment, ingestion pipeline, storage backend configuration |
| **QA Engineer** | 1 | Unit tests, integration tests, performance benchmarks |
| **Technical Writer** | 0.5 | Schema specification, configuration guides, user guide |

**Total Team Size:** 5 FTE

---

## 15. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R24-01** | Log volume exceeding storage capacity or ingestion pipeline throughput | Medium | High | Implement sampling and rate limiting. Monitor ingestion rate and storage usage with alerts at 70% and 85% capacity. Use Loki's efficient compression. |
| **R24-02** | Audit trail hash chain corruption during high-throughput events | Low | Critical | Use atomic database transactions for hash chain writes. Implement periodic integrity verification. Alert on chain breaks. |
| **R24-03** | Full-text search index growth degrading search performance | Medium | Medium | Implement index partitioning by day. Rotate and archive old indexes. Monitor index size and query latency. |
| **R24-04** | Agent disk fill from log spillover during extended NCC outage | Medium | Medium | Implement spillover size limits with oldest-log eviction. Monitor disk usage. Alert on spillover activation. |
| **R24-05** | Loki ingestion errors causing log loss | Medium | High | Implement retry with persistent queue. Monitor Loki push error rate. Alert on sustained failure. Buffer logs on NCC until Loki recovers. |
| **R24-06** | Sensitive data (PII, credentials) appearing in log messages | Medium | Critical | Implement log scrubbing rules at the `naradlog` library level. Redact fields matching patterns (credit cards, API keys, passwords). Document logging best practices. |

---

## 16. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP24-01: Log schema design; SP24-02: Pipeline architecture | Architecture |
| **Day 2** | SP24-03: naradlog core library; SP24-04 (start): output adapters | naradlog Library |
| **Day 3** | SP24-04 (complete): all adapters; SP24-05: trace propagation | naradlog Library |
| **Day 4** | SP24-06: log sampling; SP24-07: agent-side ring buffer | Buffer |
| **Day 5** | SP24-08: NCC Log Aggregator — gRPC receive, enrich, buffer | Aggregator |
| **Day 6** | SP24-09: Aggregator — fan-out routing, dedup; SP24-10 (start): Search service index | Aggregator, Search |
| **Day 7** | SP24-10 (complete): Search index; SP24-11: Search API | Search |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP24-12: Audit Trail schema; SP24-13: Audit Trail service | Audit Trail |
| **Day 9** | SP24-14: Retention Manager; SP24-15: Loki push client | Retention, Loki |
| **Day 10** | SP24-16: Loki ingestion pipeline config; SP24-17: Log Viewer — stream | Loki, Frontend |
| **Day 11** | SP24-18, SP24-19: Log Viewer — search, filter, detail panel | Frontend |
| **Day 12** | SP24-20: Log Viewer — export; SP24-21: Log-based alerting | Frontend, Alerts |
| **Day 13** | SP24-22, SP24-23, SP24-24: All testing — unit, integration, performance | Testing |
| **Day 14** | SP24-25, SP24-26, SP24-27, SP24-28: Documentation; Final bug fixes | Docs, Polish |

---

## 17. Notes

1. **Log levels should be used judiciously.** TRACE is for extremely detailed debugging (disabled in production). DEBUG is for development. INFO for normal operations. WARN for recoverable issues. ERROR for failures. FATAL for unrecoverable (causes shutdown).

2. **The log message field should be human-readable** and contain enough context to understand the event without looking at structured fields. Structured fields provide machine-parseable metadata.

3. **Audit trail events must not be deletable or updatable.** The database user for the audit trail service should have only INSERT and SELECT permissions on the audit_trail table.

4. **Log scrubbing is critical.** The naradlog library must scan all log fields for patterns matching credentials, PII, and secrets before writing. A redaction map replaces matches with `[REDACTED]`.

5. **Loki label cardinality is a known issue.** Only low-cardinality fields (component, level, component_id) become Loki labels. High-cardinality fields (trace_id, user_id) are stored as structured metadata.

6. **The Log Viewer should default to showing the last 1000 log entries** on initial load, with the ability to scroll back and load more via pagination.

7. **Log-based alerting** should integrate with the Alert Engine (Sprint 25) by generating alert events that the Alert Engine routes to notification channels.

8. **The ring buffer on the agent** is designed to handle temporary NCC disconnections. For permanent disconnection, logs are persisted to disk and sent when NCC reconnects.

9. **All timestamps must be in UTC** and formatted as RFC3339Nano to ensure consistent ordering across geographically distributed agents.

10. **The audit trail hash chain** ensures that if any historical audit event is modified, all subsequent events' hashes will not match. A periodic integrity check job (daily) verifies the entire chain.
