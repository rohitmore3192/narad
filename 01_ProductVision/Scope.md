# Scope Document

## Project: Narad — Enterprise Connectivity Platform

### Version: 1.0
### Date: 2026-07-17
### Author: Product Team

---

## 1. Introduction

Narad is an enterprise connectivity platform that orchestrates, secures, monitors, and documents inter-service communication across hybrid and multi-cloud environments. It provides a unified control plane for service-to-service networking, combining service mesh capabilities with built-in documentation, knowledge management, an AI assistant, and root cause analysis (RCA). This document defines the boundaries of Phase 1 delivery.

---

## 2. In Scope (Phase 1)

### 2.1 Server Registry

- **Server Onboarding:** Automated and manual registration of physical servers, virtual machines, and cloud instances.
- **Server Metadata Management:** Capture and maintain attributes including hostname, IP address (internal/external), OS type and version, CPU, RAM, disk, network interfaces, tags, and labels.
- **Server Lifecycle Management:** Register, update, decommission (soft-delete), and permanently remove servers.
- **Server Grouping:** Organize servers into logical groups, clusters, environments (dev, staging, prod), and data centers.
- **Agent-Based and Agentless Discovery:** Support both agent-based registration (via lightweight Narad Agent) and agentless discovery via SSH/WinRM.
- **Health Status Tracking:** Per-server heartbeat and reachability status (Online, Offline, Degraded, Unknown).
- **Bulk Import/Export:** CSV, JSON, and API-driven bulk server registration.
- **Search and Filtering:** Full-text search across all server attributes with advanced filter predicates.
- **Change History:** Immutable audit log of all server record changes.

### 2.2 Software Registry

- **Software Inventory:** Catalog of all software services, binaries, and containers running across registered servers.
- **Metadata Model:** Name, version, vendor, install path, port bindings, process name, dependencies, service type (daemon, cron, one-shot).
- **Version Tracking:** Historical record of installed versions and upgrade paths.
- **Dependency Mapping:** Explicit and discovered dependency relationships between software components.
- **License Management:** Basic license type and expiry tracking.
- **Compliance Tagging:** Label software against internal compliance and security policies.
- **Drift Detection:** Compare actual installed software against expected/desired state registrations.

### 2.3 API Registry

- **API Catalog:** Central repository of all published REST, gRPC, GraphQL, and SOAP endpoints.
- **API Metadata:** Endpoint URL, method, request/response schemas, auth requirements, rate limits, version, deprecation status.
- **Schema Registry:** Store and version OpenAPI/Swagger, Protobuf, and GraphQL schema definitions.
- **API Ownership:** Assign owning team, contact email, and on-call rotation per API.
- **API Discovery:** Automatic scanning of registered services for API schemas and endpoint enumeration.
- **Breaking Change Detection:** Compare schema versions and flag breaking contract changes.
- **Usage Analytics:** Track API call volumes, latency percentiles, and error rates per endpoint.

### 2.4 Connection Manager

- **Connection Lifecycle:** Create, update, pause, resume, and terminate service-to-service connections.
- **Connection Policies:** Define allowed source-destination pairs, required TLS levels, and bandwidth constraints.
- **Connection Pooling:** Manage reusable connection pools with configurable pool sizes and TTLs.
- **Circuit Breaking:** Configurable thresholds for failure count, error rate, and slow calls with half-open recovery.
- **Retry Logic:** Configurable retry attempts, backoff strategy (linear, exponential), and retryable status codes.
- **Timeouts:** Per-connection configurable connect timeout, read timeout, and idle timeout.
- **Traffic Splitting:** Weight-based traffic distribution across multiple service instances or versions.
- **Load Balancing:** Round-robin, least-connections, consistent-hash, and random strategies.

### 2.5 Tunnel Engine

- **Encrypted Tunnels:** Establish mTLS-secured tunnels between registered services.
- **Protocol Support:** TCP, UDP, HTTP/1.1, HTTP/2, HTTP/3 (QUIC), and WebSocket tunneling.
- **Tunnel Multiplexing:** Multiple logical connections over a single encrypted tunnel.
- **NAT Traversal:** STUN/TURN-based NAT traversal for services behind firewalls.
- **Tunnel Health Checks:** Periodic keepalive probes and automatic reestablishment on failure.
- **Tunnel Metrics:** Bytes in/out, packets in/out, latency, jitter, and packet loss per tunnel.

### 2.6 Authentication Engine

- **Identity Management:** Service identities, API keys, and machine accounts.
- **mTLS:** X.509 certificate issuance, rotation, and revocation via integrated CA or external PKI (Vault, Cert-Manager).
- **mTLS and JWT:** Support both certificate-based and token-based authentication for services.
- **Role-Based Access Control (RBAC):** Define roles and permissions for human operators and service accounts.
- **Policy Enforcement Point:** Centralized auth decisions via an internal policy engine (OPA/rego or similar).
- **OIDC/SAML Integration:** Integrate with enterprise IdPs (Okta, Azure AD, Keycloak) for human authentication.
- **Audit Logging:** Record all authentication and authorization decisions.

### 2.7 Service Discovery

- **Registry-Backed Discovery:** Services discover peers via the Server and API Registries.
- **DNS Interface:** Expose a built-in DNS server for service-name-to-IP resolution.
- **Client-Side Discovery:** SDK and sidecar-based lookup of available service instances.
- **Health-Aware Discovery:** Only healthy and reachable instances are returned to callers.
- **Caching:** Local cache of discovery results with configurable TTL and push-based invalidation.
- **Multi-Protocol Resolution:** Resolve services across HTTP, gRPC, and TCP.

### 2.8 Routing Engine

- **Request Routing:** Path-based, header-based, and query-parameter-based request routing.
- **Canary Deployments:** Percentage-based traffic shifting to canary instances with automatic rollback.
- **Blue-Green Deployments:** Atomic traffic cutover between blue and green environments.
- **A/B Testing:** Route user segments to different service versions based on headers or cookies.
- **Mirroring/Traffic Shadowing:** Mirror a percentage of production traffic to a test or staging service.
- **Rate Limiting:** Per-service, per-endpoint, and per-consumer rate limiting with token-bucket algorithm.
- **Fault Injection:** Inject configurable delays and error responses for chaos engineering.

### 2.9 Health Monitoring

- **Active Health Checks:** HTTP, TCP, gRPC, and script-based health probes at configurable intervals.
- **Passive Health Checks:** Monitor actual traffic for failures and latency anomalies.
- **Health Status Model:** Healthy, Degraded, Unhealthy, and Unknown states with transitions.
- **Dependency Health:** Aggregate health of a service considering health of its dependencies.
- **SLI/SLO Tracking:** Define and track Service Level Indicators and Objectives per service.
- **Dashboards:** Real-time health dashboards with service topology overlays.
- **Prometheus Integration:** Export metrics in Prometheus format with pre-built Grafana dashboards.

### 2.10 Self Healing Engine

- **Automatic Restart:** Restart failed service processes or containers after configurable cooldown.
- **Connection Reestablishment:** Automatically reconnect broken tunnels and connections.
- **Node Evacuation:** Drain traffic from degraded nodes and redistribute to healthy nodes.
- **Failover:** Automatic failover to standby instances or regions on health check failure.
- **Healing Policies:** Configurable healing actions, escalation paths, and cooldown windows.
- **Healing Audit:** Record all automated healing actions with trigger, action, and result.

### 2.11 Alert Engine

- **Alert Rules:** Define alert conditions on metrics, logs, health status changes, and events.
- **Severity Levels:** Critical, Warning, Info, and custom severity tiers with color coding.
- **Notification Channels:** Email, Slack, Microsoft Teams, PagerDuty, OpsGenie, Webhook, and SMS.
- **Alert Grouping/Inhibition:** Group related alerts and suppress lower-severity alerts when a higher-severity parent is firing.
- **Silencing/Maintenance Windows:** Schedule silence periods for planned maintenance.
- **Escalation Policies:** Multi-tier escalation with time-based auto-escalation to higher on-call levels.
- **Alert History:** Searchable, filterable alert history with status (firing, acknowledged, resolved).

### 2.12 RCA Engine (Root Cause Analysis)

- **Event Correlation:** Correlate alerts, log anomalies, metric spikes, and topology changes to identify root cause.
- **Dependency Graph Traversal:** Walk the service dependency graph to trace failure propagation.
- **Timeline Reconstruction:** Build a timeline of events leading to an incident.
- **Probable Cause Ranking:** Rank probable causes by confidence score using heuristic and statistical methods.
- **Actionable Remediation Suggestions:** Suggest corrective actions based on historical resolution data.
- **RCA Report Generation:** Auto-generate post-incident RCA reports with timeline, root cause, impact, and action items.
- **Knowledge Base Linking:** Link identified root causes to knowledge base articles for known issues.

### 2.13 Documentation Module

- **Markdown-Based Docs:** Write and render documentation in Markdown with live preview.
- **Versioned Documentation:** Maintain docs per service version and per platform version.
- **API Docs Generation:** Auto-generate API documentation from OpenAPI and Protobuf schemas.
- **Architecture Diagrams:** Embed Mermaid.js diagrams for sequence, flow, and architecture diagrams.
- **Search:** Full-text search across all documentation content.
- **Category Hierarchy:** Organize docs into categories and subcategories.
- **Doc Feedback:** Thumbs up/down and comment feedback on documentation pages.

### 2.14 Knowledge Base

- **Article CRUD:** Create, edit, publish, archive, and delete knowledge base articles.
- **Tagging and Categorization:** Tag articles with categories, services, and keywords.
- **Rich Content:** Support code blocks, images, tables, callouts, and embedded diagrams.
- **Version History:** Track revisions of each article with diff view.
- **Approval Workflow:** Draft → Review → Published lifecycle with designated reviewers.
- **Linking:** Link articles to services, APIs, incidents, and RCA reports.
- **Search and Indexing:** Full-text search with relevance ranking.

### 2.15 AI Assistant

- **Natural Language Interface:** Chat-based interface for querying Narad's state and documentation.
- **Context-Aware Responses:** Answers grounded in the registered servers, services, APIs, knowledge base articles, and documentation.
- **Incident Triage:** Suggest initial triage steps based on alert context and service topology.
- **Query Examples:**
  - "What services are running on server X?"
  - "Show me all APIs owned by Team Y."
  - "What caused the spike in latency on service Z?"
  - "How do I onboard a new server?"
- **Action Execution:** Execute read-only platform actions via conversational commands (e.g., "Restart service A on server B").
- **RAG Architecture:** Retrieval-Augmented Generation pulling from Knowledge Base, Documentation, and Registry data.

### 2.16 Dashboard

- **Overview Dashboard:** High-level system health, active servers, services, and connections count.
- **Service Dashboard:** Per-service metrics, health, dependencies, and recent incidents.
- **Topology View:** Interactive graph visualization of service dependencies and connections.
- **Alert Dashboard:** Active alerts, alert trends, and MTTA (Mean Time to Acknowledge) metrics.
- **Compliance Dashboard:** License compliance, security patch status, and policy violations.
- **Custom Dashboards:** Drag-and-drop widget-based custom dashboard builder.
- **Role-Based Views:** Dashboards respect RBAC and show only authorized data.

### 2.17 Topology Explorer

- **Interactive Graph:** Force-directed graph visualization of servers, services, APIs, and connections.
- **Layer Filtering:** Toggle visibility of network layer, service layer, and API layer.
- **Drill-Down:** Click on nodes to see detailed metadata, health, and metrics.
- **Dependency Highlighting:** Select a node to highlight all upstream and downstream dependencies.
- **Animation:** Animate traffic flow, health pulse, and data throughput on connections.
- **Export:** Export topology as PNG, SVG, or JSON.
- **Time Travel:** View topology state at a historical point in time.

### 2.18 Logging

- **Centralized Log Aggregation:** Collect logs from Narad components and registered services.
- **Structured Logging:** JSON-formatted logs with consistent field schema (timestamp, level, service, trace_id, message).
- **Log Levels:** TRACE, DEBUG, INFO, WARN, ERROR, FATAL with runtime-configurable levels.
- **Log Retention:** Configurable retention policies by service and log level.
- **Log Search:** Full-text search with time-range, service, and level filters.
- **Log Streaming:** Real-time log tailing in the dashboard.
- **Correlation IDs:** Trace-id and span-id propagation across service boundaries.

### 2.19 Audit

- **Audit Trail:** Immutable record of all state-changing operations.
- **Recorded Fields:** Actor (user or service), action, resource, timestamp, old value, new value, IP address, and outcome.
- **Compliance Reports:** Generate audit reports for SOC 2, ISO 27001, and PCI-DSS compliance.
- **Tamper-Proof Storage:** Append-only storage with cryptographic chaining for integrity verification.
- **Export:** Export audit logs to SIEM systems (Splunk, ELK) via syslog or API.

### 2.20 Reports

- **Pre-Built Reports:**
  - Service Health Report
  - API Usage Report
  - Incident Summary Report
  - RCA Summary Report
  - Audit Compliance Report
  - License Compliance Report
- **Scheduled Reports:** Schedule reports at recurring intervals (daily, weekly, monthly) with email delivery.
- **Custom Reports:** Report builder with selectable metrics, dimensions, filters, and chart types.
- **Export Formats:** PDF, CSV, Excel, and JSON.

---

## 3. Out of Scope (Phase 1)

| Feature | Rationale |
|---------|-----------|
| **Multi-Data Center Orchestration** | Requires cross-DC consensus, replication, and WAN optimization. Deferred to Phase 4. |
| **Disaster Recovery (DR)** | Active-passive and active-active DR with cross-region failover requires significant infrastructure investment. Deferred to Phase 4. |
| **Predictive Analytics** | ML-based capacity forecasting, anomaly prediction, and trend analysis requires historical data accumulation and model training. Deferred to Phase 4. |
| **Marketplace** | Third-party plugin and integration marketplace requires developer ecosystem, curation, and monetization infrastructure. Deferred to future. |
| **Mobile Applications** | Native iOS/Android apps for monitoring and alert management. Web responsive dashboard covers initial needs. Deferred to future. |
| **Multi-Tenancy** | Full tenant isolation with separate data planes and per-tenant SLAs. Single-tenant focus for Phase 1. |
| **Billing and Chargeback** | Usage-based billing, cost allocation, and chargeback reporting. Deferred to future. |
| **Service Mesh Sidecar Injection (Istio-style)** | Automatic sidecar injection via mutating webhooks. Agent-based approach used in Phase 1. |
| **eBPF-Based Networking** | Kernel-level service mesh using eBPF for ultra-low latency. Deferred to future. |

---

## 4. Future Scope

### Phase 2 (Q4 2026)
- Secure Tunnel (mTLS-based encrypted tunnels with full PKI)
- Advanced Monitoring (metric anomaly detection, distributed tracing)
- Alert Rules Engine (complex multi-condition rules with correlation)
- Auto Reconnect and Connection Persistence

### Phase 3 (Q2 2027)
- Documentation Module (versioned, searchable, auto-generated)
- Knowledge Base (articles, approvals, versioning)
- AI Assistant (RAG-based conversational interface)
- RCA Engine (correlation, dependency-graph traversal, report generation)

### Phase 4 (Q4 2027)
- High Availability (active-active deployment, leader election, quorum-based consensus)
- Multi-Data Center (cross-DC service discovery, geo-routing, WAN optimization)
- Disaster Recovery (automated failover, backup/restore, RPO/RTO guarantees)
- Predictive Analytics (ML-based failure prediction, capacity forecasting, anomaly detection)
- AI Failure Prediction (proactive incident prevention based on metric patterns)

---

## 5. Dependencies

- **Phase 1 internal dependencies:** Server Registry is foundational for Software Registry. Both feed API Registry. Connection Manager depends on Service Discovery and Routing Engine.
- **External dependencies:** PostgreSQL (primary data store), Redis (cache and pub/sub), NATS or RabbitMQ (message bus), MinIO or S3 (artifact storage), HashiCorp Vault (secrets management).

---

## 6. Constraints

- Must support on-premises, cloud, and hybrid deployments.
- Agent footprint must be < 50 MB RAM and < 2% CPU on managed servers.
- Dashboard UI must be accessible per WCAG 2.1 AA standards.
- All REST APIs must follow OpenAPI 3.1 specification.
- Platform itself must run on Kubernetes and bare-metal Linux.

---

## 7. Glossary

| Term | Definition |
|------|------------|
| **Narad** | The platform name, derived from "Narada" — the divine sage and messenger in Hindu mythology, symbolizing universal connectivity. |
| **Agent** | Lightweight binary installed on managed servers that reports to the Narad control plane. |
| **Control Plane** | Central Narad components managing registries, policies, and orchestration. |
| **Data Plane** | The runtime path through which service-to-service traffic flows. |
| **Tunnel** | Encrypted channel between two services or between an agent and the control plane. |

---

*Document Status: Draft*
*Next Review: 2026-08-01*
