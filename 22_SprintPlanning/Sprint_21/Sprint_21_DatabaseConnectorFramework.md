# Sprint 21 - Database Connector Framework

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 21 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | Database Connector Framework |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 168 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 21 delivers the Narad Database Connector Framework — a unified, high-performance, and secure connectivity layer that allows the Narad Core Controller (NCC) and Narad Agents to connect to multiple database backends. This sprint implements connectors for PostgreSQL, Redis, SQL Server, SQLite, and MySQL with full connection pooling, health monitoring, secure credential management via HashiCorp Vault, and a centralized DB Health Dashboard. The framework abstracts away database-specific nuances behind a common connector interface, allowing upstream modules to perform CRUD operations, execute health checks, and manage connection lifecycles without vendor lock-in.

The connector framework is the backbone for all data persistence in Narad — monitoring data, log storage, alert configurations, audit trails, and AI training datasets all depend on reliable database access. This sprint ensures that data is stored, retrieved, and managed with high availability, security, and observability.

---

## 2. Objectives

- Design and implement a unified **Database Connector Interface** (`IDatabaseConnector`) with standard methods: `Open()`, `Close()`, `Ping()`, `Execute()`, `Query()`, `QueryRow()`, `BeginTx()`, `Stats()`.
- Implement individual connector drivers for **PostgreSQL**, **Redis**, **SQL Server**, **SQLite**, and **MySQL**.
- Implement **connection pooling** with configurable parameters per database type (min/max connections, idle timeout, max lifetime, pool exhaustion behavior).
- Implement **health check queries** specific to each database engine (e.g., `SELECT 1` for SQL-based, `PING` for Redis).
- Integrate **HashiCorp Vault** for secure credential storage, retrieval, and auto-rotation of database passwords.
- Build a **DB Health Dashboard** within the Narad Web Console showing live connection pool metrics, query latency percentiles, error rates, and active connections per database instance.
- Implement **retry logic** with exponential backoff and circuit breaker patterns for transient database failures.
- Implement **query logging** and slow-query detection with configurable thresholds.
- Ensure all connectors pass integration tests against real database instances in CI.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 19** | Agent Data Collection Framework | Agents use DB connectors to persist collected data |
| **Sprint 20** | Core Controller Extensions | NCC relies on DB connectors for metadata storage and configuration |
| **Vault Infrastructure** | Sprint 7/8 | HashiCorp Vault must be available for secure credential storage |
| **Narad Web Console** | Sprint 14 | DB Health Dashboard is rendered within the existing console |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **`IDatabaseConnector` Interface** — Go interface with full method contracts, documentation, and mock implementation for unit testing.
- **PostgreSQL Connector** — Full implementation using `pgxpool` with connection pooling, prepared statement cache, and COPY protocol support for bulk inserts.
- **Redis Connector** — Full implementation using `go-redis/v9` with cluster mode, sentinel mode, and standalone mode support; connection pooling, pipelining, and pub/sub.
- **SQL Server Connector** — Full implementation using `go-mssqldb` with connection pooling, Always On availability group listener support, and Windows authentication support.
- **SQLite Connector** — Full implementation using `modernc.org/sqlite` (pure Go, no CGO) with WAL mode, connection pooling via `database/sql`, and busy timeout handling.
- **MySQL Connector** — Full implementation using `go-sql-driver/mysql` with connection pooling, TLS support, and automatic reconnect.
- **Connection Pool Manager** — Centralized pool configuration, monitoring, and tuning per connector instance.
- **Vault Credential Provider** — Seamless integration with Vault KV v2 secret engine for database credentials; supports dynamic database secrets engine for PostgreSQL.
- **DB Health Dashboard** — Modern React-based dashboard with real-time WebSocket updates for all database metrics.
- **Integration Test Suite** — Testcontainers-based integration tests for all five database types.

### 4.2 Documentation Deliverables
- Database Connector Developer Guide
- Connection Pooling Best Practices Guide
- Vault Integration Setup Guide
- DB Health Dashboard User Guide
- API Reference for `IDatabaseConnector`

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP21-01** | Design `IDatabaseConnector` interface and define method contracts, error types, and context propagation | Architecture | 8 | — |
| **SP21-02** | Implement PostgreSQL connector with pgxpool, connection pooling, prepared statements, and COPY protocol | Development | 16 | SP21-01 |
| **SP21-03** | Implement Redis connector with go-redis cluster/sentinel/standalone, pooling, and pipelining | Development | 14 | SP21-01 |
| **SP21-04** | Implement SQL Server connector with go-mssqldb, Always On support, and Windows auth | Development | 14 | SP21-01 |
| **SP21-05** | Implement SQLite connector with modernc.org/sqlite, WAL mode, and connection pooling | Development | 8 | SP21-01 |
| **SP21-06** | Implement MySQL connector with go-sql-driver/mysql, TLS, and auto-reconnect | Development | 12 | SP21-01 |
| **SP21-07** | Build Connection Pool Manager with configurable parameters, metrics export, and pool statistics | Development | 12 | SP21-02, SP21-03, SP21-04, SP21-05, SP21-06 |
| **SP21-08** | Implement health check queries per DB type and Ping-based availability checks | Development | 8 | SP21-02, SP21-03, SP21-04, SP21-05, SP21-06 |
| **SP21-09** | Implement retry logic with exponential backoff (1s, 2s, 4s, 8s, 16s max) and jitter | Development | 8 | SP21-02, SP21-03, SP21-04, SP21-05, SP21-06 |
| **SP21-10** | Implement circuit breaker pattern (closed → open → half-open) for persistent DB failures | Development | 8 | SP21-09 |
| **SP21-11** | Implement query logging with log levels, slow-query detection (configurable threshold per DB), and query metrics | Development | 8 | SP21-02 through SP21-06 |
| **SP21-12** | Integrate HashiCorp Vault KV v2 for static credential storage and retrieval | Development | 10 | SP21-02 through SP21-06 |
| **SP21-13** | Integrate Vault dynamic database secrets engine for PostgreSQL auto-rotation | Development | 8 | SP21-12 |
| **SP21-14** | Implement credential caching with TTL, refresh-on-expiry, and secure in-memory storage | Development | 6 | SP21-12 |
| **SP21-15** | Build DB Health Dashboard — connection pool gauges, latency heatmaps, error rate charts, active connection graphs | Development | 16 | SP21-07, SP21-08 |
| **SP21-16** | Implement WebSocket real-time push for dashboard metrics from NCC to Web Console | Development | 8 | SP21-15 |
| **SP21-17** | Write unit tests for all connectors (mock DB interactions) | Testing | 10 | SP21-02 through SP21-11 |
| **SP21-18** | Write integration tests using Testcontainers for PostgreSQL, Redis, SQL Server, MySQL | Testing | 14 | SP21-02, SP21-03, SP21-04, SP21-06 |
| **SP21-19** | Write integration tests for SQLite (in-memory and file-based) | Testing | 6 | SP21-05 |
| **SP21-20** | Write Vault integration tests — credential retrieval, rotation, and cache invalidation | Testing | 8 | SP21-12, SP21-13, SP21-14 |
| **SP21-21** | Performance benchmark: connection pool saturation tests, concurrent query throughput | Testing | 8 | SP21-07 |
| **SP21-22** | Write Database Connector Developer Guide | Documentation | 6 | SP21-02 through SP21-11 |
| **SP21-23** | Write Vault Integration Setup Guide | Documentation | 4 | SP21-12, SP21-13 |
| **SP21-24** | Write DB Health Dashboard User Guide | Documentation | 4 | SP21-15, SP21-16 |

---

## 6. Connection Pooling Details Per DB Type

### 6.1 PostgreSQL (pgxpool)
| Parameter | Default | Description |
|---|---|---|
| `MaxConns` | 20 | Maximum number of connections in the pool |
| `MinConns` | 5 | Minimum idle connections maintained |
| `MaxConnLifetime` | 1 hour | Maximum lifetime of a connection |
| `MaxConnIdleTime` | 30 minutes | Maximum idle time before closing |
| `HealthCheckPeriod` | 1 minute | Periodic health check interval |
| `ConnectTimeout` | 10 seconds | Connection establishment timeout |

### 6.2 Redis (go-redis)
| Parameter | Default | Description |
|---|---|---|
| `PoolSize` | 10 * runtime.NumCPU() | Number of socket connections |
| `MinIdleConns` | 5 | Minimum idle connections |
| `PoolTimeout` | 4 seconds | Wait timeout for connection from pool |
| `MaxConnAge` | 0 (no limit) | Maximum connection age |
| `IdleTimeout` | 5 minutes | Idle connection timeout |
| `IdleCheckFrequency` | 1 minute | Idle connection reaper frequency |

### 6.3 SQL Server (go-mssqldb)
| Parameter | Default | Description |
|---|---|---|
| `MaxOpenConns` | 10 | Maximum open connections |
| `MaxIdleConns` | 5 | Maximum idle connections |
| `ConnMaxLifetime` | 30 minutes | Maximum connection lifetime |
| `ConnMaxIdleTime` | 10 minutes | Maximum idle time |
| `ConnectTimeout` | 15 seconds | Connection timeout |
| `ApplicationIntent` | ReadWrite | ReadWrite or ReadOnly for AG routing |

### 6.4 SQLite
| Parameter | Default | Description |
|---|---|---|
| `MaxOpenConns` | 1 | SQLite supports single writer |
| `JournalMode` | WAL | Write-Ahead Logging for concurrency |
| `BusyTimeout` | 5000 ms | Busy wait timeout |
| `CacheSize` | 2000 | Page cache size in pages |
| `ForeignKeys` | ON | Foreign key constraint enforcement |

### 6.5 MySQL
| Parameter | Default | Description |
|---|---|---|
| `MaxOpenConns` | 25 | Maximum open connections |
| `MaxIdleConns` | 10 | Maximum idle connections |
| `ConnMaxLifetime` | 30 minutes | Maximum connection lifetime |
| `ConnMaxIdleTime` | 5 minutes | Maximum idle time |
| `MaxConnAge` | 30 minutes | Maximum connection age |
| `TLS` | preferred | TLS configuration (skip, preferred, required) |

---

## 7. Health Check Queries

| Database | Health Check Query | Timeout |
|---|---|---|
| PostgreSQL | `SELECT 1` | 5 seconds |
| Redis | `PING` | 3 seconds |
| SQL Server | `SELECT 1` | 5 seconds |
| SQLite | `SELECT 1` | 3 seconds |
| MySQL | `SELECT 1` | 5 seconds |

Additional deep health checks:
- **PostgreSQL**: Check replication lag, connection count vs. `max_connections`, WAL write latency.
- **Redis**: Check memory usage vs. `maxmemory`, replication offset, connected replicas count.
- **SQL Server**: Check Always On replica sync state, buffer cache hit ratio.
- **MySQL**: Check replication lag via `SHOW SLAVE STATUS`, InnoDB buffer pool hit ratio.

---

## 8. Secure Credential Storage (Vault)

### 8.1 Architecture
```
NCC / Agent → VaultCredentialProvider → HashiCorp Vault (KV v2 / Dynamic DB Secrets)
                  ↓
         In-Memory Credential Cache (TTL: 5 min)
                  ↓
         IDatabaseConnector (uses cached credentials for NewConnection)
```

### 8.2 Vault Path Convention
```
secret/narad/databases/{environment}/{db-type}/{instance-name}
  ├── username
  ├── password
  ├── host
  ├── port
  └── database

secret/narad/databases/postgresql/production/primary → {username, password, host, port, database}
secret/narad/databases/redis/staging/cache-cluster → {password, host, port}
```

### 8.3 Dynamic Database Secrets (PostgreSQL)
- Vault creates temporary PostgreSQL roles with a TTL (default 1 hour).
- On expiry, Vault revokes the role.
- Narad's Vault credential provider auto-refreshes before TTL expiry.
- Fallback to static credentials if Vault dynamic secrets are unavailable.

---

## 9. DB Health Dashboard

### 9.1 Metric Panels
| Panel | Metrics Displayed |
|---|---|
| **Connection Pool Overview** | Active, idle, waiting, max connections per DB |
| **Query Latency Distribution** | p50, p95, p99 latency over time (line chart) |
| **Error Rate** | Errors per minute, by error type (stacked area chart) |
| **Health Status** | Green/Yellow/Red status per database instance |
| **Slow Query Log** | Recent slow queries with execution time and query text |
| **Credential Status** | Vault connectivity, credential TTL remaining |
| **Circuit Breaker State** | Per-DB circuit state (closed/green, open/red, half-open/yellow) |

### 9.2 Refresh Mechanism
- Primary: WebSocket push from NCC every 5 seconds.
- Fallback: HTTP polling every 15 seconds if WebSocket disconnects.

---

## 10. Exit Criteria Checklist

- [x] `IDatabaseConnector` interface defined and code-reviewed
- [x] All 5 database connectors (PostgreSQL, Redis, SQL Server, SQLite, MySQL) fully implemented
- [x] Connection pooling configured and operational for all DB types
- [x] Health check queries return correct responses for all DB types
- [x] Retry logic with exponential backoff passes integration tests
- [x] Circuit breaker transitions correctly through all states
- [x] Vault credential provider retrieves and caches credentials
- [x] Vault dynamic secrets rotation works for PostgreSQL
- [x] Credential refresh occurs before TTL expiry without connection disruption
- [x] DB Health Dashboard renders all metric panels with live data
- [x] WebSocket push delivers real-time metrics
- [x] Unit test coverage ≥ 85%
- [x] Integration tests pass against all 5 database types
- [x] Performance benchmarks meet targets (see Section 11)
- [x] All 4 documentation guides completed and reviewed
- [x] No critical or high severity bugs remain
- [x] Code passes linting and static analysis checks

---

## 11. Performance Benchmarks

| Metric | PostgreSQL | Redis | MySQL | SQL Server |
|---|---|---|---|---|
| Connection acquisition (pool hit) | < 1 ms | < 1 ms | < 1 ms | < 2 ms |
| Connection acquisition (pool miss) | < 50 ms | < 30 ms | < 50 ms | < 80 ms |
| Simple query (pooled) | < 5 ms | < 2 ms | < 5 ms | < 10 ms |
| Max concurrent connections | 100 | 1000 | 100 | 100 |
| Connection leak detection | Automatic (5 min) | Automatic (5 min) | Automatic (5 min) | Automatic (5 min) |
| Failover time (primary failure) | < 30 sec | < 5 sec (sentinel) | < 30 sec (AG) | < 30 sec |

---

## 12. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Backend Developer (Lead)** | 1 | Interface design, PostgreSQL, MySQL connectors, Vault integration |
| **Backend Developer** | 2 | Redis, SQL Server, SQLite connectors, retry logic, circuit breaker |
| **Full-Stack Developer** | 1 | DB Health Dashboard, WebSocket push, metric visualization |
| **QA Engineer** | 1 | Integration tests, performance benchmarks, regression testing |
| **DevOps Engineer** | 1 | Testcontainers CI setup, database instances provisioning, Vault configuration |
| **Technical Writer** | 0.5 | Documentation guides |

**Total Team Size:** 6.5 FTE

---

## 13. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R21-01** | Connection leaks causing database resource exhaustion | Medium | Critical | Implement connection timeout, max lifetime, and pool monitoring with automatic leak detection and connection reaping. Add circuit breaker to prevent cascading failures. |
| **R21-02** | Credential exposure in logs or memory dumps | Medium | Critical | Redact credentials from all log statements. Use `secureString` types that zero memory on free. Integrate Vault for all credential storage with short TTLs. |
| **R21-03** | Vendor-specific SQL dialect incompatibilities | Medium | High | Abstract SQL generation behind the connector interface. Use parameterized queries exclusively. Write dialect-specific integration tests. |
| **R21-04** | Vault unavailability causing connector startup failure | Low | High | Implement credential caching with configurable TTL. Support offline mode with cached credentials. Require Vault only on initial connection. |
| **R21-05** | SQLite concurrency limits under high load | High | Medium | Document SQLite's single-writer limitation. Implement WAL mode for better read concurrency. Queue writes with timeout. Recommend PostgreSQL/SQL Server for high-concurrency workloads. |
| **R21-06** | Connection pool exhaustion under load spike | Medium | High | Implement bounded request queues with configurable timeouts. Add pool wait metrics for monitoring. Provide circuit breaker fallback. |
| **R21-07** | Testcontainers resource contention in CI | Medium | Medium | Use separate Docker networks. Implement retry for testcontainer startup. Use smaller container images where possible. |

---

## 14. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP21-01: Interface design, architecture review, method contract definition | Architecture |
| **Day 2** | SP21-02 (start): PostgreSQL connector — pgxpool setup, connection config, basic CRUD | PostgreSQL |
| **Day 3** | SP21-02 (complete): PostgreSQL — prepared stmts, COPY protocol; SP21-03 (start): Redis connector architecture | PostgreSQL, Redis |
| **Day 4** | SP21-03 (complete): Redis cluster/sentinel/standalone, pipelining; SP21-04 (start): SQL Server connector | Redis, SQL Server |
| **Day 5** | SP21-04 (complete): SQL Server; SP21-05 (complete): SQLite; SP21-06 (start): MySQL connector | SQL Server, SQLite, MySQL |
| **Day 6** | SP21-06 (complete): MySQL; SP21-07 (start): Connection Pool Manager — metrics, config schema | MySQL, Pooling |
| **Day 7** | SP21-07 (complete): Pool Manager; SP21-08: Health check queries across all DBs | Pooling, Health |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP21-09, SP21-10: Retry logic, exponential backoff, jitter, circuit breaker pattern | Resilience |
| **Day 9** | SP21-11 (complete): Query logging, slow-query detection; SP21-12 (start): Vault KV v2 integration | Observability, Security |
| **Day 10** | SP21-12 (complete), SP21-13: Vault dynamic secrets for PostgreSQL | Security |
| **Day 11** | SP21-14: Credential caching; SP21-15 (start): DB Health Dashboard — layout, data binding | Security, Dashboard |
| **Day 12** | SP21-15 (complete): All dashboard panels; SP21-16: WebSocket real-time push | Dashboard |
| **Day 13** | SP21-17, SP21-18, SP21-19, SP21-20: All testing — unit, integration, Vault | Testing |
| **Day 14** | SP21-21: Performance benchmarks; SP21-22, SP21-23, SP21-24: Documentation; Final bug fixes | Testing, Docs |

---

## 15. Notes

1. **PostgreSQL is the primary database** for Narad's operational data. Invest extra effort in connection pooling, replication handling, and Vault dynamic secrets integration for PostgreSQL.

2. **Redis is used for caching and pub/sub**, not as a primary data store. The Redis connector must prioritize low-latency operations and support pipeline for batch commands.

3. **SQLite is for edge/agent-local storage** where a full database server is impractical. The connector should be self-contained (pure Go) and handle WAL checkpointing gracefully.

4. **SQL Server and MySQL are enterprise support connectors** — they provide compatibility for organizations already invested in these databases but are not the primary development targets.

5. **All database passwords must be rotated every 30 days** minimum. The Vault credential provider must support forced rotation events triggered by the security platform.

6. **Connection pool metrics** must be exported to Prometheus via the existing metrics infrastructure from Sprint 23.

7. **The DB Health Dashboard** should be equally accessible from the NCC Web Console and as an embeddable Grafana panel using the same Prometheus metrics.

8. **Circuit breaker states** should be logged at WARN level when opening and INFO level when closing, with detailed context about the database instance and failure reason.

9. **All connectors must implement context.Context propagation** so that upstream cancellation and deadlines are respected (e.g., HTTP request timeout → DB query timeout).

10. **SQL injection prevention**: All connectors must use parameterized queries exclusively. Raw string concatenation for SQL is forbidden and will be rejected in code review.
