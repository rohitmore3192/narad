# Sprint 08: RBAC & User Management

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 08 / 30 |
| **Phase** | Phase 2 — Core Build |
| **Sprint Name** | RBAC & User Management |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **86 Hours** |
| **Start Date** | Week 15, Day 1 |
| **End Date** | Week 16, Day 10 |

## Objectives

1. Implement Role-Based Access Control (RBAC) with predefined roles (Admin, Editor, Viewer, Agent) and a flexible permission system supporting custom roles.
2. Implement scope-based access restrictions: organization-level, environment-level, and site-level resource scoping.
3. Build the User Management backend (invite users, manage members, assign roles, deactivate/reactivate, bulk operations).
4. Build the User Management frontend admin panel: user list, role assignment, invitation flow, activity log.
5. Integrate RBAC guards across all existing services (KB Service, Auth Service) to enforce permission checks on every API request.
6. Implement permission audit logging to track who accessed what and when.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| Auth Service (JWT with role/permission claims) | Sprint 07 | Must be complete |
| KB Service API (to apply RBAC to) | Sprint 06 | Must be complete |
| Design System components (Figma library) | Sprint 02 | Must be complete |
| User Management database schema (users, org_memberships, invitations) | Sprint 04 | Must be complete |
| Admin panel wireframes | Sprint 02 | Must be complete |
| API design guidelines (standardized endpoints) | Sprint 05 | Must be complete |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP08-T01** | Define RBAC Permission Matrix — minimum 40 permissions across modules: `auth:*`, `kb:*`, `servers:*`, `org:*`, `notifications:*`, `audit:*`, `admin:*`. Action types: `create`, `read`, `update`, `delete`, `manage`. Map 4 predefined roles to permission sets. Design custom role schema (organization-scoped, user-defined permission combinations) | Architecture + Design | 8h | Tech Lead + Product Manager |
| **SP08-T02** | Implement Permission Entity & Service — Database entities: `roles` (id, org_id, name, description, is_system, permissions JSONB), `user_roles` (user_id, role_id, org_id). Service: CRUD for custom roles, assign/revoke roles, compute effective permissions (merge role permissions + direct user overrides), permission check method `hasPermission(userId, orgId, permission)` | Development | 10h | Sr. Backend Engineer |
| **SP08-T03** | Implement Scope-Based Access Restrictions — Scope levels: Organization (broadest), Environment, Site (narrowest). Resource ownership: every resource belongs to an org/env/site hierarchy. Scope resolution: user's role at org level grants access to all child envs/sites, unless explicitly restricted. Implement `@RequirePermission(permission, scope)` decorator that validates: (a) user has the permission, (b) user's scope includes the requested resource | Development | 12h | Sr. Backend Engineer |
| **SP08-T04** | Implement Permission Guards for all services — Create shared NestJS library `@narad/authz` containing: `PermissionsGuard`, `@Permissions()` decorator, `@ResourceScope()` decorator, scope resolution pipe. Integrate into Auth Service, KB Service, and Server Registry Service (when built). Apply guards to all protected endpoints with appropriate permission requirements | Development | 10h | Backend Engineer |
| **SP08-T05** | Implement User Invitation Flow — `POST /orgs/{id}/invitations`: admin invites user by email with role assignment. Generate invitation token (JWT, 7d expiry). Send invitation email. `POST /auth/accept-invitation`: validate token, create user if new, assign role, add to org. `GET /orgs/{id}/invitations`: list pending/accepted/expired invitations. `DELETE /orgs/{id}/invitations/{invitationId}`: revoke invitation | Development | 8h | Backend Engineer |
| **SP08-T06** | Implement User Management CRUD — `GET /orgs/{id}/members`: list members with roles, status, last active. `PATCH /orgs/{id}/members/{userId}`: update role, custom permissions. `POST /orgs/{id}/members/{userId}/deactivate`: soft-deactivate user (revoke sessions, mark inactive). `POST /orgs/{id}/members/{userId}/reactivate`: reactivate user. `DELETE /orgs/{id}/members/{userId}`: remove user from org (hard delete membership). Bulk operations: invite multiple, role change multiple, deactivate multiple | Development | 8h | Backend Engineer |
| **SP08-T07** | Implement User Profile & Settings — `GET /auth/profile`: get current user profile. `PATCH /auth/profile`: update display name, avatar, preferences. `GET /auth/preferences`: get user preferences (theme, language, notification settings). `PATCH /auth/preferences`: update preferences. Avatar upload (deferred to Sprint 12 File Management; use Gravatar URL in Sprint 08) | Development | 4h | Backend Engineer |
| **SP08-T08** | Build Admin Panel — User Management Frontend — Pages: `/admin/users` (user list with search, filter by role/status, sort), `/admin/users/invite` (invitation form), `/admin/users/{id}` (user detail: profile, roles, permissions, activity log, sessions). Components: `UserTable`, `UserDetailPanel`, `InviteUserDialog`, `RoleSelect`, `PermissionMatrix`, `UserActivityLog`. Use Design System DataTable, Modal, Form components | Development | 14h | Frontend Engineer |
| **SP08-T09** | Build Role Management Frontend — Pages: `/admin/roles` (role list), `/admin/roles/new` (create custom role), `/admin/roles/{id}` (edit role permissions). Components: `RoleList`, `RoleEditor`, `PermissionCheckboxGrid` (module vs action matrix), `RoleAssignment`. Visualize permission inheritance (role → user → effective permissions) | Development | 8h | Frontend Engineer |
| **SP08-T10** | Implement Permission Audit Logging — Log every permission check: timestamp, user_id, org_id, permission_requested, resource_type, resource_id, granted (boolean), scope_level. Use async logging (don't block request). Store in `permission_audit_log` table (partitioned monthly). Provide query API: `GET /audit/permissions` with filters by user, resource, outcome, date range | Development | 6h | Backend Engineer |
| **SP08-T11** | Integration Testing — Test RBAC enforcement: Admin can do everything, Editor can CRUD KB but not manage users, Viewer can only read, Agent can only access server endpoints. Test scope restrictions: user scoped to Environment A cannot access servers in Environment B. Test custom role: create role with specific permissions, assign to user, verify enforcement. Test permission elevation attempts (direct API calls bypassing UI) | Testing | 8h | QA Engineer |
| **SP08-T12** | Integrate RBAC with KB Service & Auth Service — Retrofit KB Service to use the shared `@narad/authz` library. Apply permission guards to all KB endpoints: `kb:read` for GET, `kb:write` for POST/PATCH, `kb:delete` for DELETE, `kb:manage` for publish/archive. Retrofit Auth Service endpoints: `admin:users` for user management, `admin:roles` for role management. Verify backward compatibility | Development | 6h | Sr. Backend Engineer |

> **Total: 86 Hours** across 12 tasks. Staffed by Tech Lead, Sr. Backend Engineer, 2x Backend Engineer, Frontend Engineer, QA Engineer, Product Manager.

---

## Deliverables

### Primary Deliverables

- **RBAC System — Shared Library (`@narad/authz`)**
  - `PermissionsGuard`: NestJS guard that validates JWT permissions claim against required permissions
  - `@Permissions(...permissions: string[])`: Decorator to specify required permissions on a route or controller
  - `@ResourceScope(scopeLevel)`: Decorator to specify required scope level (org / env / site)
  - `ScopeResolver`: Resolves the hierarchical scope of a requested resource
  - Published as an internal npm package for consumption by all services

- **Permission Matrix — Final Definition**

  | Module | Permission Key | Admin | Editor | Viewer | Agent |
  |--------|---------------|-------|--------|--------|-------|
  | **Auth** | `auth:read` | Yes | No | No | No |
  | | `auth:write` | Yes | No | No | No |
  | | `auth:manage` | Yes | No | No | No |
  | | `admin:users` | Yes | No | No | No |
  | | `admin:roles` | Yes | No | No | No |
  | **KB** | `kb:read` | Yes | Yes | Yes | Yes |
  | | `kb:write` | Yes | Yes | No | No |
  | | `kb:delete` | Yes | Yes | No | No |
  | | `kb:publish` | Yes | Yes | No | No |
  | | `kb:manage` | Yes | No | No | No |
  | **Servers** | `servers:read` | Yes | Yes | Yes | Yes |
  | | `servers:write` | Yes | Yes | No | No |
  | | `servers:register` | Yes | Yes | No | Yes (self only) |
  | | `servers:manage` | Yes | No | No | No |
  | **Org** | `org:read` | Yes | Yes | Yes | No |
  | | `org:write` | Yes | No | No | No |
  | | `org:manage` | Yes | No | No | No |
  | **Notifications** | `notifications:read` | Yes | Yes | Yes | No |
  | | `notifications:manage` | Yes | No | No | No |
  | **Audit** | `audit:read` | Yes | No | No | No |
  | | `audit:manage` | Yes | No | No | No |

- **User Invitation System**
  - Invitation token generation and validation
  - Acceptance flow (new user registration or existing user added to org)
  - Invitation lifecycle management (pending → accepted / expired / revoked)
  - Email notification for invitations (via RabbitMQ event → Notification Service)

- **User Management API**
  - Complete CRUD for organization members
  - Role assignment and custom permission overrides
  - Bulk operations (invite, role change, deactivate)
  - Member status tracking (active, invited, deactivated)

- **User Management Frontend**
  - `/admin/users` — Full user management table with search, filter, bulk actions
  - `/admin/users/invite` — Invitation form with role selection
  - `/admin/users/{id}` — User detail with profile, roles, permissions, activity, sessions
  - `/admin/roles` — Role list with system/custom badge
  - `/admin/roles/{id}` — Role editor with permission checkbox grid

- **Permission Audit Logging**
  - Async audit logging for all permission checks
  - Query API with filtering
  - Monthly partitioned table for performance

- **Integration Tests**
  - Full RBAC enforcement test suite
  - Scope restriction tests
  - Custom role tests
  - Permission elevation attempt tests

### Secondary / Supporting Artifacts

- RBAC design document with permission matrix and role definitions (in KB)
- Custom role creation guide for organization admins
- Permission audit log retention policy
- Migration guide for retrofitting existing services with RBAC

---

## Exit Criteria (Checklist)

- [ ] Permission matrix is finalized with 40+ permissions across 6 modules
- [ ] 4 predefined roles (Admin, Editor, Viewer, Agent) are correctly mapped to permissions
- [ ] Custom roles can be created, edited, and deleted by organization admins
- [ ] `PermissionsGuard` correctly enforces permission requirements on all protected routes
- [ ] Scope-based restrictions work: user scoped to Environment A cannot access Environment B resources
- [ ] Scope resolution correctly handles org → env → site hierarchy
- [ ] User invitation flow works end-to-end: invite → accept → assigned role → can access
- [ ] User management CRUD works: list, view, update role, deactivate, reactivate, remove
- [ ] Bulk operations work: invite multiple, change roles for multiple, deactivate multiple
- [ ] Admin panel user list displays all members with correct role badges and status indicators
- [ ] Role editor shows permission checkbox grid with correct pre-checked state for system roles
- [ ] Permission audit logs are recorded for all access decisions and are queryable
- [ ] RBAC is integrated into KB Service — all KB endpoints have appropriate permission guards
- [ ] RBAC is integrated into Auth Service — user/role management endpoints are protected
- [ ] Integration tests pass for all RBAC scenarios
- [ ] No unauthorized access possible via direct API calls (tested)
- [ ] Design review: Admin panel matches Figma wireframes
- [ ] Sprint retrospective completed; findings logged in KB

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Tech Lead | TBD | 50% (40h) | RBAC architecture, permission matrix design, shared library design |
| Sr. Backend Engineer | TBD | 100% (80h) | Permission system, scope restrictions, Guards integration, RBAC retrofit |
| Backend Engineer (1) | TBD | 100% (80h) | User invitation flow, user management CRUD, user profile |
| Backend Engineer (2) | TBD | 75% (60h) | Permission audit logging, integration tests |
| Frontend Engineer | TBD | 100% (80h) | Admin panel (user management + role management) |
| QA Engineer | TBD | 50% (40h) | RBAC integration test suite |
| Product Manager | TBD | 20% (16h) | Permission matrix review, role definition validation |
| UX Lead | TBD | 10% (8h) | Design review |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | Permission matrix is too coarse or too fine — wrong granularity causes maintenance burden or security gaps | Medium | High | Start with module-level permissions + action types; add resource-level permissions only when a concrete use case demands it; review matrix with Product Manager and Security |
| R02 | Scope-based access logic has edge cases (e.g., resource moved between scopes, user scope changed mid-session) | Medium | Medium | Require token refresh on scope change; validate scope on every request (not just at login); extensive edge-case testing |
| R03 | Permission guard performance overhead on every request is significant | Low | Medium | Cache effective permissions in Redis (5min TTL); invalidate cache on role/permission change; monitor guard execution time |
| R04 | Retrofitting existing services with RBAC breaks existing functionality | Medium | High | Apply guards incrementally; run full regression suite after each service retrofit; maintain backward compatibility during transition |
| R05 | Custom roles introduce complexity for end-users (org admins) | Medium | Low | Provide sensible defaults; UI shows "Inherited from role X" for system roles; permission descriptions are user-friendly |
| R06 | Bulk user operations timeout or partially fail, leaving inconsistent state | Low | Medium | Use database transactions; implement async bulk operations with job status tracking for large sets (>50 users) |

---

## Timeline (2-Week Breakdown)

### Week 1: RBAC Core & Backend

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Permission Matrix | Sprint planning; finalize permission matrix with stakeholders; define scope hierarchy |
| Day 2 | Permission Entity & Service | Database entities (roles, user_roles); service for CRUD, assignment, effective permission computation |
| Day 3 | Scope-Based Access | Scope resolution logic; `@RequirePermission` + `@ResourceScope` decorators; hierarchy traversal |
| Day 4 | Permission Guards Shared Library | Create `@narad/authz` package; implement PermissionsGuard; publish to internal npm |
| Day 5 | User Invitation + Management | Invitation flow (token, email, accept); user management CRUD; bulk operations |

### Week 2: Frontend, Integration & Audit

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Admin Panel — User Management | User list page, invitation dialog, user detail panel; DataTable with search/filter/sort |
| Day 7 | Admin Panel — Role Management | Role list, role editor with permission grid, custom role CRUD |
| Day 8 | RBAC Integration with Services | Retrofit KB Service with permission guards; retrofit Auth Service; regression testing |
| Day 9 | Permission Audit Logging + Integration Tests | Audit logging implementation; comprehensive RBAC integration tests; scope edge-case tests |
| Day 10 | Polish, Review & Retro | Bug fixes; code review; design review; security review of permission enforcement; sprint retrospective |

---

## Detailed Expansion: Permission Matrix & Scope Restrictions

### Permission Inheritance Model

```
User
 ├── Assigned Roles (1 or more, org-scoped)
 │    ├── System Role (Admin, Editor, Viewer, Agent)
 │    └── Custom Role (org-defined permission set)
 ├── Direct Permission Overrides (additive or subtractive)
 └── Effective Permissions = Union(Role Permissions) + Overrides

Scope Resolution:
  User assigned at Org level → Access to all Environments and Sites in that Org
  User assigned at Environment level → Access to that Environment and all its Sites
  User assigned at Site level → Access to that Site only
```

### Scope Restriction Flow

```
Request: GET /v1/servers/{serverId}
User: jane@example.com
JWT Claims: { sub: "uuid", org_id: "org-1", role: "editor", permissions: [...] }

1. PermissionsGuard checks: does user have 'servers:read'? → Yes
2. ScopeResolver checks: 
   a. Load server → server belongs to site-5
   b. Load site-5 → belongs to env-2
   c. Load env-2 → belongs to org-1
   d. User's scope: org-1 (from JWT org_id)
   e. Is site-5 within user's scope? → org-1 contains env-2 contains site-5 → Yes ✓
   f. If user was scoped to env-3 only → org-1 contains env-3, but env-3 does NOT contain site-5 → No ✗
3. Result: 403 Forbidden (if scope mismatch) or continue to controller
```

### Permission String Format

```
Format: {module}:{action}

Examples:
  kb:read              → Can read KB articles
  kb:write             → Can create/update KB articles
  kb:delete            → Can delete KB articles
  kb:publish           → Can publish articles (status transition)
  kb:manage            → Can manage categories, tags, global KB settings
  servers:read         → Can view servers
  servers:register     → Can register new servers (Agent gets self-only)
  admin:users          → Can manage organization users
  admin:roles          → Can manage custom roles
  org:manage           → Can manage org settings, environments, sites
  audit:read           → Can view audit logs
  audit:manage         → Can configure audit settings, retention
  notifications:read   → Can view notifications
  notifications:manage → Can manage notification preferences and webhooks

Wildcard:
  kb:*                 → All KB permissions
  *:*                  → Super admin (all permissions)
```

---

## Notes

1. **Least Privilege Principle**: New users default to the "Viewer" role. Admins must explicitly elevate to Editor or Admin. The "Agent" role is a special role for server agents that can only access server registration and heartbeat endpoints.
2. **Role Hierarchy for UI**: In the admin panel, show roles in a logical hierarchy: Admin > Editor > Viewer. Agent is a separate track. Custom roles are shown alongside with a "Custom" badge.
3. **Token Refresh on Role Change**: When a user's role or permissions are changed, all their active sessions should be notified. The next token refresh will pick up the new permissions. Critical permission revocations can force immediate session termination via `DELETE /auth/sessions?user_id={id}`.
4. **Shared Library Versioning**: `@narad/authz` follows semantic versioning. Breaking changes (new required decorators, changed guard interface) require a MAJOR version bump. All consuming services should pin to a specific MAJOR version.
5. **Performance**: Effective permission computation can be expensive if done on every request. Cache the computed permissions in Redis with a 5-minute TTL. Invalidate cache entries for a user when their role or custom permissions change.
6. **Audit Log Retention**: Permission audit logs are partitioned monthly. Active partitions (current + previous month) are in the hot database. Older partitions are archived to cold storage after 6 months. GDPR: audit logs contain user_id; they must be included in data deletion requests.
7. **Custom Role Limits**: To prevent permission explosion, each organization is limited to 20 custom roles. Each custom role can have a maximum of 50 permission entries.

---

*Document Version: 1.0 | Last Updated: Sprint 08 Planning | Author: Tech Lead*
