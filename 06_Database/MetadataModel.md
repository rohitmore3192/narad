# Narad Metadata Model & Versioning

## Document Information

| Field | Value |
|---|---|
| Document Type | Metadata & Versioning Model |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

This document defines the metadata model for all Narad entities and the versioning strategy for database schemas, API specifications, configurations, and documentation. Metadata provides the "information about information" that enables discoverability, compliance, and operational automation.

---

## 2. Entity Metadata Model

### 2.1 Standard Metadata Fields

Every entity in Narad carries a common set of metadata fields:

| Field | Type | Required | Description |
|---|---|---|---|
| `id` | UUID | Yes | Globally unique identifier |
| `name` | String | Yes | Human-readable name |
| `description` | Text | No | Detailed description |
| `tags` | JSONB array | No | Searchable key-value or label tags |
| `labels` | JSONB object | No | Arbitrary key-value metadata |
| `status` | Enum | Yes | Entity-specific status |
| `health_score` | Integer (0-100) | No | Aggregated health score |
| `owner` | String | No | Owner user/team/email |
| `environment` | String | Yes | Dev, Staging, UAT, Production |
| `version` | String | No | Semantic version of the entity |
| `created_by` | UUID | Yes | User or service that created this |
| `created_at` | Timestamp | Yes | Creation timestamp (UTC) |
| `updated_by` | UUID | No | Last modifier |
| `updated_at` | Timestamp | Yes | Last modification timestamp (UTC) |
| `deleted_at` | Timestamp | No | Soft delete timestamp |

### 2.2 Entity-Specific Metadata

#### Server Metadata

| Field | Type | Description |
|---|---|---|
| `hostname` | String | OS hostname |
| `fqdn` | String | Fully qualified domain name |
| `ip_addresses` | JSONB | `{public: [...], private: [...]}` |
| `os_type` | String | linux, windows, macos |
| `os_version` | String | OS version string |
| `kernel_version` | String | Kernel version |
| `architecture` | String | x86_64, aarch64 |
| `hardware` | JSONB | `{cpu: {cores, model}, ram: {total_gb}, disk: [{mount, total_gb}], network: [{interface, mac, speed}]}` |
| `agent_version` | String | Installed Narad Agent version |
| `agent_status` | Enum | online, offline, degraded, updating, unknown |
| `last_heartbeat` | Timestamp | Last agent heartbeat received |
| `uptime_seconds` | Integer | Server uptime in seconds |
| `ssh_enabled` | Boolean | Whether SSH access is configured |
| `ssh_port` | Integer | SSH port (default 22) |
| `location` | JSONB | `{provider, region, zone, rack, coordinates}` |

#### Software Metadata

| Field | Type | Description |
|---|---|---|
| `software_type` | Enum | exe, service, docker, kubernetes, library |
| `version` | String | Installed version |
| `vendor` | String | Software vendor/publisher |
| `install_path` | String | File system install path |
| `binary_path` | String | Executable path |
| `port_bindings` | JSONB | `[{port, protocol, interface}]` |
| `process_name` | String | OS process name |
| `service_name` | String | systemd/Windows service name |
| `dependencies` | JSONB array | `[software_id, ...]` |
| `health_check_url` | String | Health endpoint URL |
| `health_check_type` | Enum | http, tcp, process, script |
| `commands` | JSONB | `{start, stop, restart, status}` |
| `is_managed` | Boolean | Whether Narad manages lifecycle |

#### API Metadata

| Field | Type | Description |
|---|---|---|
| `api_type` | Enum | rest, grpc, graphql, soap, websocket |
| `base_url` | String | Base URL or endpoint |
| `spec_format` | Enum | openapi_3_0, openapi_3_1, protobuf, graphql_sdl |
| `spec_content` | JSONB/Text | Full specification content |
| `spec_version` | String | Specification version |
| `auth_required` | Boolean | Whether authentication is required |
| `auth_type` | Enum | none, bearer, api_key, oauth2, mTLS |
| `rate_limit_rps` | Integer | Rate limit in requests per second |
| `timeout_ms` | Integer | Request timeout in milliseconds |
| `retry_config` | JSONB | `{max_retries, backoff_strategy, retryable_statuses}` |
| `consumer_count` | Integer | Number of known consumers |
| `deprecated` | Boolean | Whether this API is deprecated |
| `sunset_date` | Date | Planned removal date |

#### Connection Metadata

| Field | Type | Description |
|---|---|---|
| `protocol` | Enum | tcp, udp, http, https, grpc, ws, wss, amqp, mqtt, fix, custom |
| `source_type` | Enum | server, software, service, api, external |
| `dest_type` | Enum | server, software, service, api, external |
| `port` | Integer | Destination port |
| `encryption` | Enum | none, tls, mtls, wireguard |
| `compression` | Enum | none, zstd, lz4, gzip |
| `priority` | Integer | 1 (lowest) to 10 (highest) |
| `bandwidth_limit_mbps` | Integer | Bandwidth cap (0 = unlimited) |
| `latency_avg_ms` | Float | Average round-trip time |
| `throughput_avg_mbps` | Float | Average throughput |
| `last_tested_at` | Timestamp | Last health test timestamp |
| `test_result` | Enum | success, degraded, failed, timeout |
| `is_template` | Boolean | Whether this is a reusable template |

---

## 3. Versioning Strategy

### 3.1 Database Schema Versioning

| Aspect | Strategy |
|---|---|
| **Version Format** | Integer sequential: `000001`, `000002`, ... |
| **Tool** | golang-migrate (primary) |
| **Migration Files** | `000001_initial_schema.up.sql` / `000001_initial_schema.down.sql` |
| **Version Tracking** | `schema_migrations` table with version and applied timestamp |
| **Locking** | Advisory lock prevents concurrent migrations |
| **Rollback** | Down migrations tested and reversible for last 5 versions |
| **CI/CD** | Migrations run automatically on deploy; rollback is manual |

#### Migration Table

```sql
CREATE TABLE schema_migrations (
    version     BIGINT PRIMARY KEY,
    applied_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    description TEXT,
    checksum    VARCHAR(64),
    duration_ms INTEGER
);
```

### 3.2 API Versioning

| Aspect | Strategy |
|---|---|
| **Version Format** | Semantic Versioning: `MAJOR.MINOR.PATCH` |
| **URL Strategy** | Path-based: `/api/v1/servers`, `/api/v2/servers` |
| **Deprecation** | Min 6 months notice before removal |
| **Sunset Header** | `Sunset: Sat, 31 Dec 2027 23:59:59 GMT` |
| **Deprecation Header** | `Deprecation: true` |
| **Breaking Changes** | Major version bump; old version supported for deprecation period |
| **Non-Breaking Changes** | Minor version bump; backward compatible |
| **Spec Versioning** | Each API spec stored with version history in `api_versions` table |

### 3.3 Configuration Versioning

| Aspect | Strategy |
|---|---|
| **Version Format** | Git commit SHA + timestamp |
| **Storage** | Version-controlled in Git repository |
| **Change Tracking** | Audit log records who changed what and when |
| **Rollback** | `git revert` to previous configuration commit |
| **Environment Drift** | Config diff tool compares environments |
| **Schema Validation** | Config schema validated on load; invalid config rejected |

### 3.4 Documentation Versioning

| Aspect | Strategy |
|---|---|
| **Version Format** | Semantic Versioning: `MAJOR.MINOR.PATCH` |
| **Storage** | Git-backed; each article has a revision history |
| **Diff** | Side-by-side diff view between versions |
| **Approval** | Draft → Review → Approved → Published workflow |
| **Snapshots** | Full KB snapshot per platform release |
| **Redirects** | Old article URLs redirect to latest published version |

### 3.5 Agent Versioning

| Aspect | Strategy |
|---|---|
| **Version Format** | Semantic Versioning: `MAJOR.MINOR.PATCH` |
| **Compatibility** | Agent reports version on registration; NCC validates compatibility |
| **Upgrade** | Agents can auto-update (opt-in) or manually upgrade |
| **Rollback** | NCC can command agent to downgrade to previous version |
| **Version Policy** | NCC supports N and N-1 agent versions concurrently |

---

## 4. Change Tracking & Audit

### 4.1 Change History Table

```sql
CREATE TABLE change_history (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_type     VARCHAR(50) NOT NULL,      -- server, software, api, connection, etc.
    entity_id       UUID NOT NULL,
    field_name      VARCHAR(100),
    old_value       JSONB,
    new_value       JSONB,
    change_type     VARCHAR(20) NOT NULL,      -- created, updated, deleted, restored
    changed_by      UUID NOT NULL,             -- user or service ID
    changed_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    source_ip       VARCHAR(45),
    correlation_id  UUID,
    notes           TEXT
);

CREATE INDEX idx_change_history_entity ON change_history(entity_type, entity_id);
CREATE INDEX idx_change_history_time ON change_history(changed_at DESC);
CREATE INDEX idx_change_history_user ON change_history(changed_by);
```

### 4.2 Diff Format

Changes between versions are represented as JSON patches (RFC 6902):

```json
{
  "entity_type": "server",
  "entity_id": "a1b2c3d4-...",
  "version_from": "2026-07-17T10:00:00Z",
  "version_to": "2026-07-18T14:30:00Z",
  "patches": [
    { "op": "replace", "path": "/status", "old": "degraded", "new": "healthy" },
    { "op": "replace", "path": "/health_score", "old": 65, "new": 92 }
  ]
}
```

---

## 5. Metadata Search & Discovery

### 5.1 Search Index

All entity metadata is indexed for search using PostgreSQL full-text search (tsvector/tsquery):

```sql
ALTER TABLE servers ADD COLUMN search_vector tsvector
    GENERATED ALWAYS AS (
        setweight(to_tsvector('english', coalesce(name, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(description, '')), 'B') ||
        setweight(to_tsvector('english', coalesce(tags::text, '')), 'C')
    ) STORED;

CREATE INDEX idx_servers_search ON servers USING GIN(search_vector);
```

### 5.2 GraphQL Metadata Query (Future)

```
query {
  servers(filter: { environment: "production", status: "online" }) {
    id, name, status, health_score
    software { name, version }
    connections { id, protocol, status }
    alerts(limit: 5) { severity, message }
  }
}
```

---

*Document Status: Review*
