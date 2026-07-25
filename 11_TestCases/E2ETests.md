# Narad End-to-End Test Scenarios

> **Status:** Approved | **Version:** 1.0 | **Audience:** QA / Product Owners

## Document Information

| Field | Value |
|-------|-------|
| Document ID | NARAD-E2E-001 |
| Version | 1.0 |
| Status | Approved |
| Author | QA Team |
| Last Updated | 2026-07-19 |

## Overview

This document defines end-to-end (E2E) test scenarios that validate complete user workflows across all Narad components. Each scenario covers a real-world user journey from start to finish.

## Test Environment

- **Test runner:** Playwright (Chromium, Firefox)
- **Environment:** Docker Compose test stack
- **URL:** `http://localhost:8080` (local), `https://staging.narad.company.com` (staging)
- **Credentials:** Pre-seeded test users per scenario
- **Cleanup:** Database reset between scenarios

## Scenario 1: User Registration to AI Chat

**Priority:** P0 | **ID:** E2E-001

**Story:** A new trader registers, logs in, adds a server, creates a connection, views the dashboard, and asks the AI a trading question.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Navigate to `/register` | Registration page loads |
| 2 | Fill form: name, email, password, confirm password | Form validates |
| 3 | Click "Create Account" | Redirect to login with success message |
| 4 | Login with new credentials | Redirect to dashboard |
| 5 | Verify dashboard loads | Agent count, connection count, alerts visible |
| 6 | Navigate to "Servers" → "Add Server" | Server form opens |
| 7 | Enter server details (name, hostname, platform) | Form validates |
| 8 | Click "Add Server" | Server appears in list, token generated |
| 9 | Navigate to "Connections" → "New Connection" | Connection form opens |
| 10 | Select source agent, target agent, protocol TCP, port 5432 | Form validates |
| 11 | Click "Create Connection" | Connection appears in list with "Pending" status |
| 12 | Navigate back to Dashboard | Dashboard reflects new server + connection |
| 13 | Open AI Chat panel | Chat interface loads with welcome message |
| 14 | Type: "What is my overall system health?" | AI responds with health summary |
| 15 | Type: "Are there any alerts I should know about?" | AI lists active alerts |
| 16 | Verify AI response references actual data | Response matches visible dashboard data |

**Playwright Implementation:**

```typescript
test('E2E-001: User registration to AI chat', async ({ page }) => {
  const testUser = { name: 'Test Trader', email: `trader-${Date.now()}@test.com`, password: 'TestPass123!' };

  // Step 1-3: Register
  await page.goto('/register');
  await page.fill('[data-testid="reg-name"]', testUser.name);
  await page.fill('[data-testid="reg-email"]', testUser.email);
  await page.fill('[data-testid="reg-password"]', testUser.password);
  await page.fill('[data-testid="reg-confirm-password"]', testUser.password);
  await page.click('[data-testid="reg-submit"]');
  await expect(page.locator('[data-testid="login-page"]')).toBeVisible();

  // Step 4: Login
  await page.fill('[data-testid="login-email"]', testUser.email);
  await page.fill('[data-testid="login-password"]', testUser.password);
  await page.click('[data-testid="login-submit"]');
  await expect(page.locator('[data-testid="dashboard"]')).toBeVisible();

  // Step 5: Dashboard elements
  await expect(page.locator('[data-testid="agent-count"]')).toBeVisible();
  await expect(page.locator('[data-testid="connection-count"]')).toBeVisible();

  // Step 6-8: Add server
  await page.click('[data-testid="nav-servers"]');
  await page.click('[data-testid="add-server-btn"]');
  await page.fill('[data-testid="server-name"]', 'Test Server 01');
  await page.fill('[data-testid="server-hostname"]', 'test-server-01');
  await page.selectOption('[data-testid="server-platform"]', 'linux');
  await page.click('[data-testid="server-submit"]');
  await expect(page.locator('text=Test Server 01')).toBeVisible();

  // Step 9-11: Create connection
  await page.click('[data-testid="nav-connections"]');
  await page.click('[data-testid="new-connection-btn"]');
  await page.selectOption('[data-testid="conn-protocol"]', 'tcp');
  await page.fill('[data-testid="conn-port"]', '5432');
  await page.click('[data-testid="conn-submit"]');
  await expect(page.locator('text=5432')).toBeVisible();

  // Step 12: Dashboard reflects changes
  await page.click('[data-testid="nav-dashboard"]');
  await page.waitForTimeout(1000);

  // Step 13-16: AI Chat
  await page.click('[data-testid="ai-chat-toggle"]');
  await expect(page.locator('[data-testid="ai-chat-panel"]')).toBeVisible();
  const chatInput = page.locator('[data-testid="ai-chat-input"]');
  await chatInput.fill('What is my overall system health?');
  await page.click('[data-testid="ai-chat-send"]');
  await expect(page.locator('[data-testid="ai-chat-message"]')).toBeVisible({ timeout: 15000 });
});
```

## Scenario 2: Setup Wizard Flow

**Priority:** P0 | **ID:** E2E-002

**Story:** A first-time admin completes the setup wizard to configure the NCC instance.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Login as new admin (first login) | Setup wizard auto-launches |
| 2 | Step 1 — Organization Info: Enter org name, timezone, currency | "Next" button activates |
| 3 | Step 2 — License: Paste license key | License validated, expiry shown |
| 4 | Step 3 — Email Config: Enter SMTP details | Test email sent, received |
| 5 | Step 4 — Security: Set password policy, MFA requirements | Settings saved |
| 6 | Step 5 — Agent Defaults: Set heartbeat interval, log retention | Settings saved |
| 7 | Step 6 — Review: Verify all settings | Summary correct |
| 8 | Click "Finish Setup" | Wizard closes, redirected to dashboard |
| 9 | Login again | Wizard does not appear (completed) |

## Scenario 3: Agent Lifecycle

**Priority:** P0 | **ID:** E2E-003

**Story:** An admin manages the full agent lifecycle from registration to decommission.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Navigate to Agents → Generate Token | Token generated with expiry |
| 2 | Simulate agent connection (API call) | Agent appears as "registering" |
| 3 | Wait for agent heartbeat | Agent status → "online" |
| 4 | View agent details | Metrics, tags, connections shown |
| 5 | Assign task to agent | Task appears in agent's task list |
| 6 | Agent completes task | Task status → "completed" |
| 7 | Simulate agent disconnection | Agent status → "offline" after timeout |
| 8 | Agent reconnects | Agent status → "online" |
| 9 | Delete agent | Confirmation dialog → agent removed from list |

## Scenario 4: Alert Lifecycle

**Priority:** P1 | **ID:** E2E-004

**Story:** An operator handles an alert from creation to resolution.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Trigger alert condition (API/external) | Alert appears in dashboard |
| 2 | Verify alert severity and details | Correct severity, timestamp, source |
| 3 | Acknowledge alert | Alert status → "Acknowledged" |
| 4 | View alert details | Full alert info, related metrics shown |
| 5 | Investigate — view related agent/connection | Linked resources open |
| 6 | Take action — restart agent (simulated) | Action logged in alert history |
| 7 | Resolve alert | Alert status → "Resolved", moves to history |
| 8 | Verify audit log entry | Alert lifecycle recorded in audit |

## Scenario 5: RBAC Access Control

**Priority:** P1 | **ID:** E2E-005

**Story:** Verify that different roles have appropriate access.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Login as Superadmin | Full access to all pages |
| 2 | Login as Admin | Access to user management, agent management, connections |
| 3 | Login as Operator | View all, manage connections, acknowledge alerts |
| 4 | Login as Viewer | Dashboard visible but no edit buttons |
| 5 | Login as Auditor | Audit logs accessible, no modifications allowed |
| 6 | Viewer attempts: Delete agent | 403 Forbidden |
| 7 | Operator attempts: Delete user | 403 Forbidden |
| 8 | Superadmin creates custom role | Custom permissions enforced |

## Scenario 6: Configuration Push

**Priority:** P1 | **ID:** E2E-006

**Story:** Admin pushes a configuration update to all agents.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Navigate to Configuration | Current config displayed |
| 2 | Edit configuration value (log level: debug) | Change saved as draft |
| 3 | Preview affected agents | List shows all target agents |
| 4 | Push configuration | Push status shows per-agent progress |
| 5 | All agents report "Applied" | Config status → "Synced" for all |
| 6 | Verify on agent side (API) | Agent logs show new log level applied |
| 7 | Rollback configuration | Revert to previous version |
| 8 | Verify rollback | Agents back to previous config |

## Scenario 7: Task Orchestration

**Priority:** P1 | **ID:** E2E-007

**Story:** User creates a workflow of tasks and monitors execution.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Navigate to Tasks → New Task | Task creation form |
| 2 | Select task type: Script Execution | Script options shown |
| 3 | Enter script: `systemctl status nginx` | Script validated |
| 4 | Select target agent | Agent picker shows available agents |
| 5 | Set schedule: Run now | Task created with "Pending" status |
| 6 | Monitor task execution | Status: Pending → Running → Completed |
| 7 | View task output | Script stdout/stderr displayed |
| 8 | Create chain: Task 1 → Task 2 (conditional) | Task 2 waits for Task 1 |
| 9 | Task 1 completes successfully | Task 2 auto-starts |
| 10 | Task 2 completes | Both tasks show "Completed" |

## Scenario 8: Backup and Restore

**Priority:** P1 | **ID:** E2E-008

**Story:** Admin performs backup and verifies restore capability.

**Test Steps:**

| Step | Action | Expected |
|------|--------|----------|
| 1 | Navigate to Settings → Backup | Backup page loads |
| 2 | Click "Create Backup" | Backup job starts, progress shown |
| 3 | Wait for backup completion | Status: "Completed", file size shown |
| 4 | Download backup file | File downloads successfully |
| 5 | List backup history | Latest backup listed with metadata |
| 6 | Simulate data loss (delete agent record) | Agent removed from list |
| 7 | Navigate to Settings → Restore | Restore page loads |
| 8 | Select latest backup | Backup details shown |
| 9 | Click "Restore" | Confirm dialog → restore progresses |
| 10 | Verify restored data | Deleted agent reappears in list |
| 11 | Verify audit log | Restore operation logged |

## Execution Commands

```bash
# Run all E2E scenarios
cd test/e2e && npx playwright test

# Run specific scenario
cd test/e2e && npx playwright test --grep "E2E-001"

# Run with UI
cd test/e2e && npx playwright test --ui

# Run with debug
cd test/e2e && npx playwright test --grep "E2E-001" --debug

# Run on staging environment
E2E_BASE_URL=https://staging.narad.company.com npx playwright test
```

## Test Data Setup

```bash
# Seed E2E test data
./scripts/seed-e2e-data.sh

# Reset E2E test data
./scripts/reset-e2e-data.sh
```

## Related Documentation

- [TestPlan.md](TestPlan.md) — Master Test Plan
- [TestAutomation.md](TestAutomation.md) — Test Automation Strategy
- [IntegrationTests.md](IntegrationTests.md) — Integration Test Plan
- [UATScripts.md](UATScripts.md) — UAT Scripts
