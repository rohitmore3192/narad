# User Flows Document

## Overview

This document describes the primary user flows within Narad. Each flow is presented as a numbered sequence of steps, including decision points, UI states, and expected outcomes. These flows are intended to guide both UI implementation and QA test case creation.

---

## 1. First-Time Setup Wizard Flow

**Trigger**: First login after fresh installation (no servers configured).

**Actor**: `super_admin` user.

### Flow Steps

```
Step 1: Welcome Screen
+-- Display: Welcome illustration, instance name input, brief tagline
+-- Fields: Instance Name (required), Timezone (auto-detected), Language
+-- Action: [Next]

Step 2: Admin Account Setup
+-- Display: Create the initial super admin account
+-- Fields: Full Name, Email, Password, Confirm Password
+-- Validation: Password strength meter, email format check
+-- Action: [Next]

Step 3: Authentication Configuration
+-- Display: Choose authentication provider
+-- Options: Local Auth (recommended for now), LDAP, SAML, OAuth
+-- Local Auth: Configure password policy (expandable, defaults pre-filled)
+-- Decision Point: User selects Local Auth (typical first setup)
+-- Action: [Skip for Now] or [Next]

Step 4: Notification Setup
+-- Display: Configure how alerts will be delivered
+-- Options: Email (SMTP), Slack, Teams, WhatsApp
+-- Email: SMTP host, port, credentials, test button
+-- Decision Point: User can configure now or skip
+-- Action: [Skip for Now] or [Next]

Step 5: Add First Server
+-- Display: "Let's add your first server"
+-- Options: Add Manually, Deploy Agent (copy-paste script), Import CSV
+-- Manual Flow: See "Adding a New Server" flow below (embedded in wizard)
+-- Agent Flow: Display platform tabs (Linux, Windows) with install command
|   +-- Copy button for each command
|   +-- "Waiting for agent connection..." spinner
|   +-- Agent connects -> Server auto-registered -> Success animation
+-- Decision Point: User chooses add method
+-- Action: [Add Server] or [I'll do this later]

Step 6: Completion
+-- Display: Success celebration with summary
+-- Summary: Instance name, admin account, servers added, next steps
+-- Next Steps Links:
|   +-- Go to Dashboard
|   +-- Import API Specifications
|   +-- Create Documentation
|   +-- Configure Monitoring Thresholds
+-- Action: [Go to Dashboard]
```

### Edge Cases

| Scenario | Handling |
|---|---|
| User closes wizard mid-flow | State saved; wizard resumes on next login |
| Agent install fails | Show troubleshooting steps: check firewall, verify connectivity |
| SMTP test fails | Warning with common solutions; allows skipping |
| Password rejected as weak | Show specific requirements not met; block Next until satisfied |

### Expected Outcome

User lands on Dashboard with at least 1 server registered (or empty state with prompts if skipped).

---

## 2. Adding a New Server Flow

**Trigger**: User clicks "+ Add Server" from Server Explorer or Dashboard.

**Actor**: `super_admin`, `admin`, or `operator`.

### Flow Steps

```
Step 1: Choose Add Method
+-- Display: Modal with three options as cards
+-- Option A: Add Manually (fill form) [Icon: Clipboard]
+-- Option B: Deploy Agent (auto-detect) [Icon: Terminal window]
+-- Option C: Import CSV (bulk add) [Icon: Spreadsheet]
+-- Action: User clicks a card

--- PATH A: Add Manually ---

A1: Basic Information
+-- Fields: Hostname*, Display Name, Description, Environment*, Server Role*, Tags
+-- Form validation on Next
+-- [Back] [Next] [Cancel]
+-- Auto-save draft to localStorage

A2: Network Information
+-- Fields: Primary IPv4*, Public IPv4, SSH Port (default 22), Subnet
+-- [Test Connectivity] button:
|   +-- Success: Green check + "Server reachable on port 22"
|   +-- Failure: Red X + "Could not connect" + advice
|   +-- Timeout: Yellow + "Connection timed out" + "Increase timeout" option
+-- [Back] [Next]

A3: Hardware Information (Optional)
+-- Fields: CPU Cores, RAM (GB), Disk (GB), Disk Type, OS, OS Version, Architecture
+-- [Back] [Next] or [Skip - Narad Agent will auto-detect]

A4: Credentials
+-- Fields: SSH Username, Auth Method (Password/Key/Vault), Credential Value
+-- Security Warning: "Credentials are encrypted at rest"
+-- Vault Toggle: "Store in Vault" -> Vault path input field
+-- [Back] [Next] or [Skip]

A5: Monitoring Configuration
+-- Fields: Enable Monitoring toggle, Agent type, Thresholds (pre-filled defaults)
+-- [Back] [Next]

A6: Review and Submit
+-- Summary card showing all entered data in sections
+-- [Edit] link per section to jump back
+-- Note: "Narad will attempt to connect to this server upon creation"
+-- [Back] [Create Server]

A7: Creation Result
+-- Success:
|   +-- Toast: "Server 'web-prod-01' created successfully"
|   +-- Redirect to server detail page
|   +-- If agent detected: Auto-populating hardware data banner
+-- Failure:
|   +-- Error message inline in review
|   +-- [Retry] [Edit and Retry] [Save Anyway]

--- PATH B: Deploy Agent ---

B1: Agent Deployment Instructions
+-- Platform tabs: Linux (deb), Linux (rpm), Linux (curl), Windows, Docker
+-- For Linux: Display curl command with install script
|   +-- Copy button with "Copied!" feedback
+-- Instructions text: SSH into server, paste command, wait for registration
+-- Agent join token displayed (regenerable)
+-- Status: "Waiting for agent to connect..." with pulsating dot
+-- [Configure Proxy] expandable section for air-gapped environments
+-- Actions: [Cancel] [I'll do this manually instead]

B2: Agent Connection Detected
+-- Animation: Agent icon slides in, green checkmark
+-- Display: Detected hostname, OS, CPU, RAM, Disk
+-- Fields to confirm: Environment*, Tags, Server Role*
+-- [Confirm and Register] [Reject]

--- PATH C: Import CSV ---

C1: Download Template / Upload
+-- [Download Template] button -> CSV with headers
+-- Drag-and-drop zone or file picker
+-- Max file size: 10MB
+-- Actions: [Cancel]

C2: Column Mapping
+-- If headers don't match: Mapping UI (CSV column -> Narad field dropdown)
+-- Ignore checkbox per CSV column
+-- [Map and Validate]

C3: Validation Preview
+-- Table showing parsed rows with validation errors highlighted
+-- Summary: "42 of 50 rows valid. 8 rows have errors."
+-- Click error row to see detail: "Row 5: Invalid IP format"
+-- Actions: [Skip Errors and Import] [Download Error Report] [Back]

C4: Import Results
+-- Progress bar during import
+-- Completion: "42 servers created, 8 skipped"
+-- [View Imported Servers] [Download Error Report]
```

### Decision Points Summary

| Point | Question | Options |
|---|---|---|
| Add method | How to add? | Manual, Agent, CSV |
| Manual A3 | Provide hardware now? | Fill form or let agent detect |
| Manual A4 | Provide credentials? | Fill, use Vault, skip |
| Connectivity test fails | Server unreachable | Save as offline, retry, cancel |
| CSV has errors | What to do with bad rows? | Skip, abort, download report |

### Expected Outcome

Server appears in Server Explorer with correct status (Online if reachable, Offline if not, Unknown if awaiting agent).

---

## 3. Creating a Connection Flow

**Trigger**: User clicks "+ New Connection" from Connection Manager.

**Actor**: `super_admin`, `admin`, or `operator`.

### Flow Steps

```
Step 1: Source Selection
+-- UI: Left panel showing Source details card (fills as user selects)
+-- Fields: Source Type*, Source Server/App*, Interface, IP Binding
+-- [Back disabled] [Next]
+-- Validation: Source must be selected

Step 2: Destination Selection
+-- UI: Both source and destination cards now visible
+-- Fields: Destination Type*, Destination Server/App/External*, Port*
+-- Same-server check: Warn if source == destination
+-- [Back] [Next]
+-- Validation: Destination + Port required

Step 3: Protocol Configuration
+-- Fields: Protocol*, Expected Latency, Throughput, Mode, Timeout, Retry, Encryption
+-- Conditional Fields (based on protocol):
|   +-- HTTP/HTTPS: Method, Path, Expected Status, Headers
|   +-- WebSocket: Ping interval, Pong timeout
|   +-- gRPC: Service, Method, Proto upload
|   +-- AMQP/MQTT: Queue, Exchange, QoS
+-- [Back] [Next]

Step 4: Authentication
+-- Decision Point: Is authentication needed?
|   +-- NO -> Skip to Step 5
|   +-- YES -> Show auth form
+-- Fields: Auth Type*, Credentials (masked), Vault reference option
+-- Security: "Secrets encrypted at rest" banner
+-- [Back] [Next]

Step 5: Monitoring Configuration
+-- Fields: Enable*, Interval*, Health Check Type*, Thresholds*, Alert Config
+-- [Back] [Next]

Step 6: Review and Create
+-- Full summary of all 5 steps in cards
+-- [Save as Template] checkbox + template name field
+-- [Test Connection (Quick)] - runs a TCP connect test only
|   +-- Success: Green banner "Connection test passed!"
|   +-- Failure: Yellow warning "Test failed - you can still create and troubleshoot later"
+-- [Back] [Create Connection]
+-- Outcome:
    +-- Success -> Navigate to connection detail with auto-test triggered
    +-- Failure -> Inline error with [Retry]
```

### Template Flow Variant

If user chose "From Template" initially:
- Step 1-5 fields pre-filled from template
- User only fills source, destination, port
- Review step shows template name as badge
- Create and optionally save modified version as new template

### Decision Points

| Point | Question | Options |
|---|---|---|
| Auth needed? | Does connection require auth to test? | Yes (configure), No (skip) |
| Monitor? | Enable health monitoring? | On, Off |
| Protocol | What protocol? | Conditional fields shown |
| Save template? | Reuse this config later? | Yes (name it), No |

### Expected Outcome

Connection appears in Connection Manager with initial status "Unknown" (pending first health check).

---

## 4. Onboarding a New Application Flow

**Trigger**: User navigates to Applications and clicks "+ Onboard Application".

**Actor**: `super_admin`, `admin`.

### Flow Steps

```
Step 1: Application Identity
+-- Fields: Application Name*, Type (Web, API, Worker, Database, Cache, Queue, Other)
+-- Description, Owner Team*, Business Criticality (Critical, High, Medium, Low)
+-- Tags
+-- [Next]

Step 2: Deployment Information
+-- Fields: Repository URL, Deployment Method (CI/CD, Manual, Container, Serverless)
+-- Environment mapping table:
|   +-- Environment | Servers | Version | Status
|   +-- Production  | Dropdown | Text    | Auto-detected
|   +-- Staging     | Dropdown | Text    | Auto-detected
|   +-- Development | Dropdown | Text    | Auto-detected
+-- Add Environment Row button
+-- [Back] [Next]

Step 3: Dependencies
+-- Upstream Dependencies: Multi-select from API Registry or manual entry
+-- Downstream Consumers: Multi-select from Application Catalog
+-- Infrastructure Dependencies:
|   +-- Database (connection selector)
|   +-- Cache (connection selector)
|   +-- Message Queue (connection selector)
|   +-- External Services (URL + description)
+-- [Back] [Next]

Step 4: Documentation
+-- Link existing documentation page (search dropdown)
+-- OR create new documentation stub
+-- Runbook links
+-- On-call rotation link
+-- [Back] [Next]

Step 5: Monitoring Configuration
+-- Enable Application Monitoring toggle
+-- Health Check Endpoint (if API type)
+-- Expected response time SLA
+-- Alert notification preferences
+-- Custom metrics (key-value pairs for application-specific metrics)
+-- [Back] [Next]

Step 6: Review and Complete
+-- Application summary card
+-- Dependency graph preview (mini)
+-- "Auto-discover connections?" checkbox:
|   +-- Narad scans server network data to auto-create connections
+-- [Back] [Onboard Application]
+-- Outcome:
    +-- Success -> Application detail page opened
    +-- Auto-discover runs in background with progress notification
```

### Decision Points

| Point | Question | Options |
|---|---|---|
| Deployment type | How is this app deployed? | CI/CD, Manual, Container, Serverless |
| Documentation | Link existing or create new? | Search and link / Create stub |
| Auto-discover | Let Narad find connections? | Yes (recommended), No (manual only) |

### Expected Outcome

Application appears in catalog with dependency graph populated, connections auto-discovered (if selected), and monitoring configured.

---

## 5. Incident Response Flow

**Trigger**: A critical alert fires and appears on Dashboard.

**Actor**: `operator` or `admin`.

### Flow Steps

```
Phase 1: Alert Detection

Step 1: Alert Notification
+-- Dashboard: Alert card appears in Recent Alerts table (red left border, pulsing)
+-- External: Notification sent via configured channels (Slack, Email, etc.)
+-- Sound: Optional audible alert in Narad UI (bell icon with badge count)
+-- User sees alert: "CPU Usage Critical on db-prod-01: 97.2%"

Step 2: Alert Triage
+-- User clicks alert row or notification link
+-- Navigates to: Alert Detail Page
+-- Display:
|   +-- Alert title, severity badge (Critical), timestamp
|   +-- Source server/application with live metrics
|   +-- Alert timeline (when threshold crossed, current value, threshold value)
|   +-- Related alerts (same server, last 1 hour)
|   +-- Suggested actions (based on alert type):
|       +-- CPU High: "Check running processes", "View top processes", "SSH to server"
|       +-- Disk Full: "View disk usage by directory", "Clean logs"
|       +-- Connection Down: "Test connection", "View firewall rules"
+-- User action: [Acknowledge Alert]
+-- Outcome: Alert status changes to "Acknowledged"; notification stops; timer starts for resolution

--- Phase 2: Investigation ---

Step 3: Deep Dive
+-- User clicks "Investigate" or navigates manually
+-- Path A: Server-centric investigation
|   +-- Navigate to Server Detail -> Overview tab
|   +-- Check real-time resource gauges
|   +-- View Server Detail -> Logs tab -> Filter by time around alert
|   +-- View Server Detail -> Connections tab -> Check active connections
+-- Path B: Connection-centric investigation
|   +-- Navigate to Connection Detail -> Overview tab
|   +-- Check latency and throughput charts for anomaly pattern
|   +-- Run [Test Connection] to get current status
+-- Path C: Timeline correlation
|   +-- Navigate to Dashboard -> Incident Timeline
|   +-- Check for correlated events (deployments, config changes, other alerts)
|   +-- Navigate to Audit Log (Settings -> Audit Log) -> Filter by server and time
+-- Decision Point: Has root cause been identified?
|   +-- YES -> Proceed to RCA documentation (Step 4)
|   +-- NO -> Continue investigation or escalate

Step 4: Root Cause Analysis (RCA)
+-- User opens runbook from Documentation (if exists for this alert type)
+-- User clicks "Create RCA" from alert detail
+-- RCA Form:
|   +-- Incident Title (auto-filled from alert)
|   +-- Root Cause (textarea, markdown)
|   +-- Impact Assessment: Affected services, duration, data loss, users impacted
|   +-- Timeline of Events:
|   |   +-- Auto-populated entries from alert timeline
|   |   +-- Manual entries can be added
|   +-- Resolution Steps (ordered list, markdown)
|   +-- Preventive Measures (ordered list, markdown)
|   +-- Related Incidents (search and link)
|   +-- Attachments (screenshots, logs, configs)
+-- [Save as Draft] [Publish RCA]

--- Phase 3: Resolution ---

Step 5: Execute Resolution
+-- Based on RCA and runbook, user takes action
+-- Actions may include:
|   +-- SSH to server via Narad web terminal (if configured)
|   +-- Restart service (from Server -> Software -> Services tab)
|   +-- Scale resources (manual action logged to audit)
|   +-- Run diagnostic script (custom health check from Connection Manager)
|   +-- Failover to standby (manual or automated via runbook)
+-- User verifies resolution by checking metrics returning to normal
+-- User clicks [Mark as Resolved] on alert

Step 6: Post-Incident
+-- Alert status: Resolved
+-- RCA published and linked to Documentation module
+-- If runbook was updated during incident, new version saved
+-- Post-incident review task created automatically (optional, configured in settings)
+-- Metrics: Incident duration recorded for SLA reporting
+-- Alert detail shows full lifecycle: Triggered -> Acknowledged -> Resolved with timestamps
```

### Decision Points

| Point | Question | Options |
|---|---|---|
| Triage | Acknowledge immediately or investigate first? | Acknowledge, Investigate |
| Investigation path | Server, Connection, or Timeline correlation? | Multiple paths, non-exclusive |
| Root cause found? | Proceed to RCA? | Yes (document), No (keep investigating or escalate) |
| RCA scope | Quick note or full RCA? | Save draft, Publish full RCA |

### Expected Outcome

Alert resolved, RCA documented, metrics restored to healthy, incident lifecycle fully recorded in audit trail.

---

## 6. User Role Management Flow

**Trigger**: Admin navigates to Settings -> Security -> User Management.

**Actor**: `super_admin`, `admin`.

### Flow Steps

```
Step 1: View User List
+-- User table: Name, Email, Role, Status, Last Login, MFA Enabled, Actions
+-- Search and filter bar
+-- [Invite User] button
+-- [Export Users] button

Step 2: Invite New User
+-- Click [Invite User]
+-- Invite Form Modal:
|   +-- Email Address* (single or multiple, comma separated)
|   +-- Role* (dropdown: super_admin, admin, operator, developer, viewer, auditor)
|   +-- Custom Role (if RBAC enabled): Select permission set or create new
|   +-- Server Scope: All Servers, By Environment, By Tag, Specific Servers
|   +-- Documentation Access: All, Specific Sections
|   +-- Expiration Date: Optional auto-disable date
|   +-- Message: Personal note in invitation email
+-- [Preview Invitation Email] -> Shows rendered email
+-- [Send Invitation]
+-- Outcome:
    +-- Success -> Toast "Invitation sent to 3 users"
    +-- User appears in list with status "Invited"
    +-- Invitation email sent with setup link (expires in 7 days)

Step 3: User Accepts Invitation
+-- User clicks link in email -> Lands on "Complete Your Account" page
+-- Steps:
|   +-- Set Password (with requirements from security policy)
|   +-- Set Up MFA (if required by policy) - QR code or TOTP secret
|   +-- Confirm details
+-- After completion: Redirect to Dashboard with welcome tour

Step 4: Modify Existing User
+-- Admin clicks user row -> Edit User Drawer/Modal
+-- Editable Fields:
|   +-- Role (change with confirmation if downgrading)
|   +-- Server Scope
|   +-- Documentation Access
|   +-- Status: Active, Suspended, Deactivated
|   +-- MFA: Reset MFA (forces re-enrollment on next login)
+-- [Save] -> Toast "User updated"
+-- Audit log entry created: "user.role_change"

Step 5: Deactivate / Delete User
+-- Options:
|   +-- Deactivate: User cannot log in; data preserved; status shows "Inactive"
|   +-- Delete: User removed; resources transferred to another user
+-- Deactivate Flow:
|   +-- Confirm dialog: "Deactivate jane@example.com?"
|   +-- [Deactivate] -> User deactivated
+-- Delete Flow:
|   +-- Confirm dialog with resource transfer dropdown:
|   |   +-- "Transfer owned resources to:" [User Selector]
|   +-- Warning: "This cannot be undone"
|   +-- [Delete User] -> User deleted; resources transferred
+-- Outcome: Audit log entry created
```

### Decision Points

| Point | Question | Options |
|---|---|---|
| Role assignment | Which role? | Predefined or custom RBAC |
| Server scope | Which servers can user see? | All, by environment, by tag, specific |
| User removal | Deactivate or delete? | Deactivate (reversible), Delete (permanent) |
| Resource transfer | Who gets orphaned resources? | Select target user |

### Expected Outcome

User created/modified/deleted; all changes reflected in user list, audit log, and access control enforcement.

---

## 7. Certificate Renewal Flow

**Trigger**: Certificate expiring alert fires (< 30 days until expiry).

**Actor**: `admin` or `operator`.

### Flow Steps

```
Step 1: Alert Notification
+-- Alert: "SSL Certificate expiring: api.example.com (14 days remaining)"
+-- Severity: Warning (30d), escalates to Critical (7d)
+-- Notification channels active

Step 2: Identify Affected Resources
+-- Navigate to alert detail
+-- Display:
|   +-- Certificate details: CN, SANs, Issuer, Expiry Date, Key Size, Algorithm
|   +-- Affected servers list (servers using this certificate)
|   +-- Affected connections list (connections using TLS)
|   +-- Affected API endpoints
+-- Decision: Which resources need the renewed cert?

Step 3: Obtain New Certificate
+-- Option A: Narad-managed renewal (if integrated with cert management)
|   +-- Click [Renew Certificate]
|   +-- If ACME/Let's Encrypt:
|   |   +-- Confirm domains
|   |   +-- Choose validation method (HTTP, DNS)
|   |   +-- [Request Certificate]
|   |   +-- Progress: Challenge -> Validation -> Issuance
|   +-- If manual CA: Upload new certificate files
+-- Option B: External renewal
|   +-- User obtains certificate externally
|   +-- Returns to Narad to upload

Step 4: Upload / Deploy Certificate
+-- Certificate Upload Form:
|   +-- Certificate File* (PEM upload or paste)
|   +-- Private Key File* (PEM upload or paste)
|   +-- CA Chain File (PEM upload or paste, optional)
|   +-- Password (if key is encrypted)
|   +-- Vault reference option: Store in Vault path
+-- [Validate Certificate] button:
|   +-- Checks: Key matches cert, cert not expired, chain valid, SANs match
|   +-- Result: Green checkmark with details or Red X with errors
+-- [Save and Deploy]

Step 5: Deploy to Servers
+-- Target Selection:
|   +-- All servers using this certificate (pre-selected)
|   +-- Additional servers (search and add)
+-- Deployment Options:
|   +-- Deploy now
|   +-- Schedule deployment (date/time picker)
|   +-- Restart services after deploy toggle
+-- [Deploy] or [Schedule Deployment]
+-- Progress:
|   +-- Per-server deployment status table
|   +-- Server | Status | Result | Actions
|   +-- web-01 | Deploying... | - | -
|   +-- web-02 | Success | Valid until 2027-07-17 | View
|   +-- web-03 | Failed | Permission denied | Retry, View Logs

Step 6: Verification
+-- After deployment:
|   +-- Auto-verify: Narad tests TLS connection to each server
|   +-- Results table: Server, Old Expiry, New Expiry, TLS Test Result
|   +-- Connection Manager: Affected connections auto-tested
+-- Old certificate archived (not deleted) for 30 days
+-- Alert auto-resolves when all servers have valid certs
+-- Documentation updated with new expiry date (if auto-doc enabled)
```

### Decision Points

| Point | Question | Options |
|---|---|---|
| Renewal method | Narad-managed or external? | Auto-renew (ACME), Upload manually |
| Deployment timing | Deploy now or schedule? | Now, Schedule for maintenance window |
| Service restart | Restart services after deploy? | Yes (recommended), No (manual restart later) |
| Failed deploy | How to handle partial failure? | Retry, Skip, Rollback (re-deploy old cert) |

### Expected Outcome

Certificate renewed across all target servers; alert resolved; new expiry date tracked; old cert archived.

---

## 8. Navigation Patterns

### Global Navigation

```
+------------------------------------------------------------------+
|  [=] Logo  |  Dashboard  Server  Connections  APIs  Docs  Settings|
|                                                       [🔔] [👤] |
+------------------------------------------------------------------+
```

- **Sidebar (collapsible)**: Same links as top nav, expanded with icons + labels
- **Breadcrumbs**: Always present below header; shows current location path
- **Quick Actions (Ctrl+K)**: Command palette for power users
  - "Go to server web-prod-01"
  - "Create new connection"
  - "Search documentation"
  - "Test connection web-prod to db-prod"
  - "View alerts for db-prod-01"

### Mobile Navigation

| Screen | Pattern |
|---|---|
| < 960px | Top nav collapses to hamburger menu; sidebar hidden |
| < 600px | Bottom navigation bar (4-5 primary actions); rest in hamburger menu |

---

## Cross-Cutting Concerns

### Error Handling (All Flows)

| Scenario | User Feedback | Recovery |
|---|---|---|
| Network error during save | Toast: "Network error. Changes saved locally." | Auto-retry when connection resumes |
| Validation failure | Inline field errors + summary at top | Fix errors and resubmit |
| Permission denied | 403 page or toast: "You do not have permission" | User can request access from admin |
| Server 500 error | Toast: "Something went wrong. Our team has been notified." | [Retry] button, [Report Issue] link |
| Session expired | Modal: "Your session has expired" | Redirect to login with return URL |
| Rate limited | Toast: "Too many requests. Please wait X seconds." | Auto-retry after backoff |

### Loading States (All Flows)

| Context | Loading Indicator |
|---|---|
| Page navigation | Top progress bar (NProgress-style) |
| Data table loading | Skeleton rows (3-5 placeholder rows with pulsing animation) |
| Form submission | Button spinner + disabled state + "Submitting..." text |
| File upload | Progress bar with percentage and speed |
| Chart loading | Skeleton placeholder matching chart dimensions |
| Real-time connection | Pulsing dot with "Connecting..." or "Live" tooltip |

### Confirmation Dialogs (All Flows)

Used for destructive or irreversible actions:

| Action | Dialog Content |
|---|---|
| Delete server | "Delete 'web-prod-01'? All associated data (connections, alerts, docs) will be removed. This cannot be undone. Type the server name to confirm." |
| Delete connection | "Delete connection 'web-prod -> db-prod'? Monitoring will stop." |
| Delete user | "Delete user 'jane@example.com'? Owned resources must be transferred." |
| Bulk delete | "Delete 5 servers? This will remove all associated data." |
| Restore backup | "Restoring will overwrite current data. All changes since backup will be lost." |
| Disable monitoring | "Disable monitoring for 10 servers? Alerts will not fire for these servers." |
