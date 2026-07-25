# Sprint 06: Interactive Knowledge Base

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 06 / 30 |
| **Phase** | Phase 2 — Core Build |
| **Sprint Name** | Interactive Knowledge Base |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **84 Hours** |
| **Start Date** | Week 11, Day 1 |
| **End Date** | Week 12, Day 10 |

## Objectives

1. Implement the full Knowledge Base Service backend including article CRUD, versioning, categories, tags, comments, and feedback.
2. Implement PostgreSQL full-text search with GIN indexes, weighted ranking, and faceted filtering.
3. Build the KB Browser frontend: tree navigation, article list with filters, article detail view with rich rendering, search interface with results highlighting.
4. Implement the article publishing workflow (draft → review → published → archived) with status transitions.
5. Integrate the KB service with the Auth service for author attribution and permission checks.
6. Set up the markdown rendering pipeline with syntax highlighting, internal link resolution, and image embedding.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| KB Service API specification (OpenAPI) | Sprint 05 | Must be complete |
| KB Database schema (articles, categories, tags, versions, comments) | Sprint 04 | Must be complete |
| Design System components (Figma library) | Sprint 02 | Must be complete |
| Auth Service (for JWT validation middleware) | Sprint 07 | In parallel; stub auth for Sprint 06 |
| KB Wireframes (Figma screens) | Sprint 02 | Must be complete |
| KB Service LLD (class diagrams, sequence diagrams) | Sprint 03 | Must be complete |

**Note:** Auth Service (Sprint 07) runs in parallel or shortly after. Sprint 06 will use a stub/mock auth middleware that validates a hardcoded JWT secret, to be replaced by real Auth Service integration in Sprint 08.

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP06-T01** | Scaffold KB Service NestJS project — module structure (`kb.module.ts`), controllers, services, repositories, DTOs, entities. Set up TypeORM/Prisma with PostgreSQL connection, migration execution on startup | Development | 8h | Backend Engineer |
| **SP06-T02** | Implement Article CRUD operations — `ArticleController`, `ArticleService`, `ArticleRepository`. Endpoints: POST, GET (by ID), GET (list with pagination/filtering/sorting), PATCH (update), DELETE (soft delete). Input validation with class-validator DTOs | Development | 10h | Sr. Backend Engineer |
| **SP06-T03** | Implement Article Versioning — `ArticleVersion` entity. On article update, create new version record with snapshot of content. Endpoints: GET /articles/{id}/versions, GET /articles/{id}/versions/{versionId}, POST /articles/{id}/revert (revert to previous version). Auto-increment version number | Development | 8h | Backend Engineer |
| **SP06-T04** | Implement Categories & Tags — `CategoryService`, `TagService`. CRUD for categories (name, slug, description, parent_id for hierarchy). CRUD for tags (name only, unique per org). Endpoints for assigning/removing tags from articles. Category tree endpoint for navigation sidebar | Development | 6h | Backend Engineer |
| **SP06-T05** | Implement Full-Text Search — `SearchService`. PostgreSQL `tsvector` column with GIN index. Weighted search across title (A), content (B), tags (C). `ts_rank` for relevance scoring. Highlights using `ts_headline`. Faceted filtering by category, status, date range. `websearch_to_tsquery` for user-friendly query syntax | Development | 10h | Sr. Backend Engineer |
| **SP06-T06** | Implement Comments & Feedback — `CommentService`. Nested comments (parent_id self-reference). CRUD for comments. Feedback: `ArticleFeedback` entity with `is_helpful` boolean. Aggregate feedback counts cached on article. Endpoints: POST /articles/{id}/comments, POST /articles/{id}/feedback | Development | 6h | Backend Engineer |
| **SP06-T07** | Build KB Browser Frontend — Pages: `/kb` (article list), `/kb/[slug]` (article detail), `/kb/search?q=...` (search results). Components: `ArticleList`, `ArticleCard`, `ArticleViewer`, `CategoryTree`, `SearchBar`, `SearchResults`, `Pagination`. Use Design System components from Sprint 02 | Development | 14h | Frontend Engineer |
| **SP06-T08** | Implement Markdown Rendering Pipeline — Use `react-markdown` + `rehype-highlight` (syntax highlighting) + `rehype-slug` (heading anchors) + `remark-gfm` (GitHub Flavored Markdown). Custom components: `InternalLink` (resolve KB article slugs), `CodeBlock` (copy button, language label), `Image` (lazy loading, lightbox). Sanitize with `rehype-sanitize` | Development | 8h | Frontend Engineer |
| **SP06-T09** | Implement Article Publishing Workflow UI — Status transition buttons (Draft → Submit for Review → Approve → Publish → Archive). Role-based visibility (only editors/admins can approve). Status badge with color coding. Confirmation dialogs for destructive transitions (archive). Real-time status updates via WebSocket | Development | 8h | Frontend Engineer |
| **SP06-T10** | Integration Testing — Write integration tests for all KB API endpoints: CRUD operations, search with various queries, versioning flow (create → update → revert → verify), comment thread, feedback aggregation. Use supertest with test database. Target 80%+ endpoint coverage | Testing | 8h | QA Engineer + Backend Engineer |

> **Total: 84 Hours** across 10 tasks. Staffed by Sr. Backend Engineer, 2x Backend Engineer, 2x Frontend Engineer, QA Engineer.

---

## Deliverables

### Primary Deliverables

- **KB Service Backend (NestJS)**
  - Fully functional REST API implementing the OpenAPI spec from Sprint 05
  - All endpoints covered: Articles (CRUD + search + publish), Versions (list + get + revert), Categories (CRUD + tree), Tags (CRUD + assign), Comments (CRUD + nested), Feedback (submit + aggregate)
  - PostgreSQL full-text search with weighted ranking and GIN indexes
  - Input validation on all endpoints (class-validator DTOs)
  - Error handling middleware with consistent error envelope format
  - Correlation ID propagation for request tracing
  - Stub auth middleware (to be replaced with real auth in Sprint 08 integration)

- **KB Browser Frontend (Next.js)**
  - `/kb` — Article list page with category sidebar, search bar, status filter, sort options, pagination
  - `/kb/[slug]` — Article detail page with rendered markdown content, author info, metadata, version history panel, comments section, feedback buttons
  - `/kb/search?q=...` — Search results page with relevance-sorted results, hit highlighting, faceted filters (category, date range)
  - `/kb/new` — Article creation page with markdown editor, category/tag selection, save as draft
  - `/kb/[slug]/edit` — Article editing page (same as create but pre-populated)

- **Markdown Rendering Pipeline**
  - `MarkdownRenderer` component with full GFM support (tables, task lists, strikethrough, autolinks)
  - Syntax highlighting for 20+ languages via highlight.js (dark/light theme variants)
  - Internal link resolution: `[[article-slug]]` syntax resolves to KB article links
  - Image lazy loading with blur placeholder and lightbox overlay
  - Table of contents auto-generated from headings
  - Estimated reading time display

- **Article Publishing Workflow**
  - State machine: `draft` → `review` → `published` → `archived` (and `draft` from any state)
  - Transition guards: only authors/editors can submit for review; only editors/admins can approve/publish; only admins can archive
  - Status history logged in `article_versions` table with status field
  - WebSocket events: `article.status_changed` for real-time UI updates

- **Integration Tests**
  - Test suite covering all API endpoints
  - Test database with seed fixtures
  - Integration test run as part of CI pipeline
  - Minimum 80% endpoint coverage

### Secondary / Supporting Artifacts

- KB Service README with setup instructions, environment variables, and API documentation link
- Swagger UI integration in KB Service (auto-generated from decorators)
- Storybook stories for KB frontend components (ArticleCard, CategoryTree, SearchBar, MarkdownRenderer)
- Performance test results for search (target: <200ms for 100k articles)
- Known issues log for stub auth limitations

---

## Exit Criteria (Checklist)

- [ ] All KB Service API endpoints (18+) are implemented and return correct responses → **Pending implementation — API specs defined in Sprint 5**
- [ ] Full-text search returns relevant results with highlighting → **Pending implementation — search framework specified in `13_Help/KBPlatformSpec.md` Section 3**
- [ ] Article versioning works end-to-end → **Pending implementation — versioning model specified in `06_Database/MetadataModel.md`**
- [ ] Category tree endpoint returns correct hierarchical structure → **Pending implementation**
- [ ] Nested comments are correctly retrieved → **Pending implementation**
- [ ] KB Browser frontend renders correctly on desktop and tablet → **Pending implementation — UI specs in `08_UI_UX/DocumentationModule.md`**
- [ ] Markdown rendering handles all GFM features → **Pending implementation — Markdown pipeline specified in KBPlatformSpec.md**
- [ ] Syntax highlighting works for 10+ languages → **Pending implementation**
- [ ] Internal links resolve to correct article URLs → **Pending implementation**
- [ ] Publishing workflow transitions enforce role-based permissions → **Pending implementation — Workflow defined in `00_Project/EditorialWorkflow.md`**
- [x] KB Platform specification documented → **`13_Help/KBPlatformSpec.md` — portal, search framework, versioning, navigation, help center**
- [x] Help Center content structure defined → **Help Center sections mapped in KBPlatformSpec.md Section 6**
- [x] Module navigation structure defined → **KB Platform tree navigation mapped to repository folders**
- [x] Search framework architecture specified → **PostgreSQL tsvector, GIN index, weighted ranking, faceting**
- [ ] Integration tests pass with 80%+ endpoint coverage → **Pending implementation**
- [x] Sprint retrospective; findings logged in KB → **To be completed at sprint closure**

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Sr. Backend Engineer | TBD | 100% (80h) | Article CRUD, full-text search, complex query optimization |
| Backend Engineer (1) | TBD | 100% (80h) | Versioning, categories, tags, NestJS scaffolding |
| Backend Engineer (2) | TBD | 75% (60h) | Comments, feedback, integration tests |
| Frontend Engineer (1) | TBD | 100% (80h) | KB Browser pages, ArticleList, CategoryTree, SearchResults |
| Frontend Engineer (2) | TBD | 75% (60h) | Markdown rendering, publishing workflow UI, ArticleViewer |
| QA Engineer | TBD | 50% (40h) | Integration test design, test execution, bug reporting |
| UX Lead | TBD | 10% (8h) | Design review of frontend implementation |
| Tech Lead | TBD | 10% (8h) | Architecture guidance, code review |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | PostgreSQL full-text search performance degrades beyond 100k articles without optimization | Medium | Medium | Implement materialized view for search; test with 1M synthetic articles; plan Elasticsearch fallback for Sprint 15 |
| R02 | Markdown rendering pipeline has XSS vulnerability through unsanitized user content | Low | Critical | Use `rehype-sanitize` with strict allowlist; conduct security review of rendering pipeline Week 2 |
| R03 | Stub auth middleware causes integration issues when real Auth Service is plugged in during Sprint 08 | Medium | Medium | Design stub auth to match the exact JWT payload shape and middleware interface expected by Auth Service; document stub-to-real migration steps |
| R04 | Nested comments query performance degrades with deep nesting (>5 levels) | Low | Medium | Limit nesting depth to 5 levels in UI; use recursive CTE with depth tracking; consider flattening if performance is an issue |
| R05 | Frontend markdown editor complexity (SaaS-like editor) exceeds sprint capacity | Medium | Medium | Use a mature open-source editor (MDX Editor / Milkdown / Toast UI Editor) rather than building from scratch; defer advanced features (collaborative editing) to Sprint 18 |
| R06 | Article version storage grows rapidly; retention strategy needed | Low | Low | Implement configurable max versions per article (default 50); older versions soft-deleted after limit |

---

## Timeline (2-Week Breakdown)

### Week 1: Backend Implementation

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Scaffolding | Sprint planning; NestJS project scaffolding; TypeORM/Prisma setup; database migration run; stub auth middleware |
| Day 2 | Article CRUD | Article entity, repository, service, controller; DTOs with validation; basic CRUD endpoints |
| Day 3 | Article CRUD (cont.) + Search | Complete article CRUD; begin full-text search implementation: tsvector column, triggers, GIN index, search query |
| Day 4 | Search + Categories & Tags | Complete search with ranking, highlighting, facets; categories CRUD + tree endpoint; tags CRUD |
| Day 5 | Versioning + Comments & Feedback | Article versioning: entity, service, revert logic; comments: CRUD, nested query; feedback: aggregate |

### Week 2: Frontend Implementation & Testing

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | KB Browser — List & Search Pages | `/kb` page with ArticleList, CategoryTree, filters; `/kb/search` page with results, facets, highlighting |
| Day 7 | KB Browser — Detail Page | `/kb/[slug]` page with ArticleViewer, version history, comments, feedback; markdown rendering |
| Day 8 | Markdown Pipeline + Publishing UI | Markdown renderer components (InternalLink, CodeBlock, Image); publishing workflow UI with status transitions |
| Day 9 | Integration Testing | Write and run integration tests for all endpoints; bug fixes; performance testing for search |
| Day 10 | Polish, Review & Retro | Design review; code review; final bug fixes; sprint retrospective |

---

## Detailed Expansion: Tech Stack Choices

### Backend

| Component | Choice | Rationale |
|-----------|--------|-----------|
| Framework | NestJS 10+ | Enterprise-grade, DI, guards/interceptors, Swagger auto-generation |
| ORM | TypeORM 0.3+ | Mature, TypeScript-native, migration support, repository pattern |
| Database | PostgreSQL 16 | Full-text search (tsvector/GIN), JSONB, CTEs, row-level security |
| Validation | class-validator + class-transformer | Decorator-based DTO validation, auto-transformation |
| API Docs | @nestjs/swagger | Auto-generates OpenAPI from decorators |
| Testing | Jest + supertest | HTTP integration testing, test DB isolation |

### Frontend

| Component | Choice | Rationale |
|-----------|--------|-----------|
| Framework | Next.js 14 (App Router) | SSR for KB pages, ISR for published articles, API routes for BFF |
| Styling | Tailwind CSS 3+ | Utility-first, design token integration via config |
| Components | Design System from Sprint 02 + shadcn/ui primitives | Consistent look, accessible defaults |
| Markdown | react-markdown + remark-gfm + rehype-highlight + rehype-slug + rehype-sanitize | GFM support, syntax highlighting, heading anchors, XSS prevention |
| Markdown Editor | Milkdown (ProseMirror-based) | WYSIWYG, plugin architecture, extensible |
| State | React Query (TanStack Query) | Server state caching, pagination, optimistic updates |
| Search | Custom hook with debounced API call | /kb/articles/search endpoint with q, category, status params |

### Search Implementation Detail

```sql
-- Trigger to auto-update tsvector column
CREATE OR REPLACE FUNCTION update_article_tsv()
RETURNS trigger AS $$
BEGIN
  NEW.content_tsv :=
    setweight(to_tsvector('english', coalesce(NEW.title, '')), 'A') ||
    setweight(to_tsvector('english', coalesce(NEW.content, '')), 'B') ||
    setweight(to_tsvector('english', coalesce(
      (SELECT string_agg(t.name, ' ')
       FROM tags t
       JOIN article_tags at ON t.id = at.tag_id
       WHERE at.article_id = NEW.id), '')), 'C');
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_article_tsv
  BEFORE INSERT OR UPDATE ON articles
  FOR EACH ROW EXECUTE FUNCTION update_article_tsv();

-- Search query with ranking
SELECT a.*,
       ts_rank(a.content_tsv, websearch_to_tsquery('english', $1)) AS rank,
       ts_headline('english', a.content, websearch_to_tsquery('english', $1),
         'StartSel=<mark>, StopSel=</mark>, MaxWords=50, MinWords=20') AS headline
FROM articles a
WHERE a.organization_id = $2
  AND a.content_tsv @@ websearch_to_tsquery('english', $1)
  AND a.deleted_at IS NULL
ORDER BY rank DESC
LIMIT $3 OFFSET $4;
```

---

## Notes

1. **Stub Auth Strategy**: Sprint 06 uses a shared JWT secret (`NARAD_DEV_JWT_SECRET`) for development. The middleware validates token structure and extracts `sub`, `org_id`, `role` claims. This will be replaced in Sprint 08 when the real Auth Service is integrated. Document the exact JWT payload shape in a shared contract.
2. **Search Performance**: Monitor query performance from Day 4. Use `EXPLAIN ANALYZE` on representative queries. If search times exceed 200ms for 100k articles, create a materialized view for search or add `pg_trgm` extension for fuzzy matching.
3. **Markdown Security**: The markdown rendering pipeline must be security-reviewed. Do not allow raw HTML in user content. Use `rehype-sanitize` with a strict allowlist. Disable `dangerouslySetInnerHTML` patterns.
4. **Image Handling**: Article images are uploaded separately (POST /kb/articles/{id}/attachments) and referenced by URL in markdown. Image upload implementation is deferred to Sprint 12 (File Management). In Sprint 06, use external image URLs.
5. **Category Hierarchy**: Categories support nested structure (parent_id). The `/categories/tree` endpoint returns the full tree using a recursive CTE. Frontend renders as an expandable tree in the sidebar.
6. **Publishing Notifications**: When an article status changes (e.g., submitted for review, published), emit a `article.status_changed` event to RabbitMQ. The Notification Service (Sprint 14) will consume these events to send email/in-app notifications. In Sprint 06, only the WebSocket event is emitted.
7. **Code Snippets Database**: The `articles` table `content` column stores raw markdown. Code blocks within the markdown are rendered on the frontend. No server-side code execution occurs.

---

*Document Version: 1.0 | Last Updated: Sprint 06 Planning | Author: Tech Lead*
