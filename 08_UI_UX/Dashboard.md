# Dashboard UI Specification

## Overview

The Narad Dashboard is the primary landing page after authentication. It provides an at-a-glance operational summary of the entire managed infrastructure, surfacing critical metrics, alerts, and status indicators in a responsive, real-time interface.

---

## Layout Architecture

### Grid System

The dashboard uses a **CSS Grid-based 12-column responsive layout** with the following breakpoints:

| Breakpoint | Min Width | Columns | Gutter | Margin |
|---|---|---|---|---|
| `xs` | 0 | 4 | 16px | 16px |
| `sm` | 600px | 8 | 16px | 24px |
| `md` | 960px | 12 | 24px | 32px |
| `lg` | 1280px | 12 | 24px | 40px |
| `xl` | 1920px | 12 | 24px | auto (max 120px) |

### Widget Canvas

```
+------------------------------------------------------------------+
|  [Header Bar: Logo, Instance Name, User Menu, Theme Toggle]       |
+------------------------------------------------------------------+
|  Row 1                                                            |
| +------------------+ +------------------+ +--------------------+  |
| | System Health    | | Online/Offline   | | Active Connections |  |
| | Score (Gauge)    | | Server Count     | | (KPI w/ sparkline) |  |
| +------------------+ +------------------+ +--------------------+  |
|  Row 2                                                            |
| +--------------------------------+ +----------------------------+ |
| | Avg Latency (Line Chart)       | | CPU / RAM / Disk Gauges  | |
| |                                | | (3 side-by-side minis)   | |
| +--------------------------------+ +----------------------------+ |
|  Row 3                                                            |
| +--------------------------------------------------------------+ |
| | Recent Alerts Table                                           | |
| +--------------------------------------------------------------+ |
|  Row 4                                                            |
| +--------------------------------+ +----------------------------+ |
| | Connection Status Map         | | Traffic Throughput Chart   | |
| +--------------------------------+ +----------------------------+ |
|  Row 5                                                            |
| +--------------------------------------------------------------+ |
| | Incident Timeline                                              | |
| +--------------------------------------------------------------+ |
+------------------------------------------------------------------+
```

### Widget Sizing Rules

| Widget | Default Col Span (md+) | Default Row Height | Resizable | Collapsible |
|---|---|---|---|---|
| System Health Score | 3 | 280px | No | Yes |
| Online/Offline Count | 3 | 280px | No | Yes |
| Active Connections | 3 | 280px | No | Yes |
| Avg Latency Chart | 6 | 320px | Width only | Yes |
| CPU/RAM/Disk Gauges | 6 | 320px | Width only | Yes |
| Recent Alerts Table | 12 | 400px | Height only | Yes |
| Connection Status Map | 6 | 360px | Width only | Yes |
| Traffic Throughput Chart | 6 | 360px | Width only | Yes |
| Incident Timeline | 12 | 350px | Height only | Yes |

### User Customization

- **Drag-and-drop reorder**: Widgets can be rearranged via drag handles in the title bar
- **Resize handles**: Available on widgets marked resizable above
- **Layout persistence**: Layout state saved per-user to backend (`/api/user/layout/dashboard`)
- **Reset layout button**: Restores default layout
- **Fullscreen mode**: Each widget can be expanded to full viewport via expand icon

---

## Widget Specifications

### 1. System Health Score

**Type**: Gauge / Donut Chart

**Data Source**: `GET /api/dashboard/health-score`

**Visual**:
- Semi-circular gauge (180°) with arc segments
- Pointer needle indicating current score
- Large numeric value in center (0-100)
- Labels: "Critical" (0-40), "Degraded" (41-70), "Healthy" (71-100)

**Color Coding**:

| Range | Color | Hex |
|---|---|---|
| 0–40 | Red (Critical) | `#E53935` |
| 41–70 | Yellow/Amber (Degraded) | `#F9A825` |
| 71–100 | Green (Healthy) | `#43A047` |

**Calculation**:
```
Health Score = (0.25 × ServerAvailability%) + (0.20 × AvgResponseTime_Score) + (0.20 × ErrorRate_Score) + (0.15 × CPU_Score) + (0.10 × Memory_Score) + (0.10 × Disk_Score)
```
Each sub-score normalized to 0-100.

**Update Interval**: Push via WebSocket; fallback poll every 5s.

---

### 2. Online / Offline Server Count

**Type**: KPI Card with Count

**Data Source**: `GET /api/dashboard/server-count`

**Visual**:
- Two large numeric counts stacked vertically
- "Online" count in green (`#43A047`), with an up-arrow indicator
- "Offline" count in red (`#E53935`), with a down-arrow indicator
- Total server count in muted text below
- A thin donut ring showing online vs offline ratio

**Interactions**:
- Clicking "Online" count navigates to Server Explorer filtered to online servers
- Clicking "Offline" count navigates to Server Explorer filtered to offline servers

**Update Interval**: Push / 10s poll fallback.

---

### 3. Active Connections

**Type**: KPI Card with Mini Sparkline

**Data Source**: `GET /api/dashboard/active-connections`

**Visual**:
- Large numeric value (current count) centered
- Below: a compact sparkline (last 60 minutes) showing trend
- Percentage change indicator (↑/↓) comparing to 1 hour ago
- Green if trend is stable or improving, amber if slightly degraded, red if sharply declining

**Metrics Shown**:
- Current active TCP connections
- Current active HTTP/HTTPS sessions
- Current active database connections

**Update Interval**: Push / 10s poll fallback.

---

### 4. Average Latency (Line Chart)

**Type**: Time-Series Line Chart

**Data Source**: `GET /api/dashboard/latency-series?range={range}`

**Visual**:
- X-axis: Time (configurable: 15m, 1h, 6h, 24h, 7d)
- Y-axis: Latency in milliseconds (log scale option available)
- Multiple series selectable:
  - P95 latency
  - P50 latency
  - P99 latency
- Threshold overlay lines: Warning (dashed yellow), Critical (dashed red)
- Tooltip on hover showing exact values at that timestamp

**Chart Library**: Apache ECharts or Chart.js with streaming plugin.

**Update Interval**: Push / 30s poll fallback.

---

### 5. CPU / RAM / Disk Gauges

**Type**: Three Mini Radial Gauges (side by side)

**Data Source**: `GET /api/dashboard/resource-gauges`

**Visual**:
- Each gauge: small radial (semi-circle or full circle) dial
- Current percentage in center
- Label below each gauge
- Aggregate values averaged across all managed servers

**Thresholds**:

| Resource | Green | Yellow | Red |
|---|---|---|---|
| CPU | 0-60% | 60-85% | 85-100% |
| RAM | 0-70% | 70-90% | 90-100% |
| Disk | 0-75% | 75-90% | 90-100% |

**Interactions**:
- Click on any gauge to drill down into the Server Explorer sorted by that resource metric.

**Update Interval**: Push / 15s poll fallback.

---

### 6. Recent Alerts Table

**Type**: Sortable, Paginated Table

**Data Source**: `GET /api/alerts?limit=20&sort=-createdAt`

**Columns**:

| Column | Width | Description |
|---|---|---|
| Severity Icon | 48px | Color-coded icon (Critical=red, Warning=yellow, Info=blue) |
| Alert Name | auto | Truncated to 1 line with ellipsis |
| Source | 120px | Server or application name |
| Triggered At | 140px | Relative time (e.g. "5 min ago") with absolute on hover |
| Status | 100px | Badge: Active, Acknowledged, Resolved |
| Actions | 100px | Acknowledge, Dismiss, Details buttons |

**Row Color Coding**: Entire row gets a subtle left-border color matching severity.

**Filters**:
- Severity dropdown (All, Critical, Warning, Info)
- Status dropdown (All, Active, Acknowledged, Resolved)
- Free-text search across alert name and source

**Pagination**: 20 per page; load more on scroll or page controls.

**Update Interval**: Push for new alerts; re-fetch on filter change.

---

### 7. Connection Status Map

**Type**: Geographical or Logical Topology Map

**Data Source**: `GET /api/dashboard/connection-map`

**Visual**:
- If geolocation data available: World/region map with server nodes plotted and connections as animated lines between them
- Fallback: Force-directed graph / logical topology showing nodes and edges colored by status
- Legend showing colors: Green=Online, Yellow=Degraded, Red=Offline, Gray=Unknown

**Interactions**:
- Hover node: Show server name, IP, status, key metrics
- Hover edge: Show source→dest, protocol, latency, throughput
- Click node: Navigate to server detail
- Click edge: Navigate to connection detail
- Zoom/Pan on map

**Update Interval**: Push / 60s poll.

---

### 8. Traffic Throughput Chart

**Type**: Stacked Area or Bar Chart

**Data Source**: `GET /api/dashboard/throughput-series`

**Visual**:
- X-axis: Time (same range options as latency chart)
- Y-axis: Throughput (Mbps or Gbps, auto-scaled)
- Inbound and Outbound traffic as separate series (stacked or overlaid)
- Aggregated across all connections

**Update Interval**: Push / 30s poll.

---

### 9. Incident Timeline

**Type**: Vertical Timeline List

**Data Source**: `GET /api/dashboard/incident-timeline?days=7`

**Visual**:
- Chronological vertical list with connector lines
- Each entry shows:
  - Timestamp (relative + absolute on hover)
  - Incident title
  - Duration (resolved - triggered)
  - Severity badge
  - Brief description (1 line)
  - Affected services count badge
- Click entry to open full incident detail page

**Filters**:
- Time range selector (7d, 14d, 30d, 90d)
- Severity filter
- Resolved/Unresolved toggle

---

## Real-Time Data Refresh Strategy

### Primary: WebSocket

- **Protocol**: WSS (WebSocket Secure) over TLS 1.3
- **Endpoint**: `wss://{host}/ws/dashboard`
- **Authentication**: JWT token sent in connection handshake (`?token={jwt}`)
- **Message Format**: JSON

```json
{
  "type": "metric_update",
  "widget": "system_health",
  "payload": { "score": 87, "status": "healthy" },
  "timestamp": "2026-07-17T10:30:00Z"
}
```

**Message Types**:

| Type | Widget | Frequency |
|---|---|---|
| `health_score_update` | System Health | 5s |
| `server_count_update` | Server Count | On state change only |
| `connection_count_update` | Active Connections | 10s |
| `latency_update` | Avg Latency | 5s |
| `resource_gauge_update` | CPU/RAM/Disk | 15s |
| `alert_new` | Recent Alerts | On new alert |
| `alert_status_update` | Recent Alerts | On status change |
| `connection_map_update` | Connection Map | 60s |
| `throughput_update` | Throughput | 30s |

### Fallback: Polling

If WebSocket connection fails or is unsupported:

1. **Exponential Backoff**: Retry WS at 1s, 2s, 4s, 8s, 16s, then cap at 30s
2. **Degrade to HTTP Polling** after 3 failed WS attempts:
   - `GET /api/dashboard/poll` returns consolidated payload for all widgets
   - Poll interval: 10s default, configurable per deployment
3. **UI Indicator**: Small icon in header bar shows connection mode:
   - Green dot = WebSocket live
   - Yellow dot = Polling fallback
   - Red dot = Disconnected / Error

### Client-Side Optimistic Updates

- When user acknowledges an alert, UI updates immediately, then confirms via API
- On API failure, revert to server state and show error toast

---

## Color Coding System

### Severity / Status Colors

| State | Color Name | Hex | Usage |
|---|---|---|---|
| Healthy / Online / OK | Green 600 | `#43A047` | Status indicators, gauges, badges |
| Degraded / Warning | Amber 700 | `#F9A825` | Gauges, alerts, status indicators |
| Critical / Offline / Error | Red 600 | `#E53935` | Alerts, offline indicators, errors |
| Unknown / No Data | Gray 400 | `#9E9E9E` | Missing data, disconnected |
| Info / Neutral | Blue 600 | `#1E88E5` | Informational alerts |

### Semantic Usage

- **Borders**: Left border on alert table rows uses severity color (4px width)
- **Badges**: Solid background with white text
- **Icons**: Use severity color fill
- **Charts**: Data series use semantic colors matching their meaning
- **Text**: Avoid using color alone to convey information; always pair with an icon or text label (WCAG 2.1 AA compliance)

---

## Theme Support

### Dark Theme (Default)

| Element | Color |
|---|---|
| Background (primary) | `#0D1117` |
| Background (secondary/card) | `#161B22` |
| Background (elevated) | `#1C2333` |
| Text (primary) | `#E6EDF3` |
| Text (secondary) | `#8B949E` |
| Border | `#30363D` |
| Chart grid lines | `#21262D` |

### Light Theme

| Element | Color |
|---|---|
| Background (primary) | `#FFFFFF` |
| Background (secondary/card) | `#F6F8FA` |
| Background (elevated) | `#FFFFFF` |
| Text (primary) | `#24292F` |
| Text (secondary) | `#656D76` |
| Border | `#D0D7DE` |
| Chart grid lines | `#E8ECF0` |

### Implementation

- CSS custom properties (variables) on `:root` and `[data-theme="dark"]` / `[data-theme="light"]`
- Theme toggle in header bar; persisted to `localStorage`
- Chart library themes defined programmatically and swapped on theme change
- All component colors derived from CSS variables — no hardcoded colors in components

---

## User Role-Based Widget Visibility

### Role Definitions

| Role | Permissions |
|---|---|
| `super_admin` | All widgets visible; full CRUD on layout; view all data |
| `admin` | All widgets visible; can customize own layout |
| `operator` | Operational widgets (health, alerts, servers, latency, map, timeline); no throughput |
| `viewer` | Read-only; health score, server count, active connections, latency chart only |
| `auditor` | Read-only; alerts table, incident timeline, connection map only |

### Widget Access Matrix

| Widget | super_admin | admin | operator | viewer | auditor |
|---|---|---|---|---|---|
| System Health Score | ✓ | ✓ | ✓ | ✓ | ✗ |
| Online/Offline Count | ✓ | ✓ | ✓ | ✓ | ✗ |
| Active Connections | ✓ | ✓ | ✓ | ✓ | ✗ |
| Avg Latency Chart | ✓ | ✓ | ✓ | ✓ | ✗ |
| CPU/RAM/Disk Gauges | ✓ | ✓ | ✓ | ✗ | ✗ |
| Recent Alerts Table | ✓ | ✓ | ✓ | ✗ | ✓ |
| Connection Status Map | ✓ | ✓ | ✓ | ✗ | ✓ |
| Traffic Throughput | ✓ | ✓ | ✓ | ✗ | ✗ |
| Incident Timeline | ✓ | ✓ | ✓ | ✗ | ✓ |
| Customize Layout | ✓ | ✓ | ✗ | ✗ | ✗ |

### Enforcement

- **Frontend**: Widgets not permitted are not rendered (not just hidden via CSS)
- **Backend**: API endpoints return 403 for widgets not in user's role scope
- **Layout Save**: Only roles with `customize` permission can persist layout changes

---

## Performance Considerations

- **Lazy loading**: Widgets outside viewport use `IntersectionObserver` to defer data fetching and rendering
- **Memoization**: Widget components memoized with `React.memo` or Vue `computed`; only re-render on data change
- **Data aggregation**: Most metrics are pre-aggregated server-side; dashboard API returns minimal payloads
- **WebSocket batching**: Multiple metric updates batched into a single frame (requestAnimationFrame) to prevent layout thrashing
- **Chart virtualization**: For long time-series data, use data decimation (LTTB algorithm) to render fewer points without visual loss

---

## Error & Empty States

| State | Visual |
|---|---|
| Loading | Skeleton loader matching widget shape (pulsing gray placeholder) |
| Empty (no data) | Centered illustration with "No data available" text and optional "Set up monitoring" CTA |
| Error | Error icon, brief message, and "Retry" button |
| Permission Denied | Lock icon with "You do not have access to this widget" |
| Disconnected | Pulsing red dot on connection indicator; last known data shown with "stale data" watermark |

---

## Accessibility

- All widgets are keyboard-navigable (Tab order follows visual layout)
- Chart data also available as a hidden accessible data table (`role="presentation"` on canvas, table for screen readers)
- Color is never the sole indicator of meaning (icons + text always present)
- Focus indicators visible on all interactive elements (2px outline, 2px offset)
- ARIA labels on all widgets: `aria-label="System Health Score: 87, Healthy"`
- Reduced motion: Disable chart animations and transitions when `prefers-reduced-motion` is set

---

## References

- Chart library: Apache ECharts (preferred) or Chart.js
- Grid system: Custom CSS Grid, or MUI Grid / Tailwind CSS grid
- Real-time: Socket.IO or native WebSocket with `reconnecting-websocket` wrapper
- State management: React Query / TanStack Query for server state; Zustand/Pinia for UI state
