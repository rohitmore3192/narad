# API Registry UI Specification

## Overview

The API Registry provides a centralized catalog of all APIs across the managed infrastructure. It supports importing OpenAPI/Swagger specifications, auto-generating documentation, monitoring endpoint health, and visualizing API consumer-provider relationships.

---

## Layout

```
+------------------------------------------------------------------+
|  [Breadcrumb: Dashboard > API Registry]              [+ Import API]|
+------------------------------------------------------------------+
|  Search: [________________]  |  Filters: [Type ▼] [Status ▼]      |
|  View: [Catalog ▦] [List ☰]                                      |
+------------------------------------------------------------------+
|  +---------------------------+  +--------------------------------+ |
|  |                           |  |                                | |
|  |  API Catalog / List       |  |  API Detail Panel              | |
|  |                           |  |                                | |
|  +---------------------------+  +--------------------------------+ |
+------------------------------------------------------------------+
```

### Responsive Behavior

| Breakpoint | Layout |
|---|---|
| >= 960px | Master-detail (35%/65%) |
| < 960px | Full-width list; detail as overlay |
| < 600px | Single column; detail as full page |

---

## API Catalog View

### Card Grid Layout

Each API displayed as a card in a responsive grid (1 card at 320px, 2 at 600px+, 3 at 960px+, 4 at 1280px+).

**Card Structure**:

```
+-----------------------------------+
|  [Icon]  API Name                 |
|  v2.1.0                          |
|                                   |
|  Brief description (2 lines max,  |
|  truncated with ellipsis...)     |
|                                   |
|  Status: ● Healthy                |
|  Type: REST  |  Version: 2.1.0   |
|  Endpoints: 24  |  Consumers: 5   |
|                                   |
|  Avg Latency: 45ms                |
|  Success Rate: 99.97%             |
|                                   |
|  [View Details]  [⋮]             |
+-----------------------------------+
```

**Card States**:

| State | Visual |
|---|---|
| Normal | Default card styling |
| Hover | Slight elevation increase (box-shadow), border color change |
| Selected | Blue border (3px), highlighted background |
| Degraded | Yellow left border accent (4px) |
| Down | Red left border accent (4px), slightly opaque |
| No Spec | Grayed out; "No specification" badge |

### List View (Toggle)

Traditional table view for users who prefer it:

| Column | Width | Sortable |
|---|---|---|
| Status | 40px | Yes |
| Name | 200px | Yes |
| Type | 80px | Yes |
| Version | 80px | Yes |
| Endpoints | 80px | Yes |
| Consumers | 80px | Yes |
| Avg Latency | 90px | Yes |
| Success Rate | 90px | Yes |
| Last Updated | 120px | Yes |
| Owner | 100px | Yes |
| Actions | 80px | No |

Toggle between Catalog and List view persisted to `localStorage`.

---

## OpenAPI / Swagger Import

### Import Entry Points

**Button**: "+ Import API" (top right, always visible)

**Drag & Drop Zone**: Visible in empty state; also accessible from import modal.

### Import Modal

```
+-----------------------------------------------------------+
|  Import API Specification                            [✕]   |
|                                                           |
|  Import Method:                                           |
|  (●) Upload File    ( ) URL Import    ( ) Paste Content   |
|                                                           |
|  +-----------------------------------------------------+ |
|  |                                                      | |
|  |         Drag & Drop your OpenAPI/Swagger file        | |
|  |         or click to browse                           | |
|  |                                                      | |
|  |         Supports: .json, .yaml, .yml                 | |
|  |         Max size: 10 MB                              | |
|  |                                                      | |
|  +-----------------------------------------------------+ |
|                                                           |
|  File selected: api-spec.yaml (248 KB)                    |
|                                                           |
|  Options:                                                 |
|  [✓] Auto-generate documentation                         |
|  [✓] Enable endpoint monitoring                          |
|  [✓] Discover consumers automatically                    |
|  [ ] Set as primary specification for this API           |
|                                                           |
|  API Name (override): [___________________]               |
|  Base URL (override):  [___________________]              |
|  Owner/Team:          [Team Selector ▼]                   |
|  Environment:         [Production ▼]                      |
|  Tags:                [Tag Input________________]          |
|                                                           |
|               [Cancel]              [Import API]          |
+-----------------------------------------------------------+
```

### Import Methods

#### Option 1: Upload File

- Drag-and-drop zone with file type validation
- Click zone opens native file picker (accept: `.json,.yaml,.yml`)
- File preview: name + size after selection
- Client-side validation: Parse file, check it's valid OpenAPI 2.0/3.0/3.1
- If invalid: Show error with specific parse error message and line number

#### Option 2: URL Import

- Text input for publicly accessible URL
- "Fetch & Validate" button makes HEAD then GET request
- Shows a preview of the spec title, version, endpoint count before importing
- Supports authenticated URLs (user provides header/token in expandable section)

#### Option 3: Paste Content

- Large textarea for pasting raw JSON or YAML
- Live validation as user types (debounced 500ms)
- Line numbers in textarea for reference
- Format button (pretty-print JSON/YAML)

### Import Process

1. Client validates specification
2. `POST /api/registry/import` with spec content
3. Server parses, stores, extracts endpoints, sets up monitoring
4. Progress indicator shown for large specs
5. On success: Navigate to imported API detail page
6. On error: Show detailed error message

### Conflict Resolution

If an API with the same name+version already exists:

```
+-----------------------------------------------------------+
|  API Already Exists                                       |
|                                                           |
|  "Payment API v2.1.0" already exists in the registry.     |
|                                                           |
|  Existing: 24 endpoints, last updated 2026-07-10          |
|  New:      26 endpoints (2 added, 0 removed, 3 modified)  |
|                                                           |
|  What would you like to do?                               |
|  (●) Create as new version (v2.2.0) — suggested           |
|  ( ) Overwrite existing version                           |
|  ( ) Merge: add new endpoints, update changed ones         |
|  ( ) Cancel import                                        |
|                                                           |
|                         [Proceed]                          |
+-----------------------------------------------------------+
```

---

## API Detail View

### Header

```
+------------------------------------------------------------------+
|  [← Back to Registry]                                            |
|                                                                   |
|  [Method Icons] Payment API                          v2.1.0       |
|  Status: ● Healthy  |  Type: REST  |  Base: https://api.example.com|
|  Endpoints: 24  |  Consumers: 5  |  Owner: Payments Team          |
|                                                                   |
|  [Test] [Export] [Download Spec] [Edit] [Delete] [⋮ More]        |
+------------------------------------------------------------------+
```

### Tab: Overview

**Summary Cards**:

| Card | Content |
|---|---|
| General Info | Name, version, description, contact email, license, terms of service |
| Base URL | Base path, available environments (Prod, Staging) with URLs |
| Statistics | Total endpoints, deprecated endpoints, spec format (OAS 3.0), spec size |
| Health | Success rate, avg latency, uptime %, last incident |

**Endpoint Summary by Tag** (collapsible accordion):
```
▼ Payments (8 endpoints)
  GET    /api/v2/payments           - List payments
  POST   /api/v2/payments           - Create payment
  GET    /api/v2/payments/{id}      - Get payment by ID
  PUT    /api/v2/payments/{id}      - Update payment
  ...

▼ Refunds (6 endpoints)
  ...

▼ Webhooks (4 endpoints)
  ...
```

Each endpoint row shows: Method badge (GET, POST, PUT, DELETE, PATCH), Path, Summary (1 line), Deprecated badge if applicable.

Click endpoint to expand inline:
- Full description
- Parameters (path, query, header) with types, required flags, descriptions
- Request body schema (collapsed JSON tree)
- Response schemas per status code
- "Try It" button to open interactive console

---

### Tab: Endpoints

Full endpoint management table:

| Column | Description |
|---|---|
| Method | Color-coded HTTP method badge |
| Path | Full endpoint path |
| Summary | Brief description |
| Deprecated | Badge if deprecated |
| Auth Required | Yes/No badge |
| Rate Limit | Requests per second/minute |
| Avg Latency | Current average |
| Success Rate | 24h success rate |
| Last Called | Relative timestamp |
| Actions | View, Test, Edit |

**Filter by**: Tag, Method, Deprecated, Auth Required, Path search.

**Endpoint Detail (expand row or open modal)**:
- Full path with parameters highlighted
- All HTTP methods for this path
- Request/Response schemas (interactive JSON tree viewer)
- Example requests (curl, Python, JavaScript, etc.) — auto-generated
- Response examples
- Links to related documentation

---

### Tab: Monitoring

Endpoint-level monitoring dashboard:

**Overall API Health Gauge** (same style as Dashboard)

**Endpoint Health Table**:

| Endpoint | Status | Latency | Success Rate | Last Checked | Trend |
|---|---|---|---|---|---|
| GET /payments | ● Healthy | 45ms | 99.9% | 2s ago | → Stable |
| POST /payments | ● Healthy | 120ms | 99.7% | 5s ago | ↑ Improving |
| GET /payments/{id} | ⚠ Degraded | 850ms | 95.2% | 8s ago | ↓ Degrading |

**Latency Distribution Chart**:
- Histogram showing P50, P90, P95, P99 latencies per endpoint
- Selectable time range

**Error Breakdown Pie/Donut**:
- 4xx errors, 5xx errors, timeouts, connection errors

**Alert Rules** (configured per endpoint):
- Latency threshold, error rate threshold
- Alert severity, notification channels

---

### Tab: Version History

**Version Timeline**:

```
v2.1.0 (Current) — 2026-07-10 — Payments Team
  • Added GET /payments/stats endpoint
  • Deprecated POST /payments/bulk (replaced by /batch)
  • Fixed response schema for GET /payments/{id}
  [View Full Changelog] [View Spec]

v2.0.0 — 2026-05-15 — Payments Team
  • Breaking: Migrated from /v1 to /v2 base path
  • New authentication scheme (OAuth2)
  [View Full Changelog] [View Spec]

v1.3.1 — 2026-03-01 — Payments Team
  • Bugfix release
  [View Full Changelog] [View Spec]
```

**Diff View**: Select any two versions to see:
- Endpoints added, removed, modified (side-by-side diff)
- Schema changes highlighted
- Parameter changes

---

### Tab: Consumers

**Consumer-Provider Graph**:
- Central node: This API
- Upstream nodes (→): Servers/applications calling this API
- Downstream nodes (←): APIs this API depends on
- Edge labels: Number of calls per hour, latency

**Consumers Table**:

| Consumer | Type | Avg Calls/hr | Avg Latency | Last Active | Status |
|---|---|---|---|---|---|
| web-frontend | Application | 12,500 | 35ms | Active | Healthy |
| mobile-app | Application | 8,200 | 52ms | Active | Healthy |
| billing-service | Service | 1,100 | 88ms | Active | Degraded |
| partner-api | External | 340 | 120ms | Idle | Unknown |

**Add Consumer** button:
- Search and select from application catalog or manually define external consumer
- Creates consumer relationship for tracking

---

## Endpoint Monitoring Dashboard

### Layout

A focused view for operations teams:

```
+------------------------------------------------------------------+
|  [Breadcrumb: API Registry > Payment API > Monitoring]            |
+------------------------------------------------------------------+
|  Time Range: [Last 1h ▼]  |  [Auto Refresh: 30s ▼]               |
+------------------------------------------------------------------+
|  +------------------------+ +------------------------+           |
|  | Overall Success Rate   | | P95 Latency            |           |
|  |      99.97%            | |      145ms             |           |
|  |      ▲ 0.02%           | |      ▼ 12ms            |           |
|  +------------------------+ +------------------------+           |
|  +------------------------------------------------------------+ |
|  | Request Volume (Line Chart)                                 | |
|  | /\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\/\| |
|  +------------------------------------------------------------+ |
|  +------------------------------------------------------------+ |
|  | Latency Percentiles (Multi-line Chart)                      | |
|  | ── P50  ── P95  ── P99  --- SLA Threshold                  | |
|  +------------------------------------------------------------+ |
|  +------------------------------------------------------------+ |
|  | Error Rate by Endpoint (Stacked Bar)                        | |
|  +------------------------------------------------------------+ |
|  +------------------------------------------------------------+ |
|  | Endpoint Status Grid                                        | |
|  | [✓ GET /payments] [✓ POST /payments] [⚠ GET /payments/{id}] | |
|  +------------------------------------------------------------+ |
+------------------------------------------------------------------+
```

**Update**: Real-time via WebSocket, 30s poll fallback.

---

## API Health Status Indicators

### Status Definitions

| Status | Icon | Color | Criteria |
|---|---|---|---|
| Healthy | ✓ | Green | All endpoints responding; latency < threshold; error rate < 1% |
| Degraded | ⚠ | Yellow | Some endpoints slow/erroring; error rate 1-5% |
| Down | ✗ | Red | Multiple endpoints failing; error rate > 5% |
| Unknown | ? | Gray | No monitoring data yet |
| Maintenance | 🛠 | Blue | API in maintenance mode |
| Deprecated | ⏳ | Orange | API marked as deprecated; scheduled for removal |

### Per-Endpoint Status

Same colors applied to individual endpoint health based on:
- Last check result (success/failure)
- Response time vs threshold
- Consecutive failures count

### Status Propagation

- If any endpoint is Down → API status is Down
- If any endpoint is Degraded (and none Down) → API status is Degraded
- If all endpoints Healthy → API status is Healthy

---

## Search and Filter

### API Catalog Search

- Full-text search across: API name, description, tags, base URL, endpoint paths, endpoint summaries
- Debounced (300ms), results update live

### Filters

| Filter | Type |
|---|---|
| API Type | REST, GraphQL, gRPC, SOAP, WebSocket |
| Status | Healthy, Degraded, Down, Unknown, Deprecated |
| Environment | Production, Staging, Development |
| Owner/Team | Dynamic from teams |
| Has OpenAPI Spec | Yes/No |
| Updated In | Last 7d, 30d, 90d, 1yr |

### Endpoint Search (within an API)

- Path search with wildcard support (`/payments/*`)
- Method filter
- Tag filter

---

## Spec Export

- **Download Original**: Returns the original uploaded file
- **Download as OpenAPI 3.1**: Convert/upgrade to latest version
- **Download as Postman Collection**: For import into Postman
- **Download as Insomnia Collection**: For import into Insomnia
- **Generate Client SDK**: Options for languages (TypeScript, Python, Java, Go, C#) — delegates to OpenAPI Generator

---

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `/` | Focus search |
| `Ctrl+I` | Open import modal |
| `e` | Edit selected API |
| `t` | Test selected endpoint |
| `↑` / `↓` | Navigate list |
| `Enter` | Open detail |
| `Escape` | Close detail / clear selection |

---

## Permissions

| Action | super_admin | admin | developer | viewer |
|---|---|---|---|---|
| View registry | ✓ | ✓ | ✓ | ✓ |
| Import API | ✓ | ✓ | ✓ | ✗ |
| Edit API | ✓ | ✓ | ✓ | ✗ |
| Delete API | ✓ | ✓ | ✗ | ✗ |
| Test endpoints | ✓ | ✓ | ✓ | ✗ |
| View monitoring | ✓ | ✓ | ✓ | ✓ |
| Configure monitoring | ✓ | ✓ | ✗ | ✗ |
| Export spec | ✓ | ✓ | ✓ | ✓ |
| Generate SDK | ✓ | ✓ | ✓ | ✗ |

---

## Empty States

| Scenario | Visual |
|---|---|
| No APIs registered | Illustration + "No APIs yet" + "Import your first API" CTA |
| Search returned no results | "No APIs match your search" + clear filter link |
| API has no endpoints | "No endpoints defined in specification" + "Import an OpenAPI spec" |
| No monitoring data | "Monitoring not yet configured" + "Enable monitoring" button |

---

## Accessibility

- OpenAPI spec validation errors announced to screen readers
- Code examples have proper syntax highlighting and are keyboard-selectable
- JSON/YAML viewers support keyboard tree navigation (expand/collapse with Enter, arrow keys)
- All charts have tabular data equivalents
- Drag-and-drop zone has keyboard alternative (file picker button)
