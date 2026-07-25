# Development Lifecycle - Narad Platform

**Project:** Narad – Universal Connectivity & Communication Platform
**Version:** 1.0
**Document Type:** Process Specification
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

## 1. Overview

The Narad development lifecycle follows a **"Knowledge Base First"** philosophy as mandated by the Business Requirements Specification (BRS). Every feature, module, and architectural decision must be preceded by documentation, designed before coded, and audited before deployment.

### The Narad Development Cycle

```
Knowledge Base First
    → Architecture Approval
        → UI/UX Approval
            → Database Design
                → API Design
                    → Sprint Development
                        → Testing
                            → Documentation Update
                                → Re-Audit
                                    → Next Sprint
```

This is **not** a classic waterfall model — sprints happen within the context of continuous delivery, but each new module must go through this gateway cycle before sprint development begins.

---

## 2. Phase-by-Phase Specification

---

### Phase 1: Knowledge Base First

**Duration:** 2-5 days (before any code is written)
**Owner:** Tech Writer + Product Owner + Architect

#### Description

Before any development begins, the team must create comprehensive knowledge base artifacts that define what is being built, why, and how it relates to existing components.

#### Required Artifacts

| Artifact | Description | Template / Location |
|---|---|---|
| Feature Brief | 1-2 page overview: problem statement, proposed solution, scope, out-of-scope, success criteria | `docs/features/{feature-name}/brief.md` |
| Domain Model | Entities, relationships, attributes relevant to this feature | `docs/features/{feature-name}/domain-model.md` |
| User Stories | List of user stories with acceptance criteria | Project management tool (Jira/Linear) |
| Impact Analysis | Which existing modules/systems are affected; dependency changes | `docs/features/{feature-name}/impact-analysis.md` |
| Glossary | New terms introduced; definitions | `docs/glossary.md` (updated) |
| Research Notes | Investigation of similar solutions, technology evaluation, trade-offs | `docs/features/{feature-name}/research.md` |
| FAQ Draft | Anticipated questions from users, developers, and operations | `docs/FAQ/{feature-name}.md` |

#### Approval Criteria

- All artifacts reviewed by Tech Lead and Product Owner
- Impact analysis reviewed and approved by Architecture team
- User stories estimated (t-shirt size: S/M/L/XL) for roadmap planning
- Glossary terms consistent with existing terminology

#### Gate: Knowledge Base Approval
**Approver:** Product Owner + Tech Lead
**Pass Criteria:** All artifacts created, reviewed, and approved. No "TBD" or placeholder content in critical sections.

---

### Phase 2: Architecture Approval

**Duration:** 3-7 days
**Owner:** Solution Architect + Tech Lead

#### Description

The architectural design phase translates the knowledge base into a technical blueprint. This includes system design, component interaction, data flow, security model, and technology choices.

#### Required Artifacts

| Artifact | Description |
|---|---|
| Architecture Decision Record (ADR) | Formal record of architectural decisions: context, decision, consequences, alternatives considered. Stored in `docs/architecture/adr/` with sequential numbering |
| System Design Document | Component diagram, sequence diagrams for key flows, deployment architecture, scaling strategy |
| Technology Evaluation | If new technology introduced: evaluation matrix, PoC results, risk assessment, license compliance |
| Security Design | Authentication flow, authorization model, data encryption (at-rest and in-transit), threat model (STRIDE or similar), security assumptions and trust boundaries |
| Performance Budget | Latency budgets, throughput targets, resource limits, scaling thresholds |
| Integration Design | How this module integrates with existing Narad components: APIs consumed, events published/subscribed, database tables accessed, shared services |
| Failure Mode Analysis | What can go wrong? How does the system degrade? Recovery procedures. Circuit breakers and timeouts defined |

#### Approval Criteria

- ADR follows project template and is linked to the feature
- System design reviewed in architecture review meeting (required attendees: all architects, tech leads)
- Security design reviewed by security team
- Performance budget approved by SRE/Operations
- No new technology introduced without explicit approval from CTO or VP Engineering
- All integration points identified and coordinated with owners of dependent systems

#### Gate: Architecture Approval
**Approver:** Architecture Review Board (ARB): Lead Architect + Security Architect + Tech Lead + SRE Lead
**Pass Criteria:** ADR approved, design reviewed, security signed off, performance budget accepted, all integration dependencies acknowledged by owners.

---

### Phase 3: UI/UX Approval

**Duration:** 3-5 days
**Owner:** UX Designer + Frontend Lead

#### Description

All user-facing features require UI/UX design approval before development. This ensures consistency with the Narad design system and validates usability.

#### Required Artifacts

| Artifact | Description |
|---|---|
| Wireframes | Low-fidelity layouts for all new screens and major modifications. Shows information architecture and user flow |
| High-Fidelity Mockups | Pixel-perfect designs using the Narad design system. Includes all states: default, hover, active, disabled, loading, empty, error, edge cases (long text, no data, etc.) |
| Interactive Prototype | Clickable prototype for complex workflows (optional, required for flows with > 3 steps or conditional logic) |
| User Flow Diagram | End-to-end flow showing all screens, decision points, and states |
| Accessibility Review | How the design meets WCAG 2.1 AA: color contrast ratios, keyboard navigation plan, screen reader compatibility, focus order |
| Responsive Design | Designs for desktop (1920px), laptop (1366px), tablet (1024px). Mobile not required for admin tools but considered for dashboards |
| Design Handoff | Zeplin/Figma inspect links with design tokens, spacing, typography specs. All components linked to design system library |

#### Approval Criteria

- UX review: usability heuristics evaluation (Nielsen's 10 heuristics)
- Design system consistency review: all components from design system, no custom deviations without justification
- Accessibility checklist completed and passed
- Responsive designs verified at all breakpoints
- Prototype tested with at least 2 target users (internal or stakeholder)

#### Gate: UI/UX Approval
**Approver:** UX Lead + Frontend Lead + Product Owner
**Pass Criteria:** All artifacts reviewed and approved. Accessibility review passed. Prototype usability test completed with positive feedback.

---

### Phase 4: Database Design

**Duration:** 2-5 days
**Owner:** Database Architect + Backend Lead

#### Description

All data persistence requirements must be modeled, normalized, indexed, and migration-planned before development begins.

#### Required Artifacts

| Artifact | Description |
|---|---|
| Entity Relationship Diagram (ERD) | Complete ERD showing new tables, relationships to existing tables, cardinality, foreign keys |
| Table Definitions | Per-table specification: column name, data type, constraints (NOT NULL, UNIQUE, CHECK), default values, description |
| Index Strategy | Which indexes are created and why: primary keys, foreign keys, query patterns with expected WHERE/JOIN clauses, partial indexes, covering indexes |
| Migration Plan | Forward (up) and reverse (down) migrations. Data migration scripts if schema changes affect existing data. Rollback strategy |
| Data Retention Policy | How long data is kept, archiving strategy, partitioning strategy for large tables |
| Query Patterns | Catalog of expected queries: SELECT, JOIN patterns, estimated row counts, expected frequency |
| Performance Budget | Per-query performance targets: p50 < 10ms, p95 < 50ms, p99 < 100ms |
| Data Integrity Rules | Application-level constraints not expressible in SQL: cross-table validation, business rule enforcement, eventual consistency windows |

#### Approval Criteria

- ERD reviewed and no normalization violations (3NF minimum; denormalization with explicit justification)
- Index strategy reviewed for: no missing indexes for query patterns, no redundant indexes, no unused indexes from previous sprints
- Migration reversible (down migration tested on copy of production schema)
- No data loss risk in migration (verified with dry-run on production-sized dataset)
- Query patterns reviewed for N+1 potential
- Partitioning plan for tables expected to exceed 100M rows

#### Gate: Database Design Approval
**Approver:** Database Architect + Backend Lead
**Pass Criteria:** ERD approved, indexes verified, migrations tested, performance budget accepted.

---

### Phase 5: API Design

**Duration:** 2-5 days
**Owner:** API Architect + Backend Lead

#### Description

API-first design: define the contract before implementation. This enables parallel frontend/backend development, generates documentation automatically, and supports contract testing.

#### Required Artifacts

| Artifact | Description |
|---|---|
| OpenAPI 3.1 Specification | Complete API spec with: paths, methods, parameters, request bodies, response schemas, error schemas, authentication requirements, examples |
| API Design Rationale | Why this design? Alternatives considered. Trade-offs documented (REST vs gRPC vs GraphQL, pagination strategy, error format) |
| API Versioning Plan | Version lifecycle: when v1 stabilizes, when v2 is planned, deprecation timeline, sunset policy |
| Rate Limiting Plan | Per-endpoint rate limits: anonymous, authenticated, agent, admin tiers. Burst allowance. Throttle response format |
| Error Catalog | All possible error responses with error codes, messages, and remediation suggestions |
| gRPC Service Definitions | If using gRPC: protobuf service definitions with RPC methods, request/response messages, streaming specifications, error codes |
| WebSocket Event Definitions | If using WebSocket: event types, payload schemas, subscription topics, reconnection protocol |
| API Test Suite | Contract tests for all endpoints: happy path, error paths, edge cases, auth scenarios |
| API Documentation | Auto-generated from OpenAPI spec, deployed to docs portal. Includes code examples (curl, Go, Python, JavaScript) |

#### Approval Criteria

- API follows REST conventions defined in `APIStandards.md`
- OpenAPI spec validates against OpenAPI 3.1 schema
- All endpoints have documented authentication requirements
- Pagination consistent across all list endpoints
- Error format consistent with project standard
- gRPC services follow protobuf style guide
- Versioning strategy documented and backward compatibility confirmed (or breaking changes explicitly noted)
- Contract tests written and passing (can be run against mock server)

#### Gate: API Design Approval
**Approver:** API Architect + Backend Lead + Frontend Lead (consuming side)
**Pass Criteria:** OpenAPI spec validated and approved. Contract tests defined. API review meeting held. Frontend team confirms API meets their needs.

---

### Phase 6: Sprint Development

**Duration:** 1-2 sprints per major feature (2-4 weeks)
**Owner:** Development Team

#### Description

The actual implementation phase. Development follows the sprint plan (`SprintPlan.md`) and sprinting rules (`SprintingRules.md`).

#### Required Artifacts

| Artifact | Description |
|---|---|
| Sprint Backlog | Committed stories and tasks for this sprint |
| Code | Feature implementation in Go (Control Center), Rust (Agent), TypeScript/React (Frontend) |
| Unit Tests | All new code covered by unit tests |
| Integration Tests | Service and API integration tests |
| CI/CD Pipeline | Automated build, test, security scan, and deployment |

#### Development Activities

1. Daily standups (15 min)
2. Code review on every PR
3. Continuous integration (every push triggers build + test)
4. Feature flags for incomplete features in shared branches
5. Regular merges to `develop` (at least daily; no long-lived feature branches)

#### Key Rules

- **No direct pushes to `main` or `develop`** — everything goes through PR.
- **Commit messages follow Conventional Commits:** `feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `perf:`, `chore:`, `ci:`
- **Branch naming:** `feature/{feature-name}`, `fix/{bug-id}`, `chore/{description}`, `release/{version}`
- **Task tracking:** Every PR linked to a task/story in the project tracker.

---

### Phase 7: Testing

**Duration:** Overlaps with development; dedicated testing sprint for large features
**Owner:** QA Engineer + Development Team

#### Description

Comprehensive testing phase ensuring the feature meets all acceptance criteria, is free of regressions, and meets quality gates.

#### Required Artifacts

| Artifact | Description |
|---|---|
| Test Plan | Test strategy, scope, test cases, test data requirements, environment requirements |
| Test Cases | Detailed test cases: test ID, description, preconditions, steps, expected results, actual results, status |
| Unit Test Report | Coverage %, pass/fail, uncovered code analysis |
| Integration Test Report | API and service integration test results |
| E2E Test Report | Critical user journey test results |
| Performance Test Report | Throughput, latency, resource usage under load. Comparison with performance budget |
| Security Test Report | SAST, DAST, dependency scan results |
| Accessibility Test Report | WCAG 2.1 AA compliance report |
| Bug Report | All bugs found, categorized by severity, with reproduction steps |
| Test Summary Report | Executive summary for stakeholders |

#### Testing Phases

1. **Unit Testing:** Developer-written. Must pass before PR review.
2. **Integration Testing:** Automated in CI. Test service interactions, database operations, API contracts.
3. **System Testing:** End-to-end in staging environment. Full feature workflows.
4. **Performance Testing:** Load, stress, soak, and spike tests as applicable.
5. **Security Testing:** SAST in CI, DAST on staging, penetration testing for critical security features.
6. **User Acceptance Testing (UAT):** Stakeholder validation. Product Owner signs off.
7. **Regression Testing:** Full regression suite run. No existing functionality broken.

#### Definition of Done for Testing

- [ ] All test cases executed and passing
- [ ] Code coverage meets or exceeds baseline
- [ ] Zero CRITICAL or HIGH bugs open
- [ ] Performance within budget
- [ ] Security scan clear (no HIGH/CRITICAL)
- [ ] Accessibility scan clear
- [ ] UAT signed off by Product Owner
- [ ] Test summary report published

---

### Phase 8: Documentation Update

**Duration:** 1-2 days per sprint (continuous, with dedicated time on Fridays)
**Owner:** Tech Writer + Development Team

#### Description

Documentation is not an afterthought — it is a sprint deliverable. Every feature update must update the documentation.

#### Required Updates

| Document | Update Trigger |
|---|---|
| API Documentation | Any API change |
| Architecture Documentation | Any design change, new ADR |
| Admin Guide | Admin-facing features, configuration changes, new settings |
| User Guide | User-facing features, UI changes |
| Developer Guide | Internal APIs, development setup changes, tooling updates |
| Runbooks | New alert scenarios, new failure modes, new recovery procedures |
| Knowledge Base | New troubleshooting guides, best practices, FAQ |
| Release Notes | Accumulated changes for next release |
| Changelog | Every merge to `develop` |
| Database Documentation | Schema changes, migration guide |
| Deployment Documentation | New services, config changes, scaling procedures |
| Security Documentation | New security features, updated threat model |

#### Documentation Review Process

1. Developer writes initial documentation (or updates existing).
2. Tech Writer reviews for clarity, consistency, grammar, and completeness.
3. Product Owner reviews user-facing docs for accuracy.
4. Documentation deployed to staging docs portal.
5. Link checker run; broken links fixed.
6. Documentation deployed to production docs portal.

#### Gate: Documentation Approval
**Approver:** Tech Writer + Product Owner
**Pass Criteria:** All required docs updated. No broken links. Reviewers approved.

---

### Phase 9: Re-Audit

**Duration:** 2-3 days
**Owner:** Audit Team / Independent Reviewer (can be peer team member)

#### Description

The re-audit phase is a comprehensive review of the completed feature against the original requirements, architectural decisions, and quality standards. This is a critical gate that ensures the "Continuous Audit Cycle" (see `ContinuousAuditCycle.md`) is maintained.

#### Audit Checklist

**Functional Audit:**
- [ ] All acceptance criteria from user stories are met
- [ ] All defined user flows work end-to-end
- [ ] Edge cases from design phase are handled
- [ ] Error states display appropriate messages
- [ ] Feature works in all supported environments (dev, staging; production-readiness assessed)

**Code Audit:**
- [ ] Code review comments resolved (not just addressed — resolved)
- [ ] No TODO/FIXME without linked ticket
- [ ] Dead code removed
- [ ] Code complexity within limits
- [ ] No anti-patterns detected

**Architecture Audit:**
- [ ] Implementation matches approved architecture design
- [ ] No unintentional coupling introduced
- [ ] New dependencies properly isolated behind interfaces
- [ ] Circuit breakers and timeouts implemented as designed

**Security Audit:**
- [ ] Input validation on all entry points
- [ ] Authentication and authorization checks on all protected endpoints
- [ ] Secrets not exposed in logs, code, or config files
- [ ] Data encrypted at rest and in transit as designed
- [ ] Dependency vulnerabilities addressed

**Performance Audit:**
- [ ] Response times within budget
- [ ] Resource usage within limits
- [ ] Database queries optimized (EXPLAIN ANALYZE reviewed)
- [ ] No memory leaks detected
- [ ] Concurrent access handled correctly

**Documentation Audit:**
- [ ] All documentation artifacts updated
- [ ] API docs match implementation
- [ ] Runbooks tested (can someone actually follow them?)
- [ ] Code comments accurate (not stale or misleading)

#### Audit Report

The re-audit produces an **Audit Report** (`docs/audit-reports/{feature-name}-{date}.md`) containing:
- Audit summary (pass/fail per category)
- Findings with severity (Blocker, Major, Minor, Observation)
- Recommendations
- Re-audit date (if findings require follow-up)

#### Gate: Re-Audit Approval
**Approver:** Lead Architect + Tech Lead + Security Reviewer
**Pass Criteria:** Zero Blocker findings. All Major findings addressed or deferred with explicit approval. Audit report published.

---

### Phase 10: Next Sprint

**Description**

Upon successful completion of all gates, the feature is ready for the next sprint or for release preparation. The cycle restarts for the next feature in the backlog.

#### Transition Checklist

- [ ] All gates passed (Knowledge Base → Architecture → UI/UX → Database → API → Development → Testing → Documentation → Re-Audit)
- [ ] Audit report closed (all findings resolved)
- [ ] Feature merged to `develop`
- [ ] Feature flagged appropriately (on/off/default state)
- [ ] Team capacity assessed for next sprint
- [ ] Backlog refined and prioritized for next sprint planning
- [ ] Lessons learned from this cycle documented in retrospective

---

## 3. Roles and Responsibilities

| Role | Phase Gates They Approve |
|---|---|
| Product Owner | Knowledge Base, UI/UX, Documentation |
| Tech Lead | Knowledge Base, Architecture, API Design, Re-Audit |
| Lead Architect | Architecture, Database Design, API Design, Re-Audit |
| Security Architect | Architecture (security review), Re-Audit (security audit) |
| SRE Lead | Architecture (performance budget), Re-Audit (performance audit) |
| UX Lead | UI/UX |
| Frontend Lead | UI/UX, API Design (consumer review) |
| Database Architect | Database Design |
| API Architect | API Design |
| Tech Writer | Knowledge Base, Documentation |
| QA Engineer | Testing |
| Development Team | Sprint Development, Testing (unit + integration) |

---

## 4. Artifact Lifecycle

All artifacts follow this lifecycle:

```
DRAFT → IN_REVIEW → APPROVED → PUBLISHED → (UPDATED) → ARCHIVED
```

- **DRAFT:** Author creating content. Visible to author and reviewers.
- **IN_REVIEW:** Submitted for review. Visible to reviewers and author.
- **APPROVED:** Reviewers approved. Visible to team. Ready for publication.
- **PUBLISHED:** Deployed to docs portal. Visible to all stakeholders.
- **UPDATED:** New version created. Previous version archived.
- **ARCHIVED:** Superseded version. Retained for history but marked as outdated.

---

## 5. Exception Process

If a gate cannot be fully completed before development begins (e.g., UI/UX design for a complex feature needs iterative feedback), an **Exception Request** must be filed:

1. **Identify:** Which gate is being deferred and why
2. **Mitigation:** What steps are taken to reduce risk (e.g., build behind feature flag, use placeholder UI)
3. **Commitment:** When will the deferred gate activities be completed? (Must be before feature is released to production)
4. **Approval:** Tech Lead + Product Owner must approve
5. **Tracking:** Exception recorded in project tracker with deadline

---

## 6. Continuous Improvement

After each complete cycle (all gates traversed for a feature), the team reviews the process itself:

- **Cycle Time:** How long did the full cycle take? Was it appropriate for the feature size?
- **Bottlenecks:** Which gate took longest? Why? Can it be parallelized?
- **Rework:** How much rework was caused by incomplete or incorrect artifacts?
- **Gate Effectiveness:** Did any gate fail to catch issues that should have been caught?
- **Process Changes:** Propose improvements to the lifecycle for future cycles.

---

## Appendix A: Artifact Templates

All required templates are maintained in `docs/templates/`:
- `adr-template.md` — Architecture Decision Record
- `domain-model-template.md` — Domain model
- `api-design-template.md` — API design rationale
- `test-plan-template.md` — Test plan
- `audit-report-template.md` — Audit report

## Appendix B: Tooling

| Activity | Tool |
|---|---|
| Diagrams | Mermaid (in markdown) or draw.io |
| API Design | Stoplight Studio, Swagger Editor, or VS Code OpenAPI extension |
| Database Design | dbdiagram.io, DBeaver ERD, or pgModeler |
| UI/UX Design | Figma |
| Prototyping | Figma prototyping or similar |
| Documentation | MkDocs / Docusaurus |
| Project Tracking | Jira / Linear / Azure DevOps |
