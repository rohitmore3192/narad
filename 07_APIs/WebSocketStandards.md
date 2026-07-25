# WebSocket API Standards — Narad

## Document Information

| Field | Value |
|---|---|
| Document Type | WebSocket API Standards |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

Narad uses WebSocket (WSS) for real-time bidirectional communication between the dashboard, agents, and the NCC. This document defines the WebSocket API standards — connection lifecycle, message format, event types, authentication, error handling, and reconnection strategy.

---

## 2. WebSocket Endpoints

| Endpoint | Client | Purpose |
|---|---|---|
| `wss://{host}/ws/dashboard` | Browser (Dashboard) | Real-time dashboard metrics, alerts, topology updates |
| `wss://{host}/ws/agent/{agent_id}` | Narad Agent | Agent heartbeat, command dispatch, config deltas |
| `wss://{host}/ws/logs/{server_id}` | Browser (Log Viewer) | Live log tailing |
| `wss://{host}/ws/topology` | Browser (Topology Explorer) | Real-time topology graph updates |

---

## 3. Connection Lifecycle

```
Client                                  Server
  │                                       │
  │── WSS Connect (token in query) ──────▶│
  │                                       │── Validate JWT
  │◀── connected { session_id, ... } ────│
  │                                       │
  │═══ Bidirectional Message Stream ═════│
  │                                       │
  │── ping (every 30s) ─────────────────▶│
  │◀── pong ─────────────────────────────│
  │                                       │
  │── disconnect ───────────────────────▶│
  │◀── disconnected ─────────────────────│
```

### 3.1 Authentication

```
wss://narad.algoiq.com/ws/dashboard?token=<jwt_access_token>

Server validates JWT on connect.
If invalid: Close 4001 "Authentication failed"
If expired: Close 4002 "Token expired"
```

### 3.2 Ping/Pong

| Parameter | Value |
|---|---|
| Ping interval (client) | 30 seconds |
| Pong timeout (server) | 10 seconds |
| Max missed pongs | 3 → disconnect |

---

## 4. Message Format

All WebSocket messages use JSON with a standard envelope:

```json
{
  "id": "msg_uuid_v4",
  "type": "message_type",
  "timestamp": "2026-07-18T14:30:00Z",
  "payload": { }
}
```

### 4.1 Message Types

#### Client → Server

| Type | Description | Payload |
|---|---|---|
| `subscribe` | Subscribe to event channels | `{ "channels": ["server.health", "alerts"] }` |
| `unsubscribe` | Unsubscribe from channels | `{ "channels": ["alerts"] }` |
| `ping` | Keep-alive ping | `{}` |
| `command` | Execute a command | `{ "command": "restart_service", "target": "server_id", "params": {} }` |

#### Server → Client

| Type | Description | Payload |
|---|---|---|
| `connected` | Connection established | `{ "session_id": "...", "server_time": "..." }` |
| `event` | Channel event | `{ "channel": "server.health", "data": { ... } }` |
| `command_result` | Command execution result | `{ "command_id": "...", "status": "success", "output": {} }` |
| `pong` | Keep-alive response | `{}` |
| `error` | Error occurred | `{ "code": "...", "message": "..." }` |
| `disconnected` | Server-initiated disconnect | `{ "reason": "maintenance" }` |

---

## 5. Event Channels

### 5.1 Dashboard Channels

| Channel | Data | Frequency |
|---|---|---|
| `server.health` | `{ server_id, status, health_score }` | On change |
| `server.metrics` | `{ server_id, cpu, ram, disk, network }` | 5s |
| `alerts` | `{ alert_id, severity, message, timestamp }` | On new/update |
| `connections.status` | `{ connection_id, status, latency }` | On change |
| `topology.update` | `{ nodes: [...], edges: [...] }` | On change |
| `dashboard.stats` | `{ online_servers, active_connections, health_score }` | 10s |

### 5.2 Agent Channels

| Channel | Direction | Data |
|---|---|---|
| `agent.heartbeat` | Agent → NCC | System metrics at 250ms |
| `agent.config_delta` | NCC → Agent | Incremental config changes |
| `agent.command` | NCC → Agent | Start/stop/restart/update commands |
| `agent.command_result` | Agent → NCC | Command execution result |

---

## 6. Error Codes

| Code | Close Code | Description |
|---|---|---|
| 4001 | 4001 | Authentication failed |
| 4002 | 4002 | Token expired |
| 4003 | 4003 | Permission denied (insufficient role) |
| 4004 | 4004 | Invalid message format |
| 4005 | 4005 | Rate limit exceeded |
| 4006 | 4006 | Channel not found |
| 4007 | 4007 | Command not allowed |
| 4008 | 4008 | Session timeout (idle > 5m) |
| 5000 | 5000 | Internal server error |
| 5001 | 5001 | Server shutting down |

---

## 7. Reconnection Strategy

| Parameter | Value |
|---|---|
| Initial delay | 1 second |
| Backoff multiplier | 2x |
| Max delay | 30 seconds |
| Jitter | ±25% |
| Max attempts | Infinite (for dashboard) / 10 (for transient clients) |

```javascript
// Client-side reconnection (JavaScript)
const reconnectDelays = [1000, 2000, 4000, 8000, 16000, 30000];
let attempt = 0;

ws.onclose = (event) => {
  if (event.code !== 1000) { // Not a clean close
    const delay = reconnectDelays[Math.min(attempt++, reconnectDelays.length - 1)];
    setTimeout(() => connect(), delay + Math.random() * delay * 0.5);
  }
};

ws.onopen = () => { attempt = 0; };
```

---

## 8. Rate Limiting

| Limit | Value |
|---|---|
| Messages per second (client) | 50 |
| Subscriptions per connection | 20 |
| Connections per user | 5 |
| Connections per IP | 20 |
| Command executions per minute | 10 |

---

## 9. Message Size Limits

| Limit | Value |
|---|---|
| Max message size (client → server) | 64 KB |
| Max message size (server → client) | 1 MB |
| Max subscription payload | 5 KB |
| Max command payload | 16 KB |

---

*Document Status: Review*
