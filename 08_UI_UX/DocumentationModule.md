# Documentation Module UI Specification

## Overview

The Documentation Module provides a centralized knowledge base for all managed infrastructure. It combines manually authored documentation with auto-generated API reference docs, supports full-text search, versioning, and export capabilities.

---

## Layout

```
+------------------------------------------------------------------+
|  [Breadcrumb: Dashboard > Documentation]            [+ New Page]  |
+------------------------------------------------------------------+
|  +-----------+ +----------------------------------------------+  |
|  |           | |                                              |  |
|  | Doc Tree  | |  Content Area                                |  |
|  | Browser   | |  (Markdown Renderer)                        |  |
|  |           | |                                              |  |
|  |  ▸ Getting| |  # Welcome to Narad                          |  |
|  |    Started| |                                              |  |
|  |  ▸ Admin  | |  Lorem ipsum dolor sit amet...              |  |
|  |    Guide  | |                                              |  |
|  |  ▾ API    | |  ```python                                   |  |
|  |    Ref    | |  def example():                              |  |
|  |    ├ Pay-| |      pass                                     |  |
|  |    │ ments| |  ```                                         |  |
|  |    ├ Users| |                                              |  |
|  |    └ Auth | |  [Edit] [History] [Export PDF]              |  |
|  |  ▸ Run-   | |                                              |  |
|  |    books   | |                                              |  |
|  |           | |                                              |  |
|  +-----------+ +----------------------------------------------+  |
+------------------------------------------------------------------+
```

### Responsive Behavior

| Breakpoint | Layout |
|---|---|
| >= 960px | Sidebar (280px) + Content (flex remaining) |
| < 960px | Sidebar collapsed into hamburger menu; content full-width |
| < 600px | Sidebar as full-screen overlay; content full-width |

---

## Documentation Tree Browser

### Structure

The documentation tree is a hierarchical file/folder structure displayed as an interactive tree component.

```
▼ Getting Started
  ├── Introduction
  ├── Quick Start Guide
  ├── Installation
  └── First-Time Setup
▼ Administration Guide
  ├── User Management
  ├── Server Management
  ├── Connection Configuration
  ├── Monitoring Setup
  └── Backup & Recovery
▼ API Reference (Auto-Generated)
  ├── Payment API v2.1.0
  │   ├── Overview
  │   ├── Authentication
  │   ├── Endpoints
  │   │   ├── Payments
  │   │   ├── Refunds
  │   │   └── Webhooks
  │   └── Errors
  ├── User API v1.5.0
  └── Auth API v3.0.0
▼ Runbooks
  ├── Incident Response
  ├── Server Recovery
  ├── Database Failover
  └── Certificate Renewal
▼ Architecture
  ├── System Overview
  ├── Network Topology
  └── Data Flow Diagrams
▼ Release Notes
  ├── v3.2.0
  ├── v3.1.0
  └── v3.0.0
```

### Tree Interactions

| Interaction | Behavior |
|---|---|
| Click folder | Expand/Collapse (animated chevron rotation) |
| Click document | Load document in content area; highlight active |
| Right-click folder | Context menu: New Page, New Folder, Rename, Delete, Move |
| Right-click document | Context menu: Edit, Rename, Duplicate, Move, Delete, View History, Export |
| Drag document | Move to another folder |
| Drag folder | Move folder and children |

### Tree States

| State | Visual |
|---|---|
| Collapsed | `▸` chevron pointing right |
| Expanded | `▾` chevron pointing down |
| Active (selected) | Bold text, highlighted background, left accent bar (3px) |
| Hover | Subtle background change |
| No children (leaf) | No chevron; document icon |
| Loading children | Spinner in place of chevron |

### Icons

| Node Type | Icon |
|---|---|
| Folder | Folder icon (open when expanded, closed when collapsed) |
| Markdown Document | File-text icon with "MD" subscript |
| API Auto-Generated Doc | File-text icon with "API" subscript (distinct color) |
| External Link | Link icon |
| Runbook | Book-open icon |
| Release Note | Tag icon |

---

## Markdown Renderer

### Rendering Engine

- **Library**: `marked` or `markdown-it` with plugin ecosystem
- **Rendered on**: Client-side with server-side fallback for PDF export

### Supported Markdown Features

| Feature | Support |
|---|---|
| Headings (H1-H6) | ✓ with anchor links on hover |
| Bold, Italic, Strikethrough | ✓ |
| Ordered/Unordered Lists | ✓ nested up to 6 levels |
| Tables | ✓ with alignment |
| Blockquotes | ✓ with nested support |
| Code Blocks (fenced) | ✓ with syntax highlighting |
| Inline Code | ✓ |
| Horizontal Rules | ✓ |
| Links | ✓ internal (relative paths) and external |
| Images | ✓ with lightbox on click |
| Task Lists | ✓ (`- [ ]` and `- [x]`) |
| Footnotes | ✓ |
| Definition Lists | ✓ |
| Emoji Shortcodes | ✓ (`:smile:`) |
| Math/LaTeX | ✓ via KaTeX plugin |
| Mermaid Diagrams | ✓ rendered client-side |
| Table of Contents | ✓ auto-generated from headings |
| HTML (safe subset) | ✓ sanitized (no script, iframe, etc.) |
| Admonitions/Callouts | ✓ custom syntax for info, warning, danger, tip boxes |

### Syntax Highlighting

- **Library**: Prism.js or Shiki (VS Code-quality highlighting)
- **Languages supported**: All major languages (50+ by default, lazily loaded)
- **Theme**: Matches current dark/light theme
- **Features**: Line numbers (toggle), line highlighting, diff highlighting, copy button per block

### Admonitions (Custom Syntax)

```
:::info
This is an informational callout.
:::

:::warning
This is a warning. Pay attention!
:::

:::danger
Critical: This action cannot be undone.
:::

:::tip
Pro tip: Use this shortcut for faster navigation.
:::
```

Rendered as styled boxes with icon, colored left border, and background tint.

### Internal Links

- Links to other doc pages use relative paths: `[User Guide](./administration/user-management)`
- Broken link detection: Internal links that don't resolve show a warning badge on hover
- Navigation: Clicking internal link loads the target page in the content area without full page reload
- Back/Forward: Browser history integration via URL hash or query params

### Images

- Click to open in lightbox with zoom and navigation
- Support for `.png`, `.jpg`, `.gif`, `.svg`, `.webp`
- Alt text displayed as caption
- Lazy loaded below viewport

---

## Version Selector

### Versioning Model

Each documentation page maintains a version history. The version selector allows viewing older versions.

### Selector UI

```
+--------------------------------------------------------+
|  Version: [v3 (Current) ▼]                             |
|  +---------------------------------------------------+ |
|  | ● v3 (Current) — Jul 15, 2026 — John Doe          | |
|  | ○ v2 — Jun 28, 2026 — Jane Smith                  | |
|  | ○ v1 — Jun 10, 2026 — John Doe                    | |
|  +---------------------------------------------------+ |
|                                                        |
|  You are viewing an older version.                     |
|  [View Current Version]                                |
+--------------------------------------------------------+
```

### Behavior

- Current version always selected by default
- Selecting an older version shows the content as it was at that point, with a banner: "You are viewing version v2 from Jun 28, 2026."
- "View Current Version" link returns to latest
- Version history accessible via "History" button in content header

### History View

```
+------------------------------------------------------------------+
|  Version History: "Server Management"                             |
+------------------------------------------------------------------+
|  Version | Date | Author | Changes | Actions                      |
|----------|------|--------|---------|----------------------------- |
|  v3      | Jul  | John   | Added   | [View] [Diff with v2]        |
|          | 15   | Doe    | backup  | [Restore this version]        |
|          |      |        | section |                               |
|  v2      | Jun  | Jane   | Updated | [View] [Diff with v1]        |
|          | 28   | Smith  | screens |                               |
|  v1      | Jun  | John   | Initial | [View]                       |
|          | 10   | Doe    | draft   |                               |
+------------------------------------------------------------------+
```

**Diff View**: Side-by-side rendered diff showing additions (green), deletions (red), unchanged (default).

**Restore**: Promotes a historical version to current (available to editors/admins).

---

## Search with Full-Text Indexing

### Search Bar

Located in the sidebar header, always visible.

```
[🔍 Search documentation...          ]
```

### Search Behavior

- **Search-as-you-type**: Debounced 300ms; results shown in dropdown below search bar
- **Full-text search**: Searches across all page titles, headings, and content
- **Backend-powered**: `GET /api/docs/search?q={query}&limit=10`
- **Indexing**: Server-side full-text index (Elasticsearch or PostgreSQL `tsvector`)

### Search Results Dropdown

Each result shows:

```
+-------------------------------------------------------+
| Administration Guide > User Management                |
| ...Click "Add User" in the top right corner of the... |
|                                                       |
| Server Management > Adding Servers                    |
| ...To add a new server, navigate to the Server...     |
|                                                       |
| API Reference > Payment API > Authentication          |
| ...All requests must include an Authorization header...|
|                                                       |
| Press Enter for all results →                         |
+-------------------------------------------------------+
```

**Result Format**:
- Breadcrumb path (clickable, navigates to that folder)
- Page title (bold, clickable, navigates to page)
- Context snippet with query terms highlighted
- Press Enter to see full results page

### Full Search Results Page

```
+------------------------------------------------------------------+
|  Search Results for "user management"          (12 results)       |
+------------------------------------------------------------------+
|  Filters: [All ▼]  |  Sort by: [Relevance ▼]                     |
+------------------------------------------------------------------+
|                                                                   |
|  ▸ Administration Guide > User Management                        |
|    Updated 2 days ago by John Doe                                 |
|    ...highlights matching terms in context snippet...             |
|                                                                   |
|  ▸ API Reference > User API v1.5.0 > Endpoints                   |
|    Auto-generated · Updated Jul 10                                |
|    ...highlights matching terms...                                |
|                                                                   |
|  ▸ Runbooks > User Account Recovery                              |
|    Updated 1 week ago by Jane Smith                               |
|    ...highlights matching terms...                                |
+------------------------------------------------------------------+
```

**Advanced Search Filters**:
- Category (Admin Guide, API Ref, Runbooks, Release Notes)
- Author
- Date range (Last week, month, year, custom)
- Tags

---

## Edit Mode

### Access Control

Edit button visible only to users with `editor` or higher role for that documentation section.

### Edit Interface

```
+------------------------------------------------------------------+
|  Editing: Server Management                                       |
|                                                                   |
|  [Edit] [Preview]  |  [Save Draft] [Publish] [Cancel]            |
+------------------------------------------------------------------+
|  Toolbar:                                                         |
|  [B] [I] [H1] [H2] [H3] [☰] [◉] [🔗] [🖼] [≡ Code] [📊 Table]  |
+------------------------------------------------------------------+
|                                                                   |
|  +--------------------------------------------------------------+ |
|  |                                                               | |
|  |  # Server Management                                          | |
|  |                                                               | |
|  |  ## Overview                                                  | |
|  |                                                               | |
|  |  This guide covers...                                         | |
|  |                                                               | |
|  +--------------------------------------------------------------+ |
|                                                                   |
+------------------------------------------------------------------+
```

### Editor Features

- **Split View**: Edit (left) / Preview (right) with synchronized scroll
- **Toolbar**: Markdown formatting buttons for common elements
- **Drag-and-drop images**: Auto-uploads and inserts markdown image syntax
- **Auto-save**: Draft saved to server every 30s; indicator shows "Draft saved 5s ago"
- **Keyboard shortcuts**: Standard shortcuts (Ctrl+B for bold, Ctrl+I for italic, etc.)
- **Word count**: Shown in status bar

### Workflow

1. **Edit**: User clicks "Edit" on a page → page switches to edit mode
2. **Locking**: Page is locked for other editors (optimistic lock); warning if another user is editing
3. **Preview**: Toggle between Edit and Preview tabs
4. **Save Draft**: Saves without publishing; only editors can see draft
5. **Publish**: Makes the new version current; prompts for version description
6. **Discard**: Returns to published version; confirms if unsaved changes exist

### New Page

"New Page" button opens a modal:

```
+-----------------------------------------------------------+
|  Create New Documentation Page                       [✕]   |
|                                                           |
|  Title: [___________________________]                     |
|  Parent Folder: [Select Folder ▼]                        |
|  Page Slug: [auto-generated-from-title]                   |
|  Template: [Blank ▼]  (Blank, How-To, Runbook, API Doc)  |
|  Tags: [___________________]                               |
|                                                           |
|                           [Create]  [Create & Edit]       |
+-----------------------------------------------------------+
```

---

## Auto-Generated API Documentation

### Integration

API documentation pages are auto-generated from the API Registry's OpenAPI specifications. They are placed under the "API Reference" folder in the documentation tree.

### Page Structure

Each auto-generated API doc page includes:

```
# Payment API v2.1.0

**Base URL:** `https://api.example.com/v2`
**Status:** ● Healthy

## Overview
[from OpenAPI info.description]

## Authentication
[OpenAPI security schemes rendered as documentation]

## Endpoints

### GET /payments
List all payments...

**Parameters:**
| Name | Type | Required | Description |
|------|------|----------|-------------|
| limit | integer | No | Max results per page (default 20) |
| offset | integer | No | Pagination offset |

**Response:**
```json
{
  "data": [...],
  "total": 100,
  "limit": 20,
  "offset": 0
}
```

**Status Codes:**
| Code | Description |
|------|-------------|
| 200 | Success |
| 401 | Unauthorized |
| 500 | Internal Server Error |
```

### Regeneration

- API docs regenerate automatically when a new spec version is imported
- Manual "Regenerate Docs" button in API detail page
- Regeneration preserves any manual edits (merged, not overwritten)
- Manual edits to auto-generated sections are flagged with "Custom Override" badge

---

## Documentation Health Score

### Purpose

Helps identify outdated, incomplete, or unmaintained documentation pages.

### Score Calculation (per page)

```
Health Score = 
  (0.30 × Freshness: days since last update, normalized 0-100)
  + (0.25 × Completeness: content length vs average, heading structure)
  + (0.20 × Broken Links: % of internal links that resolve)
  + (0.15 × Views: page view count in last 30 days)
  + (0.10 × Has Owner: 100 if assigned, 0 if orphan)
```

### Visual Indicators

| Score | Color | Icon | Meaning |
|---|---|---|---|
| 80-100 | Green | ✓ | Healthy — recently updated, complete |
| 60-79 | Yellow | ⚠ | Needs attention — aging or incomplete |
| 0-59 | Red | ✗ | Stale — outdated or broken |

### Health Dashboard

Accessible from the documentation sidebar footer:

```
Documentation Health: 72% ⚠
[View Health Report →]
```

**Health Report** page shows:
- Overall health score trend chart
- List of all pages sorted by health score (worst first)
- Filters: Outdated (>90 days), Has broken links, No owner, Low views
- Bulk actions: Assign owner, Archive stale pages

---

## Export to PDF

### Export Options

Accessible from the "Export" button in the content header.

```
+-----------------------------------------------------------+
|  Export Documentation                                [✕]   |
|                                                           |
|  Export Scope:                                            |
|  (●) Current page only                                    |
|  ( ) Current page + children                              |
|  ( ) Entire section ("Administration Guide")              |
|  ( ) Entire documentation                                 |
|                                                           |
|  Format:                                                  |
|  (●) PDF                                                  |
|  ( ) HTML (self-contained zip)                            |
|  ( ) Markdown (raw .md bundle)                            |
|                                                           |
|  PDF Options:                                             |
|  Page Size: [A4 ▼]                                       |
|  [✓] Include table of contents                            |
|  [✓] Include page numbers                                 |
|  [✓] Include cover page                                   |
|  [ ] Include version history                              |
|                                                           |
|  Cover Page:                                              |
|  Title: [Server Management Guide______]                    |
|  Subtitle: [Narad Documentation______]                     |
|  [✓] Include generated date                                |
|  [✓] Include Narad logo                                    |
|                                                           |
|  Estimated: 24 pages                                      |
|                                                           |
|                           [Cancel]  [Generate & Download]  |
+-----------------------------------------------------------+
```

### PDF Generation

- **Server-side**: Uses Puppeteer (headless Chrome) or Prince XML
- **Rendering**: Markdown → HTML → PDF with print stylesheet
- **Features**:
  - Page numbers ("Page X of Y")
  - Table of contents with page references
  - Clickable cross-references
  - Proper code block formatting (no wraps, syntax highlighting preserved)
  - Images at full resolution
  - Headers and footers (doc title, page number)
- **Progress**: Loading indicator during generation; download starts automatically when ready
- **Async for large exports**: Large exports (entire documentation) are queued; user receives notification when ready

---

## Permissions

| Action | super_admin | admin | editor | viewer |
|---|---|---|---|---|
| View all docs | ✓ | ✓ | ✓ | ✓ |
| View draft pages | ✓ | ✓ | ✓ | ✗ |
| Create/Edit pages | ✓ | ✓ | ✓ | ✗ |
| Delete pages | ✓ | ✓ | ✗ | ✗ |
| Move/Reorder pages | ✓ | ✓ | ✓ | ✗ |
| Manage versions | ✓ | ✓ | ✓ | ✗ |
| Restore old versions | ✓ | ✓ | ✗ | ✗ |
| Export to PDF | ✓ | ✓ | ✓ | ✓ |
| View health report | ✓ | ✓ | ✓ | ✗ |
| Configure doc settings | ✓ | ✓ | ✗ | ✗ |

**Section-Level Permissions**: Specific documentation sections can have restricted access (e.g., "Security Runbooks" visible only to admins).

---

## Empty States

| Scenario | Visual |
|---|---|
| No documentation | Illustration + "No documentation yet" + "Create your first page" CTA |
| Empty folder | "This folder is empty" + "Create a new page" link |
| Search no results | "No pages match your search" + search tips |
| No API docs generated | "Import an OpenAPI specification in the API Registry to auto-generate docs" |

---

## Keyboard Shortcuts

| Shortcut | Action |
|---|---|
| `/` or `Ctrl+K` | Focus search |
| `Ctrl+E` | Edit current page |
| `Ctrl+S` | Save draft |
| `Ctrl+P` | Print / Export PDF |
| `Ctrl+Shift+F` | Search within current page |
| `Escape` | Exit edit mode / close modals |

---

## Accessibility

- Markdown content rendered with semantic HTML (proper heading hierarchy, lists, etc.)
- All images have required alt text (editor enforces this during publish)
- Syntax-highlighted code blocks are keyboard navigable
- Tree browser supports full keyboard navigation (arrow keys, Enter, Space)
- Edit mode supports screen readers with proper ARIA labels on toolbar buttons
- PDF exports tagged for accessibility (PDF/UA standard)
- Skip-to-content link available
