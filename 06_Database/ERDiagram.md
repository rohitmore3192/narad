# Narad - Entity Relationship Diagram (ERD)

## Overview

This document describes the complete Entity Relationship Diagram for the Narad system. All entities, their attributes, relationships, foreign keys, and indexes are specified below. The diagram covers the Control Center database schema that stores configuration, monitoring, and operational data for managing distributed Narad agents and their associated resources.

---

## Mermaid ER Diagram

```mermaid
erDiagram
    servers ||--o{ software : "hosts"
    servers ||--o{ agents : "runs"
    servers ||--o{ monitoring_metrics : "generates"
    servers ||--o{ alerts : "triggers"
    servers {
        bigint id PK "Auto-increment"
        varchar server_id UK "UUID unique identifier"
        varchar name "Human-readable name"
        varchar environment "dev|staging|prod"
        varchar location "Data center / region"
        varchar public_ip "Public IPv4/IPv6"
        varchar private_ip "Private network IP"
        varchar os "Operating system"
        int cpu_cores "Number of CPU cores"
        int ram_gb "RAM in GB"
        int storage_gb "Total storage in GB"
        varchar owner "Owner username/email"
        varchar department "Business unit"
        varchar narad_version "Agent version installed"
        varchar status "online|offline|maintenance|error"
        timestamp last_seen "Last heartbeat timestamp"
        timestamp created_at "Record creation time"
        timestamp updated_at "Last update time"
    }

    software ||--o{ apis : "exposes"
    software }o--|| servers : "belongs_to"
    software {
        bigint id PK "Auto-increment"
        varchar name "Software name"
        varchar version "Installed version"
        text description "Description"
        varchar owner "Owner username"
        int api_port "HTTP API port"
        int ws_port "WebSocket port"
        varchar database_name "Associated DB name"
        text dependencies "JSON array of dependencies"
        varchar install_path "Installation path"
        varchar start_cmd "Start command"
        varchar stop_cmd "Stop command"
        varchar restart_cmd "Restart command"
        varchar health_url "Health check URL"
        varchar docs_url "Documentation URL"
        varchar logs_path "Log directory path"
        varchar status "running|stopped|error"
        bigint server_id FK "References servers.id"
        timestamp created_at
        timestamp updated_at
    }

    apis }o--|| software : "belongs_to"
    apis {
        bigint id PK "Auto-increment"
        varchar name "API endpoint name"
        varchar base_url "Base URL path"
        varchar http_method "GET|POST|PUT|DELETE|PATCH"
        varchar auth_type "none|bearer|api_key|oauth2|basic"
        text headers "JSON headers config"
        int timeout_ms "Request timeout milliseconds"
        text retry_policy "JSON retry policy"
        varchar version "API version"
        text openapi_spec "OpenAPI spec as JSON"
        float avg_response_time "Average ms"
        float availability "Percentage 0-100"
        float error_rate "Error rate percentage"
        bigint software_id FK "References software.id"
        timestamp created_at
        timestamp updated_at
    }

    connections {
        bigint id PK "Auto-increment"
        varchar source_type "server|agent|service|external"
        bigint source_id "Polymorphic source ID"
        varchar dest_type "server|agent|service|external"
        bigint dest_id "Polymorphic dest ID"
        varchar protocol "tcp|udp|http|https|ws|wss|grpc"
        int port "Port number"
        text auth_config "JSON auth configuration"
        bool compression "Compression enabled"
        bool encryption "Encryption enabled"
        int retry_max "Max retry attempts"
        int timeout_ms "Connection timeout ms"
        int priority "1-10, 1=highest"
        int heartbeat_interval "Seconds"
        bigint bandwidth_limit "Bytes per second, 0=unlimited"
        varchar status "active|idle|error|disconnected"
        timestamp created_at
        timestamp updated_at
    }

    tunnels {
        bigint id PK "Auto-increment"
        varchar source_agent_id FK "Source agent UUID"
        varchar dest_agent_id FK "Destination agent UUID"
        varchar session_id UK "Tunnel session UUID"
        varchar status "established|reconnecting|closed|error"
        timestamp established_at
        timestamp last_activity
        varchar encryption_type "none|tls|wireguard|aes256"
        varchar compression_type "none|gzip|zstd|lz4"
        bigint bytes_sent "Total bytes transmitted"
        bigint bytes_received "Total bytes received"
        timestamp created_at
    }

    agents ||--o{ tunnels : "initiates"
    agents }o--|| servers : "installed_on"
    agents {
        bigint id PK "Auto-increment"
        varchar agent_id UK "UUID unique agent ID"
        bigint server_id FK "References servers.id"
        varchar version "Agent version"
        varchar status "online|offline|degraded|updating"
        timestamp last_heartbeat
        text public_key "Agent public key PEM"
        timestamp certificate_expiry "TLS cert expiry"
        timestamp registered_at "First registration"
        timestamp created_at
        timestamp updated_at
    }

    alerts }o--|| servers : "triggered_by"
    alerts {
        bigint id PK "Auto-increment"
        varchar alert_type "CPU|Memory|Disk|Network|Service|Security|Custom"
        varchar severity "info|warning|critical|emergency"
        varchar source "Metric source name"
        text message "Alert description"
        bool acknowledged "Whether alert was acked"
        timestamp resolved_at "Resolution timestamp"
        bigint server_id FK "References servers.id"
        timestamp created_at
    }

    rca_reports {
        bigint id PK "Auto-increment"
        varchar incident_id "Related incident/alert ID"
        text summary "Executive summary"
        text timeline "JSON timeline of events"
        text affected_systems "JSON affected components"
        text root_cause "Root cause analysis"
        text recommended_action "Immediate action"
        text preventive_action "Long-term prevention"
        int resolution_time_minutes "Time to resolve"
        timestamp created_at
    }

    users ||--o{ audit_logs : "generates"
    users {
        bigint id PK "Auto-increment"
        varchar username UK "Unique username"
        varchar email UK "Email address"
        varchar role "admin|operator|viewer|auditor"
        varchar status "active|disabled|locked"
        timestamp last_login
        timestamp created_at
        timestamp updated_at
    }

    audit_logs }o--|| users : "performed_by"
    audit_logs {
        bigint id PK "Auto-increment"
        bigint user_id FK "References users.id, nullable for system"
        varchar action "create|read|update|delete|login|logout"
        varchar resource_type "server|software|api|connection|tunnel|agent|alert|user|document"
        bigint resource_id "ID of affected resource"
        text details "JSON action details"
        varchar ip_address "Requestor IP"
        timestamp created_at
    }

    monitoring_metrics }o--|| servers : "measured_on"
    monitoring_metrics {
        bigint id PK "Auto-increment"
        bigint server_id FK "References servers.id"
        varchar metric_type "cpu_usage|mem_usage|disk_usage|net_in|net_out|connections|process_count|load_avg"
        float value "Metric value"
        varchar unit "percent|MB|GB|bytes|count|Mbps"
        timestamp recorded_at "Measurement timestamp"
    }

    documents {
        bigint id PK "Auto-increment"
        varchar title "Document title"
        varchar category "architecture|runbook|policy|guide|report|other"
        text content "Document body in Markdown"
        varchar version "Semantic version"
        varchar author "Author username"
        varchar status "draft|review|published|archived"
        timestamp created_at
        timestamp updated_at
    }
```

---

## Entity Details

### 1. servers

Stores metadata for every physical or virtual machine managed by Narad. This is the central entity that ties together software, agents, monitoring metrics, and alerts.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `server_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | UUID v4 external identifier |
| `name` | `VARCHAR(255)` | NOT NULL | Human-readable server name (e.g., `prod-web-01`) |
| `environment` | `VARCHAR(50)` | NOT NULL, CHECK(`environment` IN ('dev','staging','prod','qa','dr')) | Deployment environment |
| `location` | `VARCHAR(255)` | NULLABLE | Physical/data center location (e.g., `us-east-1a`) |
| `public_ip` | `VARCHAR(45)` | NULLABLE | Public IPv4 or IPv6 address |
| `private_ip` | `VARCHAR(45)` | NULLABLE | Private network IP address |
| `os` | `VARCHAR(255)` | NULLABLE | OS name and version (e.g., `Ubuntu 22.04 LTS`) |
| `cpu_cores` | `INT` | NULLABLE, CHECK(`cpu_cores` >= 0) | Number of CPU cores |
| `ram_gb` | `INT` | NULLABLE, CHECK(`ram_gb` >= 0) | Total RAM in gigabytes |
| `storage_gb` | `INT` | NULLABLE, CHECK(`storage_gb` >= 0) | Total storage capacity in gigabytes |
| `owner` | `VARCHAR(255)` | NULLABLE | Owner username or email |
| `department` | `VARCHAR(255)` | NULLABLE | Organizational unit (e.g., `Platform Engineering`) |
| `narad_version` | `VARCHAR(50)` | NULLABLE | Installed Narad agent version (e.g., `2.1.0`) |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'offline', CHECK(`status` IN ('online','offline','maintenance','error','provisioning')) | Current server status |
| `last_seen` | `TIMESTAMP` | NULLABLE | Last successful heartbeat from agent |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_servers_server_id` | `server_id` | UNIQUE | Fast lookup by external UUID |
| `idx_servers_status` | `status` | BTREE | Filter servers by status |
| `idx_servers_environment` | `environment` | BTREE | Filter servers by environment |
| `idx_servers_owner` | `owner` | BTREE | Filter servers by owner |
| `idx_servers_department` | `department` | BTREE | Filter servers by department |
| `idx_servers_narad_version` | `narad_version` | BTREE | Identify outdated agent versions |
| `idx_servers_last_seen` | `last_seen` | BTREE | Find stale/unresponsive servers |
| `idx_servers_env_status` | `environment, status` | COMPOSITE | Dashboard aggregations |

---

### 2. software

Tracks software applications installed on each managed server. Represents any service, daemon, or application that Narad monitors and manages.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `name` | `VARCHAR(255)` | NOT NULL | Software application name (e.g., `nginx`) |
| `version` | `VARCHAR(50)` | NOT NULL | Installed version (e.g., `1.24.0`) |
| `description` | `TEXT` | NULLABLE | Description of the software |
| `owner` | `VARCHAR(255)` | NULLABLE | Responsible person/team |
| `api_port` | `INT` | NULLABLE, CHECK(`api_port` BETWEEN 1 AND 65535) | HTTP/API listener port |
| `ws_port` | `INT` | NULLABLE, CHECK(`ws_port` BETWEEN 1 AND 65535) | WebSocket listener port |
| `database_name` | `VARCHAR(255)` | NULLABLE | Associated database if applicable |
| `dependencies` | `TEXT` | NULLABLE | JSON array of dependency packages |
| `install_path` | `VARCHAR(500)` | NULLABLE | Installation directory path |
| `start_cmd` | `VARCHAR(500)` | NULLABLE | Command to start the software |
| `stop_cmd` | `VARCHAR(500)` | NULLABLE | Command to stop the software |
| `restart_cmd` | `VARCHAR(500)` | NULLABLE | Command to restart the software |
| `health_url` | `VARCHAR(500)` | NULLABLE | Health check endpoint URL |
| `docs_url` | `VARCHAR(500)` | NULLABLE | Documentation URL |
| `logs_path` | `VARCHAR(500)` | NULLABLE | Path to log files |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'unknown', CHECK(`status` IN ('running','stopped','starting','error','unknown')) | Current software status |
| `server_id` | `BIGINT` | FK -> servers.id, NOT NULL, ON DELETE CASCADE | Owning server |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_software_server_id` | `server_id` | BTREE | Find all software on a server |
| `idx_software_name` | `name` | BTREE | Search software by name |
| `idx_software_status` | `status` | BTREE | Filter software by status |
| `idx_software_server_name` | `server_id, name` | UNIQUE | Prevent duplicate software per server |

---

### 3. apis

Tracks API endpoints exposed by software services. Used for API cataloging, health monitoring, and performance analytics.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `name` | `VARCHAR(255)` | NOT NULL | API endpoint name (e.g., `Get User Profile`) |
| `base_url` | `VARCHAR(500)` | NOT NULL | Base URL path (e.g., `/api/v1/users`) |
| `http_method` | `VARCHAR(10)` | NOT NULL, CHECK(`http_method` IN ('GET','POST','PUT','DELETE','PATCH','HEAD','OPTIONS')) | HTTP method |
| `auth_type` | `VARCHAR(50)` | NOT NULL, DEFAULT 'none' | Authentication mechanism |
| `headers` | `TEXT` | NULLABLE | JSON key-value header configuration |
| `timeout_ms` | `INT` | NOT NULL, DEFAULT 5000 | Request timeout in milliseconds |
| `retry_policy` | `TEXT` | NULLABLE | JSON retry configuration (`max_retries`, `backoff_ms`, `multiplier`) |
| `version` | `VARCHAR(20)` | NULLABLE | API version (e.g., `v1`) |
| `openapi_spec` | `TEXT` | NULLABLE | OpenAPI/Swagger specification as JSON |
| `avg_response_time` | `FLOAT` | NULLABLE | Average response time in milliseconds |
| `availability` | `FLOAT` | NULLABLE, CHECK(`availability` BETWEEN 0 AND 100) | Uptime percentage |
| `error_rate` | `FLOAT` | NULLABLE, CHECK(`error_rate` BETWEEN 0 AND 100) | Percentage of error responses |
| `software_id` | `BIGINT` | FK -> software.id, NOT NULL, ON DELETE CASCADE | Owning software service |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_apis_software_id` | `software_id` | BTREE | Find all APIs for a software |
| `idx_apis_http_method` | `http_method` | BTREE | Filter by HTTP method |
| `idx_apis_base_url` | `base_url` | BTREE | Search by URL path |
| `idx_apis_software_method_url` | `software_id, http_method, base_url` | UNIQUE | Prevent duplicate API entries |

---

### 4. connections

Represents network connections between system components (servers, agents, services, or external endpoints). Uses polymorphic associations for flexible source/destination targeting.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `source_type` | `VARCHAR(50)` | NOT NULL, CHECK(`source_type` IN ('server','agent','service','external')) | Source component type |
| `source_id` | `BIGINT` | NOT NULL | Polymorphic source ID |
| `dest_type` | `VARCHAR(50)` | NOT NULL, CHECK(`dest_type` IN ('server','agent','service','external')) | Destination component type |
| `dest_id` | `BIGINT` | NOT NULL | Polymorphic destination ID |
| `protocol` | `VARCHAR(20)` | NOT NULL, CHECK(`protocol` IN ('tcp','udp','http','https','ws','wss','grpc')) | Network protocol |
| `port` | `INT` | NOT NULL, CHECK(`port` BETWEEN 1 AND 65535) | Port number |
| `auth_config` | `TEXT` | NULLABLE | JSON authentication configuration |
| `compression` | `BOOLEAN` | NOT NULL, DEFAULT FALSE | Whether compression is enabled |
| `encryption` | `BOOLEAN` | NOT NULL, DEFAULT FALSE | Whether encryption is enabled |
| `retry_max` | `INT` | NOT NULL, DEFAULT 3 | Maximum retry attempts |
| `timeout_ms` | `INT` | NOT NULL, DEFAULT 30000 | Connection timeout in milliseconds |
| `priority` | `INT` | NOT NULL, DEFAULT 5, CHECK(`priority` BETWEEN 1 AND 10) | Connection priority (1 = highest) |
| `heartbeat_interval` | `INT` | NOT NULL, DEFAULT 30 | Heartbeat interval in seconds |
| `bandwidth_limit` | `BIGINT` | NOT NULL, DEFAULT 0 | Bandwidth limit in bytes/sec (0 = unlimited) |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'disconnected', CHECK(`status` IN ('active','idle','error','disconnected','reconnecting')) | Connection status |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_connections_source` | `source_type, source_id` | COMPOSITE | Find connections from a source |
| `idx_connections_dest` | `dest_type, dest_id` | COMPOSITE | Find connections to a destination |
| `idx_connections_status` | `status` | BTREE | Filter by connection status |
| `idx_connections_protocol` | `protocol` | BTREE | Filter by protocol |
| `idx_connections_src_dst` | `source_type, source_id, dest_type, dest_id` | COMPOSITE | Find specific connection pair |

---

### 5. tunnels

Represents secure tunnels established between Narad agents for NAT traversal and private networking. These are ephemeral connections created and managed by the Narad mesh network layer.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `source_agent_id` | `VARCHAR(36)` | FK -> agents.agent_id, NOT NULL | Source agent UUID |
| `dest_agent_id` | `VARCHAR(36)` | FK -> agents.agent_id, NOT NULL | Destination agent UUID |
| `session_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | Tunnel session UUID v4 |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'established', CHECK(`status` IN ('established','reconnecting','closed','error')) | Tunnel status |
| `established_at` | `TIMESTAMP` | NULLABLE | When the tunnel was first established |
| `last_activity` | `TIMESTAMP` | NULLABLE | Last data transfer timestamp |
| `encryption_type` | `VARCHAR(50)` | NOT NULL, DEFAULT 'tls' | Encryption layer used |
| `compression_type` | `VARCHAR(50)` | NOT NULL, DEFAULT 'none' | Compression algorithm |
| `bytes_sent` | `BIGINT` | NOT NULL, DEFAULT 0 | Total bytes transmitted through tunnel |
| `bytes_received` | `BIGINT` | NOT NULL, DEFAULT 0 | Total bytes received through tunnel |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_tunnels_source_agent` | `source_agent_id` | BTREE | Find tunnels by source agent |
| `idx_tunnels_dest_agent` | `dest_agent_id` | BTREE | Find tunnels by destination agent |
| `idx_tunnels_session_id` | `session_id` | UNIQUE | Lookup by session UUID |
| `idx_tunnels_status` | `status` | BTREE | Filter by tunnel status |
| `idx_tunnels_last_activity` | `last_activity` | BTREE | Find stale/inactive tunnels |
| `idx_tunnels_agents` | `source_agent_id, dest_agent_id` | COMPOSITE | Find tunnel between specific agents |

---

### 6. agents

Stores registered Narad agents. Each agent runs on a server and provides the control plane with management capabilities over that server.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `agent_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | UUID v4 agent identifier |
| `server_id` | `BIGINT` | FK -> servers.id, NULLABLE, ON DELETE SET NULL | Associated server (nullable for unbound agents) |
| `version` | `VARCHAR(50)` | NOT NULL | Agent software version |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'offline', CHECK(`status` IN ('online','offline','degraded','updating','unreachable')) | Agent health status |
| `last_heartbeat` | `TIMESTAMP` | NULLABLE | Timestamp of last heartbeat ping |
| `public_key` | `TEXT` | NULLABLE | Agent's public key (PEM format) for mTLS |
| `certificate_expiry` | `TIMESTAMP` | NULLABLE | TLS client certificate expiration date |
| `registered_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Initial registration timestamp |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_agents_agent_id` | `agent_id` | UNIQUE | Fast lookup by external agent UUID |
| `idx_agents_server_id` | `server_id` | BTREE | Find agent by server |
| `idx_agents_status` | `status` | BTREE | Filter by agent status |
| `idx_agents_last_heartbeat` | `last_heartbeat` | BTREE | Find stale hung agents |
| `idx_agents_version` | `version` | BTREE | Identify outdated agents |
| `idx_agents_cert_expiry` | `certificate_expiry` | BTREE | Alert on expiring certificates |

---

### 7. alerts

Stores system alerts generated by monitoring rules. Alerts can be triggered by metric thresholds, agent status changes, connection failures, or security events.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `alert_type` | `VARCHAR(100)` | NOT NULL | Category: CPU, Memory, Disk, Network, Service, Security, Custom |
| `severity` | `VARCHAR(50)` | NOT NULL, CHECK(`severity` IN ('info','warning','critical','emergency')) | Alert severity level |
| `source` | `VARCHAR(255)` | NOT NULL | Origin of the alert (metric name, component name) |
| `message` | `TEXT` | NOT NULL | Human-readable alert description |
| `acknowledged` | `BOOLEAN` | NOT NULL, DEFAULT FALSE | Whether an operator has acknowledged this alert |
| `resolved_at` | `TIMESTAMP` | NULLABLE | When the alert condition was resolved |
| `server_id` | `BIGINT` | FK -> servers.id, NULLABLE, ON DELETE SET NULL | Server that triggered the alert |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Alert creation time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_alerts_severity` | `severity` | BTREE | Filter by severity level |
| `idx_alerts_alert_type` | `alert_type` | BTREE | Filter by alert category |
| `idx_alerts_acknowledged` | `acknowledged` | BTREE | Find unacknowledged alerts |
| `idx_alerts_server_id` | `server_id` | BTREE | Find alerts for a server |
| `idx_alerts_created_at` | `created_at` | BTREE (DESC) | Recent alerts first |
| `idx_alerts_unresolved` | `severity, acknowledged, resolved_at` | COMPOSITE | Dashboard: unresolved alerts by severity |

---

### 8. rca_reports

Root Cause Analysis reports documenting incident investigations, timelines, and remediation actions.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `incident_id` | `VARCHAR(255)` | NOT NULL | Related incident identifier (external or alert reference) |
| `summary` | `TEXT` | NOT NULL | Executive summary of the incident |
| `timeline` | `TEXT` | NULLABLE | JSON array of timestamped events: `[{"time":"...","event":"..."}]` |
| `affected_systems` | `TEXT` | NULLABLE | JSON array of affected components |
| `root_cause` | `TEXT` | NULLABLE | Detailed root cause analysis |
| `recommended_action` | `TEXT` | NULLABLE | Immediate corrective actions |
| `preventive_action` | `TEXT` | NULLABLE | Long-term preventive measures |
| `resolution_time_minutes` | `INT` | NULLABLE | Total time to resolve in minutes |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Report creation time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_rca_incident_id` | `incident_id` | BTREE | Lookup by incident |
| `idx_rca_created_at` | `created_at` | BTREE (DESC) | Recent reports first |

---

### 9. users

System users with role-based access to the Narad Control Center.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `username` | `VARCHAR(100)` | UNIQUE, NOT NULL | Login username |
| `email` | `VARCHAR(255)` | UNIQUE, NOT NULL | Email address |
| `password_hash` | `VARCHAR(255)` | NOT NULL | bcrypt hashed password |
| `role` | `VARCHAR(50)` | NOT NULL, DEFAULT 'viewer', CHECK(`role` IN ('admin','operator','viewer','auditor')) | RBAC role |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'active', CHECK(`status` IN ('active','disabled','locked')) | Account status |
| `last_login` | `TIMESTAMP` | NULLABLE | Last successful login timestamp |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Account creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_users_username` | `username` | UNIQUE | Login lookup |
| `idx_users_email` | `email` | UNIQUE | Email lookup |
| `idx_users_role` | `role` | BTREE | Filter users by role |
| `idx_users_status` | `status` | BTREE | Filter users by account status |

---

### 10. audit_logs

Immutable audit trail recording all user actions and system events for compliance and security investigation.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `user_id` | `BIGINT` | FK -> users.id, NULLABLE, ON DELETE SET NULL | User who performed the action (NULL for system actions) |
| `action` | `VARCHAR(50)` | NOT NULL, CHECK(`action` IN ('create','read','update','delete','login','logout','execute','export','import')) | Action performed |
| `resource_type` | `VARCHAR(100)` | NOT NULL | Type of resource affected |
| `resource_id` | `BIGINT` | NULLABLE | ID of the affected resource |
| `details` | `TEXT` | NULLABLE | JSON containing before/after values, context |
| `ip_address` | `VARCHAR(45)` | NULLABLE | Source IP address of the request |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | When the action occurred |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_audit_user_id` | `user_id` | BTREE | Audit trail by user |
| `idx_audit_resource` | `resource_type, resource_id` | COMPOSITE | Audit trail for a resource |
| `idx_audit_action` | `action` | BTREE | Filter by action type |
| `idx_audit_created_at` | `created_at` | BTREE (DESC) | Chronological audit trail |
| `idx_audit_user_action` | `user_id, action` | COMPOSITE | User action history |

---

### 11. monitoring_metrics

Time-series monitoring data collected from agents. This table is expected to grow large; consider partitioning by `recorded_at`.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `server_id` | `BIGINT` | FK -> servers.id, NOT NULL, ON DELETE CASCADE | Server being monitored |
| `metric_type` | `VARCHAR(100)` | NOT NULL | Metric name (see list below) |
| `value` | `FLOAT` | NOT NULL | Numeric metric value |
| `unit` | `VARCHAR(50)` | NOT NULL | Unit of measurement |
| `recorded_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Measurement timestamp |

**Standard Metric Types:**

| metric_type | unit | Description |
|---|---|---|
| `cpu_usage` | `percent` | CPU utilization percentage (0-100) |
| `mem_usage` | `percent` | Memory utilization percentage (0-100) |
| `mem_available` | `MB` | Available memory in megabytes |
| `disk_usage` | `percent` | Disk utilization percentage (0-100) |
| `disk_available` | `GB` | Available disk space in gigabytes |
| `net_in` | `Mbps` | Network bytes received per second |
| `net_out` | `Mbps` | Network bytes sent per second |
| `connections` | `count` | Active TCP connections |
| `process_count` | `count` | Running processes count |
| `load_avg` | `ratio` | System load average (1 min) |
| `tunnel_count` | `count` | Active tunnel sessions |
| `api_response_ms` | `ms` | API response time |
| `error_count` | `count` | Error events per interval |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_metrics_server_metric_time` | `server_id, metric_type, recorded_at` | COMPOSITE | Primary query pattern: metrics by server, type, time |
| `idx_metrics_recorded_at` | `recorded_at` | BTREE (DESC) | Time-range queries |
| `idx_metrics_metric_type` | `metric_type` | BTREE | Filter by metric type |

**Partitioning Strategy:**

- Partition by `recorded_at` using monthly range partitions
- Recommended retention: 90 days in hot storage, archive older to cold storage

---

### 12. documents

Internal knowledge base and documentation repository for the Narad system itself. Stores runbooks, architecture docs, policies, and guides.

| Attribute | Type | Constraints | Description |
|---|---|---|---|
| `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Internal primary key |
| `title` | `VARCHAR(500)` | NOT NULL | Document title |
| `category` | `VARCHAR(100)` | NOT NULL, CHECK(`category` IN ('architecture','runbook','policy','guide','report','api_doc','changelog','other')) | Document category |
| `content` | `TEXT` | NOT NULL | Document body in Markdown format |
| `version` | `VARCHAR(20)` | NOT NULL, DEFAULT '1.0.0' | Semantic version (SemVer) |
| `author` | `VARCHAR(255)` | NOT NULL | Author username or identifier |
| `status` | `VARCHAR(50)` | NOT NULL, DEFAULT 'draft', CHECK(`status` IN ('draft','review','published','archived')) | Publication status |
| `tags` | `VARCHAR(500)` | NULLABLE | Comma-separated tags for search |
| `created_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP | Document creation time |
| `updated_at` | `TIMESTAMP` | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | Last modification time |

**Indexes:**

| Index Name | Columns | Type | Description |
|---|---|---|---|
| `idx_documents_category` | `category` | BTREE | Filter by category |
| `idx_documents_status` | `status` | BTREE | Filter by publication status |
| `idx_documents_title` | `title` | BTREE | Title search |
| `idx_documents_author` | `author` | BTREE | Filter by author |
| `idx_documents_category_status` | `category, status` | COMPOSITE | Published docs by category |

---

## Relationship Summary

| Relationship | Cardinality | Description |
|---|---|---|
| `servers` -> `software` | 1:N | A server hosts zero or more software applications |
| `servers` -> `agents` | 1:1 (soft) | A server typically has one agent (enforced at application level) |
| `servers` -> `monitoring_metrics` | 1:N | A server generates many monitoring data points |
| `servers` -> `alerts` | 1:N | A server can trigger many alerts |
| `software` -> `apis` | 1:N | A software service exposes zero or more API endpoints |
| `agents` -> `tunnels` (source) | 1:N | An agent can initiate many tunnels |
| `agents` -> `tunnels` (dest) | 1:N | An agent can be the destination of many tunnels |
| `users` -> `audit_logs` | 1:N | A user performs many auditable actions |

## Naming Conventions

| Convention | Example |
|---|---|
| Table names: plural snake_case | `servers`, `audit_logs`, `rca_reports` |
| Column names: singular snake_case | `server_id`, `last_seen`, `created_at` |
| Primary keys: `id` | `id BIGINT AUTO_INCREMENT` |
| Foreign keys: `{entity}_id` | `server_id`, `software_id` |
| Index names: `idx_{table}_{columns}` | `idx_servers_status`, `idx_metrics_server_metric_time` |
| Unique constraints: `uq_{table}_{columns}` | `uq_servers_server_id` |
| Timestamps: `created_at`, `updated_at` | Always included on main entities |

---

## Notes

1. **Polymorphic Associations**: The `connections` table uses `source_type`/`source_id` and `dest_type`/`dest_id` columns. Application-level logic enforces referential integrity. Consider using a union-type pattern if the database supports it.

2. **Soft Deletes**: Not implemented at this schema level. If needed, add `deleted_at TIMESTAMP NULLABLE` to relevant tables.

3. **UUIDs**: External-facing identifiers (`server_id`, `agent_id`, `session_id`) use UUID v4 for security (non-sequential, non-guessable). Internal joins use `BIGINT` for performance.

4. **Time Zones**: All `TIMESTAMP` columns store values in UTC. Application layer handles timezone conversion for display.

5. **Large Text Fields**: `TEXT` columns (openapi_spec, dependencies, timeline, etc.) use `TEXT` type for MySQL. For PostgreSQL, use `TEXT` or `JSONB` where appropriate.

6. **Connection Pooling**: For read-heavy workloads on `monitoring_metrics`, consider a read replica or time-series database (TimescaleDB, InfluxDB) for metrics storage.
