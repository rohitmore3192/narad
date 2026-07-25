# Narad End-User Guide

## Table of Contents

1. [Dashboard Overview](#dashboard-overview)
2. [Server (Agent) Management](#server-agent-management)
3. [Software Management](#software-management)
4. [API Management](#api-management)
5. [Connection Management](#connection-management)
6. [Viewing Logs](#viewing-logs)
7. [Viewing Alerts](#viewing-alerts)
8. [Generating Reports](#generating-reports)
9. [Using the Topology Explorer](#using-the-topology-explorer)
10. [Knowledge Base Navigation](#knowledge-base-navigation)
11. [AI Assistant Usage](#ai-assistant-usage)
12. [Settings and Preferences](#settings-and-preferences)

---

## Dashboard Overview

The Dashboard is your landing page after logging in. It provides a high-level
snapshot of your Narad infrastructure at a glance.

### Dashboard Layout

```
┌──────────────────────────────────────────────────────────────────────┐
│  DASHBOARD                                          Last updated: 2s │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────────┐    │
│  │ 247        │ │ 12         │ │ 5          │ │ 99.96%         │    │
│  │ Agents     │ │ Services   │ │ Connections│ │ Uptime (30d)   │    │
│  │ Online     │ │ Registered │ │ Active     │ │                │    │
│  │ ───        │ │ ───        │ │ ───        │ │ ───            │    │
│  │ 250 Total  │ │ 15 Total   │ │ 8 Total    │ │ ▲0.03%         │    │
│  └────────────┘ └────────────┘ └────────────┘ └────────────────┘    │
│                                                                       │
│  ┌─────────────────────────────────┐ ┌──────────────────────────┐   │
│  │ Agent Status Timeline (24h)     │ │ Connection Throughput    │   │
│  │ Online ████████████████████ 247 │ │ ▂▃▅▇▆▄▂▁▃▅▇▆ 1.2 Gbps  │   │
│  │ Offline                    3    │ │                          │   │
│  └─────────────────────────────────┘ └──────────────────────────┘   │
│                                                                       │
│  ┌─────────────────────────────────┐ ┌──────────────────────────┐   │
│  │ Recent Alerts                   │ │ Agent Groups             │   │
│  │ ⚠ High latency: db-primary  2m  │ │ production: 200 ████████ │   │
│  │ ✓ Agent offline: web-05    15m  │ │ staging:    35 ██        │   │
│  │ ✓ Certificate expiry      1h    │ │ development:15 █         │   │
│  └─────────────────────────────────┘ └──────────────────────────┘   │
│                                                                       │
└──────────────────────────────────────────────────────────────────────┘
```

### Dashboard Widgets

| Widget | What It Shows | Interactive? |
|---|---|---|
| **Summary Cards** | Count of online agents, services, active connections, uptime | Click to navigate to the relevant page |
| **Agent Status Timeline** | Bar chart of online vs offline agents over 24 hours | Hover for details; click time range to zoom |
| **Connection Throughput** | Aggregate tunnel throughput over time | Hover for values |
| **Recent Alerts** | Last 5 alerts with severity and age | Click to see alert details |
| **Agent Groups** | Distribution of agents across groups | Click a group to filter agents |
| **Top Connections by Traffic** | Table of highest-throughput connections | Click to see connection details |

### Customizing the Dashboard

- **Rearrange widgets**: Drag and drop widgets to reorder
- **Resize widgets**: Drag the bottom-right corner
- **Add widgets**: Click **+ Add Widget** (top-right) to choose from available widgets
- **Remove widgets**: Click the **×** on a widget header
- **Save layout**: Your layout is saved automatically per user
- **Reset to default**: Settings → Preferences → Reset Dashboard Layout

### Available Additional Widgets

| Widget | Description |
|---|---|
| Connection Latency Heatmap | Latency distribution across connections |
| Agent Version Distribution | Pie chart of agent versions deployed |
| Top Alert Sources | Which agents/services trigger most alerts |
| Service Health Grid | Status grid of all registered services |
| License Usage Gauge | Current agent count vs license limit |
| Recent Activity Feed | Real-time feed of user actions (create connection, add agent, etc.) |

---

## Server (Agent) Management

### Agent List View

Navigate to **Agents** in the sidebar.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ AGENTS                                                      [+ Add Agent]     │
│                                                                               │
│ Filters: [Group: All ▼] [Status: All ▼] [Region: All ▼] [🔍 Search...]      │
│                                                                               │
│ ┌──────────────────────────────────────────────────────────────────────┐     │
│ │ Name          │ Status │ Group       │ Version │ Last Heartbeat │ CPU │     │
│ ├──────────────────────────────────────────────────────────────────────┤     │
│ │ prod-web-01   │ 🟢 Onl │ production  │ 3.6.0   │ 2s ago         │ 12% │     │
│ │ prod-web-02   │ 🟢 Onl │ production  │ 3.6.0   │ 5s ago         │  8% │     │
│ │ prod-db-01    │ 🟢 Onl │ production  │ 3.6.0   │ 1s ago         │ 23% │     │
│ │ staging-web   │ 🟡 Deg │ staging     │ 3.5.2   │ 30s ago        │ 45% │     │
│ │ dev-db-01     │ 🔴 Off │ development │ 3.6.0   │ 15m ago        │  —  │     │
│ └──────────────────────────────────────────────────────────────────────┘     │
│                                                                               │
│ Showing 5 of 250 agents  [◀ 1 2 3 ... 50 ▶]         Bulk Actions: [▾]       │
└──────────────────────────────────────────────────────────────────────────────┘
```

### Agent Detail View

Click an agent name to open its detail page with these tabs:

**Overview Tab:**
- Agent metadata (name, ID, IP, hostname, OS, uptime)
- System metrics (CPU, memory, disk, network) — live charts
- Connection count and status
- Tags (editable)

**Connections Tab:**
- List of all tunnels involving this agent
- For each: name, target, protocol, port, throughput, latency, status

**Services Tab:**
- Services discovered or registered on this agent
- For each: name, port, protocol, health check status

**Logs Tab:**
- Real-time streaming of agent logs
- Filterable by level (debug, info, warn, error)
- Searchable

**Configuration Tab:**
- Current agent configuration (read-only)
- Configuration history (audit trail of changes)

### Agent Actions

| Action | Button / Menu | Description |
|---|---|---|
| **Restart** | Actions → Restart | Gracefully restart the agent service |
| **Upgrade** | Actions → Upgrade | Push upgrade to specific version |
| **Reconfigure** | Actions → Edit Config | Update agent configuration |
| **Edit Tags** | Tags → Edit | Add, remove, or modify tags |
| **Move Group** | Actions → Change Group | Move agent to different group |
| **Regenerate Cert** | Actions → Regenerate Certificate | Issue new mTLS certificate |
| **View Logs** | Logs tab | View real-time agent logs |
| **Deregister** | Actions → Deregister | Remove agent from NCC (caution) |

### Bulk Actions

Select multiple agents using checkboxes, then use the **Bulk Actions** dropdown:

- **Restart Selected** — Restart all selected agents
- **Upgrade Selected** — Push upgrade to selected agents
- **Assign Tags** — Add tags to all selected agents
- **Move to Group** — Move selected agents to a group
- **Regenerate Certificates** — Rotate certificates for selected agents

### Filtering Agents

The filter bar supports complex queries:

```
group:production status:online region:us-east-1 tags:critical
```

Available filter fields:
- `name:` — Agent name (partial match)
- `group:` — Agent group
- `status:` — `online`, `offline`, `degraded`
- `version:` — Agent version
- `tags:` — Tag value (e.g., `tags:production`, `tags:us-east-1`)
- `region:` — Region tag
- `role:` — Role tag

---

## Software (Service) Management

### Service Catalog

Navigate to **Services** in the sidebar.

Services represent the applications, databases, and endpoints running on your
agents that other agents can connect to.

```
┌────────────────────────────────────────────────────────────────────────┐
│ SERVICES                                                [+ Add Service]│
│                                                                         │
│ ┌──────────────────────────────────────────────────────────────────┐   │
│ │ Name               │ Protocol │ Port │ Agent          │ Health   │   │
│ ├──────────────────────────────────────────────────────────────────┤   │
│ │ PostgreSQL-Prod    │ tcp      │ 5432 │ prod-db-01     │ 🟢 Heal  │   │
│ │ Redis-Cache        │ tcp      │ 6379 │ prod-cache-01  │ 🟢 Heal  │   │
│ │ API-Gateway        │ http     │ 443  │ prod-gw-01     │ 🟢 Heal  │   │
│ │ MySQL-Staging      │ tcp      │ 3306 │ staging-db-01  │ 🟡 Degr  │   │
│ │ Prometheus         │ http     │ 9090 │ mon-01         │ 🔴 Down  │   │
│ └──────────────────────────────────────────────────────────────────┘   │
└────────────────────────────────────────────────────────────────────────┘
```

### Creating a Service

1. Click **+ Add Service**
2. Fill in the form:

| Field | Description | Example |
|---|---|---|
| **Name** | Descriptive name | `PostgreSQL-Production` |
| **Description** | What this service is | `Primary production PostgreSQL 15 database` |
| **Agent** | Server hosting the service | `prod-db-01` |
| **Protocol** | Application protocol | `tcp` |
| **Port** | Listening port | `5432` |
| **Health Check** | Optional endpoint | `tcp://localhost:5432` or `http://localhost:8080/health` |
| **Tags** | Labels for filtering | `criticality:high`, `team:payments`, `pci:true` |
| **Connection Policy** | Default access policy | `allow-production-bastions` |

3. Click **Create**

### Service Detail View

Click a service name to see:
- **Overview**: Metadata, connected agents, throughput graphs
- **Connections**: All connections using this service
- **Health History**: Health check results over time
- **Configuration**: Service settings (editable)
- **Access Control**: Who can connect to this service

### Auto-Discovered Services

Services discovered automatically by agents appear in the catalog with an
**"Auto-discovered"** badge. You can:

- **Promote** — Accept the service and it becomes managed
- **Ignore** — Hide it (won't be re-discovered for 30 days)
- **Configure** — Edit the service before promoting

---

## API Management

Narad provides a REST API for all operations. The API is accessible at:

```
https://ncc.company.com/api/v1/
```

### API Documentation

Access interactive API docs at **Settings → API Documentation** or visit:
```
https://ncc.company.com/api/docs
```

This opens a Swagger UI where you can:
- Browse all endpoints
- See request/response schemas
- Test API calls directly from the browser
- Download OpenAPI specification

### API Tokens

Navigate to **Settings → API Tokens** or click your avatar → **API Tokens**.

```
┌───────────────────────────────────────────────────────────────────┐
│ API TOKENS                                          [+ New Token] │
│                                                                    │
│ ┌───────────────────────────────────────────────────────────────┐ │
│ │ Name            │ Created    │ Expires    │ Last Used  │ Act..│ │
│ ├───────────────────────────────────────────────────────────────┤ │
│ │ CI/CD Pipeline  │ 2025-01-10│ 2025-04-10 │ 2m ago     │  ... │ │
│ │ Terraform       │ 2025-01-05│ Never      │ 1d ago     │  ... │ │
│ │ Monitoring Bot  │ 2024-12-01│ 2025-12-01 │ 5m ago     │  ... │ │
│ └───────────────────────────────────────────────────────────────┘ │
└───────────────────────────────────────────────────────────────────┘
```

**Creating a token:**
1. Click **+ New Token**
2. Enter a **name** (e.g., "CI/CD Pipeline")
3. Select **permissions** (inherits your role by default, can be restricted)
4. Set **expiry** (optional — "Never", "30 days", "90 days", "1 year", or custom)
5. Click **Create**
6. **Copy the token immediately** — it will not be shown again

**Token security:**
- Tokens are shown only once at creation
- Treat tokens like passwords — store them in a secrets manager
- Revoke tokens at any time from the API Tokens page
- All token usage is logged in the audit trail

### CLI Usage

```bash
# Set API token as environment variable
export NARAD_API_TOKEN="tok-xxxx"
export NARAD_NCC_HOST="ncc.company.com"

# List agents
narad-ncc agent list

# Create a connection
narad-ncc connection create \
  --name "my-app-to-db" \
  --source-agent "bastion-01" \
  --target-agent "db-primary-01" \
  --port 5432

# Get help
narad-ncc --help
narad-ncc connection --help
```

### SDK Usage

```python
# Python SDK example
from narad import NaradClient

client = NaradClient(
    host="ncc.company.com",
    token="tok-xxxx"
)

# List online agents
agents = client.agents.list(status="online")
for agent in agents:
    print(f"{agent.name}: {agent.status}")

# Create a connection
connection = client.connections.create(
    name="python-sdk-test",
    source_agent="bastion-01",
    target_agent="db-primary-01",
    target_port=5432,
    protocol="tcp"
)
```

---

## Connection Management

### Connection List View

Navigate to **Connections** in the sidebar.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ CONNECTIONS                                                 [+ New Connection]│
│                                                                               │
│ ┌─────────────────────────────────────────────────────────────────────────┐  │
│ │ Name            │ Source     │ Target     │ Port │ Prot │ Status │ Thrpt │  │
│ ├─────────────────────────────────────────────────────────────────────────┤  │
│ │ bastion-to-db   │ bastion-01 │ db-01      │ 5432 │ tcp  │ 🟢 Act │ 45Mbps│  │
│ │ api-to-redis    │ api-01     │ cache-01   │ 6379 │ tcp  │ 🟢 Act │ 12Mbps│  │
│ │ dev-to-staging  │ dev-bastion│ staging-db │ 3306 │ tcp  │ 🟡 Idle│ 0 bps │  │
│ │ mon-to-agents   │ mon-01     │ *          │ 9090 │ http │ 🔴 Err │   —   │  │
│ └─────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

### Creating a Connection

1. Click **+ New Connection**
2. Fill in the form:

| Field | Description | Required |
|---|---|---|
| **Name** | Unique, descriptive name | Yes |
| **Description** | Purpose of this connection | No |
| **Source Agent** | Agent that initiates the connection | Yes |
| **Target Agent** | Agent hosting the service | Yes |
| **Service** | Select existing service or create inline | If not specifying port directly |
| **Protocol** | `tcp`, `http`, `grpc` | Yes |
| **Target Port** | Port on the target agent | Yes |
| **Source Port** | Local port on source (auto-assigned if blank) | No |
| **Compression** | `none`, `auto`, `zstd` (level 1–9) | Default: `auto` |
| **Logging** | Enable connection-level logging | Default: enabled |
| **Tags** | Labels for filtering/searching | No |

3. Click **Create**
4. The connection appears in the list with status transitioning to **Active**

### Connection Detail View

Click a connection name to see:

**Overview Tab:**
- Source → Target visualization
- Status, protocol, port
- Throughput graph (real-time)
- Latency graph (p50, p95, p99)

**Configuration Tab:**
- Connection parameters (editable)
- Compression settings
- Timeout settings
- Retry policy

**Logs Tab:**
- Connection-specific event log
- Tunnel establishment events
- Error events

**Metrics Tab:**
- Bytes transferred (in/out)
- Packet counts
- Connection uptime
- Reconnection count

### Connection Actions

| Action | Description |
|---|---|
| **Enable / Disable** | Temporarily pause or resume the connection |
| **Restart** | Tear down and re-establish the tunnel |
| **Test** | Verify the tunnel is working (sends a probe) |
| **Edit** | Modify connection parameters |
| **Clone** | Create a copy of this connection (to modify) |
| **Delete** | Permanently remove the connection |

### Connection Statuses

| Status | Icon | Meaning |
|---|---|---|
| **Active** | 🟢 | Tunnel is established and healthy |
| **Establishing** | 🟡 | Tunnel is being set up |
| **Idle** | 🟡 | Tunnel is up but no traffic flowing |
| **Error** | 🔴 | Tunnel failed to establish or encountered an error |
| **Disabled** | ⚪ | Connection is manually disabled |
| **Reconnecting** | 🟠 | Tunnel dropped and is reconnecting |

---

## Viewing Logs

### Log Viewer

Navigate to **Logs** in the sidebar.

The log viewer provides a unified view of:
- **Connection Logs** — Tunnel establishment, data transfer, errors
- **Agent Logs** — Agent service events from all agents
- **Audit Logs** — User actions and system events (admin/auditor only)

```
┌────────────────────────────────────────────────────────────────────┐
│ LOGS                                                               │
│                                                                     │
│ Type: [Connection ▼]  Time: [Last 1 hour ▼]  [🔍 Search...]       │
│                                                                     │
│ ┌─────────────────────────────────────────────────────────────────┐│
│ │ Timestamp           │ Level │ Source       │ Message            ││
│ ├─────────────────────────────────────────────────────────────────┤│
│ │ 10:30:15.123        │ INFO  │ bastion-to-db│ Tunnel established ││
│ │ 10:30:14.987        │ DEBUG │ prod-db-01   │ Certificate valid  ││
│ │ 10:30:14.500        │ INFO  │ bastion-01   │ Connecting to NCC..││
│ │ 10:30:10.001        │ WARN  │ staging-web  │ High latency: 230ms││
│ │ 10:29:55.442        │ ERROR │ mon-to-agents│ Connection refused ││
│ └─────────────────────────────────────────────────────────────────┘│
│                                                                     │
│ Showing 5 of 1,247 entries   [◀ Newer    Older ▶]                  │
│                                                                     │
│ [Download] [Export to SIEM] [Live Tail: ON ●]                      │
└────────────────────────────────────────────────────────────────────┘
```

### Log Filtering

The search bar supports structured queries:

```
level:error agent:prod-db-01 "connection refused"
level:warn OR level:error
connection:bastion-to-db
"heartbeat timeout"
```

### Live Tail

Enable **Live Tail** to stream new log entries in real-time (like `tail -f`).
Useful for live debugging during connection creation or troubleshooting.

### Log Export

- **Download** — Export current view as CSV or JSON
- **Export to SIEM** — Forward filtered logs to configured SIEM endpoint
- **Copy** — Copy selected log entries to clipboard

### Log Retention

Logs in the NCC UI are retained for:
- Connection logs: 7 days
- Agent logs: 30 days (streamed from agents, stored in NCC)
- Audit logs: 365 days (configurable by admin)

Older logs are archived to S3 or deleted per retention policy.

---

## Viewing Alerts

### Alerts Page

Navigate to **Alerts** in the sidebar.

Two tabs:
- **Active** — Currently firing alerts
- **History** — Previously resolved alerts

```
┌───────────────────────────────────────────────────────────────────────┐
│ ALERTS                                                         [Active]│
│                                                                        │
│ ┌────────────────────────────────────────────────────────────────────┐ │
│ │ Severity │ Alert Name              │ Source        │ Age   │ Ack  │ │
│ ├────────────────────────────────────────────────────────────────────┤ │
│ │ 🔴 Crit  │ Agent Offline           │ prod-web-05   │ 2m    │ [✓] │ │
│ │ 🟠 Warn  │ High Connection Latency │ bastion-to-db │ 15m   │ [✓] │ │
│ │ 🟡 Info  │ Certificate Expiry      │ ncc.company   │ 1h    │ [✓] │ │
│ └────────────────────────────────────────────────────────────────────┘ │
│                                                                        │
│ [Acknowledge Selected] [Resolve Selected] [Snooze Selected]           │
└───────────────────────────────────────────────────────────────────────┘
```

### Alert Detail

Click an alert to see:
- **Alert description** and triggering condition
- **Timeline**: Fired → Acknowledged → Resolved
- **Related resources**: Which agent/service/connection is affected
- **Suggested actions**: Links to relevant runbooks or troubleshooting guides
- **Alert rule**: The rule that generated this alert
- **Related logs**: Log entries around the time the alert fired

### Alert Actions

| Action | Description |
|---|---|
| **Acknowledge** | Mark that someone is looking into it |
| **Resolve** | Mark the issue as resolved (alert will re-fire if condition persists) |
| **Snooze** | Temporarily silence for 30 min / 1 hr / 4 hrs / 24 hrs |
| **Escalate** | Send to a different channel or on-call rotation |
| **Create Ticket** | Open a ticket in Jira/ServiceNow (if integrated) |
| **View Runbook** | Open the relevant troubleshooting runbook |

### Alert Notification Preferences

Go to **Settings → Notifications** to configure:
- Which alert severities you receive
- Which channels to use (email, Slack, push)
- Quiet hours (no notifications during specified times)
- Digest mode (receive a summary instead of individual alerts)

---

## Generating Reports

### Reports Page

Navigate to **Reports** in the sidebar.

```
┌───────────────────────────────────────────────────────────────────┐
│ REPORTS                                            [+ New Report] │
│                                                                    │
│ ┌──────────────────────────────────────────────────────────────┐  │
│ │ Report Name              │ Type         │ Generated  │ Format│  │
│ ├──────────────────────────────────────────────────────────────┤  │
│ │ Weekly Agent Status      │ Agent Status │ 2025-01-12 │ PDF   │  │
│ │ Monthly Connection Usage │ Connections  │ 2025-01-01 │ PDF   │  │
│ │ Q4 Audit Report          │ Audit        │ 2025-01-05 │ CSV   │  │
│ │ Compliance - PCI         │ Compliance   │ 2025-01-10 │ PDF   │  │
│ └──────────────────────────────────────────────────────────────┘  │
│                                                                    │
│ Scheduled Reports:                                                 │
│ ┌────────────────────────────────────────────────────────────┐    │
│ │ Weekly Digest — Every Monday 8 AM ↻ Active                 │    │
│ │ Monthly Compliance — 1st of month 9 AM ↻ Active            │    │
│ └────────────────────────────────────────────────────────────┘    │
└───────────────────────────────────────────────────────────────────┘
```

### Creating a Report

1. Click **+ New Report**
2. Select report type:

| Report Type | Contents |
|---|---|
| **Agent Status** | Online/offline history, agent health, version distribution |
| **Connection Usage** | Throughput, latency, uptime, connection events |
| **Audit Report** | User actions, config changes, login history |
| **Compliance Report** | Access review, certificate status, policy compliance |
| **Alert Summary** | Alert count by severity, MTTA/MTTR, top sources |
| **Custom Report** | Choose specific metrics and filters |

3. Configure:
   - **Date range**: Predefined (last 7 days, last 30 days, this month) or custom
   - **Filters**: Agents, groups, services, connections to include
   - **Format**: PDF, CSV, JSON, HTML
   - **Schedule**: Once, daily, weekly, monthly

4. Click **Generate**

### Scheduled Reports

Set up reports to generate automatically:

1. Go to **Reports → Scheduled → + New Schedule**
2. Configure:
   - Report type and filters (same as manual)
   - Frequency: Daily, Weekly (pick day), Monthly (pick date)
   - Time of generation
   - Recipients: Email addresses (comma-separated)
   - Format: PDF (recommended for email)

### Report Actions

- **Download** — Get the generated file
- **Regenerate** — Re-run with the same parameters (updates data)
- **Edit Schedule** — Modify the scheduling
- **Duplicate** — Clone the report configuration
- **Delete** — Remove the report or schedule

---

## Using the Topology Explorer

### Overview

Navigate to **Topology** in the sidebar.

The Topology Explorer provides a visual, interactive map of your infrastructure.
It automatically discovers connections between agents and displays them as a
graph.

```
┌─────────────────────────────────────────────────────────────────────┐
│ TOPOLOGY                                                             │
│                                                                      │
│  [Fit to Screen] [Auto Layout] [☰ Filters] [🔍 Search] [+ / -]     │
│                                                                      │
│                        ┌──────────┐                                  │
│                        │  Web-01  │──────┐                           │
│                        │ (Agent)  │      │ :5432                     │
│                        └──────────┘      │                           │
│                             │            ▼                           │
│                             │       ┌──────────┐                    │
│                             │       │  DB-01   │                    │
│                             │       │ (Agent)  │                    │
│                             │       └──────────┘                    │
│                        :6379│                                        │
│                             ▼                                        │
│                        ┌──────────┐                                  │
│                        │ Redis-01 │                                  │
│                        │ (Agent)  │                                  │
│                        └──────────┘                                  │
│                                                                      │
│  Legend: 🟢 Online  🔴 Offline  🟡 Degraded  ── TCP  ══ HTTP      │
└─────────────────────────────────────────────────────────────────────┘
```

### Graph Elements

| Element | Representation | Interaction |
|---|---|---|
| **Node** | Agent (server) | Click: show detail panel. Double-click: zoom to agent. Right-click: action menu. |
| **Edge** | Connection/Tunnel | Click: show connection details. Hover: throughput/latency info. |
| **Node Color** | Agent status | Green = online, Red = offline, Yellow = degraded |
| **Edge Style** | Connection type | Solid = TCP, Dashed = HTTP, Dotted = gRPC |
| **Edge Width** | Throughput | Thicker = more traffic |

### Navigation

- **Pan**: Click and drag on empty space
- **Zoom**: Mouse wheel or +/- buttons
- **Fit to Screen**: Reset zoom to show all nodes
- **Auto Layout**: Automatically arrange nodes (force-directed layout)
- **Search**: Jump to a specific agent or service

### Filtering the Graph

Click **☰ Filters** to show/hide elements:

- **By Group**: Show only `production` agents
- **By Status**: Hide offline agents
- **By Connection Type**: Show only TCP connections
- **By Tag**: Show agents with `tags:critical`
- **By Region**: Show only `us-east-1` agents

### Detail Panel

Click a node or edge to open the detail panel:

**Agent Node Detail:**
- Name, status, group, version
- Mini health chart (CPU, memory)
- Active connection count
- Quick actions: Restart, View Logs, Go to Agent Page

**Connection Edge Detail:**
- Source → Target
- Protocol, port
- Throughput chart
- Latency chart
- Quick actions: Test, Restart, Disable, Go to Connection Page

### Exporting

- **Screenshot**: Download the current view as PNG
- **Embed**: Get an iframe snippet to embed the topology in other dashboards
- **Export JSON**: Download the topology data for external tools

---

## Knowledge Base Navigation

### Accessing the KB

Navigate to **Help** (question mark icon in top bar) → **Knowledge Base**.

The Knowledge Base contains:
- Getting Started guides
- How-to articles
- Troubleshooting runbooks
- SOPs
- Best practices guides
- Release notes

### KB Layout

```
┌────────────────────────────────────────────────────────────────┐
│ KNOWLEDGE BASE                                     [🔍 Search] │
│                                                                 │
│ ┌──────────────┐ ┌──────────────┐ ┌────────────────────────┐   │
│ │ 📘 Getting    │ │ 📗 How-To    │ │ 📙 Troubleshooting    │   │
│ │   Started    │ │   Guides     │ │   Runbooks            │   │
│ │              │ │              │ │                       │   │
│ │ • First Login│ │ • Add Server │ │ • Agent Won't Connect │   │
│ │ • Dashboard  │ │ • Create     │ │ • High Latency        │   │
│ │ • Concepts   │ │   Connection │ │ • Certificate Errors   │   │
│ │ • Navigation │ │ • Set Up     │ │ • Memory Leaks        │   │
│ │              │ │   Alerts     │ │ • Connection Drops    │   │
│ └──────────────┘ └──────────────┘ └────────────────────────┘   │
│                                                                 │
│ ┌──────────────┐ ┌──────────────┐ ┌────────────────────────┐   │
│ │ 📕 SOPs      │ │ 📔 Best      │ │ 📓 Release Notes       │   │
│ │              │ │   Practices  │ │                       │   │
│ │ • Daily Ops  │ │ • Security   │ │ • v3.6.0 (Latest)     │   │
│ │ • Incident   │ │ • Performance│ │ • v3.5.2               │   │
│ │   Response   │ │ • Naming     │ │ • v3.5.1               │   │
│ │ • Maintenance│ │ • Tagging    │ │ • v3.5.0               │   │
│ │ • Backup     │ │ • Scaling    │ │                       │   │
│ └──────────────┘ └──────────────┘ └────────────────────────┘   │
│                                                                 │
│ 📌 Popular Articles:                                             │
│   • How to Add Your First Server                                │
│   • Creating a Database Connection                              │
│   • Understanding Agent Statuses                                │
│   • Troubleshooting: Agent Won't Connect                        │
│   • Certificate Renewal Guide                                   │
└────────────────────────────────────────────────────────────────┘
```

### Searching the KB

Use the search bar to find articles. Search tips:
- Use keywords: "connection drop", "agent offline", "certificate renew"
- Use filters: `type:runbook`, `type:sop`, `tag:agent`
- Search scans article titles, headers, and body text

### Article Rating

At the bottom of each KB article:
- **Was this helpful?** 👍 / 👎
- Click 👎 to provide feedback on what was missing or unclear
- Feedback is used to improve documentation

---

## AI Assistant Usage

### Opening the Assistant

Click the **AI Assistant** button (💬 icon) in the bottom-right corner of any page,
or press `Ctrl+Space`.

### What the Assistant Can Do

The AI Assistant understands your Narad infrastructure and can:

| Category | Example Commands |
|---|---|
| **Query** | "Show me all offline agents in production" |
| | "What's the latency on the bastion-to-db connection?" |
| | "How many connections are active right now?" |
| | "List agents running version 3.5.2" |
| **Create** | "Create a connection from bastion-01 to db-01 on port 5432" |
| | "Add the tag criticality:high to prod-db-01" |
| | "Generate an agent token for the staging group" |
| **Troubleshoot** | "Why is prod-web-05 offline?" |
| | "Check the health of all database servers" |
| | "Are there any certificate expiry warnings?" |
| **Report** | "Generate a report of connection usage for the last 7 days" |
| | "Show me a summary of yesterday's alerts" |
| **Navigate** | "Take me to the prod-db-01 agent page" |
| | "Open the Topology Explorer filtered to production" |
| **Explain** | "What does the connection status 'degraded' mean?" |
| | "How do I set up a new alert?" |

### Assistant Interface

```
┌─────────────────────────────────────────┐
│ 🤖 Narad AI Assistant                   │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ Hello! I can help you manage your   │ │
│ │ Narad infrastructure. What would    │ │
│ │ you like to do?                     │ │
│ │                                     │ │
│ │ Some things I can help with:        │ │
│ │ • Find agents and connections       │ │
│ │ • Create and manage connections     │ │
│ │ • Troubleshoot issues               │ │
│ │ • Generate reports                  │ │
│ │ • Navigate the UI                   │ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ You: Show me offline agents         │ │
│ └─────────────────────────────────────┘ │
│ ┌─────────────────────────────────────┐ │
│ │ Assistant: I found 3 offline agents:│ │
│ │ • prod-web-05 (offline 15 min)      │ │
│ │ • staging-db-01 (offline 2 hours)   │ │
│ │ • dev-cache-01 (offline 3 days)     │ │
│ │                                     │ │
│ │ Would you like me to:               │ │
│ │ [View Details] [Troubleshoot]       │ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ Type a message...              [→]  │ │
│ └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘
```

### Assistant Tips

- Be specific: "Show me agents in production group" works better than "Show me agents"
- Use agent names as they appear in NCC
- The assistant can take actions on your behalf (it uses your permissions)
- Actions that modify resources will always ask for confirmation first
- The assistant remembers context within a conversation session
- Start a new conversation with **Clear Chat** to reset context
- Use `/help` to see all available assistant capabilities

---

## Settings and Preferences

### Accessing Settings

Click your **avatar** (top-right) → **Settings**, or navigate to **Settings** in
the sidebar (available to admin/operator roles for system settings; all users
for personal settings).

### Personal Settings

#### Profile

| Setting | Description |
|---|---|
| **Display Name** | Name shown in the UI and to other users |
| **Email** | For notifications and password recovery |
| **Avatar** | Upload a profile picture (or use Gravatar) |
| **Timezone** | For report scheduling and timestamps |
| **Change Password** | Update your password (must meet password policy) |

#### Preferences

| Setting | Options | Description |
|---|---|---|
| **Theme** | Light, Dark, System | UI color scheme |
| **Default Dashboard** | Standard, Compact, Developer | Which dashboard layout to show |
| **Default Agent View** | List, Grid, Compact | Agent list display style |
| **Auto-refresh Interval** | Off, 10s, 30s, 1m, 5m | How often dashboards refresh |
| **Time Format** | 12-hour, 24-hour, Relative | How timestamps are displayed |
| **Language** | English, Spanish, French, German, Japanese | UI language |
| **Keyboard Shortcuts** | Enabled, Disabled | Toggle keyboard shortcuts |

#### Notifications

| Setting | Description |
|---|---|
| **Alert Severities** | Which levels to notify: Critical, Warning, Info |
| **Notification Channels** | Email, Slack DM, Push (browser) |
| **Quiet Hours** | Start/End times when notifications are suppressed |
| **Digest Mode** | Receive a daily/weekly summary instead of individual alerts |
| **Connection Events** | Notify on connection created/failed/deleted (for connections you own) |
| **Weekly Report** | Receive the automated weekly summary via email |

#### API Tokens

See [API Management](#api-management) section above.

### System Settings (Admin Only)

Accessible via **Settings → System** (requires admin role):

| Section | What You Can Configure |
|---|---|
| **General** | NCC hostname, timezone, maintenance mode |
| **Authentication** | Password policy, MFA, SSO providers (LDAP/SAML/OAuth) |
| **SMTP** | Email server settings for notifications |
| **License** | View/activate/renew license |
| **Backup** | Configure backup schedule and destination |
| **Agents** | Default agent group, auto-approval, token expiry |
| **Connections** | Default protocol settings, global rate limits |
| **Alerts** | Default alert channels, suppression rules |
| **Audit** | Log retention, export settings |
| **Integrations** | Prometheus, Grafana, SIEM, webhook configurations |
| **Advanced** | Performance tuning, log levels, feature flags |

---

## Related Documentation

- [Getting Started](../13_Help/GettingStarted.md)
- [FAQ](../14_FAQ/FAQ.md)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
- [Troubleshooting](../12_Runbooks/Troubleshooting.md)
