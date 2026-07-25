# Narad Standard Operating Procedures (SOP)

## Table of Contents

1. [Daily Operations Checklist](#daily-operations-checklist)
2. [Weekly Operations Checklist](#weekly-operations-checklist)
3. [Monthly Operations Checklist](#monthly-operations-checklist)
4. [Server Onboarding SOP](#server-onboarding-sop)
5. [Application Onboarding SOP](#application-onboarding-sop)
6. [Certificate Renewal SOP](#certificate-renewal-sop)
7. [Incident Response SOP (Severity 1–4)](#incident-response-sop-severity-14)
8. [Maintenance Window SOP](#maintenance-window-sop)
9. [Backup Verification SOP](#backup-verification-sop)
10. [User Access Management SOP](#user-access-management-sop)
11. [Knowledge Base Update SOP](#knowledge-base-update-sop)

---

## Daily Operations Checklist

### Purpose

To ensure the Narad Control Center and all connected agents are operating normally each day.

### Procedure

| # | Task | Owner | Method | Expected Result | If Fails |
|---|---|---|---|---|---|
| 1 | **NCC Health Check** | On-call Ops | `narad-ncc healthcheck` | All checks PASS | Escalate per incident SOP |
| 2 | **Agent Online Count** | On-call Ops | `narad-ncc agent list --status online --count` | Matches expected count | Investigate offline agents |
| 3 | **Active Alert Review** | On-call Ops | NCC UI → Alerts → Active | No critical alerts | Acknowledge and investigate |
| 4 | **Disk Space Check** | On-call Ops | `df -h /var/log/narad` | >20% free | Run log rotation; expand disk |
| 5 | **License Status** | On-call Ops | `narad-ncc license status` | Valid, not near expiry | Open renewal ticket |
| 6 | **Database Replication Lag** | On-call Ops | `narad-ncc db replication-lag` | <5 seconds | Investigate DB replication |
| 7 | **Backup Status** | On-call Ops | `narad-ncc backup last-status` | "Success" within 24h | Manually trigger backup |
| 8 | **Certificate Expiry Check** | Automated | Monitoring alert if <30 days | No alert | Follow Certificate Renewal SOP |

### Daily Health Check Script

```bash
#!/bin/bash
# daily-health-check.sh

NCC_HOST="ncc.company.com"
ALERT_EMAIL="ops-team@company.com"
REPORT="/tmp/narad-daily-check-$(date +%Y%m%d).txt"

echo "=== Narad Daily Health Check: $(date) ===" | tee "$REPORT"

# 1. NCC Health
echo -n "NCC Health: " | tee -a "$REPORT"
if narad-ncc healthcheck --quiet; then
    echo "PASS" | tee -a "$REPORT"
else
    echo "FAIL" | tee -a "$REPORT"
fi

# 2. Agent Count
EXPECTED=$(cat /etc/narad/expected_agent_count 2>/dev/null || echo 0)
ACTUAL=$(narad-ncc agent list --status online --count 2>/dev/null || echo 0)
echo "Online Agents: $ACTUAL / $EXPECTED expected" | tee -a "$REPORT"

if [ "$ACTUAL" -lt "$((EXPECTED * 90 / 100))" ]; then
    echo "WARNING: Less than 90% of agents online!" | tee -a "$REPORT"
fi

# 3. Disk Space
DISK_USAGE=$(df -h /var/log/narad | awk 'NR==2 {print $5}' | tr -d '%')
echo "Disk usage /var/log/narad: ${DISK_USAGE}%" | tee -a "$REPORT"

if [ "$DISK_USAGE" -gt 80 ]; then
    echo "WARNING: Disk usage above 80%" | tee -a "$REPORT"
fi

# 4. License
echo "License Status:" | tee -a "$REPORT"
narad-ncc license status | tee -a "$REPORT"

# 5. Backup
echo "Last Backup:" | tee -a "$REPORT"
narad-ncc backup last-status | tee -a "$REPORT"

# Send report
mail -s "Narad Daily Health Check - $(date +%Y-%m-%d)" "$ALERT_EMAIL" < "$REPORT"
```

### Escalation Path

| Condition | Action |
|---|---|
| NCC health check FAIL | Sev 2 incident — page on-call immediately |
| >10% agents offline | Sev 3 incident — investigate within 1 hour |
| Disk >90% | Urgent — clear space or expand within 1 hour |
| License expired | Sev 1 — all agents will be disconnected |
| Backup failed | Create ticket — resolve within 8 hours |

---

## Weekly Operations Checklist

### Procedure

| # | Task | Owner | Day |
|---|---|---|---|
| 1 | **Review audit logs for anomalies** | Security Ops | Monday |
| 2 | **Review user access: inactive accounts** | Admin | Monday |
| 3 | **Check agent version distribution** | Ops | Tuesday |
| 4 | **Review performance trends (CPU, memory, latency)** | Ops | Tuesday |
| 5 | **Verify backup integrity (test restore)** | Ops | Wednesday |
| 6 | **Review and close stale alerts** | Ops | Wednesday |
| 7 | **Update expected agent count** | Ops | Thursday |
| 8 | **Review pending RCA actions** | Ops Lead | Thursday |
| 9 | **Check for Narad software updates** | Ops | Friday |
| 10 | **Weekend handoff: on-call briefing** | On-call | Friday |

### Weekly Report Template

```markdown
# Narad Weekly Operations Report — Week {NN}, {YYYY}

## Summary
- Uptime: {99.9x}%
- Incidents this week: {N}
- Open RCAs: {N}
- Agents online: {N}/{N}

## Incidents
| ID | Date | Severity | Duration | Status |
|---|---|---|---|---|
| INC-xxx | Date | Sev X | X min | Resolved/Open |

## Changes
| Date | Change | Requester | Impact |
|---|---|---|---|
| Date | Description | Name | None/Low/Med |

## Performance
- NCC avg CPU: {xx}%
- NCC avg memory: {x.x}GB
- API p95 latency: {xx}ms
- Tunnel throughput: {x} Gbps

## Action Items
| ID | Action | Owner | Due | Status |
|---|---|---|---|---|
| CA-xxx | Description | Name | Date | Status |
```

---

## Monthly Operations Checklist

### Procedure

| # | Task | Owner | Week |
|---|---|---|---|
| 1 | **Full capacity planning review** | Ops Lead | Week 1 |
| 2 | **Review and update all runbooks** | Ops | Week 1 |
| 3 | **Disaster recovery test (tabletop or live)** | Ops + Eng | Week 2 |
| 4 | **Security audit: user access review** | Security | Week 2 |
| 5 | **License compliance review** | Admin | Week 3 |
| 6 | **Performance baseline update** | Ops | Week 3 |
| 7 | **Database maintenance (VACUUM, reindex)** | DBA | Week 4 |
| 8 | **Agent OS updates coordination** | Ops + Infra | Week 4 |
| 9 | **Monthly metrics report to stakeholders** | Ops Lead | Last day |
| 10 | **SLA/SLO review and compliance report** | Ops Lead | Last day |

### Monthly Database Maintenance

```bash
#!/bin/bash
# monthly-db-maintenance.sh
# Run during low-traffic window

echo "Starting monthly database maintenance..."

# 1. Enable maintenance mode
narad-ncc maintenance enable --message "Monthly DB maintenance in progress"

# 2. Vacuum analyze (reclaims space, updates statistics)
PGPASSWORD="$DB_PASS" vacuumdb -h localhost -U narad -d narad_ncc --analyze --jobs=4

# 3. Reindex (rebuilds indexes for performance)
PGPASSWORD="$DB_PASS" reindexdb -h localhost -U narad -d narad_ncc --jobs=4

# 4. Purge old audit logs
narad-ncc audit purge --older-than 90d

# 5. Disable maintenance mode
narad-ncc maintenance disable

echo "Monthly database maintenance complete."
```

### Capacity Planning Checklist

- [ ] Current agent count vs licensed limit
- [ ] NCC CPU utilization trend (last 3 months)
- [ ] NCC memory utilization trend (last 3 months)
- [ ] Disk space trend — when will expansion be needed?
- [ ] Database size trend
- [ ] Tunnel throughput trend
- [ ] Projected agent growth (consult with engineering teams)
- [ ] Budget request if scaling needed within 3 months

---

## Server Onboarding SOP

### Purpose

To install the Narad Agent on a new server and register it with the NCC.

### Prerequisites

- [ ] Server meets [agent prerequisites](InstallationGuide.md#agent)
- [ ] Server has outbound network access to NCC on port 8443
- [ ] Server time is synchronized (NTP) within 30 seconds of NCC
- [ ] Agent token has been generated from NCC UI
- [ ] Server hostname is unique and follows naming convention
- [ ] Server is documented in the CMDB/Inventory system

### Procedure

#### Step 1 — Generate Agent Token

1. Log in to NCC UI at `https://ncc.company.com`
2. Navigate to **Agents** → **Generate Token**
3. Select the appropriate **Agent Group** (or create a new one)
4. Add **Tags** relevant to this server:
   - Environment: `production`, `staging`, `development`
   - Region: `us-east-1`, `eu-west-1`, etc.
   - Role: `web`, `database`, `cache`, `queue`, etc.
   - Team: `platform`, `payments`, `frontend`, etc.
5. Set **Token Expiry**: 24 hours (default)
6. Click **Generate**
7. Copy the token immediately — it will not be shown again

#### Step 2 — Install Narad Agent

Follow the relevant [Installation Guide](InstallationGuide.md) section:
- [Linux Agent Installation](InstallationGuide.md#agent-installation--linux)
- [Windows Agent Installation](InstallationGuide.md#agent-installation--windows)

#### Step 3 — Verify Registration

```bash
# Agent side
sudo systemctl status narad-agent
sudo journalctl -u narad-agent | grep "registered successfully"

# NCC side — confirm agent appears online
narad-ncc agent get --name <hostname>
# Expected: status: online, last_heartbeat: within 30s
```

#### Step 4 — Configure Agent Settings

```bash
# Set custom agent name (if different from hostname)
narad-ncc agent configure --agent <hostname> --name "<friendly-name>"

# Assign to connection policies
narad-ncc policy assign --agent <hostname> --policy "<policy-name>"

# Enable service discovery (if applicable)
narad-ncc service-discovery enable --agent <hostname>
```

#### Step 5 — Create Standard Connections

Based on server role, create standard connections:

| Server Role | Standard Connections |
|---|---|
| **Web Server** | TCP:80, TCP:443 to the server |
| **Database Server** | TCP:5432 (PostgreSQL) or TCP:3306 (MySQL) to the server |
| **Cache Server** | TCP:6379 (Redis) or TCP:11211 (Memcached) |
| **Monitoring Server** | TCP:9090 (Prometheus), TCP:3000 (Grafana) |

```bash
narad-ncc connection create \
  --name "<server>-postgres" \
  --source-agent <source> \
  --target-agent <hostname> \
  --protocol tcp \
  --port 5432
```

#### Step 6 — Document

Add the new server to:
- [ ] CMDB / Inventory system
- [ ] Expected agent count file on NCC
- [ ] Monitoring dashboard (add agent to relevant views)
- [ ] Network diagram / topology documentation

```bash
# Update expected agent count on NCC
narad-ncc agent list --status online --count > /etc/narad/expected_agent_count
```

---

## Application Onboarding SOP

### Purpose

To make an application accessible through Narad by creating the necessary service definitions and connections.

### Prerequisites

- [ ] Application is running and listening on known ports
- [ ] Server hosting the application has Narad Agent installed and online
- [ ] Application owner has provided: protocol, port(s), expected traffic pattern
- [ ] Access control requirements are documented (who needs access)

### Procedure

#### Step 1 — Register the Service

```bash
narad-ncc service create \
  --name "<application-name>" \
  --description "<brief description>" \
  --protocol tcp \
  --port <port> \
  --agent <hostname> \
  --tags "team:<team>,env:<environment>,app:<app-name>"
```

#### Step 2 — Define Access Policy

```bash
narad-ncc policy create \
  --name "<app-name>-access" \
  --description "Access policy for <application-name>" \
  --rules '[
    {
      "source_agents": ["*-bastion-*"],
      "action": "allow",
      "priority": 100
    },
    {
      "source_agents": ["*"],
      "action": "deny",
      "priority": 0
    }
  ]'
```

#### Step 3 — Create Connection

```bash
narad-ncc connection create \
  --name "<app-name>-connection" \
  --source-agent <bastion-agent> \
  --target-agent <app-host-agent> \
  --service "<application-name>" \
  --protocol tcp \
  --port <port> \
  --compression auto \
  --logging enabled
```

#### Step 4 — Test Connectivity

```bash
# Test from source agent
narad-ncc connection test --id <connection-id>

# Test from user perspective
# From bastion: curl http://localhost:<mapped-port>/health
```

#### Step 5 — Configure Monitoring

```bash
# Enable connection monitoring
narad-ncc connection monitor enable --id <connection-id>

# Set latency alert threshold
narad-ncc alert create \
  --name "<app-name>-latency-alert" \
  --metric connection_latency_p95 \
  --filter "connection:<app-name>-connection" \
  --threshold ">200ms" \
  --duration 5m \
  --severity warning \
  --channel slack-ops
```

#### Step 6 — Document

Add application to:
- [ ] Service catalog
- [ ] Connection inventory
- [ ] Access control matrix
- [ ] Application dependencies diagram

---

## Certificate Renewal SOP

### Purpose

To renew TLS certificates for NCC before they expire, preventing service disruption.

### Triggers

- Certificate expires within **30 days** (warning alert)
- Certificate expires within **14 days** (critical alert)
- Certificate expires within **7 days** (blocking — must complete)

### Prerequisites

- [ ] Access to certificate authority (public CA or internal PKI)
- [ ] DNS control for domain validation (if using HTTP-01 or DNS-01 challenge)
- [ ] Maintenance window scheduled (if NCC restart is required)

### Procedure — Let's Encrypt (certbot)

```bash
# 1. Check current certificate status
sudo certbot certificates

# 2. Dry-run renewal
sudo certbot renew --dry-run

# 3. If dry-run passes, perform actual renewal
sudo certbot renew --deploy-hook "systemctl reload narad-ncc"

# 4. Verify new certificate
openssl x509 -in /etc/letsencrypt/live/ncc.company.com/fullchain.pem \
  -noout -dates -subject -issuer

# 5. Copy to Narad cert directory if needed
sudo cp /etc/letsencrypt/live/ncc.company.com/fullchain.pem /etc/narad/certs/
sudo cp /etc/letsencrypt/live/ncc.company.com/privkey.pem /etc/narad/certs/
sudo chown narad:narad /etc/narad/certs/*
sudo systemctl reload narad-ncc

# 6. Verify NCC serves the new certificate
echo | openssl s_client -connect ncc.company.com:443 -servername ncc.company.com 2>/dev/null | \
  openssl x509 -noout -dates
```

### Procedure — Internal CA / Manual Certificate

```bash
# 1. Generate CSR
openssl req -new -newkey rsa:4096 -nodes \
  -keyout /etc/narad/certs/privkey-new.pem \
  -out /tmp/ncc-renewal.csr \
  -subj "/C=US/ST=State/L=City/O=Company/CN=ncc.company.com" \
  -addext "subjectAltName=DNS:ncc.company.com,DNS:*.ncc.company.com"

# 2. Submit CSR to internal CA and obtain signed certificate
# (Process varies by organization)

# 3. Once certificate is received, verify it
openssl x509 -in /path/to/new-cert.pem -noout -dates -subject -issuer

# 4. Build fullchain
cat /path/to/new-cert.pem /path/to/intermediate-ca.pem > /etc/narad/certs/fullchain-new.pem

# 5. Backup old certificate
sudo cp /etc/narad/certs/fullchain.pem /etc/narad/certs/fullchain.pem.bak-$(date +%Y%m%d)
sudo cp /etc/narad/certs/privkey.pem /etc/narad/certs/privkey.pem.bak-$(date +%Y%m%d)

# 6. Deploy new certificate
sudo mv /etc/narad/certs/fullchain-new.pem /etc/narad/certs/fullchain.pem
sudo mv /etc/narad/certs/privkey-new.pem /etc/narad/certs/privkey.pem
sudo chmod 600 /etc/narad/certs/privkey.pem
sudo chown narad:narad /etc/narad/certs/*

# 7. Reload NCC
sudo systemctl reload narad-ncc

# 8. Verify
echo | openssl s_client -connect ncc.company.com:443 -servername ncc.company.com 2>/dev/null | \
  openssl x509 -noout -dates
```

### Post-Renewal Verification

| Check | Command | Expected |
|---|---|---|
| Certificate served on 443 | `curl -skIv https://ncc.company.com 2>&1 \| grep "expire date"` | New expiry date |
| Certificate served on 8443 | `echo \| openssl s_client -connect ncc.company.com:8443 2>/dev/null \| openssl x509 -noout -enddate` | New expiry date |
| Agent reconnection | `narad-ncc agent list --status online --count` | All agents online |
| NCC health check | `narad-ncc healthcheck` | All PASS |

### Rollback if Renewal Fails

```bash
sudo cp /etc/narad/certs/fullchain.pem.bak-$(date +%Y%m%d) /etc/narad/certs/fullchain.pem
sudo cp /etc/narad/certs/privkey.pem.bak-$(date +%Y%m%d) /etc/narad/certs/privkey.pem
sudo systemctl reload narad-ncc
```

### Automation (Recommended)

```bash
# Cron job for automatic Let's Encrypt renewal
# /etc/cron.d/narad-cert-renewal
0 3 * * * root certbot renew --quiet --deploy-hook "cp /etc/letsencrypt/live/ncc.company.com/fullchain.pem /etc/narad/certs/; cp /etc/letsencrypt/live/ncc.company.com/privkey.pem /etc/narad/certs/; chown narad:narad /etc/narad/certs/*; systemctl reload narad-ncc"
```

---

## Incident Response SOP (Severity 1–4)

### Severity Definitions

| Severity | Definition | Examples | Response SLA |
|---|---|---|---|
| **Sev 1** | Complete service outage; >50% agents offline; data loss | NCC down, all tunnels broken | Acknowledge: 5 min, Resolve: 1 hour |
| **Sev 2** | Partial outage; 10-50% agents offline; major feature broken | One region down, authentication broken | Acknowledge: 15 min, Resolve: 4 hours |
| **Sev 3** | Minor disruption; <10% agents affected; workaround exists | Single agent offline, slow UI | Acknowledge: 1 hour, Resolve: 24 hours |
| **Sev 4** | Cosmetic issue; no user impact | UI glitch, typo in dashboard | Acknowledge: 1 business day |

### Incident Commander (IC) Role

The first on-call responder is the **Incident Commander** until explicitly handed off.

**IC Responsibilities:**
1. Acknowledge the alert/page within SLA
2. Declare incident severity
3. Open incident bridge (video call + chat channel)
4. Invite additional responders as needed
5. Maintain the incident timeline
6. Communicate status updates every 30 minutes (Sev 1) or hourly (Sev 2)
7. Decide when to escalate
8. Decide when to declare resolution
9. Hand off IC role if required

### Response Procedure — All Severities

#### 1. Detection

- Automated monitoring alert triggers via PagerDuty/OpsGenie
- Or: user report via support channel
- Or: manual observation

#### 2. Acknowledgment

```
IC actions:
- Acknowledge the alert in PagerDuty
- Post in #ops-incidents channel:
  "Acknowledging [Alert Name]. Investigating. Will update in [time]."
- Create incident channel (Sev 1/2): #incident-YYYYMMDD-NNN
- Start incident bridge (Sev 1): Google Meet / Zoom link
```

#### 3. Assessment

```
IC actions (first 10 minutes):
- What systems are affected?
- What is the blast radius? (how many users/agents/connections)
- Is this a known issue? (check runbooks, KB, past incidents)
- Are there recent changes that could be related? (check audit log)
- What is the severity?
```

#### 4. Severity Declaration

```
IC announces:
  "Declaring Sev [N] incident: [brief description].
   Incident channel: #[channel]
   Bridge: [link]"
```

#### 5. Escalation (if needed)

| If... | Then... |
|---|---|
| Not resolved within 30 min (Sev 1) | Escalate to Engineering Manager |
| Not resolved within 2 hours (Sev 2) | Escalate to Engineering Manager |
| Data loss or security concern | Escalate to Security team immediately |
| Customer impact (Sev 1/2) | Notify Customer Success team |

#### 6. Investigation & Mitigation

- Focus on **mitigation first**, root cause later
- Mitigation strategies (in order of preference):
  1. Rollback recent change
  2. Failover to standby/hot-spare
  3. Restart affected service
  4. Scale resources
  5. Apply temporary workaround
- Document every action in the incident channel
- Use the [Troubleshooting Guide](Troubleshooting.md) for known issues

#### 7. Communication

**Status update template (every 30 min Sev 1, hourly Sev 2):**

```
Incident Update — [Time] UTC
- Status: [Investigating / Mitigating / Monitoring / Resolved]
- Impact: [What is affected]
- Actions taken: [Summary]
- Next steps: [What we're doing next]
- ETA to resolution: [Best estimate]
```

#### 8. Resolution

```
IC announces:
  "Incident resolved at [Time] UTC.
   Resolution: [Brief explanation of fix].
   Monitoring will continue for [duration].
   RCA will be initiated per SOP."
```

#### 9. Post-Incident

- [ ] Update the incident ticket with full timeline
- [ ] Determine if RCA is required (see [RCA Process](RCAProcess.md#when-to-trigger-rca))
- [ ] Schedule post-incident review if RCA is not required
- [ ] Update runbooks with any new findings
- [ ] Close or update related alerts in monitoring system
- [ ] Send incident summary to stakeholders

### Escalation Matrix

| Level | Role | Contact |
|---|---|---|
| L1 | On-call Ops Engineer | PagerDuty rotation |
| L2 | Senior Ops Engineer | PagerDuty secondary |
| L3 | Engineering Manager | Phone call |
| L4 | VP of Engineering | Phone call (Sev 1 >1 hour unresolved) |
| L5 | CTO | Phone call (Sev 1 >4 hours unresolved) |

### Incident Communication Channels

| Channel | Purpose | Audience |
|---|---|---|
| `#ops-incidents` | Incident announcements, status updates | All engineering |
| `#incident-YYYYMMDD-NNN` | Real-time investigation (Sev 1/2) | Incident responders |
| Incident bridge (video) | Live coordination (Sev 1) | Incident responders |
| Email to stakeholders | Post-resolution summary | Managers, business stakeholders |
| Status page | Customer-facing updates | Customers (if external) |

---

## Maintenance Window SOP

### Purpose

To safely perform planned maintenance on NCC or agents with minimal disruption.

### Scheduling

| Maintenance Type | Notice Required | Preferred Window | Max Duration |
|---|---|---|---|
| Standard (low risk) | 3 business days | Weekend, 02:00-06:00 local | 2 hours |
| Major (medium risk) | 1 week | Weekend, 02:00-06:00 local | 4 hours |
| Emergency (high risk) | As soon as possible (minimum: 1 hour) | Immediately | As needed |

### Procedure

#### Pre-Maintenance

1. [ ] **Create a change ticket** with:
   - Description of change
   - Risk assessment (Low/Medium/High)
   - Rollback plan
   - Test plan
   - Expected duration
   - Affected systems

2. [ ] **Get approvals** (per change management policy)

3. [ ] **Send notification** to stakeholders:
   ```
   Subject: Planned Maintenance — Narad [Component] — [Date]
   
   Maintenance Window: [Date] [Start Time] – [End Time] [Timezone]
   Duration: [X] hours
   Impact: [Description of expected impact]
   Affected Services: [List]
   ```
   Notify via: Email, Slack announcement, NCC UI banner

4. [ ] **Take a backup**:
   ```bash
   narad-ncc backup create --type full
   ```

5. [ ] **Enable NCC maintenance mode** (if NCC is affected):
   ```bash
   narad-ncc maintenance enable --message "[Description] — ETA [time]"
   ```

#### During Maintenance

1. [ ] Execute the planned changes
2. [ ] Monitor logs for errors
3. [ ] Execute the test plan
4. [ ] If issues arise, execute rollback plan
5. [ ] Document any deviations from the plan

#### Post-Maintenance

1. [ ] **Disable maintenance mode**:
   ```bash
   narad-ncc maintenance disable
   ```

2. [ ] **Run health checks**:
   ```bash
   narad-ncc healthcheck --post-upgrade
   ```

3. [ ] **Verify agent reconnection**:
   ```bash
   sleep 60
   narad-ncc agent list --status online --count
   ```

4. [ ] **Send completion notification**:
   ```
   Subject: Maintenance Complete — Narad [Component] — [Date]
   
   Status: Successful / Partially Successful / Failed (rolled back)
   Duration: [Actual duration]
   Impact: [Actual impact]
   ```

5. [ ] **Close the change ticket** with notes

6. [ ] **Update documentation** if procedures or configuration changed

---

## Backup Verification SOP

### Purpose

To regularly verify that backups are valid and can be restored successfully.

### Schedule

| Verification Type | Frequency | Owner |
|---|---|---|
| Automated integrity check | Daily (part of backup job) | Automated |
| Manual spot-check restore | Weekly | Ops Engineer |
| Full disaster recovery test | Quarterly | Ops Lead |

### Procedure — Automated Integrity Check

The daily backup job automatically includes:

```bash
# After backup completes
narad-ncc backup verify --id latest

# Checks:
# - Backup file exists and is non-zero
# - Checksum matches
# - Database dump can be parsed by pg_restore
# - Configuration files are valid YAML/JSON
# - Minimum expected size (not truncated)

# On failure, alert is triggered
```

### Procedure — Weekly Spot-Check Restore

```bash
#!/bin/bash
# weekly-backup-test.sh

TEST_DB="narad_ncc_restore_test"
BACKUP_FILE=$(narad-ncc backup list --latest --format json | jq -r '.file')

echo "=== Weekly Backup Restore Test: $(date) ==="

# 1. Create a test database
echo "Creating test database..."
PGPASSWORD="$DB_PASS" createdb -h localhost -U narad "$TEST_DB"

# 2. Restore backup to test database
echo "Restoring backup..."
PGPASSWORD="$DB_PASS" pg_restore -h localhost -U narad -d "$TEST_DB" \
  --no-owner --no-privileges "$BACKUP_FILE"

if [ $? -eq 0 ]; then
    echo "RESTORE SUCCESSFUL"
else
    echo "RESTORE FAILED!"
    # Clean up and alert
    PGPASSWORD="$DB_PASS" dropdb -h localhost -U narad "$TEST_DB"
    exit 1
fi

# 3. Verify data integrity
echo "Verifying data integrity..."
TABLE_COUNT=$(PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d "$TEST_DB" \
  -t -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='ncc';")
echo "Tables restored: $TABLE_COUNT"

USER_COUNT=$(PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d "$TEST_DB" \
  -t -c "SELECT count(*) FROM ncc.users;")
echo "Users restored: $USER_COUNT"

AGENT_COUNT=$(PGPASSWORD="$DB_PASS" psql -h localhost -U narad -d "$TEST_DB" \
  -t -c "SELECT count(*) FROM ncc.agents;")
echo "Agents in backup: $AGENT_COUNT"

# 4. Clean up
echo "Cleaning up test database..."
PGPASSWORD="$DB_PASS" dropdb -h localhost -U narad "$TEST_DB"

echo "=== Weekly Backup Restore Test Complete ==="
```

### Procedure — Quarterly Full DR Test

1. [ ] Schedule a 4-hour maintenance window
2. [ ] Set up an isolated test environment (separate VM/network)
3. [ ] Install NCC using the [Installation Guide](InstallationGuide.md)
4. [ ] Restore the latest backup
5. [ ] Verify:
   - [ ] All users can log in
   - [ ] All agents appear (may show offline — that's expected in isolated env)
   - [ ] All connections are defined
   - [ ] All configuration is intact
   - [ ] RBAC permissions are correct
   - [ ] API endpoints respond
6. [ ] Document the test results
7. [ ] Tear down the test environment

### Backup Verification Log

Maintain a log of all verification tests:

```
| Date       | Type       | Result    | Notes                        | Verified By |
|------------|------------|-----------|------------------------------|-------------|
| 2025-01-06 | Automated  | PASS      | —                            | auto        |
| 2025-01-08 | Spot-check | PASS      | 31 tables, 45 users restored | j.smith     |
| 2025-01-13 | Automated  | PASS      | —                            | auto        |
| 2025-01-15 | Spot-check | PASS      | 31 tables, 46 users restored | j.smith     |
```

---

## User Access Management SOP

### Purpose

To manage user accounts, roles, and permissions in NCC.

### Roles and Permissions

| Role | Description | Permissions |
|---|---|---|
| **Superadmin** | Full system access | All permissions |
| **Admin** | Day-to-day administration | User management, agent management, config management, view all |
| **Operator** | Operations tasks | View all, manage connections, restart agents, acknowledge alerts |
| **Readonly** | View only | View dashboards, agents, connections; no modifications |
| **Auditor** | Compliance review | View audit logs, view all configurations, no modifications |
| **Custom** | Defined per-user | Granular permission set |

### Procedure — Onboarding a New User

```bash
# 1. Create user account
narad-ncc user create \
  --username jdoe \
  --email jdoe@company.com \
  --display-name "John Doe" \
  --role operator \
  --temp-password "TempPass123!" \
  --require-password-change true

# 2. Assign to groups (if using group-based access)
narad-ncc group add-member --group ops-team --user jdoe

# 3. Grant specific permissions (if custom role)
narad-ncc user permission grant \
  --user jdoe \
  --permissions "agents:read,connections:read,connections:manage,alerts:acknowledge"

# 4. Configure MFA (if enforced)
# User must set up MFA on first login

# 5. Notify user
# Send welcome email with login URL and temporary password
```

### Procedure — Offboarding a User

```bash
# 1. Disable account (revoke access immediately)
narad-ncc user disable --username jdoe

# 2. Revoke all API tokens
narad-ncc user tokens revoke --username jdoe

# 3. Transfer ownership of any resources
narad-ncc user resource-transfer --from jdoe --to backup-admin

# 4. Remove from groups
narad-ncc group remove-member --group ops-team --user jdoe

# 5. After 30 days, archive/delete account
narad-ncc user archive --username jdoe
# Note: Do not hard-delete; audit trail must be preserved
```

### Procedure — Quarterly Access Review

```bash
# 1. Export user list
narad-ncc user list --format csv --output /tmp/access-review-$(date +%Y%m%d).csv

# 2. For each user, verify:
# - Role is still appropriate for their job function
# - Last login date is within 90 days (disable if not)
# - MFA is enabled
# - No excessive permissions

# 3. Identify inactive users
narad-ncc user list --inactive-since 90d

# 4. Review API tokens
narad-ncc user tokens list --all --format csv

# 5. Document the review
# Access review sign-off by manager
```

### Emergency Access Procedure

In case of emergency (e.g., on-call engineer locked out):

```bash
# 1. Verify identity via secondary channel (phone/video call)
# 2. Generate a temporary access token (valid 4 hours)
narad-ncc user temp-access --username jdoe --duration 4h --reason "On-call lockout"

# 3. Log the emergency access
narad-ncc audit log --entry "Emergency access granted to jdoe for 4h. Authorized by: <manager>"

# 4. Revoke after use
narad-ncc user temp-access revoke --username jdoe
```

---

## Knowledge Base Update SOP

### Purpose

To keep Narad operational documentation current and accurate.

### Triggers for KB Update

- [ ] After any incident — update runbooks with new findings
- [ ] After any configuration/architecture change
- [ ] After software upgrade (new features, changed behavior)
- [ ] When a procedure is found to be inaccurate or incomplete
- [ ] Quarterly review cycle

### Procedure — Adding a New KB Article

1. **Identify the need** — Gap discovered during incident, question from team, new feature release
2. **Draft the article** — Use the [KB template](#kb-article-template) below
3. **Peer review** — At least one other team member reviews for technical accuracy
4. **Publish** — Add to the appropriate section of the KB
5. **Announce** — Notify the team via Slack that new documentation is available
6. **Link** — Cross-link from related articles

### Procedure — Updating an Existing Article

1. **Identify outdated content** — During quarterly review or when issue found
2. **Update the article** — Make changes directly
3. **Add changelog** — At the bottom of the article, note what changed and when
4. **Notify** — If the change is significant, notify the team

### KB Article Template

```markdown
# [Title]

**Last Updated:** YYYY-MM-DD
**Author:** [Name]
**Applies To:** Narad [Version Range]
**Tags:** [tag1], [tag2], [tag3]

## Overview

[Brief description of what this article covers]

## Prerequisites

- [Requirement 1]
- [Requirement 2]

## Procedure

### Step 1 — [Title]

[Instructions]

### Step 2 — [Title]

[Instructions]

## Verification

[How to confirm the procedure was successful]

## Troubleshooting

| Problem | Solution |
|---|---|
| [Problem] | [Solution] |

## Related Articles

- [Related Article 1](link)
- [Related Article 2](link)

## Changelog

| Date | Change | Author |
|---|---|---|
| YYYY-MM-DD | Initial creation | [Name] |
```

### KB Review Schedule

| Section | Review Frequency | Reviewer |
|---|---|---|
| Runbooks (Installation, Upgrade, Troubleshooting) | Quarterly | Ops Lead |
| SOPs | Quarterly | Ops Lead + Team |
| RCA Reports | N/A (ad-hoc) | Engineering Manager |
| Admin Guide | Per release | Tech Writer |
| User Guide | Per release | Tech Writer |
| FAQ | Monthly | Support Lead |
| Developer Guide | Per release | Engineering Manager |

### KB Quality Standards

- [ ] All commands are tested and copy-pasteable
- [ ] All screenshots are current (same NCC version)
- [ ] All links are working
- [ ] No hardcoded credentials, IPs, or internal hostnames (use placeholders)
- [ ] Article is findable via search (proper tags and title)
- [ ] Article has a "Last Updated" date within the last 90 days

---

## Related Documentation

- [Installation Guide](InstallationGuide.md)
- [Upgrade Guide](UpgradeGuide.md)
- [Troubleshooting](Troubleshooting.md)
- [RCA Process](RCAProcess.md)
