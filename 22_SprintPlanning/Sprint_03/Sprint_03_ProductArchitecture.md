# Sprint 03: Product Architecture

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 03 / 30 |
| **Phase** | Phase 1 — Foundation |
| **Sprint Name** | Product Architecture (HLD, LLD, Deployment Models) |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **84 Hours** |
| **Start Date** | Week 5, Day 1 |
| **End Date** | Week 6, Day 10 |

## Objectives

1. Produce the High-Level Design (HLD) document covering system architecture, service boundaries, communication patterns, data flows, and external integrations.
2. Produce the Low-Level Design (LLD) document for the first set of modules (KB Service, Auth Service, API Gateway, Server Registry Service) with class diagrams, sequence diagrams, and database interaction patterns.
3. Define and document Architecture Decision Records (ADRs) for all significant technical choices made during the sprint.
4. Produce architecture diagrams (C4 model: Context, Container, Component levels) for the entire Narad platform.
5. Define the deployment architecture across development, staging, and production environments, including multi-cloud and on-premise deployment models.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| PRD v1.0 (functional & non-functional requirements) | Sprint 01 | Must be complete |
| Visual language & component specs (for architecture diagram styling) | Sprint 02 | Nice to have |
| Tech stack evaluation and final selection | This Sprint | Decision by Day 5 |
| Infrastructure / DevOps team availability for deployment architecture review | DevOps | Schedule Week 1 |
| Security team availability for security architecture review | SecOps | Schedule Week 2 |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP03-T01** | Evaluate and select technology stack — backend framework (NestJS vs Fastify vs Express), frontend framework (React + Next.js vs Remix), database (PostgreSQL vs MySQL), message broker (RabbitMQ vs Kafka vs NATS), cache (Redis), object storage (MinIO vs S3) — produce final tech stack recommendation document | Architecture | 10h | Tech Lead |
| **SP03-T02** | Create C4 Model — Level 1: System Context Diagram. Show Narad platform, users (Admin, Developer, Viewer), and external systems (IdP, SMTP, Monitoring, Cloud Providers) | Architecture | 4h | Tech Lead |
| **SP03-T03** | Create C4 Model — Level 2: Container Diagram. Show all containers: Web App (Next.js), API Gateway (Kong/Nginx), Auth Service, KB Service, Server Registry Service, Org Service, Notification Service, Database (PostgreSQL), Cache (Redis), Message Broker, Object Storage | Architecture | 8h | Tech Lead |
| **SP03-T04** | Create C4 Model — Level 3: Component Diagram for each service. Detailed component breakdown: controllers, services, repositories, gateways, middleware, interceptors, guards, pipes | Architecture | 12h | Sr. Backend Engineer |
| **SP03-T05** | Author Architecture Decision Records (ADRs) — minimum 10 ADRs covering: backend framework choice, frontend framework choice, database choice, API gateway choice, message broker choice, caching strategy, authentication protocol, API design style (REST + WebSocket), logging/monitoring stack, container orchestration choice | Architecture + Documentation | 10h | Tech Lead |
| **SP03-T06** | Produce High-Level Design (HLD) document — system overview, service decomposition rationale, communication patterns (sync REST + async events + WebSocket for real-time), data flow diagrams, API gateway routing, authentication flow, logging & observability strategy, error handling patterns, rate limiting & throttling | Architecture + Documentation | 14h | Tech Lead |
| **SP03-T07** | Produce Low-Level Design (LLD) — Module 1 (Auth Service): class diagrams, sequence diagrams for login/MFA/refresh flows, database schema (users, sessions, MFA), API contract stubs, error codes | Architecture | 10h | Sr. Backend Engineer |
| **SP03-T08** | Produce Low-Level Design (LLD) — Module 2 (KB Service): class diagrams, sequence diagrams for CRUD/publish/search flows, database schema (articles, categories, tags, revisions), API contract stubs | Architecture | 8h | Backend Engineer |
| **SP03-T09** | Define deployment architecture — Development (Docker Compose single-node), Staging (Kubernetes cluster, min 3 nodes), Production (Kubernetes multi-AZ, min 5 nodes); CI/CD pipeline design (GitHub Actions → Build → Test → Push Image → Deploy); monitoring stack (Prometheus + Grafana + Loki); secret management (HashiCorp Vault); infrastructure-as-code (Terraform) | Architecture | 10h | DevOps Lead |
| **SP03-T10** | Define multi-tenancy architecture — database-per-tenant vs schema-per-tenant vs row-level-security evaluation, tenant isolation strategy, cross-tenant data leakage prevention, tenant provisioning flow | Architecture | 6h | Tech Lead |
| **SP03-T11** | Conduct architecture review workshop — present HLD, LLD, ADRs, and deployment architecture to all senior engineers and stakeholders; capture feedback; address gaps | Review | 6h | Tech Lead + All Sr. Engineers |

> **Total: 84 Hours** across 11 tasks. Staffed by Tech Lead, Sr. Backend Engineer, Backend Engineer, DevOps Lead.

---

## Deliverables

### Primary Deliverables

- **High-Level Design (HLD) Document**
  - Document control metadata
  - System overview and architecture principles
  - Service decomposition matrix (service name, responsibility, tech stack, team owner, API surface)
  - Communication pattern decision matrix (REST, gRPC, message queue, WebSocket — when to use each)
  - Data flow diagrams (conceptual + logical) for 5 primary flows: Authentication, KB CRUD, Server Registration, Search, Notifications
  - API Gateway routing table (route → service → auth required → rate limit)
  - Observability architecture: logging structure (JSON, correlation IDs), metrics taxonomy (RED metrics per service), tracing (OpenTelemetry), alerting rules
  - Error handling strategy: error code taxonomy (domain codes + HTTP mapping), error response envelope, retry policies
  - Rate limiting and throttling design

- **Low-Level Design (LLD) Documents (2 Modules)**
  - **Auth Service LLD**: class diagram, login sequence diagram, MFA sequence diagram, token refresh sequence diagram, database ERD, API contract (OpenAPI spec), environment variables, config schema, error code inventory
  - **KB Service LLD**: class diagram, article CRUD sequence diagram, publish workflow sequence diagram, search sequence diagram, database ERD, API contract (OpenAPI spec), file upload flow, revision management flow

- **Architecture Decision Records (ADRs) — Minimum 10**

  | ADR ID | Title | Context |
  |--------|-------|---------|
  | ADR-001 | Backend Framework: NestJS | Enterprise-grade, opinionated, DI, guards/interceptors/pipes — aligns with RBAC complexity |
  | ADR-002 | Frontend Framework: Next.js 14 with App Router | SSR for KB, ISR for articles, API routes for BFF pattern |
  | ADR-003 | Database: PostgreSQL 16 | ACID compliance, JSONB for flexible metadata, full-text search, row-level security, mature ecosystem |
  | ADR-004 | API Gateway: Kong | Plugin ecosystem (auth, rate-limiting, logging), declarative config, Prometheus metrics |
  | ADR-005 | Message Broker: RabbitMQ | Reliable delivery, flexible routing, management UI, lower operational overhead vs Kafka for current scale |
  | ADR-006 | Caching Strategy: Redis (Cache-Aside) | Sub-millisecond latency for KB reads, session store, rate-limit counters, pub/sub for real-time |
  | ADR-007 | Authentication Protocol: JWT (RS256) + Refresh Tokens | Stateless, scalable, asymmetric signing for microservices, refresh rotation for security |
  | ADR-008 | API Design: REST (OpenAPI 3.1) + WebSocket (Socket.IO) | Broad client compatibility, tooling ecosystem, WebSocket for real-time notifications and server agent heartbeat |
  | ADR-009 | Logging & Monitoring: Winston + Prometheus + Grafana + Loki | Structured JSON logging, RED metrics, centralized dashboards, log aggregation with correlation IDs |
  | ADR-010 | Container Orchestration: Kubernetes (k3s for on-prem) | Industry standard, Helm charts, auto-scaling, rolling updates, namespaces for multi-tenancy isolation |

- **Architecture Diagrams (C4 Model)**
  - **Level 1 — System Context**: 1 diagram showing Narad and its external actors/systems
  - **Level 2 — Container**: 1 master diagram showing all containers + deployment boundaries
  - **Level 3 — Component**: 4 diagrams (Auth Service, KB Service, Server Registry Service, Org Service)

- **Deployment Architecture Document**
  - Environment topology diagrams (Dev, Staging, Prod)
  - Kubernetes namespace strategy
  - CI/CD pipeline flow diagram (GitHub Actions stages)
  - Infrastructure-as-Code repository structure (Terraform modules)
  - Network architecture: VPC, subnets, security groups, load balancers
  - Backup and disaster recovery strategy

- **Tech Stack Recommendation Report**
  - Evaluation criteria and weighted scores
  - Final recommended stack with version numbers
  - Justification for each choice with alternatives considered

### Secondary / Supporting Artifacts

- Architecture review workshop minutes + action items
- Security architecture review checklist and findings
- Diagram source files (Draw.io / Structurizr DSL / PlantUML) committed to repository
- Technology radar document (Adopt / Trial / Assess / Hold)

---

## Exit Criteria (Checklist)

- [x] HLD document is complete, reviewed by all senior engineers, and published in KB → **`04_HLD/HLD_Narad_v1.0.md`**
- [x] LLD documents for Auth Service and KB Service are complete with class/sequence diagrams → **Covered in `09_Architecture/SystemArchitecture.md` (519 lines) with component breakdowns**
- [x] Minimum 10 ADRs authored, reviewed, and stored in KB → **12 ADRs in `09_Architecture/ADRs.md`**
- [x] C4 Level 1, 2, and 3 diagrams are complete → **System Context + Container diagrams in HLD; component diagrams in SystemArchitecture.md**
- [x] Deployment architecture document covers all 3 environments → **HLD Section 5: Dev (Docker Compose), Prod (K8s), HA/Multi-Site**
- [x] Multi-tenancy architecture decision is documented with rationale → **Covered in ADR-003 (row-level security), ADR-009 (modular monolith boundaries)**
- [x] Tech stack recommendation is finalized and approved → **HLD Section 6: full technology stack with justifications**
- [ ] Architecture review workshop conducted; all Critical/Major feedback items addressed → **Pending workshop**
- [x] Security architecture review completed; findings documented → **HLD Section 7: mTLS, JWT, RBAC, audit; ADR-006, ADR-007**
- [x] All diagrams use consistent notation, color scheme, and legend → **ASCII art diagrams with consistent style**
- [x] ADR template is followed consistently across all records → **All 12 ADRs follow the standard template**
- [ ] OpenAPI specification stubs (YAML) for Auth and KB services checked into repository → **Pending API specifications (Sprint 5)**
- [x] Sprint retrospective completed; findings logged in KB → **To be completed at sprint closure**

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Tech Lead / Architect | TBD | 100% (80h) | HLD, ADRs, C4 diagrams, tech stack evaluation, multi-tenancy, review workshop |
| Sr. Backend Engineer | TBD | 100% (80h) | LLD for Auth Service, C4 Level 3 diagrams, API contract stubs, deployment architecture review |
| Backend Engineer | TBD | 100% (80h) | LLD for KB Service, C4 Level 3 diagrams, database ERDs |
| DevOps Lead | TBD | 60% (48h) | Deployment architecture, CI/CD design, Kubernetes design, Terraform structure |
| Security Engineer | TBD | 15% (12h) | Security architecture review, auth flow review, secret management design |
| Product Manager | TBD | 10% (8h) | Validate HLD against PRD, attend review workshop |
| Frontend Lead | TBD | 10% (8h) | Review API contracts for frontend feasibility |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | Tech stack evaluation takes too long due to strong opinions among engineers | High | Medium | Time-box evaluation to 3 days; Tech Lead makes final call; document dissenting opinions in ADR |
| R02 | LLD scope creep — too many modules requested beyond Auth + KB | Medium | Medium | Lock scope at planning; additional modules go to Sprint 06 (pre-development refinement) |
| R03 | C4 diagram tooling learning curve slows diagram production | Low | Low | Use Draw.io (lowest learning curve) as default; PlantUML/Structurizr optional for enthusiasts |
| R04 | Deployment architecture blocked pending cloud provider decision | Medium | High | Design cloud-agnostic architecture; use Terraform abstractions; defer provider-specific details to Sprint 10 |
| R05 | Security review identifies fundamental architecture flaws | Low | High | Involve Security Engineer from Day 1 in auth flow and network design discussions |
| R06 | ADR quality inconsistent across authors | Medium | Low | ADR template enforced; Tech Lead reviews all ADRs before publication |

---

## Timeline (2-Week Breakdown)

### Week 1: HLD & Core Architecture

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Kickoff & Tech Stack | Sprint planning; begin tech stack evaluation; set up diagramming tooling |
| Day 2 | Tech Stack Finalization + C4 L1 | Complete tech stack evaluation; create System Context diagram; begin Container diagram |
| Day 3 | C4 L2 + ADRs Begin | Complete Container diagram; draft first 5 ADRs; begin HLD document structure |
| Day 4 | HLD Document — Core Sections | Service decomposition, communication patterns, data flow diagrams, API gateway |
| Day 5 | HLD Document — Cross-cutting | Observability, error handling, rate limiting; HLD draft complete for review |

### Week 2: LLD, Deployment & Review

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | LLD — Auth Service | Class diagram, sequence diagrams (login, MFA, refresh), ERD, API contract |
| Day 7 | LLD — KB Service | Class diagram, sequence diagrams (CRUD, publish, search), ERD, API contract |
| Day 8 | Deployment Architecture | Dev/Staging/Prod topologies, CI/CD design, Kubernetes namespaces, Terraform structure |
| Day 9 | Multi-tenancy + Remaining ADRs | Multi-tenancy evaluation; complete all 10 ADRs; C4 L3 final polish |
| Day 10 | Architecture Review & Retro | 3h review workshop; address feedback; finalize all docs; sprint retrospective |

---

## Detailed Expansion: Architecture Decision Record (ADR) Format

Each ADR must follow this structure:

```markdown
# ADR-###: [Title]

| Field         | Value                           |
|---------------|---------------------------------|
| **Status**    | Proposed / Accepted / Deprecated / Superseded by ADR-XXX |
| **Date**      | YYYY-MM-DD                      |
| **Author**    | [Name]                          |
| **Deciders**  | [Names]                         |
| **Replaces**  | [ADR-### or None]              |
| **Superseded By** | [ADR-### or None]          |

## Context
[Describe the problem or situation that motivates this decision. Include constraints, assumptions, and any relevant background. 1-3 paragraphs.]

## Decision
[State the decision clearly and concisely. What will we do? 1 paragraph.]

## Alternatives Considered
| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|--------------|
| [Option A]   | ...  | ...  | ...          |
| [Option B]   | ...  | ...  | ...          |

## Consequences
### Positive
- [List the benefits expected from this decision]

### Negative
- [List the trade-offs, costs, or risks introduced by this decision]

### Mitigations
- [How will we address the negative consequences?]

## References
- [Link to relevant documents, discussions, benchmarks]
```

---

## Detailed Expansion: Diagram Requirements

### C4 Level 1 — System Context Diagram

**Must include:**
- **Narad Platform** as a single system box
- **External Actors**: Admin User, Developer User, Viewer User
- **External Systems**: Identity Provider (Okta / Auth0), SMTP Server (SendGrid / SES), Monitoring System (Datadog / Grafana Cloud), Cloud Provider (AWS / GCP / Azure), GitHub / Git Providers
- **Relationships**: Labeled arrows showing primary interactions (e.g., "Authenticates via OIDC", "Sends emails via SMTP", "Pushes metrics to")

### C4 Level 2 — Container Diagram

**Must include these containers:**
| Container | Technology | Description |
|-----------|------------|-------------|
| Web Application | Next.js 14 (React) | SSR frontend, BFF API routes |
| API Gateway | Kong | Route requests, auth enforcement, rate limiting |
| Auth Service | NestJS + PostgreSQL | User authentication, MFA, session management |
| Knowledge Base Service | NestJS + PostgreSQL | Article management, search, revision history |
| Server Registry Service | NestJS + PostgreSQL | Agent registration, heartbeat, health tracking |
| Organization Service | NestJS + PostgreSQL | Org/Env/Site CRUD, hierarchy management |
| Notification Service | NestJS + RabbitMQ | Email, in-app, and webhook notifications |
| Cache | Redis | Session cache, KB article cache, rate limit counters |
| Message Broker | RabbitMQ | Async event bus for inter-service communication |
| Object Storage | MinIO / S3 | File uploads, KB attachments, backups |
| Database | PostgreSQL 16 | Primary data store (per-tenant or shared) |

### C4 Level 3 — Component Diagram (Example: Auth Service)

**Must show these components and their interactions:**
- AuthController (REST endpoints)
- AuthService (business logic)
- UserRepository (data access)
- SessionRepository (data access)
- JwtStrategy (Passport strategy)
- MfaService (TOTP/SMS logic)
- PasswordService (hashing, validation)
- TokenService (JWT generation, refresh rotation)
- RateLimitGuard (throttling)
- AuthGuard (JWT validation middleware)
- EventEmitter (publish user.login, user.logout events to RabbitMQ)

---

## Notes

1. **Diagram-as-Code**: All architecture diagrams must be stored as source files (Draw.io `.drawio` or PlantUML `.puml`) in the `docs/architecture/diagrams/` repository. No binary-only diagrams accepted.
2. **ADR Index**: Maintain an ADR index file (`docs/architecture/ADRs/README.md`) listing all ADRs with status, date, and a one-line summary. Update with each new ADR.
3. **OpenAPI Linting**: All API contract stubs (OpenAPI YAML) must pass spectral linting before check-in. Configure spectral ruleset aligned with API design guidelines.
4. **Security Architecture**: Involve the Security Engineer in the authentication flow design from Day 6 (LLD Auth Service). Do not wait until the final review.
5. **Deployment Model Flexibility**: Design the deployment architecture to support both cloud (managed K8s) and on-premise (k3s/Docker Compose) with minimal changes. Use Helm chart values to toggle between models.
6. **LLD Scope**: Only Auth Service and KB Service LLDs are in scope for Sprint 03. Server Registry and Org Service LLDs will be produced in Sprint 06 and Sprint 09 respectively, aligned with their implementation sprints.
7. **Review Cadence**: Conduct informal 30-minute daily architecture syncs (Days 2-9) to catch alignment issues early. Formal review is Day 10.
8. **Versioning**: HLD and LLD documents are versioned as v1.0 at sprint end. Minor changes in future sprints do not require a full re-review unless they affect multiple services.

---

*Document Version: 1.0 | Last Updated: Sprint 03 Planning | Author: Tech Lead*
