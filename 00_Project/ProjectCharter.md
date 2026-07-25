# Project Charter

## Narad — Enterprise Connectivity Platform

---

### 1. Project Identification

| Field | Detail |
|-------|--------|
| **Project Name** | Narad — Enterprise Connectivity Platform |
| **Project ID** | NARAD-001 |
| **Project Sponsor** | [To Be Assigned — VP of Engineering / CTO] |
| **Project Manager** | [To Be Assigned] |
| **Start Date** | 2026-07-21 (estimated) |
| **Target End Date (Phase 1)** | 2026-09-30 |
| **Target End Date (Full Platform)** | 2027-12-31 |
| **Version** | 1.0 |
| **Date of Charter** | 2026-07-17 |

---

### 2. Stakeholders

| Stakeholder | Role | Interest / Influence |
|-------------|------|----------------------|
| **VP of Engineering / CTO** | Executive Sponsor | Strategic direction, budget approval, organization-wide adoption. |
| **Director of Platform Engineering** | Primary Customer | Platform's internal champion; defines requirements and adoption strategy. |
| **SRE Lead** | Key User | Operability and reliability requirements. |
| **Security Architect** | Approver | Security, compliance, and PKI design review and sign-off. |
| **DevOps Lead** | Key User | CI/CD integration, infrastructure as code, agent rollout. |
| **Development Team Leads** | Consumers | Service onboarding, API documentation, developer experience. |
| **Product Manager** | Product Owner | Feature prioritization, roadmap, user research. |
| **Engineering Manager** | Delivery Owner | Resource allocation, technical decisions, delivery accountability. |

---

### 3. Project Scope Summary

Narad is an enterprise connectivity platform that orchestrates, secures, monitors, documents, and provides AI-assisted operations for service-to-service communication across hybrid and multi-cloud environments.

**Phase 1 scope includes:**
- Server Registry, Software Registry, and API Registry
- Connection Manager with traffic management
- Dashboard and Topology Explorer
- Logging, Audit, and basic Reports

**Out of scope for Phase 1:**
- Multi-data center orchestration, disaster recovery, predictive analytics, marketplace, mobile apps

**Full scope** spans four phases:
1. Foundation (Q3 2026): Registries, Connection Manager, Dashboard
2. Security & Observability (Q4 2026): Secure Tunnels, Monitoring, Alerts, Auto-Healing
3. Intelligence (Q2 2027): Documentation, Knowledge Base, AI Assistant, RCA
4. Resilience (Q4 2027): HA, Multi-DC, DR, Predictive Analytics, AI Failure Prediction

*Refer to `01_ProductVision/Scope.md` for detailed scope definition.*

---

### 4. Business Case

**Problem:** Organizations deploying microservices and distributed architectures face tool sprawl, fragmented observability, poor service documentation, and slow incident resolution. Teams juggle 4–7 separate tools for service mesh, API management, documentation, knowledge management, monitoring, alerting, and incident response.

**Solution:** Narad consolidates these capabilities into a single unified platform, reducing operational complexity, accelerating incident resolution, and improving developer productivity through integrated documentation and AI assistance.

**Expected Benefits:**
- Reduce mean time to resolution (MTTR) by 40–60% through integrated RCA and AI assistance.
- Eliminate 3–5 operational tools per organization, reducing licensing costs by $50K–$200K annually.
- Improve developer onboarding time by 30% through auto-generated, service-contextual documentation.
- Reduce configuration drift and security incidents through centralized API and software registry.

---

### 5. Key Deliverables (Phase 1)

| ID | Deliverable | Description | Acceptance Criteria |
|----|-------------|-------------|---------------------|
| D1 | Narad Control Plane | Deployable core platform on Kubernetes and bare-metal Linux. | Control plane starts within 30s; all APIs respond within 200ms at p95. |
| D2 | Narad Agent v1.0 | Lightweight agent for server registration and connectivity. | Memory < 50 MB; CPU < 2%; supports Linux and Windows. |
| D3 | Server Registry Service | REST and gRPC API for server lifecycle management. | CRUD operations < 100ms; bulk import 1000 servers < 30s. |
| D4 | Software Registry Service | REST and gRPC API for software inventory management. | CRUD operations < 100ms; drift detection scan < 5s per server. |
| D5 | API Registry Service | REST and gRPC API for API catalog and schema management. | CRUD operations < 100ms; schema validation < 500ms. |
| D6 | Connection Manager Service | Connection lifecycle, policy, and traffic management. | Connection setup < 500ms; supports 10K concurrent connections. |
| D7 | Dashboard UI | React-based SPA with role-based views. | Page load < 2s; WCAG 2.1 AA compliant; responsive. |
| D8 | Topology Explorer | Interactive graph visualization of services and connections. | Renders 500-node graph < 3s; smooth interaction at 30fps+. |
| D9 | PostgreSQL Schema | Database schema, migrations, and seed data. | All migrations are idempotent; rollback tested. |
| D10 | CLI Tool (`naradctl`) | Command-line tool for all Phase 1 operations. | Parity with all REST API operations; tab-completion. |
| D11 | API Documentation | OpenAPI 3.1 specs for all public APIs. | Validated against implementation; developer portal ready. |
| D12 | User Documentation | Operator and developer guides for Phase 1 features. | Covers installation, configuration, and all operations. |

---

### 6. Milestones (Phase 1)

| ID | Milestone | Target Date | Gate Criteria |
|----|-----------|-------------|---------------|
| M1 | Architecture & Design Complete | 2026-08-01 | Architecture document approved; technology stack finalized; CI/CD pipeline green. |
| M2 | Server Registry MVP | 2026-08-15 | Agent registers server; control plane stores and serves server data; API functional. |
| M3 | Software + API Registry MVP | 2026-08-29 | Software catalog populated; API schemas stored and versioned. |
| M4 | Connection Manager MVP | 2026-09-12 | Services connect via Connection Manager; basic load balancing and health checks. |
| M5 | Dashboard + Topology MVP | 2026-09-19 | Dashboard displays registries and connections; topology graph interactive. |
| M6 | Integration Testing Complete | 2026-09-24 | All components integrated; end-to-end workflows passing; performance benchmarks met. |
| M7 | Phase 1 GA Release | 2026-09-30 | All acceptance criteria met; security review passed; documentation complete; release artifacts published. |

---

### 7. Assumptions

| ID | Assumption | Impact if Invalid |
|----|-----------|-------------------|
| A1 | PostgreSQL, Redis, and NATS/RabbitMQ are approved for production use within the organization. | Database/messaging redesign; 4–8 week delay. |
| A2 | Target environments support Kubernetes and bare-metal Linux deployments. | Additional platform support work; scope increase. |
| A3 | Development team has Go (backend) and React/TypeScript (frontend) expertise. | Ramp-up time; potential quality issues. |
| A4 | PKI infrastructure (internal CA or Vault) is available by Phase 2. | Tunnel Engine implementation deferred; manual cert management. |
| A5 | LLM APIs (OpenAI/Anthropic) are approved for internal use by Phase 3. | AI Assistant feature gated until approval. |
| A6 | Team size remains stable throughout the project (no major attrition). | Timeline slippage; knowledge transfer overhead. |
| A7 | Agents can be installed on managed servers without significant organizational blockers. | Agentless-only approach; reduced functionality. |

---

### 8. Constraints

| ID | Constraint | Implication |
|----|-----------|-------------|
| C1 | Agent memory footprint must not exceed 50 MB RAM on managed servers. | Limits local caching and processing; more server-side processing required. |
| C2 | Agent CPU usage must not exceed 2% of a single core during normal operation. | Limits frequency of health checks and data collection. |
| C3 | All REST APIs must comply with OpenAPI 3.1 specification. | Additional schema validation and documentation generation overhead. |
| C4 | Dashboard must meet WCAG 2.1 AA accessibility standards. | Additional UI development and testing effort for accessibility. |
| C5 | Platform must be deployable in air-gapped environments (no internet access). | All dependencies must be vendored; offline docs and KB; self-hosted LLM option. |
| C6 | Control plane components must communicate exclusively over TLS 1.3 internally. | Performance overhead; certificate lifecycle management complexity. |

---

### 9. Risks

| ID | Risk | Probability | Impact | Rating | Mitigation Strategy |
|----|------|-------------|--------|--------|---------------------|
| R1 | Scope creep during Phase 1 execution. | Medium | High | High | Strict feature freeze at planning phase; PM manages change requests via formal process. |
| R2 | Performance does not meet targets under load (10K+ connections). | Medium | High | High | Load testing from Week 6; dedicated performance optimization sprint in Weeks 11–12. |
| R3 | Team skill gaps in specific technology areas (e.g., mTLS, PKI, ML). | Medium | Medium | Medium | Early skill assessment; targeted training; external consultants for Phase 3/4 ML work. |
| R4 | Third-party dependency breaking changes or deprecations. | Medium | Medium | Medium | Pin all dependency versions; use abstraction/wrapper layers; monitor upstream releases. |
| R5 | LLM provider API changes, pricing changes, or downtime impact Phase 3. | High | Medium | High | Abstract LLM provider behind pluggable interface; support self-hosted models (llama.cpp, Ollama). |
| R6 | PKI/CA integration proves more complex than estimated (Phase 2). | High | Medium | High | Early PoC in Phase 1; dedicated PKI design sprint; Vault integration as primary path. |
| R7 | Adoption resistance from development teams (another tool to manage). | Medium | High | High | Developer experience focus; CLI and API-first; Slack/IDE integrations; migration tooling. |
| R8 | Data residency and sovereignty requirements conflict with cloud LLM usage. | Medium | Medium | Medium | Support self-hosted LLM from Phase 3 launch; data processing locality controls. |

---

### 10. Success Criteria

| ID | Criterion | Measurement | Target |
|----|-----------|-------------|--------|
| SC1 | Phase 1 GA delivered on or before 2026-09-30. | Milestone date. | On-time delivery. |
| SC2 | All Phase 1 deliverable acceptance criteria met. | QA test pass rate. | 100% pass rate. |
| SC3 | Control plane API p95 latency. | Load test measurement. | < 200ms for CRUD operations. |
| SC4 | Connection Manager throughput. | Load test measurement. | 10,000 concurrent connections with < 500ms setup time. |
| SC5 | Agent resource footprint. | Production monitoring. | < 50 MB RAM, < 2% CPU (single core). |
| SC6 | Dashboard page load time. | Lighthouse/WebPageTest. | < 2 seconds (First Contentful Paint). |
| SC7 | Security review with zero critical/high findings. | SAST/DAST scan results. | Zero critical, zero high. |
| SC8 | User acceptance testing (UAT) score. | UAT survey (1–5 scale). | Average score >= 4.0. |
| SC9 | Documentation completeness. | Review checklist. | 100% of user-facing features documented. |

---

### 11. Budget Considerations

| Category | Estimate | Notes |
|----------|----------|-------|
| **Personnel (Phase 1, 3 months)** | $450K–$650K | 10–12 person team (see TeamStructure.md); blended rate assumed. |
| **Infrastructure (Dev/Test)** | $15K–$25K | Cloud instances for development and CI/CD; on-premise test lab hardware. |
| **Third-Party Tools & Licenses** | $10K–$20K | Monitoring tools, code quality tools, security scanning, Figma/design tools. |
| **LLM API Costs (Phase 3)** | $5K–$15K/month | Estimated API costs for AI Assistant during development and initial production. |
| **Training & Development** | $10K–$15K | PKI, mTLS, and ML training for team members. |
| **Contingency (15%)** | $75K–$110K | Buffer for scope changes, delays, and unforeseen complexity. |
| **Phase 1 Total Estimate** | **$550K–$835K** | All-in estimated cost for Phase 1 delivery. |

*Note: Budget figures are preliminary estimates pending final organizational approval. Infrastructure costs scale with cloud provider selection and team size.*

---

### 12. Approval

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Executive Sponsor | [To Be Completed] | | |
| Project Manager | [To Be Completed] | | |
| Engineering Manager | [To Be Completed] | | |
| Product Manager | [To Be Completed] | | |

---

*Document Status: Draft — Pending Stakeholder Review*
*Next Review: 2026-07-24*
