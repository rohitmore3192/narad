# Interactive Knowledge Base — Platform Specification

## Document Information

| Field | Value |
|---|---|
| Document Type | Platform Specification |
| Version | v1.0.0 |
| Status | Review |
| Owner | Tech Lead |
| Last Updated | 2026-07-18 |

---

## 1. Overview

The Narad Knowledge Base (KB) is a built-in documentation platform that serves as the single source of truth for the Narad ecosystem. It provides Markdown-based documentation authoring, full-text search, version history, approval workflows, and an interactive help center.

---

## 2. Documentation Portal

### 2.1 Features

| Feature | Description |
|---|---|
| Markdown Rendering | GitHub-Flavored Markdown with syntax highlighting, Mermaid.js diagrams, tables, callouts |
| Tree Navigation | Collapsible category hierarchy with expand/collapse, active indicator |
| Full-Text Search | Weighted search across titles, content, and tags with result highlighting |
| Version History | Per-article revision history with side-by-side diff view |
| Approval Workflow | Draft → Review → Approved → Published lifecycle with role-based controls |
| Breadcrumb Navigation | Always-visible breadcrumb trail for orientation |
| Cross-References | Auto-linked internal references between documents |
| Responsive Design | Desktop master-detail; mobile single-column with overlay navigation |
| Dark/Light Theme | Follows system preference with manual override |

### 2.2 Architecture

```
┌──────────────────────────────────────────────────────────┐
│                   KB Browser (React)                       │
│  ┌─────────────┐  ┌──────────────────────────────────┐   │
│  │ Tree Nav    │  │ Article Viewer                    │   │
│  │ - Search    │  │ - Markdown rendered content       │   │
│  │ - Categories│  │ - Edit button (if authorized)     │   │
│  │ - Tags      │  │ - Version history                 │   │
│  │ - Filter    │  │ - Comments / Feedback             │   │
│  └─────────────┘  └──────────────────────────────────┘   │
└──────────────────────────────────────────────────────────┘
                          │ REST API
                          ▼
┌──────────────────────────────────────────────────────────┐
│                   KB Service (Go)                          │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐    │
│  │ Article  │ │ Category │ │ Search   │ │ Version  │    │
│  │ Service  │ │ Service  │ │ Service  │ │ Service  │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘    │
└──────────────────────────────────────────────────────────┘
                          │
                          ▼
┌──────────────────────────────────────────────────────────┐
│                   PostgreSQL 16                            │
│  ┌──────────┐ ┌──────────┐ ┌──────────────┐              │
│  │ articles │ │categories│ │article_versions│             │
│  │ (tsvector)│ │(tree)   │ │ (diff stored) │             │
│  └──────────┘ └──────────┘ └──────────────┘              │
│  ┌──────────┐ ┌──────────┐ ┌──────────────┐              │
│  │   tags   │ │ comments │ │   feedback    │              │
│  └──────────┘ └──────────┘ └──────────────┘              │
└──────────────────────────────────────────────────────────┘
```

---

## 3. Search Framework

### 3.1 Search Architecture

```
User Query → NLP Preprocessing → PostgreSQL Full-Text Search → Rank → Highlight → Results
                                      ↑
                              tsvector (GIN Index)
                              updated on article save
```

### 3.2 Search Features

| Feature | Implementation |
|---|---|
| Full-text search | PostgreSQL `tsvector` + GIN index |
| Weighted ranking | Title (A-weight), Content (B-weight), Tags (C-weight) |
| Faceted filtering | By category, status, date range, author |
| Result highlighting | `ts_headline` with `<mark>` tags |
| Query suggestions | Autocomplete from article titles and tags |
| Fuzzy matching | `pg_trgm` extension for typo-tolerant search |
| Search operators | `category:api`, `status:published`, `author:john` |

### 3.3 Search SQL

```sql
SELECT
    a.id, a.title, a.slug, a.excerpt, a.status,
    ts_rank(a.search_vector, query) AS rank,
    ts_headline('english', a.content, query,
        'StartSel=<mark>, StopSel=</mark>, MaxWords=50, MinWords=20') AS headline
FROM articles a,
     websearch_to_tsquery('english', $1) AS query
WHERE a.search_vector @@ query
  AND a.status = 'published'
  AND a.deleted_at IS NULL
ORDER BY rank DESC
LIMIT $2 OFFSET $3;
```

### 3.4 Search API

```
GET /api/v1/kb/search?q=deployment+guide&category=admin&status=published&page=1

Response:
{
  "data": [
    {
      "id": "...",
      "title": "Narad Deployment Guide",
      "slug": "deployment-guide",
      "excerpt": "Learn how to deploy Narad...",
      "headline": "Learn how to <mark>deploy</mark> Narad across...",
      "rank": 0.85,
      "category": "Administration",
      "author": "John Doe",
      "updated_at": "2026-07-15"
    }
  ],
  "meta": { "total": 42, "page": 1, "page_size": 20 },
  "facets": {
    "categories": { "Administration": 15, "Development": 12, "User Guide": 10 },
    "statuses": { "published": 37, "draft": 5 }
  }
}
```

---

## 4. Version History

### 4.1 Versioning Model

Every article update creates a new immutable version record:

```
articles
├── id: UUID
├── title: string
├── slug: string
├── content: text (current)
├── current_version: int
├── status: enum

article_versions
├── id: UUID
├── article_id: UUID (FK)
├── version: int (auto-increment per article)
├── title: string (snapshot)
├── content: text (snapshot)
├── diff_from_previous: text (unified diff)
├── change_summary: string
├── created_by: UUID
├── created_at: timestamp
```

### 4.2 Diff View

```
+--------------------------------------------------+
| Version 12  ←  Version 11                         |
| Added: "Configuration" section                    |
|                                                   |
| ## Deployment                                     |
| + ## Configuration                                |
| + Narad supports hot-reload for config changes... |
|                                                   |
| The Narad Agent connects to...                    |
| - The Narad Control Center at the configured URL  |
| + The Narad Control Center at the configured URL  |
| + on port 8443 with mTLS encryption               |
+--------------------------------------------------+
```

### 4.3 Version History API

```
GET /api/v1/kb/articles/{id}/versions → List all versions
GET /api/v1/kb/articles/{id}/versions/{version} → Get specific version
GET /api/v1/kb/articles/{id}/versions/diff?v1=10&v2=12 → Side-by-side diff
POST /api/v1/kb/articles/{id}/revert → Revert to previous version
```

---

## 5. Module Navigation

### 5.1 Navigation Structure

The KB navigation tree reflects the folder structure of the Narad repository:

```
📁 Narad Knowledge Base
├── 📁 00_Project
│   ├── KBIndex.md
│   ├── ProjectCharter.md
│   ├── Glossary.md
│   ├── EditorialWorkflow.md
│   └── 📁 Templates
├── 📁 01_ProductVision
│   ├── Vision.md
│   ├── Roadmap.md
│   ├── Scope.md
│   ├── Goals.md
│   └── FeatureList.md
├── 📁 02_BRS
│   └── PRD_Narad_v1.0.md
├── 📁 04_HLD
│   └── HLD_Narad_v1.0.md
├── 📁 06_Database
├── 📁 07_APIs
├── 📁 08_UI_UX
├── 📁 09_Architecture
├── 📁 10_Security
├── 📁 13_Help
├── 📁 16_DeveloperGuide
├── 📁 17_AdminGuide
├── 📁 18_UserGuide
└── 📁 22_SprintPlanning
```

### 5.2 Navigation Features

| Feature | Behavior |
|---|---|
| Expand/Collapse | Click chevron to expand/collapse folders |
| Active indicator | Current article highlighted with left border + bold |
| Search filter | Type to filter tree nodes in real-time |
| Breadcrumbs | `Home > 04_HLD > HLD_Narad_v1.0.md` |
| Keyboard nav | Arrow keys to traverse; Enter to open; Space to toggle |
| Mobile | Full-screen overlay triggered by hamburger button |

---

## 6. Help Center

### 6.1 Help Center Content

The Help Center provides user-facing documentation accessible from within the Narad dashboard:

| Section | Content | Location |
|---|---|---|
| Getting Started | Platform overview, key concepts, first-time setup wizard | `13_Help/GettingStarted.md` |
| Quick Reference | Common tasks, keyboard shortcuts, cheat sheets | `13_Help/QuickReference.md` |
| Glossary | 65+ domain terms with definitions | `00_Project/Glossary.md` |
| FAQ | Frequently asked questions by topic | `14_FAQ/` |
| Troubleshooting | Known issues, diagnostic steps, resolution guides | `15_Troubleshooting/` |
| User Guide | Feature walkthroughs, best practices | `18_UserGuide/` |
| Admin Guide | Configuration, deployment, user management | `17_AdminGuide/` |
| Developer Guide | Setup, APIs, coding standards, contribution | `16_DeveloperGuide/` |

### 6.2 Help Center Access Points

| Access Point | Trigger |
|---|---|
| Help icon (?) in header | Opens help drawer with search |
| Inline help tooltips | Hover over "?" icons near complex fields |
| Contextual help | "Learn more" links in empty states and error messages |
| Command palette (Ctrl+K) | Type "help [topic]" for instant search |
| Onboarding wizard | First-login guided tour of platform features |

---

*Document Status: Review*
