# Product Roadmap

## Narad — Enterprise Connectivity Platform

### Version: 1.0
### Date: 2026-07-17
### Status: Approved

---

## Overview

This roadmap outlines the phased delivery strategy for Narad. Each phase spans approximately **2–3 months**, with a focus on delivering a production-ready increment at the end of every phase. Phases are sequenced to build foundational capabilities first, then layer on security, observability, intelligence, and resilience.

```
Phase 1          Phase 2           Phase 3           Phase 4
[Foundation] --> [Security+Obs] --> [Intelligence] --> [Resilience]
  Q3 2026          Q4 2026            Q2 2027           Q4 2027
```

---

## Phase 1 — Foundation: Connect & Manage

**Timeline:** Q3 2026 (July – September, ~12 weeks)
**Theme:** Register everything. Connect services. Visualize the topology.

### Goals

- Establish the core registry infrastructure for servers, software, and APIs.
- Enable basic service-to-service connectivity.
- Deliver the operator dashboard and topology explorer.

### Features

#### 1.1 Server Registry
- Register and manage physical servers, VMs, and cloud instances.
- Agent-based and agentless server discovery.
- Server metadata, grouping, tagging, and lifecycle management.
- Bulk import/export (CSV, JSON).
- Server health heartbeat and reachability tracking.

#### 1.2 Software Registry
- Catalog all software services and binaries per server.
- Version tracking, dependency mapping, and license tracking.
- Drift detection between desired and actual state.
- Compliance and security tagging.

#### 1.3 API Registry
- Central API catalog of REST, gRPC, GraphQL endpoints.
- OpenAPI/Protobuf/GraphQL schema storage and versioning.
- API ownership and contact assignment.
- Automatic schema discovery and breaking change detection.
- Basic usage analytics (call volume, latency, errors).

#### 1.4 Connection Manager
- Service-to-service connection lifecycle management.
- Connection policies (allowed pairs, TLS requirements).
- Connection pooling with configurable pool sizes and TTLs.
- Circuit breaking with configurable thresholds.
- Retry logic with exponential and linear backoff.
- Configurable timeouts (connect, read, idle).
- Weight-based traffic splitting and load balancing (round-robin, least-connections, consistent-hash, random).

#### 1.5 Dashboard
- Overview dashboard: system health, server count, service count, active connections.
- Per-service dashboard: metrics, health, dependencies, incidents.
- Interactive topology graph (force-directed layout).
- Real-time health status overlays on topology.
- Basic RBAC-respecting dashboard views.

### Deliverables

| Deliverable | Description |
|-------------|-------------|
| Narad Control Plane | Deployable on Kubernetes and bare-metal Linux. |
| Narad Agent v1.0 | Lightweight agent (< 50 MB RAM, < 2% CPU). |
| Server Registry Service | REST and gRPC APIs for server lifecycle. |
| Software Registry Service | REST and gRPC APIs for software inventory. |
| API Registry Service | REST and gRPC APIs for API catalog. |
| Connection Manager Service | Connection lifecycle and policy management. |
| Dashboard UI | React-based SPA with role-based views. |
| Topology Explorer | Interactive D3.js/vis.js force-graph visualization. |
| PostgreSQL Schema | Database migrations and seed data. |
| CLI Tool (`naradctl`) | Command-line interface for all Phase 1 operations. |

### Milestones

| Week | Milestone |
|------|-----------|
| 1–2 | Architecture design review, technology stack finalization, build pipeline setup. |
| 3–4 | Server Registry + Agent MVP (register, discover, heartbeat). |
| 5–6 | Software Registry + API Registry MVP. |
| 7–8 | Connection Manager MVP (connect, pool, health check). |
| 9–10 | Dashboard + Topology Explorer MVP. |
| 11 | Integration testing, performance testing, security review. |
| 12 | Bug fixing, documentation, production hardening, GA release. |

---

## Phase 2 — Secure & Observe

**Timeline:** Q4 2026 (October – December, ~12 weeks)
**Theme:** Encrypt all traffic. Monitor everything. Automate recovery.

### Goals

- Establish mTLS-secured tunnels between all services.
- Implement comprehensive observability (metrics, logs, health).
- Enable alerting and automated remediation.

### Features

#### 2.1 Secure Tunnel Engine
- mTLS-based encrypted tunnels (TLS 1.3 minimum).
- Support for TCP, UDP, HTTP/1.1, HTTP/2, HTTP/3, WebSocket.
- Tunnel multiplexing (multiple streams over one connection).
- NAT traversal via STUN/TURN.
- Tunnel health checks and automatic reestablishment.
- Tunnel metrics (bytes, packets, latency, jitter).
- Integrated or external PKI (Vault, Cert-Manager) for certificate lifecycle.

#### 2.2 Health Monitoring
- Active health checks: HTTP, TCP, gRPC, and script-based probes.
- Passive health checks from live traffic.
- Health status model: Healthy, Degraded, Unhealthy, Unknown.
- Dependency-aware health aggregation.
- SLI/SLO definition and tracking.
- Prometheus metrics export and Grafana dashboard templates.

#### 2.3 Alert Engine
- Configurable alert rules on metrics, logs, health changes, events.
- Severity levels: Critical, Warning, Info, Custom.
- Notification channels: Email, Slack, Teams, PagerDuty, OpsGenie, Webhook, SMS.
- Alert grouping, inhibition, and deduplication.
- Silencing and maintenance windows.
- Escalation policies with time-based auto-escalation.

#### 2.4 Auto Reconnect & Self Healing
- Automatic tunnel and connection reestablishment.
- Failed service process restart with cooldown.
- Node evacuation (drain traffic from degraded nodes).
- Configurable healing policies and escalation.
- Healing action audit log.

#### 2.5 Service Discovery
- Registry-backed service discovery.
- Built-in DNS server for name resolution.
- Client-side discovery SDK and sidecar.
- Health-aware discovery (only healthy instances returned).
- Discovery result caching with push invalidation.

#### 2.6 Routing Engine
- Path-based, header-based, and query-parameter routing.
- Canary deployments with automatic rollback.
- Blue-green deployment with atomic cutover.
- A/B testing via header/cookie routing.
- Traffic mirroring/shadowing.
- Rate limiting per service, endpoint, and consumer.
- Fault injection for chaos engineering.

### Deliverables

| Deliverable | Description |
|-------------|-------------|
| Tunnel Engine v1.0 | Encrypted tunnel creation, management, and auto-recovery. |
| Health Monitor Service | Active/passive health checks with Prometheus integration. |
| Alert Manager Service | Full alert lifecycle with multi-channel notifications. |
| Self Healing Engine | Automated restart, reconnect, and node evacuation. |
| Service Discovery Service | Registry-backed DNS and client-side discovery. |
| Routing Engine Service | Advanced traffic routing, canary, and blue-green support. |
| Updated Dashboard | Health overlays, alert panels, routing visualization. |

### Milestones

| Week | Milestone |
|------|-----------|
| 1–2 | Tunnel Engine design, PKI integration planning. |
| 3–5 | Tunnel Engine implementation (mTLS, multiplexing, NAT traversal). |
| 6–7 | Health Monitoring implementation. |
| 8–9 | Alert Engine + Self Healing Engine implementation. |
| 10–11 | Service Discovery + Routing Engine implementation. |
| 12 | Integration testing, chaos testing, security audit, GA release. |

---

## Phase 3 — Document & Understand

**Timeline:** Q2 2027 (April – June, ~12 weeks)
**Theme:** Document every service. Build collective knowledge. Add AI intelligence.

### Goals

- Provide a built-in documentation and knowledge management platform.
- Deliver an AI assistant for natural-language interaction with the platform.
- Enable automated root cause analysis for incidents.

### Features

#### 3.1 Documentation Module
- Markdown-based documentation with live preview.
- Versioned docs per service and per platform release.
- Auto-generated API docs from OpenAPI and Protobuf schemas.
- Embedded Mermaid.js diagrams for architecture visualization.
- Full-text search with relevance ranking.
- Category hierarchy and breadcrumb navigation.
- Documentation feedback (thumbs up/down, comments).

#### 3.2 Knowledge Base
- Article CRUD with rich content (code blocks, images, tables, callouts).
- Tagging, categorization, and cross-linking.
- Revision history with diff view.
- Draft → Review → Published approval workflow.
- Article linking to services, APIs, incidents, and RCA reports.
- Full-text search and indexing.

#### 3.3 AI Assistant
- Natural-language chat interface.
- Retrieval-Augmented Generation (RAG) over Knowledge Base, Documentation, and Registry data.
- Context-aware responses grounded in the platform's state.
- Incident triage suggestions based on alert context and topology.
- Read-only and safe-action execution via conversational commands.
- Integration with LLM providers (OpenAI, Anthropic, or self-hosted).
- Conversation history and feedback loop for answer quality.

#### 3.4 RCA Engine (Root Cause Analysis)
- Event correlation across alerts, logs, metrics, and topology changes.
- Dependency graph traversal to trace failure propagation paths.
- Timeline reconstruction of events leading to incidents.
- Probable cause ranking with confidence scores.
- Remediation suggestion generation.
- Auto-generated RCA reports with timeline, root cause, impact, action items.
- Knowledge Base linking for known issues.

### Deliverables

| Deliverable | Description |
|-------------|-------------|
| Documentation Service | Markdown docs engine with versioning and search. |
| Knowledge Base Service | Article management with approval workflows. |
| AI Assistant | RAG-based chatbot integrated with platform data. |
| RCA Engine | Automated root cause analysis and report generation. |
| Updated Dashboard | Docs panel, KB panel, AI chat widget, RCA reports view. |

### Milestones

| Week | Milestone |
|------|-----------|
| 1–2 | Documentation + Knowledge Base data model and API design. |
| 3–5 | Documentation Service implementation. |
| 6–7 | Knowledge Base implementation with workflows. |
| 8–9 | RCA Engine implementation (correlation, graph traversal, reporting). |
| 10–11 | AI Assistant implementation (RAG pipeline, conversation UI, action execution). |
| 12 | Testing, content migration scripts, GA release. |

---

## Phase 4 — Scale & Predict

**Timeline:** Q4 2027 (October – December, ~12 weeks)
**Theme:** Resilient at scale. Global deployment. Predict failures before they happen.

### Goals

- Enable high-availability control plane deployment.
- Extend to multi-data center and multi-region orchestration.
- Implement disaster recovery with guaranteed RPO/RTO.
- Add machine-learning-based predictive analytics and failure prediction.

### Features

#### 4.1 High Availability (HA)
- Active-active control plane deployment with leader election.
- Quorum-based consensus (Raft) for critical state.
- Control plane component redundancy with health-based failover.
- Control plane self-healing and auto-scaling.
- Zero-downtime upgrades and rollbacks.

#### 4.2 Multi-Data Center (Multi-DC)
- Cross-DC service discovery with global registry.
- Geo-aware routing (route to nearest healthy instance).
- WAN-optimized inter-DC communication (compression, deduplication).
- Federated control planes with global dashboard.
- Cross-DC traffic management and failover policies.
- Data residency and sovereignty controls.

#### 4.3 Disaster Recovery (DR)
- Automated backup and restore for all registry and configuration data.
- Configurable RPO (Recovery Point Objective) and RTO (Recovery Time Objective).
- Active-passive DR with automated failover.
- Active-active DR with cross-region load balancing.
- DR drill automation and reporting.
- Immutable, off-site backup storage.

#### 4.4 Predictive Analytics
- ML-based capacity forecasting (CPU, memory, storage trends).
- Anomaly detection on metrics, logs, and topology changes.
- Trend analysis and seasonal pattern detection.
- Proactive scaling recommendations.
- Cost optimization suggestions based on usage patterns.

#### 4.5 AI Failure Prediction
- ML models trained on historical incident data to predict failures.
- Early warning signals based on metric degradation patterns.
- Preemptive alerting with recommended preventive actions.
- Confidence-scored predictions with explainability.
- Integration with Self Healing Engine for automated preventive actions.
- Continuous model retraining pipeline.

### Deliverables

| Deliverable | Description |
|-------------|-------------|
| HA Control Plane | Active-active with Raft consensus. |
| Multi-DC Orchestrator | Cross-DC discovery, routing, and policy sync. |
| DR Module | Backup/restore, failover, drill automation. |
| Predictive Analytics Engine | ML pipeline for forecasting and anomaly detection. |
| AI Failure Prediction | ML models for proactive failure prediction. |
| Updated Dashboard | Multi-DC views, DR status, predictions panel. |

### Milestones

| Week | Milestone |
|------|-----------|
| 1–2 | HA architecture design, Raft consensus integration. |
| 3–4 | HA implementation and testing (chaos, failover, upgrade). |
| 5–7 | Multi-DC orchestration implementation. |
| 8–9 | Disaster Recovery module implementation. |
| 10–11 | Predictive Analytics + AI Failure Prediction implementation. |
| 12 | Full-scale integration testing, DR drills, performance testing, GA release. |

---

## Timeline Summary

```
2026 Q3                2026 Q4                2027 Q2                2027 Q4
Jul Aug Sep | Oct Nov Dec | Jan Feb Mar | Apr May Jun | Jul Aug Sep | Oct Nov Dec
[Phase 1]     [Phase 2]     [ Gap ]       [Phase 3]     [ Gap ]       [Phase 4]
Foundation    Sec+Obs       Hardening     Intelligence  Stabilize     Resilience
```

| Phase | Timeline | Duration | Cumulative Delivery |
|-------|----------|----------|---------------------|
| Phase 1 | Jul – Sep 2026 | 3 months | Server/Software/API Registry, Connection Manager, Dashboard |
| Phase 2 | Oct – Dec 2026 | 3 months | Secure Tunnel, Monitoring, Alerts, Auto Heal, Discovery, Routing |
| Phase 3 | Apr – Jun 2027 | 3 months | Documentation, Knowledge Base, AI Assistant, RCA Engine |
| Phase 4 | Oct – Dec 2027 | 3 months | HA, Multi-DC, DR, Predictive Analytics, AI Failure Prediction |

---

## Risk Register

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| Scope creep during phase execution | Medium | High | Strict feature freeze at phase start; PM tracks burndown. |
| AI/LLM dependency risks (API changes, cost) | High | Medium | Abstract LLM provider behind interface; support self-hosted models. |
| Performance issues at scale | Medium | High | Performance testing from Phase 1; dedicated scalability sprint per phase. |
| PKI/CA integration complexity | High | Medium | Early PoC in Phase 1; dedicated PKI sprint in Phase 2. |
| Third-party dependency breaking changes | Medium | Medium | Pin dependency versions; use abstraction layers. |
| Team skill gaps (ML in Phase 4) | Medium | Medium | Hire/contract ML engineers by Phase 3; invest in training. |

---

*Document Status: Draft*
*Next Review: 2026-08-01*
