# Sprint 09: Organization / Environment / Site Management

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 09 / 30 |
| **Phase** | Phase 2 — Core Build |
| **Sprint Name** | Organization / Environment / Site Management |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **86 Hours** |
| **Start Date** | Week 17, Day 1 |
| **End Date** | Week 18, Day 10 |

## Objectives

1. Implement the full Organization Service backend supporting multi-tenancy with organization, environment, and site hierarchical management.
2. Build the organization hierarchy frontend: tree navigation, CRUD interfaces for orgs, environments, and sites.
3. Implement environment and site configuration management (variables, settings, metadata).
4. Implement site-to-server assignment and management.
5. Build the multi-tenancy isolation layer ensuring strict data separation between organizations.
6. Integrate RBAC scope restrictions (from Sprint 08) with the org hierarchy for fine-grained access control.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| Org Service API specification (OpenAPI) | Sprint 05 | Must be complete |
| Org Service database schema (organizations, environments, sites) | Sprint 04 | Must be complete |
| RBAC system with scope-based restrictions | Sprint 08 | Must be complete |
| Design System components (Figma library) | Sprint 02 | Must be complete |
| Org management wireframes | Sprint 02 | Must be complete |
| Multi-tenancy architecture decision | Sprint 03 | Must be complete |
| Server Registry Service (for site-server assignment) | Sprint 10 | In parallel; stub server endpoints in Sprint 09 |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP09-T01** | Scaffold Organization Service NestJS project — module structure, TypeORM/Prisma integration, entities (Organization, Environment, Site, OrgMembership, SiteServerAssignment). Set up multi-tenancy data isolation layer (organization_id filter on all queries — enforced via TypeORM subscriber or Prisma middleware) | Development | 8h | Sr. Backend Engineer |
| **SP09-T02** | Implement Organization CRUD — `POST /orgs`: create organization (name, slug, billing plan, settings JSONB). `GET /orgs`: list organizations for the authenticated user. `GET /orgs/{id}`: get org details. `PATCH /orgs/{id}`: update org settings, name, metadata. `DELETE /orgs/{id}`: soft-delete org (cascade soft-delete to all env/sites). Slug generation (URL-friendly, unique globally). Organization settings: timezone, default language, security policies, feature flags (org-level) | Development | 8h | Backend Engineer |
| **SP09-T03** | Implement Environment CRUD — `POST /orgs/{orgId}/environments`: create environment (name, type: development/staging/production/demo, description, settings JSONB, sort_order). `GET /orgs/{orgId}/environments`: list environments under org (sorted by sort_order). `GET /orgs/{orgId}/environments/{envId}`: get env details. `PATCH /orgs/{orgId}/environments/{envId}`: update env. `DELETE /orgs/{orgId}/environments/{envId}`: soft-delete env (cascade to sites). Environment-specific settings: deployment config, monitoring thresholds, notification rules | Development | 8h | Backend Engineer |
| **SP09-T04** | Implement Site CRUD — `POST /orgs/{orgId}/environments/{envId}/sites`: create site (name, slug, location/region, description, settings JSONB). `GET /orgs/{orgId}/environments/{envId}/sites`: list sites under environment. `GET /orgs/{orgId}/environments/{envId}/sites/{siteId}`: get site details including assigned servers. `PATCH`: update site. `DELETE`: soft-delete site. Slug must be unique within the environment. Site settings: network config, resource limits, tags/labels for grouping | Development | 8h | Backend Engineer |
| **SP09-T05** | Implement Site-Server Assignment — `POST /sites/{siteId}/servers`: assign one or more servers to a site. Validate server exists and belongs to the same org. Prevent duplicate assignments. `GET /sites/{siteId}/servers`: list servers assigned to a site with health status summary. `DELETE /sites/{siteId}/servers/{serverId}`: unassign server from site. `GET /servers/{serverId}/sites`: list sites a server belongs to. Server-to-site mapping stored in `site_server_assignments` table with assigned_at, assigned_by metadata | Development | 6h | Backend Engineer |
| **SP09-T06** | Implement Organization Hierarchy Tree — `GET /orgs/{id}/tree`: return full hierarchy tree: org → environments → sites → servers (with health status). Use recursive CTE for efficient tree generation. Cache tree structure in Redis (invalidate on org/env/site changes). Support depth parameter to limit tree depth for performance. Tree node includes: id, type, name, slug, children_count, health_status (for sites with servers) | Development | 8h | Sr. Backend Engineer |
| **SP09-T07** | Implement Multi-Tenancy Data Isolation — Row-Level Security (RLS) on PostgreSQL: `ALTER TABLE organizations ENABLE ROW LEVEL SECURITY; CREATE POLICY org_isolation ON organizations USING (id = current_setting('app.current_org_id')::uuid);` Apply similar policies to all org-scoped tables. Application-level: TypeORM subscriber that auto-sets `organization_id` on INSERT and auto-filters by `organization_id` on SELECT (using `@Filter('organization_id')` or global interceptor). Implement cross-tenant access prevention tests | Development | 10h | Sr. Backend Engineer |
| **SP09-T08** | Build Org Hierarchy Frontend — Pages: `/admin/org` (org settings), `/admin/org/environments` (environment list), `/admin/org/environments/{envId}` (environment detail), `/admin/org/environments/{envId}/sites/{siteId}` (site detail). Components: `OrgHierarchyTree` (interactive tree with expand/collapse, drag-and-drop for reordering envs/sites — deferred to Sprint 18), `EnvironmentCard`, `SiteCard`, `CreateOrgDialog`, `CreateEnvironmentDialog`, `CreateSiteDialog`, `SiteServerList`, `AssignServerDialog` | Development | 14h | Frontend Engineer |
| **SP09-T09** | Integration Testing & Multi-Tenancy Validation — Test full CRUD for orgs, environments, sites. Test hierarchy tree generation with varying depths. Test site-server assignment and unassignment. Test multi-tenancy isolation: user in Org A cannot see/access resources in Org B (even with direct API calls). Test RBAC scope restrictions: user scoped to Environment A cannot see sites in Environment B. Test cascade soft-delete (delete org → all env/sites soft-deleted). Test concurrent operations on same org hierarchy | Testing | 10h | QA Engineer |

> **Total: 86 Hours** across 9 tasks. Staffed by Sr. Backend Engineer, 2x Backend Engineer, Frontend Engineer, QA Engineer.

---

## Deliverables

### Primary Deliverables

- **Organization Service Backend (NestJS)**
  - Full CRUD for Organizations, Environments, and Sites
  - Site-to-Server assignment management
  - Organization hierarchy tree endpoint with caching
  - Multi-tenancy data isolation (RLS + application-level filtering)
  - Integration with RBAC scope restrictions from Sprint 08
  - Slug auto-generation and uniqueness enforcement
  - Cascade soft-delete across the hierarchy

- **Organization Hierarchy Frontend (Next.js)**
  - `/admin/org` — Organization settings page: name, slug, billing plan, timezone, security settings
  - `/admin/org/environments` — Environment list with type badges, server counts, health overview
  - `/admin/org/environments/{envId}` — Environment detail: settings, site list, server summary
  - `/admin/org/environments/{envId}/sites/{siteId}` — Site detail: settings, assigned servers with health, server assignment management
  - Interactive tree sidebar component for navigating org hierarchy (reusable across all admin pages)
  - Modal dialogs for create/edit operations on orgs, environments, and sites

- **Multi-Tenancy Isolation Layer**
  - PostgreSQL Row-Level Security policies on all org-scoped tables
  - Application-level middleware that extracts and sets the current organization context
  - TypeORM subscriber / Prisma middleware for automatic organization_id injection and filtering
  - Cross-tenant access prevention verification

- **Site-Server Assignment System**
  - Many-to-many relationship between sites and servers
  - Assignment and unassignment endpoints with validation
  - Server health status aggregation at site level
  - Server count and status summary in tree nodes

- **Integration Tests**
  - Complete CRUD test suite for all hierarchy levels
  - Hierarchy tree generation tests
  - Site-server assignment tests
  - Multi-tenancy isolation tests (cross-org access attempts)
  - RBAC scope restriction tests
  - Cascade delete tests

### Secondary / Supporting Artifacts

- Organization Service README with setup instructions
- Swagger UI auto-generated documentation
- Multi-tenancy isolation verification report
- Hierarchy tree performance benchmark (target: <200ms for org with 50 envs, 500 sites, 2000 servers)

---

## Exit Criteria (Checklist)

- [ ] Organization CRUD works: create, read, update, soft-delete organizations
- [ ] Environment CRUD works: create, read, update, delete environments under an organization
- [ ] Site CRUD works: create, read, update, delete sites under an environment
- [ ] Slug generation is unique within the appropriate scope (org-level for orgs, env-level for sites)
- [ ] Organization hierarchy tree endpoint returns correct nested structure at any depth
- [ ] Site-server assignment works: assign server, list servers for site, unassign server
- [ ] Site health status summary correctly aggregates server health states
- [ ] Multi-tenancy isolation: User in Org A cannot access Org B resources via any API endpoint
- [ ] Row-Level Security policies are active on all org-scoped tables
- [ ] Application-level organization_id filtering is applied to all queries
- [ ] RBAC scope restrictions work: Environment-scoped user cannot see other environments
- [ ] Cascade soft-delete: Deleting an org soft-deletes all envs and sites; deleting env soft-deletes all sites
- [ ] Org hierarchy frontend renders correctly and matches Figma wireframes
- [ ] Hierarchy tree component supports expand/collapse and navigation
- [ ] Integration tests pass with 80%+ endpoint coverage
- [ ] No data leakage between tenants confirmed by tests
- [ ] Sprint retrospective completed; findings logged in KB

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Sr. Backend Engineer | TBD | 100% (80h) | Multi-tenancy isolation, hierarchy tree, RLS policies, performance optimization |
| Backend Engineer (1) | TBD | 100% (80h) | Organization CRUD, Environment CRUD, service scaffolding |
| Backend Engineer (2) | TBD | 75% (60h) | Site CRUD, site-server assignment, slug generation |
| Frontend Engineer | TBD | 100% (80h) | Org hierarchy frontend (all pages, tree component, modals) |
| QA Engineer | TBD | 60% (48h) | Integration tests, multi-tenancy validation, cross-tenant security tests |
| UX Lead | TBD | 10% (8h) | Design review of org hierarchy frontend |
| Tech Lead | TBD | 15% (12h) | Architecture review, multi-tenancy design validation |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | Row-Level Security implementation conflicts with TypeORM/Prisma query generation causing unexpected query failures | Medium | High | Test all generated queries with RLS enabled early (Day 3 of Week 1); maintain a bypass for complex reporting queries that need cross-org access (with audit) |
| R02 | Hierarchy tree performance degrades with large org structures (500+ sites, 2000+ servers) | Medium | Medium | Implement Redis caching with smart invalidation (only invalidate affected branches); use materialized path pattern (`/org-1/env-2/site-5/`) for faster tree queries |
| R03 | Slug collision handling during concurrent org/site creation causes race conditions | Low | Medium | Use database unique constraint + retry on collision; generate slug with random suffix fallback (`my-site-a3x9`) |
| R04 | Site-server assignment validation fails when Server Registry Service is unavailable | Low | Medium | Cache server basic info (id, name, org_id) in Org Service via event consumption from Server Registry; use stale cache if SR is temporarily unavailable |
| R05 | Cascade soft-delete does not properly handle all related entities, leaving orphaned records | Medium | High | Use database-level ON DELETE triggers or application-level cascade logic; integration test covering all entity types |
| R06 | Multi-tenancy isolation has a subtle bypass (e.g., through nested includes in TypeORM/Prisma) | Medium | Critical | Comprehensive security test suite attempting access from different tenant contexts; use automated test that runs after every migration |

---

## Timeline (2-Week Breakdown)

### Week 1: Backend — Core Hierarchy Management

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Scaffolding | Sprint planning; NestJS scaffolding; entity definitions; multi-tenancy middleware setup |
| Day 2 | Organization CRUD | Organization entity, service, controller, DTOs; slug generation; settings management |
| Day 3 | Environment CRUD | Environment entity, service, controller; org-env parent-child relationship; type management |
| Day 4 | Site CRUD | Site entity, service, controller; env-site relationship; slug uniqueness within env |
| Day 5 | Site-Server Assignment + Hierarchy Tree | Assignment entity, assignment logic; tree endpoint with recursive CTE; Redis caching |

### Week 2: Multi-Tenancy, Frontend & Testing

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Multi-Tenancy Isolation | RLS policies on all tables; application-level filtering; cross-tenant test suite |
| Day 7 | Frontend — Org & Environment Pages | Org settings page; environment list; create/edit modals; hierarchy tree sidebar |
| Day 8 | Frontend — Site Pages & Server Assignment | Site detail page; server list; assign/unassign server dialog; health status display |
| Day 9 | Integration Testing | Full CRUD tests; hierarchy tree tests; multi-tenancy tests; cascade delete tests |
| Day 10 | Polish, Review & Retro | Bug fixes; code review; design review; performance testing; sprint retrospective |

---

## Detailed Expansion: Multi-Tenancy Design

### Isolation Strategy

```
┌─────────────────────────────────────────────────────────┐
│                     PostgreSQL                          │
│                                                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐     │
│  │   Org A     │  │   Org B     │  │   Org C     │     │
│  │  (RLS)      │  │  (RLS)      │  │  (RLS)      │     │
│  │             │  │             │  │             │     │
│  │ envs, sites,│  │ envs, sites,│  │ envs, sites,│     │
│  │ servers     │  │ servers     │  │ servers     │     │
│  └─────────────┘  └─────────────┘  └─────────────┘     │
│                                                         │
│  Shared Schema with Row-Level Security (RLS)           │
│  Partitioning: Not required at this scale              │
└─────────────────────────────────────────────────────────┘
```

### RLS Policy Example

```sql
-- Enable RLS on organization-scoped tables
ALTER TABLE organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE environments ENABLE ROW LEVEL SECURITY;
ALTER TABLE sites ENABLE ROW LEVEL SECURITY;
ALTER TABLE site_server_assignments ENABLE ROW LEVEL SECURITY;

-- Policy: Users can only access rows in their own organization
CREATE POLICY org_isolation_organizations ON organizations
  FOR ALL
  USING (id = current_setting('app.current_org_id')::uuid);

CREATE POLICY org_isolation_environments ON environments
  FOR ALL
  USING (organization_id = current_setting('app.current_org_id')::uuid);

CREATE POLICY org_isolation_sites ON sites
  FOR ALL
  USING (organization_id = current_setting('app.current_org_id')::uuid);

-- Application sets the org context at the start of each request
-- SET app.current_org_id = 'uuid-of-org';
```

### Application-Level Middleware

```typescript
// org-context.interceptor.ts
@Injectable()
export class OrgContextInterceptor implements NestInterceptor {
  intercept(context: ExecutionContext, next: CallHandler): Observable<any> {
    const request = context.switchToHttp().getRequest();
    const user = request.user; // From JWT AuthGuard
    const orgId = request.params.orgId || request.headers['x-org-id'] || user.org_id;

    // Set PostgreSQL session variable for RLS
    await this.dataSource.query(
      `SET app.current_org_id = '${orgId}'`
    );

    // Also attach to request for application-level checks
    request.currentOrgId = orgId;

    return next.handle();
  }
}

// Auto-filter queries by organization_id
@Injectable()
export class OrgFilterSubscriber implements EntitySubscriberInterface {
  beforeInsert(event: InsertEvent<any>) {
    if (event.entity.organization_id === undefined && event.queryRunner.data?.orgId) {
      event.entity.organization_id = event.queryRunner.data.orgId;
    }
  }
}
```

### Hierarchy Tree Response Format

```json
{
  "organization": {
    "id": "uuid",
    "name": "Acme Corp",
    "slug": "acme-corp",
    "environments": [
      {
        "id": "uuid",
        "name": "Production",
        "type": "production",
        "sort_order": 0,
        "sites": [
          {
            "id": "uuid",
            "name": "us-east-1",
            "slug": "us-east-1",
            "location": "AWS us-east-1",
            "server_count": 42,
            "healthy_servers": 40,
            "unhealthy_servers": 2,
            "servers": []  // Only populated if depth >= 3
          }
        ]
      },
      {
        "id": "uuid",
        "name": "Staging",
        "type": "staging",
        "sort_order": 1,
        "sites": []
      }
    ]
  }
}
```

---

## Notes

1. **Slug Strategy**: Organization slugs must be globally unique (used in URLs: `narad.io/org/acme-corp`). Environment slugs are unique within an org. Site slugs are unique within an environment. Slug format: lowercase alphanumeric + hyphens, 3-63 characters.
2. **Environment Types**: Predefined types: `development`, `staging`, `production`, `demo`, `dr` (disaster recovery). Each type can have different default settings (e.g., production environments require approval for deletions). Types are validated against an enum.
3. **Cascade Soft-Delete**: When an org is soft-deleted (`deleted_at` set), all child environments and sites also get `deleted_at` set. Active checks add `WHERE deleted_at IS NULL` to all queries. Hard delete is a separate admin-only operation that runs as a background job after a 30-day grace period.
4. **Organization Settings JSONB**: Store flexible key-value settings as JSONB. Typed settings (timezone, security policies) are parsed into a typed config object. Unknown keys are preserved for forward compatibility.
5. **Site Health Summary**: Calculated by aggregating server health status from the Server Registry Service. Cached in Redis with a 60-second TTL. If Server Registry is unavailable, show "unknown" status with last known values.
6. **Cross-Service Events**: When org structure changes (create/update/delete), emit events to RabbitMQ: `org.created`, `org.updated`, `org.deleted`, `environment.created`, etc. Other services (KB, Server Registry) listen and update their cached org context.
7. **Billing Integration**: While not in scope for Sprint 09, the organization entity includes a `billing_plan` field (free/pro/enterprise) and `billing_status` for future integration with a billing service.

---

*Document Version: 1.0 | Last Updated: Sprint 09 Planning | Author: Tech Lead*
