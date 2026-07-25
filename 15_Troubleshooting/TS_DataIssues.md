# Narad Troubleshooting — Database & Data Issues

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / DBA

## ERR-DB-001: Database Connection Pool Exhausted

**Severity:** Medium  
**Symptoms:** API returning 500 errors. Logs show "too many clients" or "connection refused".

**Causes:**
1. Max connections reached (default: 25)
2. Long-running queries holding connections
3. Connection leak in application code

**Resolution:**
```sql
-- Check active connections
SELECT count(*) FROM pg_stat_activity;

-- Find long-running queries
SELECT pid, now() - query_start AS duration, query
FROM pg_stat_activity WHERE state = 'active'
ORDER BY duration DESC;

-- Terminate stuck connections
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity WHERE state = 'idle in transaction'
AND now() - state_change > interval '5 minutes';
```

**Prevention:**
- Set `NARAD_DB_MAX_OPEN_CONNS=50` for production
- Set `NARAD_DB_CONN_MAX_LIFETIME=5m`
- Monitor connection count via Prometheus
- Use connection pooling (pgbouncer for > 100 conns)

## ERR-DB-002: Migration Failed

**Symptoms:** NCC fails to start. Log: "migration error".

**Resolution:**
1. Check migration logs: `tail -f /var/log/narad/ncc.log`
2. Verify database permissions
3. Manual migration check:
```sql
SELECT * FROM schema_migrations ORDER BY version DESC LIMIT 5;
```
4. Rollback if needed: `go run cmd/migrate down 1`

## ERR-DB-003: Slow Queries

**Symptoms:** API response > 500ms. Dashboard loading slow.

**Diagnosis:**
```sql
-- Enable query logging
ALTER DATABASE narad SET log_min_duration_statement = 100;

-- Check index usage
SELECT schemaname, tablename, indexname, idx_scan
FROM pg_stat_user_indexes ORDER BY idx_scan ASC;

-- Vacuum analyze
VACUUM ANALYZE;
```

## Data Integrity Checks

```sql
-- Check for orphan records
SELECT a.id FROM agents a LEFT JOIN servers s ON a.server_id = s.id WHERE s.id IS NULL;

-- Verify foreign key integrity
SELECT tc.table_name, tc.constraint_name
FROM information_schema.table_constraints tc
WHERE tc.constraint_type = 'FOREIGN KEY';
```
