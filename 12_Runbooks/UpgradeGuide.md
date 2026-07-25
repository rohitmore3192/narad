# Narad Upgrade Guide

## Table of Contents

1. [Pre-Upgrade Checklist](#pre-upgrade-checklist)
2. [Version Compatibility Matrix](#version-compatibility-matrix)
3. [Rolling Upgrade Procedure — NCC](#rolling-upgrade-procedure--ncc)
4. [Agent Upgrade Procedure](#agent-upgrade-procedure)
5. [Database Migration Steps](#database-migration-steps)
6. [Rollback Procedure](#rollback-procedure)
7. [Post-Upgrade Verification](#post-upgrade-verification)
8. [Breaking Changes Documentation](#breaking-changes-documentation)

---

## Pre-Upgrade Checklist

### One Week Before Upgrade

- [ ] Read the release notes for the target version at `https://docs.narad.io/releases`
- [ ] Identify all breaking changes and deprecated features
- [ ] Schedule a maintenance window (minimum 2 hours for NCC, 4 hours if database migration is involved)
- [ ] Notify all stakeholders via email, Slack, and the NCC announcement banner
- [ ] Verify the backup system is operational and take a fresh full backup
- [ ] Review the rollback procedure and ensure you can execute it within the window

### One Day Before Upgrade

- [ ] Take a **complete backup** (see below)
- [ ] Export the current configuration: `narad-ncc config export --output /backups/ncc-config-$(date +%Y%m%d).yaml`
- [ ] Export the list of agents, connections, and users for post-upgrade comparison
- [ ] Identify and document any custom patches or modifications that need re-application
- [ ] Pre-download the new packages to all hosts
- [ ] Run the pre-upgrade health check: `narad-ncc healthcheck --pre-upgrade --target-version 3.x.x`

### Backup Commands

```bash
# Full database dump
PGPASSWORD="$DB_PASS" pg_dump -h localhost -U narad -d narad_ncc \
  -Fc -f /backups/ncc-pre-upgrade-$(date +%Y%m%d-%H%M%S).dump

# Configuration backup
sudo tar -czf /backups/ncc-config-$(date +%Y%m%d-%H%M%S).tar.gz /etc/narad/

# Agent list export
narad-ncc export agents --format json --output /backups/agents-$(date +%Y%m%d-%H%M%S).json

# Connection list export
narad-ncc export connections --format json --output /backups/connections-$(date +%Y%m%d-%H%M%S).json

# Full backup to S3
narad-ncc backup create --type full --destination s3://narad-backups/pre-upgrade/
```

---

## Version Compatibility Matrix

### NCC ↔ Agent Compatibility

| NCC Version | Compatible Agent Versions | Notes |
|---|---|---|
| **3.6.x** | 3.5.x, 3.6.x | Agents 3.4.x and below will be disconnected until upgraded |
| **3.5.x** | 3.4.x, 3.5.x | TLS 1.3 enforcement begins; agents on 3.3.x must upgrade first |
| **3.4.x** | 3.3.x, 3.4.x | New gRPC protocol; older agents use fallback WebSocket |
| **3.3.x** | 3.2.x, 3.3.x | Database schema v7 introduced |
| **3.2.x** | 3.1.x, 3.2.x | — |
| **3.1.x** | 3.0.x, 3.1.x | Initial GA release |

### Component Version Requirements

| Component | NCC 3.6.x | NCC 3.5.x | NCC 3.4.x |
|---|---|---|---|
| PostgreSQL | 14–16 | 13–15 | 12–14 |
| Redis | 7.0+ | 6.2–7.2 | 6.0–7.0 |
| Go (build) | 1.22+ | 1.21+ | 1.20+ |
| Node.js (UI) | 20 LTS | 18 LTS | 18 LTS |
| Kernel (Linux) | 5.10+ | 4.18+ | 4.15+ |
| systemd | 245+ | 245+ | 240+ |

### Upgrade Path Support

| From Version | To Version | Direct Upgrade | Intermediate Required |
|---|---|---|---|
| 3.4.x | 3.6.x | Yes | — |
| 3.3.x | 3.6.x | Yes | — |
| 3.2.x | 3.6.x | No | 3.3.x → 3.6.x |
| 3.1.x | 3.6.x | No | 3.1.x → 3.3.x → 3.6.x |
| 2.x | 3.x | No | Contact support for migration path |

---

## Rolling Upgrade Procedure — NCC

### Single Node NCC Upgrade

```bash
# 1. Enter maintenance mode (prevents new connections)
narad-ncc maintenance enable --message "Upgrade to v3.6.2 in progress"

# 2. Stop NCC service
sudo systemctl stop narad-ncc

# 3. Wait for graceful shutdown (up to 30 seconds)
sleep 30

# 4. Verify process is stopped
pgrep -f narad-ncc && echo "Still running!" || echo "Stopped"

# 5. Install new package
sudo apt update && sudo apt install narad-ncc=3.6.2 -y

# 6. Run database migrations
sudo narad-ncc migrate --direction up

# 7. Verify configuration compatibility
sudo narad-ncc config validate

# 8. Start NCC
sudo systemctl start narad-ncc

# 9. Wait for readiness
for i in $(seq 1 30); do
    curl -sk https://localhost/api/v1/health && break
    sleep 2
done

# 10. Disable maintenance mode
narad-ncc maintenance disable

# 11. Verify agent reconnection (allow 60 seconds)
sleep 60
narad-ncc agent list --status online | wc -l
```

### HA Cluster NCC Upgrade (Rolling)

**Architecture:** 3-node NCC cluster behind load balancer

```bash
# For each node in sequence (node2, node3, then node1):

# 1. Drain the node from load balancer
narad-ncc cluster drain --node node2.ncc.internal

# 2. Wait for active sessions to drain (upgrade timeout: 5 min)
narad-ncc cluster drain --node node2.ncc.internal --wait --timeout 300

# 3. Stop NCC on the node
ssh node2.ncc.internal "sudo systemctl stop narad-ncc"

# 4. Upgrade package
ssh node2.ncc.internal "sudo apt update && sudo apt install narad-ncc=3.6.2 -y"

# 5. Run migrations on the cluster leader only (node1)
#    Skip on followers — they sync from the leader

# 6. Start NCC on the upgraded node
ssh node2.ncc.internal "sudo systemctl start narad-ncc"

# 7. Wait for node to rejoin cluster
narad-ncc cluster status --wait-for-node node2.ncc.internal --timeout 120

# 8. Re-enable node in load balancer

# 9. Repeat for node3, then node1 (leader last)
```

### Load Balancer Health Check Configuration

```nginx
upstream narad_ncc {
    server ncc1.internal:443 max_fails=3 fail_timeout=30s;
    server ncc2.internal:443 max_fails=3 fail_timeout=30s;
    server ncc3.internal:443 max_fails=3 fail_timeout=30s;
}

# Health check endpoint
# GET /api/v1/health returns 200 when ready, 503 when draining/down
```

---

## Agent Upgrade Procedure

### Push Upgrade from NCC (Recommended)

```bash
# Upgrade a single agent
narad-ncc agent upgrade --agent prod-web-01 --version 3.6.2

# Upgrade all agents in a group
narad-ncc agent upgrade --group production --version 3.6.2

# Upgrade by filter (tags)
narad-ncc agent upgrade --filter "tags:us-east-1" --version 3.6.2

# Staged rollout: 10% → 50% → 100%
narad-ncc agent upgrade --group production --version 3.6.2 --strategy canary --percentage 10
# After monitoring for 1 hour:
narad-ncc agent upgrade --group production --version 3.6.2 --strategy canary --percentage 50
# After monitoring for 2 hours:
narad-ncc agent upgrade --group production --version 3.6.2 --strategy canary --percentage 100
```

The push upgrade process:

1. NCC downloads the new agent binary to the agent host
2. Agent verifies the binary checksum
3. Agent stops existing tunnel connections gracefully (waiting for in-flight data)
4. Agent installs the new binary (replaces in-place)
5. Agent restarts and reconnects to NCC
6. NCC verifies the new version and reports status

### Upgrade Window Configuration

```yaml
# In NCC config
agent_upgrade:
  max_concurrent: 50
  timeout_per_agent: 300s
  retry_failed: 3
  retry_delay: 60s
  health_check_grace_period: 30s
  allowed_windows:
    - days: [Monday, Tuesday, Wednesday, Thursday, Friday]
      hours: "02:00-06:00"
      timezone: "America/New_York"
```

### Manual Agent Upgrade — Linux

```bash
# 1. Stop agent
sudo systemctl stop narad-agent

# 2. Backup config
sudo cp /etc/narad/agent.yaml /etc/narad/agent.yaml.bak

# 3. Upgrade package
sudo apt update && sudo apt install narad-agent=3.6.2 -y
# or: sudo dnf upgrade narad-agent-3.6.2 -y

# 4. Verify config compatibility (new version may add required fields)
sudo narad-agent config validate --config /etc/narad/agent.yaml

# 5. Start agent
sudo systemctl start narad-agent

# 6. Verify registration
sudo journalctl -u narad-agent --since "1 min ago" | grep -i "registered"
```

### Manual Agent Upgrade — Windows

```powershell
# 1. Stop service
Stop-Service NaradAgent

# 2. Download new MSI
Invoke-WebRequest -Uri "https://ncc.company.com/downloads/narad-agent-windows-amd64-3.6.2.msi" `
    -OutFile "$env:TEMP\narad-agent-3.6.2.msi"

# 3. Upgrade (preserves config)
msiexec /i "$env:TEMP\narad-agent-3.6.2.msi" REINSTALL=ALL REINSTALLMODE=vomus /quiet /norestart

# 4. Start service
Start-Service NaradAgent

# 5. Verify
Get-Service NaradAgent
Get-Content "C:\ProgramData\Narad\Agent\logs\agent.log" -Tail 10
```

---

## Database Migration Steps

### Pre-Migration

```bash
# Check current schema version
narad-ncc migrate --status

# Sample output:
# Version  | Status      | Applied At
# ---------+-------------+--------------------
# 001      | applied     | 2025-01-15 10:00:00
# 002      | applied     | 2025-01-15 10:00:01
# ...
# 015      | applied     | 2025-06-01 14:30:00
# 016      | pending     | -
# 017      | pending     | -

# Dry-run migration (shows SQL without executing)
narad-ncc migrate --direction up --dry-run

# Estimate migration time
narad-ncc migrate --direction up --estimate
# Sample output:
# Migration 016: ~5 seconds (adds index on connections table)
# Migration 017: ~2 minutes (backfills audit_log.user_id column)
# Total estimated: ~3 minutes
```

### Running Migrations

```bash
# Run all pending migrations
narad-ncc migrate --direction up

# Run to a specific version
narad-ncc migrate --direction up --version 17

# Run a single migration step
narad-ncc migrate --direction up --step 1

# Example of a long-running migration with progress
narad-ncc migrate --direction up
# [016/017] Adding composite index on audit_log... 45% (12.3M / 27.1M rows)
```

### Large-Table Migration Strategies

For tables with >10 million rows:

```bash
# Use online migration (no table locking)
narad-ncc migrate --direction up --online --table connections
narad-ncc migrate --direction up --online --table audit_log

# With batch size control
narad-ncc migrate --direction up --online --batch-size 50000 --pause-between-batches 100ms
```

### Post-Migration Verification

```bash
# Verify all migrations applied
narad-ncc migrate --status | grep -c "pending"
# Expected: 0

# Verify table integrity
narad-ncc db verify-integrity

# Check for orphaned data
narad-ncc db check-orphans

# Re-analyze tables for query planner
narad-ncc db analyze
```

---

## Rollback Procedure

### NCC Rollback

```bash
# 1. Enable maintenance mode
narad-ncc maintenance enable --message "Rollback in progress"

# 2. Stop NCC
sudo systemctl stop narad-ncc

# 3. Downgrade package (if downgrade path is supported)
sudo apt install narad-ncc=3.6.1 -y
# If package downgrade is blocked:
# sudo dpkg --force-downgrade -i /backups/narad-ncc_3.6.1_amd64.deb

# 4. Rollback database migrations
sudo narad-ncc migrate --direction down --version 15
# WARNING: Destructive! Data added by migrations 16+ will be lost.

# 5. Restore config from backup
sudo cp /backups/ncc-config-backup.yaml /etc/narad/ncc.yaml

# 6. Start NCC
sudo systemctl start narad-ncc

# 7. Disable maintenance mode
narad-ncc maintenance disable

# 8. Verify
narad-ncc healthcheck
```

### Full Disaster Rollback (Restore from Backup)

```bash
# 1. Stop NCC
sudo systemctl stop narad-ncc

# 2. Restore database
PGPASSWORD="$DB_PASS" pg_restore -h localhost -U narad -d narad_ncc \
  --clean --if-exists \
  /backups/ncc-pre-upgrade-20250101-020000.dump

# 3. Restore configuration
sudo rm -rf /etc/narad/
sudo tar -xzf /backups/ncc-config-20250101-020000.tar.gz -C /

# 4. Reinstall previous NCC version
sudo apt install narad-ncc=3.6.1 -y

# 5. Restore Redis data (if required)
sudo systemctl stop redis-server
sudo cp /backups/redis-dump.rdb /var/lib/redis/dump.rdb
sudo systemctl start redis-server

# 6. Start NCC
sudo systemctl start narad-ncc

# 7. Verify all agents reconnect
sleep 120
narad-ncc agent list --status online
```

### Agent Rollback (Push from NCC)

```bash
# Rollback a specific agent
narad-ncc agent rollback --agent prod-web-01

# Rollback all agents in a group
narad-ncc agent rollback --group staging

# Rollback agents upgraded in the last batch
narad-ncc agent rollback --since-last-upgrade --group production
```

### Rollback Decision Matrix

| Issue | Rollback Recommended? | Alternative |
|---|---|---|
| >10% agents disconnected | Yes — full rollback | — |
| <10% agents disconnected | Partial — rollback affected agents | Re-push upgrade to failed agents |
| Database corruption | Yes — full disaster rollback | — |
| UI broken but agents OK | No — hotfix patch | Run prev UI container alongside |
| Performance degradation | Conditional | If <20% degradation, tune config; else rollback |
| Minor cosmetic issues | No | Schedule fix in next patch release |

---

## Post-Upgrade Verification

### Automated Health Check

```bash
# Run comprehensive health check
narad-ncc healthcheck --post-upgrade

# Sample output:
# [PASS] Database connectivity
# [PASS] Redis connectivity
# [PASS] API responsiveness (ping: 12ms)
# [PASS] WebSocket gateway
# [PASS] Certificate validity (expires: 2026-03-15)
# [PASS] Agent heartbeats: 247/247 online
# [PASS] Database migrations: all applied (v17)
# [PASS] License valid (expires: 2026-12-31)
# [WARN] 3 agents running older version (3.6.1)
# [PASS] HA cluster: 3/3 nodes healthy
```

### Manual Verification Checklist

| Check | Method | Expected |
|---|---|---|
| NCC UI loads | Browse to `https://ncc.company.com` | Login page renders |
| Login works | Attempt login with admin credentials | Successful, dashboard loads |
| Agent count | `narad-ncc agent list --count` | Same as pre-upgrade |
| All agents online | `narad-ncc agent list --status online --count` | Matches total agent count |
| Existing connections work | `narad-ncc connection test --id <id>` | All pass |
| New connections create | Create a test connection via UI | Tunnel established |
| Audit logs accessible | Navigate to Audit Logs in UI | Events visible |
| Alerts functional | Generate a test alert | Alert received via configured channels |
| RBAC intact | Log in with non-admin user | Correct permissions observed |
| API works | `curl -k https://ncc.company.com/api/v1/version` | Returns new version |
| Metrics exported | Check Prometheus endpoint | `/metrics` returns data |

### Performance Baseline Comparison

```bash
# Run before the upgrade window opens
narad-ncc benchmark --output /backups/baseline-before.json

# Run after upgrade
narad-ncc benchmark --output /backups/baseline-after.json

# Compare
narad-ncc benchmark compare --before /backups/baseline-before.json --after /backups/baseline-after.json

# Sample output:
# Metric                    Before    After     Change
# API response time (p50)   45ms      42ms      -6.7%
# API response time (p99)   210ms     215ms     +2.4%
# Agent registration time   1.2s      1.1s      -8.3%
# Tunnel establishment      180ms     175ms     -2.8%
# Database query (p95)      32ms      28ms      -12.5%
# Memory usage              2.1GB     2.4GB     +14.3%  <-- Investigate
```

### Smoke Test Script

```bash
#!/bin/bash
# post-upgrade-smoke-test.sh

NCC_HOST="ncc.company.com"
API_BASE="https://${NCC_HOST}/api/v1"
TOKEN="<api-token>"

echo "=== Narad Post-Upgrade Smoke Test ==="

echo -n "1. Health check... "
STATUS=$(curl -sk -o /dev/null -w "%{http_code}" "${API_BASE}/health")
[[ "$STATUS" == "200" ]] && echo "PASS" || echo "FAIL ($STATUS)"

echo -n "2. Version check... "
VERSION=$(curl -sk "${API_BASE}/version" | jq -r '.version')
echo "$VERSION"

echo -n "3. Agent count... "
AGENTS=$(curl -sk -H "Authorization: Bearer $TOKEN" "${API_BASE}/agents" | jq '.total')
echo "$AGENTS agents"

echo -n "4. Online agent count... "
ONLINE=$(curl -sk -H "Authorization: Bearer $TOKEN" "${API_BASE}/agents?status=online" | jq '.total')
echo "$ONLINE online"

echo -n "5. Database health... "
curl -sk -H "Authorization: Bearer $TOKEN" "${API_BASE}/health/db" | jq '.status'

echo -n "6. Redis health... "
curl -sk -H "Authorization: Bearer $TOKEN" "${API_BASE}/health/redis" | jq '.status'

echo "=== Smoke test complete ==="
```

---

## Breaking Changes Documentation

### Version 3.6.0

| Change | Impact | Migration Action |
|---|---|---|
| **TLS 1.2 disabled** | Agents on 3.4.x or older cannot connect | Upgrade agents to 3.5+ before upgrading NCC |
| **gRPC becomes default** | WebSocket fallback is deprecated | No action; automatic negotiation |
| **Agent groups mandatory** | Agents without a group are rejected | Assign groups to all ungrouped agents before upgrade |
| **Audit log format changed** | Custom log parsers may break | Update parsing rules to new JSON schema |
| **`narad-ncc config set` deprecated** | Removed in CLI | Use `narad-ncc config edit` or direct file editing |
| **RBAC: `viewer` role split** | `viewer` becomes `readonly` and `operator_readonly` | Re-assign users to appropriate new roles |
| **Redis sentinel support removed** | Redis sentinel no longer supported | Migrate to Redis Cluster or standalone |

### Version 3.5.0

| Change | Impact | Migration Action |
|---|---|---|
| **Password hashing upgraded to Argon2id** | Existing password hashes auto-upgraded on next login | No action; transparent |
| **Agent heartbeat interval minimum 15s** | Configs with <15s are rejected | Update agent configs |
| **Connection `max_idle` field renamed** | `max_idle` → `idle_timeout_seconds` | Update all connection definitions and API calls |
| **Webhook alert format changed** | Custom webhook receivers may fail | Update receiver to new JSON payload format |

### Migration Compatibility Script

```bash
#!/bin/bash
# check-breaking-changes.sh

TARGET_VERSION="${1:-3.6.0}"
CURRENT_VERSION=$(narad-ncc version --short)

echo "Checking breaking changes between $CURRENT_VERSION and $TARGET_VERSION..."

# Check agent versions
echo "--- Agents below minimum supported version ---"
narad-ncc agent list --format json | jq -r '.[] | select(.version < "3.5.0") | "\(.name)\t\(.version)"'

# Check for ungrouped agents
echo "--- Ungrouped agents ---"
narad-ncc agent list --format json | jq -r '.[] | select(.group == null or .group == "") | .name'

# Check connection fields
echo "--- Connections using deprecated fields ---"
narad-ncc connection list --format json | jq -r '.[] | select(.max_idle != null) | "\(.name) uses max_idle (renamed in 3.5+)"'

# Check for deprecated config keys
echo "--- Deprecated configuration keys ---"
grep -r "max_idle\|legacy_auth\|sentinel" /etc/narad/ncc.yaml
```

---

## Related Documentation

- [Installation Guide](InstallationGuide.md)
- [Troubleshooting](Troubleshooting.md)
- [SOP — Maintenance Window](SOP.md#maintenance-window-sop)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
