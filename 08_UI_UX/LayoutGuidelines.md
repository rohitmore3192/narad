# Layout Guidelines — Narad Application Shell

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Layout Guidelines |
| **Version** | v1.0.0 |
| **Status** | Review |
| **Owner** | UX Lead |
| **Last Updated** | 2026-07-18 |
| **Classification** | Internal - Confidential |

---

## 1. Application Shell Overview

The Narad application shell provides the persistent outer frame within which all content views render. It consists of four primary zones:

```
+------------------------------------------------------------------+
|  ZONE 1: TOP HEADER BAR (56px fixed)                              |
|  [= Logo] [Instance Name]              [Notifications] [User Menu] |
+------------------------------------------------------------------+
|  ZONE 2    |  ZONE 3: CONTENT AREA                                |
|  SIDEBAR   |                                                      |
|  (280px)   |  [Breadcrumb: Home > Current Page]                   |
|             |                                                      |
|  Dashboard |  +--------------------------------------------------+ |
|  Server    |  |                                                  | |
|  Explorer  |  |  Page Content                                    | |
|  Software  |  |  (scrollable)                                    | |
|  Registry  |  |                                                  | |
|  API       |  |                                                  | |
|  Registry  |  |                                                  | |
|  Connection|  |                                                  | |
|  Manager   |  +--------------------------------------------------+ |
|  Monitoring|                                                      |
|  Logs      |                                                      |
|  Alerts    |                                                      |
|  RCA       |                                                      |
|  Docs/KB   |                                                      |
|  Settings  |                                                      |
|             |                                                      |
+------------+------------------------------------------------------+
|  ZONE 4: STATUS BAR (24px, optional, collapsed by default)        |
|  [Connection: Live]  [Agents: 42 Online]  [Narad v1.0.0]         |
+------------------------------------------------------------------+
```

---

## 2. Zone 1: Top Header Bar

### 2.1 Specifications

| Property | Value |
|---|---|
| **Height** | `56px` |
| **Background (light)** | `--color-neutral-0` |
| **Background (dark)** | `--bg-page` |
| **Border bottom** | `1px solid var(--border-default)` |
| **Position** | Fixed, top 0, full width, z-index `--z-fixed` |
| **Padding X** | `--space-4` (16px) |

### 2.2 Header Elements (Left to Right)

| # | Element | Specs | Behavior |
|---|---|---|---|
| 1 | **Sidebar Toggle** | 40px icon button, hamburger icon | Toggles sidebar between expanded (280px) and collapsed (64px) states |
| 2 | **Logo** | 32px x 32px SVG, Narad brand mark | Links to Dashboard |
| 3 | **Instance Name** | `--text-sm`, `font-weight-medium` | Displays current instance name from settings |
| 4 | **Spacer** | Flex grow | Pushes right-side items |
| 5 | **Quick Actions (Ctrl+K)** | 40px icon button, search/magnifying glass | Opens command palette |
| 6 | **Notifications** | 40px icon button, bell icon, badge count | Dropdown: recent 5 alerts with "View All" link |
| 7 | **Theme Toggle** | 40px icon button, sun/moon icon | Cycles light/dark/system theme |
| 8 | **User Menu** | 40px avatar (initials or photo) + chevron | Dropdown: Profile, Settings, Help, Logout |

### 2.3 Mobile Header (< 960px)

| Element | Adaptation |
|---|---|
| Instance Name | Hidden; logo only |
| Quick Actions | Hidden (available via sidebar hamburger) |
| Notifications | Retained |
| Theme Toggle | Hidden (available in user menu) |
| User Menu | Retained (avatar only, no name) |

---

## 3. Zone 2: Sidebar Navigation

### 3.1 Specifications

| Property | Value |
|---|---|
| **Width (expanded)** | `--sidebar-width: 280px` |
| **Width (collapsed)** | `--sidebar-collapsed-width: 64px` |
| **Position** | Fixed, top 56px, bottom 0, left 0 |
| **Background** | `--bg-surface` (light) / `--bg-elevated` (dark) |
| **Border right** | `1px solid var(--border-default)` |
| **Transition** | Width: 200ms `--ease-default` |
| **Overflow Y** | Auto (scroll) |
| **Z-index** | `--z-sticky` |

### 3.2 Navigation Structure

```
+------------------------------------+
| NAVIGATION                          |
|                                     |
| +--------------------------------+ |
| | 🏠  Dashboard                  | |
| +--------------------------------+ |
|                                     |
| +-- INFRASTRUCTURE ----------------+ |
| | 🖥️  Server Explorer             | |
| | 📦  Software Registry           | |
| +---------------------------------+ |
|                                     |
| +-- CONNECTIVITY ------------------+ |
| | 🔗  Connection Manager           | |
| | 🔀  Routing                     | |
| | 🔒  Tunnel Manager              | |
| +---------------------------------+ |
|                                     |
| +-- SERVICE ECOSYSTEM -------------+ |
| | 📋  API Registry                 | |
| | 🔍  Service Discovery            | |
| | 🗺️  Topology                     | |
| +---------------------------------+ |
|                                     |
| +-- OBSERVABILITY -----------------+ |
| | 📊  Monitoring Dashboard         | |
| | 📝  Log Viewer                   | |
| | 🔔  Alerts                       | |
| | 🔬  RCA Reports                  | |
| +---------------------------------+ |
|                                     |
| +-- KNOWLEDGE ---------------------+ |
| | 📚  Documentation                | |
| | 💡  Knowledge Base               | |
| | 🤖  AI Assistant                 | |
| +---------------------------------+ |
|                                     |
| +-- ADMINISTRATION ----------------+ |
| | ⚙️  Settings                     | |
| | 👥  User Management              | |
| | 🏢  Organizations & Sites        | |
| +---------------------------------+ |
+------------------------------------+
| USER PROFILE (bottom)               |
| +--------------------------------+ |
| | [Avatar]  User Name             | |
| |           user@algoiq.com       | |
| +--------------------------------+ |
+------------------------------------+
```

### 3.3 Navigation Item States

| State | Visual | Description |
|---|---|---|
| **Default** | Icon (20px, neutral-500) + Label (text-sm, neutral-600) | Normal, not active |
| **Hover** | Background: `--bg-hover` (4% overlay) | Cursor pointer; 150ms transition |
| **Active** | Icon (20px, primary-500) + Label (text-sm, primary-700, semi-bold); Left border: 3px primary-500; Background: primary-50 (light) / primary-800 (dark) | Current page |
| **Expanded (group)** | Chevron icon rotates 90°; sub-items animate in | Sub-items indented 20px |
| **Disabled** | Opacity 0.4; `cursor: not-allowed` | Feature not available |

### 3.4 Navigation Item Anatomy

```
Expanded State (280px):
+----------------------------------------------+
| [border] [icon(20px)]  Label      [badge] [>] |
+----------------------------------------------+
  3px       8px gap         flex grow

Collapsed State (64px):
+----------+
| [border] |
|          |
| [icon]   |  <-- centered, 24px icon
|          |
+----------+
  Tooltip on hover shows label and badge
```

### 3.5 Collapsed Sidebar Behavior

When sidebar is collapsed (64px):
- Only icons visible
- Hovering an icon shows a tooltip with the full label
- Clicking a group category opens a fly-out submenu to the right
- Active item indicated by left border + icon color change
- User profile at bottom collapses to avatar only; hover shows card with details + logout

### 3.6 Mobile Sidebar (< 960px)

- Sidebar hidden by default
- Hamburger menu in header toggles a full-screen overlay/drawer
- Drawer slides in from left (300ms, `--ease-out`)
- Backdrop: semi-transparent black overlay behind drawer
- Close method: X button in drawer header, backdrop tap, swipe-left gesture
- Drawer renders in full expanded state (no collapsed mode on mobile)
- Body scroll locked while drawer is open
- Selecting a navigation item auto-closes the drawer

---

## 4. Zone 3: Content Area

### 4.1 Specifications

| Property | Value |
|---|---|
| **Margin left** | `280px` (sidebar expanded) / `64px` (sidebar collapsed) / `0` (mobile) |
| **Margin top** | `56px` (header height) |
| **Padding** | `--page-padding-x: 24px`, `--page-padding-y: 32px` |
| **Max width** | `--content-max-width: 1280px` |
| **Background** | `--bg-page` |
| **Min height** | `calc(100vh - 56px)` |

### 4.2 Content Area Structure

Each page within the content area follows this structure:

```
+------------------------------------------------------------------+
|  BREADCRUMB BAR                                                    |
|  Dashboard > Server Explorer > web-prod-01                         |
+------------------------------------------------------------------+
|  PAGE HEADER                                                       |
|  Title                         [Primary Action] [Secondary Action]  |
|  Description / subtitle                                            |
+------------------------------------------------------------------+
|  TOOLBAR (optional)                                                |
|  [Search] [Filters] [View Toggle] [Bulk Actions]                  |
+------------------------------------------------------------------+
|  PAGE CONTENT                                                      |
|                                                                    |
|  Main content area — tables, forms, charts, cards, etc.           |
|  Scrollable if content exceeds viewport height                    |
|                                                                    |
+------------------------------------------------------------------+
```

### 4.3 Breadcrumb Bar

| Property | Value |
|---|---|
| **Height** | `40px` |
| **Font** | `--text-sm` |
| **Separator** | `/` or chevron icon, neutral-400 |
| **Current page** | Semi-bold, not clickable |
| **Intermediate pages** | Secondary text color, clickable with hover underline |
| **Truncation** | Collapse middle items to `...` dropdown when breadcrumb exceeds available width |

### 4.4 Page Header

| Property | Value |
|---|---|
| **Margin bottom** | `--space-6` (24px) |
| **Title font** | `--text-2xl` (24px), `font-weight-semibold` |
| **Description** | `--text-sm`, `--text-secondary`, below title |
| **Actions** | Aligned right; primary button (filled) rightmost, secondary (outlined) to its left |

### 4.5 Scroll Behavior

- Content area scrolls independently from the sidebar
- Header bar remains fixed at top
- Sidebar scrolls independently if nav items exceed viewport
- Breadcrumb and page header do not scroll (part of content flow, not sticky)

---

## 5. Page Layout Patterns

### 5.1 Full-Width Table

Used for: Server Explorer, Connection Manager, Alert List, Log Viewer

```
+------------------------------------------------------------------+
|  BREADCRUMB                                                        |
+------------------------------------------------------------------+
|  PAGE HEADER + ACTIONS                                             |
+------------------------------------------------------------------+
|  TOOLBAR: [Search] [Filters] [View] [Bulk Actions] [Export]       |
+------------------------------------------------------------------+
|                                                                    |
|  TABLE (full width, scrollable vertically)                         |
|  - Sticky header                                                  |
|  - Sortable columns                                               |
|  - Row click navigates to detail                                  |
|                                                                    |
+------------------------------------------------------------------+
|  PAGINATION / INFINITE SCROLL                                     |
+------------------------------------------------------------------+
```

### 5.2 Master-Detail

Used for: Server Detail, API Detail, Connection Detail, User Detail

```
+------------------------------------------------------------------+
|  BREADCRUMB                                                        |
+------------------------------------------------------------------+
|                                                                    |
|  +---------------------+  +--------------------------------------+ |
|  | MASTER PANEL       |  | DETAIL PANEL                         | |
|  | (35-40% width)     |  | (60-65% width)                      | |
|  |                     |  |                                      | |
|  | List of items       |  | Tabs: Overview | Hardware | Software | |
|  | with search/filter  |  | Connections | Monitoring | Logs     | |
|  |                     |  |                                      | |
|  | [Item 1]           |  | Tab content renders here             | |
|  | [Item 2] (active)  |  |                                      | |
|  | [Item 3]           |  |                                      | |
|  | ...                 |  |                                      | |
|  |                     |  |                                      | |
|  +---------------------+  +--------------------------------------+ |
+------------------------------------------------------------------+
```

### 5.3 Form/Wizard

Used for: Add Server Wizard, Connection Wizard, Settings

```
+------------------------------------------------------------------+
|  BREADCRUMB                                                        |
+------------------------------------------------------------------+
|  PAGE HEADER                                                       |
+------------------------------------------------------------------+
|                                                                    |
|  +-- STEPPER (optional, for wizards) --+                          |
|  | Step 1 > Step 2 > Step 3 > Review   |                          |
|  +--------------------------------------+                          |
|                                                                    |
|  +---------------------------------------------------------------+ |
|  |                                                               | |
|  |  FORM CONTENT (centered, max-width: 720px)                    | |
|  |                                                               | |
|  |  Field groups with labels, inputs, validation messages        | |
|  |                                                               | |
|  +---------------------------------------------------------------+ |
|                                                                    |
|  +-- FORM FOOTER (sticky bottom) --+                              |
|  | [Cancel]  [Back]  [Next/Save]   |                              |
|  +----------------------------------+                              |
+------------------------------------------------------------------+
```

### 5.4 Dashboard (Grid of Widgets)

Used for: Main Dashboard, Monitoring Dashboard, RCA Dashboard

```
+------------------------------------------------------------------+
|  PAGE HEADER + Timeframe Selector                                  |
+------------------------------------------------------------------+
|  +------------------+ +------------------+ +--------------------+  |
|  | Widget 1 (col 3)  | | Widget 2 (col 3) | | Widget 3 (col 6)   | |
|  +------------------+ +------------------+ +--------------------+  |
|  +--------------------------------+ +----------------------------+ |
|  | Widget 4 (col 6)               | | Widget 5 (col 6)           | |
|  +--------------------------------+ +----------------------------+ |
|  +--------------------------------------------------------------+ |
|  | Widget 6 (col 12)                                              | |
|  +--------------------------------------------------------------+ |
+------------------------------------------------------------------+
```

### 5.5 Two-Column Settings

Used for: Settings pages with navigation sidebar

```
+------------------------------------------------------------------+
|  BREADCRUMB                                                        |
+------------------------------------------------------------------+
|  +---------------------+ +--------------------------------------+  |
|  | Settings Nav        | | Content Panel                        |  |
|  | (240px)             | |                                      |  |
|  |                     | | Section heading                      |  |
|  | ⚙ General          | | Field 1: [_________]                 |  |
|  | 🔒 Security        | | Field 2: [_________]                 |  |
|  | 🔔 Notifications   | | ...                                  |  |
|  | 📊 Monitoring      | |                                      |  |
|  | 🔗 Integrations    | | [Save Changes]  [Reset]              |  |
|  | 💾 Backup          | |                                      |  |
|  | 📋 Audit Log       | |                                      |  |
|  +---------------------+ +--------------------------------------+  |
+------------------------------------------------------------------+
```

---

## 6. Responsive Design Rules

### 6.1 Breakpoint Definitions

| Breakpoint | Min Width | Layout Changes |
|---|---|---|
| `xs` | `0px` (mobile-first) | Stacked single-column; sidebar as overlay; hamburger menu |
| `sm` | `600px` | Cards in 2-column grid; tables show reduced columns |
| `md` | `960px` | Sidebar visible (collapsible); master-detail side-by-side; full tables |
| `lg` | `1280px` | Full layout with all features; sidebar expanded by default |
| `xl` | `1920px` | Wider content area; additional dashboard columns |

### 6.2 Responsive Adaptation Summary

| Element | xs (<600px) | sm (600-960px) | md (960-1280px) | lg+ (>1280px) |
|---|---|---|---|---|
| **Sidebar** | Overlay drawer, hamburger toggle | Overlay or persistent collapsed (64px) | Persistent, collapsed default | Persistent, expanded default |
| **Header** | Logo + hamburger + notifications + avatar | Logo + hamburger + notifications + avatar + theme | Full header (all elements) | Full header |
| **Content** | Full width, 16px padding | Full width, 24px padding | Sidebar offset, 24px padding | Sidebar offset, 32px padding |
| **Tables** | Card list (each row as card) | Horizontal scroll table | Full table, fewer columns | Full table, all columns |
| **Master-Detail** | Single column, detail as new page | Stacked, detail as overlay | Side-by-side (40/60) | Side-by-side (35/65) |
| **Dashboard Widgets** | 1 column | 2 columns | 3 columns | 4 columns |
| **Forms** | Full width | Full width | Centered 720px max | Centered 720px max |

### 6.3 Touch Target Guidelines

| Element | Minimum Size | Recommended |
|---|---|---|
| Buttons | 44px x 44px | 44px height |
| Icon buttons | 40px x 40px | 44px x 44px |
| Checkbox/Radio | 44px x 44px (hit area) | 18px visual + padding |
| Table row click target | 44px height | 48px height |
| Dropdown items | 40px height | 44px height |
| Spacing between touch targets | 8px minimum | 12px |

---

## 7. Empty States

### 7.1 Pattern

Each page/module without data shows a consistent empty state:

```
+------------------------------------------------------------+
|                                                            |
|                    [Illustration 120px]                     |
|                                                            |
|                 No servers registered yet                   |
|         Register your first server to get started          |
|                                                            |
|              [Register Server]  [Learn More]               |
|                                                            |
+------------------------------------------------------------+
```

### 7.2 Empty State Matrix

| Page | Title | Description | Primary Action | Secondary Action |
|---|---|---|---|---|
| **Dashboard** | Welcome to Narad | Complete the setup to see your system health | Set Up Instance | View Quick Start Guide |
| **Server Explorer** | No servers registered | Register your first server to begin monitoring | Register Server | Deploy Agent |
| **Software Registry** | No software detected | Deploy Narad Agent on your servers to auto-discover software | Deploy Agent | Import Manually |
| **API Registry** | No APIs registered | Import an OpenAPI spec or register an API manually | Import API Spec | Register API |
| **Connection Manager** | No connections defined | Create your first connection to monitor service communication | New Connection | Use Template |
| **Alert Dashboard** | No alerts | Everything is running smoothly. Alerts will appear here when issues are detected. | Configure Alert Rules | View Health Dashboard |
| **Log Viewer** | No logs ingested | Deploy agents to start collecting logs | Deploy Agent | Configure Log Sources |
| **RCA Reports** | No incidents analyzed | RCA reports are generated after incidents are resolved | View Incidents | Configure RCA Settings |
| **Documentation** | No documentation pages | Create your first documentation page | Create Page | Import from Markdown |

---

## 8. Loading States

### 8.1 Skeleton Screens

Instead of spinners for page loads, use skeleton placeholders:

| Content Type | Skeleton Pattern |
|---|---|
| **Table** | 5 rows of grey bars (varying widths per "column") with pulsing animation |
| **Card** | Grey rectangle matching card dimensions with pulsing |
| **Dashboard widget** | Grey rectangle matching widget shape with pulsing |
| **Form** | Grey bars matching field label + input dimensions |
| **Detail panel** | Grey bars matching content blocks (title, metadata, description) |
| **Chart** | Grey rectangle matching chart dimensions with subtle center spinner |
| **List** | 3-5 rows of grey circular avatar + 2-3 grey text lines |

### 8.2 Loading Indicators

| Context | Indicator |
|---|---|
| **Inline button action** | Button spinner + disabled state (200ms delay before showing) |
| **Page navigation** | Top progress bar (4px, primary-500, 200ms animation) |
| **Data refresh** | Subtle pulsing dot in toolbar area |
| **WebSocket reconnecting** | Yellow pulsing dot in status bar |
| **File upload** | Progress bar with percentage |
| **API call > 500ms** | Skeleton transition to content |

---

## 9. Error States

### 9.1 Page-Level Errors

```
+------------------------------------------------------------+
|                                                            |
|                    [Error Icon 64px]                        |
|                                                            |
|                 Something went wrong                        |
|       We couldn't load this page. Please try again.        |
|                                                            |
|                  [Retry]  [Go to Dashboard]                 |
|                                                            |
+------------------------------------------------------------+
```

### 9.2 Error Types

| Error | Header Message | Description | Actions |
|---|---|---|---|
| **404 Not Found** | Page not found | The page you're looking for doesn't exist or has been moved. | Go to Dashboard, Search |
| **403 Forbidden** | Access denied | You don't have permission to view this page. | Request Access, Go to Dashboard |
| **500 Server Error** | Internal server error | Something went wrong on our end. Our team has been notified. | Retry, Report Issue |
| **Network Error** | Connection lost | Unable to reach the Narad server. Check your network connection. | Retry, Run Diagnostics |
| **Timeout** | Request timed out | The server took too long to respond. | Retry, Increase Timeout |
| **Data Error** | Data could not be loaded | The requested data is temporarily unavailable. | Retry, Try Different Filters |

---

## 10. Zone 4: Status Bar

### 10.1 Specifications

| Property | Value |
|---|---|
| **Height** | `24px` (collapses to 0 when hidden) |
| **Position** | Fixed, bottom 0, left sidebar-width, right 0 |
| **Background** | `--bg-surface` |
| **Border top** | `1px solid var(--border-default)` |
| **Font** | `--text-xs`, `--text-secondary` |
| **Padding X** | `--space-4` |
| **Visible** | Togglable via Settings > General > Show Status Bar |

### 10.2 Status Bar Items

| # | Item | Description |
|---|---|---|
| 1 | Connection Status | Green dot + "Live" (WebSocket) / Yellow dot + "Polling" / Red dot + "Disconnected" |
| 2 | Agent Count | "42/42 Agents Online" |
| 3 | Server Count | "128 Servers, 4 Offline" |
| 4 | Version | "Narad v1.0.0" |
| 5 | Last Updated | "Last refreshed: 2s ago" |

---

## 11. Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `Ctrl+K` | Open Command Palette |
| `Ctrl+/` | Show keyboard shortcuts help |
| `Ctrl+[` | Toggle sidebar |
| `Ctrl+Shift+F` | Search (context-aware: servers, APIs, docs) |
| `Ctrl+Enter` | Submit current form |
| `Escape` | Close modal/drawer/dropdown; cancel editing |
| `Tab` | Move to next interactive element |
| `Shift+Tab` | Move to previous interactive element |
| `?` | Show help (when not in input field) |

---

## 12. CSS Implementation Reference

```css
/* Application Shell Layout */
.app-shell {
  display: flex;
  min-height: 100vh;
}

.app-header {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: var(--header-height);
  z-index: var(--z-fixed);
  display: flex;
  align-items: center;
  padding: 0 var(--space-4);
  background: var(--bg-surface);
  border-bottom: 1px solid var(--border-default);
}

.app-sidebar {
  position: fixed;
  top: var(--header-height);
  left: 0;
  bottom: 0;
  width: var(--sidebar-width);
  z-index: var(--z-sticky);
  background: var(--bg-surface);
  border-right: 1px solid var(--border-default);
  overflow-y: auto;
  transition: width var(--duration-normal) var(--ease-default);
}

.app-sidebar.collapsed {
  width: var(--sidebar-collapsed-width);
}

.app-content {
  margin-left: var(--sidebar-width);
  margin-top: var(--header-height);
  padding: var(--page-padding-y) var(--page-padding-x);
  max-width: var(--content-max-width);
  min-height: calc(100vh - var(--header-height));
  background: var(--bg-page);
  transition: margin-left var(--duration-normal) var(--ease-default);
}

.app-sidebar.collapsed ~ .app-content {
  margin-left: var(--sidebar-collapsed-width);
}

@media (max-width: 959px) {
  .app-sidebar {
    transform: translateX(-100%);
    transition: transform var(--duration-normal) var(--ease-default);
  }

  .app-sidebar.open {
    transform: translateX(0);
  }

  .app-content {
    margin-left: 0;
  }

  .app-sidebar.collapsed ~ .app-content {
    margin-left: 0;
  }
}
```

---

*Document Status: Review*
*Next Review: 2026-08-01*
