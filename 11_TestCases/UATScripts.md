# Narad UAT Scripts

> **Status:** Approved | **Version:** 1.0 | **Audience:** QA / Product Owner / UAT Participants

## Document Information

| Field | Value |
|-------|-------|
| Document ID | NARAD-UAT-001 |
| Version | 1.0 |
| Status | Approved |
| Author | QA Team |
| Last Updated | 2026-07-19 |

## Overview

This document provides User Acceptance Testing (UAT) scripts for Narad. Each script covers a complete user workflow with step-by-step instructions, expected results, and sign-off criteria. UAT participants should execute these scripts in the UAT environment.

## UAT Environment

```
URL: https://uat.narad.company.com
Credentials: Provided separately per UAT participant
Support: #uat-support Slack channel
Duration: 3 days per sprint UAT; 5 days for release UAT
```

## UAT-001: Admin User Management

**Priority:** P0 | **Tester:** Admin role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as admin user | Dashboard loads | [ ] |
| 2 | Navigate to Administration → Users | User list displayed | [ ] |
| 3 | Click "Add User" | User creation form opens | [ ] |
| 4 | Enter: name, email, role=Operator, temp password | Fields validate | [ ] |
| 5 | Click "Create User" | User appears in list with "Active" status | [ ] |
| 6 | Click on new user → Edit | User edit form with current values | [ ] |
| 7 | Change role to "Viewer" | Role dropdown updates | [ ] |
| 8 | Click "Save" | Success message; user role updated | [ ] |
| 9 | Search users by name | Filtered list shows matching users | [ ] |
| 10 | Click "Disable" on test user | Confirmation dialog → user disabled | [ ] |
| 11 | Verify disabled user cannot login | Login rejected with "Account disabled" | [ ] |
| 12 | Click "Enable" on test user | User re-enabled | [ ] |
| 13 | Logout → Login as disabled-then-enabled user | Login succeeds | [ ] |
| 14 | Delete test user (Admin) | Confirmation → user removed from list | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-002: Server Registration

**Priority:** P0 | **Tester:** Operator role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as operator | Dashboard loads | [ ] |
| 2 | Navigate to Servers | Server list displayed | [ ] |
| 3 | Click "Register Server" | Registration form opens | [ ] |
| 4 | Fill: Name, Hostname, Platform (Linux), Tags (production, web) | Form validates all fields | [ ] |
| 5 | Click "Register" | Server appears in list, token displayed | [ ] |
| 6 | Copy the registration token | Token copied to clipboard | [ ] |
| 7 | (Simulated) Register agent using token | Agent status changes to "Online" | [ ] |
| 8 | Click on server → View Details | Server details page: metrics, tags, connections | [ ] |
| 9 | Check "Last Heartbeat" timestamp | Timestamp is recent (< 30 seconds) | [ ] |
| 10 | Click "Edit" → Change tags | Tags updated successfully | [ ] |
| 11 | Click "Restart Agent" (from NCC) | Confirmation → restart initiated | [ ] |
| 12 | Verify agent reconnects after restart | Agent status → Online within 30 seconds | [ ] |
| 13 | Click "Deregister" on test server | Confirmation → server removed | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-003: Connection Testing

**Priority:** P0 | **Tester:** Operator role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as operator | Dashboard loads | [ ] |
| 2 | Navigate to Connections | Connection list displayed | [ ] |
| 3 | Click "New Connection" | Connection creation form | [ ] |
| 4 | Select source agent (bastion-host) | Agent selected | [ ] |
| 5 | Select target agent (db-server) | Agent selected | [ ] |
| 6 | Select protocol: TCP, port: 5432 | Protocol and port set | [ ] |
| 7 | Enable compression: Auto | Compression toggle on | [ ] |
| 8 | Click "Create Connection" | Connection appears with "Active" status | [ ] |
| 9 | Click on connection → Test | Connection test runs, shows latency | [ ] |
| 10 | Verify latency < 50ms (local network) | Latency displayed, within threshold | [ ] |
| 11 | Click "Disconnect" | Connection status → "Disconnected" | [ ] |
| 12 | Click "Reconnect" | Connection status → "Active" | [ ] |
| 13 | View connection logs | Log entries shown with timestamps | [ ] |
| 14 | Click "Delete" on test connection | Confirmation → connection removed | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-004: Topology Viewing

**Priority:** P1 | **Tester:** Operator / Admin role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as operator | Dashboard loads | [ ] |
| 2 | Navigate to Topology | Topology map/graph displayed | [ ] |
| 3 | Verify all registered servers visible | All servers shown as nodes | [ ] |
| 4 | Verify all active connections visible | Connections shown as edges | [ ] |
| 5 | Click on a server node | Server details popup shown | [ ] |
| 6 | Click on a connection edge | Connection details popup shown | [ ] |
| 7 | Zoom in/out on topology | Zoom works with mouse wheel/buttons | [ ] |
| 8 | Drag to pan topology | Pan works with click-and-drag | [ ] |
| 9 | Filter by tag (e.g., "production") | Only matching servers/connections shown | [ ] |
| 10 | Toggle "Show offline servers" | Offline servers appear/disappear | [ ] |
| 11 | Export topology as image | PNG downloaded successfully | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-005: AI Chat Interaction

**Priority:** P1 | **Tester:** Any role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as any user | Dashboard loads | [ ] |
| 2 | Click AI Chat icon (bottom-right) | Chat panel opens | [ ] |
| 3 | Verify welcome message | AI introduces itself with capabilities | [ ] |
| 4 | Ask: "List all online agents" | AI responds with agent list | [ ] |
| 5 | Ask: "Show me agent details for [agent-name]" | AI shows agent details | [ ] |
| 6 | Ask: "What is the CPU usage of [agent-name]?" | AI shows CPU metric | [ ] |
| 7 | Ask: "Are there any active alerts?" | AI lists alerts or reports none | [ ] |
| 8 | Ask: "Create a connection between agent-a and agent-b on port 8080" | AI confirms or asks for missing info | [ ] |
| 9 | Ask: "What can you help me with?" | AI lists supported commands | [ ] |
| 10 | Close chat panel | Chat panel closes, icon remains | [ ] |
| 11 | Reopen chat | Previous conversation preserved | [ ] |
| 12 | Click "Clear Chat" | Conversation cleared, welcome message shown | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-006: Diagnostics

**Priority:** P1 | **Tester:** Admin role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as admin | Dashboard loads | [ ] |
| 2 | Navigate to Diagnostics | Diagnostics page loads | [ ] |
| 3 | Click "Run All Checks" | All diagnostic checks execute | [ ] |
| 4 | Verify DB Connectivity check | PASS — database reachable | [ ] |
| 5 | Verify Redis Connectivity check | PASS — cache reachable | [ ] |
| 6 | Verify Agent Heartbeat check | PASS — all agents responding | [ ] |
| 7 | Verify Certificate Expiry check | PASS — certs valid, expiry shown | [ ] |
| 8 | Verify Disk Space check | PASS — disk usage shown | [ ] |
| 9 | Review summary | Overall health score displayed | [ ] |
| 10 | Click "Download Report" | Diagnostic report PDF downloaded | [ ] |
| 11 | Run selective check (only DB) | Only DB check runs, others skipped | [ ] |
| 12 | Verify failed check shows remediation | "Fix" button/suggestion for any failed check | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT-007: Backup and Restore

**Priority:** P1 | **Tester:** Admin role user

| Step | Action | Expected Result | Pass/Fail |
|------|--------|----------------|-----------|
| 1 | Login as admin | Dashboard loads | [ ] |
| 2 | Navigate to Settings → Backup | Backup page loads | [ ] |
| 3 | Click "Create Backup" | Backup job starts with progress bar | [ ] |
| 4 | Wait for backup completion | Status: "Completed", file size, duration | [ ] |
| 5 | Note down some current data (agent count, user count) | Data noted for later comparison | [ ] |
| 6 | Download backup file | Backup file (.sql.gz) downloaded | [ ] |
| 7 | Create a test user (to verify restore overwrites) | Test user created | [ ] |
| 8 | Navigate to Settings → Restore | Restore page loads | [ ] |
| 9 | Upload the backup file just downloaded | File selected, validated | [ ] |
| 10 | Click "Preview Restore" | Shows what will be restored | [ ] |
| 11 | Click "Confirm Restore" | Warning dialog → restore proceeds | [ ] |
| 12 | Verify restore completion | Success message, system restarted | [ ] |
| 13 | Compare data with noted values | Data matches pre-backup state | [ ] |
| 14 | Verify test user from step 7 is gone (wasn't in backup) | Test user no longer exists | [ ] |

**Sign-off:** __________________ Date: ____________

---

## UAT Acceptance Criteria

| Criteria | Threshold | Met? |
|----------|-----------|------|
| All P0 scripts pass | 100% | [ ] |
| P1 scripts pass | >= 95% | [ ] |
| Critical defects found | 0 (S0/S1) | [ ] |
| Major defects found | <= 3 (S2) with workarounds | [ ] |
| UI/UX issues | Logged, non-blocking | [ ] |
| Performance acceptable | Pages load < 3 seconds | [ ] |

## Defect Logging Template

```
Title: [UAT] [Script-ID] [Brief Description]
Priority: P0/P1/P2/P3
Script: UAT-00X, Step N
Environment: UAT
Actual Result: [What happened]
Expected Result: [What should happen]
Screenshot: [Attach]
Browser: Chrome/Firefox version
```

## Sign-off

| Role | Name | Signature | Date |
|------|------|-----------|------|
| Product Owner | | | |
| QA Lead | | | |
| Engineering Manager | | | |

## Related Documentation

- [TestPlan.md](TestPlan.md) — Master Test Plan
- [TestAutomation.md](TestAutomation.md) — Test Automation Strategy
- [E2ETests.md](E2ETests.md) — E2E Test Scenarios
