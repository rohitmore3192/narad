# Narad Master Test Plan

## Document Information

| Field | Value |
|-------|-------|
| **Document ID** | NARAD-TP-001 |
| **Version** | 1.0 |
| **Status** | Approved |
| **Author** | QA Team |
| **Approved By** | Engineering Manager |
| **Last Updated** | 2026-07-17 |
| **Classification** | Internal - Confidential |

---

## Table of Contents

1. [Test Strategy Overview](#test-strategy-overview)
2. [Test Levels](#test-levels)
3. [Test Environment Requirements](#test-environment-requirements)
4. [Test Data Management](#test-data-management)
5. [Test Automation Framework](#test-automation-framework)
6. [Defect Management Process](#defect-management-process)
7. [Test Deliverables](#test-deliverables)
8. [Entry and Exit Criteria](#entry-and-exit-criteria)
9. [Risk-Based Testing Approach](#risk-based-testing-approach)
10. [Roles and Responsibilities](#roles-and-responsibilities)
11. [Test Schedule](#test-schedule)

---

## Test Strategy Overview

### Guiding Principles

1. **Shift-Left Testing:** Testing begins at the requirements phase; no feature is "done" until tested.
2. **Risk-Based Prioritization:** High-risk components (auth, task execution, agent communication) receive deeper testing.
3. **Automation First:** All regression tests and API tests are automated. Manual testing reserved for exploratory and UX validation.
4. **Continuous Testing:** Tests run on every commit, PR, and merge to main branch.
5. **Production-Like Environments:** Staging mirrors production configuration and scale (at reduced capacity).
6. **Measurable Quality:** Every test phase has defined entry/exit criteria and quality gates.

### Testing Approach by Module

| Module | Unit Tests | Integration Tests | API Tests | UI Tests | Performance | Security |
|--------|-----------|-------------------|-----------|----------|-------------|----------|
| Authentication & RBAC | Yes | Yes | Yes | Yes | Yes | Yes |
| Agent Management | Yes | Yes | Yes | Yes | Yes | Yes |
| Task Scheduling | Yes | Yes | Yes | Yes | Yes | No |
| Task Execution Engine | Yes | Yes | Yes | No | Yes | No |
| Artifact Management | Yes | Yes | Yes | Yes | Yes | Yes |
| Log Streaming | Yes | Yes | Yes | Yes | Yes | No |
| Monitoring & Metrics | Yes | Yes | Yes | Yes | No | No |
| Configuration Management | Yes | Yes | Yes | Yes | No | Yes |
| Notification System | Yes | Yes | Yes | Yes | No | No |
| API Gateway | Yes | Yes | Yes | No | Yes | Yes |
| Database Layer | Yes | Yes | No | No | Yes | Yes |
| CLI Tool | Yes | Yes | No | No | No | No |

### Test Pyramid

```
           ┌─────┐
           │ UAT │  5%  - Manual, exploratory, acceptance
          ┌┴─────┴┐
          │  UI   │  10% - E2E UI flows (Cypress/Playwright)
         ┌┴───────┴┐
         │   API   │  25% - Integration, contract, API tests
        ┌┴─────────┴┐
        │   Unit    │  60% - Unit tests per module
       └─────────────┘
```

---

## Test Levels

### 1. Unit Testing

| Aspect | Detail |
|--------|--------|
| **Scope** | Individual functions, methods, classes in isolation |
| **Coverage Target** | >= 80% line coverage, >= 70% branch coverage |
| **Framework** | Go: `testing` + `testify`; Frontend: `vitest` |
| **Mocking** | Go: `gomock`/`mockery`; Frontend: `MSW` |
| **Execution** | On every commit (pre-push hook) and CI pipeline |
| **Ownership** | Developers |
| **Tool** | `go test -race -coverprofile=coverage.out ./...` |
| **Reports** | Coverage JSON for CI analysis, HTML for developers |

**Key Unit Test Scenarios:**

- Input validation (valid, boundary, invalid, null, empty)
- Error handling paths
- Business logic branches
- Data transformation correctness
- Concurrency safety (race condition detection)
- State machine transitions
- Token/session lifecycle

### 2. Integration Testing

| Aspect | Detail |
|--------|--------|
| **Scope** | Interactions between modules, database operations, API integration |
| **Coverage Target** | All API endpoints, all database operations, all gRPC services |
| **Framework** | Go: `testcontainers-go`; API: `supertest` / `REST Assured` |
| **Environment** | Dockerized services (PostgreSQL, Redis, MinIO) per test run |
| **Data** | Seeded test data per test suite; reset between suites |
| **Execution** | On every PR and merge to main |
| **Ownership** | Developers + QA Engineers |

**Integration Test Categories:**

| Category | Count (Est.) | Description |
|----------|-------------|-------------|
| Database Integration | 40 | CRUD operations, migrations, constraints, transactions |
| Redis Integration | 15 | Cache operations, pub/sub, session store |
| API Integration | 80 | REST endpoint flows, pagination, filtering, sorting |
| gRPC Integration | 25 | Agent ↔ NCC communication flows |
| MinIO/S3 Integration | 10 | Artifact upload/download, bucket operations |
| Notification Integration | 10 | Email, webhook, Slack notification dispatch |
| Auth Integration | 20 | Login, token refresh, RBAC enforcement, SSO |

### 3. System Testing

| Aspect | Detail |
|--------|--------|
| **Scope** | End-to-end workflows across all components |
| **Environment** | Dedicated staging environment (mirrors production) |
| **Data** | Anonymized production-like data set |
| **Execution** | After integration tests pass on main branch; daily in CI |
| **Ownership** | QA Engineers |
| **Duration** | ~4 hours for full suite |

**System Test Scenarios:**

| # | Scenario | Priority | Modules Involved |
|---|----------|----------|-----------------|
| 1 | User registers → logs in → creates org → invites member → member accepts | P0 | Auth, RBAC, Notifications |
| 2 | Admin registers agent → agent connects → agent sends heartbeat → agent appears in dashboard | P0 | Agent, NCC, WebSocket |
| 3 | User creates task → task scheduled → task dispatched to agent → agent executes → result returned | P0 | Tasks, Agent, Artifacts |
| 4 | Multiple tasks queued → priority-based scheduling → tasks execute in order | P1 | Tasks, Agent |
| 5 | Agent disconnects mid-task → task reassigned → new agent completes | P0 | Agent, Tasks |
| 6 | Large artifact upload (>1GB) → upload resumes after interruption → upload completes | P1 | Artifacts |
| 7 | Configuration change pushed → all agents receive update → agents apply config | P1 | Configuration, Agent |
| 8 | NCC restart → all agents reconnect → in-progress tasks resume | P0 | Agent, Tasks |
| 9 | Concurrent task limit reached → new tasks queue → queue drains as tasks complete | P1 | Tasks |
| 10 | All notification channels (email, Slack, webhook) triggered → all delivered | P1 | Notifications |

### 4. User Acceptance Testing (UAT)

| Aspect | Detail |
|--------|--------|
| **Scope** | Business workflows validated by stakeholders |
| **Environment** | UAT environment (separate from staging) |
| **Data** | Sanitized production data or custom UAT dataset |
| **Execution** | End of each sprint for completed features; formal UAT before release |
| **Ownership** | Product Owner + QA + Selected end users |
| **Duration** | 2-3 days per sprint; 1 week for release UAT |

**UAT Acceptance Criteria:**

- All P0 user stories pass
- >= 95% of P1 user stories pass
- No P0 defects remain open
- <= 5 P1 defects remain open (with documented workarounds)
- Product Owner sign-off obtained

### 5. Performance Testing

See detailed specification in [PerformanceTesting.md](PerformanceTesting.md).

| Aspect | Detail |
|--------|--------|
| **Scope** | Load, stress, endurance, spike, scalability |
| **Environment** | Performance test environment (matches production sizing) |
| **Tools** | k6 (primary), JMeter (legacy), wrk2 (micro-benchmarks) |
| **Execution** | Weekly on staging; pre-release on performance environment |
| **Ownership** | Performance Engineer + SRE |

### 6. Security Testing

See detailed specification in [SecurityTesting.md](SecurityTesting.md).

| Aspect | Detail |
|--------|--------|
| **Scope** | SAST, DAST, dependency scanning, penetration testing |
| **Environment** | Staging (DAST), CI pipeline (SAST), dedicated (pen test) |
| **Tools** | SonarQube, OWASP ZAP, Trivy, Snyk |
| **Execution** | SAST/Dependency: every commit; DAST: weekly; Pen Test: quarterly |
| **Ownership** | Security Engineer + DevOps |

---

## Test Environment Requirements

### Environment Matrix

| Environment | Purpose | Infrastructure | Data | Refresh Frequency | Access |
|------------|---------|---------------|------|-------------------|--------|
| **Dev** | Local development, unit tests | Developer machine / Docker Compose | Generated / seeded | Per test run | Developers |
| **CI** | Automated test execution | GitHub Actions / Jenkins runners | Seeded | Per pipeline run | CI system |
| **Integration** | Integration and API tests | Isolated Kubernetes namespace | Anonymized subset | After each main merge | Dev + QA |
| **Staging** | System, E2E, and regression tests | Kubernetes (mirrors prod at 50% scale) | Anonymized production data | Daily | Dev + QA + SRE |
| **Performance** | Load and stress testing | Kubernetes (mirrors prod sizing) | Synthetic load data | Before each test cycle | Perf + SRE |
| **Security** | DAST, penetration testing | Kubernetes (mirrors staging) | Staging data | Before each test cycle | Security + SRE |
| **UAT** | User acceptance testing | Kubernetes (separate from staging) | Sanitized production data | Per sprint | QA + PM + Users |
| **Production** | Smoke tests, synthetic monitoring | Production Kubernetes | Production data | N/A | SRE (read-only monitoring) |

### Environment Configuration

```yaml
# Environment sizing
environments:
  staging:
    ncc:
      replicas: 2
      cpu: "2"
      memory: "4Gi"
    postgres:
      replicas: 1
      cpu: "2"
      memory: "4Gi"
    redis:
      replicas: 1
      cpu: "1"
      memory: "2Gi"

  performance:
    ncc:
      replicas: 3
      cpu: "4"
      memory: "8Gi"
    postgres:
      replicas: 1
      cpu: "4"
      memory: "8Gi"
      storage: "100Gi"
    redis:
      replicas: 1
      cpu: "2"
      memory: "4Gi"

  production:
    ncc:
      replicas: 3
      cpu: "4"
      memory: "8Gi"
    postgres:
      replicas: 2  # Primary + read replica
      cpu: "4"
      memory: "16Gi"
      storage: "500Gi"
    redis:
      replicas: 2  # Primary + replica
      cpu: "2"
      memory: "4Gi"
```

### Environment Provisioning

All environments provisioned via:

```bash
# Create new environment
helm upgrade --install narad-{env} ./charts/narad \
  -f charts/narad/values-{env}.yaml \
  --namespace narad-{env} \
  --create-namespace

# Seed test data
./scripts/seed-test-data.sh --env {env} --scenario {scenario}
```

---

## Test Data Management

### Data Types

| Data Type | Source | Refresh Method | Sensitivity |
|-----------|--------|---------------|-------------|
| **Synthetic** | Scripts/generators | On demand | None - generated values |
| **Anonymized Production** | Production dump → anonymization | Daily automated job | Anonymized |
| **Fixed Test Fixtures** | YAML/JSON/SQL files | Version controlled | None |
| **Dynamic Test Data** | Created by test execution | Per test cleanup | None |

### Anonymization Rules

```
Production Data → Anonymization Pipeline → Test Data

Anonymization rules:
  - Emails:         user@domain.com → test_user_XXXXX@narad-test.internal
  - Names:          John Smith     → Test User XXXXX
  - Passwords:      All reset to fixed test password
  - API Keys:       All revoked, test keys generated
  - IP Addresses:   192.168.x.x   → 10.0.0.x
  - Phone Numbers:  All → +1-555-000-XXXX
  - Credit Cards:   Removed entirely
  - File Artifacts: Replaced with test artifacts of equivalent size
```

### Data Subsetting Strategy

```
Production DB (500GB) → Subset → Test DB (10GB)

Subset criteria:
  - All user types represented (admin, operator, viewer)
  - 100 most recent organizations
  - All active agents (truncate history to 30 days)
  - Last 10,000 tasks
  - All configuration templates
  - All RBAC policies and roles
```

### Test Data Lifecycle

```
┌──────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│ Generate │────▶│  Deploy  │────▶│   Use    │────▶│  Cleanup │
└──────────┘     └──────────┘     └──────────┘     └──────────┘
    │                                                      │
    └──────────────── Refresh Cycle ───────────────────────┘
```

---

## Test Automation Framework

### Recommended Framework Stack

| Layer | Tool | Rationale |
|-------|------|-----------|
| **Unit (Go)** | `testing` + `testify` + `gomock` | Native Go tooling, widely adopted |
| **Unit (Frontend)** | `vitest` + `@testing-library/react` | Fast, modern, Vite-native |
| **API (Go)** | `httptest` + `testcontainers-go` | In-process testing with real dependencies |
| **API (Cross-platform)** | `Playwright` API testing | Cross-language, good assertion library |
| **E2E / UI** | `Playwright` | Multi-browser, auto-wait, trace viewer |
| **Contract** | `Pact` | Consumer-driven contract testing |
| **Performance** | `k6` (primary), `JMeter` (complex scenarios) | k6: code-first, JMeter: GUI for complex flows |
| **Accessibility** | `axe-core` + `Playwright` | Automated a11y checks |
| **BDD** | `Godog` (Go Cucumber) | Gherkin-based for business scenarios |

### CI Pipeline Integration

```yaml
# GitHub Actions Workflow for Tests
name: Test Suite

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: golangci/golangci-lint-action@v5
      - run: cd web && npm run lint

  unit-tests:
    needs: lint
    runs-on: ubuntu-24.04
    strategy:
      matrix:
        go-version: ["1.22", "1.23"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go-version }}
      - run: go test -race -coverprofile=coverage.out -covermode=atomic ./...
      - run: go tool cover -func=coverage.out
      - uses: codecov/codecov-action@v4
        with:
          file: coverage.out
          flags: unittests

  frontend-tests:
    needs: lint
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 20
      - run: cd web && npm ci
      - run: cd web && npm run test -- --coverage

  integration-tests:
    needs: unit-tests
    runs-on: ubuntu-24.04
    services:
      postgres:
        image: postgres:16-alpine
        env:
          POSTGRES_DB: narad_test
          POSTGRES_USER: narad
          POSTGRES_PASSWORD: test
        ports: ["5432:5432"]
      redis:
        image: redis:7-alpine
        ports: ["6379:6379"]
      minio:
        image: minio/minio:latest
        env:
          MINIO_ROOT_USER: minioadmin
          MINIO_ROOT_PASSWORD: minioadmin
        ports: ["9000:9000"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - run: go test -tags=integration ./test/integration/... -v -count=1

  api-tests:
    needs: integration-tests
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: docker compose -f docker-compose.test.yml up -d
      - run: ./scripts/wait-for-health.sh
      - run: cd test/api && npx playwright test --reporter=html
      - uses: actions/upload-artifact@v4
        if: failure()
        with:
          name: api-test-report
          path: test/api/playwright-report/

  e2e-tests:
    needs: api-tests
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: docker compose -f docker-compose.test.yml up -d
      - run: cd test/e2e && npx playwright test --reporter=html
      - uses: actions/upload-artifact@v4
        if: failure()
        with:
          name: e2e-test-report
          path: test/e2e/playwright-report/

  security-scan:
    needs: unit-tests
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: aquasecurity/trivy-action@master
      - uses: sonarsource/sonarqube-scan-action@v2
```

### Test Reporting

| Report Type | Tool | Frequency | Audience |
|-------------|------|-----------|----------|
| Unit Test Coverage | Codecov / SonarQube | Per commit | Developers |
| Integration Test Results | GitHub Actions Summary | Per PR | Developers + QA |
| E2E Test Report | Playwright HTML Report | Per main merge | QA + POs |
| Flaky Test Detection | Custom GitHub Action | Daily | QA Lead |
| Test Execution Dashboard | Grafana | Real-time | All stakeholders |

---

## Defect Management Process

### Defect Lifecycle

```
┌────────┐     ┌──────────┐     ┌─────────┐     ┌─────────┐
│  New   │────▶│ Assigned │────▶│ In Fix  │────▶│ Resolved│
└────────┘     └──────────┘     └─────────┘     └────┬────┘
     ▲                                                │
     │                              ┌──────────────────┤
     │                              │                  │
     │                         ┌────▼─────┐     ┌──────▼─────┐
     └─────────────────────────│ Reopened │◀────│  Verified   │
                               └──────────┘     └────────────┘
                                     ▲
                                     │
                               ┌─────┴──────┐
                               │ Not a Bug   │
                               │ Duplicate   │
                               │ Won't Fix   │
                               └────────────┘
```

### Defect Severity Classification

| Severity | Definition | Response SLA | Examples |
|----------|-----------|-------------|----------|
| **S0 - Blocker** | System unavailable, data loss, security breach | Immediate (24/7) | NCC down, database corrupted, auth bypass |
| **S1 - Critical** | Core functionality broken, no workaround | < 4 hours | Task execution fails for all tasks, agents cannot connect |
| **S2 - Major** | Feature broken but workaround exists | < 24 hours | Single endpoint returns 500, UI rendering issue |
| **S3 - Minor** | Cosmetic, non-blocking issue | Next sprint | Typo in UI, missing tooltip, UI alignment |
| **S4 - Trivial** | Enhancement request, suggestion | Backlog | Performance improvement, UX refinement |

### Defect Triage Process

| Meeting | Frequency | Attendees | Purpose |
|---------|-----------|-----------|---------|
| Daily Triage | Daily (15 min) | QA Lead, Engineering Manager | Triage new bugs, assign severity |
| Sprint Bug Review | Per sprint (30 min) | QA, Dev Lead, PM | Review open bugs, prioritize fixes |
| Release Bug Triage | Pre-release | QA, Dev Lead, PM, SRE | Go/No-Go decision based on open bugs |

### Defect Template

```markdown
## Defect Summary
**Title:** [Concise description of the issue]
**Severity:** S0 / S1 / S2 / S3 / S4
**Environment:** dev / staging / production
**Found By:** QA / Developer / User / Automated Test
**Found On:** YYYY-MM-DD

## Steps to Reproduce
1. Step 1
2. Step 2
3. ...

## Expected Behavior
[What should happen]

## Actual Behavior
[What actually happens]

## Evidence
- Screenshots: [URL or attachment]
- Logs: [Relevant log lines]
- Video: [URL]
- API Response: [Response body]

## Impact
- Affected users: [number / percentage]
- Workaround available: Yes / No
- If yes, describe workaround:
```

---

## Test Deliverables

### Deliverable Matrix

| Deliverable | Phase | Owner | Format | Review |
|-------------|-------|-------|--------|--------|
| Test Plan (this document) | Planning | QA Lead | Markdown (git) | Engineering + PM |
| Test Cases | Per sprint | QA Engineers | Test management tool / Git | QA Lead |
| Test Scripts (automated) | Per sprint | QA + Developers | Code (git) | Code review |
| Test Data Sets | Per sprint | QA Engineers | SQL / YAML / JSON | QA Lead |
| Traceability Matrix | Per sprint | QA Lead | Spreadsheet / Tool | PM |
| Unit Test Coverage Report | CI automated | CI pipeline | Codecov / SonarQube | Developers |
| Integration Test Report | Per PR / merge | CI pipeline | GitHub Actions | Dev + QA |
| E2E Test Report | Per merge to main | CI pipeline | Playwright HTML | QA + PM |
| Performance Test Report | Weekly / Per release | Performance Engineer | PDF / Markdown | SRE + PM |
| Security Test Report | Weekly / Quarterly | Security Engineer | PDF | CISO + PM |
| UAT Sign-off | Before release | Product Owner | Signed document | PM |
| Release Test Summary | Before release | QA Lead | Markdown | All stakeholders |
| Defect Report | Weekly | QA Lead | Grafana / Jira | All stakeholders |
| Test Closure Report | End of release | QA Lead | Markdown | Engineering + PM |

### Test Case Template

```markdown
## Test Case
**ID:** TC-{MODULE}-{NNNN}
**Title:** [Descriptive title]
**Priority:** P0 / P1 / P2 / P3
**Type:** Functional / Integration / Performance / Security / UI
**Sprint:** Sprint NN

## Preconditions
- [List setup, data, configuration needed]

## Test Steps
| Step # | Action | Expected Result |
|--------|--------|----------------|
| 1 | [Action] | [Expected] |
| 2 | [Action] | [Expected] |

## Test Data
[Reference to test data set or inline data]

## Postconditions
- [Cleanup steps, state after test]

## Automation
- **Automated:** Yes / No
- **Script:** [path/to/test/script]
- **CI Job:** [job name]
```

### Traceability Matrix

| Requirement ID | Requirement | Test Case IDs | Status |
|---------------|-------------|---------------|--------|
| REQ-AUTH-001 | User login with email/password | TC-AUTH-0001, TC-AUTH-0002 | Passed |
| REQ-AUTH-002 | JWT token refresh | TC-AUTH-0010, TC-AUTH-0011 | Passed |
| REQ-AGENT-001 | Agent registration via token | TC-AGENT-0001 to TC-AGENT-0005 | Passed |
| REQ-AGENT-005 | Agent heartbeat monitoring | TC-AGENT-0020 to TC-AGENT-0025 | In Progress |
| REQ-TASK-001 | Task creation and scheduling | TC-TASK-0001 to TC-TASK-0010 | Passed |
| REQ-TASK-010 | Task retry on failure | TC-TASK-0050 to TC-TASK-0055 | Not Started |

---

## Entry and Exit Criteria

### Unit Testing

| | Criteria |
|---|---------|
| **Entry** | Code compiles; linting passes; unit test file exists |
| **Exit** | >= 80% line coverage; >= 70% branch coverage; all tests pass; no race conditions |

### Integration Testing

| | Criteria |
|---|---------|
| **Entry** | Unit tests pass; test environment provisioned; test data seeded |
| **Exit** | All integration tests pass; no P0/P1 integration defects; API contract tests pass |

### System Testing

| | Criteria |
|---|---------|
| **Entry** | Integration tests pass; staging environment deployed; anonymized data loaded; all services healthy |
| **Exit** | All P0/P1 scenarios pass; <= 3 P2 defects open with documented workarounds; no S0/S1 defects open |

### Performance Testing

| | Criteria |
|---|---------|
| **Entry** | System tests pass; performance environment provisioned at production scale; load scripts validated |
| **Exit** | All KPIs within thresholds; no resource exhaustion; no degradation under sustained load; throughput meets spec |

### Security Testing

| | Criteria |
|---|---------|
| **Entry** | System tests pass; security environment provisioned; scan tools configured |
| **Exit** | No critical/high vulnerabilities; OWASP Top 10 covered; dependency scan clean; pen test report with no P0 findings |

### UAT

| | Criteria |
|---|---------|
| **Entry** | System tests pass; security tests pass; UAT environment provisioned; user stories marked "Ready for UAT" |
| **Exit** | All P0 user stories accepted; >= 95% P1 stories accepted; Product Owner signed off; no P0 UAT defects |

### Release

| | Criteria |
|---|---------|
| **Entry** | All test phases exit criteria met; release notes drafted; deployment runbook reviewed; rollback plan tested |
| **Exit** | All quality gates passed; production smoke tests pass; monitoring alerts configured; on-call briefed |

---

## Risk-Based Testing Approach

### Risk Assessment Matrix

| Risk ID | Risk | Likelihood | Impact | Risk Score | Mitigation |
|---------|------|-----------|--------|------------|------------|
| R-001 | Authentication bypass vulnerability | Medium | Critical | **High** | Deep security testing, 3rd-party audit, multi-factor auth |
| R-002 | Task execution failure under load | Medium | High | **High** | Performance testing at 2x expected load, stress testing |
| R-003 | Agent disconnection cascade | Medium | High | **High** | Chaos testing, reconnection logic testing, circuit breakers |
| R-004 | Database corruption during backup | Low | Critical | **Medium** | Backup verification testing, restore drills |
| R-005 | Configuration drift across agents | Medium | Medium | **Medium** | Configuration sync testing, reconciliation testing |
| R-006 | API rate limiting incorrectly applied | Low | Medium | **Low** | Rate limit testing, boundary testing |
| R-007 | UI rendering issue on specific browser | Low | Low | **Low** | Cross-browser testing matrix |
| R-008 | Third-party library CVE | Medium | Medium | **Medium** | Dependency scanning in CI, automated PRs for patches |

### Test Effort Allocation by Risk

```
High Risk:    50% of test effort
  - Authentication flow (unit + integration + pen test)
  - Task execution (unit + integration + performance + chaos)
  - Agent communication (unit + integration + performance)
  - Data integrity (integration + backup/restore)

Medium Risk:  35% of test effort
  - API endpoints (integration + API tests)
  - RBAC enforcement (integration + security)
  - Configuration management (integration)
  - Notification delivery (integration)

Low Risk:     15% of test effort
  - UI rendering (E2E UI tests)
  - Non-critical helper functions (unit tests)
  - Documentation links
  - Log formatting
```

### Regression Test Suite Prioritization

| Priority | Criteria | Execution Frequency | Trigger |
|----------|----------|-------------------|---------|
| **Smoke Tests** | P0 scenarios only | Every commit | CI on push |
| **Critical Regression** | All P0 scenarios + auth + agent + tasks | Every PR | CI on PR to main |
| **Full Regression** | All automated tests | Nightly | Scheduled |
| **Release Regression** | Full suite + manual exploratory | Pre-release | Release trigger |

---

## Roles and Responsibilities

| Role | Primary Responsibilities | Secondary Responsibilities |
|------|-------------------------|---------------------------|
| **QA Lead** | Test strategy, test plan ownership, test reporting, defect triage | Test environment management, automation strategy |
| **QA Engineers** | Test case creation, manual testing, UAT coordination, defect reporting | Automation script maintenance, test data management |
| **SDET / Automation Engineers** | Test framework development, CI pipeline integration, performance test scripts | Code review of test code, flaky test management |
| **Developers** | Unit tests, integration tests (for own code), code reviews | Fixing test failures, testability improvements |
| **Performance Engineer** | Performance test design, execution, analysis | Capacity planning, performance optimization recommendations |
| **Security Engineer** | Security test design, SAST/DAST execution, pen test coordination | Security code review, threat modeling |
| **DevOps / SRE** | Test environment provisioning, CI/CD maintenance, monitoring | Deployment validation, smoke tests in production |
| **Product Owner** | UAT coordination, acceptance criteria definition, sign-off | Feature prioritization, requirement clarification |
| **Engineering Manager** | Test quality oversight, resource allocation, release go/no-go | Defect triage facilitation, test tooling budget |

### Cross-Functional Testing Responsibilities

```
Phase:          Dev     QA     SDET    Perf   Sec    DevOps  PM
Unit Tests       ●       ○       ○       -      -       -     -
Integration      ●       ●       ○       -      -       ●     -
System Tests     ○       ●       ●       -      -       ●     -
Performance      ○       -       -       ●      -       ●     -
Security         ○       -       -       -      ●       ●     -
UAT              -       ●       -       -      -       -     ●
Release          ○       ●       ○       ○      ○       ●     ●

● = Primary    ○ = Secondary    - = Not involved
```

---

## Test Schedule

### Sprint-Aligned Test Schedule (Sprints 1-20)

| Sprint | Features Delivered | Testing Focus | Key Test Activities |
|--------|-------------------|---------------|-------------------|
| **Sprint 1** | Project scaffolding, CI/CD | Infrastructure | Set up test frameworks, CI pipeline, test environments |
| **Sprint 2** | Database schema, migrations | Database | Unit tests for models, migration tests, seed data scripts |
| **Sprint 3** | Authentication (login, JWT) | Auth | Auth unit tests, token lifecycle tests, security baseline |
| **Sprint 4** | User management, RBAC | Auth + RBAC | RBAC integration tests, permission matrix testing |
| **Sprint 5** | API Gateway, rate limiting | API | API contract tests, rate limiter boundary tests |
| **Sprint 6** | Agent registration, heartbeat | Agent | Agent integration tests, heartbeat timeout tests |
| **Sprint 7** | Agent command execution | Agent | Agent gRPC integration, command dispatch tests |
| **Sprint 8** | Task creation, scheduling | Tasks | Task CRUD tests, scheduling logic tests |
| **Sprint 9** | Task execution engine | Tasks | Task execution flow, retry logic, concurrent tasks |
| **Sprint 10** | Artifact upload/download | Artifacts | S3 integration tests, large file handling, resume |
| **Sprint 11** | Log streaming | Logging | Log streaming integration, Loki integration tests |
| **Sprint 12** | Configuration management | Config | Config push tests, reconciliation, drift detection |
| **Sprint 13** | Notification system | Notifications | Email/webhook/Slack delivery tests |
| **Sprint 14** | Dashboard UI | UI | UI component tests, E2E smoke tests for UI |
| **Sprint 15** | Monitoring integration | Monitoring | Metrics accuracy tests, alert rule validation |
| **Sprint 16** | Performance optimization | Performance | **First performance test cycle** - load, stress |
| **Sprint 17** | Security hardening | Security | **DAST scan**, dependency audit, security review |
| **Sprint 18** | CLI tool | CLI | CLI integration tests, help/doc validation |
| **Sprint 19** | Bug fixes, stabilization | Regression | **Full regression suite**, UAT preparation |
| **Sprint 20** | Release preparation | Release | **Release regression**, UAT sign-off, final security audit |

### Weekly Test Schedule

| Day | Activity | Owner | Duration |
|-----|----------|-------|----------|
| **Monday** | Sprint planning + test case review | QA Lead + Team | 2 hours |
| **Tuesday** | Test case creation (new features) | QA Engineers | Full day |
| **Wednesday** | Manual testing (new features) + automation writing | QA + SDET | Full day |
| **Thursday** | Regression testing + automation execution | QA + SDET | Full day |
| **Friday** | Defect triage + test reporting + demo preparation | QA Lead + Team | Half day |

### Daily Test Execution Schedule (CI)

| Time (UTC) | Job | Trigger | Duration (Est.) |
|------------|-----|---------|----------------|
| On push | Lint + Unit Tests + SAST | Every commit | 5-10 min |
| On PR | Smoke Tests + Integration Tests | PR to main | 15-20 min |
| 02:00 | Nightly Full Regression | Scheduled | 60-90 min |
| 04:00 | Nightly Performance Baseline | Scheduled | 30 min |
| 06:00 | Dependency Vulnerability Scan | Scheduled | 10 min |
| 08:00 | Test Environment Refresh | Scheduled | 20 min |

### Release Test Schedule (Sprint 20)

| Day | Activity | Duration | Status |
|-----|----------|----------|--------|
| Day 1-2 | Full regression test suite execution | 16 hours | - |
| Day 3 | Performance test cycle (load, stress, endurance) | 8 hours | - |
| Day 4 | Security DAST scan + review | 4 hours | - |
| Day 5 | UAT execution with stakeholders | 8 hours | - |
| Day 6 | Defect resolution and re-testing | 8 hours | - |
| Day 7 | Final regression smoke + release | 4 hours | - |

### Test Milestone Calendar

| Milestone | Sprint | Date | Gate |
|-----------|--------|------|------|
| Test framework setup complete | Sprint 2 | Week 4 | CI pipeline green |
| First automated regression suite | Sprint 6 | Week 12 | >= 100 automated test cases |
| First performance baseline | Sprint 10 | Week 20 | P95 latency and throughput established |
| 80% code coverage achieved | Sprint 12 | Week 24 | Coverage report |
| First security audit pass | Sprint 14 | Week 28 | No critical/high vulnerabilities |
| Performance test - meets KPIs | Sprint 16 | Week 32 | All thresholds met |
| UAT preparation complete | Sprint 18 | Week 36 | UAT environment + data ready |
| Full release test pass | Sprint 20 | Week 40 | All exit criteria met |
