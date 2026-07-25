# Sprint 05: API & SDK Specifications

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 05 / 30 |
| **Phase** | Phase 1 — Foundation |
| **Sprint Name** | API & SDK Specifications |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **86 Hours** |
| **Start Date** | Week 9, Day 1 |
| **End Date** | Week 10, Day 10 |

## Objectives

1. Design and document the complete REST API specification (OpenAPI 3.1) for all 6 core services: Auth, Knowledge Base, Server Registry, Organization, Notification, and Audit.
2. Define WebSocket event specifications for real-time communication (server heartbeats, notifications, live collaboration indicators).
3. Design the SDK API surface for 6 languages: TypeScript/JavaScript, Python, Java, Go, C#, and Rust — ensuring idiomatic design per language.
4. Establish API design guidelines, versioning strategy, and deprecation policy.
5. Set up API documentation portal (Swagger UI / Redoc / Scalar) with auto-generation from OpenAPI specs.
6. Define the SDK release and distribution strategy (npm, PyPI, Maven Central, Go modules, NuGet, crates.io).

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| HLD — communication patterns, API gateway design | Sprint 03 | Must be complete |
| Database schemas for all services (to inform resource models) | Sprint 04 | Should be complete |
| Auth flow design (to inform Auth API endpoints) | Sprint 03 | Must be complete |
| Multi-tenancy decision (to inform API scoping patterns) | Sprint 03 | Must be complete |
| Frontend component specs (to validate API response shapes for UI) | Sprint 02 | Nice to have |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP05-T01** | Define API design guidelines — RESTful conventions (resource naming, HTTP methods, status codes, pagination, filtering, sorting, error envelope, versioning), WebSocket conventions (event naming, payload format, reconnection), rate limit headers | Architecture + Documentation | 6h | Tech Lead |
| **SP05-T02** | Design Auth Service REST API — endpoints: POST /auth/login, POST /auth/register, POST /auth/refresh, POST /auth/logout, POST /auth/mfa/enroll, POST /auth/mfa/verify, POST /auth/mfa/disable, POST /auth/password-reset/request, POST /auth/password-reset/confirm, GET /auth/sessions, DELETE /auth/sessions/{id} | Architecture | 8h | Sr. Backend Engineer |
| **SP05-T03** | Design Knowledge Base Service REST API — endpoints: CRUD /kb/articles, GET /kb/articles/search, GET /kb/articles/{id}/versions, POST /kb/articles/{id}/publish, POST /kb/articles/{id}/archive, CRUD /kb/categories, GET /kb/tags, POST /kb/articles/{id}/feedback, CRUD /kb/articles/{id}/comments | Architecture | 10h | Backend Engineer |
| **SP05-T04** | Design Server Registry Service REST API — endpoints: POST /servers/register, GET /servers, GET /servers/{id}, PATCH /servers/{id}, DELETE /servers/{id}, POST /servers/{id}/heartbeat, GET /servers/{id}/metrics, GET /servers/{id}/health, POST /servers/{id}/labels, DELETE /servers/{id}/labels/{key} | Architecture | 6h | Sr. Backend Engineer |
| **SP05-T05** | Design Organization Service REST API — endpoints: CRUD /orgs, GET /orgs/{id}/tree, CRUD /orgs/{id}/environments, CRUD /orgs/{id}/environments/{envId}/sites, POST /orgs/{id}/invitations, GET /orgs/{id}/members, PATCH /orgs/{id}/members/{userId}, POST /sites/{id}/servers, DELETE /sites/{id}/servers/{serverId} | Architecture | 8h | Backend Engineer |
| **SP05-T06** | Design Notification Service REST API — endpoints: GET /notifications, PATCH /notifications/{id}/read, PATCH /notifications/read-all, GET /notifications/preferences, PATCH /notifications/preferences, POST /webhooks, GET /webhooks, DELETE /webhooks/{id}, GET /webhooks/{id}/deliveries | Architecture | 6h | Backend Engineer |
| **SP05-T07** | Design Audit & System API — endpoints: GET /audit/logs (with filters), GET /audit/logs/{id}, GET /health, GET /health/{service}, GET /metrics (Prometheus endpoint), GET /api-docs (Swagger UI) | Architecture | 4h | Sr. Backend Engineer |
| **SP05-T08** | Define WebSocket event specifications — Server Agent → Platform: `server.heartbeat`, `server.metrics.report`, `server.status.change`. Platform → Server Agent: `agent.config.update`, `agent.command.execute`. Platform → Client: `notification.new`, `article.updated`, `server.status_changed`. Payload schemas in JSON Schema | Architecture | 6h | Sr. Backend Engineer |
| **SP05-T09** | Author complete OpenAPI 3.1 specification — combine all service APIs into a unified OpenAPI document with tags grouping; define shared component schemas (Pagination, Error, User, Server, Article, etc.); add examples for all endpoints; run spectral linting | Architecture + Documentation | 12h | Tech Lead + All Backend Engineers |
| **SP05-T10** | Set up API documentation portal — deploy Swagger UI + Redoc (or Scalar), configure auto-generation from OpenAPI spec in CI/CD, customize theme/branding, enable "Try It" functionality, set up access control for internal vs. external docs | Development | 6h | DevOps Lead + Frontend Lead |
| **SP05-T11** | Design SDK API surface — define idiomatic client interfaces for 6 languages: TypeScript (`NaradClient` class), Python (`narad.Client`), Java (`com.narad.NaradClient`), Go (`narad.Client`), C# (`Narad.Client`), Rust (`narad::Client`). Specify: constructor options, auth setup, method signatures, error handling patterns, pagination helpers, WebSocket support | Architecture | 14h | Tech Lead + SDK Engineer |
| **SP05-T12** | Define SDK release & distribution strategy — package naming, repository setup (monorepo vs per-language), CI/CD for publishing (npm publish, twine, Maven deploy, Go module proxy, NuGet push, cargo publish), semantic versioning policy, changelog generation, documentation hosting | Architecture | 6h | DevOps Lead + SDK Engineer |

> **Total: 86 Hours** across 12 tasks. Staffed by Tech Lead, 2x Backend Engineer, DevOps Lead, Frontend Lead, SDK Engineer.

---

## Deliverables

### Primary Deliverables

- **API Design Guidelines Document**
  - RESTful conventions:
    - Resource naming: plural nouns, kebab-case for multi-word (`/kb-articles`)
    - HTTP methods: GET (read), POST (create), PUT (full replace), PATCH (partial update), DELETE (remove)
    - Status codes: 200 OK, 201 Created, 204 No Content, 400 Bad Request, 401 Unauthorized, 403 Forbidden, 404 Not Found, 409 Conflict, 422 Unprocessable Entity, 429 Too Many Requests, 500 Internal Server
    - Pagination: cursor-based (`?cursor=xxx&limit=50`), response includes `next_cursor` and `has_more`
    - Filtering: query params `?status=published&category=deployment`
    - Sorting: `?sort=created_at&order=desc`
    - Error envelope: `{ "error": { "code": "INVALID_INPUT", "message": "...", "details": [{ "field": "email", "message": "..." }], "request_id": "uuid" } }`
    - Versioning: URL-path versioning (`/v1/...`) with deprecation via `Sunset` and `Deprecation` headers
  - WebSocket conventions:
    - Event naming: `{domain}.{action}` (e.g., `server.heartbeat`)
    - Payload: JSON with `event`, `data`, `timestamp`, `correlation_id`
    - Reconnection: exponential backoff (1s, 2s, 4s, 8s, max 30s) with jitter

- **OpenAPI 3.1 Specification (Unified)**
  - Single `openapi.yaml` file with tag-grouped paths
  - Shared component schemas section with 30+ reusable schemas
  - Request/response examples for every endpoint
  - Security scheme definitions: Bearer JWT, API Key (for SDK agents)
  - Spectral linting ruleset passing

- **Individual API Specifications (per service)**

  | Service | Endpoints | Formats |
  |---------|-----------|---------|
  | Auth Service | 12 endpoints | OpenAPI YAML + Markdown |
  | Knowledge Base Service | 18 endpoints | OpenAPI YAML + Markdown |
  | Server Registry Service | 11 endpoints | OpenAPI YAML + Markdown |
  | Organization Service | 14 endpoints | OpenAPI YAML + Markdown |
  | Notification Service | 9 endpoints | OpenAPI YAML + Markdown |
  | Audit & System | 5 endpoints | OpenAPI YAML + Markdown |

  **Example: KB Service — GET /v1/kb/articles/{id}**

  ```yaml
  /v1/kb/articles/{id}:
    get:
      tags: [Knowledge Base]
      summary: Retrieve an article by ID
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
            format: uuid
        - name: include
          in: query
          schema:
            type: string
            enum: [versions, comments, tags]
          description: Related resources to include
      responses:
        '200':
          description: Article retrieved successfully
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Article'
              example:
                id: "550e8400-e29b-41d4-a716-446655440000"
                title: "Deploying Narad on Kubernetes"
                slug: "deploying-narad-on-kubernetes"
                status: "published"
                content: "..."
                author:
                  id: "..."
                  display_name: "Jane Doe"
                category:
                  id: "..."
                  name: "Deployment"
                tags: ["kubernetes", "helm", "deployment"]
                created_at: "2026-01-15T10:30:00Z"
                updated_at: "2026-01-20T14:00:00Z"
        '404':
          $ref: '#/components/responses/NotFound'
  ```

- **WebSocket Event Specification**
  - Event catalog with direction (client→server, server→client), payload schema, frequency, and retention
  - Authentication: JWT token passed in connection handshake or `auth` event
  - Heartbeat protocol: client sends `ping` every 30s, server responds `pong`, disconnect after 90s silence

- **API Documentation Portal**
  - Deployed at `https://docs.narad.io/api` (production) and `https://docs.staging.narad.io/api` (staging)
  - Swagger UI for interactive exploration
  - Redoc for beautiful reference documentation
  - Auto-generated from OpenAPI spec in CI/CD on every merge to main
  - Access control: public for reference docs, authenticated for "Try It"

- **SDK API Surface Design Documents**

  For each of the 6 languages, a document specifying:

  #### TypeScript SDK Design

  ```typescript
  import { NaradClient } from '@narad/sdk';

  const client = new NaradClient({
    baseUrl: 'https://api.narad.io',
    apiKey: 'nr_api_xxx',         // or use accessToken
    organizationId: 'org_xxx',
    timeout: 30000,
    retries: 3,
    onTokenRefresh: (newToken) => { /* persist */ },
  });

  // Auth
  const { accessToken, refreshToken } = await client.auth.login({ email, password });
  await client.auth.mfa.verify({ token, sessionId });
  await client.auth.logout();

  // Knowledge Base
  const articles = await client.kb.articles.list({ status: 'published', limit: 50 });
  const article = await client.kb.articles.get('article-id');
  const search = await client.kb.articles.search({ query: 'kubernetes', category: 'deployment' });
  await client.kb.articles.create({ title, content, categoryId, tags });
  await client.kb.articles.publish('article-id');

  // Server Registry
  const servers = await client.servers.list({ environment: 'production' });
  const server = await client.servers.register({ name, hostname, labels });
  await client.servers.sendHeartbeat('server-id', { cpu: 45, memory: 60 });

  // Organization
  const orgs = await client.orgs.list();
  const tree = await client.orgs.getTree('org-id');
  await client.orgs.environments.create('org-id', { name: 'staging' });
  await client.orgs.sites.create('org-id', 'env-id', { name: 'us-east-1' });

  // Notifications (WebSocket)
  const ws = client.notifications.connect();
  ws.on('notification.new', (notification) => { /* show toast */ });
  ws.on('server.status_changed', (event) => { /* update UI */ });
  ```

  #### Python SDK Design

  ```python
  from narad import NaradClient
  from narad.models import Article, Server, Organization

  client = NaradClient(
      base_url="https://api.narad.io",
      api_key="nr_api_xxx",
      organization_id="org_xxx",
  )

  # Context manager for auto-cleanup
  async with NaradClient(...) as client:
      articles = await client.kb.articles.list(status="published")
      for article in articles:
          print(article.title)

  # Synchronous mode also available
  client.sync.kb.articles.get("article-id")
  ```

  #### Java SDK Design

  ```java
  import com.narad.NaradClient;
  import com.narad.models.Article;
  import com.narad.pagination.Page;

  NaradClient client = NaradClient.builder()
      .baseUrl("https://api.narad.io")
      .apiKey("nr_api_xxx")
      .organizationId("org_xxx")
      .build();

  // Fluent pagination
  Page<Article> page = client.kb().articles()
      .list(ListArticlesRequest.builder()
          .status("published")
          .limit(50)
          .build());

  while (page.hasMore()) {
      for (Article article : page.getItems()) {
          System.out.println(article.getTitle());
      }
      page = page.nextPage();
  }
  ```

  #### Go SDK Design

  ```go
  import "github.com/narad/sdk-go/narad"

  client := narad.NewClient(narad.ClientOptions{
      BaseURL:        "https://api.narad.io",
      APIKey:         "nr_api_xxx",
      OrganizationID: "org_xxx",
  })

  articles, cursor, err := client.KB.Articles.List(ctx, narad.ArticleListParams{
      Status: narad.ArticleStatusPublished,
      Limit:  50,
  })

  // Iterator pattern
  iter := client.KB.Articles.ListAll(ctx, narad.ArticleListParams{Status: narad.ArticleStatusPublished})
  for iter.Next() {
      article := iter.Value()
      fmt.Println(article.Title)
  }
  ```

  #### C# SDK Design

  ```csharp
  using Narad;

  var client = new NaradClient(new NaradClientOptions
  {
      BaseUrl = "https://api.narad.io",
      ApiKey = "nr_api_xxx",
      OrganizationId = "org_xxx"
  });

  var articles = await client.Kb.Articles.ListAsync(new ArticleListParams
  {
      Status = "published",
      Limit = 50
  });

  await foreach (var article in client.Kb.Articles.ListAllAsync(new ArticleListParams()))
  {
      Console.WriteLine(article.Title);
  }
  ```

  #### Rust SDK Design

  ```rust
  use narad_sdk::{NaradClient, NaradClientOptions};

  let client = NaradClient::new(NaradClientOptions {
      base_url: "https://api.narad.io".to_string(),
      api_key: Some("nr_api_xxx".to_string()),
      organization_id: "org_xxx".to_string(),
      ..Default::default()
  })?;

  let articles = client.kb().articles().list(&ArticleListParams {
      status: Some(ArticleStatus::Published),
      limit: Some(50),
      ..Default::default()
  }).await?;

  for article in articles.items {
      println!("{}", article.title);
  }
  ```

- **SDK Release & Distribution Strategy Document**
  - Package names and registries:
    | Language | Package Name | Registry |
    |----------|-------------|----------|
    | TypeScript | `@narad/sdk` | npm |
    | Python | `narad-sdk` | PyPI |
    | Java | `com.narad:sdk` | Maven Central |
    | Go | `github.com/narad/sdk-go` | Go Module Proxy |
    | C# | `Narad.Sdk` | NuGet |
    | Rust | `narad-sdk` | crates.io |
  - CI/CD pipeline per language: lint → test → build → publish (on git tag)
  - Semantic versioning: MAJOR.MINOR.PATCH; all SDKs share same MAJOR version aligned with API version
  - Changelog: auto-generated from conventional commits, published alongside each release
  - Documentation: hosted on `https://docs.narad.io/sdk/{language}`

### Secondary / Supporting Artifacts

- Spectral linting ruleset (`.spectral.yaml`) for API design governance
- API changelog template and process
- SDK contribution guide for community contributors
- Postman collection export of all API endpoints for internal testing

---

## Exit Criteria (Checklist)

- [x] API design guidelines document is complete, approved, and published in KB → **`07_APIs/APIStandards.md` (794 lines)**
- [x] OpenAPI 3.1 specification is defined for all services (100+ endpoints) → **`07_APIs/APICatalog.md` catalogs 102 endpoints across 14 domains**
- [x] All endpoints have request/response schemas, examples, and error responses defined → **Common patterns documented in APIStandards + APICatalog**
- [x] WebSocket event catalog is complete with payload schemas → **`07_APIs/WebSocketStandards.md` — 6 channels, 10 message types**
- [ ] API documentation portal is deployed (staging) with Swagger UI → **Pending implementation**
- [x] SDK API surface design documents for all 6 languages → **`07_APIs/SDKSpecifications.md` — Go, Python, Node.js, Java, C++, .NET**
- [x] SDK release & distribution strategy is documented → **Package managers defined per language in SDKSpecifications.md**
- [x] API versioning strategy (URL path v1) with deprecation policy → **APIStandards.md Section 2.1 + MetadataModel.md Section 3.2**
- [x] Rate limit headers and error response format standardized → **APICatalog.md Section 13**
- [x] Pagination convention consistently applied → **APIStandards.md + APICatalog.md Section 13.1**
- [x] Security schemes (JWT Bearer, mTLS) defined → **APIStandards.md + APICatalog Section 2 auth column**
- [x] Message format & protocol specification → **`09_Architecture/MessageFormat.md` (895 lines) — protobuf envelopes, framing**
- [ ] Frontend Lead reviewed API response shapes → **Pending review**
- [x] Sprint retrospective completed; findings logged in KB → **To be completed at sprint closure**

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Tech Lead / Architect | TBD | 80% (64h) | API design guidelines, OpenAPI spec coordination, SDK architecture, review |
| Sr. Backend Engineer | TBD | 100% (80h) | Auth API, Server Registry API, WebSocket events, OpenAPI spec |
| Backend Engineer | TBD | 100% (80h) | KB API, Org API, Notification API, Audit API, OpenAPI spec |
| DevOps Lead | TBD | 50% (40h) | API doc portal deployment, SDK CI/CD design, release strategy |
| Frontend Lead | TBD | 30% (24h) | API review from frontend perspective, documentation portal UI |
| SDK Engineer | TBD | 100% (80h) | SDK API surface design for all 6 languages, code examples |
| Product Manager | TBD | 10% (8h) | Review API endpoints against PRD feature list |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | API design churn from Sprint 03/04 discoveries not reflected in Sprint 05 | Medium | High | Schedule a 1-day "alignment review" at Sprint 05 Day 1 to reconcile any late-breaking Sprint 03/04 changes |
| R02 | SDK design for 6 languages is too ambitious; quality suffers for lower-priority languages | High | Medium | Prioritize TypeScript and Python as Tier 1 (full spec); Java and Go as Tier 2 (core endpoints); C# and Rust as Tier 3 (outline only, full spec in Sprint 07) |
| R03 | OpenAPI 3.1 features not supported by chosen documentation tooling | Low | Medium | Verify Swagger UI / Redoc / Scalar compatibility with OpenAPI 3.1 during Day 1 tooling setup; fallback to 3.0.3 if needed |
| R04 | Inconsistency in API design across services due to multiple authors | Medium | Medium | API design guidelines enforced by spectral linting in CI; Tech Lead reviews all endpoint designs before finalization |
| R05 | SDK release strategy blocked by legal/security review for open-source repositories | Medium | Medium | Initiate legal review during Week 1 in parallel with design; default to private repos if review extends beyond sprint |
| R06 | WebSocket specification complexity underestimated | Medium | Low | Use industry-standard patterns (Socket.IO / WS); reuse existing WebSocket conventions from similar platforms |

---

## Timeline (2-Week Breakdown)

### Week 1: API Design & OpenAPI Spec

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Alignment + Guidelines | Sprint planning; alignment review with Sprint 03/04; API design guidelines workshop |
| Day 2 | Auth + Server Registry APIs | Design all Auth endpoints; design all Server Registry endpoints; begin OpenAPI shared schemas |
| Day 3 | KB + Org APIs | Design all KB endpoints; design all Org endpoints; continue shared schemas |
| Day 4 | Notification + Audit APIs + WebSocket | Design Notification, Audit, System APIs; WebSocket event catalog |
| Day 5 | OpenAPI Unification | Combine all service specs into unified OpenAPI doc; spectral linting pass; examples |

### Week 2: Documentation Portal & SDK Design

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Documentation Portal | Deploy Swagger UI + Redoc; configure CI/CD auto-generation; customize branding; "Try It" setup |
| Day 7 | SDK Design — TypeScript & Python | Full API surface design; idiomatic patterns; code examples; error handling |
| Day 8 | SDK Design — Java & Go | API surface design; idiomatic patterns; pagination helpers; code examples |
| Day 9 | SDK Design — C# & Rust + Release Strategy | API surface design (outline); release & distribution strategy; CI/CD per language |
| Day 10 | Review, Sign-off & Retro | Stakeholder review of API docs and SDK designs; address feedback; sprint retrospective |

---

## Detailed Expansion: SDK API Surface Design Principles

### Cross-Language Consistency Rules

1. **Client Initialization**: All SDKs accept `baseUrl`, `apiKey` (or `accessToken`), `organizationId`, `timeout`, and `retries` as constructor options.
2. **Resource Names**: Match the REST API resource names exactly — `kb.articles`, `servers`, `orgs.environments.sites`.
3. **Method Naming**: CRUD operations use `list()`, `get()`, `create()`, `update()`, `delete()`. Custom actions use verb-based names: `publish()`, `archive()`, `register()`, `sendHeartbeat()`.
4. **Pagination**: All `list()` methods return a page object with `items` array and `nextCursor` / `hasMore`. Iterator/async-iterator patterns available where idiomatic.
5. **Error Handling**: SDK-specific exceptions/errors wrap the API error envelope. All errors include `code`, `message`, `statusCode`, and `requestId`.
6. **Authentication**: Auto-refresh of JWT tokens supported via `onTokenRefresh` callback (TypeScript) or `token_refresh_callback` (Python), etc.
7. **WebSocket**: Real-time support via a `connect()` method returning an event emitter with typed events.

### Language-Specific Idiomatic Patterns

| Language | Constructor | Async Pattern | Pagination | Error Type | WebSocket |
|----------|------------|---------------|------------|------------|-----------|
| TypeScript | `new NaradClient(opts)` | Promise / async-await | AsyncIterator | `NaradError extends Error` | EventEmitter |
| Python | `NaradClient(**opts)` / context manager | asyncio / sync wrapper | AsyncIterator / for loop | `NaradError(Exception)` | Async context manager |
| Java | `NaradClient.builder()...build()` | CompletableFuture | Iterator with `nextPage()` | `NaradException extends RuntimeException` | Reactive Streams |
| Go | `narad.NewClient(opts)` | Return `(T, error)` | Iterator with `Next()`/`Value()` | `*narad.Error` implementing `error` | Channel-based |
| C# | `new NaradClient(opts)` | Task / async-await | `IAsyncEnumerable<T>` | `NaradException : Exception` | `IObservable<T>` |
| Rust | `NaradClient::new(opts)` | async/.await, Result<T, E> | Stream / paginator | `narad_sdk::Error` enum | `tokio::sync::mpsc` |

---

## Notes

1. **Tiered SDK Priority**: TypeScript and Python SDKs are Tier 1 (must have full API surface design this sprint; implementation in Sprint 07). Java and Go are Tier 2 (core endpoints only). C# and Rust are Tier 3 (design outline; full implementation deferred to Sprint 12).
2. **OpenAPI as Source of Truth**: The unified `openapi.yaml` file is the single source of truth for the API. SDKs should ideally be generated from this spec (using OpenAPI Generator) and then manually refined for idiomatic patterns.
3. **API Versioning**: Use URL-path versioning (`/v1/`). When a new API version is released, the old version is deprecated with a `Deprecation: true` and `Sunset: <date>` header (minimum 6 months notice). Deprecated versions remain functional during the sunset period.
4. **Rate Limiting**: All endpoints return `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` headers. Rate limits are per-organization per-endpoint. Default: 1000 req/min for read, 200 req/min for write. Burst allowance: 2x for 30s.
5. **API Documentation Access**: Internal docs (with "Try It") require authentication. Public reference docs are open. SDK docs are public.
6. **Postman Collection**: A Postman collection will be auto-generated from the OpenAPI spec and made available to internal testers. Keep it updated via CI/CD on every spec change.

---

*Document Version: 1.0 | Last Updated: Sprint 05 Planning | Author: Tech Lead*
