# Narad Disaster Recovery Plan

## Table of Contents

1. [DR Architecture](#dr-architecture)
2. [Failover Triggers](#failover-triggers)
3. [Failover Procedure](#failover-procedure)
4. [Failback Procedure](#failback-procedure)
5. [DNS Failover Strategy](#dns-failover-strategy)
6. [Data Synchronization Between Sites](#data-synchronization-between-sites)
7. [DR Testing Schedule](#dr-testing-schedule)
8. [Recovery Objectives](#recovery-objectives)
9. [Communication Plan](#communication-plan)
10. [Roles and Responsibilities](#roles-and-responsibilities)

---

## DR Architecture

### Active-Passive Multi-Site Design

```
┌─────────────────────────── PRIMARY SITE ───────────────────────────┐
│  Region: us-east-1                                                    │
│                                                                       │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌──────────────┐           │
│  │NCC Pod 1│  │NCC Pod 2│  │NCC Pod 3│  │   Ingress    │           │
│  │(Active) │  │(Active) │  │(Active) │  │  (Active)    │           │
│  └────┬────┘  └────┬────┘  └────┬────┘  └──────┬───────┘           │
│       │            │            │               │                    │
│  ┌────▼────────────▼────────────▼───────────────▼──────────┐       │
│  │                    PostgreSQL (Primary)                    │       │
│  │                  (Read/Write - Active)                    │       │
│  └────────────────────────┬────────────────────────────────┘       │
│                           │ Streaming Replication                   │
│  ┌──────────┐  ┌──────────┴──┐  ┌────────────────────────┐        │
│  │  Redis   │  │   MinIO     │  │   Prometheus + Loki    │        │
│  │ (Active) │  │  (Active)   │  │      (Active)         │        │
│  └──────────┘  └─────────────┘  └────────────────────────┘        │
│                           │                                         │
│             ┌─────────────▼──────────────┐                         │
│             │     Agent Nodes (100+)      │                         │
│             │  Connected to PRIMARY NCC   │                         │
│             └────────────────────────────┘                         │
└─────────────────────────────────────────────────────────────────────┘
                          │                    │
                          │ Async Replication  │
                          │ (WAL, S3 sync)     │
                          ▼                    ▼
┌─────────────────────────── DR SITE ───────────────────────────────┐
│  Region: eu-west-1                                                    │
│                                                                       │
│  ┌─────────┐  ┌──────────────┐  ┌──────────────────────────┐       │
│  │NCC Pod 1│  │   Ingress    │  │   Monitoring (Light)     │       │
│  │(Standby)│  │  (Passive)   │  │   Prometheus + Loki      │       │
│  └────┬────┘  └──────┬───────┘  └──────────────────────────┘       │
│       │               │                                              │
│  ┌────▼───────────────▼──────────────────────────────────────┐     │
│  │              PostgreSQL (Standby - Read Replica)            │     │
│  │              (Streaming from Primary)                      │     │
│  └──────────────────────┬────────────────────────────────────┘     │
│                         │                                            │
│  ┌──────────┐  ┌────────┴──┐  ┌────────────────┐                  │
│  │  Redis   │  │   MinIO   │  │  Object Store  │                  │
│  │ (Standby)│  │ (Replica) │  │ (Replicated)   │                  │
│  └──────────┘  └───────────┘  └────────────────┘                  │
│                                                                     │
│  Agents connect to DR site ONLY during failover.                    │
└─────────────────────────────────────────────────────────────────────┘
```

### Component DR Configuration

| Component | Primary (us-east-1) | DR (eu-west-1) | Sync Method | Sync Lag |
|-----------|-------------------|----------------|-------------|----------|
| NCC | 3 replicas (active) | 1 replica (standby, scaled to 3 on failover) | Helm deploy, config sync | < 5 min |
| PostgreSQL | Primary (read-write) | Standby (read-only replica) | Streaming replication with WAL shipping | < 1 second |
| Redis | Primary | Replica | Redis replication | < 10ms |
| MinIO | Primary | Replica | Bucket replication | < 5 minutes |
| Agent State | In-memory (primary only) | Re-established on failover | Agent reconnection | N/A |
| Certificates | Active | Synced | ConfigMap mirror | < 5 min |
| Secrets | Active | Synced | External Secrets Operator / Vault | Instant |
| Prometheus TSDB | Active | Standby | Remote write | < 15 seconds |
| Loki Logs | Active | Replica | Ruler ring replication | < 10 seconds |

### Infrastructure as Code

```
infrastructure/
├── terraform/
│   ├── primary/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   ├── outputs.tf
│   │   └── terraform.tfvars   # us-east-1, production=true
│   └── dr/
│       ├── main.tf
│       ├── variables.tf
│       ├── outputs.tf
│       └── terraform.tfvars   # eu-west-1, production=false
├── kubernetes/
│   ├── primary/
│   │   └── values-prod.yaml
│   └── dr/
│       └── values-dr.yaml
└── modules/
    ├── networking/
    ├── kubernetes/
    ├── database/
    └── storage/
```

### DR Site Readiness Checks

| Check | Frequency | Tool | Threshold |
|-------|-----------|------|-----------|
| PostgreSQL replication lag | Every 30 seconds | `pg_last_wal_receive_lsn()` | < 5 seconds behind primary |
| MinIO replication status | Every 5 minutes | `mc replicate status` | No failed objects in last hour |
| Redis replication offset | Every 30 seconds | `INFO replication` | < 10MB behind master |
| NCC DR pod healthy | Continuous | Kubernetes readiness probe | Ready state |
| Certificate validity | Daily | `cert-manager` checks | > 30 days before expiry |
| DNS propagation | Every 5 minutes | Dig against multiple resolvers | Correct records at all locations |

---

## Failover Triggers

### Trigger Classification

| Trigger Type | Description | Automation Level |
|-------------|-------------|-----------------|
| **Automatic** | NCC health check failure for 30 seconds across 3 consecutive probes | Automatic (with on-call notification) |
| **Manual - Urgent** | Security breach, data corruption confirmed by SRE | Manual (triggered by SRE Lead) |
| **Manual - Planned** | Scheduled maintenance, DR test | Manual (triggered by DevOps Lead) |
| **External** | Cloud provider region outage, DNS provider failure | Manual (triggered by Incident Commander) |

### Automatic Failover Criteria

The automatic failover is governed by these conditions, all of which must be met:

```yaml
failover_criteria:
  health_check_failure:
    endpoint: "/api/v1/health/deep"
    consecutive_failures: 3
    check_interval: 10s
    total_duration: 30s
    failure_threshold: 100%

  database_unavailable:
    timeout: 30s
    include_read_replica: false

  agent_disconnect_rate:
    threshold: 80%
    duration: 60s

  circuit_breakers:
    - prevent_flapping: 300s
    - require_acknowledgment: true
    - dr_site_ready_check: true
    - data_sync_lag_max: 60s
```

### Failover Sentinel Service

A dedicated monitoring service runs on an independent infrastructure (separate cloud provider) to detect NCC unavailability:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: narad-failover-sentinel
  namespace: narad-monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: narad-failover-sentinel
  template:
    spec:
      containers:
        - name: sentinel
          image: narad/failover-sentinel:1.0.0
          env:
            - name: PRIMARY_ENDPOINT
              value: "https://ncc.narad.example.com/api/v1/health/deep"
            - name: DR_ENDPOINT
              value: "https://ncc-dr.narad-dr.example.com/api/v1/health/deep"
            - name: CHECK_INTERVAL
              value: "10"
            - name: MAX_FAILURES
              value: "3"
            - name: COOLDOWN_SECONDS
              value: "300"
            - name: PAGERDUTY_ROUTING_KEY
              valueFrom:
                secretKeyRef:
                  name: narad-pagerduty
                  key: routing_key
```

### Sentinel Logic Flow

```
                  ┌─────────────┐
                  │  Check NCC   │
                  │  Health      │
                  └──────┬──────┘
                         │
                    ┌────▼────┐
                    │ Healthy? │
                    └─┬─────┬──┘
                  YES │     │ NO
                      │     │
               ┌──────▼──┐  └──────────────┐
               │ Reset    │                 │
               │ counter  │          ┌──────▼──────┐
               │ Wait 10s │          │ Increment    │
               └────┬─────┘          │ failure cnt  │
                    │                └──────┬───────┘
                    │                       │
                    │                 ┌──────▼──────┐
                    │                 │ Count >= 3?  │
                    │                 └─┬─────────┬──┘
                    │               NO │         │ YES
                    │                  │         │
                    │           ┌──────▼──┐  ┌───▼────────────┐
                    │           │ Wait 10s │  │ Notify On-Call │
                    │           └────┬─────┘  │ (PagerDuty)    │
                    │                │        └───┬────────────┘
                    │                │            │
                    └────────────────┼────────────┘
                                     │
                              ┌──────▼──────┐
                              │ Ack in 5min? │
                              └─┬─────────┬──┘
                            NO  │         │ YES
                                │         │
                         ┌──────▼──┐  ┌───▼──────────┐
                         │ Escalate │  │ Auto-Failover│
                         │ to Lead  │  └──────────────┘
                         └──────────┘
```

### Manual Failover Decision Matrix

| Scenario | Decision Maker | Required Approvals | Max Decision Time |
|----------|---------------|-------------------|-------------------|
| Database corruption detected | SRE Lead | CTO or VP Engineering | 15 minutes |
| Security breach | CISO | CTO, CEO | 15 minutes |
| Cloud provider outage | Incident Commander | SRE Lead | 5 minutes after provider status page confirms outage |
| Planned DR test | DevOps Lead | Pre-scheduled with stakeholders | Pre-planned |
| Application bug (degraded but not down) | SRE Lead | Engineering Manager | 30 minutes |

---

## Failover Procedure

### Phase 0: Detection and Declaration (0-10 minutes)

| Step | Action | Owner | Duration |
|------|--------|-------|----------|
| 1 | Sentinel detects NCC health failure (3 consecutive probes, 30s) | Sentinel (automated) | 30s |
| 2 | PagerDuty incident created: "Narad NCC Unavailable - sev1" | PagerDuty (automated) | < 1 min |
| 3 | On-call SRE acknowledges incident | On-call SRE | < 5 min |
| 4 | On-call SRE verifies failure is not a false positive | On-call SRE | 5 min |
| 5 | On-call SRE checks: primary site status, cloud provider status, recent deploys | On-call SRE | 5 min |
| 6 | SRE declares DR failover needed (or confirms automatic trigger) | On-call SRE | < 2 min |
| 7 | Incident Commander notified; War Room opened (Slack #narad-incidents) | On-call SRE | < 1 min |

### Phase 1: Promote DR Site (10-25 minutes)

| Step | Action | Command / Tool | Owner |
|------|--------|---------------|-------|
| 1 | Verify DR PostgreSQL is in-sync | `psql -h dr-db -c "SELECT pg_last_wal_receive_lsn() - pg_last_wal_replay_lsn() AS lag_bytes"` | DBA |
| 2 | Stop WAL replay on DR PostgreSQL (promote to primary) | `pg_ctl promote -D /var/lib/postgresql/data` | DBA |
| 3 | Scale DR NCC deployment to 3 replicas | `kubectl scale deployment/narad-ncc -n narad --replicas=3` | DevOps |
| 4 | Update NCC configuration for DR site (database endpoint, region overrides) | `helm upgrade narad narad/narad-helm --values values-dr.yaml --set global.mode=active` | DevOps |
| 5 | Verify DR NCC health endpoint | `curl -sk https://ncc-dr.narad-dr.example.com/api/v1/health/deep` | DevOps |
| 6 | Promote Redis replica to primary | `redis-cli -h dr-redis REPLICAOF NO ONE` | DevOps |
| 7 | Update MinIO for active mode | `mc admin config set dr-minio api/region=eu-west-1` | DevOps |

### Phase 2: DNS Failover (25-30 minutes)

| Step | Action | Owner | Duration |
|------|--------|-------|----------|
| 1 | Update Route53 weighted record: set DR site weight to 100, primary to 0 | DevOps | 2 min |
| 2 | Verify DNS propagation: `dig narad.example.com` from multiple resolvers | DevOps | 5 min |
| 3 | Update `agents.narad.example.com` to point to DR NCC gRPC endpoint | DevOps | 2 min |
| 4 | Verify DNS: `dig agents.narad.example.com SRV` | DevOps | 1 min |

### Phase 3: Agent Reconnection (30-40 minutes)

| Step | Action | Owner | Duration |
|------|--------|-------|----------|
| 1 | NCC pushes new endpoint configuration to all agents (via config sync) | NCC (automated) | 2 min |
| 2 | Agents detect NCC disconnection and reconnect to DR endpoint | Agents (automated) | 5 min |
| 3 | Monitor agent reconnection rate via Grafana dashboard | SRE | 5 min |
| 4 | Verify ≥ 90% agents reconnected | SRE | 3 min |
| 5 | Manually reconnect any failed agents | SRE | 5 min per agent |

### Phase 4: Post-Failover Verification (40-60 minutes)

| # | Check | Expected | Owner |
|---|-------|----------|-------|
| 1 | Health endpoint deep check passes | All checks green | DevOps |
| 2 | Login to NCC UI works | Successful authentication | QA |
| 3 | Create and run a test task | Task completes successfully | QA |
| 4 | Agent list shows all expected agents | Count matches pre-failover | SRE |
| 5 | Task history is accessible | Pre-failover tasks visible | QA |
| 6 | Notifications working (email, webhook) | Test notification delivered | SRE |
| 7 | Metrics visible in Grafana DR instance | Dashboards populated | SRE |
| 8 | Logs visible in Loki DR instance | Recent logs searchable | SRE |

### Phase 5: Declare Operational (60 minutes)

| Step | Action | Owner |
|------|--------|-------|
| 1 | All verification checks passed | Incident Commander |
| 2 | Announce service restored via Slack #general and email | Incident Commander |
| 3 | Update status page: narad.statuspage.io | DevOps |
| 4 | Mark incident as resolved in PagerDuty | On-call SRE |
| 5 | Schedule post-mortem (within 48 hours) | SRE Lead |

### Rollback Decision

If DR site fails to come up within 30 minutes, initiate rollback:

1. Re-promote primary PostgreSQL (if still available)
2. Scale primary NCC back to 3 replicas
3. Revert DNS changes
4. Allow agents to reconnect to primary
5. Investigate DR site failure root cause

---

## Failback Procedure

### Prerequisites

- Primary site infrastructure restored and verified
- Primary site PostgreSQL re-synced from DR PostgreSQL
- Change window approved (low-traffic period)
- All stakeholders notified 48 hours in advance

### Step-by-Step Failback

#### Step 1: Pre-Failback Preparation (24 hours before)

| Action | Details |
|--------|---------|
| Verify primary site health | All infrastructure passing health checks |
| Re-establish replication (DR → Primary) | Set up reverse streaming replication from DR PostgreSQL back to primary |
| Wait for sync catch-up | Replication lag < 1 second |
| Notify stakeholders | Email + Slack announcement of failback window |
| Pre-stage agent config | Prepare agent configuration to point back to primary |

#### Step 2: Database Failback

```bash
# On DR PostgreSQL (current primary)
# Ensure replication slot is created on target primary
psql -h dr-db -U postgres <<SQL
SELECT pg_create_physical_replication_slot('failback_slot');
SQL

# Wait for replication to catch up
psql -h primary-db -U postgres -c \
  "SELECT pg_last_wal_receive_lsn() - pg_last_wal_replay_lsn() AS lag_bytes"

# Stop writes on DR (drain connections)
psql -h dr-db -U postgres -c "CHECKPOINT"

# Promote primary PostgreSQL
ssh primary-db "pg_ctl promote -D /var/lib/postgresql/data"

# Verify primary is read-write
psql -h primary-db -U postgres -c "SELECT pg_is_in_recovery()"
```

#### Step 3: Application Failback

```bash
# Scale up primary NCC
kubectl scale deployment/narad-ncc -n narad-primary --replicas=3

# Verify primary NCC health
curl -sk https://ncc.narad.example.com/api/v1/health/deep

# Scale down DR NCC
kubectl scale deployment/narad-ncc -n narad-dr --replicas=1
```

#### Step 4: DNS Failback

```bash
# Update Route53: primary weight 100, DR weight 0
aws route53 change-resource-record-sets \
  --hosted-zone-id Z1234567890ABC \
  --change-batch file://dns-failback.json

# Verify DNS propagation (wait 5 minutes)
dig narad.example.com @8.8.8.8
dig narad.example.com @1.1.1.1
```

#### Step 5: Agent Reconnection

```bash
# NCC pushes primary endpoint config to agents
# Agents reconnect automatically within 2-5 minutes

# Monitor reconnect rate
curl -sk -H "Authorization: Bearer ${TOKEN}" \
  https://ncc.narad.example.com/api/v1/agents/stats | jq .connected_count
```

#### Step 6: Post-Failback Verification

| Check | Method | Expected |
|-------|--------|----------|
| Database replication (primary→DR) | Re-established streaming | Lag < 1s |
| All agents reconnected to primary | NCC dashboard | ~100% |
| Task execution works | Create test task | Completes successfully |
| DR site in standby mode | 1 NCC replica, read-only DB | Proper standby state |
| Monitoring dashboards populated | Grafana | Full data history |

#### Step 7: Re-establish Normal DR Configuration

```bash
# Re-establish primary to DR replication
# On DR PostgreSQL:
pg_basebackup -h primary-db -D /var/lib/postgresql/data -P -R -S replication_slot

# Start DR PostgreSQL as replica
systemctl start postgresql

# Verify replication
psql -h primary-db -c "SELECT client_addr, state, sync_state FROM pg_stat_replication"

# Scale DR NCC to standby (1 replica)
kubectl scale deployment/narad-ncc -n narad-dr --replicas=1
```

### Failback Timeline

| Phase | Duration |
|-------|----------|
| Pre-failback verification | 2 hours |
| Database failback | 15 minutes |
| Application failback | 10 minutes |
| DNS failback + propagation | 10 minutes |
| Agent reconnection | 10 minutes |
| Post-failback verification | 30 minutes |
| **Total** | **~3 hours 15 minutes** |

---

## DNS Failover Strategy

### DNS Architecture

```
narad.example.com
  └── Weighted Routing Policy
       ├── Primary: ncc-primary.narad.example.com (Weight: 100 normally, 0 during DR)
       └── DR:     ncc-dr.narad-dr.example.com      (Weight: 0 normally, 100 during DR)

agents.narad.example.com
  └── Weighted Routing Policy
       ├── Primary: ncc-primary.narad.example.com:9090 (Weight: 100 / 0)
       └── DR:     ncc-dr.narad-dr.example.com:9090    (Weight: 0 / 100)

api.narad.example.com (internal API)
  └── Geolocation / Latency-based Routing
       ├── Primary: ncc-primary.internal.narad.example.com
       └── DR:     ncc-dr.internal.narad-dr.example.com
```

### TTL Configuration

| Record Type | Normal TTL | During DR Event | Rationale |
|-------------|-----------|-----------------|-----------|
| Weighted A records | 300 seconds | Reduced to 60 seconds | Faster propagation during failover |
| Health check records | 30 seconds | 30 seconds | Fast detection |
| SRV records (gRPC) | 60 seconds | 30 seconds | Agents need quick reconnect |
| CNAME records | 3600 seconds | 300 seconds | - |

### Health Check Configuration

```json
{
  "HealthChecks": [
    {
      "Name": "narad-primary-https",
      "Type": "HTTPS",
      "ResourcePath": "/api/v1/health/deep",
      "FullyQualifiedDomainName": "ncc.narad.example.com",
      "Port": 443,
      "RequestInterval": 30,
      "FailureThreshold": 3,
      "MeasureLatency": true,
      "Regions": ["us-east-1", "us-west-2", "eu-west-1", "ap-southeast-1"]
    },
    {
      "Name": "narad-dr-https",
      "Type": "HTTPS",
      "ResourcePath": "/api/v1/health/deep",
      "FullyQualifiedDomainName": "ncc-dr.narad-dr.example.com",
      "Port": 443,
      "RequestInterval": 30,
      "FailureThreshold": 3,
      "MeasureLatency": true,
      "Regions": ["us-east-1", "us-west-2", "eu-west-1", "ap-southeast-1"]
    }
  ]
}
```

### DNS Failover Commands (Route 53)

```bash
# Failover to DR
aws route53 change-resource-record-sets \
  --hosted-zone-id Z1234567890ABC \
  --change-batch '{
    "Changes": [
      {
        "Action": "UPSERT",
        "ResourceRecordSet": {
          "Name": "narad.example.com",
          "Type": "A",
          "SetIdentifier": "primary",
          "Weight": 0,
          "AliasTarget": {
            "HostedZoneId": "Z2FDTNDATAQYW2",
            "DNSName": "ncc-primary.narad.example.com",
            "EvaluateTargetHealth": true
          }
        }
      },
      {
        "Action": "UPSERT",
        "ResourceRecordSet": {
          "Name": "narad.example.com",
          "Type": "A",
          "SetIdentifier": "dr",
          "Weight": 100,
          "AliasTarget": {
            "HostedZoneId": "Z2FDTNDATAQYW2",
            "DNSName": "ncc-dr.narad-dr.example.com",
            "EvaluateTargetHealth": true
          }
        }
      }
    ]
  }'
```

### DNS Propagation Verification

```bash
#!/bin/bash
RESOLVERS=("8.8.8.8" "1.1.1.1" "9.9.9.9" "208.67.222.222")
DOMAIN="narad.example.com"
EXPECTED_IP="10.20.30.40"  # DR site IP

for resolver in "${RESOLVERS[@]}"; do
    resolved_ip=$(dig +short @"$resolver" "$DOMAIN" A | head -1)
    if [ "$resolved_ip" = "$EXPECTED_IP" ]; then
        echo "PASS: Resolver $resolver returns DR IP: $resolved_ip"
    else
        echo "FAIL: Resolver $resolver returns $resolved_ip (expected $EXPECTED_IP)"
    fi
done
```

---

## Data Synchronization Between Sites

### PostgreSQL Streaming Replication

```ini
# Primary postgresql.conf
wal_level = replica
max_wal_senders = 10
wal_keep_size = 4096       # 4GB
max_replication_slots = 5
hot_standby = on
archive_mode = on
archive_command = 'pgbackrest --stanza=narad archive-push %p'
synchronous_commit = remote_apply
synchronous_standby_names = 'ANY 1 (dr_standby)'
```

```ini
# DR Standby postgresql.conf
primary_conninfo = 'host=primary-db.narad.internal port=5432 user=replicator password=... application_name=dr_standby sslmode=require'
primary_slot_name = 'dr_replication_slot'
hot_standby = on
hot_standby_feedback = on
```

### Synchronization Monitoring

```sql
-- On primary: check replication status
SELECT
    application_name,
    client_addr,
    state,
    sync_state,
    pg_wal_lsn_diff(pg_current_wal_lsn(), sent_lsn) AS send_lag_bytes,
    pg_wal_lsn_diff(pg_current_wal_lsn(), write_lsn) AS write_lag_bytes,
    pg_wal_lsn_diff(pg_current_wal_lsn(), flush_lsn) AS flush_lag_bytes,
    pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn) AS replay_lag_bytes
FROM pg_stat_replication;

-- On DR standby: check lag
SELECT
    pg_is_in_recovery(),
    pg_last_wal_receive_lsn(),
    pg_last_wal_replay_lsn(),
    extract(epoch FROM now() - pg_last_xact_replay_timestamp()) AS replay_lag_seconds;
```

### Cross-Region Network

| Link | Bandwidth | Latency | Encryption |
|------|-----------|---------|------------|
| Primary ↔ DR (VPN) | 1 Gbps | ~80ms (us-east-1 ↔ eu-west-1) | WireGuard |
| Primary ↔ DR (Direct Connect) | 10 Gbps | ~60ms | AWS MACsec |
| Agent ↔ DR NCC | Variable | Depends on agent location | TLS 1.3 (mTLS) |

### MinIO Bucket Replication

```bash
# Set up bucket replication from primary to DR
mc replicate add primary-minio/narad-artifacts \
  --remote-bucket narad-artifacts \
  --remote-target dr-minio \
  --priority 1 \
  --sync

# Check replication status
mc replicate status primary-minio/narad-artifacts

# Monitor failed replication
mc replicate resync primary-minio/narad-artifacts --remote-bucket narad-artifacts
```

---

## DR Testing Schedule

### Testing Schedule

| Quarter | Type | Scope | Duration | Participants |
|---------|------|-------|----------|-------------|
| Q1 | Tabletop Exercise | Walkthrough of failover and failback procedures | 4 hours | SRE, DevOps, Engineering Leads |
| Q2 | Partial DR Test | Database failover only, no DNS cutover | 2 hours | DBA, SRE |
| Q3 | Full DR Test | Complete failover to DR site, 24h run, failback | 24 hours | All teams |
| Q4 | Chaos Engineering | Random component failures, validate auto-recovery | 8 hours | SRE, DevOps |

### Q3 Full DR Test Checklist

#### Pre-Test (Week Before)

- [ ] Notify all stakeholders and customers
- [ ] Schedule test window (Saturday 02:00-18:00 UTC)
- [ ] Verify DR site infrastructure is in sync
- [ ] Verify backup integrity at both sites
- [ ] Prepare rollback scripts
- [ ] Set up dedicated Slack channel (#dr-test-q3)
- [ ] Brief all participants on roles and timeline

#### Test Day Schedule

| Time (UTC) | Activity | Duration |
|------------|----------|----------|
| 02:00 | Begin test; send start notification | 5 min |
| 02:05 | Initiate failover to DR site | 45 min |
| 02:50 | Verify all services operational on DR | 30 min |
| 03:20 | Run automated test suites (API, UI, tasks) | 1 hour |
| 04:20 | Performance baseline testing on DR | 1 hour |
| 05:20 | Run production-like workload for 12 hours | 12 hours |
| 17:20 | Initiate failback to primary | 1 hour |
| 18:20 | Verify all services operational on primary | 30 min |
| 18:50 | Send test completion notification | 10 min |
| 19:00 | Incident retrospective and debrief | 1 hour |

#### Success Criteria

| Criteria | Threshold |
|----------|-----------|
| Failover time (detection to operational) | < 1 hour |
| Data loss (RPO validation) | < 5 minutes of transactions |
| Agent reconnection rate | > 95% within 10 minutes |
| API availability during failover window | < 1% error rate (excluding cutover period) |
| Failback time | < 2 hours |
| No data corruption detected | 100% integrity |

### Test Report Template

```markdown
# DR Test Report - Q3 2026

## Summary
- **Date:** 2026-09-12
- **Type:** Full DR failover and failback
- **Result:** PASS / FAIL (with issues)

## Metrics
| Metric | Target | Actual | Status |
|--------|--------|--------|--------|
| RTO | 1 hour | 52 minutes | PASS |
| RPO | 5 minutes | 2 minutes | PASS |
| Agent reconnect | >95% | 98% | PASS |
| Failback time | < 2 hours | 1 hour 45 minutes | PASS |
| Post-failover errors | < 1% | 0.3% | PASS |

## Issues Found
1. [Issue description, severity, resolution]
2. ...

## Action Items
| ID | Action | Owner | Due Date |
|----|--------|-------|----------|
| DR-001 | Fix DNS propagation delay | DevOps | 2026-09-19 |
| DR-002 | Increase DR PostgreSQL instance size | DBA | 2026-09-26 |
```

---

## Recovery Objectives

### RTO and RPO

| Metric | Target | Measurement Method | Validation |
|--------|--------|-------------------|------------|
| **RTO (Recovery Time Objective)** | **1 hour** | Time from incident declaration to NCC fully operational on DR site | Quarterly DR tests |
| **RPO (Recovery Point Objective)** | **5 minutes** | Maximum data loss measured by last committed transaction before failure vs. last replicated transaction | WAL lag monitoring + DR tests |

### RTO Phase Breakdown

| Phase | Activity | Target Duration | Cumulative |
|-------|----------|----------------|------------|
| Detection | Sentinel detects failure, PagerDuty alert fires | 0-1 min | 1 min |
| Triage | On-call SRE confirms and declares DR | 5 min | 6 min |
| DB Promotion | Stop replication, promote DR PostgreSQL to primary | 5 min | 11 min |
| App Promotion | Scale NCC, update configs | 5 min | 16 min |
| DNS Cutover | Update weighted records | 2 min | 18 min |
| DNS Propagation | Wait for DNS to propagate globally | 15 min | 33 min |
| Agent Reconnect | Agents detect and reconnect to DR NCC | 10 min | 43 min |
| Verification | Health checks, smoke tests | 10 min | 53 min |
| **Buffer** | Contingency | 7 min | **1 hour** |

### RPO Assurance Mechanisms

| Mechanism | Frequency | Max Data Loss |
|-----------|-----------|---------------|
| PostgreSQL streaming replication (synchronous) | Continuous | 0 bytes (if sync mode) |
| PostgreSQL WAL archiving to S3 | Every 5 seconds | 5 seconds |
| Redis AOF persistence | Every second | 1 second |
| MinIO replication | Every 1 minute | 1 minute |
| Configuration sync | On change | 0 |

### RPO/RTO Monitoring Dashboard

```
┌──────────────────────────────────────────────────────┐
│  Narad DR Status Dashboard                            │
├──────────────────────────────────────────────────────┤
│                                                        │
│  Current RPO: 1.2s  [#########.........] Target: 5m   │
│  Current RTO Est: 45m [##########........] Target: 1h │
│                                                        │
│  PostgreSQL Replication Lag: 0.8s (OK)                 │
│  MinIO Replication Lag: 12s (OK)                       │
│  Redis Replication Offset: 1.4MB (OK)                  │
│                                                        │
│  DR Site Readiness: READY                              │
│  Last DR Test: 2026-06-15 (Passed)                    │
│  Next DR Test: 2026-09-12                              │
│                                                        │
└──────────────────────────────────────────────────────┘
```

---

## Communication Plan

### During a Disaster

#### Internal Communication

| Channel | Audience | Purpose | Frequency |
|---------|----------|---------|-----------|
| **Slack #narad-incidents** | All engineering | Real-time incident updates | Continuous during incident |
| **PagerDuty** | On-call SRE | Alert and escalation | On detection |
| **Email (narad-eng@)** | Engineering team | Formal incident notification | At start and resolution |
| **Slack #narad-general** | All company | Status updates | Every 30 minutes during extended outage |
| **Zoom War Room** | Incident response team | Coordination bridge | Open for duration of incident |

#### External Communication

| Channel | Audience | Purpose | Timing |
|---------|----------|---------|--------|
| **Status Page (narad.statuspage.io)** | Customers, users | Public service status | Within 5 minutes of confirmed incident |
| **Email (customers)** | Enterprise customers with SLA | Direct notification | Within 30 minutes |
| **Twitter/X (@naradstatus)** | General user base | Public updates | Within 15 minutes and on status changes |
| **Support Portal Banner** | Users visiting help.narad.io | Visibility | Immediately |

#### Status Page Template

```
Investigating: Narad Control Center is currently experiencing a
service disruption. Our engineering team has been alerted and is
actively investigating.

Time: 2026-07-17 14:32 UTC
Impact: API requests may fail. Agent connectivity interrupted.
Region: us-east-1
Error Rate: ~75%

Next update: 15:00 UTC or sooner
```

#### Incident Severity Matrix

| Severity | Definition | Response Time | Update Frequency | Escalation |
|----------|-----------|---------------|------------------|------------|
| **Sev1 - Critical** | NCC completely unavailable, all agents disconnected | < 5 min | Every 15 min | CTO within 15 min |
| **Sev2 - Major** | Partial NCC degradation, >50% agents affected | < 15 min | Every 30 min | VP Eng within 30 min |
| **Sev3 - Minor** | Performance degradation, <50% agents affected | < 1 hour | Every 1 hour | Engineering Manager |
| **Sev4 - Low** | Non-critical bug, cosmetic issues | Next business day | On resolution | Not applicable |

### Post-Disaster Communication

| Timing | Action | Owner |
|--------|--------|-------|
| Within 24 hours | Publish incident post-mortem (internal) | SRE Lead |
| Within 48 hours | Customer-facing RCA for Sev1 incidents | Engineering Manager + Support Lead |
| Within 1 week | Implement preventive actions from post-mortem | Action item owners |
| Within 2 weeks | Post-mortem review meeting (verify actions completed) | SRE Lead |

---

## Roles and Responsibilities

### DR Team Roster

| Role | Primary | Secondary | Responsibilities |
|------|---------|-----------|-----------------|
| **Incident Commander** | SRE Lead | DevOps Lead | Overall incident coordination, decision authority for failover |
| **Communications Lead** | Engineering Manager | Product Manager | Internal + external communication, status page updates |
| **Database Administrator** | DBA Lead | Senior SRE | PostgreSQL failover, data integrity verification |
| **Infrastructure Lead** | DevOps Lead | Senior DevOps | DNS cutover, Kubernetes scaling, network coordination |
| **Application Lead** | Backend Tech Lead | Senior Backend Engineer | NCC configuration updates, application verification |
| **Agent Lead** | Agent Tech Lead | Senior Platform Engineer | Agent reconnection, agent-side verification |
| **QA Lead** | QA Manager | Senior QA | Post-failover verification, test suite execution |
| **Security Lead** | CISO | Security Engineer | Security validation during failover, credential rotation |

### Escalation Path

```
Level 1: On-call SRE
  ↓ (No response in 5 min)
Level 2: SRE Lead
  ↓ (No response in 10 min)
Level 3: DevOps Lead + Engineering Manager
  ↓ (No response in 15 min)
Level 4: VP of Engineering
  ↓ (No response in 20 min)
Level 5: CTO
```

### DR Team Contact Matrix

| Role | Phone | PagerDuty | Slack | Email |
|------|-------|-----------|-------|-------|
| SRE Lead (Primary IC) | +1-xxx-xxx-xxxx | @sre-lead | @sre-lead | sre-lead@narad.io |
| SRE Lead (Secondary) | +1-xxx-xxx-xxxx | @sre-lead-2 | @sre-lead-2 | sre-lead-2@narad.io |
| DBA Lead | +1-xxx-xxx-xxxx | @dba-lead | @dba-lead | dba-lead@narad.io |
| DevOps Lead | +1-xxx-xxx-xxxx | @devops-lead | @devops-lead | devops-lead@narad.io |
| CTO | +1-xxx-xxx-xxxx | @cto | @cto | cto@narad.io |

### DR Training Requirements

| Role | Training | Frequency | Certification |
|------|----------|-----------|--------------|
| All DR team members | DR plan review | Quarterly | Sign-off required |
| Incident Commander | Incident command training | Annually | ICS-100 equivalent |
| Database team | PostgreSQL failover drills | Bi-annually | Internal certification |
| DevOps team | Kubernetes disaster recovery | Bi-annually | Internal certification |
| All engineers | Incident response onboarding | On hire | Required before on-call rotation |

### DR Runbook Access

The DR runbook is maintained at:
- **Primary:** `https://wiki.internal.narad.io/dr-runbook`
- **Backup (Git):** `https://github.com/narad/infra-dr-runbook`
- **Offline Copy:** USB drive in company safe (updated quarterly)
- **Printed Copy:** Operations center wall (summary checklist only)
