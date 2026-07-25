# Sprinting Rules - Narad Development

**Project:** Narad – Universal Connectivity & Communication Platform
**Version:** 1.0
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

## 1. Sprint Duration

The recommended sprint duration is **2 weeks (10 working days)**.

| Parameter | Value |
|---|---|
| Sprint Length | 2 weeks (10 working days) |
| Total Sprints | 20 (see SprintPlan.md) |
| Total Duration | 40 weeks (~10 months) |
| Working Days per Sprint | 10 |
| Development Days per Sprint | 7 (Mon-Thu, Fri reserved) |
| Testing Days per Sprint | 2 (Thu-Fri of Week 2) |
| Sprint Planning Day | Monday of Week 1 (4 hours) |
| Sprint Review Day | Friday of Week 2 (2 hours) |
| Retrospective Day | Friday of Week 2 (1 hour) |
| Documentation Friday | Every Friday (last 2 hours) |

---

## 2. Sprint Ceremonies

### 2.1 Sprint Planning (Monday, Week 1 - 4 hours)

**Attendees:** Product Owner, Scrum Master, Development Team, Architects (as needed)

**Agenda:**
1. Review Sprint Goal from product backlog (30 min)
2. Select user stories/tasks for sprint based on priority and capacity (60 min)
3. Break down stories into development, testing, and documentation tasks (90 min)
4. Estimate tasks using story points or hours (30 min)
5. Assign initial owners (30 min)
6. Confirm Definition of Done for sprint items (30 min)

**Outputs:**
- Sprint Backlog (committed stories + tasks)
- Sprint Goal statement
- Capacity plan (who works on what)
- Risk register update

### 2.2 Daily Standup (Every Day - 15 minutes)

**Attendees:** Development Team, Scrum Master (Product Owner optional)

**Three Questions per Person:**
1. What did I accomplish yesterday?
2. What will I work on today?
3. What blockers/impediments do I have?

**Rules:**
- Start on time. Latecomers owe a penalty to the team fund.
- No problem-solving during standup. Take it offline.
- Maximum 15 minutes. Scrum Master enforces timebox.
- Each person speaks to the board (not to the Scrum Master).
- If someone cannot attend, they must post their update async in Slack/Teams before standup.

### 2.3 Backlog Refinement (Wednesday, Week 1 - 2 hours)

**Attendees:** Product Owner, Development Team, Scrum Master

**Agenda:**
1. Review top of product backlog (next 2-3 sprints worth) (60 min)
2. Groom user stories: add acceptance criteria, clarify requirements (30 min)
3. Re-estimate stories with new information (15 min)
4. Identify dependencies and risks (15 min)

### 2.4 Sprint Review (Friday, Week 2 - 2 hours)

**Attendees:** Entire team, key stakeholders, Product Owner

**Agenda:**
1. Product Owner states sprint goal and what was planned (5 min)
2. Development Team demonstrates completed work (live demo) (60 min)
3. Product Owner accepts or rejects each completed story (15 min)
4. Stakeholder feedback and Q&A (20 min)
5. Review key metrics (velocity, burndown, quality) (10 min)
6. Product Owner updates release forecast (10 min)

**Rules:**
- Only completed work (meets Definition of Done) is demonstrated.
- Unfinished work is not shown; it goes back to backlog.
- Stakeholder feedback is captured as new backlog items or story adjustments.
- The demo must use production-like environment when possible.

### 2.5 Sprint Retrospective (Friday, Week 2 - 1 hour)

**Attendees:** Development Team, Scrum Master (Product Owner optional)

**Format:** Start/Stop/Continue or 4Ls (Liked, Learned, Lacked, Longed For)

**Agenda:**
1. Set the stage: check-in, Prime Directive reminder (5 min)
2. Gather data: review sprint metrics, burndown, cycle time (10 min)
3. Generate insights: what went well, what did not (20 min)
4. Decide what to do: select 1-3 action items for next sprint (15 min)
5. Close: retrospective feedback, appreciation (10 min)

**Prime Directive:** "Regardless of what we discover, we understand and truly believe that everyone did the best job they could, given what they knew at the time, their skills and abilities, the resources available, and the situation at hand."

**Action Items:** Must be specific, measurable, achievable, relevant, time-bound (SMART). Assigned an owner and tracked to completion before next retrospective.

---

## 3. Definition of Done (Comprehensive)

A user story or task is considered **DONE** only when ALL of the following criteria are met:

### 3.1 Development Criteria

- [ ] Code written and self-reviewed by developer
- [ ] Code follows project coding standards (`CodingStandards.md`) and `CodeQualityStandards.md`
- [ ] Code formatting verified (`gofmt`, `rustfmt`, `prettier` — zero diffs)
- [ ] Linting passes with zero errors (`golangci-lint`, `clippy`, `eslint`)
- [ ] No compiler warnings (Go, Rust, TypeScript — treat warnings as errors)
- [ ] All commented-out code removed (dead code eliminated)
- [ ] No `TODO` or `FIXME` comments without a linked issue ID in the tracker
- [ ] Console.log / println / debug print statements removed (use proper logging)
- [ ] Secrets and credentials never hardcoded (use Vault references or environment variables)
- [ ] New dependencies approved by architecture team and added to SBOM
- [ ] Dependency licenses checked for compatibility (no GPL in proprietary code paths)

### 3.2 Testing Criteria

- [ ] Unit tests written for all new functions and methods
- [ ] Unit tests pass with 100% success rate
- [ ] Code coverage meets minimum threshold (80% for core modules, 70% for UI, 60% for utilities)
- [ ] Integration tests written for API endpoints and service interactions
- [ ] Integration tests pass in CI pipeline
- [ ] End-to-end tests written for critical user journeys (where applicable)
- [ ] E2E tests pass in staging environment
- [ ] Regression test suite passes (no existing tests broken)
- [ ] Edge cases and error conditions covered (null, empty, boundary values, timeouts)
- [ ] Performance tests pass (response time, throughput within defined limits)
- [ ] Security tests pass (SAST, secret scanning, dependency vulnerability scanning)
- [ ] Accessibility tests pass for UI changes (WCAG 2.1 AA — axe-core, Lighthouse)

### 3.3 Documentation Criteria

- [ ] API endpoints documented with OpenAPI/Swagger annotations
- [ ] API documentation auto-generated and verified
- [ ] Code comments for all exported/public functions, types, and interfaces (GoDoc, RustDoc, TSDoc)
- [ ] Complex algorithms and business logic explained with inline comments
- [ ] Database migrations documented with up/down behavior described
- [ ] Configuration changes documented in config reference
- [ ] Runbook updated with new alert responses, failure scenarios, recovery steps
- [ ] Knowledge base updated with new findings, troubleshooting guides
- [ ] Changelog entry added in `CHANGELOG.md` or release notes
- [ ] Architecture Decision Record (ADR) created for significant architectural decisions
- [ ] README or setup instructions updated if new dependencies or setup steps required

### 3.4 Review Criteria

- [ ] Code reviewed by at least one peer (two for security-sensitive or critical-path code)
- [ ] All review comments addressed — either fixed or explicitly deferred with reason
- [ ] Review approval recorded in the PR/MR
- [ ] Architecture review completed for changes affecting system design
- [ ] UI/UX review completed for user-facing changes
- [ ] Security review completed for auth, encryption, or data-handling changes
- [ ] Product Owner acceptance of the user story (functional behavior matches acceptance criteria)

### 3.5 DevOps Criteria

- [ ] CI pipeline passes (lint → test → build → security scan → image build)
- [ ] Docker image built successfully and pushed to registry
- [ ] Deployment manifests updated (Kubernetes YAML, Helm chart, Docker Compose)
- [ ] Feature flag configured (if feature is behind a flag)
- [ ] Database migrations tested against a production-like schema snapshot
- [ ] Rollback plan documented and tested (can the change be safely reverted?)

### 3.6 Quality Gates (Automated in CI/CD)

- **Lint Gate:** Zero lint errors of severity "error". Max 5 "warning" lint issues allowed per module.
- **Test Gate:** All unit and integration tests pass. Coverage does not decrease from previous baseline.
- **Build Gate:** All modules compile without errors. Docker images build successfully.
- **Security Gate:** Zero HIGH or CRITICAL vulnerabilities in dependencies. Zero secrets detected in code.
- **Performance Gate:** Benchmark tests do not regress by more than 10% from baseline.
- **License Gate:** No prohibited licenses (GPL, AGPL) in new dependencies without legal approval.

---

## 4. Sprint Exit Checklist (from BRS)

Before a sprint is officially closed, the following 20 items must be verified:

1. [ ] All committed user stories meet Definition of Done
2. [ ] Sprint burndown chart shows planned vs. actual
3. [ ] All critical and high-priority bugs from previous sprint are resolved
4. [ ] Sprint demo completed and recorded
5. [ ] Stakeholder feedback captured and added to product backlog
6. [ ] Sprint retrospective completed with action items
7. [ ] Code merged to `develop` branch (no long-running feature branches)
8. [ ] Release branch created from `develop` if this sprint produces a release
9. [ ] Database migrations applied to staging and verified
10. [ ] All deployment manifests updated
11. [ ] Documentation deployed to docs portal
12. [ ] API documentation regenerated and published
13. [ ] Security scan results reviewed, no HIGH/CRITICAL unresolved
14. [ ] Performance benchmark results reviewed, no significant regressions
15. [ ] License compliance verified for all dependencies
16. [ ] SBOM (Software Bill of Materials) updated
17. [ ] Audit trail verified — all changes tracked with author, timestamp, and diff
18. [ ] Sprint velocity recorded in project metrics
19. [ ] Knowledge base updated with lessons learned
20. [ ] Next sprint backlog refined and ready for planning

---

## 5. Quality Gates

### 5.1 Code Quality Gates

| Gate | Tool | Threshold | Action on Failure |
|---|---|---|---|
| Go Formatting | gofmt | Zero diff from standard | Block merge |
| Go Linting | golangci-lint | Zero errors | Block merge |
| Rust Formatting | rustfmt | Zero diff | Block merge |
| Rust Linting | clippy | Zero warnings (select lints) | Block merge |
| TypeScript Linting | ESLint | Zero errors | Block merge |
| Complexity | gocyclo / cognitive-complexity | Max 15 per function | Review required |
| Duplication | jscpd / copy-paste-detector | Max 3% per file | Review required |
| Code Coverage | go test -cover / cargo-llvm-cov | Core: 80%, UI: 70%, Utils: 60% | Block merge |

### 5.2 Security Gates

| Gate | Tool | Threshold | Action on Failure |
|---|---|---|---|
| Secret Detection | gitleaks / truffleHog | Zero secrets | Block merge |
| SAST (Go) | gosec | Zero HIGH/MEDIUM | Block merge |
| SAST (Rust) | cargo-audit | Zero critical advisory | Block merge |
| SAST (TS) | npm audit / Snyk | Zero HIGH/CRITICAL | Block merge |
| Container Scan | Trivy / Grype | Zero HIGH/CRITICAL | Block merge |
| IaC Scan | tfsec / checkov | Zero HIGH/CRITICAL | Block merge |
| License Check | FOSSA / license-checker | No prohibited licenses | Review required |

### 5.3 Performance Gates

| Gate | Metric | Threshold | Action on Failure |
|---|---|---|---|
| API Latency | p95 response time | < 100ms (internal) | Review required |
| API Throughput | Requests/sec | No regression > 10% | Review required |
| Agent CPU | CPU usage at idle | < 50 millicores | Review required |
| Agent Memory | RSS at idle | < 256 MB | Review required |
| DB Query Time | p95 query duration | < 50ms | Review required |
| Bundle Size | JS bundle size | No increase > 5% | Review required |

---

## 6. Bug Severity Classification and SLAs

### 6.1 Severity Levels

| Severity | Definition | Examples | Examples (Narad-specific) |
|---|---|---|---|
| **CRITICAL (P0)** | System down; no workaround; data loss or security breach | Production outage, data corruption, unauthorized access | NCC cluster down, all tunnels broken, credentials exposed, database unreachable, all agents offline |
| **HIGH (P1)** | Major functionality broken; workaround exists but painful | Key feature unusable, performance severely degraded | Agent registration failing, tunnel reconnection not working, alert engine not sending notifications, dashboard not loading |
| **MEDIUM (P2)** | Minor functionality broken; easy workaround | Non-critical feature broken, cosmetic issue with impact | API doc export failing, runbook execution tracker not working, single notification channel failing, minor UI misalignment |
| **LOW (P3)** | Cosmetic; no functional impact | Typo, minor styling, enhancement request | Spelling error in docs, button color inconsistency, missing tooltip, minor accessibility improvement |

### 6.2 SLA for Bug Resolution

| Severity | Acknowledge | Triage | Root Cause | Fix Deployed | Retrospective |
|---|---|---|---|---|---|
| CRITICAL (P0) | 15 minutes | 30 minutes | 2 hours | 4 hours | 24 hours |
| HIGH (P1) | 1 hour | 4 hours | 24 hours | 48 hours | 1 week |
| MEDIUM (P2) | 4 hours | 24 hours | 1 week | Next sprint | Next sprint retro |
| LOW (P3) | 24 hours | 1 week | Backlog | When prioritized | N/A |

### 6.3 Bug Workflow

```
REPORTED → TRIAGED (severity assigned, owner assigned)
       → IN_PROGRESS (developer working)
       → FIXED (code committed, PR created)
       → IN_REVIEW (code review in progress)
       → RESOLVED (merged, deployed to staging, verified)
       → CLOSED (deployed to production, verified by reporter)
```

---

## 7. Code Review Requirements

### 7.1 What Requires Review

- **All code changes** — no direct pushes to `main` or `develop`. Everything goes through Pull Request (PR) or Merge Request (MR).
- **Configuration changes** — infrastructure-as-code, CI/CD pipeline changes, deployment manifests, environment variable changes.
- **Database migrations** — all migrations reviewed by DB architect or senior backend developer.
- **Documentation** — architectural documents, runbooks, security policies reviewed by tech lead and tech writer.

### 7.2 Reviewer Requirements

| Change Type | Minimum Reviewers | Required Approvers |
|---|---|---|
| Minor bug fix (< 50 lines, single file) | 1 peer developer | Reviewer |
| Feature (new code) | 1 peer developer + tech lead | Tech lead |
| API change | 1 peer + API architect | API architect |
| Database migration | 1 peer + DB architect | DB architect |
| Security-sensitive code | 2 peers + security reviewer | Security reviewer |
| Architecture change | 2 peers + architect | Architect |
| UI/UX change | 1 peer + UX reviewer | UX reviewer |
| Infrastructure/DevOps | 1 peer + DevOps engineer | DevOps engineer |

### 7.3 Review Checklist

Every code review must verify:

- [ ] **Functionality:** Code does what it claims to do. Edge cases handled.
- [ ] **Security:** No injection vulnerabilities (SQL, command, XSS). Input validated. Auth checks in place. Secrets not exposed.
- [ ] **Performance:** No N+1 queries. No unbounded loops. Reasonable memory allocation. Efficient data structures.
- [ ] **Reliability:** Error handling for all failure modes. No swallowed errors. Retry and circuit breaker where appropriate. Graceful degradation.
- [ ] **Testing:** Tests exist and cover happy path + edge cases + error paths. Mocks used appropriately. No flaky tests.
- [ ] **Maintainability:** Code is readable and self-documenting. Complexity within limits. DRY principle followed (but not over-abstracted). Naming is clear and consistent.
- [ ] **Observability:** Logging at appropriate levels (debug/info/warn/error). Metrics where meaningful. Tracing context propagated.
- [ ] **API Design:** Follows API standards (`APIStandards.md`). Proper HTTP status codes. Consistent error format. Versioning respected.
- [ ] **Database:** Queries use parameterized statements. Indexes exist for query patterns. Migration is reversible. No data loss risk.
- [ ] **Concurrency:** Race conditions addressed. Proper locking strategy. No deadlock potential. Goroutine lifecycle managed (Go). Async patterns correct (Rust).

### 7.4 Review Etiquette

- **Be respectful:** Focus on the code, not the person. Use "we" language.
- **Be specific:** Instead of "this is wrong", say "this could cause a race condition when X and Y happen simultaneously because..."
- **Be timely:** Review within 4 business hours. CRITICAL bug fixes reviewed within 1 hour.
- **Be constructive:** Suggest the fix, not just the problem. "Consider using a mutex here to protect concurrent access."
- **Be thorough:** Read every line. Understand the context. Run the code if needed.
- **Automate what you can:** Let linters, formatters, and SAST handle style and basic issues. Human review focuses on logic, design, security, and correctness.

---

## 8. Documentation Requirements Per Sprint

Every sprint must produce or update the following documentation:

### 8.1 Required Documentation Artifacts

| Artifact | When Required | Owner | Review |
|---|---|---|---|
| Architecture Decision Record (ADR) | Any architectural decision | Developer + Architect | Architect |
| API documentation (OpenAPI) | Any new or changed API endpoint | Developer | API Architect |
| Database migration docs | Every migration | Developer | DB Architect |
| Changelog entry | Every feature, fix, or change | Developer | Tech Lead |
| Runbook update | New alert, new failure scenario | Developer / SRE | Tech Lead |
| Knowledge base article | Significant finding | Developer | Tech Writer |
| User guide update | User-facing feature or UI change | Frontend Dev + Tech Writer | Product Owner |
| Admin guide update | Admin-facing feature or config change | Backend Dev + Tech Writer | Product Owner |
| Developer guide update | Internal tooling or process change | Developer | Tech Lead |
| FAQ update | Common question arising from feature | Developer | Tech Writer |
| Release notes draft | Final sprint of release | Tech Lead + Tech Writer | Product Owner |

### 8.2 Documentation Freeze

Documentation freeze occurs on **Thursday of Week 2 at 12:00 PM**. After this:
- No new documentation additions allowed (only corrections).
- Tech writer reviews all documents and approves.
- Documentation is built and deployed to staging docs portal.
- Broken links, missing pages, and formatting errors fixed before sprint review.

### 8.3 Documentation Quality Standards

- All documentation written in **English (US)**.
- Written in **Markdown** format stored in the monorepo.
- Screenshots are current (not from previous versions). Regenerate when UI changes.
- Code examples are tested and runnable. No broken code samples.
- All links verified (use link checker in CI).
- Version compatibility noted where applicable ("Available from Narad 1.2+").

---

## 9. Testing Requirements Per Sprint

### 9.1 Test Pyramid Compliance

```
         /\
        /  \       E2E Tests (critical user journeys only)
       /    \      Integration Tests (API, service, component)
      /------\     Unit Tests (all functions, methods, modules)
     /        \    Static Analysis (lint, format, type-check)
    /__________\   Security Scanning
```

### 9.2 Required Test Types

| Test Type | When Required | Coverage Target | Framework |
|---|---|---|---|
| Unit Tests | All new functions/methods | 80% core / 70% UI / 60% utils | Go: testify; Rust: built-in; TS: Jest/Vitest |
| Integration Tests | All new API endpoints, service interactions | All endpoints + flows | Go: httptest; Rust: tokio-test; TS: Playwright/Cypress |
| Contract Tests | API changes, gRPC service changes | All contracts | Pact or custom |
| E2E Tests | Critical user journeys (login, add server, create connection, view dashboard) | 10-15 journeys | Playwright / Cypress |
| Performance Tests | Performance-sensitive code (tunnel, routing, proxy) | Benchmark regression < 10% | Go: benchmark; Rust: criterion |
| Security Tests | Auth, encryption, input handling changes | All security boundaries | gosec, cargo-audit, OWASP ZAP |
| Accessibility Tests | All UI changes | WCAG 2.1 AA | axe-core, Lighthouse |
| Chaos Tests | New HA/failover features | Failure scenarios | Custom (toxiproxy, chaos-mesh) |

### 9.3 Testing Schedule Within Sprint

| Sprint Day | Testing Activity |
|---|---|
| Day 1-2 | Test case writing (alongside development) |
| Day 3-6 | Unit tests written alongside code |
| Day 5-7 | Integration tests written |
| Day 7-8 | E2E tests written/updated |
| Day 8-9 | All tests executed in CI; failures fixed |
| Day 9-10 | Regression suite run; exploratory testing; bug bash |
| Day 10 | Final test report; test coverage report; sign-off |

### 9.4 Bug Bash

On **Day 10 (Friday)** of each sprint, a 2-hour "bug bash" is held:
- Entire team (developers, QA, PM, designers) tests the sprint's features.
- Focus on exploratory testing, not scripted test cases.
- Find edge cases, usability issues, integration problems.
- Bugs found are triaged: CRITICAL/HIGH fixed before sprint close; MEDIUM/LOW go to backlog.

---

## 10. Sprint Metrics and Reporting

### 10.1 Key Metrics Tracked

| Metric | Definition | Target |
|---|---|---|
| Velocity | Story points completed per sprint | Stable or increasing |
| Sprint Burndown | Remaining work vs. ideal line | Deviation < 20% |
| Cycle Time | Time from "in progress" to "done" per story | < 5 days |
| Lead Time | Time from "backlog" to "done" per story | < 10 days |
| Code Coverage | Line coverage % | Core: 80%+, UI: 70%+ |
| Bug Count | Open bugs by severity | CRITICAL: 0, HIGH: < 3 |
| Defect Escape Rate | Bugs found in production / total bugs | < 5% |
| PR Review Time | Time from PR open to first review | < 4 hours |
| Build Stability | % of builds that pass on first attempt | > 90% |
| Documentation Completeness | % of features with complete docs | 100% |

### 10.2 Sprint Report

At sprint close, the Scrum Master generates a Sprint Report containing:
- Sprint Goal and whether it was achieved
- Stories committed vs. completed (with reasons for incompletion)
- Velocity (this sprint and trend)
- Burndown chart
- Code coverage trend
- Bug metrics (created, resolved, open by severity)
- PR metrics (count, avg review time, avg cycle time)
- Retrospective action items (with status)
- Risks and blockers for next sprint

---

## 11. Communication Protocol

### 11.1 During Sprint

| Channel | Purpose | Response Time |
|---|---|---|
| Daily Standup | Status updates, blockers | In-meeting |
| Slack/Teams (#narad-dev) | Async communication, quick questions | < 2 hours |
| Slack/Teams (#narad-alerts) | CI failures, deployment issues | < 15 minutes |
| Jira/Linear/Tracker | Task tracking, bug reports | Updated at least daily |
| Email | Formal communication, stakeholders | < 24 hours |
| Emergency call | CRITICAL production issue | Immediate |

### 11.2 Escalation Path

```
Developer blocked
  → Tech Lead (resolve within 2 hours)
     → Engineering Manager (resolve within 4 hours)
        → CTO/VP Engineering (resolve within 8 hours)
```

---

## 12. Tooling Requirements

| Category | Tool | Purpose |
|---|---|---|
| Version Control | Git + GitHub/GitLab | Source code management |
| CI/CD | GitHub Actions / GitLab CI / Jenkins | Automated build, test, deploy |
| Project Management | Jira / Linear / Azure DevOps | Sprint planning, task tracking |
| Documentation | MkDocs / Docusaurus / Confluence | Knowledge management |
| Code Review | GitHub/GitLab PR/MR | Peer review |
| Code Coverage | Codecov / Coveralls | Coverage tracking |
| Static Analysis | SonarQube / CodeClimate | Code quality tracking |
| Monitoring | Prometheus + Grafana | Sprint health dashboards |
| Communication | Slack / Microsoft Teams | Team communication |
| Video Conferencing | Zoom / Google Meet / Teams | Remote ceremonies |
| Retrospectives | Miro / Mural / FunRetro | Virtual whiteboard |
