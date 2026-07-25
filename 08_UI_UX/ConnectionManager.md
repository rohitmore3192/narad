# Connection Manager UI Specification

## Overview

The Connection Manager provides a comprehensive interface for defining, monitoring, and maintaining all network connections between servers and services managed by Narad. It visualizes the topology of interdependencies and enables real-time connection health monitoring.

---

## Layout

```
+------------------------------------------------------------------+
|  [Breadcrumb: Dashboard > Connection Manager]    [+ New Connection]|
+------------------------------------------------------------------+
|  [Template ▼] [Bulk Actions ▼]  Search: [_]  Filters: [Status ▼]  |
+------------------------------------------------------------------+
|  +--------------------------------------------------------------+ |
|  |                                                               | |
|  |  Connection Table (80% height)                                | |
|  |                                                               | |
|  +--------------------------------------------------------------+ |
|  +--------------------------------------------------------------+ |
|  |  Topology Mini-Map (20% height, collapsible)                  | |
|  +--------------------------------------------------------------+ |
|                                                                   |
|  Showing 1-50 of 256                        [Prev] 1 2 3 [Next]   |
+------------------------------------------------------------------+
```

---

## Connection List

### Table Columns

| Column | Width | Sortable | Description |
|---|---|---|---|
| Status | 40px | Yes | Connection health dot (green/yellow/red) |
| Source | 180px | Yes | Source server/application name; link to detail |
| Destination | 180px | Yes | Destination server/application name; link to detail |
| Protocol | 90px | Yes | TCP, UDP, HTTP, HTTPS, WebSocket, gRPC, AMQP, etc. |
| Port | 70px | Yes | Destination port number |
| Latency | 90px | Yes | Current round-trip time (ms) with trend arrow |
| Throughput | 100px | Yes | Current throughput (Mbps/Kbps) |
| Status Text | 100px | Yes | Connected, Degraded, Failed, Idle |
| Last Active | 140px | Yes | Relative time |
| Type | 80px | Yes | Direct, Proxy, Tunnel, VPN, Load Balanced |
| Actions | 80px | No | Test, Edit, Disable, Delete |

### Row Visual States

| State | Visual |
|---|---|
| Connected (Healthy) | Default styling; green status dot |
| Degraded | Yellow status dot; row has subtle yellow tint |
| Failed / Down | Red status dot; row has subtle red tint; strikethrough text |
| Disabled | Gray status dot; full row grayed out (opacity 0.5) |
| New (last 24h) | "New" badge on source column |
| Selected | Blue left border (4px), highlighted background |

### Sort & Multi-Sort

Same pattern as Server Explorer:
- Click header to sort ascending
- Second click: descending
- Shift+Click for multi-column sort
- Sort indicator arrow in header

### Bulk Operations

Checkbox column (first column, 32px) enables multi-select via Ctrl+Click / Shift+Click.

**Bulk Actions Dropdown** (visible when 2+ selected):

| Action | Description |
|---|---|
| Enable | Re-enable selected disabled connections |
| Disable | Disable selected connections (stops monitoring, doesn't delete) |
| Delete | Permanent delete with confirmation dialog listing affected connections |
| Export | Download selected as CSV/JSON |
| Run Test All | Trigger connection test for all selected; results shown in toast |

---

## Connection Creation Wizard

### Overview

A 6-step wizard with a progress stepper at the top. Each step validates before allowing "Next". All data persisted to session storage so navigation away doesn't lose progress.

```
Step 1: Source      Step 2: Destination    Step 3: Protocol
       ↓                   ↓                      ↓
Step 4: Auth        Step 5: Monitoring     Step 6: Review & Create
```

### Step 1: Source Selection

**Purpose**: Define the originating endpoint of the connection.

**Fields**:

| Field | Type | Description |
|---|---|---|
| Source Type | Radio Group | Server, Application, Service, External Endpoint |
| Source Server | Searchable Dropdown | Select from managed servers (if type=Server) |
| Source Application | Searchable Dropdown | Select from catalog (if type=Application) |
| Source Interface | Dropdown | Network interface (eth0, eth1, etc.), auto-populated |
| Source IP Binding | Text | Optional; specific source IP the connection binds to |
| Source Port Range | Text | Optional; ephemeral port range if applicable |

**Validation**:
- Source type must be selected
- If Server, a server must be selected
- If Application, an application must be selected
- IP binding must be valid IP if provided

**UI**: Left panel showing selected source details card (name, IP, OS, status). Right panel with form fields.

---

### Step 2: Destination Selection

**Purpose**: Define the target endpoint.

**Fields**:

| Field | Type | Description |
|---|---|---|
| Destination Type | Radio Group | Server, Application, Service, External URL/IP |
| Destination Server | Searchable Dropdown | From managed servers |
| Destination Application | Searchable Dropdown | From catalog |
| External Address | Text | Manual IP or hostname (if type=External) |
| Destination Port | Number | Required, 1-65535 |

**Validation**:
- Destination type and corresponding value must be provided
- Port must be in valid range
- Cannot be same as source (if both are servers)
- External address must be valid IP or FQDN

**UI**: Same pattern as Step 1.

---

### Step 3: Protocol & Configuration

**Purpose**: Define the communication protocol and its parameters.

**Fields**:

| Field | Type | Description |
|---|---|---|
| Protocol | Dropdown | TCP, UDP, HTTP, HTTPS, WebSocket, gRPC, AMQP, MQTT, SMTP, DNS, Custom |
| Expected Latency (ms) | Number Range | 0-10000; sets baseline for alerting |
| Expected Throughput | Number + Unit | Value + Unit dropdown (bps, Kbps, Mbps, Gbps) |
| Connection Mode | Radio | Persistent, On-Demand, Scheduled |
| Timeout (ms) | Number | Connection timeout, default 5000 |
| Retry Count | Number | Auto-retry attempts before marking failed, default 3 |
| Retry Interval (s) | Number | Delay between retries, default 10 |
| Encryption | Toggle | Is the connection encrypted? (TLS/SSL) |
| Certificate Required | Toggle | Require valid certificate validation |
| Keep-Alive | Toggle | Enable TCP keep-alive probes |

**Protocol-Specific Fields** (shown conditionally):

| Protocol | Extra Fields |
|---|---|
| HTTP/HTTPS | Method (GET/HEAD/etc.), Endpoint path, Expected status code, Headers (KV list) |
| WebSocket | Ping interval, Expected pong response time |
| gRPC | Service name, Method name, Proto file upload |
| AMQP/MQTT | Queue/Topic name, Exchange name, QoS level |

**Validation**: Protocol required; conditional fields validated as needed.

---

### Step 4: Authentication

**Purpose**: Define how Narad authenticates to test/monitor this connection.

**Fields**:

| Field | Type | Description |
|---|---|---|
| Auth Required | Toggle | Is authentication needed to test? |
| Auth Type | Dropdown | None, Basic, Bearer Token, API Key, Client Certificate, OAuth2, Vault Reference |
| Username | Text | If Basic auth |
| Password/Secret | Password | Masked; stored encrypted or Vault reference |
| Token | Textarea | If Bearer/API Key |
| Client Cert | File Upload | PEM file upload |
| Client Key | File Upload | PEM file upload |
| CA Cert | File Upload | PEM file upload |
| Vault Path | Text | HashiCorp Vault secret path (preferred) |
| OAuth2 Config | Complex | Client ID, Secret, Token URL, Scopes |

**Security Notes**:
- All secrets stored encrypted at rest (AES-256-GCM)
- Vault integration preferred; direct input shows warning banner unless admin override
- Credentials never returned in plaintext from API; masked in UI after save
- Audit log entry created when credentials are viewed or updated

---

### Step 5: Monitoring Configuration

**Purpose**: Define how this connection is monitored.

**Fields**:

| Field | Type | Default | Description |
|---|---|---|---|
| Enable Monitoring | Toggle | On | Master on/off for this connection |
| Check Interval (s) | Number | 30 | How often to test (min 10, max 3600) |
| Health Check Type | Dropdown | TCP Connect | TCP Connect, HTTP Request, ICMP Ping, Custom Script, gRPC Health Check |
| Success Threshold | Number | 1 | Consecutive successes to mark healthy |
| Failure Threshold | Number | 3 | Consecutive failures to mark down |
| Alert on Degraded | Toggle | On | Generate alert when degraded |
| Alert on Down | Toggle | On | Generate alert when down |
| Alert Severity | Dropdown | Warning | Warning, Critical |
| Notification Channel | Multi-select | Default | Email, Slack, Teams, WhatsApp (from settings) |
| Silence Window (s) | Number | 300 | Don't re-alert within this window |
| SLA Target (%) | Number | 99.9 | For SLA reporting |
| Log All Checks | Toggle | Off | Store all check results (vs only failures) |

---

### Step 6: Review & Create

**Purpose**: Summary and confirmation before creation.

**Layout**:

```
+--------------------------------------------------------------+
|  Review Your Connection                                        |
|                                                                |
|  +-------------------------+  +-----------------------------+ |
|  | Source                  |  | Destination                 | |
|  | Server: web-prod-01     |  | Server: db-prod-01          | |
|  | IP: 10.0.1.50           |  | IP: 10.0.2.10               | |
|  | Interface: eth0         |  | Port: 5432                  | |
|  +-------------------------+  +-----------------------------+ |
|                                                                |
|  Protocol: TCP  |  Auth: Basic (vault:secret/db-creds)         |
|  Monitoring: On |  Interval: 30s |  Health: TCP Connect       |
|  Alert: Warning |  SLA: 99.9%                                  |
|                                                                |
|  [ ] Save as Template for future use                           |
|                                                                |
|  Template Name: [__________________] (if checked above)        |
|                                                                |
|  [← Back to Monitoring]                    [✓ Create Connection] |
+--------------------------------------------------------------+
```

**Actions**:
- Back button returns to Step 5 with data preserved
- "Create Connection" sends `POST /api/connections`
- On success: Redirect to new connection detail page with toast
- On error: Show error inline, allow retry

---

## Connection Detail View

### Header

```
+------------------------------------------------------------------+
|  [← Back]  web-prod-01 → db-prod-01 :5432                        |
|  Status: ● Connected  |  Latency: 2.3ms  |  Throughput: 1.2 Mbps |
|  Active: 3d 12h 45m    |  Type: Direct     |  Encrypted: Yes     |
|  [Test Now]  [Edit]  [Disable]  [Delete]  [⋮ More]               |
+------------------------------------------------------------------+
```

### Tab: Overview

Real-time metrics for this specific connection:

**Metrics Cards** (4 across):
1. **Current Latency**: Large number + sparkline (last 1h)
2. **Throughput**: Current + mini chart
3. **Success Rate**: Percentage (last 24h) + donut
4. **Last Checked**: Relative time + result badge

**Connection Timeline Chart**:
- Dual Y-axis chart: Latency (ms) on left, Throughput on right
- X-axis: Time (15m, 1h, 6h, 24h, 7d)
- Overlay: SLA threshold line (dashed green)
- Failure markers as red dots on timeline

**Recent Check Results** (mini table, last 20):
| Timestamp | Result | Latency | Error Message |
|---|---|---|---|

---

### Tab: Configuration

Displays all settings from the wizard in read-only card layout.
"Edit" button opens wizard in edit mode, pre-populated with current values.

---

### Tab: Alerts

Filtered alerts table for this specific connection. Same columns as Dashboard alerts but pre-filtered to this connection.

---

### Tab: History

Time-series data explorer:
- Date range picker
- Aggregate resolution selector (raw, 1m, 5m, 1h, 1d)
- Export CSV option
- Scrollable data table

---

## Connection Topology Mini-Map

### Visual

- **Rendering**: Force-directed graph using D3.js or vis-network
- **Nodes**: Servers/applications as circles, labeled with name
- **Edges**: Connections as lines with arrows, colored by status
- **Node Size**: Proportional to number of connections (degree)
- **Edge Width**: Proportional to throughput

### Colors

| Element | Color |
|---|---|
| Node (Online) | `#43A047` |
| Node (Degraded) | `#F9A825` |
| Node (Offline) | `#E53935` |
| Edge (Healthy) | `#43A047` |
| Edge (Degraded) | `#F9A825` |
| Edge (Failed) | `#E53935` |
| Edge (Disabled) | `#9E9E9E` (dashed) |

### Interactions

- **Hover Node**: Tooltip with server name, status, key metrics
- **Hover Edge**: Tooltip with source→dest, protocol, latency, status
- **Click Node**: Navigate to server detail
- **Click Edge**: Navigate to connection detail
- **Drag Node**: Reposition (layout unlocked)
- **Zoom/Pan**: Mouse wheel / trackpad
- **Fit to Screen**: Button to auto-zoom to show all nodes
- **Filter**: Dropdown to show/hide by status, environment, protocol

### Views

| View | Description |
|---|---|
| Full Topology | All servers and all connections |
| Single Server | Connections for one server (from Server Explorer) |
| Application View | Connections filtered by application |
| Environment View | Servers in one environment and their cross-env connections |

---

## Test Connection Button

### Behavior

1. Click "Test Now" button on connection row or detail view
2. Button shows spinner animation and "Testing..." label
3. API call: `POST /api/connections/{id}/test`
4. Connection source agent runs the health check

### Result Display

**Success**:
```
✓ Connection Successful
  TCP handshake: 1.2ms
  Authentication: OK
  Response: HTTP 200 (if HTTP check)
  Total time: 2.3ms
  Checked at: 2026-07-17 10:30:00 UTC
```

**Failure**:
```
✗ Connection Failed
  Error: Connection refused
  Error Code: ECONNREFUSED
  Attempted at: 10.0.2.10:5432
  Retries: 3/3
  Suggestion: Verify destination server is running and port is open
  [View Raw Output] [Run Diagnostic Script]
```

**Timeout**:
```
⚠ Connection Timed Out
  Timeout: 5000ms
  Partial response received: No
  Suggestion: Check firewall rules and network connectivity
  [Increase Timeout & Retry]
```

---

## Connection Templates

### Purpose

Templates allow rapid creation of connections with pre-configured settings for common patterns.

### Built-in Templates

| Template | Protocol | Config |
|---|---|---|
| PostgreSQL Database | TCP 5432 | Auth: password, Check: TCP connect, Timeout: 5s |
| MySQL Database | TCP 3306 | Auth: password, Check: TCP connect, Timeout: 5s |
| HTTP API Endpoint | HTTPS 443 | Check: HTTP GET /health, Expected: 200, Timeout: 10s |
| Redis Cache | TCP 6379 | Check: TCP connect, Timeout: 3s |
| MongoDB | TCP 27017 | Check: TCP connect, Timeout: 5s |
| RabbitMQ | AMQP 5672 | Check: AMQP connect, Timeout: 5s |
| Elasticsearch | HTTPS 9200 | Check: HTTP GET /_cluster/health, Expected: 200 |
| Kubernetes API | HTTPS 6443 | Check: TCP connect, Timeout: 5s |
| SMTP Relay | TCP 25/587 | Check: TCP connect, Timeout: 10s |
| SSH Connection | TCP 22 | Check: TCP connect, Timeout: 5s |

### Custom Templates

- **Save as Template**: Checkbox in wizard Step 6 saves configuration as custom template
- **Template List**: Available from "Template" dropdown in connection list header
- **Template Management**: View, edit, delete custom templates from Settings > Templates
- **Template Variables**: Certain fields (source, destination, port) left blank and filled during use

### Using Templates

1. Click "New Connection" → "From Template" dropdown
2. Select template
3. Wizard opens at Step 1 with template values pre-filled
4. User fills in source, destination, and any blank fields
5. Review step shows template name + source

---

## Search and Filter

### Search

Same pattern as Server Explorer:
- Full-text search across source name, destination name, source IP, dest IP, protocol
- Advanced syntax: `status:failed`, `proto:tcp`, `port:>1000`, `latency:>100`

### Filters

| Filter | Type | Options |
|---|---|---|
| Status | Multi-checkbox | Connected, Degraded, Failed, Disabled, Idle |
| Protocol | Multi-checkbox | Dynamic from data |
| Connection Type | Multi-checkbox | Direct, Proxy, Tunnel, VPN, Load Balanced |
| Environment (Source) | Multi-checkbox | Dynamic from data |
| Environment (Dest) | Multi-checkbox | Dynamic from data |
| Encrypted | Toggle | Yes/No |
| Has Alerts | Toggle | Yes/No |

### Saved Views

Same as Server Explorer: save current filter state, share via URL.

---

## Data Refresh Strategy

### List View

- Initial load: Paginated API (`GET /api/connections`)
- Real-time updates: WebSocket channel `connections`
- Status changes pushed immediately; metric updates every 10-30s depending on check interval
- Polling fallback: 15s interval

### Detail View

- WebSocket subscription to `connection:{id}` for real-time metrics
- History tab: On-demand fetch with date range

### Topology Map

- Initial load: `GET /api/connections/topology` (returns nodes + edges)
- Real-time: WebSocket updates for status changes
- Re-layout throttled to 2fps during updates to avoid jitter

---

## Error & Empty States

| Scenario | Visual |
|---|---|
| No connections | Illustration + "No connections yet" + "Create your first connection" CTA |
| No connections after filter | "No connections match" with clear filter suggestion |
| Topology map empty | "No connections to visualize" |
| Test connection fails | See Test Connection button result display above |
| Connection deleted while viewing | Redirect to list with toast "This connection has been deleted" |

---

## Permissions

| Action | super_admin | admin | operator | viewer |
|---|---|---|---|---|
| View connections | ✓ | ✓ | ✓ | ✓ |
| View detail | ✓ | ✓ | ✓ | ✓ |
| Create connection | ✓ | ✓ | ✓ | ✗ |
| Edit connection | ✓ | ✓ | ✗ | ✗ |
| Delete connection | ✓ | ✓ | ✗ | ✗ |
| Test connection | ✓ | ✓ | ✓ | ✗ |
| Bulk operations | ✓ | ✓ | ✗ | ✗ |
| Manage templates | ✓ | ✓ | ✗ | ✗ |
| View secrets | ✓ | ✗ | ✗ | ✗ |

---

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `/` | Focus search |
| `n` | New connection |
| `e` | Edit selected |
| `t` | Test selected connection |
| `Delete` | Delete selected (with confirmation) |
| `↑` / `↓` | Navigate rows |
| `Enter` | Open detail |
| `Escape` | Clear selection |

---

## Accessibility

- Wizard steps have `aria-current="step"` on active step
- Table has `role="grid"` with proper row/col indices
- Status dots have `aria-label` descriptions
- Topology map provides alt text summary and a data table equivalent
- All form fields have proper labels and error associations (`aria-describedby`)
- Focus management in wizard: focus moves to first field of each new step
