# Narad API Catalog

## Document Information

| Field | Value |
|---|---|
| Document Type | API Catalog |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

This document catalogs all APIs exposed by the Narad platform, organized by domain module. Each API entry includes the endpoint pattern, HTTP method, authentication requirement, rate limit, and a brief description.

---

## 2. API Summary

| Domain | Endpoints | Protocol | Auth |
|---|---|---|---|
| Authentication | 6 | REST | Public (login) / Bearer |
| Server Registry | 10 | REST | Bearer |
| Software Registry | 8 | REST | Bearer |
| Service Registry | 7 | REST | Bearer |
| API Registry | 9 | REST | Bearer |
| Connection Manager | 10 | REST | Bearer |
| Tunnel Manager | 5 | REST | Bearer |
| Health & Monitoring | 8 | REST | Bearer |
| Alerts | 10 | REST | Bearer |
| RCA | 6 | REST | Bearer |
| Documentation / KB | 9 | REST | Bearer |
| Settings | 5 | REST | Bearer |
| Dashboard | 4 | REST + WebSocket | Bearer |
| Agent Control | 3 | gRPC | mTLS |
| Topology | 2 | REST + WebSocket | Bearer |
| **Total** | **102** | | |

---

## 3. Authentication API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/login` | None | 10/min | User login, returns JWT access + refresh tokens |
| `POST` | `/api/v1/auth/logout` | Bearer | 30/min | Invalidate current session |
| `POST` | `/api/v1/auth/refresh` | Bearer (refresh) | 10/min | Refresh expired access token |
| `GET` | `/api/v1/auth/validate` | Bearer | 100/min | Validate token, return user info |
| `POST` | `/api/v1/auth/mfa/setup` | Bearer | 5/min | Set up MFA (TOTP) |
| `POST` | `/api/v1/auth/mfa/verify` | Bearer | 5/min | Verify MFA code during login |

---

## 4. Server Registry API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/servers` | Bearer | 100/min | List servers (paginated, filterable) |
| `POST` | `/api/v1/servers` | Bearer | 20/min | Register a new server |
| `GET` | `/api/v1/servers/{id}` | Bearer | 100/min | Get server details |
| `PUT` | `/api/v1/servers/{id}` | Bearer | 20/min | Full update server |
| `PATCH` | `/api/v1/servers/{id}` | Bearer | 20/min | Partial update server |
| `DELETE` | `/api/v1/servers/{id}` | Bearer | 5/min | Soft-delete server |
| `POST` | `/api/v1/servers/bulk-import` | Bearer | 5/min | Bulk import via CSV/JSON |
| `GET` | `/api/v1/servers/{id}/hardware` | Bearer | 100/min | Get hardware inventory |
| `GET` | `/api/v1/servers/{id}/software` | Bearer | 100/min | List software on server |
| `GET` | `/api/v1/servers/{id}/health` | Bearer | 100/min | Get server health status |

---

## 5. Software Registry API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/software` | Bearer | 100/min | List software entries |
| `POST` | `/api/v1/software` | Bearer | 20/min | Register software |
| `GET` | `/api/v1/software/{id}` | Bearer | 100/min | Get software details |
| `PUT` | `/api/v1/software/{id}` | Bearer | 20/min | Full update |
| `PATCH` | `/api/v1/software/{id}` | Bearer | 20/min | Partial update |
| `DELETE` | `/api/v1/software/{id}` | Bearer | 5/min | Remove software |
| `GET` | `/api/v1/software/{id}/versions` | Bearer | 100/min | Version history |
| `POST` | `/api/v1/software/{id}/health-check` | Bearer | 10/min | Trigger health check |

---

## 6. API Registry API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/apis` | Bearer | 100/min | List APIs |
| `POST` | `/api/v1/apis` | Bearer | 20/min | Register API |
| `GET` | `/api/v1/apis/{id}` | Bearer | 100/min | API details |
| `PUT` | `/api/v1/apis/{id}` | Bearer | 20/min | Full update |
| `PATCH` | `/api/v1/apis/{id}` | Bearer | 20/min | Partial update |
| `DELETE` | `/api/v1/apis/{id}` | Bearer | 5/min | Remove API |
| `POST` | `/api/v1/apis/import` | Bearer | 10/min | Import OpenAPI/Swagger spec |
| `GET` | `/api/v1/apis/{id}/export` | Bearer | 20/min | Export as OpenAPI 3.1 |
| `GET` | `/api/v1/apis/{id}/versions` | Bearer | 100/min | Version history |

---

## 7. Connection Manager API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/connections` | Bearer | 100/min | List connections |
| `POST` | `/api/v1/connections` | Bearer | 20/min | Create connection |
| `GET` | `/api/v1/connections/{id}` | Bearer | 100/min | Connection details |
| `PUT` | `/api/v1/connections/{id}` | Bearer | 20/min | Full update |
| `PATCH` | `/api/v1/connections/{id}` | Bearer | 20/min | Partial update |
| `DELETE` | `/api/v1/connections/{id}` | Bearer | 5/min | Remove connection |
| `POST` | `/api/v1/connections/{id}/test` | Bearer | 10/min | Test connection health |
| `POST` | `/api/v1/connections/{id}/enable` | Bearer | 10/min | Enable connection |
| `POST` | `/api/v1/connections/{id}/disable` | Bearer | 10/min | Disable connection |
| `GET` | `/api/v1/connections/templates` | Bearer | 50/min | List connection templates |

---

## 8. Alerts API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/alerts` | Bearer | 100/min | List alerts |
| `GET` | `/api/v1/alerts/{id}` | Bearer | 100/min | Alert details |
| `POST` | `/api/v1/alerts/{id}/acknowledge` | Bearer | 20/min | Acknowledge alert |
| `POST` | `/api/v1/alerts/{id}/resolve` | Bearer | 20/min | Resolve alert |
| `GET` | `/api/v1/alerts/rules` | Bearer | 50/min | List alert rules |
| `POST` | `/api/v1/alerts/rules` | Bearer | 10/min | Create alert rule |
| `PUT` | `/api/v1/alerts/rules/{id}` | Bearer | 10/min | Update alert rule |
| `DELETE` | `/api/v1/alerts/rules/{id}` | Bearer | 5/min | Delete alert rule |
| `GET` | `/api/v1/alerts/channels` | Bearer | 50/min | List notification channels |
| `POST` | `/api/v1/alerts/channels` | Bearer | 10/min | Configure notification channel |

---

## 9. Health & Monitoring API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/health` | None | Unlimited | Platform health (no auth) |
| `GET` | `/api/v1/monitoring/servers/{id}/metrics` | Bearer | 100/min | Server metrics time-series |
| `GET` | `/api/v1/monitoring/apis/{id}/metrics` | Bearer | 100/min | API endpoint metrics |
| `GET` | `/api/v1/monitoring/dashboard/summary` | Bearer | 30/min | Dashboard summary data |
| `GET` | `/api/v1/monitoring/slos` | Bearer | 30/min | SLO status for all services |
| `GET` | `/api/v1/logs/search` | Bearer | 30/min | Search logs |
| `GET` | `/api/v1/audit/logs` | Bearer | 30/min | Audit trail |
| `GET` | `/api/v1/audit/changes/{entity_type}/{id}` | Bearer | 50/min | Change history |

---

## 10. Dashboard API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/dashboard/health-score` | Bearer | 30/min | System health score |
| `GET` | `/api/v1/dashboard/server-count` | Bearer | 30/min | Online/offline counts |
| `GET` | `/api/v1/dashboard/active-connections` | Bearer | 30/min | Active connection stats |
| `GET` | `/api/v1/dashboard/latency-series` | Bearer | 30/min | Latency time-series |

---

## 11. Topology API

| Method | Endpoint | Auth | Rate | Description |
|---|---|---|---|---|
| `GET` | `/api/v1/topology/graph` | Bearer | 20/min | Full topology graph data |
| `WS` | `wss://{host}/ws/topology` | Bearer | — | Real-time topology updates |

---

## 12. Agent gRPC API

| Service | RPC | Stream | Auth | Description |
|---|---|---|---|---|
| `AgentService` | `RegisterAgent` | Unary | mTLS | Register agent with NCC |
| `AgentService` | `HeartbeatStream` | Bidirectional | mTLS | 250ms heartbeat + config deltas |
| `AgentService` | `RequestTunnel` | Unary | mTLS | Request tunnel to peer agent |

---

## 13. Common Patterns

### 13.1 Pagination

```
GET /api/v1/servers?page=1&page_size=20

Response:
{
  "data": [ ... ],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 150,
    "total_pages": 8
  }
}
```

### 13.2 Filtering

```
GET /api/v1/servers?environment=production&status=online&tags=frontend
```

### 13.3 Sorting

```
GET /api/v1/servers?sort=name&order=asc
GET /api/v1/alerts?sort=severity,created_at&order=desc
```

### 13.4 Error Format

```json
{
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "Server with id 'abc-123' not found",
    "details": { "resource": "server", "id": "abc-123" }
  }
}
```

### 13.5 Success Format

```json
{
  "data": { /* single resource or null for DELETE */ },
  "meta": { /* pagination, timing, etc. */ }
}
```

---

*Document Status: Review*
