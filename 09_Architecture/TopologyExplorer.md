# Topology Explorer Design

## Document Information

| Field | Value |
|---|---|
| Document Type | Architecture Design |
| Version | v1.0.0 |
| Status | Review |
| Owner | Architect |
| Last Updated | 2026-07-18 |

---

## 1. Overview

The Topology Explorer is an interactive, real-time visualization of the entire Narad ecosystem — servers, services, APIs, connections, and tunnels — rendered as a force-directed graph. It provides operators and architects with a living map of system dependencies, health status, and traffic flows.

### 1.1 Goals

- Visualize all registered entities and their relationships in a single interactive graph
- Overlay real-time health status, metrics, and alert indicators on nodes and edges
- Enable drill-down from the graph to detailed entity views
- Support filtering by entity type, environment, status, and tags
- Provide time-travel to view topology at historical points
- Export as PNG, SVG, or JSON

---

## 2. Data Model

### 2.1 Graph Entities

```
Node Types:
├── Server          (physical/virtual machine)
├── Software        (installed application)
├── Service         (logical service: engine, API, database)
├── API             (REST/gRPC/GraphQL endpoint)
├── Agent           (Narad Agent instance)
└── External        (third-party system: Kafka, FIX, XTS)

Edge Types:
├── RUNS_ON         (Software → Server)
├── PROVIDES        (Service → API)
├── CONNECTS_TO     (Connection between nodes)
├── DEPENDS_ON      (Software/Service dependency)
├── TUNNEL          (Encrypted tunnel between agents)
├── CONSUMES        (Service → API)
└── MANAGED_BY      (Server → Agent)
```

### 2.2 Node Properties

| Property | Type | Description |
|---|---|---|
| `id` | UUID | Unique node identifier |
| `type` | enum | Server, Software, Service, API, Agent, External |
| `label` | string | Display name |
| `status` | enum | Healthy, Degraded, Unhealthy, Unknown |
| `health_score` | int (0-100) | Aggregated health score |
| `metadata` | JSON | Type-specific attributes (OS, version, IP, port) |
| `position` | {x, y} | Cached layout position |
| `tags` | [string] | Filterable tags |
| `environment` | string | Dev, Staging, UAT, Production |
| `last_updated` | timestamp | Last state change |

### 2.3 Edge Properties

| Property | Type | Description |
|---|---|---|
| `id` | UUID | Unique edge identifier |
| `source_id` | UUID | Source node ID |
| `target_id` | UUID | Target node ID |
| `type` | enum | RUNS_ON, PROVIDES, CONNECTS_TO, etc. |
| `status` | enum | Connected, Degraded, Disconnected |
| `latency_ms` | float | Current round-trip latency |
| `throughput_mbps` | float | Current throughput |
| `protocol` | string | TCP, HTTP, gRPC, Kafka, FIX |
| `encrypted` | bool | Whether the connection is encrypted |

### 2.4 Topology Query API

```
GET /api/v1/topology/graph
  ?types=server,service,api
  &environment=production
  &status=healthy,degraded
  &center_on=<node_id>
  &depth=3
  &tags=critical,frontend

Response:
{
  "nodes": [ { "id": "...", "type": "server", ... } ],
  "edges": [ { "id": "...", "source_id": "...", "target_id": "...", ... } ],
  "meta": { "total_nodes": 128, "total_edges": 450 }
}

GET /api/v1/topology/graph/ws     (WebSocket for real-time updates)
```

---

## 3. Visual Design

### 3.1 Layout Algorithm

| Algorithm | Use Case | Configuration |
|---|---|---|
| **Force-directed (d3-force)** | Default layout | Link distance: 100px, charge: -300, gravity: 0.1 |
| **Hierarchical (Dagre)** | Dependency trees, org structure | Direction: TB/LR, rank separation: 80px |
| **Radial (custom)** | Single-node focus with rings | Center node at origin; depth-based ring distances |
| **Geographic** | Server geo-location | Lat/lng → x/y projection |

### 3.2 Node Visuals

```
┌─────────────────────────┐
│ 🔵 Server Name          │  ← Type icon + label
│ 192.168.1.10            │  ← Subtitle (IP, version)
│ [████████░░] 87/100     │  ← Health bar (color by score)
│ ● Healthy  🏷 frontend  │  ← Status dot + tags
└─────────────────────────┘
```

| Node Type | Icon | Color | Size |
|---|---|---|---|
| Server | 🖥️ | Blue (#1E88E5) | 60px |
| Software | 📦 | Teal (#00897B) | 50px |
| Service | ⚙️ | Purple (#7C3AED) | 50px |
| API | 📋 | Orange (#F97316) | 45px |
| Agent | 🤖 | Gray (#64748B) | 40px |
| External | 🌐 | Cyan (#06B6D4) | 50px |

### 3.3 Edge Visuals

| Edge Type | Line Style | Color | Width |
|---|---|---|---|
| CONNECTS_TO | Solid with arrow | By status (green/yellow/red) | 2px |
| DEPENDS_ON | Dashed with arrow | Gray | 1.5px |
| TUNNEL | Solid thick | Blue | 3px |
| RUNS_ON | Solid thin | Light gray | 1px |

### 3.4 Status Overlays

| Status | Node Ring | Edge Color | Pulse Animation |
|---|---|---|---|
| Healthy | Green (#43A047) | Green | None |
| Degraded | Yellow (#F9A825) | Yellow | Slow pulse (2s) |
| Unhealthy | Red (#E53935) | Red | Fast pulse (0.5s) |
| Unknown | Gray (#9E9E9E) | Gray | None |

---

## 4. Interaction Design

### 4.1 Navigation

| Action | Trigger | Behavior |
|---|---|---|
| **Pan** | Click + drag on canvas | Pans the viewport |
| **Zoom** | Scroll wheel / pinch | Zoom in/out (0.1x – 3x) |
| **Fit to view** | Double-click canvas or button | Auto-zoom to fit all nodes |
| **Select node** | Click node | Highlight node, show detail panel, dim unrelated nodes |
| **Multi-select** | Shift+click or drag-select | Select multiple nodes |
| **Focus node** | Double-click node | Center view on node, show depth-based neighbors |
| **Expand/Collapse** | Click "+" on node | Show/hide connected nodes at next depth |
| **Drag node** | Click + drag on node | Reposition node (position persisted) |

### 4.2 Detail Panel (on node click)

```
+------------------------------------------+
| ▸ server-prod-01                [✕ Close]|
+------------------------------------------+
| Type: Server    Status: ● Healthy        |
| IP: 192.168.1.10                        |
| OS: Ubuntu 22.04                        |
| CPU: 23%  RAM: 67%  Disk: 45%          |
| Health Score: 87/100                    |
|                                          |
| [View Full Detail]  [Focus in Graph]     |
|                                          |
| Connections: 12 active / 15 total        |
| Dependencies: 5 upstream, 8 downstream   |
| Recent Alerts: 2 (last 24h)             |
+------------------------------------------+
```

### 4.3 Filtering

| Filter | Type | Options |
|---|---|---|
| Entity Type | Multi-select checkbox | Server, Software, Service, API, Agent, External |
| Environment | Dropdown | All, Production, Staging, UAT, Dev |
| Status | Multi-select checkbox | Healthy, Degraded, Unhealthy, Unknown |
| Tags | Token input | Free-text tag filter |
| Depth | Slider | 1-5 (number of hops from center node) |
| Time Range | Date picker | "Now" or historical point in time |

---

## 5. Real-Time Updates

### 5.1 WebSocket Protocol

```
Client connects: wss://ncc/topology/ws?token=<jwt>

Server → Client messages:
{
  "type": "node_updated",
  "node_id": "uuid",
  "changes": { "status": "degraded", "health_score": 65 }
}

{
  "type": "edge_updated",
  "edge_id": "uuid",
  "changes": { "latency_ms": 250, "status": "degraded" }
}

{
  "type": "node_added",
  "node": { ... }
}

{
  "type": "node_removed",
  "node_id": "uuid"
}
```

### 5.2 Optimistic Updates

- Health score changes animate smoothly (500ms ease-out)
- Added nodes "pop in" with scale animation (300ms)
- Removed nodes fade out (300ms) before removal from DOM
- Status changes trigger ring color transition (500ms)

---

## 6. Performance Considerations

| Concern | Solution |
|---|---|
| Large graphs (1000+ nodes) | WebGL rendering via `d3-force-3d` or `three.js` fallback; virtualize off-screen nodes |
| Frequent updates (250ms heartbeat) | Batch updates via `requestAnimationFrame`; only re-render changed elements |
| Layout computation | Web Worker for force simulation; cache positions server-side |
| Initial load time | Incremental loading; show core nodes first, expand on demand |
| Memory | Limit rendered nodes to viewport + 1 depth; unload distant nodes |

---

## 7. Export

| Format | Description |
|---|---|
| **PNG** | Screenshot of current viewport at 2x resolution |
| **SVG** | Vector export for diagram tools |
| **JSON** | Full graph data for external analysis |

---

*Document Status: Review*
