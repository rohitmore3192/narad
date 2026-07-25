# Narad - Regression Testing Strategy

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Regression Testing Strategy |
| Version | 1.0.0 |
| Last Updated | 2026-07-17 |
| Owner | QA Team |

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Regression Test Suite Definition](#2-regression-test-suite-definition)
3. [When to Run Regression Tests](#3-when-to-run-regression-tests)
4. [Automated Regression Test Coverage](#4-automated-regression-test-coverage)
5. [Manual Regression Test Cases](#5-manual-regression-test-cases)
6. [Smoke Test Suite](#6-smoke-test-suite)
7. [Regression Test Environment](#7-regression-test-environment)
8. [Test Data Management](#8-test-data-management)
9. [Regression Test Schedule](#9-regression-test-schedule)
10. [Defect Tracking During Regression](#10-defect-tracking-during-regression)
11. [Regression Test Execution Workflow](#11-regression-test-execution-workflow)
12. [Metrics and Reporting](#12-metrics-and-reporting)
13. [Continuous Improvement](#13-continuous-improvement)

---

## 1. Introduction

### 1.1 Purpose

This document defines the regression testing strategy for the Narad Distributed Agent Management System. Regression testing ensures that new code changes, bug fixes, and enhancements do not introduce unintended side effects or break existing functionality.

### 1.2 Scope

This strategy covers:
- All modules of the Narad Control Center (Backend + Frontend)
- All modules of the Narad Agent
- Communication protocols between Agent and Control Center
- Database schema and migrations
- API endpoints
- WebSocket communication
- UI workflows

### 1.3 Objectives

| Objective | Target |
|---|---|
| Detect regressions within 24 hours of code merge | 100% |
| Automated regression execution time | < 30 minutes |
| Manual regression execution time | < 4 hours (full suite) |
| Critical path coverage | 100% |
| High-priority path coverage | >= 90% |
| Regression pass rate before release | 100% |

---

## 2. Regression Test Suite Definition

### 2.1 Suite Composition

The regression test suite is composed of:

| Component | Count (Target) | Type | Execution Time |
|---|---|---|---|
| Unit Tests | 500+ | Automated | < 5 minutes |
| Integration Tests | 100+ | Automated | < 10 minutes |
| API Contract Tests | 50+ | Automated | < 5 minutes |
| End-to-End (E2E) Tests | 30+ | Automated | < 10 minutes |
| Manual Test Cases | 50+ | Manual | < 4 hours |
| Smoke Tests | 15+ | Automated + Manual | < 15 minutes |

### 2.2 Test Case Prioritization

#### Priority 1 (P1) - Critical Path - Must Pass 100%

Tests covering the core system functionality without which the system is unusable:

| Module | Test Focus |
|---|---|
| Agent Registration | Agent connects, registers, and heartbeats successfully |
| Agent Heartbeat | Heartbeat processing, status updates, offline detection |
| Server CRUD | Create, read, update, delete server operations |
| User Authentication | Login, logout, token refresh, session management |
| User RBAC | Role-based access enforcement on all endpoints |
| Database Connectivity | Connection pool, query execution, migration rollback |
| WebSocket Communication | Agent-CC message exchange, reconnection |
| Dashboard Core | Server list, status counts, alert summary |

#### Priority 2 (P2) - High Priority - Should Pass >= 95%

Tests covering important but not system-critical functionality:

| Module | Test Focus |
|---|---|
| Software Management | Inventory display, lifecycle commands (start/stop/restart) |
| API Catalog | Endpoint listing, health check results |
| Metrics Collection | Data ingestion, chart rendering, time range filtering |
| Alert Generation | Threshold violation detection, alert creation |
| Alert Management | Acknowledge, resolve, notification dispatch |
| Connection Management | Connection registration, status monitoring |
| Audit Logging | Action recording, log search and filtering |
| User Management | Create/edit/disable users, role assignment |

#### Priority 3 (P3) - Medium Priority - Should Pass >= 90%

Tests covering auxiliary features:

| Module | Test Focus |
|---|---|
| Tunnel Management | Tunnel establishment, status, data transfer tracking |
| RCA Reports | Report creation, editing, listing, searching |
| Document Management | Document CRUD, versioning, search |
| Bulk Operations | Bulk server status change, bulk tag assignment |
| Export/Import | Data export functionality |
| Dashboard Widgets | Non-critical dashboard components |

#### Priority 4 (P4) - Low Priority - Informational

Tests covering edge cases and nice-to-have features:

| Module | Test Focus |
|---|---|
| Dark/Light Theme | Theme switching and persistence |
| Responsive Layout | Mobile/tablet viewports |
| Accessibility | Keyboard navigation, screen reader |
| Error Page Rendering | 404, 500, error boundary pages |
| Performance | Non-critical page load times |

---

## 3. When to Run Regression Tests

### 3.1 Mandatory Triggers

| Trigger | Suite | Executor |
|---|---|---|
| **Every PR (pull request)** | Unit + Integration + API Contract tests | CI (automated) |
| **Merge to `main` branch** | Full automated regression suite | CI (automated) |
| **Before each release** | Full automated + Full manual regression | QA Team |
| **After database migration** | Database regression (migration up/down/verify) | CI + QA |
| **After infrastructure change** | Smoke + Deployment verification | DevOps + QA |
| **After security patch** | Security regression + Smoke | Security + QA |

### 3.2 Scheduled Triggers

| Trigger | Frequency | Suite | Executor |
|---|---|---|---|
| **Nightly build** | Every 24 hours | Full automated suite | CI (automated) |
| **Sprint end** | Every 2 weeks | Full manual regression | QA Team |
| **Monthly health check** | Every 30 days | Full automated + Manual P1/P2 | QA Team |

### 3.3 Event-Based Triggers

| Trigger | Suite |
|---|---|
| Major dependency update (e.g., Go version, framework upgrade) | Full automated |
| Significant refactoring (> 500 lines changed) | Full automated + Manual P1 |
| New environment setup | Smoke + Deployment verification |
| Production incident (post-mortem) | Targeted regression for affected area |

---

## 4. Automated Regression Test Coverage

### 4.1 Unit Tests (Backend - Go)

**Framework**: `testing` (standard library) + `testify` (assertions)

**Coverage Target**: >= 80%

**Test Categories**:

| Category | Number of Tests | Examples |
|---|---|---|
| Domain Logic | 200+ | Server status transitions, alert rule evaluation, RBAC checks |
| Repository Layer | 100+ | CRUD operations, query filtering, pagination |
| Service Layer | 100+ | Business logic, validation, error handling |
| Utility Functions | 50+ | Encryption helpers, JWT handling, data transformation |
| Middleware | 30+ | Auth middleware, rate limiter, request validator |

**Example Unit Test Structure**:

```go
func TestServerService_RegisterServer(t *testing.T) {
    tests := []struct {
        name    string
        input   RegisterServerRequest
        mock    func(*MockServerRepository)
        want    *Server
        wantErr bool
    }{
        {
            name: "successful registration",
            input: RegisterServerRequest{
                Name:        "test-server",
                Environment: "dev",
            },
            mock: func(m *MockServerRepository) {
                m.On("Create", mock.Anything, mock.AnythingOfType("*Server")).Return(nil)
            },
            want: &Server{
                Name:        "test-server",
                Environment: "dev",
                Status:      "provisioning",
            },
            wantErr: false,
        },
        {
            name: "duplicate name",
            input: RegisterServerRequest{
                Name:        "existing-server",
                Environment: "dev",
            },
            // ... mock duplicate error
            wantErr: true,
        },
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### 4.2 Unit Tests (Frontend - React/Vue)

**Framework**: `vitest` / `jest` + `@testing-library/react` / `@vue/test-utils`

**Coverage Target**: >= 70%

**Test Categories**:

| Category | Number of Tests | Examples |
|---|---|---|
| Component Rendering | 80+ | Props rendering, conditional rendering, loading states |
| User Interactions | 60+ | Button clicks, form submissions, modal interactions |
| State Management | 40+ | Store actions, mutations, computed properties |
| API Service Mocks | 30+ | Request/response handling, error states |
| Custom Hooks | 20+ | Hook lifecycle, state updates, side effects |
| Utility Functions | 30+ | Date formatting, data transformation, validation |

### 4.3 Integration Tests

**Framework**: `testing` (Go) + test database

**Coverage Target**: Core flows only

| Flow | Tests |
|---|---|
| Agent Registration (full flow) | Connect → Register → Heartbeat → Status Update |
| User Authentication (full flow) | Login → Token → Authorized Request → Logout → Token Invalidation |
| Software Lifecycle Command | Request → Dispatch → Agent Execution → Result → Status Update |
| Alert Lifecycle | Threshold Breach → Alert Created → Acknowledge → Resolve |
| Metric Ingestion Pipeline | Agent Push → Queue → Persist → Query → Display |

**Integration Test Configuration**:

```go
func setupIntegrationTest(t *testing.T) (*sql.DB, func()) {
    // Start test database container
    // Apply migrations
    // Seed test data
    // Return db connection and cleanup function
}
```

### 4.4 API Contract Tests

**Framework**: Custom Go test suite + OpenAPI spec validation

| Test | Assertions |
|---|---|
| Response schema validation | Response matches OpenAPI schema |
| Status code correctness | 200, 201, 400, 401, 403, 404, 409, 500 |
| Error response format | Standard error format present |
| Pagination consistency | `meta` object present with correct totals |
| Auth enforcement | 401 for unauthenticated, 403 for unauthorized |
| Rate limiting | 429 after exceeding rate limits |
| CORS headers | Appropriate headers present for browser access |

### 4.5 End-to-End (E2E) Tests

**Framework**: `Playwright` or `Cypress`

**Tests**: 30+ scenarios covering critical user journeys

| Journey | Scenarios |
|---|---|
| Dashboard View | Load dashboard, verify server counts, alert summary |
| Server Management | List servers → Filter → View detail → Edit → Verify update |
| Alert Management | View alerts → Filter by severity → Acknowledge → Verify status |
| User Management | Login as admin → Create user → Verify → Disable user → Verify |
| Software Management | View server → View software list → Send start command → Verify |
| Metrics Viewing | Select server → Select metric → Change time range → Verify chart |
| RCA Report | Create report → Fill fields → Save → Verify in list |

---

## 5. Manual Regression Test Cases

### 5.1 Test Case Template

Each manual test case follows this format:

| Field | Description |
|---|---|
| **Test Case ID** | `REG-{MODULE}-{NNN}` |
| **Module** | Server Management, Agent Management, etc. |
| **Priority** | P1 / P2 / P3 / P4 |
| **Test Title** | Descriptive title |
| **Preconditions** | System state required before test |
| **Test Steps** | Numbered, actionable steps |
| **Expected Result** | What should happen |
| **Actual Result** | (Filled during execution) |
| **Pass/Fail** | (Filled during execution) |
| **Notes** | Any observations |

### 5.2 Manual Test Cases by Module

#### 5.2.1 Server Management [REG-SERV]

| ID | Priority | Title | Preconditions | Steps Summary |
|---|---|---|---|---|
| REG-SERV-001 | P1 | Verify server auto-registration via agent | Agent installed on test server | 1. Install agent 2. Configure CC URL 3. Start agent 4. Check CC dashboard for new server |
| REG-SERV-002 | P1 | Verify manual server registration | Logged in as admin/operator | 1. Navigate to Servers 2. Click Add Server 3. Fill form 4. Submit 5. Verify in list |
| REG-SERV-003 | P1 | Verify server goes offline when agent stops | Agent connected and online | 1. Stop agent service 2. Wait 2x heartbeat_interval 3. Verify server status = offline 4. Verify alert generated |
| REG-SERV-004 | P1 | Verify server comes online when agent restarts | Server in offline state | 1. Start agent service 2. Wait for first heartbeat 3. Verify server status = online |
| REG-SERV-005 | P2 | Verify server detail page displays all information | Server exists in system | 1. Click server name 2. Verify all fields displayed: name, env, IP, OS, specs, owner |
| REG-SERV-006 | P2 | Verify server edit functionality | Logged in as admin/operator | 1. Open server detail 2. Click Edit 3. Modify fields 4. Save 5. Verify changes persisted |
| REG-SERV-007 | P2 | Verify server filtering by environment | Multiple servers in different environments | 1. Navigate to Servers 2. Select environment filter 3. Verify only matching servers shown |
| REG-SERV-008 | P2 | Verify server filtering by status | Multiple servers with different statuses | 1. Select status filter 2. Verify only matching servers shown |
| REG-SERV-009 | P2 | Verify server search functionality | Multiple servers exist | 1. Enter search term 2. Verify servers matching name/owner shown |
| REG-SERV-010 | P2 | Verify pagination on server list | > 20 servers exist | 1. Navigate to next page 2. Verify correct servers 3. Verify total count |
| REG-SERV-011 | P2 | Verify server decommission flow | Logged in as admin | 1. Select server 2. Click Decommission 3. Confirm 4. Verify server removed/inactive |
| REG-SERV-012 | P3 | Verify bulk status change | Multiple servers selected | 1. Select multiple servers 2. Choose bulk action 3. Verify all selected servers updated |
| REG-SERV-013 | P3 | Verify server tags CRUD | Server exists | 1. Add tags 2. Save 3. Verify tags displayed 4. Filter by tags |
| REG-SERV-014 | P3 | Verify server export functionality | Server list displayed | 1. Click Export 2. Verify CSV/JSON downloaded 3. Verify data accuracy |

#### 5.2.2 Software Management [REG-SW]

| ID | Priority | Title | Preconditions | Steps Summary |
|---|---|---|---|---|
| REG-SW-001 | P2 | Verify software inventory display | Server with software registered | 1. Open server detail 2. Click Software tab 3. Verify software list with name, version, status |
| REG-SW-002 | P2 | Verify software start command | Software in stopped state | 1. Click Start 2. Verify command sent 3. Verify status updates to running |
| REG-SW-003 | P2 | Verify software stop command | Software in running state | 1. Click Stop 2. Verify command sent 3. Verify status updates to stopped |
| REG-SW-004 | P2 | Verify software restart command | Software in running state | 1. Click Restart 2. Verify command sent 3. Verify service restarts |
| REG-SW-005 | P2 | Verify software health check status | Software with health_url configured | 1. View software list 2. Verify health status (healthy/unhealthy) displayed |
| REG-SW-006 | P3 | Verify software inventory refresh | New software installed on server | 1. Install new software 2. Trigger rediscovery or wait 3. Verify new software appears |
| REG-SW-007 | P3 | Verify outdated software list | Multiple servers with different versions | 1. Navigate to Software list 2. Filter by outdated 3. Verify correct listing |
| REG-SW-008 | P3 | Verify software dependency display | Software with dependencies configured | 1. View software detail 2. Verify dependencies displayed |
| REG-SW-009 | P3 | Verify command execution audit logging | Logged in as admin | 1. Execute any software command 2. Navigate to Audit Logs 3. Verify command action logged |

#### 5.2.3 User Management [REG-USR]

| ID | Priority | Title | Preconditions | Steps Summary |
|---|---|---|---|---|
| REG-USR-001 | P1 | Verify admin login | Admin account exists | 1. Navigate to login 2. Enter valid credentials 3. Verify redirect to dashboard |
| REG-USR-002 | P1 | Verify invalid login rejection | Any account | 1. Enter invalid credentials 2. Verify error message 3. Verify no access granted |
| REG-USR-003 | P1 | Verify account lockout | Account exists | 1. Enter wrong password N times 2. Verify account locked 3. Verify lockout message |
| REG-USR-004 | P1 | Verify RBAC: viewer cannot modify | Logged in as viewer | 1. Attempt server edit 2. Verify 403 Forbidden |
| REG-USR-005 | P1 | Verify RBAC: operator cannot manage users | Logged in as operator | 1. Attempt user creation 2. Verify 403 Forbidden |
| REG-USR-006 | P1 | Verify session timeout | Logged in user | 1. Wait for session timeout 2. Attempt any action 3. Verify redirect to login |
| REG-USR-007 | P2 | Verify user creation by admin | Logged in as admin | 1. Navigate to Users 2. Click Add User 3. Fill form 4. Verify user created |
| REG-USR-008 | P2 | Verify user disable/enable | User exists | 1. Disable user 2. Attempt login with disabled user 3. Verify rejected |
| REG-USR-009 | P2 | Verify user role change | User exists | 1. Change role 2. Logout/login with that user 3. Verify new permissions apply |
| REG-USR-010 | P3 | Verify last login tracking | User has logged in | 1. Check user list 2. Verify last_login timestamp is correct |
| REG-USR-011 | P3 | Verify password reset flow | User with email | 1. Initiate password reset 2. Check email 3. Set new password 4. Login |
| REG-USR-012 | P3 | Verify audit log records user management actions | Admin logged in | 1. Perform user CRUD 2. Check audit logs 3. Verify all actions recorded |

#### 5.2.4 Alert Management [REG-ALR]

| ID | Priority | Title | Preconditions | Steps Summary |
|---|---|---|---|---|
| REG-ALR-001 | P1 | Verify alert generation on threshold breach | Monitoring active | 1. Trigger CPU > threshold on test server 2. Verify alert created 3. Verify notification sent |
| REG-ALR-002 | P1 | Verify alert acknowledgement | Unacknowledged alert exists | 1. Click Acknowledge 2. Verify alert state changes 3. Verify timestamp recorded |
| REG-ALR-003 | P2 | Verify alert resolution on condition clear | Active alert exists | 1. Clear triggering condition 2. Verify alert auto-resolved 3. Verify resolved_at timestamp |
| REG-ALR-004 | P2 | Verify alert filtering by severity | Multiple alerts exist | 1. Filter by critical 2. Verify only critical alerts shown |
| REG-ALR-005 | P2 | Verify alert dashboard widget | Dashboard loaded | 1. View alert summary widget 2. Verify counts by severity are correct |
| REG-ALR-006 | P3 | Verify alert notification channels | Notifications configured | 1. Trigger alert 2. Verify email received 3. Verify Slack message received |
| REG-ALR-007 | P3 | Verify alert suppression during maintenance | Maintenance window configured | 1. Set server to maintenance 2. Trigger alert condition 3. Verify no alert generated |

#### 5.2.5 Metrics & Monitoring [REG-MON]

| ID | Priority | Title | Preconditions | Steps Summary |
|---|---|---|---|---|
| REG-MON-001 | P2 | Verify real-time CPU chart | Server online, metrics flowing | 1. Open server detail 2. View CPU chart 3. Verify data updates |
| REG-MON-002 | P2 | Verify time range selector | Server online | 1. Change to last 1 hour 2. Verify chart updates 3. Verify data points match |
| REG-MON-003 | P2 | Verify metric type switching | Server detail open | 1. Switch from CPU to Memory 2. Verify chart shows memory data |
| REG-MON-004 | P2 | Verify multi-server metric comparison | Multiple servers online | 1. Select 2+ servers 2. Select metric type 3. Verify overlaid charts |
| REG-MON-005 | P3 | Verify custom metric collection | Custom metric configured | 1. Define custom metric 2. Verify collection starts 3. Verify chart renders |
| REG-MON-006 | P3 | Verify metric data export | Chart displayed | 1. Click export 2. Verify data downloaded |

#### 5.2.6 Other Modules [REG-*]

| ID | Priority | Title | Module |
|---|---|---|---|
| REG-API-001 | P2 | Verify API catalog listing | API Catalog |
| REG-API-002 | P2 | Verify API health status display | API Catalog |
| REG-API-003 | P3 | Verify OpenAPI spec import | API Catalog |
| REG-CONN-001 | P2 | Verify connection listing | Connection Management |
| REG-CONN-002 | P3 | Verify network topology view | Connection Management |
| REG-TUN-001 | P2 | Verify tunnel establishment | Tunnel Management |
| REG-TUN-002 | P3 | Verify tunnel statistics | Tunnel Management |
| REG-RCA-001 | P2 | Verify RCA report creation | RCA Reports |
| REG-RCA-002 | P2 | Verify RCA report search | RCA Reports |
| REG-RCA-003 | P3 | Verify RCA report export | RCA Reports |
| REG-DOC-001 | P2 | Verify document creation in Markdown | Document Management |
| REG-DOC-002 | P3 | Verify document version history | Document Management |
| REG-DOC-003 | P3 | Verify document search | Document Management |
| REG-AUD-001 | P2 | Verify audit log search | Audit Logging |
| REG-AUD-002 | P2 | Verify audit log filtering | Audit Logging |
| REG-AUD-003 | P3 | Verify audit log export | Audit Logging |
| REG-AGT-001 | P1 | Verify agent status display | Agent Management |
| REG-AGT-002 | P2 | Verify outdated agent flagging | Agent Management |
| REG-AGT-003 | P3 | Verify agent cert expiry warning | Agent Management |

---

## 6. Smoke Test Suite

### 6.1 Purpose

The smoke test suite is a quick (~15 minutes) sanity check run before executing the full regression suite. It verifies that the most critical paths work correctly, ensuring the system is stable enough for comprehensive testing.

### 6.2 Smoke Test Cases

| ID | Module | Test | Type | Time (est.) |
|---|---|---|---|---|
| SMK-001 | Infrastructure | Control Center health endpoint returns 200 | Automated | 10s |
| SMK-002 | Infrastructure | Database connectivity verified | Automated | 5s |
| SMK-003 | Authentication | Admin user can login | Automated | 5s |
| SMK-004 | Agent | Agent can connect and register | Automated | 15s |
| SMK-005 | Agent | Agent heartbeat is processed | Automated | 30s |
| SMK-006 | Server | Server appears in dashboard with online status | Manual | 30s |
| SMK-007 | API | GET /api/v1/servers returns 200 with data | Automated | 5s |
| SMK-008 | API | GET /api/v1/agents returns 200 with data | Automated | 5s |
| SMK-009 | WebSocket | Agent WS connection stays alive for 60 seconds | Automated | 60s |
| SMK-010 | Dashboard | Dashboard loads without JS errors | Manual | 30s |
| SMK-011 | Metrics | At least one metric chart renders | Manual | 30s |
| SMK-012 | Alert | Alert system is operational (check endpoint) | Automated | 5s |
| SMK-013 | Audit | Audit log endpoint returns 200 | Automated | 5s |
| SMK-014 | RBAC | Viewer cannot access admin endpoints | Automated | 5s |
| SMK-015 | Database | Migration version matches expected | Automated | 5s |

**Total Smoke Test Time**: ~3 minutes automated + ~2 minutes manual

### 6.3 Smoke Test Decision Gate

| Smoke Test Result | Action |
|---|---|
| **All Pass** | Proceed with full regression suite |
| **1-2 Failures, Non-Critical** | Investigate, fix if quick, or document known issues; proceed with caution |
| **Any Critical Failure** | **STOP** - Do not proceed with regression. Escalate to development team. Fix and re-run smoke tests. |

---

## 7. Regression Test Environment

### 7.1 Environment Requirements

| Resource | Specification | Purpose |
|---|---|---|
| Control Center | 1 instance, 2 CPU, 4 GB RAM | Regression test target |
| Database | MySQL 8.0, 2 CPU, 4 GB RAM, 50 GB disk | Data persistence |
| Redis | 1 instance, 1 GB RAM | Cache testing |
| Test Agent 1 | VM: 2 CPU, 2 GB RAM, Ubuntu 22.04 | Agent testing - Linux |
| Test Agent 2 | VM: 2 CPU, 2 GB RAM, Windows Server 2019 | Agent testing - Windows |
| Test Agent 3 | VM: 1 CPU, 1 GB RAM, Ubuntu 22.04 | Multi-agent scenarios |

### 7.2 Environment Configuration

```yaml
# Regression test environment config
environment: "regression-test"
database:
  name: "narad_regression_test"
  auto_migrate: true
  seed_data: "test_fixtures"
agent:
  heartbeat_interval: 10s  # Shorter for test speed
  heartbeat_timeout: 30s
monitoring:
  collection_interval: 10s  # Shorter for test speed
logging:
  level: "debug"  # Verbose for debugging failures
```

### 7.3 Environment Lifecycle

| Step | Action | Tool |
|---|---|---|
| 1 | Provision infrastructure | Terraform / Docker Compose |
| 2 | Deploy latest build | CI/CD pipeline |
| 3 | Run database migrations | golang-migrate |
| 4 | Seed test data | Seed scripts |
| 5 | Warm up (wait 2 minutes) | Manual trigger |
| 6 | Verify environment health | Smoke tests |
| 7 | Run regression suite | Automation + Manual |
| 8 | Collect results | Test reporting tool |
| 9 | Tear down (or keep for investigation) | Terraform destroy / Docker compose down |

---

## 8. Test Data Management

### 8.1 Test Data Requirements

| Data Type | Description | Source |
|---|---|---|
| **Base Fixtures** | 3 servers (dev, staging, prod), 5 software entries, 2 users (admin, viewer) | Seed scripts |
| **Agent Data** | 3 registered agents with different statuses | Automated test setup |
| **Metric Data** | 48 hours of historical metrics at 1-minute intervals | Data generator script |
| **Alert Data** | 20 alerts across different severities and types | Data generator script |
| **Connection Data** | 10 connections between components | Data generator script |
| **RCA Reports** | 3 sample RCA reports | Seed scripts |
| **Document Data** | 5 sample documents across categories | Seed scripts |

### 8.2 Test Data Isolation

- Each regression run uses a fresh database (`narad_regression_test`)
- Database is dropped and recreated at the start of each full regression cycle
- Test data is generated deterministically (same seed = same data)
- No production data is ever used in regression testing

### 8.3 Test Data Generation Script

```bash
#!/bin/bash
# scripts/generate-test-data.sh
# Generates deterministic test data for regression testing

export SEED=42  # Deterministic seed for reproducible data

# Generate metric data
narad-test-utils generate-metrics \
    --server-count 3 \
    --hours 48 \
    --interval 60 \
    --seed $SEED \
    --output fixtures/metrics.sql

# Generate alert data
narad-test-utils generate-alerts \
    --count 20 \
    --server-count 3 \
    --seed $SEED \
    --output fixtures/alerts.sql
```

---

## 9. Regression Test Schedule

### 9.1 Per-Release Schedule (2-Week Sprint)

| Day | Activity | Owner | Duration |
|---|---|---|---|
| **Sprint Day 8** | Prepare regression test plan for this release | QA Lead | 2 hours |
| **Sprint Day 9** | Update automated test suite for new features | QA Engineers | 4 hours |
| **Sprint Day 9** | Update manual test cases for new features | QA Engineers | 4 hours |
| **Sprint Day 10** | Execute smoke tests on release candidate | Automation + QA | 30 minutes |
| **Sprint Day 10-11** | Execute full automated regression suite | CI + QA | 1 hour (automated) |
| **Sprint Day 10-11** | Execute P1 manual regression tests | QA Engineers | 2 hours |
| **Sprint Day 11-12** | Execute P2 manual regression tests | QA Engineers | 2 hours |
| **Sprint Day 12** | Execute P3 manual regression tests | QA Engineers | 1 hour |
| **Sprint Day 12** | Triage and report defects | QA Lead | 2 hours |
| **Sprint Day 13** | Defect fixes (if any) | Developers | As needed |
| **Sprint Day 13** | Re-run failed tests after fixes | QA Engineers | As needed |
| **Sprint Day 14** | Regression sign-off | QA Lead | 1 hour |

### 9.2 CI/CD Schedule

| Event | Schedule | Suite |
|---|---|---|
| On every PR | Triggered by PR open/update | Unit + Integration + Contract |
| On merge to main | Triggered by merge | Full automated suite |
| Nightly | 02:00 UTC daily | Full automated suite + Performance benchmarks |
| Pre-release | Manual trigger | Full automated + Smoke (manual trigger for manual tests) |

---

## 10. Defect Tracking During Regression

### 10.1 Defect Severity Classification

| Severity | Definition | Response SLA |
|---|---|---|
| **Blocker (P0)** | System crash, data loss, security breach, complete feature unavailability | Fix immediately; blocks release |
| **Critical (P1)** | Major feature broken, no workaround available | Fix within 24 hours; likely blocks release |
| **Major (P2)** | Feature partially broken, workaround available | Fix within sprint; may not block release |
| **Minor (P3)** | Cosmetic issue, minor inconvenience | Fix in next sprint |
| **Trivial (P4)** | Typo, alignment, suggestion | Backlog |

### 10.2 Defect Workflow

```
Found → Reported (JIRA) → Triaged → Assigned → Fixed → Retested → Closed
                                                              │
                                                              ▼
                                                         Reopened (if fix fails)
```

### 10.3 Defect Report Template

| Field | Description |
|---|---|
| **Defect ID** | `DEFECT-[NNNN]` |
| **Title** | Concise description |
| **Module** | Server / Agent / UI / API / Database |
| **Severity** | Blocker / Critical / Major / Minor / Trivial |
| **Environment** | Regression test environment details |
| **Build Version** | v[X.Y.Z]-rc[N] |
| **Test Case ID** | Which regression test case failed (e.g., REG-SERV-003) |
| **Preconditions** | Setup required to reproduce |
| **Steps to Reproduce** | 1. Step 2. Step 3. Step |
| **Actual Result** | What happened |
| **Expected Result** | What should have happened |
| **Evidence** | Screenshots, logs, API responses |
| **Assigned To** | Developer name |

### 10.4 Regression Defect Metrics

| Metric | Target |
|---|---|
| Defects found per regression cycle | Track over time (trend down) |
| Defect escape rate (found in production) | < 2% of total defects |
| Defect reopen rate | < 5% |
| Mean time to fix (MTTF) critical defects | < 4 hours |
| Mean time to fix (MTTF) major defects | < 24 hours |

---

## 11. Regression Test Execution Workflow

```
┌─────────────────┐
│  Release         │
│  Candidate       │
│  Build Ready     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌──────────────────┐
│  Deploy to       │────▶│  Run Smoke       │
│  Regression Env  │     │  Tests           │
└─────────────────┘     └────────┬─────────┘
                                 │
                    ┌────────────┼────────────┐
                    │ Pass       │ Fail        │
                    ▼            ▼             │
         ┌──────────────┐ ┌──────────────┐    │
         │ Run Automated │ │ Escalate to  │    │
         │ Suite         │ │ Dev Team     │    │
         └──────┬───────┘ │ Fix & Retest │    │
                │         └──────────────┘    │
    ┌───────────┼───────────┐                 │
    │ Pass      │ Fail      │                 │
    ▼           ▼           │                 │
┌────────┐ ┌────────────┐  │                 │
│Manual  │ │ Triage      │  │                 │
│Tests   │ │ Failures    │  │                 │
└───┬────┘ └─────┬──────┘  │                 │
    │            │          │                 │
    │     ┌──────┼──────┐   │                 │
    │     │ Fix   │Known │   │                 │
    │     │ Now   │Issue │   │                 │
    │     ▼       ▼      │   │                 │
    │ ┌──────┐ ┌──────┐  │   │                 │
    │ │ Fix  │ │ Doc  │  │   │                 │
    │ │ &    │ │ Known│  │   │                 │
    │ │Retest│ │Issue │  │   │                 │
    │ └──┬───┘ └──┬───┘  │   │                 │
    │    │        │      │   │                 │
    └────┼────────┘      │   │                 │
         │               │   │                 │
         ▼               ▼   │                 │
    ┌────────────────────────┼─────────────────┘
    │  Regression Sign-Off    │
    └────────────┬────────────┘
                 │
                 ▼
    ┌────────────────────────┐
    │  Release Go/No-Go      │
    │  Decision              │
    └────────────────────────┘
```

---

## 12. Metrics and Reporting

### 12.1 Regression Test Report Template

```markdown
# Regression Test Report
**Release**: v[X.Y.Z]
**Date**: [YYYY-MM-DD]
**Executor**: [QA Engineer Name]
**Environment**: Regression Test Environment

## Summary
| Metric | Value |
|---|---|
| Total Test Cases | [N] |
| Automated Passed | [N] / [Total Automated] (X%) |
| Manual Passed | [N] / [Total Manual] (X%) |
| Overall Pass Rate | X% |
| New Defects Found | [N] |
| Blockers | [N] |
| Critical | [N] |
| Major | [N] |
| Minor | [N] |

## Automated Test Results
[Link to CI results / test report]

## Manual Test Results
| Test Case ID | Priority | Result | Notes |
|---|---|---|---|
| REG-SERV-001 | P1 | Pass | |
| REG-SERV-002 | P1 | Pass | |
| REG-SERV-003 | P1 | Fail | DEFECT-0123 raised |

## Defects Found
| ID | Severity | Description | Status |
|---|---|---|---|

## Release Recommendation
[Go / No-Go / Go with Conditions]
```

### 12.2 Trend Metrics (Tracked Over Releases)

| Metric | R1.0 | R1.1 | R1.2 | ... |
|---|---|---|---|---|
| Total test cases | | | | |
| Automated coverage % | | | | |
| Regression pass rate % | | | | |
| Defects found in regression | | | | |
| Defect escape to production | | | | |
| Regression execution time | | | | |

### 12.3 Dashboard Integration

Regression test results should be published to:
- **CI/CD Dashboard**: Automated test pass/fail by module
- **QA Dashboard**: Manual test pass/fail, defect metrics, trend charts
- **Release Dashboard**: Overall regression health, go/no-go recommendation

---

## 13. Continuous Improvement

### 13.1 Test Suite Maintenance

| Activity | Frequency | Owner |
|---|---|---|
| Review test case relevance (remove obsolete) | Every sprint | QA Lead |
| Add test cases for new features | Every sprint | QA Engineers |
| Increase automation coverage | Every sprint | QA + Dev |
| Reduce flaky tests (target: < 1% flaky) | Every sprint | QA + Dev |
| Review and update smoke test suite | Monthly | QA Lead |
| Update test data fixtures | When schema changes | QA Engineers |

### 13.2 Retrospective Questions

After each regression cycle, the team should answer:

1. Were there any regressions that our suite missed? Why?
2. Were there false positives (flaky tests)? How many?
3. Did the regression suite take too long? Where are the bottlenecks?
4. Are there tests that never find defects and could be removed?
5. What new tests should be added based on recent production issues?
6. Is the manual regression effort sustainable? What should be automated next?

### 13.3 Automation Roadmap

| Phase | Goal | Timeline |
|---|---|---|
| Phase 1 | Automate all P1 manual tests | Q1 |
| Phase 2 | Automate all P2 manual tests | Q2 |
| Phase 3 | Automate all P3 manual tests | Q3 |
| Phase 4 | Achieve 95%+ automation coverage | Q4 |
| Phase 5 | Self-healing tests, AI-assisted regression selection | Next Year |

---

## Notes

- This strategy should be reviewed and updated quarterly.
- All regression test artifacts (test cases, scripts, data generators) should be version-controlled alongside the application code.
- The regression test suite is living documentation of the system's expected behavior.
- If a manual test case is executed more than 3 times, prioritize it for automation.
