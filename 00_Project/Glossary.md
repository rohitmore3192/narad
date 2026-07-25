# Narad Domain Glossary

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Domain Glossary |
| **Version** | v1.0.0 |
| **Status** | Approved |
| **Owner** | Product Manager |
| **Last Updated** | 2026-07-18 |
| **Classification** | Internal - Confidential |

---

## Purpose

This glossary defines standard terminology used across the Narad platform, its documentation, and the broader AlgoIQ ecosystem. It serves as the authoritative reference for consistent naming and communication.

---

## A

| Term | Definition | Cross-Reference |
|---|---|---|
| **ADR (Architecture Decision Record)** | A document capturing an important architectural decision, its context, alternatives considered, consequences, and rationale. | `09_Architecture/ADRs.md` |
| **Agent** | Lightweight binary (Narad Agent) installed on managed servers that reports to the Narad Control Plane. Handles service discovery, health reporting, and tunnel management. Footprint: < 50 MB RAM, < 2% CPU. | Server Registry, Tunnel Engine |
| **AI Assistant** | RAG-based (Retrieval-Augmented Generation) chat interface integrated with Narad that answers questions about the platform state, documentation, and incidents using natural language. | RCA Engine, Knowledge Base |
| **Alert** | A notification triggered when a defined condition is met (metric threshold, state change, log pattern). Alerts have severity levels and are routed through notification channels. | Alert Engine |
| **API Gateway** | An external-facing entry point (Garuda) that routes client requests to internal services. Narad sits behind the API Gateway — it is not one itself. | Garuda, Routing Engine |
| **API Registry** | Central catalog of all REST, gRPC, GraphQL, and SOAP endpoints within the ecosystem. Stores schemas (OpenAPI, Protobuf), ownership, versions, and monitoring data. | `07_APIs/` |
| **Audit Trail** | Immutable, append-only record of all state-changing operations. Includes actor, action, resource, timestamp, old value, new value, and outcome. | `20_AuditReports/`, Chitragupta |

---

## B

| Term | Definition | Cross-Reference |
|---|---|---|
| **Breaking Change** | A modification to an API that is not backward-compatible — consumers must update their integration. Detected by comparing schema versions. | API Registry |
| **Bridge SDK (Narad Bridge SDK)** | Client libraries (C++, .NET, Java, Python, Node.js, Go) that enable applications to connect to services through Narad by name, without hardcoding IPs or ports. | Sprint 18 |
| **BRS (Business Requirement Specification)** | Document defining business needs, stakeholders, and high-level requirements for a product or feature. Precedes SRS. | `02_BRS/` |

---

## C

| Term | Definition | Cross-Reference |
|---|---|---|
| **Canary Deployment** | A deployment strategy where a new version is rolled out to a small percentage of users/traffic first, monitored, and gradually increased or rolled back. | Routing Engine |
| **Chitragupta** | The audit engine within the AlgoIQ ecosystem. Records and maintains immutable logs of all transactions, operations, and system events. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **Circuit Breaker** | A resilience pattern that prevents cascading failures. When failures exceed a threshold, the circuit "opens" and fails fast; after a cooldown, it "half-opens" to test recovery. | Connection Manager |
| **Connection Manager** | Narad module that defines, manages, and monitors communication links between services. Supports REST, WebSocket, gRPC, TCP, Kafka, NATS, RabbitMQ, FIX, and more. | `22_SprintPlanning/Sprint_13` |
| **Connection Pooling** | Managing reusable connection pools with configurable sizes and TTLs to reduce connection overhead. | Connection Manager |
| **Control Plane** | Central Narad components (NCC — Narad Control Center) managing registries, policies, orchestration, and the dashboard. Contrasts with the Data Plane. | Narad Control Center |
| **Correlation ID** | A unique identifier propagated across service boundaries (via HTTP headers or gRPC metadata) to trace a single request through the entire system. | Logging, Distributed Tracing |

---

## D

| Term | Definition | Cross-Reference |
|---|---|---|
| **Data Plane** | The runtime path through which actual service-to-service traffic flows. Managed by Narad Agents and Tunnels. Contrasts with the Control Plane. | Tunnel Engine, Agent |
| **Distributed Tracing** | Tracking a request as it propagates through multiple services, using trace-id and span-id. Enables end-to-end latency analysis and dependency visualization. | Logging, Health Monitoring |

---

## E

| Term | Definition | Cross-Reference |
|---|---|---|
| **ERD (Entity Relationship Diagram)** | Visual representation of database tables, columns, relationships, and constraints. | `06_Database/` |
| **Escalation Policy** | Multi-tier notification rules for alerts. If unacknowledged within a time window, alerts escalate to higher on-call levels. | Alert Engine |

---

## F

| Term | Definition | Cross-Reference |
|---|---|---|
| **Failover** | Automatic switching to a standby service instance or region when the primary becomes unhealthy or unreachable. | Routing Engine, HA |
| **FIX Protocol** | Financial Information eXchange — a standard messaging protocol for electronic trading. Narad supports FIX as a connector type. | External Connectors |
| **Flow Control** | Mechanism to prevent a fast sender from overwhelming a slow receiver. Narad uses credit-based flow control per channel. | Tunnel Engine |

---

## G

| Term | Definition | Cross-Reference |
|---|---|---|
| **Ganesh** | The analytics engine within the AlgoIQ ecosystem. Processes market data, computes indicators, and generates trading signals. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **Garuda** | The gateway engine that serves as the API entry point for external clients, handling authentication, rate limiting, and request routing. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |

---

## H

| Term | Definition | Cross-Reference |
|---|---|---|
| **Health Check** | Active (HTTP, TCP, gRPC, script-based) or passive (live traffic) probes that determine the health status of a service. Results in: Healthy, Degraded, Unhealthy, or Unknown. | Heartbeat & Health Engine |
| **Heartbeat** | Bidirectional gRPC streaming between Agent and NCC at 250ms intervals. Carries agent status, system metrics, and config deltas. | Agent, Heartbeat Engine |
| **HLD (High-Level Design)** | Document describing system architecture, component interactions, technology choices, and deployment topology. Precedes LLD. | `04_HLD/` |

---

## K

| Term | Definition | Cross-Reference |
|---|---|---|
| **Kavach** | The security engine within the AlgoIQ ecosystem. Manages authentication, authorization, encryption, and threat detection. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **Knowledge Base (KB)** | The central documentation repository for Narad and the AlgoIQ ecosystem. Contains all technical, functional, operational, and governance documentation. | `README.md` |

---

## L

| Term | Definition | Cross-Reference |
|---|---|---|
| **Lakshmi** | The data engine within the AlgoIQ ecosystem. Manages data ingestion, storage, transformation, and distribution. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **LLD (Low-Level Design)** | Document describing module-level design, class diagrams, sequence diagrams, state machines, and data structures. Follows HLD. | `05_LLD/` |
| **Load Balancing** | Distributing requests across multiple service instances. Narad supports: round-robin, weighted RR, least connections, least latency, consistent hash, random. | Routing Engine |

---

## M

| Term | Definition | Cross-Reference |
|---|---|---|
| **Manthan** | The ML/AI engine within the AlgoIQ ecosystem. Trains and serves machine learning models for predictions, anomaly detection, and optimization. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **MoSCoW** | Prioritization framework: **M**ust have, **S**hould have, **C**ould have, **W**on't have (this time). Used across all PRDs and feature lists. | PRD, Feature List |
| **mTLS (Mutual TLS)** | Transport Layer Security where both client and server authenticate each other using X.509 certificates. All Narad internal communication uses mTLS 1.3. | Security Platform, Tunnel Engine |
| **MTBF (Mean Time Between Failures)** | Average time between system failures. Target for Narad: > 720 hours. | Health Monitoring, SRE |
| **MTTR (Mean Time To Recovery)** | Average time to recover from a failure. Target for Narad: < 5 minutes. | Health Monitoring, SRE |
| **Multiplexing** | Carrying multiple logical channels (streams) over a single physical connection. Narad tunnels support 10,000+ concurrent multiplexed channels. | Tunnel Engine |

---

## N

| Term | Definition | Cross-Reference |
|---|---|---|
| **Narad** | The platform name, derived from Narada — the divine sage and cosmic messenger in Hindu mythology who connects all realms. Represents universal connectivity, knowledge sharing, and intelligence. | `01_ProductVision/Vision.md` |
| **Narad Control Center (NCC)** | The central control plane of Narad. Go-based service managing registries, policies, orchestration, dashboard, and agent coordination. | Control Plane |
| **NCC** | Abbreviation for Narad Control Center. | Control Plane |
| **NAT Traversal** | Techniques (STUN/TURN) to establish connections between agents behind firewalls or NAT devices. | Tunnel Engine |

---

## O

| Term | Definition | Cross-Reference |
|---|---|---|
| **ODIN** | The flagship trading platform within the AlgoIQ ecosystem. | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| **OMS (Order Management System)** | System that manages the lifecycle of trading orders — creation, routing, execution, and settlement. | Engine Connectors |
| **OIDC (OpenID Connect)** | Identity layer on top of OAuth 2.0 for user authentication. Narad supports OIDC for human user login via enterprise IdPs. | Security Platform |
| **OpenAPI** | Specification standard (formerly Swagger) for describing REST APIs. Narad requires OpenAPI 3.1 for all API specifications. | API Registry |

---

## P

| Term | Definition | Cross-Reference |
|---|---|---|
| **PRD (Product Requirements Document)** | Comprehensive document defining product vision, target users, functional requirements, non-functional requirements, and constraints. Anchors all subsequent sprints. | `01_ProductVision/`, `02_BRS/` |
| **Prometheus** | Open-source monitoring and alerting toolkit. Narad exports all metrics in Prometheus format and provisions Grafana dashboards. | Monitoring Engine |

---

## R

| Term | Definition | Cross-Reference |
|---|---|---|
| **RAG (Retrieval-Augmented Generation)** | AI technique combining retrieval from a knowledge base with language model generation. Powers the Narad AI Assistant for grounded, context-aware responses. | AI Assistant |
| **Rakshak** | The guard engine within the AlgoIQ ecosystem. Protects against unauthorized access, anomalies, and policy violations. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **RBAC (Role-Based Access Control)** | Access control based on user roles and permissions. Narad uses RBAC for both human operators and service accounts. | Security Platform |
| **RCA (Root Cause Analysis)** | Systematic process of identifying the fundamental cause of an incident or problem. Narad's RCA Engine automates correlation, timeline reconstruction, and report generation. | RCA Engine |
| **RMS (Risk Management System)** | System that monitors and controls trading risk — position limits, exposure, margin requirements. | Engine Connectors |
| **RPO (Recovery Point Objective)** | Maximum acceptable data loss measured in time. Target for Narad DR: configurable per service. | HA, Disaster Recovery |
| **RTO (Recovery Time Objective)** | Maximum acceptable downtime. Target for Narad DR: configurable per service. | HA, Disaster Recovery |
| **Runbook** | Documented procedure for operational tasks — startup, shutdown, troubleshooting, and incident response for a specific service. | `12_Runbooks/` |

---

## S

| Term | Definition | Cross-Reference |
|---|---|---|
| **Service Discovery** | Mechanism by which services locate each other dynamically (by name, not IP). Narad provides registry-backed discovery with DNS, SDK, and health-aware filtering. | Service Discovery |
| **Service Mesh** | Infrastructure layer for managing service-to-service communication. Narad is NOT a service mesh but an orchestration layer above one — it orchestrates connectivity, not just proxies traffic. | Product Positioning |
| **SLI (Service Level Indicator)** | A quantitative measure of a service's performance (e.g., availability %, latency p95). | Health Monitoring |
| **SLO (Service Level Objective)** | A target value for an SLI (e.g., "availability >= 99.9%"). | Health Monitoring |
| **Sprint** | A 2-week development iteration. Narad's development plan spans 30 sprints across 6 phases. | `22_SprintPlanning/` |
| **SRS (Software Requirement Specification)** | Detailed functional and non-functional requirements for a product or feature. Follows BRS. | `03_SRS/` |
| **Suchak** | The notification engine within the AlgoIQ ecosystem. Manages alerts, messages, and notifications across all channels. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| **Surya** | The execution engine within the AlgoIQ ecosystem. Processes and executes trading orders. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |

---

## T

| Term | Definition | Cross-Reference |
|---|---|---|
| **TalkDelta** | Analytics software within the AlgoIQ ecosystem for options and derivatives analysis. | EXE Connectors |
| **TalkOffice** | Operations management software within the AlgoIQ ecosystem. | EXE Connectors |
| **Topology Explorer** | Interactive force-directed graph visualization showing all servers, services, APIs, and connections in the ecosystem. Supports drill-down, filtering, and time-travel. | Dashboard |
| **Tunnel** | Encrypted, multiplexed channel between two Narad Agents. Carries service-to-service traffic with mTLS 1.3 encryption, optional zstd compression, and flow control. | Tunnel Engine |

---

## V

| Term | Definition | Cross-Reference |
|---|---|---|
| **Vault (HashiCorp Vault)** | Secrets management and PKI platform. Narad integrates with Vault for certificate issuance, secret storage, and encryption-as-a-service. | Security Platform |
| **Vega** | The risk engine within the AlgoIQ ecosystem. Computes risk metrics, margin requirements, and position exposures. | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |

---

## Z

| Term | Definition | Cross-Reference |
|---|---|---|
| **Zero Trust Architecture** | Security model where no entity is trusted by default — every access is authenticated, authorized, and encrypted. Narad is designed on zero-trust principles. | Security Platform |

---

## Statistics

| Metric | Count |
|---|---|
| **Total Terms** | 65 |
| **Cross-Referenced** | All terms include references to related documents, modules, or sprints |
| **AlgoIQ Entities** | 16 (engines, products, connectors) |
| **Narad-Specific** | 35 (modules, components, concepts) |
| **Industry Standard** | 14 (protocols, patterns, methodologies) |

---

*Document Status: Approved*
*Expected growth: 200+ terms by Sprint 10*
*Next Review: 2026-09-18*
