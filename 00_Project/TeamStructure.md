# Team Structure

## Narad — Enterprise Connectivity Platform

### Version: 1.0
### Date: 2026-07-17

---

## 1. Overview

This document defines the team structure required to deliver the Narad Enterprise Connectivity Platform across all four phases. Team composition scales as the project matures, with a leaner Phase 1 team growing to include ML and security specialists in later phases.

---

## 2. Organizational Chart

```
                          Executive Sponsor
                                 |
                          Product Owner
                                 |
                  +--------------+---------------+
                  |                              |
           Scrum Master                    Project Manager
                  |                              |
       +----------+----------+          +--------+--------+
       |          |          |          |        |        |
   Frontend    Backend   DevOps        QA    Security   Tech
     Dev        Dev      Engineer    Engineer Engineer  Writer
```

- **Solid lines:** Direct reporting / primary coordination.
- **Dotted lines:** Cross-functional collaboration; all engineers coordinate with Architect.

---

## 3. Roles & Responsibilities

### 3.1 Project Manager (PM)

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (full-time) |
| **Reports To** | Executive Sponsor / PMO |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Own the project schedule, milestones, and delivery commitments.
- Manage project budget, resource allocation, and vendor relationships.
- Track and report progress against the roadmap; maintain burndown and velocity charts.
- Facilitate cross-team communication and remove blockers.
- Manage risk register and escalate critical issues to the Executive Sponsor.
- Coordinate with stakeholders for requirements, feedback, and adoption planning.
- Run steering committee meetings and produce status reports (weekly/bi-weekly).
- Manage change requests and scope trade-offs.
- Ensure compliance with organizational project governance standards.

---

### 3.2 Product Owner (PO)

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (full-time) |
| **Reports To** | Executive Sponsor / VP of Product |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Define and prioritize the product backlog; write and refine user stories.
- Own the product vision, roadmap, and feature prioritization.
- Conduct user research, competitive analysis, and market validation.
- Define acceptance criteria for all features and user stories.
- Accept or reject completed work during sprint reviews.
- Act as the voice of the customer within the development team.
- Collaborate with UX designers (if separate) on user flows and interface design.
- Define and track key product metrics (adoption, engagement, NPS).
- Manage beta program and early adopter relationships.

---

### 3.3 Scrum Master

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (shared across teams) |
| **Reports To** | Engineering Manager / Agile Coach |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Facilitate all Scrum ceremonies: daily stand-ups, sprint planning, sprint review, retrospective.
- Coach the team on Agile principles, practices, and self-organization.
- Remove impediments and protect the team from external interruptions.
- Foster a culture of continuous improvement and psychological safety.
- Track team metrics (velocity, cycle time, throughput) and identify improvement areas.
- Coordinate dependencies between the Narad team and other organizational teams.
- Manage Jira/Linear/Azure DevOps board hygiene and sprint administration.

---

### 3.4 Solution Architect

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (full-time) |
| **Reports To** | Engineering Manager |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Define the overall system architecture, component decomposition, and data models.
- Design API contracts, communication protocols, and integration patterns.
- Make technology stack decisions and evaluate third-party libraries/services.
- Produce architecture decision records (ADRs) for all significant design choices.
- Define non-functional requirements: performance, scalability, security, availability.
- Review all major code contributions for architectural alignment.
- Design the database schema, migration strategy, and data lifecycle management.
- Define deployment architecture: Kubernetes manifests, Helm charts, bare-metal configurations.
- Evaluate and integrate third-party components (PostgreSQL, Redis, NATS, Vault, etc.).
- Own the technical roadmap alongside the Product Owner's feature roadmap.
- Mentor senior developers and conduct architecture brown-bag sessions.

---

### 3.5 Backend Developer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 3–4 (Phase 1); 5–6 (Phase 2+); 7–8 (Phase 3+) |
| **Reports To** | Engineering Manager / Tech Lead |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Design, implement, and test backend services (Go or Rust).
- Implement REST and gRPC APIs following OpenAPI 3.1 specifications.
- Build the Server Registry, Software Registry, API Registry services.
- Implement the Connection Manager with circuit breaking, retry, and load balancing.
- Build the Tunnel Engine with mTLS, multiplexing, and NAT traversal (Phase 2).
- Implement Service Discovery, Routing Engine, and Health Monitoring (Phase 2).
- Build the Alert Engine and Self Healing Engine (Phase 2).
- Implement the Documentation Module and Knowledge Base (Phase 3).
- Build the RCA Engine with event correlation and dependency graph traversal (Phase 3).
- Implement HA, Multi-DC, and DR capabilities (Phase 4).
- Integrate with external systems: Vault (PKI), Prometheus (metrics), PagerDuty (alerts), LLM APIs (AI).
- Write unit tests, integration tests, and performance benchmarks.
- Participate in code reviews and pair programming sessions.
- Contribute to CLI tool (`naradctl`) development.

**Skill Requirements:**

- Proficiency in Go or Rust (primary backend language).
- Deep understanding of distributed systems, consensus algorithms, and network programming.
- Experience with gRPC, Protocol Buffers, and OpenAPI.
- Knowledge of PostgreSQL, Redis, and message brokers (NATS, RabbitMQ).
- Familiarity with Kubernetes and container orchestration.
- Understanding of mTLS, PKI, and cryptographic primitives (Phase 2+).
- Experience with ML model integration or RAG pipelines (Phase 3+).

---

### 3.6 Frontend Developer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 2–3 (Phase 1); 3–4 (Phase 3+) |
| **Reports To** | Engineering Manager / Frontend Tech Lead |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Design and implement the Narad Dashboard as a React-based single-page application.
- Build the Topology Explorer with interactive force-directed graph visualization (D3.js/vis.js/Cytoscape.js).
- Implement all dashboard views: Overview, Service Detail, Alerts, Topology, Reports, Compliance.
- Build the Documentation and Knowledge Base UI (Phase 3).
- Implement the AI Assistant chat interface (Phase 3).
- Build RCA report viewer and incident timeline UI (Phase 3).
- Ensure WCAG 2.1 AA accessibility compliance across all UI components.
- Implement responsive design for desktop and tablet viewports.
- Write unit tests (Jest, React Testing Library) and E2E tests (Playwright, Cypress).
- Implement RBAC-aware UI — hide/show components based on user permissions.
- Build custom dashboard builder (drag-and-drop widgets).
- Optimize rendering performance for large datasets (virtual scrolling, canvas rendering).

**Skill Requirements:**

- Expert-level proficiency in React with TypeScript.
- Experience with data visualization libraries (D3.js, vis.js, ECharts).
- Deep understanding of modern CSS (Flexbox, Grid, CSS Modules, or Tailwind).
- Experience with GraphQL or REST API consumption.
- WebSocket and real-time data handling experience.
- Accessibility (WCAG 2.1) implementation experience.
- State management (Redux Toolkit, Zustand, or similar).
- Familiarity with monorepo tooling (Turborepo, Nx, or similar).

---

### 3.7 DevOps Engineer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (Phase 1); 2 (Phase 2+) |
| **Reports To** | Engineering Manager |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Design, implement, and maintain CI/CD pipelines (GitHub Actions, GitLab CI, or Jenkins).
- Manage build, test, and deployment automation for all services.
- Set up and manage Kubernetes clusters for development, staging, and production.
- Write and maintain Helm charts, Kustomize overlays, and infrastructure-as-code (Terraform, Pulumi).
- Manage container image building, scanning, and registry (Docker, Podman, Harbor).
- Set up monitoring, logging, and alerting for the Narad platform itself (Prometheus, Grafana, Loki, ELK).
- Manage PostgreSQL, Redis, and NATS/RabbitMQ infrastructure.
- Implement secrets management and PKI integration with Vault.
- Set up network policies, firewalls, and security groups.
- Manage DNS, load balancers, and ingress controllers.
- Automate release processes: canary deployments, blue-green, rollbacks.
- Support air-gapped deployment capabilities.
- Manage development and test environments; enable self-service for developers.
- Implement backup and disaster recovery for platform data.
- Performance test infrastructure and optimize resource utilization.

**Skill Requirements:**

- Expert-level Kubernetes administration and troubleshooting.
- Infrastructure-as-Code experience (Terraform, Pulumi, or Crossplane).
- CI/CD pipeline design and implementation.
- Linux system administration and shell scripting.
- Networking fundamentals: DNS, TLS, load balancing, firewalls.
- Experience with observability stack (Prometheus, Grafana, Loki, OpenTelemetry).
- Secrets management experience (Vault, Sealed Secrets, SOPS).
- Database administration (PostgreSQL, Redis).

---

### 3.8 QA Engineer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (Phase 1); 2 (Phase 2+) |
| **Reports To** | Engineering Manager / QA Lead |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Define the overall test strategy: unit, integration, E2E, performance, security, accessibility.
- Write and maintain automated test suites (API tests, E2E tests, performance tests).
- Build and maintain test infrastructure and test data factories.
- Perform manual exploratory testing for new features and edge cases.
- Define and track quality metrics: test coverage, defect density, defect leakage, MTTR.
- Conduct accessibility testing (WCAG 2.1 AA) — automated (axe-core) and manual.
- Perform performance and load testing (k6, Locust, or JMeter).
- Run chaos engineering experiments (Phase 2+).
- Conduct API contract testing (Pact or similar) between services.
- Participate in bug triage and root cause analysis for production issues.
- Validate acceptance criteria during sprint review.
- Drive a shift-left quality culture: developers own unit tests; QA owns integration and up.

**Skill Requirements:**

- Test automation experience (Playwright, Cypress, or Selenium for UI; Go test / pytest for backend).
- Performance testing tooling (k6, Locust, JMeter).
- API testing (Postman, REST-assured, or custom frameworks).
- Accessibility testing tools and standards (WCAG 2.1, axe-core, screen readers).
- SQL proficiency for data validation.
- Experience with chaos engineering tools (Chaos Mesh, Litmus) (Phase 2+).

---

### 3.9 Security Engineer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 0.5 (Phase 1 — shared/consulting); 1 (Phase 2+) |
| **Reports To** | CISO / Security Director (dotted line to Engineering Manager) |
| **Phase Involvement** | All phases (part-time in Phase 1, full-time Phase 2+) |

**Responsibilities:**

- Define security requirements and threat model for the Narad platform.
- Conduct security architecture reviews and sign off on designs involving auth, encryption, and secrets.
- Design mTLS and PKI architecture for inter-service communication (Phase 2).
- Implement and manage the internal CA (or Vault PKI integration) (Phase 2).
- Integrate SAST (Static Application Security Testing) and DAST (Dynamic Application Security Testing) into CI/CD.
- Conduct regular vulnerability scanning and penetration testing.
- Perform dependency vulnerability scanning (Snyk, Dependabot, Trivy).
- Define RBAC model and audit logging requirements.
- Ensure platform meets SOC 2, ISO 27001, PCI-DSS compliance requirements.
- Review and approve authentication and authorization implementations.
- Conduct security code reviews for critical paths (auth, crypto, networking).
- Manage security incident response for the Narad platform.

**Skill Requirements:**

- Deep understanding of network security, TLS/mTLS, and PKI.
- Experience with Vault, Cert-Manager, or similar PKI automation.
- Application security testing (SAST, DAST, penetration testing).
- Knowledge of compliance frameworks (SOC 2, ISO 27001, PCI-DSS, HIPAA).
- Container and Kubernetes security best practices.
- Identity and access management (OIDC, SAML, JWT, RBAC).
- Security auditing and logging practices.

---

### 3.10 Technical Writer

| Attribute | Detail |
|-----------|--------|
| **Headcount** | 1 (Phase 1, ramping up in Phase 3) |
| **Reports To** | Product Manager / Engineering Manager |
| **Phase Involvement** | All phases |

**Responsibilities:**

- Write and maintain operator documentation: installation, configuration, operations guides.
- Write and maintain developer documentation: API references, SDK guides, integration tutorials.
- Produce architecture and concept documentation for the Narad platform.
- Write user guides for the Dashboard, CLI, and each module.
- Create release notes for each version release.
- Collaborate with QA to document known issues and workarounds.
- Write and maintain knowledge base seed content (Phase 3).
- Develop documentation templates and style guides.
- Manage content for the (future) Narad documentation website.
- Collect and incorporate documentation feedback from users and support.
- Ensure documentation meets WCAG accessibility standards.

**Skill Requirements:**

- Technical writing experience for developer and operator audiences.
- Proficiency with Markdown, static site generators (Docusaurus, Hugo, or MkDocs).
- Ability to read and understand code (Go, TypeScript) and API specifications (OpenAPI, Protobuf).
- Diagramming skills (Mermaid.js, PlantUML, or similar).
- Experience with versioned documentation workflows.
- Familiarity with infrastructure, networking, and distributed systems concepts.

---

## 4. Team Size by Phase

| Role | Phase 1<br>(Q3 2026) | Phase 2<br>(Q4 2026) | Phase 3<br>(Q2 2027) | Phase 4<br>(Q4 2027) |
|------|:---:|:---:|:---:|:---:|
| Project Manager | 1 | 1 | 1 | 1 |
| Product Owner | 1 | 1 | 1 | 1 |
| Scrum Master | 0.5 | 0.5 | 0.5 | 0.5 |
| Solution Architect | 1 | 1 | 1 | 1 |
| Backend Developer | 4 | 6 | 8 | 7 |
| Frontend Developer | 2 | 2 | 4 | 3 |
| DevOps Engineer | 1 | 2 | 2 | 2 |
| QA Engineer | 1 | 2 | 2 | 2 |
| Security Engineer | 0.5 | 1 | 1 | 1 |
| Technical Writer | 0.5 | 0.5 | 1 | 1 |
| **Total** | **12.5** | **17** | **21.5** | **19.5** |

*Fractional counts (0.5) indicate shared resources across multiple projects or part-time allocation.*

---

## 5. Key Competencies (Team-Wide)

The following competencies must be present across the team (not necessarily in every individual):

| Competency | Required From | Critical For |
|------------|---------------|--------------|
| **Go/Rust Development** | Backend Developers, Architect | All backend services. |
| **React/TypeScript** | Frontend Developers | Dashboard, Topology Explorer, AI Chat UI. |
| **Distributed Systems** | Backend Developers, Architect | Connection Manager, Service Discovery, HA. |
| **Network Programming** | Backend Developers, Security Engineer | Tunnel Engine, mTLS, routing. |
| **Kubernetes** | DevOps Engineer, Backend Developers | Deployment, scaling, operations. |
| **mTLS / PKI / Cryptography** | Security Engineer, Backend Developers | Secure tunnels, authentication. |
| **Data Visualization** | Frontend Developers | Topology Explorer, dashboards. |
| **AI/ML Integration** | Backend Developers (Phase 3+) | AI Assistant, Predictive Analytics. |
| **Security & Compliance** | Security Engineer | Audit, compliance, authentication. |
| **Performance Testing** | QA Engineer | Load, stress, and soak testing. |
| **Technical Writing** | Technical Writer | Documentation, knowledge base. |

---

## 6. Communication Plan

| Meeting | Frequency | Participants | Purpose |
|---------|-----------|-------------|---------|
| Daily Stand-up | Daily (15 min) | Development Team, Scrum Master | Status, blockers, coordination. |
| Sprint Planning | Bi-weekly (2–4 hrs) | Full Team, PO, SM | Sprint backlog and commitment. |
| Sprint Review | Bi-weekly (1 hr) | Full Team, Stakeholders | Demo completed work; gather feedback. |
| Sprint Retrospective | Bi-weekly (1 hr) | Development Team, SM | Continuous improvement. |
| Backlog Refinement | Weekly (1 hr) | PO, Architect, Senior Devs | Groom and estimate backlog items. |
| Architecture Review | Bi-weekly (1 hr) | Architect, Senior Devs, Security | Review designs and ADRs. |
| Stakeholder Update | Bi-weekly (30 min) | PM, PO, Executive Sponsor | Progress, risks, decisions needed. |
| Cross-Team Sync | Weekly (30 min) | PM, Other Project PMs | Dependency coordination. |
| Security Review | Monthly (1 hr) | Security Engineer, Architect | Security posture, vulnerabilities, compliance. |

---

## 7. Collaboration Tools

| Tool | Purpose |
|------|---------|
| **Jira / Linear** | Backlog management, sprint tracking, bug tracking. |
| **Confluence / Notion** | Project documentation, ADRs, meeting notes. |
| **GitHub / GitLab** | Source control, code review, CI/CD. |
| **Slack / Microsoft Teams** | Daily communication, alerts, stand-up reminders. |
| **Figma** | UI/UX design, wireframes, prototypes. |
| **Miro / Lucidchart** | Architecture diagrams, brainstorming, retrospectives. |
| **Zoom / Google Meet** | Video conferencing for remote team members. |
| **PagerDuty / OpsGenie** | On-call rotation and incident alerting (for platform itself). |

---

## 8. Onboarding Plan

New team members joining during any phase shall undergo the following onboarding:

| Day | Activity |
|-----|----------|
| Day 1 | Team welcome; access provisioning; tool setup; project overview presentation. |
| Day 2–3 | Read project charter, scope, roadmap, architecture docs; watch recorded demos. |
| Day 4–5 | Set up local development environment; run platform locally; complete "first bug" fix. |
| Day 6–10 | Shadow a senior team member; pair program on a current sprint backlog item. |
| Day 11+ | Begin independent contribution with code review from a senior team member. |

---

*Document Status: Draft*
*Next Review: 2026-07-24*
