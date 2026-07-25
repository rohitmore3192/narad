# Narad User Guide — Dashboard & Navigation

> **Status:** Approved | **Version:** 1.0 | **Audience:** All Users

## Getting Started

1. Open `http://localhost:5173` in your browser
2. Login with your credentials
3. You'll land on the Home Page with system overview

## Dashboard

The Dashboard provides real-time infrastructure metrics:
- **Health Score:** Aggregate score (0-100) from server availability, connection health, alerts
- **Stat Cards:** Servers Online, Health Score, Active Tunnels, Active Alerts
- **Server Health Table:** All servers with status, CPU, RAM
- **Recent Activity:** Last 5 system events

## Navigation

| Page | Path | What You Can Do |
|------|------|----------------|
| Dashboard | `/dashboard` | View system overview |
| Servers | `/servers` | Register, monitor servers |
| Connections | `/connections` | Manage service links |
| Alerts | `/alerts` | View and manage alerts |
| AI Ask | `/ai-ask` | Chat with Narad AI |
| AI Insights | `/ai-insight` | View predictions |
| AI Search | `/ai-search` | Search knowledge base |
| Topology | `/topology` | View infrastructure map |
| Organizations | `/organizations` | Manage org structure |
| Users | `/users` | Manage user accounts |
| Logs | `/logs` | View system logs |
| RCA | `/rca` | Incident & root cause |
| Documentation | `/docs` | Browse knowledge base |
| Settings | `/settings` | Platform configuration |

## Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| Ctrl+K | Command Palette |
| F1 | Knowledge Base |
| Esc | Close modal |

## Adding Your First Server

1. Navigate to **Servers**
2. Click **+ Add Server**
3. Enter server details (Name, IP, OS, CPU, RAM, Disk)
4. Select Status and Environment
5. Click **Add Server**

Or install the Narad Agent on the server for automatic registration.

## Chat with AI

1. Navigate to **AI Ask**
2. Type your question (e.g., "How many servers are online?")
3. AI responds with context-aware analysis
4. Click suggested follow-up questions

## View Infrastructure Topology

1. Navigate to **Topology**
2. Filter by: All, Servers, Software, Services, External
3. Nodes show real-time status (online/degraded/offline)
4. Edges show connection types
