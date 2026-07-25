# Sprint 30 - Release Candidate

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 30 |
| **Phase** | Phase 6 - Release & Stabilization |
| **Sprint Name** | Release Candidate — Full Regression, Performance Benchmark, Security Audit, Documentation Freeze, Production Readiness |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 198 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 30 is the **final sprint** of the Narad v1.0 development cycle. It is the Release Candidate stabilization sprint where the entire Narad platform undergoes exhaustive regression testing, rigorous performance benchmarking, a complete third-party security audit, a documentation freeze and comprehensive review, and a formal production readiness assessment. No new features are developed in this sprint — all effort is focused on bug fixing, hardening, optimization, validation, and release packaging.

Every component from all 29 preceding sprints is tested together as an integrated system. The sprint culminates in the production of the Narad v1.0 Release Candidate build, which — upon passing all exit criteria with 0 Critical and 0 High severity bugs — becomes the General Availability (GA) release.

This is an **"All Hands on Deck"** sprint. Every team member who contributed to Narad v1.0 participates in testing, bug fixing, documentation review, and release preparation. Concurrent work streams run in parallel: regression testing, performance benchmarking, security audit remediation, documentation review, and release packaging.

---

## 2. Objectives

- Execute a **Full Regression Test Suite** covering 100% of Narad's functional requirements across all 30 sprints, including automated and manual test cases.
- Conduct **Performance Benchmarking** against defined criteria for throughput, latency, resource utilization, and scalability across all components (NCC, Agent, Connectors, Database, Monitoring, Logging).
- Complete a **Third-Party Security Audit** including penetration testing (external firm), dependency vulnerability scan, SAST (Static Application Security Testing), DAST (Dynamic Application Security Testing), and secret scanning.
- Execute **Documentation Freeze** — final review, correction, and approval of all 100+ documentation artifacts produced across all sprints.
- Perform **Production Readiness Review** — formal review of deployment architecture, operational runbooks, monitoring coverage, alert coverage, backup/DR validation, and capacity planning.
- Create the **Release Package** — build artifacts (Docker images, binaries, Helm charts, Terraform modules), release notes, migration guide, and installation/upgrade scripts.
- Achieve the **Exit Criteria**: **0 Critical bugs, 0 High bugs**, all Medium bugs accepted or fixed, all performance benchmarks met, security audit with 0 Critical/High findings, and documentation 100% reviewed.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **All Previous Sprints (1-29)** | All | Every component must be code-complete and integrated before this sprint begins |
| **External Security Audit Firm** | — | Third-party penetration testing engagement must be scheduled and confirmed |
| **Performance Test Infrastructure** | — | Dedicated performance test environment matching production specs |
| **CI/CD Pipeline** | Sprint 14 | CI/CD must be capable of running full regression suite (parallel, distributed) |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Full Regression Test Report** — Comprehensive test execution report with pass/fail rates, coverage metrics, and bug inventory by severity.
- **Performance Benchmark Report** — Detailed performance analysis against all defined KPIs with comparison to baseline (Sprint 15 benchmarks) and recommendations.
- **Security Audit Report** — Third-party penetration test findings, dependency vulnerability report, SAST/DAST findings, secret scan results, and remediation evidence.
- **Documentation Review Report** — Complete inventory of all documentation artifacts with review status, corrections made, and final approval sign-off.
- **Production Readiness Assessment** — Formal Go/No-Go decision document covering deployment architecture, monitoring, alerting, backup/DR, capacity, and operational readiness.
- **Release Package** — Docker images (NCC, Agent, Web Console, Connectors), binary distributions (Linux amd64/arm64, Windows amd64, macOS amd64/arm64), Helm chart v1.0.0, Terraform modules v1.0.0, Docker Compose reference deployment, Kubernetes reference deployment manifests.
- **Release Notes v1.0.0** — Features summary, breaking changes, known issues, upgrade guide from beta, deprecation notices, acknowledgments.
- **v1.0.0 Git Tag** — Signed Git tag `v1.0.0` with release commit.

### 4.2 Documentation Deliverables (Finalized)
- Narad v1.0 Installation Guide (all deployment targets)
- Narad v1.0 Administrator Guide
- Narad v1.0 User Guide
- Narad v1.0 API Reference
- Narad v1.0 Architecture Overview
- Narad v1.0 Migration Guide (beta → v1.0)
- Narad v1.0 Security Whitepaper
- Narad v1.0 Performance Whitepaper

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP30-01** | Setup Release Candidate environment — deploy full Narad stack (NCC cluster, 10 agents, all connectors, Prometheus, Grafana, Loki, Vault) on production-equivalent infrastructure | DevOps | 8 | All previous sprints |
| **SP30-02** | Execute Automated Regression Suite (Part 1) — Core Platform: Agent lifecycle, NCC cluster, communication bus, WebSocket/Streaming | Testing | 8 | SP30-01 |
| **SP30-03** | Execute Automated Regression Suite (Part 2) — Security: mTLS, Vault integration, RBAC, audit policies, certificate lifecycle, secret rotation | Testing | 8 | SP30-01 |
| **SP30-04** | Execute Automated Regression Suite (Part 3) — Data & Integration: Database connectors (all 5 types), message brokers (Kafka, NATS, RabbitMQ), trading connectors (Kite, Angel One, XTS, FIX) | Testing | 8 | SP30-01 |
| **SP30-05** | Execute Automated Regression Suite (Part 4) — Observability: Monitoring engine (all metric collectors), logging platform (ingestion, search, audit trail), alert engine (all 6 channels), RCA engine | Testing | 8 | SP30-01 |
| **SP30-06** | Execute Automated Regression Suite (Part 5) — Intelligence & HA: AI Assistant (all modules), HA failover tests, DR procedure, multi-site deployment | Testing | 8 | SP30-01 |
| **SP30-07** | Execute Manual Regression Test Cases — 50 critical-path manual tests covering real-world trading workflows, UI interactions, and edge cases | Testing | 12 | SP30-01 |
| **SP30-08** | Triage and fix all Critical and High bugs discovered during regression testing | Development | 16 | SP30-02 through SP30-07 |
| **SP30-09** | Triage and fix/accept all Medium bugs discovered during regression testing | Development | 8 | SP30-02 through SP30-07 |
| **SP30-10** | Execute Performance Benchmark — NCC: API throughput (REST, gRPC), concurrent agent connections, leader election failover time, state replication throughput | Testing | 8 | SP30-01 |
| **SP30-11** | Execute Performance Benchmark — Agent: CPU/memory overhead, metric collection overhead, log ingestion throughput, strategy execution latency | Testing | 8 | SP30-01 |
| **SP30-12** | Execute Performance Benchmark — Database: connection pool saturation, query throughput per DB type, connection acquisition latency | Testing | 6 | SP30-01 |
| **SP30-13** | Execute Performance Benchmark — End-to-End: trading signal → order placement → execution report latency, alert firing → notification delivery latency, log generation → searchable latency | Testing | 6 | SP30-01 |
| **SP30-14** | Execute Scalability Test — scale from 10 to 100 agents, measure NCC resource usage growth (target: linear), agent reconnection storm test | Testing | 8 | SP30-01 |
| **SP30-15** | Execute Soak Test — 24-hour continuous operation under moderate load, monitor for memory leaks, goroutine leaks, file descriptor leaks, and metric drift | Testing | 6 | SP30-01 |
| **SP30-16** | Optimize performance bottlenecks identified in benchmarks (target: all benchmarks within 10% of baseline) | Development | 8 | SP30-10 through SP30-15 |
| **SP30-17** | Execute Dependency Vulnerability Scan — run `govulncheck` on all Go modules, Trivy scan on all Docker images, Snyk scan on all dependencies | Security | 4 | SP30-01 |
| **SP30-18** | Execute SAST (Static Application Security Testing) — run gosec, Semgrep, and SonarQube on all source code; remediate Critical/High findings | Security | 8 | SP30-01 |
| **SP30-19** | Execute DAST (Dynamic Application Security Testing) — run OWASP ZAP active scan against running RC deployment; remediate Critical/High findings | Security | 8 | SP30-01 |
| **SP30-20** | Execute Secret Scan — run TruffleHog and GitLeaks across entire Git history, all configuration files, and documentation; remove any found secrets and rotate compromised credentials | Security | 6 | SP30-01 |
| **SP30-21** | Execute Third-Party Penetration Test — coordinate with external security firm, provide access to RC environment, receive findings report, remediate Critical/High findings | Security | 12 | SP30-01 |
| **SP30-22** | Remediate all security findings — fix Critical and High findings from all security scans (SAST, DAST, dependency, secret, pen test) | Development | 12 | SP30-17 through SP30-21 |
| **SP30-23** | Documentation Freeze — lock all documentation repositories, execute final review pass on all ~100 documents (architecture, API, user guides, admin guides, runbooks, setup guides) | Documentation | 12 | All previous documentation |
| **SP30-24** | Documentation Corrections — fix all errors, inconsistencies, outdated screenshots, broken links, and formatting issues found during review | Documentation | 10 | SP30-23 |
| **SP30-25** | Documentation Sign-Off — obtain formal approval signatures from Engineering Lead, Product Manager, and Tech Writer for all documentation | Documentation | 4 | SP30-24 |
| **SP30-26** | Production Readiness Review — Deployment Architecture: review NCC HA topology, agent deployment strategy, network architecture, load balancer config | Architecture | 6 | SP30-01 |
| **SP30-27** | Production Readiness Review — Monitoring & Alerting: verify all critical metrics have dashboards, all failure modes have alerts, alert routing to correct teams | Operations | 6 | SP30-01 |
| **SP30-28** | Production Readiness Review — Backup & DR: execute full DR drill (live), verify RPO < 1 second, RTO < 5 minutes single-site, RTO < 15 minutes multi-site | Operations | 8 | SP30-01 |
| **SP30-29** | Production Readiness Review — Capacity Planning: document resource requirements per component (CPU, RAM, disk, network), scaling limits, horizontal scaling guidelines | Architecture | 4 | SP30-10 through SP30-15 |
| **SP30-30** | Production Readiness Review — Operational Runbooks: verify runbooks exist for all known failure modes, validate runbook steps in RC environment, timebox each procedure | Operations | 6 | SP30-01 |
| **SP30-31** | Create Release Package — build final Docker images (NCC, Agent, Web Console, Connectors) with v1.0.0 tags, push to container registry | DevOps | 6 | All fixes applied |
| **SP30-32** | Create Release Package — build binary distributions (Linux amd64/arm64, Windows amd64, macOS amd64/arm64), sign with GPG, generate checksums (SHA256) | DevOps | 6 | All fixes applied |
| **SP30-33** | Create Release Package — finalize Helm chart v1.0.0 (values validation, upgrade testing from beta), publish to Helm repository | DevOps | 6 | All fixes applied |
| **SP30-34** | Create Release Package — finalize Terraform modules v1.0.0 (AWS, GCP, Azure), validate with `terraform plan` on all 3 clouds | DevOps | 6 | All fixes applied |
| **SP30-35** | Write Release Notes — features list, breaking changes (from beta), known issues (with workarounds), deprecation notices, migration instructions, acknowledgments | Documentation | 6 | All fixes applied |
| **SP30-36** | Create v1.0.0 Git Tag — merge all RC branches, create signed tag, verify tag on clean checkout, verify build from tag | DevOps | 2 | SP30-31 through SP30-35 |
| **SP30-37** | Smoke Test Release Package — deploy from Docker images, Helm chart, and binaries in a clean environment; run 100 core API smoke tests | Testing | 4 | SP30-36 |
| **SP30-38** | Final Go/No-Go Meeting — present all test results, bug inventory, security findings, performance benchmarks, documentation review, production readiness; make Go/No-Go decision | Management | 2 | All tasks |

---

## 6. Detailed Regression Test Plan

### 6.1 Automated Regression Suite (Parts 1-5)

#### Part 1: Core Platform (SP30-02)
| Test Area | Test Count | Key Test Cases |
|---|---|---|
| Agent Lifecycle | 15 | Register, deregister, heartbeat, status update, graceful shutdown, forced kill recovery, agent reconnect after NCC restart |
| NCC Cluster | 12 | Bootstrap, join, leader election, leader transfer, follower removal, snapshot/restore, WAL replay, cluster status API |
| Communication Bus | 10 | gRPC unary, gRPC streaming, HTTP REST, WebSocket connect, message serialization, timeout, retry, circuit breaker |
| WebSocket/Streaming | 8 | Connect, subscribe, receive, unsubscribe, disconnect, reconnect, backpressure, large message (>1MB) |
| NCC Web Console | 12 | Login, dashboard load, navigation, settings CRUD, responsive layout, session timeout, concurrent sessions |
| **Total Part 1** | **57** | |

#### Part 2: Security (SP30-03)
| Test Area | Test Count | Key Test Cases |
|---|---|---|
| mTLS | 10 | Valid cert handshake, expired cert rejection, wrong CA rejection, cert renewal without disruption, CRL check, OCSP validation |
| Vault Integration | 8 | AppRole login, token renewal, PKI cert issue, KV v2 read/write, Transit encrypt/decrypt, Vault unavailability fallback |
| RBAC | 12 | Role CRUD, permission assignment, resource access (allow/deny), role hierarchy inheritance, permission change propagation, token revocation |
| Audit Policies | 6 | Policy evaluation (allow/deny), violation logging, anomaly detection, policy CRUD API |
| Certificate Lifecycle | 8 | Issue cert, automatic renewal, manual renewal, revocation, expiry alert, expiry prevention (renew before expiry), CA rotation |
| Secret Rotation | 8 | DB password rotation (zero-downtime), API key rotation, encryption key rotation, rotation failure rollback, rotation schedule management |
| **Total Part 2** | **52** | |

#### Part 3: Data & Integration (SP30-04)
| Test Area | Test Count | Key Test Cases |
|---|---|---|
| PostgreSQL Connector | 8 | Connect, CRUD, transaction, connection pool, prepared stmt, health check, replication failover, copy protocol |
| Redis Connector | 6 | Connect (standalone/sentinel/cluster), SET/GET, pipeline, pub/sub, health check, cluster failover |
| SQL Server Connector | 6 | Connect, CRUD, transaction, connection pool, health check, Always On failover |
| SQLite Connector | 4 | Connect (file/memory), CRUD, WAL mode, concurrent read, busy timeout |
| MySQL Connector | 6 | Connect, CRUD, transaction, connection pool, health check, TLS |
| Kafka Connector | 8 | Producer, consumer (group), exactly-once, schema registry, consumer rebalance, topic auto-create, offset reset |
| NATS Connector | 6 | Pub-sub, request-reply, JetStream publish, durable consumer, stream management, KV store |
| RabbitMQ Connector | 6 | Exchange/queue declare, publish/consume, DLQ, publisher confirm, consumer recovery, topology validation |
| Trading Connectors | 12 | Auth, order place/modify/cancel, position fetch, market data stream, reconnect, rate limit handling (mock servers) |
| **Total Part 3** | **62** | |

#### Part 4: Observability (SP30-05)
| Test Area | Test Count | Key Test Cases |
|---|---|---|
| Monitoring — System Metrics | 12 | CPU collection, RAM collection, Disk I/O, Disk Space, Network Throughput, Network Latency, Bandwidth (Linux + Windows + macOS) |
| Monitoring — Custom Metrics | 8 | Strategy P&L, agent health, connector metrics, DB pool stats, log ingestion rate, alert state, custom metric expression eval |
| Monitoring — Prometheus | 6 | Config generator, /metrics endpoint, scrape verification, metric type validation, hot-reload, Pushgateway |
| Monitoring — Grafana | 10 | All 6 dashboards load, data rendering, time range, variable filters, alert state panel, annotation queries |
| Logging — Ingestion | 8 | Agent buffer → NCC aggregator → Loki, backpressure, disk spillover, sampling, trace propagation |
| Logging — Search | 8 | Full-text search, field filter, time range, pagination, regex search, saved search, export (JSON/CSV) |
| Logging — Audit Trail | 6 | Event write, query by actor/action/time, hash chain verification, tamper detection |
| Alert Engine | 10 | Rule evaluation, Prometheus trigger, log alert trigger, dedup within window, grouping, suppression, flapping detection |
| Alert Channels | 12 | Email (SMTP + SendGrid, HTML + attachments), WhatsApp (template, media), Telegram (formatting + keyboard), Slack (Block Kit + threading), Teams (Adaptive Cards), SMS (Twilio + fallback) |
| RCA Engine | 8 | Incident correlation, timeline reconstruction, Five Whys, dependency impact, suggested fixes, PDF report generation |
| **Total Part 4** | **88** | |

#### Part 5: Intelligence & HA (SP30-06)
| Test Area | Test Count | Key Test Cases |
|---|---|---|
| AI — LLM Providers | 6 | OpenAI chat/stream, Anthropic chat/stream, Ollama chat/stream, fallback chain, token counting, cost tracking |
| AI — RAG | 6 | Document ingestion, chunking, embedding generation, semantic search, hybrid search, source citation |
| AI — Modules | 8 | Log analysis, RCA assistance, KB search, health analysis, NL query parsing, contextual suggestions, feedback system |
| AI — Chat UI | 6 | Stream rendering, markdown, code blocks, suggested follow-ups, conversation history, error states |
| HA — Cluster | 10 | Leader kill, leader partition, follower kill, follower partition, split-brain prevention, quorum loss, rejoin after crash |
| HA — Agent Connection | 6 | Multi-NCC connect, leader discovery, reconnect on failover, request buffering, write forwarding, stale read |
| HA — Tunnel | 4 | Primary tunnel establish, backup tunnel establish, primary failover, fallback to primary |
| HA — Multi-Site | 6 | Cross-site deployment, WAN-optimized transport, site failover, DNS update, site recovery, site read affinity |
| DR Procedure | 4 | Backup (full + WAL), restore, DR drill execution, post-DR validation |
| **Total Part 5** | **56** | |

#### Automated Regression Suite Totals
| Part | Area | Test Count |
|---|---|---|
| Part 1 | Core Platform | 57 |
| Part 2 | Security | 52 |
| Part 3 | Data & Integration | 62 |
| Part 4 | Observability | 88 |
| Part 5 | Intelligence & HA | 56 |
| **Total** | | **315 automated tests** |

### 6.2 Manual Regression Test Cases (SP30-07 — 50 tests)
| # | Test Case | Priority | Est. Time (min) |
|---|---|---|---|
| M01 | End-to-end: Deploy strategy → receive signal → place order → execution report → update P&L | Critical | 30 |
| M02 | End-to-end: Agent failure during active trading → failover to HA → trading resumes | Critical | 30 |
| M03 | End-to-end: NCC leader failure during active trading → new leader → agents reconnect → no order loss | Critical | 30 |
| M04 | End-to-end: Full site failure → cross-site DR → trading resumes in secondary site | Critical | 30 |
| M05 | UI: Dashboard loads with 50 agents, all widgets render within 3 seconds | High | 15 |
| M06 | UI: Real-time monitoring dashboard shows live CPU/RAM updates (verify <5s lag) | High | 10 |
| M07 | UI: Log viewer — search, filter, tail, export 10K logs | High | 15 |
| M08 | UI: Alert dashboard — create rule, receive alert, acknowledge, observe resolution | High | 20 |
| M09 | UI: RCA dashboard — trigger incident, view timeline, view Five Whys, download PDF report | High | 20 |
| M10 | UI: AI Assistant — send 10 queries spanning all modules, verify response quality | High | 30 |
| M11 | UI: Connector marketplace — browse, install Zerodha connector, configure, start, verify data flow | High | 20 |
| M12 | UI: Security dashboard — view cert inventory, trigger rotation, view mTLS map | High | 15 |
| M13 | UI: HA dashboard — kill follower, observe dashboard update with new status | High | 15 |
| M14 | UI: DB Health dashboard — verify connection pool metrics for PostgreSQL and Redis | High | 10 |
| M15 | UX: Complete new user onboarding flow (login, setup agent, deploy strategy, view P&L) | Critical | 45 |
| M16 | API: REST API — execute all documented endpoints, verify response schema, error codes | High | 60 |
| M17 | API: gRPC API — execute all documented RPCs, verify streaming, error handling | High | 45 |
| M18 | API: WebSocket API — connect, subscribe metrics, verify push, disconnect, reconnect | High | 20 |
| M19 | Multi-tenancy: Create 2 users with different roles, verify role isolation | High | 20 |
| M20 | Concurrency: 10 users simultaneously placing orders, verify no race conditions | High | 20 |
| M21 | Data integrity: Kill agent mid-order, verify order state consistency after reconnect | Critical | 20 |
| M22 | Certificate lifecycle: Wait for cert near-expiry, verify auto-renewal, verify service continuity | High | 30 |
| M23 | Secret rotation: Trigger DB password rotation, verify zero-downtime, verify new connections use new password | High | 20 |
| M24 | Log sampling: Generate 100K log entries/sec, verify sampling kicks in, verify no log loss | Medium | 15 |
| M25 | Alert dedup: Trigger same alert 50 times in 5 minutes, verify only 1 notification sent | High | 15 |
| M26 | Alert escalation: Fire alert, wait for escalation levels to trigger, verify notifications to each level | High | 20 |
| M27 | Backup/Restore: Execute full cluster backup, destroy cluster, restore, verify state | Critical | 45 |
| M28 | Upgrade test: Deploy beta build, upgrade to RC build, verify state preserved | Critical | 30 |
| M29 | Cross-platform: Deploy agent on Linux, Windows, macOS; verify all collectors work | High | 30 |
| M30 | Network latency: Simulate 200ms WAN latency, verify cluster stability, verify agent reconnection | High | 20 |
| M31 | Disk full: Fill agent disk to 95%, verify log spillover to NCC, verify graceful degradation | Medium | 20 |
| M32 | Graceful shutdown: Send SIGTERM to all components, verify clean shutdown, no data loss | High | 15 |
| M33 | Configuration validation: Apply invalid config, verify rejection with clear error message | Medium | 10 |
| M34 | Rate limiting: Exceed API rate limit, verify 429 response, verify rate limit reset | Medium | 10 |
| M35 | Database failover: Kill PostgreSQL primary, verify connection pool fails over to replica | High | 20 |
| M36 | Redis failover: Kill Redis primary, verify sentinel failover, verify connector reconnects | High | 20 |
| M37 | Kafka broker failure: Kill 1 of 3 Kafka brokers, verify connector continues, verify no message loss | High | 20 |
| M38 | Vault unavailability: Stop Vault, verify all components continue with cached credentials, verify alert fires | High | 20 |
| M39 | Prometheus unavailability: Stop Prometheus, verify metrics buffer on NCC, verify no alert loss | Medium | 15 |
| M40 | Grafana unavailability: Stop Grafana, verify Web Console real-time dashboard still functions | Low | 10 |
| M41 | Large strategy deployment: Deploy strategy with 1000 instruments, verify agent performance | Medium | 15 |
| M42 | Bulk order: Place 100 orders simultaneously, verify all executed, verify order sequencing | High | 15 |
| M43 | Long-running operation: Run soak test for 24h, verify no resource leaks, verify consistent performance | Critical | 1440 |
| M44 | Timezone handling: Deploy agents across timezones (UTC, IST, EST), verify timestamps consistent (all UTC) | Medium | 15 |
| M45 | Unicode support: Create strategy with unicode name, send alert with unicode message, verify all channels | Medium | 15 |
| M46 | Mobile responsiveness: Open Web Console on mobile viewport, verify layout adapts, verify usability | Low | 15 |
| M47 | Accessibility: Run axe-core accessibility scan on Web Console, verify no critical violations | Low | 15 |
| M48 | Browser compatibility: Test Web Console on Chrome, Firefox, Safari, Edge (latest versions) | Medium | 20 |
| M49 | Documentation accuracy: Pick 10 random documented API endpoints, execute, verify response matches docs | High | 30 |
| M50 | Release package: Install via Docker Compose, Helm chart, and binaries; verify all 3 methods | Critical | 45 |

---

## 7. Performance Benchmark Criteria

### 7.1 NCC Benchmarks

| Metric | Target | Measurement Method |
|---|---|---|
| **REST API throughput** | ≥ 10,000 requests/second (single NCC) | Vegeta: `GET /api/v1/status` with 100 concurrent connections |
| **gRPC throughput** | ≥ 50,000 unary calls/second (single NCC) | ghz load tester |
| **Concurrent agent connections** | ≥ 500 agents per NCC (stable, heartbeat < 1% missed) | Simulated agents connecting with heartbeat |
| **Leader election failover** | < 5 seconds (leader kill → new leader + agents reconnected) | Chaos test: SIGKILL leader, measure time to cluster healthy |
| **State replication throughput** | ≥ 1,000 state changes/second through Raft (3-node cluster, local) | Write 10,000 state changes, measure replication lag |
| **Memory usage (idle, 50 agents)** | < 512 MB | `runtime.ReadMemStats` after 5-minute stable state |
| **CPU usage (idle, 50 agents)** | < 5% of 4 vCPUs | `/proc/stat` or equivalent |
| **Startup time** | < 10 seconds (cold start, including Raft log replay) | Measure from process start to `/api/v1/health/ready` returning 200 |

### 7.2 Agent Benchmarks

| Metric | Target | Measurement Method |
|---|---|---|
| **CPU overhead (idle)** | < 2% of 1 vCPU | Agent process CPU% over 5 minutes idle |
| **CPU overhead (with metrics)** | < 3% of 1 vCPU (additional) | CPU% delta with metrics enabled vs. disabled |
| **Memory usage (idle)** | < 128 MB | RSS after 5-minute stable state |
| **Metric collection overhead** | < 50 MB memory, < 3% CPU | CPU/Memory delta with collectors enabled |
| **Log ingestion throughput** | ≥ 10,000 log entries/second (agent → NCC) | Generate logs, measure NCC ingestion rate |
| **Strategy execution latency** | < 10 ms (p99, signal → order request) | Instrument strategy execution pipeline |
| **gRPC reconnection** | < 5 seconds (to new NCC leader after failover) | Kill NCC leader, measure agent reconnect time |

### 7.3 Database Benchmarks

| Metric | Target (PostgreSQL) | Target (Redis) | Measurement Method |
|---|---|---|---|
| **Connection acquisition (pool hit)** | < 1 ms | < 1 ms | Instrument connection pool `Get()` |
| **Connection acquisition (pool miss)** | < 30 ms | < 20 ms | Pool exhausted, measure new connection time |
| **Simple query (pooled)** | < 5 ms (p95) | < 2 ms (p95) | `SELECT 1` / `PING` with instrumentation |
| **Bulk insert (1000 rows)** | < 500 ms | N/A | COPY protocol 1000 rows |
| **Concurrent connections** | 100 stable connections | 1000 stable connections | Gradual ramp-up, measure stability |

### 7.4 End-to-End Benchmarks

| Metric | Target | Measurement Method |
|---|---|---|
| **Trading signal → order placement latency** | < 50 ms (p99, local) | Instrument full pipeline: Connector → Strategy → Order API |
| **Alert firing → first notification delivery** | < 5 seconds (p95) | Fire alert, measure time to notification received (all channels) |
| **Log generation → searchable in Loki** | < 5 seconds (p95) | Generate log, poll search API until found |
| **Web Console dashboard load** | < 3 seconds (p95, cold load) | Lighthouse / WebPageTest on dashboard URL |
| **Web Console API response** | < 200 ms (p95) | Instrument HTTP middleware for all API routes |

### 7.5 Scalability Benchmarks

| Metric | Target | Measurement Method |
|---|---|---|
| **NCC resource growth (agents: 10 → 100)** | < linear growth (CPU, RAM, connections) | Measure at 10, 50, 100 agents; fit linear regression |
| **Agent reconnection storm (100 agents)** | All 100 agents reconnect < 15 seconds | Kill NCC leader, measure time until all agents reconnected to new leader |
| **Concurrent strategy executions (100 strategies)** | Throughput degradation < 20% vs. 1 strategy | Run 1 strategy, measure; run 100 strategies, compare |

---

## 8. Security Audit Scope

### 8.1 Internal Security Scans

| Scan Type | Tool | Scope | Target Result |
|---|---|---|---|
| **Dependency Vulnerability** | `govulncheck`, Trivy, Snyk | All Go modules, all Docker images (base + app), all npm packages (frontend) | 0 Critical, 0 High CVEs |
| **SAST (Static Analysis)** | gosec, Semgrep, SonarQube | All Go source code (NCC, Agent, Connectors), all TypeScript (Web Console) | 0 Critical, 0 High findings |
| **DAST (Dynamic Analysis)** | OWASP ZAP (active scan) | Running RC deployment: Web Console API, gRPC endpoints, WebSocket endpoints | 0 Critical, 0 High findings |
| **Secret Scanning** | TruffleHog, GitLeaks | Entire Git history (all branches), configuration files, documentation, test fixtures | 0 confirmed secrets |
| **Container Scanning** | Trivy (filesystem + image) | All Docker images (NCC, Agent, Web Console, Connectors) | 0 Critical, 0 High CVEs |
| **License Compliance** | FOSSA / `go-licenses` | All Go and npm dependencies | No GPL/AGPL in core distribution; all licenses documented |

### 8.2 Third-Party Penetration Test
| Area | Scope | Duration |
|---|---|---|
| **Network Penetration** | External network scan, internal network segmentation test, MITM resistance, TLS configuration audit | 2 days |
| **Application Penetration** | Web Console (OWASP Top 10), gRPC API, WebSocket API, authentication bypass, authorization bypass, injection attacks | 3 days |
| **Infrastructure Penetration** | Vault security, Kubernetes/container escape, cloud IAM review (if applicable) | 1 day |
| **Social Engineering** | Phishing simulation against development team (optional, out of scope for this sprint) | — |
| **Report & Remediation** | Findings report delivery, remediation verification | 2 days |

### 8.3 Security Acceptance Criteria
| Finding Severity | Action Required |
|---|---|
| Critical | Must be fixed before release. Re-scan to verify fix. |
| High | Must be fixed before release. Re-scan to verify fix. |
| Medium | Must be fixed or formally accepted with risk justification by Security Lead. |
| Low | Document in known issues, fix in v1.1. |
| Informational | Acknowledged, no action required. |

---

## 9. Documentation Freeze Checklist

### 9.1 Document Inventory (100+ Artifacts)
| Category | Count | Documents |
|---|---|---|
| **Architecture** | 12 | System architecture, HA architecture, security architecture, data flow, component diagrams, deployment architecture, network architecture, multi-site architecture, DR architecture, monitoring architecture, logging architecture, AI architecture |
| **API Reference** | 8 | REST API reference, gRPC API reference, WebSocket API reference, Connector SDK API, Custom Metric API, Alert Engine API, RCA Engine API, AI Assistant API |
| **User Guides** | 15 | Getting started, dashboard guide, strategy creation, backtesting, live trading, alert configuration, log viewer, RCA dashboard, AI assistant, connector marketplace, security dashboard, mobile access, notifications, user profile, keyboard shortcuts |
| **Admin Guides** | 15 | Installation (Docker, K8s, binary), configuration reference, NCC cluster setup, agent deployment, connector setup, database setup, Vault setup, Prometheus/Grafana/Loki setup, mTLS configuration, RBAC management, backup/DR setup, multi-site setup, upgrade guide, troubleshooting, performance tuning |
| **Connector Guides** | 10 | FIX protocol, XTS, Zerodha Kite, Angel One, TradingView webhook, Kafka, NATS, RabbitMQ, connector SDK developer guide, connector publishing guide |
| **Security** | 8 | Security whitepaper, threat model, mTLS guide, Vault integration guide, certificate management, secret rotation, audit policy guide, penetration testing guide |
| **Runbooks** | 20 | Agent down, NCC down, database failover, Redis failover, Kafka broker down, Vault unavailable, Prometheus unavailable, Loki unavailable, disk full, OOM kill, high CPU, high latency, cert expiry, secret rotation failure, alert storm, trading halted, P&L anomaly, connector disconnected, backup failure, DR failover |
| **Development** | 8 | Contributing guide, code style, testing guide, release process, changelog, local development setup, CI/CD pipeline docs, architecture decision records (ADRs) |
| **Meta** | 4 | README, LICENSE, CHANGELOG, release notes template |
| **Total** | **~100** | |

### 9.2 Review Checklist Per Document
- [ ] Technical accuracy — all commands, configurations, and procedures tested in RC environment
- [ ] Completeness — no missing sections, all parameters documented
- [ ] Clarity — readable by target audience (developer, admin, user)
- [ ] Screenshots — up-to-date, correct resolution, annotated where needed
- [ ] Code samples — compile/run correctly, well-formatted
- [ ] Links — all internal cross-references working, all external URLs accessible
- [ ] Formatting — consistent heading hierarchy, proper table formatting, correct code block language tags
- [ ] Spell check — no typos or grammatical errors
- [ ] Version — "Narad v1.0" referenced consistently
- [ ] Review sign-off by Engineering Lead or Tech Writer

---

## 10. Production Readiness Review Criteria

### 10.1 Deployment Architecture
- [ ] NCC cluster deployment documented for 3-node and 5-node configurations
- [ ] Agent deployment automated (Ansible/Terraform) for Linux, manual for Windows/macOS
- [ ] Load balancer configuration for NCC (HAProxy/Nginx/K8s Service) documented
- [ ] Network requirements (ports, protocols, bandwidth) documented
- [ ] TLS certificate provisioning automated via Vault PKI
- [ ] DNS and service discovery configuration documented
- [ ] Firewall rules template provided

### 10.2 Monitoring & Alerting
- [ ] All components emit health metrics to Prometheus
- [ ] Critical metrics have Grafana dashboards (confirmed all 6 dashboards functional)
- [ ] All known failure modes have alert rules in Alert Engine
- [ ] Alert routing matrix (which alert → which team → which channel) defined and tested
- [ ] On-call schedule configured and tested in Alert Engine
- [ ] Alert escalation policies tested end-to-end

### 10.3 Backup & Disaster Recovery
- [ ] Full DR drill successfully executed (live, in RC environment)
- [ ] RPO measured: < 1 second (Raft log commitment interval)
- [ ] RTO measured: < 5 minutes single-site, < 15 minutes multi-site
- [ ] Backup integrity verified: restore + validate state consistency
- [ ] Backup storage cost estimated for production data volumes
- [ ] DR procedure documented, timeboxed, and validated

### 10.4 Capacity Planning
- [ ] Resource requirements documented per component:
  - NCC: 4 vCPU, 8 GB RAM, 100 GB SSD (per node, up to 500 agents)
  - Agent: 1 vCPU, 512 MB RAM, 10 GB disk (per agent, up to 50 strategies)
  - Web Console: 2 vCPU, 4 GB RAM (per instance, up to 50 concurrent users)
  - Prometheus: 4 vCPU, 16 GB RAM, 500 GB SSD (up to 500 agents, 30-day retention)
  - Grafana: 2 vCPU, 4 GB RAM
  - Loki: 4 vCPU, 8 GB RAM, 1 TB SSD (up to 100K logs/sec, 30-day retention)
  - Vault: 2 vCPU, 4 GB RAM, 50 GB SSD
  - PostgreSQL: 4 vCPU, 16 GB RAM, 500 GB SSD
- [ ] Horizontal scaling limits documented
- [ ] Maximum tested scale documented (500 agents, 100 strategies, 50 concurrent users)
- [ ] Cost estimation for production deployment provided

### 10.5 Operational Runbooks
- [ ] 20 runbooks validated against RC environment
- [ ] Each runbook timeboxed (estimated time to execute)
- [ ] Runbook steps executable by on-call engineer (no special access required)
- [ ] Escalation path defined for each runbook (when to escalate to next tier)

---

## 11. Release Packaging

### 11.1 Build Artifacts

| Artifact | Format | Target |
|---|---|---|
| **NCC** | Docker image `narad/ncc:v1.0.0` | Container registry |
| **Agent** | Docker image `narad/agent:v1.0.0`, binaries (linux/amd64, linux/arm64, windows/amd64, darwin/amd64, darwin/arm64) | Container registry + GitHub Releases |
| **Web Console** | Docker image `narad/web-console:v1.0.0`, static files (tar.gz) | Container registry + GitHub Releases |
| **Connectors** | Docker images per connector (`narad/connector-kite:v1.0.0`, etc.) | Container registry |
| **Helm Chart** | `narad-1.0.0.tgz` | Helm repository |
| **Terraform Modules** | `narad/aws`, `narad/gcp`, `narad/azure` | Terraform Registry |
| **Docker Compose** | `docker-compose.yml` (single-node, production reference) | GitHub Releases |
| **K8s Manifests** | `kubernetes/` directory with all resources | GitHub Releases |

### 11.2 Release Checklist
- [ ] All Docker images built and pushed with v1.0.0 tag
- [ ] All Docker images scanned and free of Critical/High CVEs
- [ ] All binaries cross-compiled, GPG-signed, and uploaded with SHA256 checksums
- [ ] Helm chart packaged, versioned, and uploaded to repository
- [ ] Helm chart test: `helm install narad ./narad` succeeds on clean K8s cluster
- [ ] Terraform modules validated: `terraform plan` succeeds on all 3 clouds
- [ ] Docker Compose: `docker compose up` succeeds on clean Docker host
- [ ] Release notes published
- [ ] Changelog updated with all changes since last beta release
- [ ] Breaking changes documented with migration instructions
- [ ] Known issues documented with workarounds
- [ ] Git tag `v1.0.0` created and signed
- [ ] Release published on GitHub Releases

---

## 12. Exit Criteria (MANDATORY)

| # | Criterion | Target | Status |
|---|---|---|---|
| 1 | Critical Bugs | **0** | Must be zero |
| 2 | High Bugs | **0** | Must be zero |
| 3 | Medium Bugs | All fixed or formally accepted with risk justification | Acceptance required |
| 4 | Low Bugs | All documented in known issues | Documentation required |
| 5 | Automated Regression Tests | 315/315 passing (100%) | Must pass |
| 6 | Manual Regression Tests | 50/50 passing (100%) | Must pass |
| 7 | Test Coverage (code) | ≥ 85% overall (all components) | Must meet |
| 8 | Performance Benchmarks | All targets met (Section 7) | Must meet |
| 9 | Security Audit — Internal | 0 Critical, 0 High findings | Must be zero |
| 10 | Security Audit — Third-Party | 0 Critical, 0 High findings | Must be zero |
| 11 | Secret Scan | 0 confirmed secrets in code/repo | Must be zero |
| 12 | Dependency Vulnerabilities | 0 Critical, 0 High CVEs | Must be zero |
| 13 | Container Vulnerabilities | 0 Critical, 0 High CVEs | Must be zero |
| 14 | Documentation Review | 100% of documents reviewed and approved | Must complete |
| 15 | Documentation Accuracy | 10 random procedures tested, all correct | Must verify |
| 16 | DR Drill | RPO < 1s, RTO < 5m (single-site) confirmed | Must meet |
| 17 | HA Failover | < 5s leader failover confirmed | Must meet |
| 18 | Soak Test | 24h continuous operation, no resource leaks, no crashes | Must pass |
| 19 | Release Smoke Test | Deploy from released artifacts, 100 API tests pass | Must pass |
| 20 | Production Readiness Review | All 5 review areas (Section 10) approved | Must approve |
| 21 | Go/No-Go Decision | Formal sign-off by Engineering Lead, Product Manager, Security Lead | Must obtain |

---

## 13. Team Composition (All Hands on Deck)

| Role | Count | Sprint 30 Responsibilities |
|---|---|---|
| **Engineering Lead** | 1 | Overall coordination, Go/No-Go decision, production readiness review |
| **Backend Developers** | 6 | Bug fixing (Critical/High priority), performance optimization, log/RCA analysis for failed tests |
| **Frontend Developers** | 2 | UI bug fixing, accessibility fixes, browser compatibility, dashboard load optimization |
| **QA Engineers** | 3 | Regression test execution (automated + manual), bug triage, performance benchmarking, soak test |
| **Security Engineers** | 2 | Security scans (SAST/DAST/dependency/secret), penetration test coordination, finding remediation |
| **DevOps / SRE** | 2 | RC environment management, release packaging, DR drill, deployment validation, CI/CD pipeline |
| **Technical Writers** | 2 | Documentation review, corrections, sign-off, release notes, migration guide |
| **Product Manager** | 1 | Feature completeness verification, Go/No-Go vote, stakeholder communication |
| **Security Lead** | 1 | Security audit oversight, vulnerability risk assessment, Go/No-Go vote |
| **Total** | **20** | Full team, all squads |

---

## 14. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R30-01** | Critical bugs discovered late in sprint, insufficient time to fix | Medium | Critical | Freeze feature development before sprint starts. Dedicate 6 developers to bug fixing. If Critical bugs remain at Day 12, extend sprint by 1 week. |
| **R30-02** | Performance benchmarks failing targets, requiring architecture changes | Medium | Critical | Start benchmarks on Day 1. Run incremental benchmarks during development. Maintain performance budget from Sprint 15. Have rollback plan if optimization fails. |
| **R30-03** | Third-party penetration test finding Critical vulnerabilities | Medium | Critical | Schedule pen test for Days 3-6. Reserve Days 7-9 for remediation. Have security engineers on standby. Accept risk for Low severity findings only. |
| **R30-04** | Documentation review reveals major gaps requiring rewrites | Medium | High | Start documentation freeze review on Day 1 (parallel with testing). Prioritize critical docs (Installation, Configuration, API Reference). Triage: fix critical, accept low-impact gaps for v1.1. |
| **R30-05** | DR drill fails — RTO target not met | Low | High | Practice DR drill in pre-RC environment before Sprint 30. Automate recovery steps. If target cannot be met, document as known limitation and plan fix for v1.1. |
| **R30-06** | Soak test reveals memory leak or resource exhaustion | Medium | High | Run 24-hour soak test early (Days 1-2). If leak found, use profiler (pprof) to identify root cause. Fix before Day 8. Re-run soak test after fix. |
| **R30-07** | Release package issues — build failures, signing issues, registry push failures | Low | Medium | Dry-run release packaging in pre-RC. Automate build pipeline. Have rollback to previous working build. Reserve Day 13 for packaging troubleshooting. |
| **R30-08** | Team burnout from extended crunch time | High | Medium | Enforce no overtime beyond 10h/day. Rotate on-call for overnight tests. Provide meals and breaks. Celebrate milestones throughout the sprint. |

---

## 15. Timeline (Day-by-Day Breakdown)

### Week 1

| Day | Date | Morning (4h) | Afternoon (4h) | Overnight |
|---|---|---|---|---|
| **Day 1** | — | **AM:** SP30-01 — Deploy RC environment (DevOps + SRE). SP30-17 — Start dependency scan (Security). SP30-23 — Documentation freeze begins (Tech Writers). | **PM:** SP30-02 — Automated regression Part 1 (QA). SP30-10 — Start NCC benchmarks (QA+SRE). SP30-18 — Start SAST scan (Security). | Soak Test (24h): SP30-15 starts. SAST scan runs overnight. |
| **Day 2** | — | **AM:** SP30-03 — Automated regression Part 2 (QA). SP30-08 — Triage Day 1 bugs, start fixes (Devs). SP30-24 — Documentation corrections start (Tech Writers). | **PM:** SP30-04 — Automated regression Part 3 (QA). SP30-11 — Agent benchmarks (QA). SP30-19 — Start DAST scan (Security). | Soak Test continues. DAST scan runs overnight. |
| **Day 3** | — | **AM:** SP30-05 — Automated regression Part 4 (QA). SP30-08 — Continue bug fixes (Devs). SP30-21 — Third-party pen test begins (Security). | **PM:** SP30-06 — Automated regression Part 5 (QA). SP30-12 — Database benchmarks (QA). SP30-20 — Secret scan (Security). | Soak Test ends (24h). Analyze soak test results. Pen test continues (Day 1 of 2). |
| **Day 4** | — | **AM:** SP30-07 — Manual regression tests M01-M25 (QA + Devs pair). SP30-08 — Critical/High bug fixes continue (Devs). SP30-22 — Remediate security findings from scans (Security+Devs). | **PM:** SP30-07 — Manual regression tests M26-M50 (QA + Devs). SP30-13 — End-to-end benchmarks (QA). Pen test continues (Day 2 of 2). | Pen test execution completes. |
| **Day 5** | — | **AM:** SP30-14 — Scalability test (QA+SRE). SP30-08 — All Critical bugs must be fixed by end of AM. SP30-22 — Security remediation continues. | **PM:** SP30-16 — Performance optimization based on benchmark results (Devs). SP30-25 — Documentation sign-off begins (Leads). SP30-21 — Pen test report received. | Re-run automated regression on fixed builds. |
| **Day 6** | — | **AM:** Bug fix verification — re-run all tests that failed earlier. SP30-09 — Medium bug triage: fix or accept (Devs). SP30-22 — Final security fixes. | **PM:** SP30-26 — Production Readiness: Deployment Architecture review (Architects). SP30-28 — DR Drill execution (SRE+QA). Performance benchmark re-run after optimizations. | DR Drill results analysis. |
| **Day 7** | — | **AM:** SP30-27 — Production Readiness: Monitoring & Alerting coverage review (SRE). SP30-29 — Capacity Planning documentation (Architects). | **PM:** SP30-30 — Production Readiness: Operational Runbooks validation (SRE+QA). All bugs triaged: 0 Critical, 0 High must be confirmed. Documentation review complete. | Weekend: Continue soak test if re-run needed. |

### Week 2

| Day | Date | Morning (4h) | Afternoon (4h) | Overnight |
|---|---|---|---|---|
| **Day 8** | — | **AM:** Final bug verification — all fixes validated. Re-run full automated regression (must be 315/315). All security findings verified fixed (re-scans clean). | **PM:** SP30-31 — Build final Docker images (DevOps). SP30-32 — Build binary distributions (DevOps). Documentation final corrections applied. | Overnight: Build pipeline runs. |
| **Day 9** | — | **AM:** SP30-33 — Finalize Helm chart, test upgrade (DevOps). SP30-34 — Finalize Terraform modules, validate (DevOps). SP30-35 — Write Release Notes (Tech Writers + PM). | **PM:** SP30-36 — Create v1.0.0 Git tag (DevOps). Production Readiness Review consolidation — prepare Go/No-Go presentation. Performance benchmark report finalized. | Smoke test environment prepared. |
| **Day 10** | — | **AM:** SP30-37 — Smoke Test Release Package — deploy from all 3 methods (Docker, Helm, binaries), run 100 API tests (QA). Final exit criteria checklist review. | **PM:** SP30-38 — Final Go/No-Go Meeting — present: regression results, bug inventory (0/0/0), performance benchmarks, security audit (0/0), DR drill result, production readiness. **VOTE: Go or No-Go.** | If Go: Release published, announcement drafted. If No-Go: Sprint extended by 1 week. |

---

## 16. Notes

1. **This is the final sprint.** There is no Sprint 31. If exit criteria are not met by Day 10, the sprint is extended by 1 week. The extension must be approved by the Engineering Lead and Product Manager.

2. **Bug severity definitions** for this sprint:
   - **Critical:** System crash, data loss, security breach, trading halted, data corruption.
   - **High:** Major feature broken, no workaround, significant performance regression, incorrect trading behavior.
   - **Medium:** Feature partially broken, workaround exists, UI glitch affecting usability, documentation inaccuracy.
   - **Low:** Cosmetic issue, minor UX inconvenience, typo in non-critical documentation.

3. **The RC environment must match production** as closely as possible: same instance types, same network topology, same database versions, same TLS configuration. The only difference is scale (fewer agents, less data).

4. **All bug fixes in this sprint must include** a regression test to prevent recurrence. No fix is complete without a test.

5. **The third-party penetration test** must be booked weeks in advance. The testing firm needs access to the RC environment, architecture diagrams, and API documentation.

6. **Documentation freeze** means no new features can be documented. Existing documentation can be corrected for errors and omissions. Any feature gap discovered during review is a bug, not a documentation issue.

7. **The Go/No-Go decision** requires unanimous approval from Engineering Lead, Product Manager, and Security Lead. Any vote of "No-Go" must include specific exit criteria not met and an action plan.

8. **If the release is delayed,** communicate to stakeholders immediately. Do not release with known Critical or High bugs under any circumstances.

9. **Celebrate the team.** Regardless of the Go/No-Go outcome, Sprint 30 marks the culmination of 60+ weeks of development across 30 sprints. Acknowledge the team's effort and achievement.

10. **Post-release** (after Go decision):
    - Monitor production closely for the first 48 hours (heightened alerting, all-hands on standby).
    - Begin Sprint 31 (v1.1 planning) — feature backlog grooming, technical debt assessment, performance improvement planning.
    - Publish case study / blog post about Narad v1.0 launch.
    - Conduct sprint retrospective for Sprint 30 and overall v1.0 development cycle.

---

## Appendix A: Bug Triage Matrix

| Severity | Found During | Action | Who | Deadline |
|---|---|---|---|---|
| Critical | Regression test | Fix immediately. All other work stops. | Lead Dev + Reporter | Same day |
| High | Regression test | Fix within 24 hours. | Assigned Dev | Next day |
| Medium | Regression test | Triage: fix or accept with risk justification. | Dev + PM | Day 6 |
| Low | Regression test | Document in known issues. | Reporter | Day 8 |
| Critical | Pen test | Fix immediately. Emergency patch. | Security Eng + Lead Dev | Same day |
| High | Pen test | Fix within 48 hours. | Security Eng + Dev | Day 8 |
| Medium | Pen test | Fix or accept with risk justification. | Security Lead + PM | Day 8 |
| Critical | Performance | Optimize immediately. Architecture review if needed. | Lead Dev + SRE | Day 6 |
| High | Performance | Optimize within 48 hours. | Dev + SRE | Day 6 |

## Appendix B: Communication Plan

| Audience | Message | Channel | Frequency |
|---|---|---|---|
| **Development Team** | Daily standup: test progress, bug count, blockers | Standup meeting | Daily, 15 min |
| **Engineering Lead** | Sprint health dashboard: bug count by severity, test pass rate, benchmark status | Dashboard + Slack | Real-time |
| **Product Manager** | Feature completeness, documentation status, release readiness score | Email + 1:1 | Daily |
| **Security Lead** | Security findings status, remediation progress | Security dashboard | Daily |
| **Stakeholders** | Sprint progress summary, Go/No-Go decision | Email | Days 5, 8, 10 |
| **Users (beta testers)** | Known issues list, migration instructions | Blog post / mailing list | At release |

## Appendix C: Severity Escalation Path

```
Bug Found
    │
    ▼
1. QA Engineer logs bug in issue tracker with severity, steps, logs, screenshots
    │
    ▼
2. Bug auto-assigned based on component ownership (CODEOWNERS)
    │
    ▼
3. Triage (within 2 hours for Critical, 8 hours for High):
   ├── Confirmed → assigned Dev, fix started
   └── Not confirmed → QA and Dev discuss, reclassify or close
    │
    ▼
4. Fix developed → code review by Lead Dev → merge to RC branch
    │
    ▼
5. QA verifies fix → re-runs regression test → passes
    │
    ▼
6. Bug closed with verification evidence
```
