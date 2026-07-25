# Narad - Database Dictionary

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Database Dictionary |
| Version | 1.0.0 |
| Last Updated | 2026-07-17 |
| Database Engine | MySQL 8.0+ / PostgreSQL 15+ (compatible) |
| Character Set | utf8mb4 / UTF-8 |
| Collation | utf8mb4_unicode_ci / en_US.UTF-8 |

---

## Table of Contents

1. [servers](#1-servers)
2. [software](#2-software)
3. [apis](#3-apis)
4. [connections](#4-connections)
5. [tunnels](#5-tunnels)
6. [agents](#6-agents)
7. [alerts](#7-alerts)
8. [rca_reports](#8-rca_reports)
9. [users](#9-users)
10. [audit_logs](#10-audit_logs)
11. [monitoring_metrics](#11-monitoring_metrics)
12. [documents](#12-documents)

---

## 1. servers

**Description**: Core table storing metadata for all physical and virtual servers managed by the Narad system. Each server represents a compute node that can host software, run an agent, and generate monitoring data.

**Estimated Row Count**: 100 - 10,000

**Growth Rate**: Low (new servers added infrequently)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key for joins | `42` | Never exposed externally |
| 2 | `server_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | None | UUID v4 external identifier | `a1b2c3d4-e5f6-7890-abcd-ef1234567890` | Used in API responses and agent registration |
| 3 | `name` | `VARCHAR(255)` | NOT NULL | None | Human-readable server name | `prod-web-us-east-01` | Follow naming convention: `{env}-{role}-{region}-{index}` |
| 4 | `environment` | `VARCHAR(50)` | NOT NULL, CHECK IN ('dev','staging','prod','qa','dr') | None | Deployment environment tier | `prod` | Used for filtering dashboards and alert routing |
| 5 | `location` | `VARCHAR(255)` | NULLABLE | NULL | Physical or cloud location | `aws:us-east-1a`, `on-prem:dc4-rack12` | Format: `{provider}:{region/zone}` |
| 6 | `public_ip` | `VARCHAR(45)` | NULLABLE | NULL | Public routable IP address | `203.0.113.42`, `2001:db8::1` | IPv4 (15 chars) or IPv6 (45 chars) |
| 7 | `private_ip` | `VARCHAR(45)` | NULLABLE | NULL | Private/internal IP address | `10.0.1.42`, `192.168.1.100` | Used for internal communication mesh |
| 8 | `os` | `VARCHAR(255)` | NULLABLE | NULL | Operating system name and version | `Ubuntu 22.04.3 LTS`, `Windows Server 2022` | Detected automatically by agent on registration |
| 9 | `cpu_cores` | `INT` | NULLABLE, CHECK >= 0 | NULL | Number of logical CPU cores | `16` | Use logical cores (including hyperthreading) |
| 10 | `ram_gb` | `INT` | NULLABLE, CHECK >= 0 | NULL | Total physical RAM in gigabytes | `64` | Rounded to nearest GB |
| 11 | `storage_gb` | `INT` | NULLABLE, CHECK >= 0 | NULL | Total available disk space in GB | `500` | Sum of all mounted volumes |
| 12 | `owner` | `VARCHAR(255)` | NULLABLE | NULL | Primary owner/point of contact | `john.doe@company.com`, `platform-team` | Can be individual email or team identifier |
| 13 | `department` | `VARCHAR(255)` | NULLABLE | NULL | Organizational department | `Platform Engineering`, `Data Services` | Used for cost allocation and ownership |
| 14 | `narad_version` | `VARCHAR(50)` | NULLABLE | NULL | Installed Narad agent version | `2.1.0`, `3.0.0-beta.1` | SemVer format; reported by agent heartbeat |
| 15 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('online','offline','maintenance','error','provisioning') | `offline` | Current operational status | `online` | Updated by heartbeat mechanism; `provisioning` for new servers |
| 16 | `last_seen` | `TIMESTAMP` | NULLABLE | NULL | Timestamp of last successful heartbeat | `2026-07-17 14:30:00` | Stored in UTC; NULL if never seen |
| 17 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-06-01 09:00:00` | Auto-set on INSERT |
| 18 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 14:30:00` | Auto-updated on any row change |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `uq_servers_server_id` | `server_id` | UNIQUE | External UUID lookup |
| `idx_servers_status` | `status` | BTREE | Filter by online/offline/maintenance |
| `idx_servers_environment` | `environment` | BTREE | Environment-based queries |
| `idx_servers_owner` | `owner` | BTREE | Ownership-based queries |
| `idx_servers_department` | `department` | BTREE | Department-based aggregation |
| `idx_servers_narad_version` | `narad_version` | BTREE | Version audit / upgrade planning |
| `idx_servers_last_seen` | `last_seen` | BTREE | Stale server detection |
| `idx_servers_env_status` | `environment, status` | COMPOSITE | Dashboard: servers by env+status |

**Sample Row**:

| id | server_id | name | environment | location | public_ip | private_ip | os | cpu_cores | ram_gb | storage_gb | owner | department | narad_version | status | last_seen | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 42 | a1b2c3d4-e5f6-7890-abcd-ef1234567890 | prod-web-us-east-01 | prod | aws:us-east-1a | 203.0.113.42 | 10.0.1.42 | Ubuntu 22.04.3 LTS | 16 | 64 | 500 | platform-team | Platform Engineering | 2.1.0 | online | 2026-07-17 14:30:00 | 2026-06-01 09:00:00 | 2026-07-17 14:30:00 |

---

## 2. software

**Description**: Tracks all software applications installed and managed on servers. Each record represents a single software instance on a specific server. Used for inventory management, lifecycle tracking, and service dependency mapping.

**Estimated Row Count**: 500 - 50,000

**Growth Rate**: Moderate (new software deployed regularly)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `1001` | Used for internal references |
| 2 | `name` | `VARCHAR(255)` | NOT NULL | None | Software application name | `nginx`, `postgresql`, `my-custom-app` | Use lowercase, standardized names |
| 3 | `version` | `VARCHAR(50)` | NOT NULL | None | Installed software version | `1.24.0`, `15.3`, `2024.1.0` | SemVer recommended; reported by agent |
| 4 | `description` | `TEXT` | NULLABLE | NULL | Human-readable description | `NGINX reverse proxy for web traffic` | Markdown supported |
| 5 | `owner` | `VARCHAR(255)` | NULLABLE | NULL | Person/team responsible for this software | `web-team@company.com` | Contact for issues/updates |
| 6 | `api_port` | `INT` | NULLABLE, CHECK 1-65535 | NULL | Primary HTTP/API listener port | `8080`, `3000` | Port the service listens on for API requests |
| 7 | `ws_port` | `INT` | NULLABLE, CHECK 1-65535 | NULL | WebSocket listener port | `8081` | NULL if not applicable |
| 8 | `database_name` | `VARCHAR(255)` | NULLABLE | NULL | Associated database name | `narad_control_center` | For DB-dependent software; used for backup linkage |
| 9 | `dependencies` | `TEXT` | NULLABLE | NULL | JSON array of dependency identifiers | `["openjdk-17","redis-server"]` | Stored as JSON string |
| 10 | `install_path` | `VARCHAR(500)` | NULLABLE | NULL | Installation directory path | `/opt/nginx`, `C:\Program Files\MyApp` | OS-native path format |
| 11 | `start_cmd` | `VARCHAR(500)` | NULLABLE | NULL | Command to start the software | `systemctl start nginx`, `npm start` | Executed by agent on the server |
| 12 | `stop_cmd` | `VARCHAR(500)` | NULLABLE | NULL | Command to stop the software | `systemctl stop nginx`, `npm stop` | Graceful shutdown command |
| 13 | `restart_cmd` | `VARCHAR(500)` | NULLABLE | NULL | Command to restart the software | `systemctl restart nginx` | Equivalent to stop then start |
| 14 | `health_url` | `VARCHAR(500)` | NULLABLE | NULL | Health check endpoint URL | `http://localhost:8080/health` | GET endpoint returning 200 if healthy |
| 15 | `docs_url` | `VARCHAR(500)` | NULLABLE | NULL | Documentation URL | `https://docs.internal.com/nginx-setup` | Link to internal/external docs |
| 16 | `logs_path` | `VARCHAR(500)` | NULLABLE | NULL | Path to log files | `/var/log/nginx/`, `./logs/` | Used for log streaming/tailing |
| 17 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('running','stopped','starting','error','unknown') | `unknown` | Current software process status | `running` | Determined by agent health check |
| 18 | `server_id` | `BIGINT` | FK -> servers.id, NOT NULL, ON DELETE CASCADE | None | Owning server reference | `42` | Software is deleted when server is removed |
| 19 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-06-15 10:00:00` | Auto-set |
| 20 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 14:30:00` | Auto-updated |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_software_server_id` | `server_id` | BTREE | Foreign key join to servers |
| `idx_software_name` | `name` | BTREE | Search/filter by software name |
| `idx_software_status` | `status` | BTREE | Filter by running/stopped/error |
| `uq_software_server_name` | `server_id, name` | UNIQUE | Prevents duplicate software entries per server |

**Sample Row**:

| id | name | version | description | owner | api_port | ws_port | database_name | dependencies | install_path | start_cmd | stop_cmd | restart_cmd | health_url | docs_url | logs_path | status | server_id | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1001 | nginx | 1.24.0 | NGINX reverse proxy | web-team | 80 | NULL | NULL | ["openssl"] | /etc/nginx | systemctl start nginx | systemctl stop nginx | systemctl restart nginx | http://localhost:80/nginx_status | https://wiki/nginx | /var/log/nginx/ | running | 42 | 2026-06-15 10:00:00 | 2026-07-17 14:30:00 |

---

## 3. apis

**Description**: Catalog of API endpoints exposed by software services. Enables API discovery, documentation, health monitoring, and performance tracking. Each row represents a single API endpoint/route.

**Estimated Row Count**: 1,000 - 100,000

**Growth Rate**: Moderate (new APIs added with new software)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `5001` | Internal reference |
| 2 | `name` | `VARCHAR(255)` | NOT NULL | None | API endpoint descriptive name | `Get User Profile`, `Create Order` | Human-readable; used in API catalog UI |
| 3 | `base_url` | `VARCHAR(500)` | NOT NULL | None | URL path pattern | `/api/v1/users/:id`, `/api/v2/orders` | Use colon-prefix for path params |
| 4 | `http_method` | `VARCHAR(10)` | NOT NULL, CHECK IN ('GET','POST','PUT','DELETE','PATCH','HEAD','OPTIONS') | None | HTTP method | `GET`, `POST` | Uppercase |
| 5 | `auth_type` | `VARCHAR(50)` | NOT NULL | `none` | Authentication type required | `bearer`, `api_key`, `oauth2`, `basic`, `none` | Determines how clients authenticate |
| 6 | `headers` | `TEXT` | NULLABLE | NULL | Required/optional HTTP headers | `{"Content-Type":"application/json","X-API-Key":"..."}` | JSON object |
| 7 | `timeout_ms` | `INT` | NOT NULL | `5000` | Request timeout in milliseconds | `30000` | Maximum wait for response before timeout |
| 8 | `retry_policy` | `TEXT` | NULLABLE | NULL | Retry configuration as JSON | `{"max_retries":3,"backoff_ms":1000,"multiplier":2.0}` | NULL means no retry |
| 9 | `version` | `VARCHAR(20)` | NULLABLE | NULL | API version identifier | `v1`, `v2`, `2024-01` | Matches URL version prefix |
| 10 | `openapi_spec` | `TEXT` | NULLABLE | NULL | Full OpenAPI 3.x specification as JSON | `{"openapi":"3.0.0","paths":{...}}` | Stored for API documentation generation |
| 11 | `avg_response_time` | `FLOAT` | NULLABLE | NULL | Rolling average response time (ms) | `145.5` | Calculated over last 5-minute window |
| 12 | `availability` | `FLOAT` | NULLABLE, CHECK 0-100 | NULL | Uptime percentage | `99.95` | Calculated: (successful / total) * 100 |
| 13 | `error_rate` | `FLOAT` | NULLABLE, CHECK 0-100 | NULL | Error response rate percentage | `0.05` | 5xx responses / total responses * 100 |
| 14 | `software_id` | `BIGINT` | FK -> software.id, NOT NULL, ON DELETE CASCADE | None | Owning software service | `1001` | API is deleted when software is removed |
| 15 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-06-15 10:00:00` | Auto-set |
| 16 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 14:30:00` | Auto-updated |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_apis_software_id` | `software_id` | BTREE | Foreign key join to software |
| `idx_apis_http_method` | `http_method` | BTREE | Filter endpoints by method |
| `idx_apis_base_url` | `base_url` | BTREE | Search endpoints by URL |
| `uq_apis_software_method_url` | `software_id, http_method, base_url` | UNIQUE | Prevent duplicate endpoint entries |

**Sample Row**:

| id | name | base_url | http_method | auth_type | headers | timeout_ms | retry_policy | version | openapi_spec | avg_response_time | availability | error_rate | software_id | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 5001 | Get User Profile | /api/v1/users/:id | GET | bearer | {"Accept":"application/json"} | 5000 | {"max_retries":3,"backoff_ms":1000} | v1 | {...} | 145.5 | 99.95 | 0.05 | 1001 | 2026-06-15 10:00:00 | 2026-07-17 14:30:00 |

---

## 4. connections

**Description**: Polymorphic connection registry tracking network connections between any two system components. Supports flexible source/destination types (server, agent, service, external). Used for network topology visualization and connectivity monitoring.

**Estimated Row Count**: 500 - 25,000

**Growth Rate**: Moderate (grows with infrastructure)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `2001` | Internal reference |
| 2 | `source_type` | `VARCHAR(50)` | NOT NULL, CHECK IN ('server','agent','service','external') | None | Type of source component | `server` | Polymorphic type discriminator |
| 3 | `source_id` | `BIGINT` | NOT NULL | None | ID of source component | `42` | References the type-specific table |
| 4 | `dest_type` | `VARCHAR(50)` | NOT NULL, CHECK IN ('server','agent','service','external') | None | Type of destination component | `service` | Polymorphic type discriminator |
| 5 | `dest_id` | `BIGINT` | NOT NULL | None | ID of destination component | `1001` | References the type-specific table |
| 6 | `protocol` | `VARCHAR(20)` | NOT NULL, CHECK IN ('tcp','udp','http','https','ws','wss','grpc') | None | Network protocol used | `https` | Determines monitoring approach |
| 7 | `port` | `INT` | NOT NULL, CHECK 1-65535 | None | Destination port number | `443` | The port being connected to |
| 8 | `auth_config` | `TEXT` | NULLABLE | NULL | Authentication configuration as JSON | `{"type":"mtls","cert_path":"/etc/certs/client.pem"}` | Sensitive data should be encrypted at rest |
| 9 | `compression` | `BOOLEAN` | NOT NULL | `FALSE` | Whether compression is enabled | `TRUE` | Reduces bandwidth at CPU cost |
| 10 | `encryption` | `BOOLEAN` | NOT NULL | `FALSE` | Whether encryption is enabled | `TRUE` | TLS/mTLS for transport security |
| 11 | `retry_max` | `INT` | NOT NULL | `3` | Maximum reconnection attempts | `5` | Before marking as permanently failed |
| 12 | `timeout_ms` | `INT` | NOT NULL | `30000` | Connection timeout in milliseconds | `10000` | For initial connection establishment |
| 13 | `priority` | `INT` | NOT NULL, CHECK 1-10 | `5` | Connection priority (1 = highest) | `1` | Used for QoS and resource allocation |
| 14 | `heartbeat_interval` | `INT` | NOT NULL | `30` | Heartbeat interval in seconds | `15` | Keep-alive check frequency |
| 15 | `bandwidth_limit` | `BIGINT` | NOT NULL | `0` | Bandwidth cap in bytes/second | `10485760` | `0` = unlimited; `10485760` = 10 MB/s |
| 16 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('active','idle','error','disconnected','reconnecting') | `disconnected` | Current connection state | `active` | Updated by heartbeat/connectivity checks |
| 17 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-06-01 09:00:00` | Auto-set |
| 18 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 14:30:00` | Auto-updated |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_connections_source` | `source_type, source_id` | COMPOSITE | Find all connections from a source |
| `idx_connections_dest` | `dest_type, dest_id` | COMPOSITE | Find all connections to a destination |
| `idx_connections_status` | `status` | BTREE | Filter by connection health |
| `idx_connections_protocol` | `protocol` | BTREE | Filter by protocol type |
| `idx_connections_src_dst` | `source_type, source_id, dest_type, dest_id` | COMPOSITE | Duplicate detection for same pair |

**Sample Row**:

| id | source_type | source_id | dest_type | dest_id | protocol | port | auth_config | compression | encryption | retry_max | timeout_ms | priority | heartbeat_interval | bandwidth_limit | status | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 2001 | server | 42 | service | 1001 | https | 443 | {"type":"mtls"} | TRUE | TRUE | 5 | 10000 | 1 | 15 | 0 | active | 2026-06-01 09:00:00 | 2026-07-17 14:30:00 |

---

## 5. tunnels

**Description**: Records secure tunnels established between Narad agents for NAT traversal, private networking, and secure inter-agent communication. Tunnels are ephemeral but recorded for auditing and monitoring.

**Estimated Row Count**: 100 - 10,000 (active at any time)

**Growth Rate**: Variable (depends on agent communication patterns)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `3001` | Internal reference |
| 2 | `source_agent_id` | `VARCHAR(36)` | FK -> agents.agent_id, NOT NULL | None | Agent UUID that initiated the tunnel | `b2c3d4e5-f6a7-8901-bcde-f12345678901` | References agents.agent_id |
| 3 | `dest_agent_id` | `VARCHAR(36)` | FK -> agents.agent_id, NOT NULL | None | Agent UUID that accepted the tunnel | `c3d4e5f6-a7b8-9012-cdef-123456789012` | References agents.agent_id |
| 4 | `session_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | None | UUID v4 for this tunnel session | `d4e5f6a7-b8c9-0123-defa-234567890123` | Unique per tunnel establishment |
| 5 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('established','reconnecting','closed','error') | `established` | Current tunnel state | `established` | `reconnecting` = transient failure |
| 6 | `established_at` | `TIMESTAMP` | NULLABLE | NULL | When the tunnel was first established | `2026-07-17 10:00:00` | NULL until status = 'established' |
| 7 | `last_activity` | `TIMESTAMP` | NULLABLE | NULL | Last data transfer timestamp | `2026-07-17 14:30:00` | Updated on each data packet |
| 8 | `encryption_type` | `VARCHAR(50)` | NOT NULL | `tls` | Encryption method for tunnel traffic | `tls`, `wireguard`, `aes256`, `none` | Must not be `none` in production |
| 9 | `compression_type` | `VARCHAR(50)` | NOT NULL | `none` | Compression algorithm used | `gzip`, `zstd`, `lz4`, `none` | Trade-off: CPU vs bandwidth |
| 10 | `bytes_sent` | `BIGINT` | NOT NULL | `0` | Total bytes transmitted (source -> dest) | `1073741824` | Monotonically increasing counter |
| 11 | `bytes_received` | `BIGINT` | NOT NULL | `0` | Total bytes received (dest -> source) | `536870912` | Monotonically increasing counter |
| 12 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-07-17 10:00:00` | Auto-set |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_tunnels_source_agent` | `source_agent_id` | BTREE | Tunnels by source |
| `idx_tunnels_dest_agent` | `dest_agent_id` | BTREE | Tunnels by destination |
| `uq_tunnels_session_id` | `session_id` | UNIQUE | Session lookup |
| `idx_tunnels_status` | `status` | BTREE | Active/inactive tunnels |
| `idx_tunnels_last_activity` | `last_activity` | BTREE | Stale tunnel detection |
| `idx_tunnels_agents` | `source_agent_id, dest_agent_id` | COMPOSITE | Find tunnel between two agents |

**Sample Row**:

| id | source_agent_id | dest_agent_id | session_id | status | established_at | last_activity | encryption_type | compression_type | bytes_sent | bytes_received | created_at |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 3001 | b2c3d4e5-... | c3d4e5f6-... | d4e5f6a7-... | established | 2026-07-17 10:00:00 | 2026-07-17 14:30:00 | tls | gzip | 1073741824 | 536870912 | 2026-07-17 10:00:00 |

---

## 6. agents

**Description**: Registry of all Narad agents that have been registered with the Control Center. Each agent runs on a server and provides management, monitoring, and tunneling capabilities.

**Estimated Row Count**: 100 - 10,000

**Growth Rate**: Low (matches server growth)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `101` | Internal reference |
| 2 | `agent_id` | `VARCHAR(36)` | UNIQUE, NOT NULL | None | UUID v4 agent identifier | `b2c3d4e5-f6a7-8901-bcde-f12345678901` | Generated at agent first-run; used in all agent-CC communication |
| 3 | `server_id` | `BIGINT` | FK -> servers.id, NULLABLE, ON DELETE SET NULL | NULL | Associated server | `42` | NULL for unbound/standalone agents |
| 4 | `version` | `VARCHAR(50)` | NOT NULL | None | Agent software version | `2.1.0` | SemVer; reported at registration and heartbeat |
| 5 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('online','offline','degraded','updating','unreachable') | `offline` | Agent health status | `online` | `degraded` = online but some checks failing |
| 6 | `last_heartbeat` | `TIMESTAMP` | NULLABLE | NULL | Timestamp of last heartbeat ping | `2026-07-17 14:30:00` | UTC; NULL if never heartbeated |
| 7 | `public_key` | `TEXT` | NULLABLE | NULL | Agent's public key in PEM format | `-----BEGIN PUBLIC KEY-----\nMIIB...\n-----END PUBLIC KEY-----` | Used for mTLS and message signing |
| 8 | `certificate_expiry` | `TIMESTAMP` | NULLABLE | NULL | TLS client certificate expiration | `2027-07-17 00:00:00` | NULL if not using certificate-based auth |
| 9 | `registered_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Initial registration timestamp | `2026-06-01 09:00:00` | Set once, never changes |
| 10 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Record creation timestamp | `2026-06-01 09:00:00` | Auto-set |
| 11 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 14:30:00` | Auto-updated |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `uq_agents_agent_id` | `agent_id` | UNIQUE | External agent UUID lookup |
| `idx_agents_server_id` | `server_id` | BTREE | Find agent by server |
| `idx_agents_status` | `status` | BTREE | Filter by online/offline |
| `idx_agents_last_heartbeat` | `last_heartbeat` | BTREE | Stale agent detection |
| `idx_agents_version` | `version` | BTREE | Version audit / upgrade planning |
| `idx_agents_cert_expiry` | `certificate_expiry` | BTREE | Certificate expiry alerts |

**Sample Row**:

| id | agent_id | server_id | version | status | last_heartbeat | public_key | certificate_expiry | registered_at | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 101 | b2c3d4e5-f6a7-8901-bcde-f12345678901 | 42 | 2.1.0 | online | 2026-07-17 14:30:00 | -----BEGIN PUBLIC KEY-----... | 2027-07-17 00:00:00 | 2026-06-01 09:00:00 | 2026-06-01 09:00:00 | 2026-07-17 14:30:00 |

---

## 7. alerts

**Description**: Alert management table storing all system alerts triggered by monitoring rules, threshold violations, status changes, and security events. Supports acknowledgement workflow and resolution tracking.

**Estimated Row Count**: 1,000 - 1,000,000

**Growth Rate**: Variable (depends on infrastructure health and monitoring rules)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `10001` | Internal reference |
| 2 | `alert_type` | `VARCHAR(100)` | NOT NULL | None | Alert category | `CPU`, `Memory`, `Disk`, `Network`, `Service`, `Security`, `Certificate`, `Custom` | Used for routing and grouping |
| 3 | `severity` | `VARCHAR(50)` | NOT NULL, CHECK IN ('info','warning','critical','emergency') | None | Alert severity level | `critical` | Maps to PagerDuty/Alertmanager severity |
| 4 | `source` | `VARCHAR(255)` | NOT NULL | None | Origin of the alert | `cpu_usage:prod-web-us-east-01` | `metric_type:server_name` format |
| 5 | `message` | `TEXT` | NOT NULL | None | Human-readable alert description | `CPU usage on prod-web-us-east-01 exceeded 95% for 5 minutes` | Include threshold, duration, current value |
| 6 | `acknowledged` | `BOOLEAN` | NOT NULL | `FALSE` | Whether an operator has acknowledged | `FALSE` | Set to TRUE when operator clicks "Acknowledge" |
| 7 | `resolved_at` | `TIMESTAMP` | NULLABLE | NULL | When the alert condition cleared | `2026-07-17 15:00:00` | NULL = unresolved |
| 8 | `server_id` | `BIGINT` | FK -> servers.id, NULLABLE, ON DELETE SET NULL | NULL | Server that triggered this alert | `42` | NULL for system-level alerts |
| 9 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Alert creation time | `2026-07-17 14:25:00` | Auto-set |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_alerts_severity` | `severity` | BTREE | Filter by critical/warning/info |
| `idx_alerts_alert_type` | `alert_type` | BTREE | Filter by CPU/Memory/Disk/etc. |
| `idx_alerts_acknowledged` | `acknowledged` | BTREE | Find unacknowledged alerts |
| `idx_alerts_server_id` | `server_id` | BTREE | Alerts for a specific server |
| `idx_alerts_created_at` | `created_at` | BTREE DESC | Recent alerts first |
| `idx_alerts_unresolved` | `severity, acknowledged, resolved_at` | COMPOSITE | Unresolved alerts by severity for dashboard |

**Sample Row**:

| id | alert_type | severity | source | message | acknowledged | resolved_at | server_id | created_at |
|---|---|---|---|---|---|---|---|---|---|
| 10001 | CPU | critical | cpu_usage:prod-web-us-east-01 | CPU usage exceeded 95% for 5 minutes (current: 97.3%) | FALSE | NULL | 42 | 2026-07-17 14:25:00 |

---

## 8. rca_reports

**Description**: Root Cause Analysis reports documenting post-incident investigation findings. Each report captures the incident timeline, root cause, immediate remediation, and preventive actions.

**Estimated Row Count**: 10 - 1,000

**Growth Rate**: Low (only created for significant incidents)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `201` | Internal reference |
| 2 | `incident_id` | `VARCHAR(255)` | NOT NULL | None | Related incident identifier | `INC-2026-0042`, alert ID, or external ticket | Links RCA to incident management |
| 3 | `summary` | `TEXT` | NOT NULL | None | Executive summary of the incident | `Production web tier experienced 15-minute outage due to...` | 2-3 paragraph summary |
| 4 | `timeline` | `TEXT` | NULLABLE | NULL | JSON array of timestamped events | `[{"time":"14:25","event":"CPU alert triggered"},{"time":"14:27","event":"Auto-scaling initiated"}]` | Structured event timeline |
| 5 | `affected_systems` | `TEXT` | NULLABLE | NULL | JSON array of affected components | `["prod-web-us-east-01","prod-web-us-east-02","api-gateway"]` | Component names or server IDs |
| 6 | `root_cause` | `TEXT` | NULLABLE | NULL | Detailed root cause analysis | `Memory leak in authentication module v2.3.1 caused...` | Technical root cause description |
| 7 | `recommended_action` | `TEXT` | NULLABLE | NULL | Immediate corrective action taken | `Restarted affected services; rolled back to v2.3.0` | What was done to resolve |
| 8 | `preventive_action` | `TEXT` | NULLABLE | NULL | Long-term preventive measures | `Implement memory limit; add memory monitoring alert; fix memory leak in v2.3.2` | Actions to prevent recurrence |
| 9 | `resolution_time_minutes` | `INT` | NULLABLE | NULL | Total time from alert to resolution | `15` | Minutes |
| 10 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Report creation timestamp | `2026-07-17 16:00:00` | Auto-set |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_rca_incident_id` | `incident_id` | BTREE | Lookup by incident ID |
| `idx_rca_created_at` | `created_at` | BTREE DESC | Recent reports first |

**Sample Row**:

| id | incident_id | summary | timeline | affected_systems | root_cause | recommended_action | preventive_action | resolution_time_minutes | created_at |
|---|---|---|---|---|---|---|---|---|---|---|
| 201 | INC-2026-0042 | Production web tier experienced 15-minute outage... | [{"time":"14:25",...}] | ["prod-web-us-east-01","prod-web-us-east-02"] | Memory leak in auth module v2.3.1... | Restarted services; rolled back to v2.3.0 | Fix memory leak in v2.3.2; add memory monitoring | 15 | 2026-07-17 16:00:00 |

---

## 9. users

**Description**: User accounts for accessing the Narad Control Center. Supports role-based access control (RBAC) with admin, operator, viewer, and auditor roles.

**Estimated Row Count**: 10 - 500

**Growth Rate**: Very Low (only team members)

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `7` | Internal reference |
| 2 | `username` | `VARCHAR(100)` | UNIQUE, NOT NULL | None | Login username | `john.doe` | Case-insensitive; alphanumeric + underscore |
| 3 | `email` | `VARCHAR(255)` | UNIQUE, NOT NULL | None | Email address | `john.doe@company.com` | Used for notifications and password reset |
| 4 | `password_hash` | `VARCHAR(255)` | NOT NULL | None | bcrypt hashed password | `$2a$12$LJ3m...` | bcrypt with cost factor 12 |
| 5 | `role` | `VARCHAR(50)` | NOT NULL, CHECK IN ('admin','operator','viewer','auditor') | `viewer` | RBAC role | `admin`, `operator`, `viewer`, `auditor` | See role matrix below |
| 6 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('active','disabled','locked') | `active` | Account status | `active` | `locked` = too many failed attempts |
| 7 | `last_login` | `TIMESTAMP` | NULLABLE | NULL | Last successful login timestamp | `2026-07-17 08:30:00` | UTC; NULL if never logged in |
| 8 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Account creation timestamp | `2026-06-01 09:00:00` | Auto-set |
| 9 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification timestamp | `2026-07-17 08:30:00` | Auto-updated |

**Role Matrix**:

| Permission | admin | operator | viewer | auditor |
|---|---|---|---|---|
| View servers/agents/metrics | Yes | Yes | Yes | Yes |
| Manage servers | Yes | Yes | No | No |
| Manage software | Yes | Yes | No | No |
| Acknowledge/Resolve alerts | Yes | Yes | No | No |
| Create RCA reports | Yes | Yes | No | No |
| Manage users | Yes | No | No | No |
| System configuration | Yes | No | No | No |
| View audit logs | Yes | No | No | Yes |
| Export data | Yes | Yes | Yes | Yes |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `uq_users_username` | `username` | UNIQUE | Login lookup |
| `uq_users_email` | `email` | UNIQUE | Email lookup / password reset |
| `idx_users_role` | `role` | BTREE | Filter by role |
| `idx_users_status` | `status` | BTREE | Filter active/disabled/locked |

**Sample Row**:

| id | username | email | password_hash | role | status | last_login | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|
| 7 | john.doe | john.doe@company.com | $2a$12$LJ3m... | admin | active | 2026-07-17 08:30:00 | 2026-06-01 09:00:00 | 2026-07-17 08:30:00 |

---

## 10. audit_logs

**Description**: Immutable audit trail recording all user actions and significant system events. Essential for compliance (SOC2, ISO 27001), security investigation, and change tracking.

**Estimated Row Count**: 10,000 - 10,000,000+

**Growth Rate**: High (every user action creates a record)

**Retention Policy**: 1 year in primary DB; archive to cold storage after

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `500001` | Internal reference |
| 2 | `user_id` | `BIGINT` | FK -> users.id, NULLABLE, ON DELETE SET NULL | NULL | User who performed the action | `7` | NULL for system-initiated actions |
| 3 | `action` | `VARCHAR(50)` | NOT NULL, CHECK IN ('create','read','update','delete','login','logout','execute','export','import') | None | Action performed | `update`, `login` | Standard CRUD + auth actions |
| 4 | `resource_type` | `VARCHAR(100)` | NOT NULL | None | Type of resource affected | `server`, `software`, `alert`, `user` | Table or domain entity name |
| 5 | `resource_id` | `BIGINT` | NULLABLE | NULL | ID of affected resource | `42` | NULL for actions without a specific resource (e.g., login) |
| 6 | `details` | `TEXT` | NULLABLE | NULL | JSON with before/after values and context | `{"before":{"status":"offline"},"after":{"status":"online"},"reason":"manual override"}` | Structured change details |
| 7 | `ip_address` | `VARCHAR(45)` | NULLABLE | NULL | Source IP of the request | `192.168.1.100`, `2001:db8::1` | IPv4 or IPv6 |
| 8 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | When the action occurred | `2026-07-17 14:30:00` | Auto-set; immutable after creation |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_audit_user_id` | `user_id` | BTREE | User activity history |
| `idx_audit_resource` | `resource_type, resource_id` | COMPOSITE | All actions on a resource |
| `idx_audit_action` | `action` | BTREE | Filter by action type |
| `idx_audit_created_at` | `created_at` | BTREE DESC | Chronological queries |
| `idx_audit_user_action` | `user_id, action` | COMPOSITE | User action type history |

**Partitioning**: Monthly range partitions on `created_at`. Archive partitions older than 12 months.

**Sample Row**:

| id | user_id | action | resource_type | resource_id | details | ip_address | created_at |
|---|---|---|---|---|---|---|---|---|
| 500001 | 7 | update | server | 42 | {"before":{"status":"offline"},"after":{"status":"maintenance"}} | 192.168.1.100 | 2026-07-17 14:30:00 |

---

## 11. monitoring_metrics

**Description**: Time-series storage for all monitoring metrics collected from Narad agents. This is a high-volume table that should be partitioned and potentially offloaded to a dedicated time-series database for large deployments.

**Estimated Row Count**: 1,000,000 - 1,000,000,000+

**Growth Rate**: Very High (per-second metrics from all servers)

**Retention Policy**: 90 days hot storage; archive to cold storage or aggregate

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `987654321` | Internal reference; may overflow on large deployments |
| 2 | `server_id` | `BIGINT` | FK -> servers.id, NOT NULL, ON DELETE CASCADE | None | Monitored server | `42` | Data deleted when server is removed |
| 3 | `metric_type` | `VARCHAR(100)` | NOT NULL | None | Metric identifier | `cpu_usage`, `mem_usage`, `disk_usage`, `net_in`, `net_out`, `connections`, `process_count`, `load_avg`, `tunnel_count`, `api_response_ms`, `error_count` | Standard metric types; extensible |
| 4 | `value` | `FLOAT` | NOT NULL | None | Numeric metric value | `97.3`, `65536`, `0.95` | Double-precision floating point |
| 5 | `unit` | `VARCHAR(50)` | NOT NULL | None | Unit of measurement | `percent`, `MB`, `GB`, `bytes`, `count`, `Mbps`, `ms`, `ratio` | Normalized unit strings |
| 6 | `recorded_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Measurement timestamp | `2026-07-17 14:30:00` | UTC; the time the metric was measured |

**Standard Metric Types Reference**:

| metric_type | unit | Collection Interval | Typical Value Range | Alert Threshold |
|---|---|---|---|---|
| `cpu_usage` | `percent` | 10-60 seconds | 0-100 | > 90% for 5 min = warning, > 95% = critical |
| `mem_usage` | `percent` | 30-60 seconds | 0-100 | > 85% for 5 min = warning, > 95% = critical |
| `mem_available` | `MB` | 30-60 seconds | 0 - total RAM | < 512 MB = warning, < 256 MB = critical |
| `disk_usage` | `percent` | 60-300 seconds | 0-100 | > 80% = warning, > 90% = critical |
| `disk_available` | `GB` | 60-300 seconds | 0 - total storage | < 10 GB = warning, < 5 GB = critical |
| `net_in` | `Mbps` | 10-30 seconds | 0+ | > 80% of link capacity = warning |
| `net_out` | `Mbps` | 10-30 seconds | 0+ | > 80% of link capacity = warning |
| `connections` | `count` | 30-60 seconds | 0+ | > 10000 = warning (adjust per server) |
| `process_count` | `count` | 60-300 seconds | 0+ | > 500 = warning (adjust per server) |
| `load_avg` | `ratio` | 30-60 seconds | 0+ | > cpu_cores * 1.5 = warning |
| `tunnel_count` | `count` | 30-60 seconds | 0+ | > 1000 = warning |
| `api_response_ms` | `ms` | Per-request or 30s | 0+ | p95 > 1000 ms = warning |
| `error_count` | `count` | Per-interval | 0+ | > 0 for 3 consecutive intervals = warning |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_metrics_server_metric_time` | `server_id, metric_type, recorded_at` | COMPOSITE | Primary query: metrics by server+type over time |
| `idx_metrics_recorded_at` | `recorded_at` | BTREE DESC | Time-range queries and partition pruning |
| `idx_metrics_metric_type` | `metric_type` | BTREE | Filter by metric type across all servers |

**Partitioning**:

| Strategy | Detail |
|---|---|
| Partition Key | `recorded_at` |
| Partition Type | RANGE |
| Partition Interval | Monthly |
| Naming Convention | `monitoring_metrics_YYYYMM` |
| Hot Retention | 3 months (current + previous 2) |
| Archive Strategy | Move old partitions to cold storage or aggregate into hourly/daily rollups |

**Sample Row**:

| id | server_id | metric_type | value | unit | recorded_at |
|---|---|---|---|---|---|
| 987654321 | 42 | cpu_usage | 97.3 | percent | 2026-07-17 14:30:00 |

---

## 12. documents

**Description**: Internal documentation repository for the Narad system. Stores architecture documents, runbooks, policies, guides, and other operational documentation. Supports versioning and publication workflow.

**Estimated Row Count**: 50 - 5,000

**Growth Rate**: Low to Moderate

| # | Column | Data Type | Constraints | Default | Description | Example Value | Notes |
|---|---|---|---|---|---|---|---|---|
| 1 | `id` | `BIGINT` | PK, AUTO_INCREMENT, NOT NULL | Auto | Internal primary key | `301` | Internal reference |
| 2 | `title` | `VARCHAR(500)` | NOT NULL | None | Document title | `Narad Agent Installation Guide` | Searchable; used in document listing |
| 3 | `category` | `VARCHAR(100)` | NOT NULL, CHECK IN ('architecture','runbook','policy','guide','report','api_doc','changelog','other') | None | Document category | `guide` | Used for filtering and organization |
| 4 | `content` | `TEXT` | NOT NULL | None | Full document content | `# Narad Agent Installation\n\n## Prerequisites\n...` | Markdown format; may be large |
| 5 | `version` | `VARCHAR(20)` | NOT NULL | `1.0.0` | Semantic version | `2.1.0` | SemVer for tracking document revisions |
| 6 | `author` | `VARCHAR(255)` | NOT NULL | None | Document author | `john.doe@company.com` | Username or email |
| 7 | `status` | `VARCHAR(50)` | NOT NULL, CHECK IN ('draft','review','published','archived') | `draft` | Publication status | `published` | `draft` = WIP; `review` = pending approval; `published` = live; `archived` = deprecated |
| 8 | `tags` | `VARCHAR(500)` | NULLABLE | NULL | Comma-separated tags | `agent,installation,setup,quickstart` | For search and cross-referencing |
| 9 | `created_at` | `TIMESTAMP` | NOT NULL | `CURRENT_TIMESTAMP` | Document creation time | `2026-06-01 09:00:00` | Auto-set |
| 10 | `updated_at` | `TIMESTAMP` | NOT NULL, ON UPDATE | `CURRENT_TIMESTAMP` | Last modification time | `2026-07-17 14:30:00` | Auto-updated |

**Indexes**:

| Index Name | Columns | Type | Purpose |
|---|---|---|---|
| `PRIMARY` | `id` | PRIMARY KEY | Row identification |
| `idx_documents_category` | `category` | BTREE | Filter by document category |
| `idx_documents_status` | `status` | BTREE | Filter by publication status |
| `idx_documents_title` | `title` | BTREE | Title search |
| `idx_documents_author` | `author` | BTREE | Filter by author |
| `idx_documents_category_status` | `category, status` | COMPOSITE | Published docs by category |

**Sample Row**:

| id | title | category | content | version | author | status | tags | created_at | updated_at |
|---|---|---|---|---|---|---|---|---|---|---|
| 301 | Narad Agent Installation Guide | guide | # Narad Agent Installation\n\n## Prerequisites\n- Ubuntu 20.04+... | 2.1.0 | john.doe@company.com | published | agent,installation,setup,quickstart | 2026-06-01 09:00:00 | 2026-07-17 14:30:00 |

---

## Appendix A: Common Data Types Reference

| Type | MySQL | PostgreSQL | Description |
|---|---|---|---|
| PK Integer | `BIGINT AUTO_INCREMENT` | `BIGSERIAL` | Primary key auto-increment |
| UUID String | `VARCHAR(36)` | `UUID` | Universally unique identifier |
| Short Text | `VARCHAR(N)` | `VARCHAR(N)` | Variable-length string with limit |
| Long Text | `TEXT` | `TEXT` | Unbounded text |
| Boolean | `BOOLEAN` / `TINYINT(1)` | `BOOLEAN` | True/False |
| Integer | `INT` | `INTEGER` | 32-bit signed integer |
| Big Integer | `BIGINT` | `BIGINT` | 64-bit signed integer |
| Float | `FLOAT` | `FLOAT8` / `DOUBLE PRECISION` | Floating-point number |
| Timestamp | `TIMESTAMP` | `TIMESTAMP` / `TIMESTAMPTZ` | Date and time (UTC) |
| JSON | `JSON` / `TEXT` | `JSONB` / `TEXT` | JSON data storage |

## Appendix B: Naming Conventions

| Element | Convention | Example |
|---|---|---|
| Table Names | Plural, snake_case, lowercase | `servers`, `audit_logs`, `rca_reports` |
| Column Names | Singular, snake_case, lowercase | `server_id`, `last_seen`, `created_at` |
| Primary Key | `id` | `id BIGINT AUTO_INCREMENT` |
| Foreign Key | `{referenced_table_singular}_id` | `server_id`, `software_id` |
| Unique Key | `uq_{table}_{columns}` | `uq_servers_server_id` |
| Index | `idx_{table}_{columns}` | `idx_servers_status` |
| Check Constraint | Inline | `CHECK(status IN ('online','offline'))` |

## Appendix C: Migration Notes

All tables should be created via versioned migrations (see `MigrationGuide.md`). Never modify the database schema directly. The initial migration creates all 12 tables with their indexes and constraints in dependency order:

1. `users` (no dependencies)
2. `servers` (no dependencies)
3. `software` (depends on `servers`)
4. `apis` (depends on `software`)
5. `connections` (no strict FK dependencies due to polymorphic design)
6. `agents` (depends on `servers`)
7. `tunnels` (depends on `agents`)
8. `alerts` (depends on `servers`)
9. `rca_reports` (no strict FK dependencies)
10. `audit_logs` (depends on `users`)
11. `monitoring_metrics` (depends on `servers`)
12. `documents` (no dependencies)
