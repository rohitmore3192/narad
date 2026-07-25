# Narad — Getting Started Guide

## Table of Contents

1. [What is Narad?](#what-is-narad)
2. [Key Concepts](#key-concepts)
3. [Quick Start: Logging In](#quick-start-logging-in)
4. [Quick Start: Viewing Your Infrastructure](#quick-start-viewing-your-infrastructure)
5. [Quick Start: Adding Your First Server](#quick-start-adding-your-first-server)
6. [Quick Start: Creating Your First Connection](#quick-start-creating-your-first-connection)
7. [Navigation Overview](#navigation-overview)
8. [Common Tasks](#common-tasks)

---

## What is Narad?

Narad is a **secure connectivity platform** that enables you to connect applications,
services, and servers across any network — without opening firewall ports, managing
VPNs, or exposing services to the public internet.

### How It Works (30-Second Summary)

1. Install a lightweight **Agent** on each server
2. Agents connect **outbound** to the **Narad Control Center (NCC)**
3. NCC orchestrates encrypted **tunnels** between agents
4. Your applications communicate through these tunnels — as if they were on the same local network

### Why Narad?

| Challenge | Without Narad | With Narad |
|---|---|---|
| Connecting servers across VPCs/regions | VPC peering, VPN, complex routing | One command, instant tunnel |
| Security | Open firewall ports, exposed services | No open ports — agents initiate outbound-only connections |
| Access control | IP-based rules, difficult to manage | Identity-based policies, RBAC |
| Audit trail | Fragmented across systems | Single pane of glass — every connection logged |
| Developer self-service | Ticket to network team, days of waiting | Create connection in seconds via UI or API |

---

## Key Concepts

### Agents

An **Agent** is a small service installed on each server you want to connect. It:
- Connects outbound to NCC (no inbound ports needed)
- Maintains a persistent, secure WebSocket/gRPC connection
- Creates tunnels to other agents on demand
- Runs as a background service (systemd on Linux, Windows Service on Windows)

```
┌─────────────┐     ┌─────────────────┐     ┌─────────────┐
│  Server A   │     │  Narad Control  │     │  Server B   │
│  ┌───────┐  │◄═══►│     Center      │◄═══►│  ┌───────┐  │
│  │ Agent │  │     │      (NCC)      │     │  │ Agent │  │
│  └───────┘  │     └─────────────────┘     │  └───────┘  │
└─────────────┘                             └─────────────┘
       │                                            │
       └─────────── Tunnel (encrypted) ─────────────┘
```

### Tunnels

A **Tunnel** is an end-to-end encrypted connection between two agents, orchestrated
by NCC. Once established, the tunnel carries your application traffic transparently.

Key properties:
- **End-to-end encrypted**: NCC orchestrates but cannot decrypt traffic
- **Multiplexed**: One tunnel can carry multiple TCP streams
- **Self-healing**: Automatically reconnects if interrupted
- **Optimized**: Built-in compression and congestion control

### Services

A **Service** represents an application or endpoint running on a server.
Examples: PostgreSQL on port 5432, a web app on port 443, Redis on port 6379.

Services are defined with:
- Protocol (TCP, HTTP, gRPC)
- Port
- Optional health check URL

### Connections

A **Connection** links a source agent to a target service. It defines:
- Which agent (or group) can initiate the connection
- Which service they connect to
- Access policy applied to the connection
- Logging and monitoring settings

---

## Quick Start: Logging In

### Step 1 — Access the NCC Web UI

Open your browser and navigate to your organization's NCC URL:

```
https://ncc.yourcompany.com
```

### Step 2 — Log In

Enter the credentials provided by your administrator. On first login, you will be
prompted to:
- Change your temporary password
- Set up Multi-Factor Authentication (MFA) if required by your organization

### Step 3 — The Dashboard

After login, you land on the **Dashboard**. This is your central view showing:

```
┌────────────────────────────────────────────────────┐
│  DASHBOARD                                          │
│                                                      │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌────────┐ │
│  │ 247      │ │ 12       │ │ 3        │ │ 0      │ │
│  │ Agents   │ │ Services │ │ Alerts   │ │ Issues │ │
│  │ Online   │ │ Active   │ │ Active   │ │ Open   │ │
│  └──────────┘ └──────────┘ └──────────┘ └────────┘ │
│                                                      │
│  ┌──────────────────────────────────────────────┐   │
│  │  Agent Status Timeline (last 24h)            │   │
│  │  ████████████████████████████████████████     │   │
│  └──────────────────────────────────────────────┘   │
│                                                      │
│  ┌──────────────────┐ ┌────────────────────────┐    │
│  │ Recent Alerts    │ │ Connection Activity    │    │
│  │ • High latency.. │ │ ▂▃▅▇▆▄▂▁▃▅▇           │    │
│  │ • Agent offline  │ │                        │    │
│  └──────────────────┘ └────────────────────────┘    │
└────────────────────────────────────────────────────┘
```

---

## Quick Start: Viewing Your Infrastructure

### Agents Page

Navigate to **Agents** in the sidebar. This shows all servers with Narad agents installed.

**Key columns:**
| Column | Description |
|---|---|
| **Name** | Server hostname or friendly name |
| **Status** | Online (green) / Offline (red) / Degraded (yellow) |
| **Group** | Logical grouping (production, staging, etc.) |
| **Version** | Agent software version |
| **Last Heartbeat** | When the agent last checked in |
| **Connections** | Number of active tunnels to/from this agent |
| **Tags** | Labels like `env:production`, `region:us-east-1` |

**Actions from this page:**
- Click an agent name to see full details (CPU, memory, connections, logs)
- Use **Filters** to show only agents matching criteria (e.g., `group:production`)
- Use **Bulk Actions** to restart, upgrade, or reconfigure multiple agents

### Topology Explorer

Navigate to **Topology** in the sidebar. This shows a visual map of your infrastructure:

```
       ┌──────────┐         ┌──────────┐
       │  Web-01  │────────▶│  DB-01   │
       │ (Agent)  │  :5432  │ (Agent)  │
       └──────────┘         └──────────┘
            │
            │ :6379
            ▼
       ┌──────────┐
       │  Redis-01│
       │ (Agent)  │
       └──────────┘
```

- **Nodes** represent servers/agents
- **Edges** represent connections/tunnels
- Click a node or edge for details
- Use the **Auto-Layout** button to organize the graph
- Filter by **Tags**, **Groups**, or **Service** type

---

## Quick Start: Adding Your First Server

### Step 1 — Generate an Agent Token

1. Go to **Agents** → **Generate Token** (top-right button)
2. Select (or create) an **Agent Group** — e.g., "production"
3. Add **Tags**:
   - `env:production`
   - `region:us-east-1`
   - `role:web` (or whatever describes this server)
4. Click **Generate**
5. **Copy the token immediately** — it is displayed only once

### Step 2 — Install the Agent

On the server you want to add, run:

**Linux:**
```bash
curl -fsSL https://repo.narad.io/install.sh | sudo bash -s -- \
  --ncc-host ncc.yourcompany.com \
  --token "YOUR-AGENT-TOKEN" \
  --group production
```

**Windows (PowerShell as Administrator):**
```powershell
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
iex "& { $(irm https://repo.narad.io/install.ps1) } -NccHost ncc.yourcompany.com -AgentToken 'YOUR-AGENT-TOKEN' -AgentGroup production"
```

### Step 3 — Verify Registration

Back in the NCC UI, go to **Agents**. Your new server should appear with status **Online** within 30 seconds.

If it shows **Offline**, check:
- The server can reach `ncc.yourcompany.com` on port 8443
- The server clock is synchronized (within 30 seconds of NCC)
- The token was copied correctly (no extra spaces, no truncation)

---

## Quick Start: Creating Your First Connection

### Step 1 — Understand Your Goal

You want to connect **Source** (where you are) to **Target** (the service you need).
For example: connect your bastion host to a PostgreSQL database.

### Step 2 — Create the Connection

1. Go to **Connections** → **New Connection** (top-right button)
2. Fill in the form:

| Field | Value (Example) | Description |
|---|---|---|
| **Name** | `bastion-to-postgres` | A descriptive name |
| **Source Agent** | `bastion-01` | The agent you're connecting from |
| **Target Agent** | `db-primary-01` | The agent hosting the service |
| **Service** | `PostgreSQL` (or create new) | The application you're connecting to |
| **Protocol** | `TCP` | TCP, HTTP, or gRPC |
| **Port** | `5432` | The port the service listens on |
| **Compression** | `Auto` | Enable/disable tunnel compression |
| **Logging** | `Enabled` | Log connection events |

3. Click **Create**

### Step 3 — Test the Connection

1. Go to **Connections** → find your new connection
2. Click the **Test** button (or the three-dot menu → Test)
3. A status indicator shows success or failure

On the **Source** agent, you can now access the service as if it were local:
```bash
# From bastion-01
psql -h localhost -p 15432 -U app_user -d mydb
# The agent maps the remote port to a local port (shown in connection details)
```

### Step 4 — Understand What Happened

```
bastion-01 (source agent)              db-primary-01 (target agent)
     │                                        │
     │ 1. "I need to reach port 5432          │
     │     on db-primary-01"                  │
     │───────────────────────────────────────▶│
     │          NCC orchestrates              │
     │                                        │
     │ 2. Tunnel established                  │
     │◄═══════════════════════════════════════│
     │        (end-to-end encrypted)          │
     │                                        │
     │ 3. Application traffic flows           │
     │◄══════════════════════════════════════▶│
```

---

## Navigation Overview

### Sidebar Sections

| Section | What It Contains |
|---|---|
| **Dashboard** | Overview: agent status, alerts, activity graphs |
| **Agents** | Server list, agent health, configurations, bulk actions |
| **Services** | Service catalog: all registered applications and endpoints |
| **Connections** | All tunnels between agents, create/manage connections |
| **Policies** | Access control rules (who can connect to what) |
| **Topology** | Visual graph of your infrastructure |
| **Alerts** | Configured alerts, alert history, create new alerts |
| **Logs** | Connection logs, agent logs, audit logs |
| **Reports** | Generate and view operational reports |
| **Settings** | User preferences, system configuration (admin only) |

### Top Bar

| Element | Function |
|---|---|
| **Search** | Global search across agents, services, connections, policies |
| **Notifications** (bell icon) | Recent alerts, system notifications |
| **User Menu** (avatar) | Profile, preferences, API tokens, logout |
| **Help** (question mark) | Links to documentation, support, keyboard shortcuts |

### Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `Ctrl+K` / `Cmd+K` | Global command palette / search |
| `Ctrl+D` | Go to Dashboard |
| `Ctrl+A` | Go to Agents |
| `Ctrl+S` | Go to Services |
| `Ctrl+C` | Go to Connections |
| `Esc` | Close modal / cancel action |
| `?` | Show keyboard shortcut help |

---

## Common Tasks

### Task 1: Find Which Servers Are Online

1. Go to **Agents**
2. Look at the **Status** column — green = online
3. Use the **Status filter** dropdown → select "Online" to show only online agents
4. The count at the top shows: "Showing 247 of 250 agents"

### Task 2: Connect to a Database through Narad

1. Go to **Connections** → **New Connection**
2. **Source Agent**: your local workstation's agent or bastion host
3. **Target Agent**: the server running the database
4. **Service**: select existing or create new (e.g., "PostgreSQL-Prod")
5. **Port**: the database port (default: 5432 for PostgreSQL, 3306 for MySQL)
6. Click **Create**
7. Access the database via the local mapped port (shown in connection details)

### Task 3: Check Why an Agent is Offline

1. Go to **Agents** → click the offline agent's name
2. Check the **Status** section — shows when it went offline and last known error
3. Click **Logs** tab — shows agent-side logs (if agent was previously connected)
4. Common causes:
   - Server was shut down
   - Network connectivity to NCC lost
   - Agent service crashed (check server's system logs)

### Task 4: View Recent Alerts

1. Go to **Alerts**
2. Default view shows **Active** alerts
3. Switch to **History** tab to see past alerts
4. Click an alert to see:
   - What triggered it
   - Which agent/connection was affected
   - When it fired and resolved
   - Related log entries

### Task 5: Generate a Report

1. Go to **Reports** → **New Report**
2. Select report type:
   - **Agent Status Report** — online/offline history
   - **Connection Usage Report** — bandwidth, latency, uptime
   - **Audit Report** — user actions, configuration changes
   - **Compliance Report** — access review data
3. Set date range
4. Choose format: PDF, CSV, JSON
5. Click **Generate** → download when ready

### Task 6: Search for Something

Use the global search bar (or `Ctrl+K`):
- Type an agent name: `web-01` → jumps to that agent's detail page
- Type a service name: `postgres` → shows all matching services
- Type a command: `create connection` → shows the relevant form
- Type an IP or port to find associated connections

### Task 7: Add Tags to an Agent

1. Go to **Agents** → click the agent name
2. Click the **Tags** section → **Edit Tags**
3. Add tags: `team:payments`, `criticality:high`, `pci:true`
4. Click **Save**
5. Tags are now usable in filters, policies, and alert rules

### Task 8: Share Access to a Service

1. Go to **Policies** → **New Policy**
2. Name it (e.g., "allow-dev-to-staging-db")
3. Add a rule:
   - **Source**: select the dev team's bastion agent
   - **Target Service**: select the staging database service
   - **Action**: Allow
4. Click **Create**
5. Now dev users connecting through that bastion can reach the staging database

### Task 9: Use the AI Assistant

1. Click the **AI Assistant** icon (bottom-right of any page)
2. Ask a question in natural language:
   - *"Show me all agents in production that went offline today"*
   - *"Create a connection from bastion-01 to db-01 on port 5432"*
   - *"What's the latency on the payment-service connection?"*
   - *"Generate a report of connection usage for the last 7 days"*
3. The assistant will execute the action or provide the information

### Task 10: Set Up Your Profile

1. Click your avatar → **Profile**
2. Update:
   - **Display name**
   - **Email** for notifications
   - **Timezone** for report scheduling
3. Go to **Preferences**:
   - **Theme**: Light / Dark / System
   - **Default dashboard view**
   - **Notification preferences** (which alerts to email)
4. Go to **API Tokens**:
   - Create personal API tokens for CLI/script access
   - Tokens inherit your role permissions

---

## Next Steps

Now that you've completed the basics, explore these resources:

| Resource | When to Read |
|---|---|
| [User Guide](../18_UserGuide/UserGuide.md) | Detailed walkthrough of every feature |
| [FAQ](../14_FAQ/FAQ.md) | Answers to common questions |
| [Troubleshooting](../12_Runbooks/Troubleshooting.md) | When something isn't working |

**Need help?** Use the **Help** button (?) in the top bar, or contact
your Narad administrator at `narad-support@yourcompany.com`.
