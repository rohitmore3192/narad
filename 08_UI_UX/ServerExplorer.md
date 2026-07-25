# Server Explorer UI Specification

## Overview

The Server Explorer is the central interface for discovering, viewing, and managing all servers registered in Narad. It provides a master-detail layout with a filterable server list and a rich detail panel supporting multiple information tabs.

---

## Layout

### Master-Detail Pattern

```
+------------------------------------------------------------------+
|  [Breadcrumb: Dashboard > Server Explorer]           [Add Server] |
+------------------------------------------------------------------+
|  Search: [________________] | Filters: [Env ▼] [Tag ▼] [Status ▼]|
+------------------------------------------------------------------+
|  +--------------------------+  +--------------------------------+ |
|  |                          |  |  Server Detail View            | |
|  |  Server List             |  |  +----------------------------+ | |
|  |  (scrollable)            |  |  | [Overview] [Hardware] ...   | | |
|  |                          |  |  +----------------------------+ | |
|  |  [X] Server A            |  |  |                             | | |
|  |  [✓] Server B  <selected>|  |  |  Tab Content                | | |
|  |  [✓] Server C            |  |  |                             | | |
|  |  [X] Server D            |  |  |                             | | |
|  |  ...                     |  |  |                             | | |
|  |                          |  |  +----------------------------+ | |
|  +--------------------------+  +--------------------------------+ |
|                                                                   |
|  Showing 4 of 128 servers                  [Prev] 1 2 3 [Next]    |
+------------------------------------------------------------------+
```

### Responsive Behavior

| Breakpoint | Layout |
|---|---|
| >= 960px | Side-by-side master-detail (40% / 60% split) |
| < 960px | Full-width list; clicking a row opens detail as overlay/drawer from right |
| < 600px | Single column; detail as full-screen page with back button |

---

## Server List View

### Table Columns

| Column | Width | Sortable | Description |
|---|---|---|---|
| Status | 40px | Yes | Status indicator dot (green/yellow/red/gray) |
| Name | 200px | Yes | Server hostname; clickable to open detail |
| IP Address | 150px | Yes | Primary IPv4 address |
| Operating System | 120px | Yes | OS name + version (icon prefix) |
| CPU Usage | 80px | Yes | Current CPU % with mini bar |
| RAM Usage | 80px | Yes | Current RAM % with mini bar |
| Disk Usage | 80px | Yes | Current root disk % with mini bar |
| Environment | 100px | Yes | Tag badge (Production, Staging, etc.) |
| Tags | auto | No | Tag chips, max 3 + overflow count |
| Last Seen | 140px | Yes | Relative time with absolute timestamp on hover |
| Actions | 80px | No | Context menu (Edit, Delete, SSH, Docs) |

### Row States

| State | Visual |
|---|---|
| Normal | White/dark background, default border |
| Selected | Highlighted background + 3px left accent border |
| Hover | Slight background shade change; cursor pointer |
| Offline | Dimmed text (opacity 0.5), red status dot |
| New (last 24h) | "New" badge next to name |
| Alerting | Subtle red pulse animation on row; red left border |

### Sort Behavior

- Single-click column header: Sort ascending
- Second click: Sort descending
- Third click: Remove sort
- Multi-sort: Hold Shift and click additional columns
- Current sort indicated by arrow icon in header

### Selection

- **Single click**: Select row (opens detail)
- **Ctrl+Click**: Multi-select (for bulk operations)
- **Shift+Click**: Range select
- **Select All checkbox** in header (when in multi-select mode)

### Bulk Actions (visible when >1 selected)

- **Bulk Edit Tags**: Opens tag editor modal
- **Bulk Delete**: Confirmation dialog with list of selected servers
- **Bulk Export**: Download selected as CSV
- **Bulk Assign Environment**: Move to env dropdown

---

## Server Detail View

### Header Area

```
+------------------------------------------------------------------+
|  [Back to List]  Server Name (hostname)                           |
|  Status: ● Online  |  Environment: [Production]  |  Uptime: 45d   |
|  Tags: [web] [api] [primary] [+ Add Tag]                          |
|  [Edit] [Delete] [SSH Connect ▼] [Documentation] [⋮ More]        |
+------------------------------------------------------------------+
```

SSH Connect dropdown options:
- Copy SSH command
- Open in web terminal (if configured)
- Download SSH config snippet

### Tab: Overview

Displays a summary dashboard for this specific server:

```
+---------------------------+---------------------------+
| System Info               | Resource Gauges           |
| OS: Ubuntu 22.04 LTS      |  CPU: [████░░░░] 65%     |
| Kernel: 5.15.0-91-generic |  RAM: [██████░░] 78%     |
| CPU: 8 cores @ 3.2 GHz    |  Disk: [███░░░░░] 42%    |
| RAM: 32 GB                |                           |
| Disk: 500 GB SSD          +---------------------------+
+---------------------------+ Latest Alerts (last 5)    |
| Network                   | ● Critical: CPU > 90%    |
| Primary IP: 10.0.1.50     |   2 hours ago            |
| Public IP: 203.0.113.10   | ● Warning: Disk > 80%    |
| MAC: aa:bb:cc:dd:ee:ff    |   1 day ago              |
+---------------------------+---------------------------+
```

**Sections**:
- System Information card (OS, kernel, CPU model, RAM, disk model, virtualization)
- Resource Gauges (real-time CPU, RAM, Disk with sparklines)
- Network Information (IPs, MAC, interface list)
- Recent Alerts (mini table, last 5 alerts for this server)
- Quick Actions (SSH, Restart Service, View Logs)

**Update**: Real-time via WebSocket; gauge data updates every 15s.

---

### Tab: Hardware

Detailed hardware inventory from the BRS (Basic Resource Sheet):

**Sections**:

1. **CPU Detail**
   - Model name, architecture, cores, threads, sockets, clock speed, L1/L2/L3 cache
   - Virtualization support (VT-x/AMD-V)
   - Flags

2. **Memory Detail**
   - Total RAM, type (DDR4/DDR5), speed, slots used/available
   - Per-DIMM detail table (Slot, Size, Type, Speed, Manufacturer, Serial)

3. **Storage Detail**
   - Table of all block devices (Name, Model, Size, Type (SSD/HDD/NVMe), Mount Point, Filesystem, Serial)
   - SMART status indicator per disk
   - Storage usage donut chart (used vs free)

4. **Network Adapters**
   - Table (Name, MAC, Speed, Duplex, MTU, Link Status, Driver)
   - IP addresses assigned to each interface

5. **PCI Devices**
   - Collapsible table of all PCI devices (Slot, Class, Vendor, Device, Driver)

6. **BIOS / Firmware**
   - BIOS version, vendor, release date
   - Serial number, asset tag

**Data Source**: `GET /api/servers/{id}/hardware`

---

### Tab: Software

Installed and running software inventory:

**Sections**:

1. **Operating System**
   - Distribution, version, kernel, architecture
   - Installation date, last boot time
   - Package manager type (apt, yum, etc.)

2. **Installed Packages**
   - Searchable, paginated table
   - Columns: Name, Version, Architecture, Repository, Install Date
   - Filter by: All, Security updates available, Recently installed

3. **Running Services**
   - Table of systemd (or equivalent) services
   - Columns: Service Name, Status (Active/Inactive/Failed), Enabled, Uptime
   - Action column: Start, Stop, Restart (with confirmation)
   - Real-time status via WebSocket

4. **Listening Ports**
   - Table: Port, Protocol (TCP/UDP), Process Name, PID, Bound Address
   - Highlight ports not in expected baseline

5. **Installed Runtimes**
   - Detected runtimes: Node.js, Python, Java, Ruby, Go, .NET, etc.
   - Version per runtime

6. **Scheduled Tasks**
   - Cron jobs listing (schedule, command, user)
   - Status (enabled/disabled)

**Data Source**: `GET /api/servers/{id}/software`

---

### Tab: Connections

Connection graph and list for this server:

**Sections**:

1. **Connection Topology (Mini-Map)**
   - Force-directed graph centered on this server
   - Connected nodes color-coded by status
   - Click a connected node to navigate to that server

2. **Inbound Connections Table**
   - Columns: Source, Protocol, Port, Status, Latency, Throughput, Last Active
   - Filter and sort

3. **Outbound Connections Table**
   - Columns: Destination, Protocol, Port, Status, Latency, Throughput, Last Active

4. **Connection Stats Card**
   - Total connections, active, idle, failed
   - Connection success rate over time (mini chart)

**Data Source**: `GET /api/servers/{id}/connections`

---

### Tab: Logs

Server log viewer:

**Header Controls**:
```
Log Source: [system ▼]  |  Severity: [All ▼]  |  Time: [Last 1h ▼]
Search: [________________]  |  [Download] [Live Tail: ON]
```

**Log Display**:
- Virtualized scrolling log list (handles 100k+ lines)
- Each line: Timestamp | Severity Badge | Source | Message (truncated, expandable)
- Click line to expand full message with metadata
- Color coding: ERROR=red, WARN=yellow, INFO=default, DEBUG=gray

**Live Tail**:
- WebSocket connection streams new log lines in real-time
- Auto-scroll toggle (follow tail or pause)
- Play/Pause button
- Speed control (filter incoming rate)

**Sources Available**:
- System logs (syslog/journald)
- Auth logs
- Application logs (custom paths from BRS)
- Narad agent logs

**Data Source**: `GET /api/servers/{id}/logs?source={}&severity={}&from={}&to={}`

---

### Tab: Documentation

Server-specific documentation:

- Rendered markdown with syntax highlighting
- Sections: Description, Purpose, Setup Guide, Dependencies, Troubleshooting, Contacts
- "Last updated" timestamp
- Edit button for authorized users
- Version history (collapsible sidebar)
- Link to related runbooks and incidents

---

## Add / Edit Server Form

### Form Layout

**Width**: 720px modal or full page (configurable)

**Sections** (collapsible, corresponding to BRS fields):

#### Section 1: Basic Information (Required)

| Field | Type | Validation | Notes |
|---|---|---|---|
| Hostname | Text | Required, 2-255 chars, valid hostname chars | Auto-detected if agent installed |
| Display Name | Text | Optional, max 128 chars | Friendly name for UI |
| Description | Textarea | Optional, max 2000 chars | Markdown supported |
| Environment | Dropdown | Required | Production, Staging, Development, Testing, DR |
| Tags | Multi-select chips | Optional | Predefined or create new |
| Server Role | Multi-select | Required | Web, Database, Cache, Queue, etc. |

#### Section 2: Network (Required)

| Field | Type | Validation |
|---|---|---|
| Primary IPv4 | Text | Required, valid IPv4 |
| Primary IPv6 | Text | Optional, valid IPv6 |
| Public IPv4 | Text | Optional, valid IPv4 |
| SSH Port | Number | Default 22, 1-65535 |
| Subnet | Text | Optional, CIDR notation |
| Gateway | Text | Optional, valid IP |

#### Section 3: Hardware (Optional)

| Field | Type | Validation |
|---|---|---|
| CPU Cores | Number | Min 1 |
| RAM (GB) | Number | Min 0.5, step 0.5 |
| Total Disk (GB) | Number | Min 1 |
| Disk Type | Dropdown | SSD, HDD, NVMe, Hybrid |
| OS | Dropdown | Linux distributions, Windows Server versions |
| OS Version | Text | Free text |
| Architecture | Dropdown | x86_64, arm64, armv7l |

#### Section 4: Credentials & Access (Optional)

| Field | Type | Notes |
|---|---|---|
| SSH Username | Text | Default: root |
| Auth Method | Radio | Password, SSH Key, Vault Reference |
| SSH Key | Textarea or file upload | Only if auth = SSH Key |
| Vault Path | Text | Only if auth = Vault Reference; path in HashiCorp Vault |
| Jump Host | Dropdown | Optional, select from existing servers |

All credential fields support referencing HashiCorp Vault paths instead of direct values.

#### Section 5: Monitoring (Optional)

| Field | Type | Default |
|---|---|---|
| Enable Monitoring | Toggle | On |
| Monitoring Agent | Dropdown | Narad Agent, SNMP, Prometheus Node Exporter, None |
| CPU Threshold (%) | Number | 90 |
| RAM Threshold (%) | Number | 90 |
| Disk Threshold (%) | Number | 85 |
| Ping Check | Toggle | On |
| Check Interval (s) | Number | 60 |
| Custom Metrics | Key-Value pair list | Optional |

#### Section 6: Documentation (Optional)

| Field | Type |
|---|---|
| Purpose | Textarea |
| Setup Instructions | Markdown editor |
| Dependencies | Textarea |
| Backup Schedule | Text |
| On-Call Contact | User selector |

### Form Behavior

- **Auto-save draft** to `localStorage` every 30s while editing
- **Validate on blur** for individual fields; validate all on submit
- **Progress indicator** during submission (API call may take time for agent check)
- **Success**: Toast notification + navigate to new server detail page
- **Error**: Inline error messages near offending fields; form remains open with user data preserved

### Edit Mode

- Form pre-populated with current server data
- "Audit Changes" button shows diff between current and edited values
- All changes logged to audit trail

---

## Bulk Import (CSV)

### Import Flow

1. **Download Template**: Button to download CSV template with column headers matching BRS fields
2. **Upload CSV**: Drag-and-drop area or file picker; accepts `.csv`, max 10MB
3. **Column Mapping**: If CSV headers don't exactly match expected fields, show mapping UI:
   - Left: CSV columns detected
   - Right: Narad field options (dropdown per column)
   - "Ignore" option for columns to skip
4. **Validation**: Preview table showing:
   - Row number, parsed values, validation errors (highlighted rows)
   - Errors: missing required fields, invalid IPs, duplicate hostnames
   - Summary: "X of Y rows valid. Z rows with errors."
5. **Import**: Button enabled only if at least 1 valid row
   - Progress bar during import
   - Partial import supported (valid rows imported, errors skipped with report)
   - Completion summary: "# servers created, # skipped, # failed"

### CSV Column Specification

| Column | Required | Format Example |
|---|---|---|
| `hostname` | Yes | `web-prod-01` |
| `display_name` | No | `Web Production 01` |
| `environment` | Yes | `production` |
| `primary_ipv4` | Yes | `10.0.1.50` |
| `public_ipv4` | No | `203.0.113.10` |
| `os` | No | `Ubuntu 22.04` |
| `cpu_cores` | No | `8` |
| `ram_gb` | No | `32` |
| `disk_gb` | No | `500` |
| `ssh_port` | No | `22` |
| `tags` | No | `web;api;production` (semicolon delimited) |
| `role` | No | `web_server` |

---

## Server Grouping

### Group By Options

A toggle above the server list lets users switch between:

| Group Mode | Description |
|---|---|
| None (Flat List) | Default table view |
| Environment | Servers grouped under collapsible headers: Production, Staging, Development, Testing, DR |
| Tag | Grouped by primary tag or custom grouping tag |
| Status | Grouped by Online, Degraded, Offline, Unknown |
| Custom Group | User-defined groups (saved via settings) |

### Group Header

```
▼ Production (42 servers) — 40 Online, 2 Degraded
  ├── Server A
  ├── Server B
  └── ...
```

Click group header to expand/collapse. Group-level actions: "SSH to all", "Run command on all".

---

## Search and Filter

### Search

- **Global search bar**: Full-text search across hostname, IP, display name, description, tags
- **Search-as-you-type**: Debounced (300ms), results update in real-time
- **Recent searches**: Dropdown showing last 5 searches (stored in localStorage)
- **Advanced search syntax** (via toggle):
  - `env:production` — filter by environment
  - `tag:web` — filter by tag
  - `os:ubuntu` — filter by OS
  - `status:offline` — filter by status
  - `cpu:>80` — CPU above 80%
  - `ram:>90` — RAM above 90%
  - Combine: `env:production status:online tag:api`

### Filters (Sidebar or Top Bar Chips)

| Filter | Type | Options |
|---|---|---|
| Environment | Multi-checkbox dropdown | Dynamic from data |
| Status | Multi-checkbox | Online, Degraded, Offline, Unknown |
| OS | Multi-checkbox dropdown | Dynamic from data |
| Tags | Multi-select with autocomplete | Dynamic from data |
| Role | Multi-checkbox dropdown | Web, DB, Cache, Queue, etc. |
| Has Alerts | Toggle | Yes/No |

Active filters shown as removable chips below the search bar.

### Saved Views

- User can save current search + filter + sort state as a named view
- "Save Current View" button opens naming modal
- Saved views shown in sidebar for quick access
- Share view via link (URL encodes query params)

---

## Server Status Indicators

### Status Definitions

| Status | Icon | Dot Color | Description |
|---|---|---|---|
| Online | ✓ | Green (`#43A047`) | Agent connected, ping successful, all checks passing |
| Degraded | ⚠ | Yellow (`#F9A825`) | Agent connected, but one or more checks failing |
| Offline | ✗ | Red (`#E53935`) | Agent disconnected or ping failing |
| Unknown | ? | Gray (`#9E9E9E`) | No data received; new server or monitoring disabled |
| Maintenance | 🛠 | Blue (`#1E88E5`) | Server in maintenance mode (alerts suppressed) |

### Transition Rules

```
Online ──→ Degraded (threshold breach detected)
Online ──→ Offline  (agent timeout / ping failure)
Degraded ──→ Online (threshold back to normal)
Degraded ──→ Offline (subsequent failure)
Offline ──→ Online (agent reconnect / ping restored)
Any ──→ Maintenance (manual toggle)
Maintenance ──→ (previous state) (toggle off)
```

### Indicator Display

| Location | Form |
|---|---|
| Server list row | 12px filled circle before hostname |
| Detail header | Large status badge with icon + label + duration |
| Connection topology | Node fill color |
| Dashboard server count | Aggregate count per status |

---

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `/` | Focus search bar |
| `↑` / `↓` | Navigate server list rows |
| `Enter` | Open selected server detail |
| `e` | Edit selected server |
| `Delete` | Delete selected server (with confirmation) |
| `Ctrl+A` | Select all servers in current filtered view |
| `Escape` | Clear selection / close detail panel |

---

## Data Fetching Strategy

- **List**: Paginated API (`GET /api/servers?page=1&limit=50&sort=name&order=asc&{filters}`)
- **Detail**: Single server fetch (`GET /api/servers/{id}`) with `?include=hardware,software,connections` to eager-load tabs
- **Real-time updates**: WebSocket subscription to `server:{id}` channel for status and metric changes
- **Caching**: React Query stale time of 30s for list, 10s for detail metrics
- **Prefetching**: Hover over row prefetches detail data for instant open

---

## Empty States

| Scenario | Visual |
|---|---|
| No servers registered | Illustration + "No servers yet" + "Add your first server" CTA button |
| Search returned no results | "No servers match your search" with suggestion to clear filters |
| Error loading servers | Error message + "Retry" button |
| No servers in group | "No servers in this group" |

---

## Accessibility

- Table is navigable with screen reader: `role="grid"` with proper `aria-rowindex`, `aria-colindex`
- Status dots have `aria-label` (e.g., "Status: Online")
- All actions reachable via keyboard
- Focus trapped in modals (Add/Edit, Delete confirmation)
- Color alone not used: status always shown with icon + text label
