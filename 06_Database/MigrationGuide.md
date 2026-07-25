# Narad - Database Migration Guide

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Database Migration Guide |
| Version | 1.0.0 |
| Last Updated | 2026-07-17 |
| Migration Tool | golang-migrate (primary) / Flyway (alternative) |
| Target Databases | MySQL 8.0+, PostgreSQL 15+ |

---

## Table of Contents

1. [Migration Tool Selection](#1-migration-tool-selection)
2. [Migration Naming Convention](#2-migration-naming-convention)
3. [Directory Structure](#3-directory-structure)
4. [How to Create a New Migration](#4-how-to-create-a-new-migration)
5. [Up and Down Migrations](#5-up-and-down-migrations)
6. [How to Run Migrations](#6-how-to-run-migrations)
7. [Rollback Procedure](#7-rollback-procedure)
8. [Migration Testing](#8-migration-testing)
9. [Breaking Change Handling](#9-breaking-change-handling)
10. [Seed Data Management](#10-seed-data-management)
11. [Version Tracking](#11-version-tracking)
12. [CI/CD Integration](#12-cicd-integration)
13. [Best Practices](#13-best-practices)
14. [Troubleshooting](#14-troubleshooting)

---

## 1. Migration Tool Selection

### Primary: golang-migrate

**Recommendation**: Use `golang-migrate/migrate` as the primary migration tool.

| Criteria | Assessment |
|---|---|
| Language compatibility | Go-native; matches Narad backend stack |
| Migration format | Plain SQL files (`.up.sql` / `.down.sql`) |
| CLI and library | Can be embedded in Go application or used as CLI |
| Database support | MySQL, PostgreSQL, SQLite, CockroachDB, and more |
| Versioning | Integer-based sequential versioning |
| Locking | Advisory lock prevents concurrent migration runs |
| Community | Active open-source project with 14k+ GitHub stars |

**Installation**:

```bash
# Via Go install
go install -tags 'mysql,postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Via Docker (recommended for CI/CD)
docker pull migrate/migrate
```

### Alternative: Flyway

For teams preferring a Java-based, more enterprise-grade tool:

| Criteria | Assessment |
|---|---|
| Maturity | Very mature, Redgate-backed |
| Format | SQL or Java-based migrations |
| Checksums | Built-in migration integrity verification |
| Callbacks | Pre/post migration hooks |
| Community | Enterprise edition available |

**Installation**:

```bash
# Via Docker
docker pull flyway/flyway

# Via package manager
brew install flyway  # macOS
choco install flyway  # Windows
```

---

## 2. Migration Naming Convention

### golang-migrate Format

```
{version}_{description}.up.sql
{version}_{description}.down.sql
```

**Rules**:
- `{version}`: Sequential integer, zero-padded to 4 digits (e.g., `0001`, `0015`, `0100`)
- `{description}`: Snake_case, lowercase, descriptive action
- Each migration **must** have a matching `.up.sql` and `.down.sql` file

**Examples**:

| Filename | Purpose |
|---|---|
| `000001_initialize_schema.up.sql` | Create all initial tables |
| `000001_initialize_schema.down.sql` | Drop all initial tables |
| `000002_add_server_tags_column.up.sql` | Add `tags` column to `servers` |
| `000002_add_server_tags_column.down.sql` | Remove `tags` column from `servers` |
| `000003_create_alert_rules_table.up.sql` | Create new `alert_rules` table |
| `000003_create_alert_rules_table.down.sql` | Drop `alert_rules` table |
| `000004_add_index_on_alerts_severity.up.sql` | Add performance index |
| `000004_add_index_on_alerts_severity.down.sql` | Remove index |
| `000005_insert_default_roles_seed.up.sql` | Insert seed data |
| `000005_insert_default_roles_seed.down.sql` | Remove seed data |

**Version Sequence**: Once a migration is committed and applied to any environment (especially production), **never change its version number or content**. Always create a new migration.

---

## 3. Directory Structure

```
narad/
└── migrations/
    ├── 000001_initialize_schema.up.sql
    ├── 000001_initialize_schema.down.sql
    ├── 000002_add_server_tags_column.up.sql
    ├── 000002_add_server_tags_column.down.sql
    ├── 000003_create_alert_rules_table.up.sql
    ├── 000003_create_alert_rules_table.down.sql
    ├── ...
    ├── seed/
    │   ├── 000001_default_roles.sql
    │   ├── 000002_default_admin_user.sql
    │   └── 000003_sample_environments.sql
    └── test/
        ├── 000001_test_initialize_schema.sql
        └── 000002_test_seed_data.sql
```

**Directories**:

| Directory | Purpose |
|---|---|
| `migrations/` | All versioned migration files (`.up.sql` and `.down.sql`) |
| `migrations/seed/` | Seed data scripts (not versioned by migrate tool; run manually or by seeder) |
| `migrations/test/` | SQL scripts for integration test database setup |

---

## 4. How to Create a New Migration

### Step-by-Step Workflow

**Step 1: Determine the next version number**

```bash
# Using migrate CLI
migrate -path ./migrations -database "mysql://user:pass@tcp(localhost:3306)/narad" version

# Or simply list existing migrations
ls migrations/*.up.sql | sort | tail -1
# Output: migrations/000012_add_api_metrics_cache.up.sql
# Next version: 000013
```

**Step 2: Create the up and down migration files**

```bash
# Manual creation (recommended - gives you control)
touch migrations/000013_add_connection_pool_config.up.sql
touch migrations/000013_add_connection_pool_config.down.sql
```

**Step 3: Write the up migration (`000013_add_connection_pool_config.up.sql`)**

```sql
-- Migration: Add connection pool configuration to servers table
-- Author: john.doe@company.com
-- Date: 2026-07-17
-- JIRA: NARAD-1234

-- Add connection pool columns
ALTER TABLE servers
    ADD COLUMN max_connections INT NOT NULL DEFAULT 100,
    ADD COLUMN connection_timeout_ms INT NOT NULL DEFAULT 5000,
    ADD COLUMN idle_timeout_ms INT NOT NULL DEFAULT 60000;

-- Add index on max_connections for pool monitoring
CREATE INDEX idx_servers_max_connections ON servers(max_connections);

-- Add a comment to document the change
ALTER TABLE servers
    MODIFY COLUMN max_connections INT NOT NULL DEFAULT 100
    COMMENT 'Maximum concurrent agent connections allowed for this server';
```

**Step 4: Write the down migration (`000013_add_connection_pool_config.down.sql`)**

```sql
-- Rollback: Remove connection pool configuration from servers table
-- Warning: This will lose any configured pool settings

-- Remove index first
DROP INDEX idx_servers_max_connections ON servers;

-- Drop columns
ALTER TABLE servers
    DROP COLUMN max_connections,
    DROP COLUMN connection_timeout_ms,
    DROP COLUMN idle_timeout_ms;
```

**Step 5: Test locally**

```bash
# Apply migration
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" up 1

# Verify
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" version

# Rollback and re-apply to test down migration
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" down 1
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" up 1
```

---

## 5. Up and Down Migrations

### Guidelines for Writing Migrations

#### Up Migrations (`*.up.sql`)

| Practice | Description |
|---|---|
| **Idempotency** | Use `IF NOT EXISTS` for CREATE statements, `IF EXISTS` for DROP |
| **Atomicity** | Wrap in a transaction if the DB supports transactional DDL (PostgreSQL does, MySQL partially) |
| **Comments** | Include JIRA ticket number and author for traceability |
| **Performance** | For large tables, use `ALGORITHM=INPLACE, LOCK=NONE` (MySQL) or `CONCURRENTLY` (PostgreSQL) |
| **Validation** | Add CHECK constraints, NOT NULL with defaults, or triggers for data integrity |
| **One concern** | Each migration should do exactly one logical change |

**Example - Safe column addition on large tables (PostgreSQL)**:

```sql
-- Safe addition on large table without table lock
ALTER TABLE monitoring_metrics
    ADD COLUMN IF NOT EXISTS tags JSONB DEFAULT '{}';

-- Add index concurrently (does not block writes)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_metrics_tags
    ON monitoring_metrics USING GIN (tags);
```

**Example - Safe column addition on large tables (MySQL)**:

```sql
-- Use ALGORITHM=INPLACE to avoid table copy
ALTER TABLE monitoring_metrics
    ADD COLUMN tags JSON DEFAULT NULL,
    ALGORITHM=INPLACE, LOCK=NONE;
```

#### Down Migrations (`*.down.sql`)

| Practice | Description |
|---|---|
| **Reverse exactly** | The down migration must perfectly undo the up migration |
| **Data loss warning** | Add a SQL comment warning about data loss |
| **Order matters** | Drop foreign keys before tables, drop indexes before columns |
| **Safe defaults** | When re-adding columns in a re-applied up, don't assume old data exists |

**Important**: Down migrations are tested in development/staging but rarely used in production. Production rollbacks usually involve a **forward fix** (new migration) rather than a down migration.

---

## 6. How to Run Migrations

### Local Development

```bash
# Apply all pending migrations
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" up

# Apply specific number of migrations
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" up 3

# Apply to a specific version
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" goto 12

# Check current version
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" version

# Force set version (use with extreme caution!)
migrate -path ./migrations -database "mysql://root:password@tcp(localhost:3306)/narad_dev" force 12
```

### Using Docker

```bash
# Run migrations via Docker
docker run --rm \
    -v "$(pwd)/migrations:/migrations" \
    --network host \
    migrate/migrate \
    -path /migrations \
    -database "mysql://user:pass@tcp(localhost:3306)/narad" \
    up
```

### In Application Code (Go)

```go
package main

import (
    "database/sql"
    "fmt"
    "log"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/mysql"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func runMigrations(db *sql.DB) error {
    driver, err := mysql.WithInstance(db, &mysql.Config{})
    if err != nil {
        return fmt.Errorf("could not create mysql driver: %w", err)
    }

    m, err := migrate.NewWithDatabaseInstance(
        "file://migrations",
        "mysql",
        driver,
    )
    if err != nil {
        return fmt.Errorf("could not create migrate instance: %w", err)
    }

    // Run all pending migrations
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return fmt.Errorf("migration failed: %w", err)
    }

    version, dirty, err := m.Version()
    if err != nil {
        return fmt.Errorf("could not get version: %w", err)
    }

    log.Printf("Database migrated to version %d (dirty: %v)", version, dirty)
    return nil
}
```

### Environment-Specific Commands

```bash
# Development
make migrate-dev

# Staging
make migrate-staging

# Production (requires explicit approval)
make migrate-prod
```

### Environment Variables

| Variable | Description | Example |
|---|---|---|
| `DB_HOST` | Database host | `localhost`, `narad-db.internal` |
| `DB_PORT` | Database port | `3306`, `5432` |
| `DB_USER` | Database user | `narad_migrator` |
| `DB_PASSWORD` | Database password | (from secrets manager) |
| `DB_NAME` | Database name | `narad_control_center` |
| `DB_SSLMODE` | SSL mode (PostgreSQL) | `require`, `verify-full` |

---

## 7. Rollback Procedure

### Philosophy

- **Prefer forward fixes** over rollbacks in production
- Rollbacks (down migrations) are acceptable in development/staging
- Production rollbacks should only be used for critical schema issues caught immediately

### Rollback Decision Matrix

| Scenario | Action |
|---|---|
| Schema change has not been deployed | Modify the migration file (if not yet applied anywhere) |
| Schema change deployed to staging only | Apply down migration on staging, fix migration |
| Schema change deployed to production, no data loss | Assess risk; apply down migration or forward fix |
| Schema change deployed to production, data would be lost | Forward fix only (new migration) |
| Schema change deployed to production > 1 hour | Forward fix only (data already depends on new schema) |

### Rollback Commands

```bash
# Rollback last N migrations
migrate -path ./migrations -database "$DATABASE_URL" down 1

# Rollback to a specific version
migrate -path ./migrations -database "$DATABASE_URL" goto 12

# Force set version (if migration state is corrupted)
migrate -path ./migrations -database "$DATABASE_URL" force 12
```

### Rollback Verification

After any rollback, verify:

1. Application health check passes
2. No data integrity issues (run validation queries)
3. All dependent services function correctly
4. Database version matches expected

---

## 8. Migration Testing

### Testing Levels

#### Level 1: Local Manual Testing

```bash
# 1. Start a fresh test database
docker run -d --name narad-test-db \
    -e MYSQL_ROOT_PASSWORD=test \
    -e MYSQL_DATABASE=narad_test \
    -p 3307:3306 mysql:8.0

# 2. Run all migrations from scratch
migrate -path ./migrations \
    -database "mysql://root:test@tcp(localhost:3307)/narad_test" up

# 3. Verify schema
mysql -h localhost -P 3307 -u root -ptest narad_test -e "SHOW TABLES;"
mysql -h localhost -P 3307 -u root -ptest narad_test -e "DESCRIBE servers;"
mysql -h localhost -P 3307 -u root -ptest narad_test -e "SHOW INDEX FROM servers;"

# 4. Run down migration and verify cleanup
migrate -path ./migrations \
    -database "mysql://root:test@tcp(localhost:3307)/narad_test" down 1

# 5. Re-run up migration (test idempotency)
migrate -path ./migrations \
    -database "mysql://root:test@tcp(localhost:3307)/narad_test" up 1
```

#### Level 2: Automated Integration Test

```go
func TestMigrations(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer db.Close()

    // Run migrations
    err := runMigrations(db)
    require.NoError(t, err)

    // Verify schema
    tables := []string{
        "servers", "software", "apis", "connections",
        "tunnels", "agents", "alerts", "rca_reports",
        "users", "audit_logs", "monitoring_metrics", "documents",
    }
    for _, table := range tables {
        var count int
        err := db.QueryRow(
            "SELECT COUNT(*) FROM information_schema.tables WHERE table_name = ?",
            table,
        ).Scan(&count)
        require.NoError(t, err)
        assert.Equal(t, 1, count, "Table %s should exist", table)
    }

    // Test down migration
    err = migrateDown(db, 1)
    require.NoError(t, err)

    // Test re-up (idempotency)
    err = migrateUp(db, 1)
    require.NoError(t, err)
}
```

#### Level 3: CI/CD Pipeline Test

```yaml
# .github/workflows/migration-test.yml
name: Database Migration Tests

on:
  pull_request:
    paths:
      - 'migrations/**'

jobs:
  test-migrations:
    runs-on: ubuntu-latest
    services:
      mysql:
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: test
          MYSQL_DATABASE: narad_test
        ports:
          - 3306:3306
        options: >-
          --health-cmd "mysqladmin ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v4
      - name: Run migrations
        run: |
          go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
          migrate -path ./migrations -database "mysql://root:test@tcp(localhost:3306)/narad_test" up
      - name: Verify schema
        run: |
          mysql -h 127.0.0.1 -u root -ptest narad_test -e "SELECT table_name FROM information_schema.tables WHERE table_schema='narad_test' ORDER BY table_name;"
      - name: Test rollback
        run: |
          migrate -path ./migrations -database "mysql://root:test@tcp(localhost:3306)/narad_test" down 1
          migrate -path ./migrations -database "mysql://root:test@tcp(localhost:3306)/narad_test" up 1
```

#### Level 4: Production Dry Run

For critical migrations, run against an **anonymized production clone**:

```bash
# 1. Create a clone of production (anonymized)
./scripts/clone-prod-db.sh --anonymize > narad_prod_clone.sql

# 2. Import into test instance
mysql -h localhost -P 3307 -u root -ptest narad_prod_clone < narad_prod_clone.sql

# 3. Run migration and measure time
time migrate -path ./migrations \
    -database "mysql://root:test@tcp(localhost:3307)/narad_prod_clone" up 1

# 4. Validate data integrity
./scripts/validate-schema.sh narad_prod_clone

# 5. Run application against clone to verify compatibility
APP_DB_HOST=localhost APP_DB_PORT=3307 APP_DB_NAME=narad_prod_clone ./narad-server
```

---

## 9. Breaking Change Handling

### What Constitutes a Breaking Change

| Change | Breaking? | Mitigation |
|---|---|---|
| Drop a column | **Yes** | Expand contract: add new column, migrate data, stop writing to old, drop old |
| Rename a column | **Yes** | Add new column, dual-write, migrate, drop old |
| Change column type | **Yes** | Add new column with new type, migrate data, switch reads/writes, drop old |
| Add NOT NULL column without default | **Yes** | Add with default, then remove default in separate migration |
| Drop a table | **Yes** | Stop writes, verify no reads, then drop |
| Add a column (nullable, with default) | **No** | Safe to apply anytime |
| Add an index | **No** (with CONCURRENTLY) | Use CONCURRENTLY on PostgreSQL, ALGORITHM=INPLACE on MySQL |
| Add a table | **No** | Safe |
| Add a CHECK constraint | **Potentially** | Validate existing data first; add as NOT VALID then validate |

### Expand-Contract Pattern

For any breaking change, use the expand-contract (parallel change) pattern across multiple deployments:

**Phase 1: Expand** (Migration N)

```sql
-- Add new column, keep old column
ALTER TABLE servers ADD COLUMN hostname VARCHAR(255);
```

**Phase 2: Dual Write** (Application change)

```
Application writes to both `name` and `hostname` columns.
```

**Phase 3: Backfill** (Script or migration N+1)

```sql
-- Copy data from old column to new column
UPDATE servers SET hostname = name WHERE hostname IS NULL;
```

**Phase 4: Switch Reads** (Application change)

```
Application reads from `hostname` only.
```

**Phase 5: Contract** (Migration N+2)

```sql
-- Drop old column once no code references it
ALTER TABLE servers DROP COLUMN name;
```

### Zero-Downtime Deployment Checklist

For each production migration, verify:

- [ ] Application is compatible with **both** current and new schema
- [ ] No long-running ALTER TABLE without `LOCK=NONE` / `CONCURRENTLY`
- [ ] Feature flags can disable functionality if issue detected
- [ ] Rollback plan documented and tested
- [ ] Database backup taken within last 24 hours
- [ ] Migration run during low-traffic window
- [ ] Monitoring dashboard open during migration
- [ ] On-call engineer available

---

## 10. Seed Data Management

### Types of Seed Data

| Category | Description | Example | Management |
|---|---|---|---|
| **Reference Data** | Data the application needs to function | Default user roles (admin, operator, viewer, auditor), alert severity levels | Versioned migration |
| **Sample Data** | Demo/fixture data for development | Sample servers, mock agents, test alerts | Separate seed scripts |
| **Configuration Data** | Environment-specific settings | SMTP settings, external service URLs | Config files, not seed data |

### Seed Data Files

**Location**: `migrations/seed/`

**File naming**: `{order}_{description}.sql`

```
migrations/seed/
├── 000001_default_roles.sql
├── 000002_default_admin_user.sql
├── 000003_alert_type_reference.sql
└── 000004_dev_sample_servers.sql  # Only for development
```

**Example**: `000001_default_roles.sql`

```sql
-- Seed: Default user roles
-- This seed is idempotent (uses INSERT IGNORE)

INSERT IGNORE INTO user_roles (role_name, description, created_at)
VALUES
    ('admin', 'Full system access including user management and system configuration', NOW()),
    ('operator', 'Can manage servers, software, alerts; cannot manage users or system config', NOW()),
    ('viewer', 'Read-only access to dashboards, servers, and metrics', NOW()),
    ('auditor', 'Read-only access to audit logs and system configuration', NOW());
```

### Seed Data Execution

```bash
# Apply seed data (run after migrations)
mysql -h $DB_HOST -u $DB_USER -p$DB_PASSWORD $DB_NAME < migrations/seed/000001_default_roles.sql

# Apply all seed files in order
for f in migrations/seed/*.sql; do
    echo "Applying: $f"
    mysql -h $DB_HOST -u $DB_USER -p$DB_PASSWORD $DB_NAME < "$f"
done
```

### Seed Data Principles

1. **Idempotent**: Seeds must be safe to run multiple times (use `INSERT IGNORE`, `ON DUPLICATE KEY UPDATE`, or check before insert)
2. **Environment-aware**: Sample/dev data seeds should only run in development/staging
3. **Not in migration path**: Seeds are separate from versioned migrations
4. **Documented**: Each seed file has a header explaining what it inserts and why

---

## 11. Version Tracking

### How golang-migrate Tracks Versions

golang-migrate creates a `schema_migrations` table automatically:

```sql
-- The schema_migrations table (auto-created by golang-migrate)
CREATE TABLE schema_migrations (
    version BIGINT NOT NULL PRIMARY KEY,
    dirty   BOOLEAN NOT NULL
);
```

| Column | Description |
|---|---|
| `version` | The currently applied migration version number |
| `dirty` | `TRUE` if a migration failed partway through (database may be in inconsistent state) |

**Example state after all migrations applied**:

| version | dirty |
|---|---|
| 15 | FALSE |

### Checking Migration Status

```bash
# Get current version
migrate -path ./migrations -database "$DATABASE_URL" version

# Query directly
mysql -h $DB_HOST -u $DB_USER -p -e "SELECT * FROM schema_migrations;"
```

### Handling Dirty State

If `dirty = TRUE`, a migration failed partway through. The database may be in an inconsistent state.

```bash
# 1. Investigate what failed
mysql -h $DB_HOST -u $DB_USER -p -e "SELECT * FROM schema_migrations;"
# Check application logs for the error

# 2. Manually fix the database state (complete or undo the partial migration)

# 3. Force set the version (tells migrate the state is clean)
#    Use version N-1 if you manually undid the migration
#    Use version N if you manually completed it
migrate -path ./migrations -database "$DATABASE_URL" force 14

# 4. Verify
migrate -path ./migrations -database "$DATABASE_URL" version
```

### Database Connection String Formats

**MySQL**:
```
mysql://user:password@tcp(host:port)/database?param1=value1&param2=value2
```

**PostgreSQL**:
```
postgres://user:password@host:port/database?sslmode=require
```

---

## 12. CI/CD Integration

### Deployment Pipeline Integration

```
┌──────────┐    ┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│  Build   │───▶│  Unit Tests  │───▶│ Migration    │───▶│  Deploy to   │
│          │    │              │    │  Test (CI)   │    │  Staging     │
└──────────┘    └──────────────┘    └──────────────┘    └──────┬───────┘
                                                               │
                                                               ▼
┌──────────┐    ┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│  Monitor │◀───│  Deploy to   │◀───│  Manual      │◀───│  Run Staging │
│          │    │  Production  │    │  Approval    │    │  Migrations  │
└──────────┘    └──────────────┘    └──────────────┘    └──────────────┘
```

### Kubernetes Deployment with Init Container

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: narad-server
spec:
  replicas: 1
  strategy:
    type: Recreate  # Single instance for migration safety
  template:
    spec:
      initContainers:
        - name: db-migrate
          image: migrate/migrate:v4.17.0
          args:
            - -path
            - /migrations
            - -database
            - "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)"
            - up
          env:
            - name: DB_USER
              valueFrom:
                secretKeyRef:
                  name: narad-db-credentials
                  key: username
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: narad-db-credentials
                  key: password
            - name: DB_HOST
              value: "narad-mysql.svc.cluster.local"
            - name: DB_PORT
              value: "3306"
            - name: DB_NAME
              value: "narad_control_center"
          volumeMounts:
            - name: migrations
              mountPath: /migrations
      containers:
        - name: narad-server
          image: narad-server:latest
          ports:
            - containerPort: 8080
      volumes:
        - name: migrations
          configMap:
            name: narad-migrations
```

### Makefile for Migration Operations

```makefile
# Makefile for Narad database migrations

MIGRATE_CMD := migrate -path ./migrations

# Database URLs (use environment variables with defaults)
DEV_DB_URL  ?= mysql://root:password@tcp(localhost:3306)/narad_dev
STAGING_DB_URL ?= mysql://narad:$(STAGING_DB_PASSWORD)@tcp(narad-staging-db.internal:3306)/narad_staging
PROD_DB_URL ?= mysql://narad:$(PROD_DB_PASSWORD)@tcp(narad-prod-db.internal:3306)/narad_prod

.PHONY: migrate-status migrate-up migrate-down migrate-create migrate-test

# Show current migration version
migrate-dev-status:
	$(MIGRATE_CMD) -database "$(DEV_DB_URL)" version

# Apply all pending migrations (dev)
migrate-dev-up:
	$(MIGRATE_CMD) -database "$(DEV_DB_URL)" up

# Rollback last migration (dev)
migrate-dev-down:
	$(MIGRATE_CMD) -database "$(DEV_DB_URL)" down 1

# Create a new migration pair
migrate-create:
	@read -p "Migration description: " desc; \
	touch migrations/$$(printf "%06d" $$(($$(ls migrations/*.up.sql 2>/dev/null | wc -l) + 1)))_$${desc}.up.sql; \
	touch migrations/$$(printf "%06d" $$(($$(ls migrations/*.up.sql 2>/dev/null | wc -l) + 1)))_$${desc}.down.sql; \
	echo "Created migration files"

# Run migration integration tests
migrate-test:
	go test ./internal/database/migrations/... -v -count=1

# Apply to staging (with confirmation)
migrate-staging-up:
	@echo "WARNING: Applying migrations to STAGING"
	@read -p "Are you sure? [y/N] " confirm; \
	if [ "$$confirm" = "y" ]; then \
		$(MIGRATE_CMD) -database "$(STAGING_DB_URL)" up; \
	fi

# Apply to production (with double confirmation)
migrate-prod-up:
	@echo "!!! WARNING: Applying migrations to PRODUCTION !!!"
	@read -p "Type 'PRODUCTION' to confirm: " confirm; \
	if [ "$$confirm" = "PRODUCTION" ]; then \
		$(MIGRATE_CMD) -database "$(PROD_DB_URL)" up; \
	fi
```

---

## 13. Best Practices

### General Principles

| # | Practice | Rationale |
|---|---|---|
| 1 | **One change per migration** | Easier to review, test, and rollback if needed |
| 2 | **Always provide down migration** | Even if it's a no-op, document why |
| 3 | **Test migrations on a copy of production** | Catch issues with data volume, lock contention, edge cases |
| 4 | **Never modify an applied migration** | Creates version mismatch; always create a new migration |
| 5 | **Use advisory locks in application code** | Prevent race conditions when multiple instances start simultaneously |
| 6 | **Keep migrations small and fast** | Long migrations block deployment; < 1 minute is ideal |
| 7 | **Log all migration operations** | Include timing, version, and success/failure in application logs |
| 8 | **Set statement timeouts** | Prevent a migration from running indefinitely |

### SQL Coding Standards for Migrations

```sql
-- Good: Clear, documented, safe
-- Migration: Add server tags for flexible categorization
-- Author: jane.doe
-- Date: 2026-07-17
-- JIRA: NARAD-4567
-- Risk: Low (additive change, no data modification)

ALTER TABLE servers
    ADD COLUMN IF NOT EXISTS tags VARCHAR(500) NULL
    COMMENT 'Comma-separated tags for flexible server categorization'
    AFTER department;

CREATE INDEX IF NOT EXISTS idx_servers_tags
    ON servers(tags);
```

```sql
-- Bad: No documentation, unsafe assumptions
ALTER TABLE servers ADD COLUMN tags VARCHAR(255); -- Missing IF NOT EXISTS, no comment, no index consideration
```

### Migration Checklist

Before committing a migration:

- [ ] Up and down migrations are both written
- [ ] Migration is tested locally (up, down, re-up)
- [ ] Both MySQL and PostgreSQL variants tested (if supporting both)
- [ ] `IF NOT EXISTS` / `IF EXISTS` used for idempotency
- [ ] No destructive operations without warning comments
- [ ] Index considerations documented
- [ ] Performance impact assessed for large tables
- [ ] JIRA ticket number included in SQL comments
- [ ] Migration tested against a copy of staging data
- [ ] Rollback plan documented

---

## 14. Troubleshooting

### Common Issues and Solutions

| Issue | Symptom | Solution |
|---|---|---|
| **Dirty state** | `dirty=true` in `schema_migrations` | Investigate the partial migration, manually fix, then `migrate force <version>` |
| **Already applied error** | `Dirty database version X. Fix and force version` | Check if version matches; use `force` if state is clean but version is wrong |
| **Migration timeout** | Migration runs longer than connection timeout | Increase `timeout` in DSN; use `connect_timeout` parameter |
| **Table lock during migration** | Application errors during migration | Use `ALGORITHM=INPLACE, LOCK=NONE` (MySQL) or `CONCURRENTLY` (PostgreSQL) |
| **Checksum mismatch** | Migration file changed after being applied | Never modify applied migrations; if needed, create a compensating migration |
| **Concurrent migration runs** | Multiple instances trying to migrate | Ensure init container runs before main application; use advisory locks |
| **Data too long for column** | `Data truncation: Data too long for column` | Check VARCHAR lengths; use TEXT for unbounded strings |
| **Foreign key violation** | `Cannot add or update a child row: a foreign key constraint fails` | Ensure parent rows exist before inserting child rows; use ON DELETE/UPDATE clauses |

### Diagnostic Queries

```sql
-- Check migration status
SELECT * FROM schema_migrations;

-- Check all tables and their row counts
SELECT
    table_name,
    table_rows,
    ROUND(data_length / 1024 / 1024, 2) AS data_mb,
    ROUND(index_length / 1024 / 1024, 2) AS index_mb
FROM information_schema.tables
WHERE table_schema = 'narad_control_center'
ORDER BY table_name;

-- Check for tables without primary keys (bad practice)
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'narad_control_center'
    AND table_name NOT IN (
        SELECT table_name
        FROM information_schema.table_constraints
        WHERE constraint_type = 'PRIMARY KEY'
            AND table_schema = 'narad_control_center'
    );

-- Check for orphaned foreign keys
-- (Requires custom query per table - check each FK relationship)

-- List all indexes and their sizes
SELECT
    table_name,
    index_name,
    ROUND(stat_value * @@innodb_page_size / 1024 / 1024, 2) AS size_mb
FROM mysql.innodb_index_stats
WHERE database_name = 'narad_control_center'
    AND stat_name = 'size'
ORDER BY stat_value DESC;

-- Find slow running queries (MySQL)
SELECT * FROM information_schema.processlist
WHERE command != 'Sleep'
    AND time > 5
ORDER BY time DESC;
```

### Support

For migration issues, contact:

- **GitHub Issues**: `https://github.com/your-org/narad/issues`
- **Slack Channel**: `#narad-database`
- **On-call Engineer**: Via PagerDuty rotation

---

## References

- [golang-migrate Documentation](https://github.com/golang-migrate/migrate)
- [Flyway Documentation](https://flywaydb.org/documentation/)
- [MySQL ALTER TABLE Documentation](https://dev.mysql.com/doc/refman/8.0/en/alter-table.html)
- [PostgreSQL DDL Documentation](https://www.postgresql.org/docs/current/ddl.html)
- [Expand-Contract Pattern (Martin Fowler)](https://martinfowler.com/articles/parallel-change.html)
