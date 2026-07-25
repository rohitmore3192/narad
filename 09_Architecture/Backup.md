# Narad Backup and Restore Strategy

## Table of Contents

1. [What to Backup](#what-to-backup)
2. [Backup Frequency](#backup-frequency)
3. [Backup Retention Policy](#backup-retention-policy)
4. [Automated Backup Scripts](#automated-backup-scripts)
5. [Offsite Backup Strategy](#offsite-backup-strategy)
6. [Backup Verification Process](#backup-verification-process)
7. [Restore Procedure](#restore-procedure)
8. [Disaster Recovery Objectives](#disaster-recovery-objectives)
9. [Backup Encryption](#backup-encryption)

---

## What to Backup

### Backup Components Matrix

| Component | Type | Size (Est.) | Priority | Backup Method | Encryption |
|-----------|------|------------|----------|---------------|------------|
| PostgreSQL Database | Full dump | 10-500 GB | Critical | `pg_dump` + WAL archiving | AES-256 |
| Configuration Files | File copy | < 10 MB | Critical | Encrypted tar | AES-256 |
| TLS Certificates | File copy | < 5 MB | Critical | Encrypted tar | AES-256 |
| NCC Logs | File copy | 1-100 GB | Medium | Compressed tar | AES-256 |
| MinIO Objects (artifacts) | S3 sync | 10-500 GB | High | `rclone` or `aws s3 sync` | AES-256 |
| Redis Data | RDB dump | 1-10 GB | Low | `BGSAVE` | Optional |
| Grafana Dashboards | JSON export | < 10 MB | Medium | Grafana API | - |
| Prometheus TSDB | Snapshot | 10-200 GB | Low | Prometheus API snapshot | - |
| Agent State (checkpoints) | File copy | 1-50 GB | Medium | File sync | AES-256 |

### PostgreSQL Backup Details

```sql
-- Database objects to backup
SELECT schemaname, tablename
FROM pg_tables
WHERE schemaname IN (
    'narad_users',      -- User accounts, roles, permissions
    'narad_agents',     -- Agent registrations, metadata, status
    'narad_tasks',      -- Task definitions, schedules, history
    'narad_artifacts',  -- Artifact metadata (not blob content)
    'narad_configs',    -- Configuration templates, profiles
    'narad_audit',      -- Audit logs, compliance data
    'narad_notifications' -- Notification history, templates
);
```

PostgreSQL backup includes all schemas, table data, sequences, indexes, functions, triggers, and extensions.

### Configuration Files to Backup

| File Path | Content |
|-----------|---------|
| `/etc/narad/narad.yaml` | Main NCC configuration |
| `/etc/narad/environment` | Environment variables (secrets) |
| `/etc/narad/certs/server.crt` | TLS certificate |
| `/etc/narad/certs/server.key` | TLS private key |
| `/etc/narad/agent-tokens.yaml` | Agent registration tokens |
| `/etc/nginx/sites-available/narad` | Nginx reverse proxy config |
| `/etc/prometheus/prometheus.yml` | Prometheus configuration |
| `/etc/prometheus/rules/*.yml` | Alert rules |
| `/etc/grafana/provisioning/**/*` | Grafana dashboards and datasources |

### Exclusion List

The following are NOT backed up:
- Local temporary files (`/tmp`, `/var/tmp`)
- Docker images (can be rebuilt from registry)
- OS-level files (can be provisioned via IaC)
- Prometheus WAL (transient, re-scrapes after restart)
- Build caches
- Node modules / dependency cache directories

---

## Backup Frequency

### Backup Schedule

| Backup Type | Frequency | Window | Retention | Method |
|-------------|-----------|--------|-----------|--------|
| **Continuous WAL Archiving** | Continuous | N/A | 7 days | PostgreSQL `archive_command` |
| **Hourly Incremental** | Every 1 hour | 5 min window | 24 hours | `pg_dump` with `--schema-only` delta |
| **Daily Full** | Every 24 hours | 02:00-04:00 UTC | 14 days | `pg_dumpall` + file snapshots |
| **Weekly Archival** | Every Sunday | 04:00-08:00 UTC | 90 days | Full encrypted archive |
| **Monthly Offsite** | 1st of month | Anytime | 12 months | Encrypted offsite archive |
| **Quarterly DR Test** | Every 90 days | Planned window | N/A | Full restore verification |

### Cron Schedule Definition

```cron
# /etc/cron.d/narad-backup

# Hourly incremental backup
0 * * * * narad /opt/narad/scripts/backup-hourly.sh >> /var/log/narad/backup-hourly.log 2>&1

# Daily full backup
0 2 * * * narad /opt/narad/scripts/backup-daily.sh >> /var/log/narad/backup-daily.log 2>&1

# Weekly archival backup
0 4 * * 0 narad /opt/narad/scripts/backup-weekly.sh >> /var/log/narad/backup-weekly.log 2>&1

# Monthly offsite backup
0 6 1 * * narad /opt/narad/scripts/backup-monthly.sh >> /var/log/narad/backup-monthly.log 2>&1

# Backup verification (runs after daily backup)
30 4 * * * narad /opt/narad/scripts/backup-verify.sh >> /var/log/narad/backup-verify.log 2>&1

# Cleanup old backups (runs after weekly)
30 8 * * 0 narad /opt/narad/scripts/backup-cleanup.sh >> /var/log/narad/backup-cleanup.log 2>&1
```

### Backup Timing Considerations

- PostgreSQL backups use `--no-owner` and `--no-acl` for portability
- Full backups run during off-peak hours (02:00-04:00 UTC)
- WAL archiving is continuous with 5-minute archive timeout
- No application downtime required for any backup type
- Backups are performed on a read replica when available to avoid primary load

---

## Backup Retention Policy

### Retention Matrix

| Backup Type | On-Premises Retention | Offsite Retention | Storage Tier |
|-------------|----------------------|-------------------|--------------|
| WAL Archives | 7 days | 3 days | Hot (SSD) |
| Hourly Incremental | 24 hours | N/A | Hot (SSD) |
| Daily Full | 14 days | 30 days | Hot → Warm (HDD after 7d) |
| Weekly Archival | 60 days | 90 days | Warm (HDD) |
| Monthly Offsite | N/A (offsite only) | 12 months | Cold (Object Storage) |
| Quarterly DR Test | 1 year | 1 year | Cold (Object Storage) |

### Retention Implementation

```bash
# Hourly cleanup: delete increments older than 24 hours
find /backups/hourly -name "*.sql.gz" -mtime +1 -delete

# Daily cleanup: delete dailies older than 14 days
find /backups/daily -name "*.tar.gz.enc" -mtime +14 -delete

# Weekly cleanup: delete weeklies older than 60 days
find /backups/weekly -name "*.tar.gz.enc" -mtime +60 -delete

# Monthly cleanup: delete monthlies older than 365 days (offsite)
# Handled by S3 lifecycle policy on the offsite bucket
```

### S3 Lifecycle Policy (Offsite)

```json
{
  "Rules": [
    {
      "Id": "narad-backup-lifecycle",
      "Status": "Enabled",
      "Filter": {
        "Prefix": "narad-backups/"
      },
      "Transitions": [
        {
          "Days": 30,
          "StorageClass": "STANDARD_IA"
        },
        {
          "Days": 90,
          "StorageClass": "GLACIER_FLEXIBLE_RETRIEVAL"
        },
        {
          "Days": 365,
          "StorageClass": "DEEP_ARCHIVE"
        }
      ],
      "Expiration": {
        "Days": 730
      }
    }
  ]
}
```

---

## Automated Backup Scripts

### Hourly Incremental Backup Script

```bash
#!/bin/bash
# /opt/narad/scripts/backup-hourly.sh
set -euo pipefail

BACKUP_DIR="/backups/hourly"
DATETIME=$(date +%Y%m%d_%H%M%S)
DB_NAME="narad"
DB_USER="narad"
DB_HOST="${NARAD_DB_HOST:-127.0.0.1}"
DB_PORT="${NARAD_DB_PORT:-5432}"
PGPASSWORD="${NARAD_DB_PASSWORD}"
export PGPASSWORD

mkdir -p "$BACKUP_DIR"

pg_dump \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    -d "$DB_NAME" \
    --format=custom \
    --compress=9 \
    --no-owner \
    --no-acl \
    --section=data \
    --verbose \
    -f "${BACKUP_DIR}/narad-hourly-${DATETIME}.dump" \
    2>> /var/log/narad/backup-error.log

echo "Hourly incremental backup completed: narad-hourly-${DATETIME}.dump"

find "$BACKUP_DIR" -name "*.dump" -mmin +1440 -delete
```

### Daily Full Backup Script

```bash
#!/bin/bash
# /opt/narad/scripts/backup-daily.sh
set -euo pipefail

BACKUP_DIR="/backups/daily"
TEMP_DIR="/tmp/narad-backup-$$"
DATETIME=$(date +%Y%m%d)
DB_NAME="narad"
DB_USER="narad"
DB_HOST="${NARAD_DB_HOST:-127.0.0.1}"
DB_PORT="${NARAD_DB_PORT:-5432}"
PGPASSWORD="${NARAD_DB_PASSWORD}"
export PGPASSWORD
ENCRYPTION_KEY="${NARAD_BACKUP_KEY}"

mkdir -p "$BACKUP_DIR" "$TEMP_DIR"

echo "Starting daily full backup: $(date -u)"

# 1. PostgreSQL Full Dump
echo "  [1/6] Backing up PostgreSQL..."
pg_dumpall \
    -h "$DB_HOST" \
    -p "$DB_PORT" \
    -U "$DB_USER" \
    --clean \
    --if-exists \
    --no-owner \
    --no-acl \
    --verbose \
    -f "${TEMP_DIR}/postgres-full.sql" \
    2>> /var/log/narad/backup-error.log

gzip -9 "${TEMP_DIR}/postgres-full.sql"

# 2. Configuration Files
echo "  [2/6] Backing up configuration files..."
tar czf "${TEMP_DIR}/config.tar.gz" \
    -C /etc/narad . \
    -C /etc/nginx/sites-available narad \
    -C /etc/prometheus prometheus.yml rules/

# 3. TLS Certificates
echo "  [3/6] Backing up TLS certificates..."
tar czf "${TEMP_DIR}/certs.tar.gz" -C /etc/narad/certs .

# 4. MinIO/Artifacts Metadata
echo "  [4/6] Backing up artifact metadata..."
aws s3 sync "s3://narad-artifacts/" "${TEMP_DIR}/artifacts-metadata/" \
    --endpoint-url "${NARAD_S3_ENDPOINT}" \
    --exclude "*.bin" --exclude "*.tar.gz" \
    --quiet

# 5. Redis Snapshot (for completeness)
echo "  [5/6] Triggering Redis snapshot..."
redis-cli -a "${NARAD_REDIS_PASSWORD}" --no-auth-warning BGSAVE > /dev/null 2>&1

# 6. Create Final Archive
echo "  [6/6] Creating final encrypted archive..."
ARCHIVE_NAME="narad-full-${DATETIME}.tar.gz.enc"
tar czf "${TEMP_DIR}/narad-full-${DATETIME}.tar.gz" -C "$TEMP_DIR" .

openssl enc -aes-256-cbc \
    -salt \
    -pbkdf2 \
    -iter 100000 \
    -pass "pass:${ENCRYPTION_KEY}" \
    -in "${TEMP_DIR}/narad-full-${DATETIME}.tar.gz" \
    -out "${BACKUP_DIR}/${ARCHIVE_NAME}"

# Generate SHA-256 checksum
sha256sum "${BACKUP_DIR}/${ARCHIVE_NAME}" > "${BACKUP_DIR}/${ARCHIVE_NAME}.sha256"

# Cleanup temp
rm -rf "$TEMP_DIR"

# Create symlink to latest
ln -sf "${BACKUP_DIR}/${ARCHIVE_NAME}" "${BACKUP_DIR}/narad-full-latest.tar.gz.enc"
ln -sf "${BACKUP_DIR}/${ARCHIVE_NAME}.sha256" "${BACKUP_DIR}/narad-full-latest.tar.gz.enc.sha256"

echo "Daily full backup completed: ${ARCHIVE_NAME}"
echo "Backup size: $(du -h "${BACKUP_DIR}/${ARCHIVE_NAME}" | cut -f1)"
```

### Weekly Archival Backup Script

```bash
#!/bin/bash
# /opt/narad/scripts/backup-weekly.sh
set -euo pipefail

BACKUP_DIR="/backups/weekly"
OFFSITE_BUCKET="s3://narad-offsite-backups"
DATETIME=$(date +%Y%m%d)
WEEK_NUM=$(date +%Y-W%V)
ENCRYPTION_KEY="${NARAD_BACKUP_KEY}"

mkdir -p "$BACKUP_DIR"

echo "Starting weekly archival backup: $(date -u)"

# 1. Full PostgreSQL schema + data with custom format
echo "  [1/5] Backing up PostgreSQL (custom format)..."
PGPASSWORD="${NARAD_DB_PASSWORD}" pg_dump \
    -h "${NARAD_DB_HOST:-127.0.0.1}" \
    -p "${NARAD_DB_PORT:-5432}" \
    -U narad \
    -d narad \
    --format=custom \
    --compress=9 \
    --blobs \
    --verbose \
    -f "${BACKUP_DIR}/narad-${DATETIME}-week${WEEK_NUM}.pgdump" \
    2>> /var/log/narad/backup-error.log

# 2. Configurations
echo "  [2/5] Archiving configurations..."
tar czf "${BACKUP_DIR}/narad-config-${DATETIME}.tar.gz" /etc/narad/

# 3. Log archives
echo "  [3/5] Archiving rotated logs..."
find /var/log/narad -name "*.log.$(date +%Y)*" -o -name "*.log.$(date -d '7 days ago' +%Y)*" | \
    tar czf "${BACKUP_DIR}/narad-logs-${DATETIME}.tar.gz" -T -

# 4. Grafana dashboards
echo "  [4/5] Exporting Grafana dashboards..."
curl -sk -u "${GRAFANA_ADMIN_USER}:${GRAFANA_ADMIN_PASSWORD}" \
    "https://narad.example.com/grafana/api/search?type=dash-db" | \
    jq -r '.[].uid' | while read uid; do
        curl -sk -u "${GRAFANA_ADMIN_USER}:${GRAFANA_ADMIN_PASSWORD}" \
            "https://narad.example.com/grafana/api/dashboards/uid/${uid}" \
            -o "${BACKUP_DIR}/grafana-dashboard-${uid}-${DATETIME}.json"
    done

# 5. Encrypt and upload to offsite
echo "  [5/5] Encrypting and uploading to offsite storage..."
tar czf "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz" \
    -C "$BACKUP_DIR" \
    "narad-${DATETIME}-week${WEEK_NUM}.pgdump" \
    "narad-config-${DATETIME}.tar.gz" \
    "narad-logs-${DATETIME}.tar.gz" \
    "grafana-dashboard-"*"-${DATETIME}.json"

openssl enc -aes-256-cbc \
    -salt -pbkdf2 -iter 100000 \
    -pass "pass:${ENCRYPTION_KEY}" \
    -in "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz" \
    -out "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz.enc"

sha256sum "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz.enc" \
    > "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz.enc.sha256"

# Upload to offsite
aws s3 cp "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz.enc" \
    "${OFFSITE_BUCKET}/weekly/" --sse AES256 --quiet
aws s3 cp "${BACKUP_DIR}/narad-weekly-${WEEK_NUM}.tar.gz.enc.sha256" \
    "${OFFSITE_BUCKET}/weekly/" --sse AES256 --quiet

echo "Weekly archival backup completed: narad-weekly-${WEEK_NUM}.tar.gz.enc"
```

### Backup Configuration

```bash
# /etc/narad/backup-env.conf
export NARAD_DB_HOST="127.0.0.1"
export NARAD_DB_PORT="5432"
export NARAD_DB_PASSWORD="<redacted>"
export NARAD_REDIS_PASSWORD="<redacted>"
export NARAD_S3_ENDPOINT="https://minio.narad.example.com"
export NARAD_BACKUP_KEY="<base64-encoded-256-bit-key>"
export GRAFANA_ADMIN_USER="admin"
export GRAFANA_ADMIN_PASSWORD="<redacted>"
```

---

## Offsite Backup Strategy

### Architecture

```
┌──────────────────┐     ┌─────────────────┐     ┌───────────────────┐
│  Primary Site     │────▶│  Offsite Storage │────▶│  DR Site (restore)│
│  (NCC Server)     │     │  (S3/Blob/GCS)   │     │  (Secondary NCC)  │
└──────────────────┘     └─────────────────┘     └───────────────────┘
         │                        │                          │
    Local NAS               S3 Lifecycle              Quarterly DR Tests
    Retention: 14d          Retention: 365d           RTO Validation
```

### Offsite Providers

| Provider | Service | Use Case | Region |
|----------|---------|----------|--------|
| AWS S3 | S3 Standard → Glacier | Primary offsite backup | Cross-region (us-east-1 → eu-west-1) |
| Azure Blob | Hot → Cool → Archive | Secondary offsite (redundant) | Cross-region |
| GCP Cloud Storage | Standard → Nearline → Archive | Tertiary (compliance) | Cross-region |
| Wasabi | Hot Storage | Low-cost alternative | Cross-region |

### Transfer Method

1. **Direct upload**: For weekly/monthly backups via `aws s3 cp` with SSE
2. **rclone sync**: For continuous artifact synchronization
3. **pgBackRest**: For PostgreSQL WAL archiving directly to S3

### rclone Configuration

```ini
# /opt/narad/.config/rclone/rclone.conf
[narad-offsite-s3]
type = s3
provider = AWS
env_auth = false
access_key_id = ${NARAD_S3_ACCESS_KEY}
secret_access_key = ${NARAD_S3_SECRET_KEY}
region = eu-west-1
location_constraint = eu-west-1
acl = private
server_side_encryption = AES256
storage_class = STANDARD

[narad-offsite-azure]
type = azureblob
account = naradbackups
key = ${NARAD_AZURE_KEY}
```

### Bandwidth Throttling

```bash
# Limit upload bandwidth to 50 Mbps during business hours
rclone sync /backups/weekly narad-offsite-s3:narad-backups/weekly/ \
    --bwlimit "08:00,50M 18:00,500M" \
    --transfers 4 \
    --checkers 8 \
    --retries 3 \
    --progress
```

---

## Backup Verification Process

### Automated Verification

The verification script runs daily after backups complete:

```bash
#!/bin/bash
# /opt/narad/scripts/backup-verify.sh
set -euo pipefail

BACKUP_FILE=$(readlink -f /backups/daily/narad-full-latest.tar.gz.enc)
ENCRYPTION_KEY="${NARAD_BACKUP_KEY}"
VERIFY_DIR="/tmp/narad-backup-verify-$$"
LOG_FILE="/var/log/narad/backup-verify.log"

echo "=== Backup Verification $(date -u) ===" | tee -a "$LOG_FILE"

if [ ! -f "$BACKUP_FILE" ]; then
    echo "ERROR: No backup file found" | tee -a "$LOG_FILE"
    exit 1
fi

# 1. Verify checksum
echo "[1/5] Verifying checksum..." | tee -a "$LOG_FILE"
sha256sum -c "${BACKUP_FILE}.sha256" || {
    echo "FAIL: Checksum verification failed" | tee -a "$LOG_FILE"
    exit 1
}
echo "  PASS: Checksum matches" | tee -a "$LOG_FILE"

# 2. Verify encryption header
echo "[2/5] Verifying encryption header..." | tee -a "$LOG_FILE"
openssl enc -aes-256-cbc -d -salt -pbkdf2 -iter 100000 \
    -pass "pass:${ENCRYPTION_KEY}" \
    -in "$BACKUP_FILE" \
    -out /dev/null 2>/dev/null || {
    echo "FAIL: Decryption header verification failed" | tee -a "$LOG_FILE"
    exit 1
}
echo "  PASS: Encryption header valid" | tee -a "$LOG_FILE"

# 3. Test decryption
echo "[3/5] Test decrypting..." | tee -a "$LOG_FILE"
mkdir -p "$VERIFY_DIR"
openssl enc -aes-256-cbc -d -salt -pbkdf2 -iter 100000 \
    -pass "pass:${ENCRYPTION_KEY}" \
    -in "$BACKUP_FILE" \
    -out "${VERIFY_DIR}/backup.tar.gz" || {
    echo "FAIL: Decryption failed" | tee -a "$LOG_FILE"
    exit 1
}
echo "  PASS: Decryption successful" | tee -a "$LOG_FILE"

# 4. Verify archive integrity
echo "[4/5] Verifying archive integrity..." | tee -a "$LOG_FILE"
tar tzf "${VERIFY_DIR}/backup.tar.gz" > /dev/null 2>&1 || {
    echo "FAIL: Archive integrity check failed" | tee -a "$LOG_FILE"
    exit 1
}
echo "  PASS: Archive integrity valid" | tee -a "$LOG_FILE"

# 5. Verify SQL dump validity
echo "[5/5] Verifying SQL dump syntax..." | tee -a "$LOG_FILE"
tar xzf "${VERIFY_DIR}/backup.tar.gz" -C "$VERIFY_DIR" 'postgres-full.sql.gz' 2>/dev/null
if [ -f "${VERIFY_DIR}/postgres-full.sql.gz" ]; then
    zcat "${VERIFY_DIR}/postgres-full.sql.gz" | head -c 10000 | grep -q "PostgreSQL database dump" || {
        echo "FAIL: SQL dump validity check failed" | tee -a "$LOG_FILE"
        exit 1
    }
    echo "  PASS: SQL dump header valid" | tee -a "$LOG_FILE"
fi

# Cleanup
rm -rf "$VERIFY_DIR"

# Send metrics to monitoring
echo "narad_backup_verification_success 1" | tee -a "$LOG_FILE"
echo "=== Backup verification PASSED ===" | tee -a "$LOG_FILE"

exit 0
```

### Manual Verification Checklist

| # | Check | Command | Expected |
|---|-------|---------|----------|
| 1 | Backup file exists | `ls -lh /backups/daily/narad-full-latest.tar.gz.enc` | File present with non-zero size |
| 2 | Checksum valid | `sha256sum -c /backups/daily/narad-full-latest.tar.gz.enc.sha256` | `OK` |
| 3 | Decrypt succeeds | `openssl enc -aes-256-cbc -d ... -out /dev/null` | No errors |
| 4 | Archive can be listed | `openssl ... \| tar tzf -` | File listing shown |
| 5 | SQL dump can be imported | Restore to test DB, check row counts | Matches production |
| 6 | Configs restorable | Extract configs, diff with running config | No unexpected differences |

### Verification Schedule

| Frequency | Type | Performed By | Notification |
|-----------|------|-------------|--------------|
| Daily (automated) | Integrity + decryption test | Cron + script | On failure: PagerDuty alert |
| Weekly | Partial restore to staging DB | DevOps engineer | Email report |
| Monthly | Full restore to DR environment | DevOps + QA | Formal test report |
| Quarterly | Full DR failover test | All teams | Audit report |

---

## Restore Procedure

### Prerequisites

- Backup file (`.tar.gz.enc`)
- Encryption key (`NARAD_BACKUP_KEY`)
- Database server (PostgreSQL 16, clean install)
- NCC binary installed
- Configuration restored

### Step-by-Step Restore

#### Step 1: Prepare Target Environment

```bash
sudo apt-get update
sudo apt-get install -y postgresql-16 postgresql-client-16 redis-server

sudo systemctl stop narad-ncc

sudo systemctl start postgresql redis-server
```

#### Step 2: Decrypt and Extract Backup

```bash
BACKUP_FILE="/path/to/narad-full-20260717.tar.gz.enc"
RESTORE_DIR="/tmp/narad-restore"

mkdir -p "$RESTORE_DIR"

openssl enc -aes-256-cbc -d -salt -pbkdf2 -iter 100000 \
    -pass "pass:${NARAD_BACKUP_KEY}" \
    -in "$BACKUP_FILE" \
    -out "${RESTORE_DIR}/backup.tar.gz"

tar xzf "${RESTORE_DIR}/backup.tar.gz" -C "$RESTORE_DIR"

ls -la "$RESTORE_DIR"
```

#### Step 3: Restore PostgreSQL Database

```bash
sudo -u postgres dropdb --if-exists narad
sudo -u postgres createdb -O narad narad

sudo -u postgres psql -d narad -c "CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";"
sudo -u postgres psql -d narad -c "CREATE EXTENSION IF NOT EXISTS \"pgcrypto\";"
sudo -u postgres psql -d narad -c "CREATE EXTENSION IF NOT EXISTS \"pg_stat_statements\";"

zcat "${RESTORE_DIR}/postgres-full.sql.gz" | \
    PGPASSWORD="${NARAD_DB_PASSWORD}" psql \
    -h 127.0.0.1 -p 5432 -U narad -d narad \
    -v ON_ERROR_STOP=1

echo "Database restore completed."
```

#### Step 4: Restore Configuration Files

```bash
sudo cp -r "${RESTORE_DIR}/config/"* /etc/narad/
sudo chown -R narad:narad /etc/narad/
sudo chmod 600 /etc/narad/environment
sudo chmod 600 /etc/narad/certs/server.key

sudo cp "${RESTORE_DIR}/config/nginx/narad" /etc/nginx/sites-available/narad
sudo ln -sf /etc/nginx/sites-available/narad /etc/nginx/sites-enabled/narad
sudo nginx -t && sudo systemctl reload nginx
```

#### Step 5: Restore TLS Certificates

```bash
sudo cp "${RESTORE_DIR}/certs/"* /etc/narad/certs/
sudo chown narad:narad /etc/narad/certs/*
sudo chmod 600 /etc/narad/certs/server.key
```

#### Step 6: Restore Redis Data (Optional)

```bash
sudo systemctl stop redis-server

sudo cp "${RESTORE_DIR}/redis/dump.rdb" /var/lib/redis/dump.rdb
sudo chown redis:redis /var/lib/redis/dump.rdb

sudo systemctl start redis-server
redis-cli -a "${NARAD_REDIS_PASSWORD}" --no-auth-warning PING
```

#### Step 7: Restore MinIO Objects

```bash
aws s3 sync "${RESTORE_DIR}/artifacts-metadata/" "s3://narad-artifacts/" \
    --endpoint-url "${NARAD_S3_ENDPOINT}"
```

#### Step 8: Verify Database Integrity

```sql
-- Check key table row counts
SELECT 'users' AS table_name, COUNT(*) AS row_count FROM narad_users.users
UNION ALL
SELECT 'agents', COUNT(*) FROM narad_agents.agents
UNION ALL
SELECT 'tasks', COUNT(*) FROM narad_tasks.tasks
UNION ALL
SELECT 'audit_logs', COUNT(*) FROM narad_audit.audit_logs;

-- Check sequences
SELECT sequence_name, last_value FROM information_schema.sequences
WHERE sequence_schema LIKE 'narad_%';

-- Verify indexes
SELECT schemaname, tablename, indexname, indexdef
FROM pg_indexes
WHERE schemaname LIKE 'narad_%'
ORDER BY schemaname, tablename;
```

#### Step 9: Start NCC Service

```bash
sudo systemctl start narad-ncc
sudo systemctl status narad-ncc

sleep 10

curl -sk https://localhost:8443/api/v1/health/deep
```

#### Step 10: Post-Restore Verification

```bash
#!/bin/bash
echo "=== Post-Restore Verification ==="

# Health endpoint
curl -sk https://localhost:8443/api/v1/health/deep | jq .

# Count agents
curl -sk -H "Authorization: Bearer ${NARAD_API_TOKEN}" \
    https://localhost:8443/api/v1/agents | jq '.items | length'

# Verify task history
curl -sk -H "Authorization: Bearer ${NARAD_API_TOKEN}" \
    https://localhost:8443/api/v1/tasks?limit=5 | jq '.items[] | {id, status, created_at}'

# Check agent reconnection
sleep 30
curl -sk https://localhost:8443/api/v1/health/deep | jq '.checks.agents_connected'

echo "=== Restore verification complete ==="
```

### Restore Time Estimates

| Data Size | Decrypt Time | DB Restore Time | Total Restore (Est.) |
|-----------|-------------|-----------------|---------------------|
| 10 GB | ~2 min | ~5 min | ~15 min |
| 50 GB | ~10 min | ~20 min | ~35 min |
| 100 GB | ~20 min | ~45 min | ~1.5 hours |
| 500 GB | ~1 hour | ~3 hours | ~4 hours |

---

## Disaster Recovery Objectives

### RTO and RPO Definitions

| Metric | Target | Definition |
|--------|--------|------------|
| **RTO (Recovery Time Objective)** | **4 hours** | Maximum acceptable time to restore full service after a disaster declaration |
| **RPO (Recovery Point Objective)** | **1 hour** | Maximum acceptable data loss measured in time (achieved via hourly incrementals + WAL archiving) |

### RTO Breakdown

| Phase | Duration | Cumulative |
|-------|----------|-----------|
| Disaster detection and declaration | 10 min | 10 min |
| DNS failover to DR site | 5 min | 15 min |
| Infrastructure provisioning (IaC) | 20 min | 35 min |
| Database restore from latest backup | 45 min | 1 hr 20 min |
| Configuration restore and service start | 15 min | 1 hr 35 min |
| Agent reconnection | 10 min | 1 hr 45 min |
| Verification and smoke testing | 30 min | 2 hr 15 min |
| **Buffer** | **1 hr 45 min** | **4 hr (target)** |

### RPO Assurance

- Continuous WAL archiving to S3 with 5-minute archive timeout
- Hourly incremental database dumps
- RPO validation during quarterly DR tests
- Alert if WAL archiving falls behind > 5 minutes

---

## Backup Encryption

### Encryption Architecture

```
┌─────────────────────┐
│   Plaintext Backup   │
│   (SQL dump, files)  │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│   AES-256-CBC        │◄── Backup Key (256-bit)
│   + PBKDF2 (100k)    │    stored in Vault/KMS
│   + HMAC-SHA256      │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│   Encrypted Backup   │
│   (.tar.gz.enc)      │
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│   S3 / Offsite       │◄── Additional SSE-AES256
│   (server-side enc)  │    at rest in S3
└─────────────────────┘
```

### Encryption Algorithm Details

| Parameter | Value |
|-----------|-------|
| Algorithm | AES-256-CBC |
| Key Size | 256 bits (32 bytes) |
| Key Derivation | PBKDF2 with 100,000 iterations |
| Salt | Random, per-file, stored in header |
| Integrity | SHA-256 checksum of encrypted file |
| Transport | TLS 1.3 during transfer to offsite |
| At-rest (S3) | SSE-AES256 (additional layer) |

### Key Management

```bash
# Key generation
openssl rand -base64 32 > /etc/narad/backup-key.b64
chmod 400 /etc/narad/backup-key.b64

# Store in HashiCorp Vault
vault kv put secret/narad/backup-key value=@/etc/narad/backup-key.b64

# Inject at runtime via environment
export NARAD_BACKUP_KEY=$(vault kv get -field=value secret/narad/backup-key)
```

### Key Rotation Policy

| Event | Frequency | Procedure |
|-------|-----------|-----------|
| Scheduled rotation | Every 180 days | Generate new key, re-encrypt existing backups, update Vault |
| Security incident | On detection | Immediate rotation, full re-encryption |
| Personnel change | Within 24 hours | Rotate if key holder departs |

### Encryption Verification

```bash
verify_backup_encryption() {
    local BACKUP_FILE="$1"
    local KEY="$2"

    echo "Verifying backup encryption for: $BACKUP_FILE"

    # Check file is not plaintext tar
    if tar tf "$BACKUP_FILE" >/dev/null 2>&1; then
        echo "FAIL: File is not encrypted (valid tar archive)"
        return 1
    fi

    # Check file is not plaintext SQL
    if head -n 1 "$BACKUP_FILE" | grep -q "PostgreSQL database dump"
    then
        echo "FAIL: File is not encrypted (readable SQL)"
        return 1
    fi

    # Check file has AES header
    if head -c 8 "$BACKUP_FILE" | grep -q "Salted__"
    then
        echo "PASS: File has OpenSSL salted encryption header"
    else
        echo "WARN: File may not be encrypted with OpenSSL"
    fi

    # Verify decryption works
    if openssl enc -aes-256-cbc -d -salt -pbkdf2 -iter 100000 \
        -pass "pass:${KEY}" -in "$BACKUP_FILE" -out /dev/null 2>/dev/null
    then
        echo "PASS: Decryption succeeds with provided key"
    else
        echo "FAIL: Decryption failed - wrong key or corrupted file"
        return 1
    fi

    echo "Encryption verification complete."
    return 0
}
```

### Transfer Encryption

All backup transfers to offsite storage use:

- TLS 1.3 for HTTPS/S3 API calls
- SSH with ed25519 keys for rsync/scp transfers
- WireGuard for site-to-site VPN backup replication
- Client-side encryption before any network transfer occurs

No unencrypted backup data ever traverses a network boundary.
