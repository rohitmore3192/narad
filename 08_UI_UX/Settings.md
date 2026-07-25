# Settings UI Specification

## Overview

The Settings module provides a centralized interface for configuring all aspects of the Narad deployment. It uses a two-panel layout with a navigation sidebar and a content area, organized into logical setting groups.

---

## Layout

```
+------------------------------------------------------------------+
|  [Breadcrumb: Dashboard > Settings]                               |
+------------------------------------------------------------------+
|  +---------------------+ +--------------------------------------+ |
|  |                     | |                                      | |
|  | Settings Navigation | | Content Area                         | |
|  |                     | | (Form / Configuration Panel)         | |
|  |  ⚙ General          | |                                      | |
|  |  🔒 Security        | |                                      | |
|  |  🔔 Notifications   | |                                      | |
|  |  📊 Monitoring      | |                                      | |
|  |  🔗 Integrations    | |                                      | |
|  |  💾 Backup           | |                                      | |
|  |  📜 License          | |                                      | |
|  |  📋 Audit Log       | |                                      | |
|  |                     | |                                      | |
|  +---------------------+ +--------------------------------------+ |
+------------------------------------------------------------------+
```

### Responsive

| Breakpoint | Layout |
|---|---|
| >= 960px | Sidebar (240px) + Content |
| < 960px | Sidebar as top tabs or hamburger menu; content full-width |
| < 600px | Sidebar as full-screen overlay |

---

## 1. General Settings

### Instance Configuration

| Field | Type | Default | Description |
|---|---|---|---|
| Instance Name | Text | `Narad` | Display name shown in header, page titles, and notifications |
| Instance Tagline | Text | — | Short description shown on login page |
| Timezone | Dropdown | Auto-detected | IANA timezone (e.g., `America/New_York`, `Asia/Kolkata`); affects all timestamps in UI |
| Language | Dropdown | `English (US)` | UI language; supported: English, Spanish, French, German, Japanese, Hindi |
| Date Format | Dropdown | `YYYY-MM-DD` | Options: MM/DD/YYYY, DD/MM/YYYY, YYYY-MM-DD, locale-aware |
| Time Format | Radio | `24-hour` | 12-hour or 24-hour |
| First Day of Week | Dropdown | `Sunday` | Affects calendar widgets |
| Logo | File Upload | Default | Custom logo displayed in header and login page; max 500KB, PNG/SVG |
| Favicon | File Upload | Default | Custom browser favicon; max 100KB, ICO/PNG/SVG |

### Dashboard Defaults

| Field | Type | Default |
|---|---|---|
| Default Dashboard Time Range | Dropdown | `Last 1 hour` |
| Auto-Refresh Interval (s) | Number | 30 |
| Default Number of Alerts Shown | Number | 20 |

### Maintenance Mode

| Field | Type | Description |
|---|---|---|
| Enable Maintenance Mode | Toggle | When on, shows maintenance banner to non-admin users |
| Maintenance Message | Textarea | Custom message shown on maintenance banner |
| Allowed IPs (bypass) | Textarea | IP addresses that can bypass maintenance mode (one per line) |

### Save Behavior

- "Save" button per section
- Auto-save indicator for individual fields (debounced, 2s after last change)
- "Reset to Defaults" button with confirmation dialog

---

## 2. Security Settings

### Authentication Providers

List of configured auth providers in a table:

| Provider | Status | Users | Last Synced | Actions |
|---|---|---|---|---|
| Local (Username/Password) | ● Active | 24 | — | Edit, Disable |
| LDAP | ● Active | 156 | 5 min ago | Edit, Sync Now, Disable |
| SAML (Okta) | ● Active | 89 | 10 min ago | Edit, Sync Now, Disable |
| OAuth2 (Google Workspace) | ⚪ Disabled | — | — | Configure |

**Add Provider** button opens provider-specific configuration form:

#### Local Auth Config

| Field | Type | Description |
|---|---|---|
| Minimum Password Length | Number (8-128) | Default: 12 |
| Require Uppercase | Toggle | Default: On |
| Require Lowercase | Toggle | Default: On |
| Require Numbers | Toggle | Default: On |
| Require Special Chars | Toggle | Default: On |
| Password Expiry (days) | Number | 0 = never expires |
| Password History Count | Number | Prevent reuse of last N passwords |
| Max Failed Attempts | Number | Account lockout threshold, default: 5 |
| Lockout Duration (min) | Number | Default: 30 |
| Allow Self-Registration | Toggle | Default: Off |

#### LDAP Config

| Field | Type | Description |
|---|---|---|
| LDAP Server URL | Text | e.g., `ldaps://ldap.example.com:636` |
| Bind DN | Text | e.g., `cn=admin,dc=example,dc=com` |
| Bind Password | Password | Stored encrypted or Vault reference |
| Search Base DN | Text | e.g., `ou=users,dc=example,dc=com` |
| User Filter | Text | e.g., `(uid={username})` |
| Group Filter | Text | LDAP group filter for role mapping |
| SSL/TLS | Toggle | Require secure connection |
| CA Certificate | File Upload | PEM file for custom CA |
| Sync Interval (min) | Number | Default: 15 |
| Test Connection | Button | Validates LDAP config before saving |

#### SAML Config

| Field | Type | Description |
|---|---|---|
| Identity Provider Entity ID | Text | From IdP metadata |
| IdP SSO URL | Text | Single Sign-On endpoint |
| IdP SLO URL | Text | Single Logout endpoint (optional) |
| IdP Certificate | Textarea or Upload | X.509 certificate (PEM) |
| SP Entity ID | Text | Auto-generated, editable |
| Attribute Mapping | Key-Value List | Map IdP attributes to Narad fields (email, name, role) |
| Sign Auth Requests | Toggle | Default: On |
| Requested Auth Context | Text | Default: `urn:oasis:names:tc:SAML:2.0:ac:classes:PasswordProtectedTransport` |

#### OAuth2 / OIDC Config

| Field | Type | Description |
|---|---|---|
| Provider | Dropdown | Google, GitHub, Azure AD, GitLab, Custom |
| Client ID | Text | From OAuth provider |
| Client Secret | Password | From OAuth provider |
| Authorization URL | Text | Auto-filled for known providers |
| Token URL | Text | Auto-filled for known providers |
| User Info URL | Text | Auto-filled for known providers |
| Scopes | Multi-select | openid, profile, email, etc. |
| Attribute Mapping | Key-Value List | Map OAuth claims to Narad fields |

### Session Settings

| Field | Type | Default | Description |
|---|---|---|---|
| Session Timeout (min) | Number | 60 | Inactivity timeout; 0 = never |
| Max Concurrent Sessions | Number | 5 | Per user |
| JWT Token Expiry (min) | Number | 15 | Access token lifetime |
| Refresh Token Expiry (days) | Number | 7 | Refresh token lifetime |
| Enforce IP Binding | Toggle | Off | Bind tokens to requesting IP |

### IP Whitelist / Blacklist

| Field | Type | Description |
|---|---|---|
| Enable IP Filtering | Toggle | On/Off |
| Default Policy | Radio | Allow (whitelist mode) or Deny (blacklist mode) |
| IP Ranges | Textarea | CIDR notation, one per line |

Supports both IPv4 and IPv6. Invalid entries highlighted with red underline.

### API Security

| Field | Type | Default |
|---|---|---|
| Rate Limit (req/min) | Number | 300 |
| Rate Limit Window (s) | Number | 60 |
| API Key Expiry (days) | Number | 365 |
| Require API Key for External Access | Toggle | On |
| CORS Allowed Origins | Textarea | One origin per line; `*` for all |

---

## 3. Notification Settings

### Email Configuration

| Field | Type | Description |
|---|---|---|
| SMTP Host | Text | e.g., `smtp.example.com` |
| SMTP Port | Number | Default: 587 |
| SMTP Username | Text | SMTP auth username |
| SMTP Password | Password | SMTP auth password (or Vault reference) |
| Encryption | Dropdown | None, SSL/TLS, STARTTLS |
| From Address | Email | Sender address for all emails |
| From Name | Text | Sender display name |
| Reply-To Address | Email | Optional |

**Test Email** button: Sends a test email to the current user's email. Shows success/error toast.

### Email Notification Rules

Multi-select which events trigger email:

| Event | Default |
|---|---|
| New Critical Alert | ✓ On |
| New Warning Alert | ✓ On |
| Alert Acknowledged | ✓ On |
| Alert Resolved | ✓ On |
| Server Offline | ✓ On |
| Server Back Online | ✓ On |
| Connection Failed | ✓ On |
| Connection Restored | ✓ On |
| Certificate Expiring (<30 days) | ✓ On |
| Backup Completed | Off |
| Backup Failed | ✓ On |
| User Invitation | ✓ On |
| Password Changed | ✓ On |
| Weekly Summary Report | Off |

### WhatsApp Configuration

| Field | Type | Description |
|---|---|---|
| Enable WhatsApp | Toggle | On/Off |
| Twilio Account SID | Text | From Twilio console |
| Twilio Auth Token | Password | From Twilio console (or Vault reference) |
| Twilio Phone Number | Text | WhatsApp-enabled Twilio number |
| Default Recipients | Multi-input | Phone numbers for system-level notifications |
| Template Namespace | Text | Twilio message template namespace |

**Test WhatsApp** button: Sends test message to configured number.

### Slack Configuration

| Field | Type | Description |
|---|---|---|
| Enable Slack | Toggle | On/Off |
| Bot Token | Password | Slack Bot User OAuth Token (starts with `xoxb-`) |
| Signing Secret | Password | Slack app signing secret |
| Default Channel | Text | Channel name or ID (e.g., `#alerts`) |
| App Mention Response | Toggle | Respond to @mentions of the bot |

**Test Slack** button: Posts test message to configured channel.

**Channel Mapping**: Optional per-severity channel override:

| Severity | Channel |
|---|---|
| Critical | `#alerts-critical` |
| Warning | `#alerts-warning` |
| Info | `#alerts-info` |

### Microsoft Teams Configuration

| Field | Type | Description |
|---|---|---|
| Enable Teams | Toggle | On/Off |
| Webhook URL | Text | Incoming Webhook URL from Teams channel |
| Default Team/Channel | Text | Display reference |

**Test Teams** button: Sends adaptive card test message.

### Notification Preferences (Per-User Override)

Users can override notification settings for themselves:
- Which channels receive notifications (checkboxes)
- Quiet hours (time range when notifications are suppressed)
- Digest mode: Receive batched notifications (hourly, daily) instead of real-time

---

## 4. Monitoring Settings

### Global Thresholds

Default thresholds applied to all servers unless overridden per-server:

| Metric | Warning Threshold | Critical Threshold | Unit |
|---|---|---|---|
| CPU Usage | 75 | 90 | % |
| Memory Usage | 80 | 95 | % |
| Disk Usage | 80 | 92 | % |
| Disk I/O Wait | 15 | 30 | % |
| Network Bandwidth | 80 | 95 | % of capacity |
| Swap Usage | 50 | 80 | % |
| Load Average | Cores × 1.0 | Cores × 2.0 | ratio |
| System Uptime Change | — | Any reboot | boolean |

### Threshold Override

Table showing per-server overrides:

| Server | Metric | Default | Override | Actions |
|---|---|---|---|---|
| db-prod-01 | CPU Critical | 90% | 85% | Edit, Remove |
| web-prod-01 | Disk Warning | 80% | 70% | Edit, Remove |

**Add Override** Modal: Select server → Select metric → Set threshold value.

### Data Retention

| Data Type | Default Retention | Options |
|---|---|---|
| Real-time Metrics (raw) | 7 days | 1d, 3d, 7d, 14d, 30d |
| Hourly Aggregates | 90 days | 30d, 60d, 90d, 180d, 365d |
| Daily Aggregates | 2 years | 365d, 730d, 1095d, Forever |
| Alerts | Forever | 30d, 90d, 180d, 365d, Forever |
| Audit Logs | 1 year | 90d, 180d, 365d, 730d, Forever |
| Connection Check Results | 30 days | 7d, 14d, 30d, 90d |

**Warning**: Changing retention downward will trigger data cleanup.

### Polling Intervals

| Metric Type | Default Interval | Min | Max | Description |
|---|---|---|---|---|
| Server Health Check | 60s | 10s | 600s | Agent connectivity and basic health |
| Resource Metrics (CPU/RAM/Disk) | 30s | 10s | 300s | Detailed resource utilization |
| Connection Tests | 30s | 10s | 3600s | Per-connection health checks |
| API Endpoint Checks | 60s | 30s | 3600s | Per-endpoint monitoring |
| Certificate Expiry Check | 3600s | 600s | 86400s | Daily default |
| Log Collection | 60s | 10s | 600s | Agent log push interval |
| Configuration Sync | 300s | 60s | 3600s | Agent config sync interval |

### Alerting Behavior

| Field | Type | Default | Description |
|---|---|---|---|
| Global Silence Window (min) | Number | 10 | Minimum time between repeat alerts for the same condition |
| Alert Auto-Resolve (min) | Number | 30 | Auto-resolve alerts if condition clears for this duration |
| Max Alerts Per Hour | Number | 100 | Rate limit for alerts; additional alerts batched |
| Require Acknowledgment | Toggle | On | Alerts must be manually acknowledged |
| Escalation Time (min) | Number | 15 | Escalate unacknowledged critical alerts after this time |
| Escalation Channel | Dropdown | Email | Channel for escalated alerts |

### Maintenance Windows

Table of scheduled maintenance windows:

| Name | Start | End | Servers | Recurring | Actions |
|---|---|---|---|---|---|
| Weekly Patch Tue | Tue 02:00 | Tue 04:00 | All Production | Weekly | Edit, Delete |
| DB Migration | 2026-07-20 01:00 | 2026-07-20 03:00 | db-prod-01 | One-time | Edit, Delete |

**Add Maintenance Window** Modal:
- Name, Description
- Start/End date-time
- Target: All servers, Specific servers, By tag, By environment
- Recurrence: One-time, Daily, Weekly, Monthly
- Suppress alerts during window (default: On)

---

## 5. Integration Settings

### HashiCorp Vault

| Field | Type | Description |
|---|---|---|
| Enable Vault | Toggle | Master enable |
| Vault URL | Text | e.g., `https://vault.example.com:8200` |
| Auth Method | Dropdown | Token, AppRole, Kubernetes, AWS IAM, LDAP |
| Token | Password | If Token auth (or Vault reference to bootstrap token) |
| Role ID | Text | If AppRole auth |
| Secret ID | Password | If AppRole auth |
| KV Engine Path | Text | Default: `secret/` |
| KV Version | Radio | v1 or v2 |
| Namespace | Text | Vault Enterprise namespace (optional) |
| Connection Timeout (s) | Number | Default: 10 |
| Max Retries | Number | Default: 3 |
| CA Certificate | File Upload | If Vault uses custom CA |

**Test Connection** button: Attempts to authenticate and list secrets.

**Status Indicator**: Green dot if connected, red if error, with last sync timestamp.

### Prometheus

| Field | Type | Description |
|---|---|---|
| Enable Prometheus | Toggle | Master enable |
| Prometheus URL | Text | e.g., `http://prometheus:9090` |
| Auth Type | Dropdown | None, Basic, Bearer Token |
| Username | Text | If Basic auth |
| Password | Password | If Basic auth |
| Bearer Token | Password | If Token auth |
| Scrape Interval | Number | Default: 30s |
| Query Timeout (s) | Number | Default: 30 |
| Custom Headers | Key-Value List | Optional |

**Test Connection**: Runs a sample PromQL query to verify connectivity.

**Dashboards**: List of imported Grafana dashboard URLs for deep-linking.

### Grafana

| Field | Type | Description |
|---|---|---|
| Enable Grafana | Toggle | Master enable |
| Grafana URL | Text | e.g., `https://grafana.example.com` |
| API Key / Service Account Token | Password | Grafana API key |
| Default Dashboard UID | Text | Dashboard to link to from Narad |
| Embed Mode | Toggle | Allow embedding Grafana panels in Narad |

### External Service Integrations

Table of configured integrations:

| Service | Type | Status | Last Sync | Actions |
|---|---|---|---|---|
| PagerDuty | Incident Management | ● Connected | — | Edit, Test, Disconnect |
| ServiceNow | ITSM | ● Connected | 5m ago | Edit, Sync, Disconnect |
| Jira | Issue Tracking | ● Connected | — | Edit, Test, Disconnect |
| Ansible | Configuration Mgmt | ⚪ Disconnected | — | Connect |

**Add Integration** workflow:
1. Select service type from catalog dropdown
2. Fill provider-specific configuration form
3. Test connection
4. Save

**Common Integration Fields**:
- API URL / Base URL
- Authentication (API Key, OAuth, Username/Password)
- Sync interval
- Event mapping (which Narad events trigger actions in the external service)

### Webhook Configuration

| Field | Type | Description |
|---|---|---|
| Outgoing Webhook URL | Text | Narad sends events to this URL |
| Webhook Secret | Password | HMAC signing secret |
| Events to Send | Multi-select | Alert created, Alert resolved, Server offline, etc. |
| Payload Format | Dropdown | Narad native, Slack-compatible, Custom |
| Custom Headers | Key-Value List | Optional |
| Retry on Failure | Toggle | Retry failed deliveries |
| Max Retries | Number | Default: 3 |

**Test Webhook**: Sends a sample payload to verify delivery.

### API Keys (for external access to Narad)

Table of generated API keys:

| Name | Key Prefix | Created | Expires | Last Used | Actions |
|---|---|---|---|---|---|
| CI/CD Pipeline | `nr_abc...` | Jul 10 | Never | 5 min ago | Revoke |
| Monitoring Script | `nr_def...` | Jun 1 | Dec 31 | 2 days ago | Revoke |

**Generate New API Key**:
- Name (required)
- Expiration (optional, default: 1 year)
- Permissions: Scoped to specific API endpoints or roles
- Show key once after generation (with copy button + warning banner)

---

## 6. Backup Settings

### Backup Configuration

| Field | Type | Description |
|---|---|---|
| Enable Automatic Backups | Toggle | Master enable |
| Backup Schedule | Cron Expression | Default: `0 2 * * *` (daily at 2 AM) |
| Backup Retention (days) | Number | Default: 30 |
| Max Backups | Number | Default: 30 |
| Backup Location | Dropdown | Local Disk, S3, SFTP, NFS, Azure Blob, GCS |

### Backup Contents

Multi-select what to include:

| Component | Default | Description |
|---|---|---|
| Database (full dump) | ✓ On | All relational data |
| Configuration | ✓ On | Settings, thresholds, integrations |
| Documentation | ✓ On | All markdown pages and versions |
| API Specifications | ✓ On | Imported OpenAPI specs |
| User Data | ✓ On | Users, roles, permissions |
| Audit Logs | Off | Can be large |
| Metrics Data | Off | Time-series data; can be very large |

### Storage Backend Configuration

#### Local Disk

| Field | Type | Default |
|---|---|---|
| Backup Directory | Text | `/var/backups/narad` |
| Compress | Toggle | On (gzip) |

#### Amazon S3

| Field | Type | Description |
|---|---|---|
| S3 Bucket | Text | Bucket name |
| S3 Region | Text | e.g., `us-east-1` |
| S3 Path Prefix | Text | Optional subfolder |
| Access Key ID | Text | AWS access key |
| Secret Access Key | Password | AWS secret key |
| Encryption | Toggle | Server-side encryption (SSE-S3) |
| Storage Class | Dropdown | Standard, Intelligent-Tiering, Glacier for old backups |

#### SFTP

| Field | Type |
|---|---|
| SFTP Host | Text |
| SFTP Port | Number (default 22) |
| Username | Text |
| Auth Method | Password or SSH Key |
| Remote Path | Text |
| Fingerprint | Text (for host key verification) |

### Manual Backup

- "Backup Now" button triggers immediate backup
- Progress bar during backup
- Notification on completion (success or failure)

### Backup History

Table of recent backups:

| Timestamp | Size | Type | Status | Actions |
|---|---|---|---|---|
| 2026-07-17 02:00 | 248 MB | Scheduled | ✓ Success | Download, Restore, Delete |
| 2026-07-16 02:00 | 245 MB | Scheduled | ✓ Success | Download, Restore, Delete |
| 2026-07-15 14:30 | 243 MB | Manual | ✓ Success | Download, Restore, Delete |
| 2026-07-14 02:00 | — | Scheduled | ✗ Failed | View Error, Retry, Delete |

### Restore

1. Click "Restore" on a backup row
2. Confirmation dialog with details (timestamp, size, components included)
3. Warning: "Restoring will overwrite current data. This cannot be undone."
4. Option to restore all or select specific components
5. Progress bar during restore
6. On completion: Success toast + may require restart of services

---

## 7. License Management

### License Information Display

```
+------------------------------------------------------------------+
|  License Information                                               |
|                                                                   |
|  Licensed To:     Acme Corporation                                |
|  License Type:    Enterprise                                      |
|  License Key:     NR-ENT-XXXX-XXXX-XXXX-XXXX                      |
|  Issued:          Jan 15, 2026                                    |
|  Expires:         Jan 15, 2027 (181 days remaining)               |
|  Status:          ● Active                                        |
|                                                                   |
|  Usage:                                                            |
|  Managed Servers:   128 / 250 (51%)                               |
|  Managed Connections: 342 / 500 (68%)                              |
|  Users:             45 / 100 (45%)                                |
|  API Docs:          12 / 25 (48%)                                 |
|                                                                   |
|  Features:                                                        |
|  [✓] SSO / SAML              [ ] Advanced RBAC                   |
|  [✓] High Availability       [ ] Multi-Tenancy                   |
|  [✓] Vault Integration       [ ] Custom Branding                 |
|  [✓] Webhooks                [ ] Priority Support                |
|                                                                   |
|  [Upload New License]  [Refresh License]                          |
+------------------------------------------------------------------+
```

### Upload New License

- Upload license file (`.lic` or JSON format) or paste license key
- Validates signature and expiration
- Shows preview of new license terms before applying
- Warns if downgrading (features will be lost)

### License Expiry

- Banner shown 30 days before expiry: "Your license expires in X days. [Renew Now]"
- 7 days: Banner turns yellow/warning
- Expired: Red banner; limited functionality (read-only mode for some features)

---

## 8. Audit Log Viewer

### Layout

```
+------------------------------------------------------------------+
|  Audit Log                                                 [Export]|
+------------------------------------------------------------------+
|  Filters: [Time Range ▼] [User ▼] [Action ▼] [Resource ▼]       |
|  Search: [________________________]                                |
+------------------------------------------------------------------+
|  Timestamp (UTC)     | User    | Action          | Resource | IP   |
|----------------------|---------|-----------------|----------|------|
| 2026-07-17 10:30:45 | john.doe| server.create   | web-01   | 10.. |
| 2026-07-17 10:28:12 | admin   | settings.update | General  | 10.. |
| 2026-07-17 10:15:00 | system  | backup.complete | —        | —    |
| 2026-07-17 10:14:55 | system  | backup.started  | —        | —    |
| 2026-07-17 10:00:01 | jane.s  | user.invite     | mike@... | 192..|
+------------------------------------------------------------------+
|  Showing 1-20 of 2,847                   [Prev] 1 2 3 ... [Next] |
+------------------------------------------------------------------+
```

### Log Detail (Expand Row / Modal)

```
+------------------------------------------------------------------+
|  Audit Log Detail                                          [✕]   |
|                                                                   |
|  Timestamp:  2026-07-17 10:30:45.123 UTC                         |
|  User:       john.doe (John Doe)                                  |
|  User ID:    usr_a1b2c3d4                                       |
|  Action:     server.create                                        |
|  Resource:   Server / web-prod-01 (srv_x1y2z3)                    |
|  IP Address: 10.0.5.42                                            |
|  User Agent: Mozilla/5.0 ... Chrome/126.0                         |
|  Session ID: sess_9e8f7g6h                                       |
|  Status:     Success                                              |
|                                                                   |
|  Changes:                                                         |
|  + hostname: "web-prod-01" (added)                                |
|  + primary_ipv4: "10.0.1.51" (added)                              |
|  + environment: "production" (added)                              |
|  + cpu_cores: 8 (added)                                           |
|                                                                   |
|  Raw Event (JSON):                                                |
|  { "action": "server.create", "resource": "srv_x1y2z3", ... }    |
|                                                                   |
|  [Copy Raw]  [View Related Events]                                |
+------------------------------------------------------------------+
```

### Tracked Actions

| Category | Actions |
|---|---|
| Server | create, update, delete, bulk_import, status_change |
| Connection | create, update, delete, test, enable, disable |
| User | create, update, delete, invite, password_change, role_change |
| Settings | update (per section) |
| Auth | login, logout, login_failed, session_expired, mfa_enrolled, mfa_removed |
| API | spec_import, spec_delete, endpoint_test |
| Documentation | page_create, page_update, page_delete, version_restore |
| Backup | started, completed, failed, restore_started, restore_completed |
| License | uploaded, expired |
| Integration | connected, disconnected, test |

### Export Options

- **CSV**: All visible columns
- **JSON**: Raw event format
- **PDF**: Formatted report with cover
- **Time Range**: Export current filtered view or all data
- **SIEM Forwarding**: Configure syslog/CEF forwarding for external SIEM (e.g., Splunk, ELK)

### Retention

- Default: 365 days
- Configurable in Monitoring Settings > Data Retention
- Purge job runs daily; audit log available until purge

---

## Form Patterns

### All Settings Forms

- **Sections**: Each setting group divided into collapsible card sections
- **Validation**: Inline on blur; all errors summarized at save
- **Save**: Section-level save buttons + global "Save All Changes" floating bar
- **Unsaved Changes**: Warning dialog if user navigates away with unsaved changes
- **Reset**: Per-field reset (undo icon) and per-section "Reset to Defaults"

### Sensitive Fields

- All password/secret fields masked by default with show/hide toggle
- Vault reference button next to fields that support it: "Use Vault" toggle
- Secrets never returned by API; show placeholder `••••••••` if value exists
- Explicit "Change" action to edit existing secrets

---

## Permissions

| Section | super_admin | admin | operator | viewer |
|---|---|---|---|---|
| General Settings | ✓ | ✓ | ✗ | ✗ |
| Security Settings | ✓ | ✗ | ✗ | ✗ |
| Notification Settings | ✓ | ✓ | ✗ | ✗ |
| Monitoring Settings | ✓ | ✓ | ✗ | ✗ |
| Integration Settings | ✓ | ✓ | ✗ | ✗ |
| Backup Settings | ✓ | ✓ | ✗ | ✗ |
| License Management | ✓ | ✗ | ✗ | ✗ |
| Audit Log Viewer | ✓ | ✓ | ✓ (read) | ✗ |

---

## Error & Empty States

| Scenario | Visual |
|---|---|
| Settings load error | Error banner with "Retry" button |
| Save failed | Toast with error message; changes preserved in form |
| Test connection failed | Inline error below test button with details |
| License expired | Persistent red banner; settings become read-only where restricted |
| Backup in progress | Progress indicator; buttons disabled |
| No audit log entries | "No audit events match your filters" |

---

## Accessibility

- All form fields have proper `<label>` associations
- Error messages linked via `aria-describedby`
- Tab order follows logical form flow
- Sensitive fields have accessible show/hide toggle
- Confirmation dialogs trap focus
- Save confirmation communicated via `aria-live` region
