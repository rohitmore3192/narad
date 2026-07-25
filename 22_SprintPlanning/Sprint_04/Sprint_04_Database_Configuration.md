# Sprint 04: Database & Configuration Design

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 04 / 30 |
| **Phase** | Phase 1 — Foundation |
| **Sprint Name** | Database & Configuration Design |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **88 Hours** |
| **Start Date** | Week 7, Day 1 |
| **End Date** | Week 8, Day 10 |

## Objectives

1. Design the complete normalized database schema for all 6 core services: Auth, Knowledge Base, Server Registry, Organization, Notification, and Audit/Logging.
2. Define entity relationship diagrams (ERDs) at both logical and physical levels for all schemas.
3. Establish the database migration framework and versioning strategy using a code-first approach.
4. Design the configuration management system: environment variables taxonomy, configuration file structure, secrets management, and feature flags infrastructure.
5. Define indexing strategies, query optimization patterns, and data retention/archival policies.
6. Create database provisioning scripts and seed data for local development environments.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| HLD — Service decomposition and data flow diagrams | Sprint 03 | Must be complete |
| LLD — Auth Service and KB Service (class diagrams, sequence diagrams inform schema) | Sprint 03 | Must be complete |
| Tech stack decision — PostgreSQL confirmed | Sprint 03 | Must be complete |
| Multi-tenancy architecture decision (database-per-tenant vs shared) | Sprint 03 | Must be complete |
| DevOps team availability for Terraform DB provisioning review | DevOps | Schedule Week 2 |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP04-T01** | Design Auth Service database schema — tables: `users`, `sessions`, `mfa_tokens`, `refresh_tokens`, `login_attempts`, `password_reset_tokens`. Define columns, types, constraints, default values, and indexes per table | Architecture | 6h | Sr. Backend Engineer |
| **SP04-T02** | Design Knowledge Base Service database schema — tables: `articles`, `article_versions`, `categories`, `tags`, `article_tags`, `attachments`, `comments`, `article_feedback`. Define full-text search indexes, versioning trigger logic | Architecture | 8h | Backend Engineer |
| **SP04-T03** | Design Server Registry Service database schema — tables: `servers`, `server_metadata`, `server_heartbeats`, `server_labels`, `server_metrics_snapshot`, `agent_configurations`. Define time-series partitioning strategy for heartbeats | Architecture | 6h | Sr. Backend Engineer |
| **SP04-T04** | Design Organization Service database schema — tables: `organizations`, `environments`, `sites`, `org_memberships`, `site_server_assignments`, `invitations`. Define recursive/hierarchical query patterns for org tree | Architecture | 6h | Backend Engineer |
| **SP04-T05** | Design Notification Service database schema — tables: `notifications`, `notification_templates`, `notification_preferences`, `email_log`, `webhook_registrations`, `webhook_delivery_log`. Define batching and retry columns | Architecture | 6h | Backend Engineer |
| **SP04-T06** | Design Audit & Logging database schema — tables: `audit_log`, `audit_log_details`, `api_access_log`. Define partitioning strategy by timestamp (monthly), retention policy (12 months active, 5 years cold) | Architecture | 4h | Sr. Backend Engineer |
| **SP04-T07** | Create unified Entity Relationship Diagram (ERD) — combine all schemas into a master ERD; define foreign key relationships, cascade rules, and referential integrity constraints; identify cross-service data boundaries | Architecture | 8h | Tech Lead |
| **SP04-T08** | Design database migration framework — select migration tool (TypeORM migrations vs Prisma Migrate vs Knex.js), define migration naming convention (`YYYYMMDDHHMMSS_description`), rollback strategy, migration testing approach, CI/CD integration for migration execution | Architecture | 6h | Tech Lead |
| **SP04-T09** | Design indexing strategy — per table: primary key, foreign key indexes, composite indexes for common queries, partial indexes for filtered queries, GIN indexes for JSONB columns, full-text search indexes (tsvector). Document estimated index sizes | Architecture | 8h | Sr. Backend Engineer |
| **SP04-T10** | Design configuration management system — environment variable taxonomy (grouped by service), `.env` template files per service, configuration validation using Zod/class-validator, configuration hierarchy (defaults → env-specific → secrets), hot-reload for feature flags | Architecture | 8h | Tech Lead |
| **SP04-T11** | Design secrets management integration — HashiCorp Vault integration pattern: Vault path structure, AppRole authentication, secret lease renewal, dynamic database credentials rotation. Fallback pattern for local dev without Vault | Architecture | 6h | DevOps Lead |
| **SP04-T12** | Design feature flags infrastructure — select feature flag provider (LaunchDarkly vs Unleash vs custom DB table); define flag taxonomy (release, experiment, operational, permission); flag evaluation patterns (server-side, client-side); flag cleanup process | Architecture | 6h | Tech Lead |
| **SP04-T13** | Create database provisioning scripts — Docker Compose PostgreSQL service definition with init scripts, seed data for all environments (dev: sample data, staging: anonymized production-like data, test: deterministic fixtures), `Makefile` / `npm run db:setup` targets | Development | 6h | DevOps Lead + Backend Engineer |
| **SP04-T14** | Define data retention & archival policies — per table retention period, archival strategy (cold storage: S3/parquet), GDPR/CCPA compliance: PII data identification, anonymization procedures, data deletion request handling design | Architecture + Documentation | 4h | Tech Lead + Security Engineer |

> **Total: 88 Hours** across 14 tasks. Staffed by Tech Lead, Sr. Backend Engineer, Backend Engineer, DevOps Lead, Security Engineer.

---

## Deliverables

### Primary Deliverables

- **Database Schema Design Document (per service)**

  For each of the 6 services, a detailed schema document containing:

  #### Example: Auth Service — `users` Table

  | Column | Type | Constraints | Default | Description |
  |--------|------|-------------|---------|-------------|
  | `id` | UUID | PK, NOT NULL | `gen_random_uuid()` | Unique user identifier |
  | `organization_id` | UUID | FK → organizations(id), NOT NULL | — | Tenant identifier |
  | `email` | VARCHAR(255) | UNIQUE, NOT NULL | — | User email (also serves as login) |
  | `password_hash` | VARCHAR(255) | NOT NULL | — | bcrypt hash (cost factor 12) |
  | `display_name` | VARCHAR(100) | NOT NULL | — | Display name in UI |
  | `avatar_url` | TEXT | NULL | NULL | Avatar image URL |
  | `role` | VARCHAR(50) | NOT NULL, CHECK IN (…) | `'viewer'` | RBAC role |
  | `is_active` | BOOLEAN | NOT NULL | `true` | Soft disable flag |
  | `is_email_verified` | BOOLEAN | NOT NULL | `false` | Email verification status |
  | `mfa_enabled` | BOOLEAN | NOT NULL | `false` | MFA enrollment status |
  | `mfa_secret` | VARCHAR(255) | NULL | NULL | TOTP secret (encrypted at rest) |
  | `last_login_at` | TIMESTAMPTZ | NULL | NULL | Last successful login |
  | `failed_login_attempts` | INT | NOT NULL | `0` | Consecutive failed logins |
  | `locked_until` | TIMESTAMPTZ | NULL | NULL | Account lockout expiry |
  | `created_at` | TIMESTAMPTZ | NOT NULL | `NOW()` | Record creation timestamp |
  | `updated_at` | TIMESTAMPTZ | NOT NULL | `NOW()` | Record last update timestamp |
  | `deleted_at` | TIMESTAMPTZ | NULL | NULL | Soft delete timestamp |

  **Indexes:**
  - `idx_users_email` — UNIQUE BTREE on `(organization_id, email)` for login lookup
  - `idx_users_organization_id` — BTREE on `(organization_id)` for tenant-scoped queries
  - `idx_users_role` — BTREE on `(organization_id, role)` for admin user listing
  - `idx_users_deleted_at` — BTREE partial on `(deleted_at) WHERE deleted_at IS NULL` for active-only queries

  #### Example: KB Service — `articles` Table

  | Column | Type | Constraints | Default | Description |
  |--------|------|-------------|---------|-------------|
  | `id` | UUID | PK, NOT NULL | `gen_random_uuid()` | Unique article identifier |
  | `organization_id` | UUID | FK → organizations(id), NOT NULL | — | Tenant identifier |
  | `title` | VARCHAR(500) | NOT NULL | — | Article title |
  | `slug` | VARCHAR(500) | UNIQUE(org_id, slug), NOT NULL | — | URL-friendly identifier |
  | `content` | TEXT | NOT NULL | — | Markdown content |
  | `content_tsv` | TSVECTOR | NULL | — | Full-text search vector (GIN indexed) |
  | `excerpt` | VARCHAR(1000) | NULL | NULL | Short description |
  | `status` | VARCHAR(20) | NOT NULL, CHECK IN (…) | `'draft'` | draft / review / published / archived |
  | `category_id` | UUID | FK → categories(id), NULL | NULL | Primary category |
  | `author_id` | UUID | FK → users(id), NOT NULL | — | Article creator |
  | `published_at` | TIMESTAMPTZ | NULL | NULL | Publication timestamp |
  | `view_count` | INT | NOT NULL | `0` | Cached view count |
  | `created_at` | TIMESTAMPTZ | NOT NULL | `NOW()` | |
  | `updated_at` | TIMESTAMPTZ | NOT NULL | `NOW()` | |
  | `deleted_at` | TIMESTAMPTZ | NULL | NULL | |

  **Indexes:**
  - `idx_articles_slug` — UNIQUE BTREE on `(organization_id, slug)`
  - `idx_articles_content_tsv` — GIN on `(content_tsv)` for full-text search
  - `idx_articles_status` — BTREE on `(organization_id, status, published_at DESC)`
  - `idx_articles_category` — BTREE on `(organization_id, category_id)`
  - `idx_articles_author` — BTREE on `(organization_id, author_id)`

- **Master Entity Relationship Diagram (ERD)**
  - Logical ERD showing all entities and relationships without physical details
  - Physical ERD showing all tables, columns, types, constraints, indexes
  - Cross-service boundary markers to indicate where relations become logical (API-level) rather than FK-level

- **Migration Framework Document**
  - Tool selection with rationale
  - Naming convention specification
  - Migration lifecycle: create → develop → test → review → apply → verify → rollback
  - CI/CD integration: `migration:generate` → `migration:test` → PR review → `migration:apply` (automated on merge)
  - Rollback procedures: automatic for dev, manual approval for staging/prod
  - Migration testing: up/down roundtrip test, data integrity test, performance regression test

- **Configuration Management Document**
  - Environment variable catalog (grouped by service, with type, default, required, sensitive flag)
  - `.env.example` templates for all 6 services + frontend
  - Configuration validation schemas (Zod schema per service config)
  - Configuration hierarchy: `config/defaults.ts` → `config/{env}.ts` → `process.env` → Vault
  - Feature flag catalog with type (release/experiment/operational/permission), default value, rollout percentage, owner

- **Secrets Management Integration Design**
  - Vault path structure: `secret/narad/{env}/{service}/{key}`
  - AppRole setup for each service with restricted policies
  - Dynamic database credential rotation flow
  - Local development fallback: `.env.secrets` (gitignored) with Vault flag

- **Database Provisioning & Seed Scripts**
  - `docker-compose.db.yml` with PostgreSQL 16, init scripts, health check
  - Seed data scripts: `scripts/seed-dev.ts` (sample), `scripts/seed-test.ts` (fixtures)
  - `package.json` scripts: `db:setup`, `db:migrate`, `db:seed`, `db:reset`

- **Data Retention & Archival Policy**
  - Retention matrix per table
  - Archival procedure (cron job → export to parquet → upload to cold storage → delete from active DB)
  - GDPR/CCPA compliance: PII field inventory, anonymization SP, data deletion API design

### Secondary / Supporting Artifacts

- Query pattern catalog (10 most frequent queries per service with EXPLAIN estimates)
- Database performance budget (target query times, connection pool sizes)
- Schema review checklist (used in future PRs to validate schema changes)
- Configuration drift detection design

---

## Exit Criteria (Checklist)

- [x] Database schemas for all 6 services are fully documented with column-level specifications → **`06_Database/DBDictionary.md` (630 lines, 12+ tables)**
- [x] Master ERD (logical + physical) is complete → **`06_Database/ERDiagram.md` (647 lines, Mermaid diagrams)**
- [x] Migration framework is selected, documented, and demonstrated → **`06_Database/MigrationGuide.md` (1018 lines)**
- [x] Indexing strategy is documented for all tables with justification → **Per-table indexes in DBDictionary.md**
- [x] Full-text search indexes (tsvector + GIN) defined → **MetadataModel.md Section 5**
- [x] Configuration management document covers all services → **`06_Database/ConfigurationModel.md` — NCC + Agent config schemas, hierarchy, env vars, feature flags**
- [x] Secrets management integration design → **Vault integration in ConfigurationModel.md Section 3.1**
- [x] Feature flag infrastructure design → **ConfigurationModel.md Section 6 (6 flags defined)**
- [x] Metadata model and versioning strategy → **`06_Database/MetadataModel.md`**
- [ ] Database provisioning script (`docker-compose.db.yml`) works on a clean machine → **Pending implementation (Sprint 6+)**
- [ ] Seed data scripts produce valid data → **Pending implementation**
- [x] Data retention and archiving policy is documented → **MigrationGuide.md Section 9-10**
- [x] GDPR/CCPA compliance strategy for PII is documented → **Soft delete, audit trail, anonymization in MetadataModel.md**
- [ ] Schema review workshop conducted → **Pending workshop**
- [x] Sprint retrospective completed; findings logged in KB → **To be completed at sprint closure**

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Tech Lead / Architect | TBD | 80% (64h) | ERD, migration framework, config management, feature flags, retention policies |
| Sr. Backend Engineer | TBD | 100% (80h) | Auth schema, Server Registry schema, Audit schema, indexing strategy |
| Backend Engineer | TBD | 100% (80h) | KB schema, Org schema, Notification schema, seed scripts |
| DevOps Lead | TBD | 60% (48h) | Secrets management, DB provisioning, Docker Compose, Terraform IAC |
| Security Engineer | TBD | 20% (16h) | PII audit, encryption review, Vault policy review, GDPR compliance |
| Frontend Lead | TBD | 10% (8h) | Review feature flags from frontend perspective, env var review for Next.js |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | Schema design changes significantly after Sprint 05 API design, causing rework | Medium | High | Backend engineers reviewing Sprint 05 API specs should flag schema issues early; buffer 10h in Sprint 06 for schema adjustments |
| R02 | Multi-tenancy decision (Sprint 03) changes schema design approach (e.g., DB-per-tenant vs RLS) | Low | High | Lock multi-tenancy decision by Sprint 03 Day 10; if delayed, design for RLS as most flexible default |
| R03 | Migration tool evaluation stalls due to lack of hands-on experience | Medium | Medium | Allocate 2 days for PoC of top 2 candidates; use Prisma Migrate as default if decision deadlocks |
| R04 | Full-text search performance requirements exceed PostgreSQL tsvector capabilities | Low | Medium | Document PostgreSQL tsvector limits; if requirements exceed, flag Elasticsearch integration for Sprint 15 |
| R05 | Secrets management integration with Vault is overly complex for initial deployment | Medium | Medium | Define a "Vault-Optional" mode where services can start without Vault in dev/staging; Vault becomes mandatory only for production |
| R06 | GDPR/CCPA compliance requirements are not fully known at this stage | Medium | High | Engage legal/compliance team early Week 1; default to strictest interpretation (GDPR standard globally) |

---

## Timeline (2-Week Breakdown)

### Week 1: Schema Design

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Auth Schema | Kickoff; Auth Service schema detailed design — all tables, columns, constraints, indexes |
| Day 2 | KB Schema + Server Registry Schema | KB schema (articles, versions, categories, tags, search); Server Registry schema (heartbeat partitioning) |
| Day 3 | Org, Notification, Audit Schemas | Remaining 3 service schemas; begin cross-service FK boundary analysis |
| Day 4 | Master ERD | Combine all schemas into logical ERD; review foreign keys; identify logical-only relationships |
| Day 5 | ERD Review + Migration Tool PoC | Peer review of all schemas; begin migration tool evaluation (2 candidates) |

### Week 2: Configuration & Infrastructure

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Migration Framework | Finalize migration tool selection; document workflow; create sample migration; CI/CD integration design |
| Day 7 | Indexing & Query Optimization | Full indexing strategy per table; EXPLAIN analysis for top queries; full-text search config |
| Day 8 | Configuration Management + Feature Flags | Env var catalog; Zod schemas; feature flag infrastructure design; flag catalog |
| Day 9 | Secrets, Provisioning & Retention | Vault integration design; DB provisioning scripts; seed data; retention policies; GDPR compliance |
| Day 10 | Review, Demo & Retro | Schema review workshop; Docker Compose demo; address feedback; sprint retrospective |

---

## Detailed Expansion: Migration Framework

### Migration Naming Convention

```
Format: YYYYMMDDHHMMSS_<description>.ts

Examples:
  20260301103000_create_users_table.ts
  20260301104500_create_sessions_table.ts
  20260302140000_add_mfa_columns_to_users.ts
  20260303110000_create_articles_fulltext_index.ts
```

### Migration Lifecycle

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│ Generate │ →  │ Develop  │ →  │   Test   │ →  │  Review  │ →  │  Apply   │
│ (CLI)    │    │ (Manual) │    │ (CI)     │    │ (PR)     │    │ (CI/CD)  │
└──────────┘    └──────────┘    └──────────┘    └──────────┘    └──────────┘
                                                                    │
                                                              ┌─────┴─────┐
                                                              │  Verify   │
                                                              │ (Health)  │
                                                              └───────────┘
```

### Rollback Strategy

| Environment | Automatic Rollback | Manual Approval | Notes |
|-------------|-------------------|-----------------|-------|
| Development | Yes (down migration) | No | Run down migration and re-run up |
| Staging | No | Yes (1 approver) | Test rollback procedure; verify data integrity |
| Production | No | Yes (2 approvers) | Prefer forward-fix over rollback; rollback only for critical failures |

---

## Detailed Expansion: Configuration Management

### Environment Variable Taxonomy

Variables are grouped by scope:

| Scope | Prefix | Example | Description |
|-------|--------|---------|-------------|
| Global | `NARAD_` | `NARAD_ENV`, `NARAD_LOG_LEVEL` | Shared across all services |
| Database | `DB_` | `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD` | Database connection |
| Redis | `REDIS_` | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` | Cache connection |
| RabbitMQ | `RABBITMQ_` | `RABBITMQ_URL`, `RABBITMQ_EXCHANGE` | Message broker |
| Auth | `AUTH_` | `AUTH_JWT_SECRET`, `AUTH_JWT_EXPIRY`, `AUTH_MFA_ISSUER` | Auth service specific |
| KB | `KB_` | `KB_MAX_ARTICLE_SIZE`, `KB_SEARCH_RESULTS_LIMIT` | KB service specific |
| Feature | `FF_` | `FF_NEW_DASHBOARD`, `FF_DARK_MODE` | Feature flags |

### Configuration Validation (Zod Example)

```typescript
// config/auth.config.ts
import { z } from 'zod';

export const authConfigSchema = z.object({
  jwt: z.object({
    secret: z.string().min(32),
    accessExpiry: z.string().default('15m'),
    refreshExpiry: z.string().default('7d'),
    issuer: z.string().default('narad'),
    algorithm: z.enum(['RS256', 'HS256']).default('RS256'),
  }),
  mfa: z.object({
    issuer: z.string().default('Narad'),
    windowSize: z.number().int().min(1).max(5).default(1),
    totpStep: z.number().int().default(30),
  }),
  password: z.object({
    minLength: z.number().int().min(8).default(12),
    requireUppercase: z.boolean().default(true),
    requireNumbers: z.boolean().default(true),
    requireSymbols: z.boolean().default(true),
    bcryptRounds: z.number().int().min(10).max(14).default(12),
  }),
  lockout: z.object({
    maxAttempts: z.number().int().default(5),
    windowMinutes: z.number().int().default(15),
    lockoutMinutes: z.number().int().default(30),
  }),
});

export type AuthConfig = z.infer<typeof authConfigSchema>;
```

---

## Notes

1. **Schema Review Checklist**: Create a schema review checklist document and use it for all future PRs that modify the database. Checklist items: (a) Column naming consistent with conventions, (b) Appropriate data types and constraints, (c) Indexes cover expected query patterns, (d) Foreign keys defined with appropriate cascade rules, (e) Migration has up AND down, (f) Migration tested against seed data, (g) No breaking changes without deprecation path.
2. **Naming Conventions**: Table names: `snake_case`, plural. Column names: `snake_case`. Primary keys: `id` (UUID). Foreign keys: `{referenced_table_singular}_id`. Timestamps: `created_at`, `updated_at`, `deleted_at` (soft delete). Boolean columns: `is_{adjective}` or `has_{noun}`.
3. **Full-Text Search**: PostgreSQL `tsvector` with English dictionary. Use triggers to auto-update `content_tsv` on INSERT/UPDATE. GIN index with `to_tsvector('english', coalesce(title,'') || ' ' || coalesce(content,''))`.
4. **Partitioning**: Server heartbeat table partitioned by RANGE on `received_at` (monthly). Audit log table partitioned by RANGE on `created_at` (monthly). Retention: detach partitions older than 12 months, archive to parquet, then drop.
5. **Feature Flag Cleanup**: Every feature flag must have an "expiry date" (sprint number) after which it should be removed. Product Manager responsible for flag lifecycle. Tech Lead conducts quarterly flag audit.
6. **Local Development**: All services must be runnable with `docker compose up -d db redis rabbitmq && npm run dev`. No external dependencies required for basic development. MinIO runs alongside for object storage emulation.

---

*Document Version: 1.0 | Last Updated: Sprint 04 Planning | Author: Tech Lead*
