# Narad Root Cause Analysis (RCA) Process

## Table of Contents

1. [When to Trigger RCA](#when-to-trigger-rca)
2. [RCA Team Composition](#rca-team-composition)
3. [Data Collection Phase](#data-collection-phase)
4. [Timeline Reconstruction](#timeline-reconstruction)
5. [Root Cause Identification — 5 Whys Method](#root-cause-identification--5-whys-method)
6. [Contributing Factors Analysis](#contributing-factors-analysis)
7. [Impact Assessment](#impact-assessment)
8. [Corrective Actions](#corrective-actions)
9. [Preventive Actions](#preventive-actions)
10. [RCA Report Template](#rca-report-template)
11. [RCA Review and Approval Process](#rca-review-and-approval-process)

---

## When to Trigger RCA

An RCA **must** be initiated for any incident meeting one or more of the following criteria:

### Automatic RCA Triggers

| Severity | Trigger Criteria | SLA to Start RCA |
|---|---|---|
| **Sev 1** | Any Sev 1 incident | Within 2 hours of mitigation |
| **Sev 2** | Any Sev 2 incident lasting > 1 hour | Within 8 hours of mitigation |
| **Sev 3** | Recurring Sev 3 (3+ occurrences in 30 days) | Within 24 hours of 3rd occurrence |
| **Sev 4** | Not required unless requested by Engineering Manager | N/A |

### Manual RCA Triggers

- Data loss or corruption of any amount
- Security incident or suspected breach
- Performance degradation >50% for >1 hour unexplained
- Customer-reported issue requiring engineering fix
- Any incident where the immediate cause is unknown
- Request from CTO, VP of Engineering, or Security Officer

### RCA Exemptions

- Incidents caused by planned maintenance (covered by maintenance review instead)
- Incidents resolved by documented runbook within SLA with known cause
- Single-agent issues limited to one host (unless recurring or data-loss)
- Known third-party outage with public status page confirmation

### RCA Priority Classification

```
P0 — Customer-facing, revenue impacting, Sev 1
P1 — Customer-facing, non-revenue impacting, Sev 2
P2 — Internal systems, Sev 3
P3 — Cosmetic, Sev 4
```

---

## RCA Team Composition

### Mandatory Roles

| Role | Responsibility | Required For |
|---|---|---|
| **RCA Lead** | Facilitates the process, owns the report, drives to completion | All RCAs |
| **Technical SME** | Provides deep technical analysis of the incident | All RCAs |
| **Service Owner** | Represents the affected service(s), provides context | All RCAs |
| **Operations Rep** | Provides monitoring/alerting perspective, timeline data | Sev 1, Sev 2 |

### Optional Roles (As Needed)

| Role | Responsibility |
|---|---|
| **Security Engineer** | For security-related incidents |
| **QA Engineer** | If a bug/regression is the root cause |
| **Product Manager** | To assess customer impact and communication needs |
| **Customer Support Lead** | If customers were impacted and need follow-up |
| **DBA** | For database-related incidents |
| **Network Engineer** | For network-related incidents |
| **Vendor Contact** | If third-party software/service is involved |

### RCA Team Size Guidelines

| Incident Severity | Recommended Team Size |
|---|---|
| Sev 1 | 3–5 members |
| Sev 2 | 2–4 members |
| Sev 3 (recurring) | 2–3 members |

### RCA Lead Responsibilities

1. Schedule and facilitate RCA meetings
2. Ensure all required data is collected
3. Drive the 5 Whys exercise
4. Write the RCA report
5. Track corrective and preventive actions to closure
6. Present findings to stakeholders
7. Archive the RCA in the knowledge base

---

## Data Collection Phase

### Data Collection Checklist

#### System Data

- [ ] NCC logs from 1 hour before to 1 hour after incident window
- [ ] Agent logs from all affected agents during the incident window
- [ ] Database logs (PostgreSQL/MySQL) during the incident window
- [ ] Redis logs during the incident window
- [ ] System metrics (CPU, memory, disk, network) for all NCC nodes
- [ ] Agent resource metrics for affected agents

#### Application Data

- [ ] NCC configuration at time of incident
- [ ] Agent configurations for affected agents
- [ ] Recent configuration changes (from audit log)
- [ ] Recent deployment/upgrade history
- [ ] Connection and tunnel states during incident
- [ ] API request logs for the incident window

#### Monitoring Data

- [ ] Prometheus/Grafana dashboards for NCC and agents
- [ ] Alert history (triggered, acknowledged, resolved)
- [ ] Uptime monitoring data (if external monitoring is configured)
- [ ] Error rate graphs
- [ ] Latency percentile graphs (p50, p95, p99)

#### Incident Response Data

- [ ] Incident timeline from incident management tool (PagerDuty/OpsGenie)
- [ ] Chat logs from incident response channel (Slack/Teams)
- [ ] Commands executed during incident response (shell history)
- [ ] Screenshots of dashboards taken during incident
- [ ] Notes taken by responders during incident

#### External Data

- [ ] Cloud provider status (AWS/GCP/Azure health dashboard)
- [ ] Third-party service status (if applicable)
- [ ] DNS changes during the window
- [ ] SSL certificate status (expiry, changes)
- [ ] Network provider maintenance notifications

### Data Collection Commands

```bash
# Collect NCC diagnostic bundle
narad-ncc diagnostics collect \
  --since "2025-01-15 12:00:00" \
  --until "2025-01-15 16:00:00" \
  --output /tmp/rca-incident-142.tar.gz

# Export audit log for the window
narad-ncc audit log --since "2025-01-15 12:00:00" --until "2025-01-15 16:00:00" \
  --format json --output /tmp/audit-incident-142.json

# Collect system metrics from NCC nodes
for host in ncc1 ncc2 ncc3; do
  ssh $host "sar -A -s 12:00:00 -e 16:00:00" > /tmp/sar-$host.log
done

# Collect agent status history
narad-ncc agent status-history --since "2025-01-15 12:00:00" \
  --until "2025-01-15 16:00:00" --format csv --output /tmp/agent-history.csv

# Collect connection stats
narad-ncc connection stats-all --since "2025-01-15 12:00:00" \
  --format json --output /tmp/connection-stats.json
```

### Evidence Preservation

**Critical:** Do not restart or modify affected systems until forensics data is captured.

```bash
# Preserve volatile state before restarting
# 1. Capture process state
sudo gcore -o /tmp/ncc-core $(pgrep narad-ncc)

# 2. Capture network state
sudo ss -tpnl > /tmp/ss-snapshot.txt
sudo conntrack -L > /tmp/conntrack-snapshot.txt

# 3. Capture file handles
sudo ls -la /proc/$(pgrep narad-ncc)/fd > /tmp/fd-list.txt

# 4. Capture kernel logs
sudo dmesg -T > /tmp/dmesg-snapshot.txt

# 5. Capture full database snapshot
PGPASSWORD="$DB_PASS" pg_dump -h localhost -U narad -d narad_ncc \
  --data-only --inserts \
  --table=ncc.audit_log \
  --where="timestamp BETWEEN '2025-01-15 12:00:00' AND '2025-01-15 16:00:00'" \
  -f /tmp/audit-data.sql
```

---

## Timeline Reconstruction

### Timeline Format

Create a minute-by-minute timeline of all events during the incident window. Use UTC for all timestamps to avoid timezone confusion.

```
| Timestamp (UTC)     | Source          | Event Description                                      | Impact        |
|---------------------|-----------------|--------------------------------------------------------|---------------|
| 14:03:00            | Deploy System   | Deployed NCC config change (database pool: 100 → 200)  | None yet      |
| 14:03:15            | NCC Log         | NCC reload triggered                                   | None yet      |
| 14:03:45            | NCC Log         | [WARN] database connection pool 85% utilized           | None yet      |
| 14:04:30            | PostgreSQL Log  | [WARN] too many clients, rejecting connections         | None yet      |
| 14:04:30            | NCC Log         | [ERROR] db ping failed: pq: too many clients           | Starting      |
| 14:05:00            | Prometheus      | API error rate spike to 15%                            | User impact   |
| 14:05:15            | PagerDuty       | Alert triggered: NCC-API-ErrorRate-High                | On-call paged |
| 14:07:00            | Agent Log       | 3 agents report heartbeat timeout                      | Agent disconnect |
| 14:07:30            | Slack           | On-call acknowledges incident                          | —             |
| 14:10:00            | PagerDuty       | Alert: NCC-Agent-Connection-Drop (45 agents offline)   | Widespread    |
| 14:12:00            | Slack           | On-call identifies config change, initiates rollback   | —             |
| 14:13:00            | NCC Log         | Config rollback initiated                              | —             |
| 14:14:00            | NCC Log         | NCC reloaded with previous config                      | —             |
| 14:16:00            | Agent Log       | All agents reconnected                                 | Resolving     |
| 14:20:00            | Prometheus      | API error rate returned to <1%                         | Resolved      |
```

### Timeline Sources

| Source | How to Extract |
|---|---|
| NCC logs | `journalctl -u narad-ncc -S "14:00" -U "16:00" --output=short-iso` |
| Agent logs | Aggregate from all agents via NCC |
| PostgreSQL logs | `/var/log/postgresql/postgresql-15-main.log` with timestamps |
| Redis logs | `journalctl -u redis-server` |
| Prometheus | Query metrics with step=1m resolution |
| PagerDuty | Export incident timeline via API |
| Slack/Teams | Export channel history for incident timeframe |
| Deployment tools | Check GitHub Actions, Jenkins, ArgoCD history |
| Cloud provider | AWS CloudTrail, GCP Audit Logs, Azure Activity Log |

### Timeline Analysis Questions

1. What was the **first** abnormal event?
2. What was the **last** normal event?
3. How much time between first abnormal event and first alert?
4. How much time between first alert and first human response?
5. How much time to mitigate (restore service)?
6. Were there any missed early warning signs?

---

## Root Cause Identification — 5 Whys Method

### The Method

Start with the incident statement and ask "Why?" five times (or as many as needed) to reach the root cause.

### Example 1: NCC Database Connectivity Failure

**Incident:** NCC became unresponsive and 45 agents disconnected.

```
Why #1: Why did NCC become unresponsive?
  → The database connection pool was exhausted, blocking all API requests.

Why #2: Why was the database connection pool exhausted?
  → PostgreSQL was rejecting new connections because max_connections was reached.

Why #3: Why was max_connections reached?
  → The NCC config change doubled the pool size from 100 to 200, but PostgreSQL
    was configured with max_connections=150.

Why #4: Why was the incompatible config change applied?
  → The engineer applying the change was unaware of the PostgreSQL limit.
    The configuration validation step did not check PostgreSQL max_connections.

Why #5: Why didn't configuration validation check PostgreSQL limits?
  → The validation tool does not query the database to verify capacity.
    There is no pre-flight check that reconciles NCC pool size with DB limits.

ROOT CAUSE:
  Missing pre-flight validation that reconciles NCC database pool configuration
  with PostgreSQL's max_connections setting.
```

### Example 2: Agent Connection Storm After NCC Restart

**Incident:** After planned NCC restart, 500 agents reconnected simultaneously causing CPU saturation.

```
Why #1: Why did CPU saturate after NCC restart?
  → 500 agents reconnected within 30 seconds, overwhelming TLS handshake processing.

Why #2: Why did all agents reconnect at the same time?
  → All agents had the same reconnect interval (5 seconds) with no jitter.

Why #3: Why was there no jitter in the reconnect interval?
  → The default agent configuration had a fixed reconnect_interval with no randomization.

Why #4: Why was jitter not included in the default config?
  → The reconnect logic was implemented without jitter during initial development.
    This was never flagged as a risk for large agent fleets.

Why #5: Why wasn't this identified during testing?
  → Load testing was performed with maximum 50 agents, not representative of
    production's 500-agent fleet.

ROOT CAUSE:
  Agent reconnect logic lacked exponential backoff and jitter, causing
  synchronized reconnection storms. Load testing was not conducted at production scale.
```

### Guidelines for 5 Whys

1. **Focus on process, not people.** Avoid "Why did Bob make a mistake?" Instead: "Why did the system allow the mistake?"
2. **Each answer must be evidence-based.** Cite logs, metrics, or code.
3. **Don't stop at "human error."** Ask: "Why was the human able to make that error?"
4. **There can be multiple root causes.** Use branches if needed.
5. **Go beyond 5 if necessary.** 5 is a guideline, not a rule.

---

## Contributing Factors Analysis

Contributing factors are conditions that made the incident more likely or more severe, but are not the root cause itself.

### Categories of Contributing Factors

| Category | Examples |
|---|---|
| **Process** | No peer review for config changes; no change approval; no deployment freeze during peak hours |
| **Tooling** | Missing pre-flight checks; insufficient monitoring; no automated rollback |
| **Documentation** | Outdated runbooks; missing known-issue documentation; no architecture diagrams |
| **Training** | New team member unfamiliar with system; no knowledge transfer |
| **Environment** | Test environment differs from production; scale disparity |
| **Architecture** | No circuit breaker; single point of failure; tight coupling |
| **Communication** | Stakeholders not notified of change; silent failures |
| **External** | Cloud provider degradation; DNS propagation delay |

### Contributing Factors Matrix

| Factor | How It Contributed | Severity (H/M/L) | Is It a Pattern? |
|---|---|---|---|
| No pre-flight config validation | Allowed incompatible config to be applied | H | Yes — 3rd config-related incident |
| PostgreSQL max_connections=150 (default) | Capacity mismatch with NCC pool | M | No |
| Alert fired 2 minutes after first error | Delay in detection | M | No |
| Engineer was new (week 3) | Insufficient system knowledge | L | No — first incident for this engineer |
| No change freeze during business hours | Change applied at 2pm local time | H | Yes — policy gap |

### Analysis Questions

- Would the incident have been **prevented** if this factor didn't exist?
- Would the incident have been **detected sooner** if this factor didn't exist?
- Would the incident have been **less severe** if this factor didn't exist?
- Would the incident have been **resolved faster** if this factor didn't exist?

---

## Impact Assessment

### Quantitative Impact

| Metric | Value | Measurement Method |
|---|---|---|
| **Duration** | From first error to full resolution | NCC logs + monitoring |
| **Detection Time** | From first error to first human acknowledgment | PagerDuty timeline |
| **Mitigation Time** | From acknowledgment to service restoration | PagerDuty + chat logs |
| **Total Downtime** | Duration users were affected | Uptime monitoring |
| **Agents Affected** | Count of agents that disconnected | NCC agent status history |
| **Connections Dropped** | Count of active tunnels terminated | NCC connection history |
| **Users Affected** | Count of users unable to access services | Auth logs × active sessions |
| **Revenue Impact** | Estimated financial loss | Business metrics × downtime |
| **Data Loss** | Amount of data lost (if any) | Application metrics |

### Qualitative Impact

| Area | Assessment |
|---|---|
| **Customer Trust** | Moderate — 3 customers reported the outage; proactive communication sent |
| **SLA Compliance** | Breached — 99.5% uptime for January (target 99.9%) |
| **Team Morale** | Minor — incident resolved within SLA by on-call; well-handled |
| **Regulatory** | None — no PII/data breach involved |
| **Reputation** | Low — limited to internal users only |

---

## Corrective Actions

Corrective actions fix the **specific root cause** of this incident. They are tracked to completion.

### Corrective Action Template

| ID | Action | Owner | Due Date | Priority | Status |
|---|---|---|---|---|---|
| CA-001 | Add pre-flight check to validate NCC pool size against PostgreSQL max_connections | eng-db-team | 2025-02-01 | P0 | In Progress |
| CA-002 | Set PostgreSQL max_connections to 500 via configuration management | ops-infra | 2025-01-20 | P0 | Done |
| CA-003 | Add alert for database connection pool utilization >70% | ops-monitoring | 2025-01-25 | P1 | Done |

### Action Closure Criteria

- Code change merged and deployed to production
- Configuration change applied and verified
- Monitoring alert tested (triggered and resolved successfully)
- Documentation updated
- Team notified of the change
- Action verified as effective (no recurrence within 30 days)

---

## Preventive Actions

Preventive actions address the **contributing factors** and reduce the likelihood of **similar** incidents in the future. They are broader in scope than corrective actions.

### Preventive Action Template

| ID | Action | Owner | Due Date | Priority | Category | Status |
|---|---|---|---|---|---|---|
| PA-001 | Implement config change pre-flight validation framework for all NCC settings | eng-platform | 2025-03-01 | P1 | Tooling | Backlog |
| PA-002 | Add jitter to all agent reconnect logic (+/- 50% of configured interval) | eng-agent | 2025-02-15 | P1 | Architecture | In Progress |
| PA-003 | Increase load testing agent count to 500 (match production scale) | qa-perf | 2025-02-28 | P1 | Testing | Planned |
| PA-004 | Create "Config Change Runbook" documenting required pre-checks | ops-docs | 2025-02-10 | P2 | Documentation | Not Started |
| PA-005 | Enforce change freeze during business hours for production NCC | ops-process | 2025-01-30 | P2 | Process | In Review |

### Preventive Action Prioritization

| Priority | Definition |
|---|---|
| P0 | Must be completed before the next deployment |
| P1 | Must be completed within the current sprint |
| P2 | Must be completed within the quarter |
| P3 | Nice to have; schedule as capacity allows |

---

## RCA Report Template

```markdown
# Root Cause Analysis Report

## Incident Summary

| Field | Value |
|---|---|
| **Incident ID** | INC-2025-0142 |
| **Incident Title** | NCC Unresponsive — 45 Agents Disconnected |
| **Severity** | Sev 1 |
| **Date of Incident** | 2025-01-15 |
| **Duration** | 13 minutes (14:03 UTC — 14:16 UTC) |
| **RCA Lead** | Jane Smith |
| **RCA Team** | John Doe (SME), Alice Brown (Ops), Bob Wilson (Service Owner) |
| **Report Date** | 2025-01-18 |
| **Status** | Final |

## Executive Summary

On January 15, 2025, at 14:03 UTC, NCC became unresponsive after a database
configuration change was applied. The change increased the NCC connection pool
size beyond PostgreSQL's max_connections limit, causing all database operations
to fail. This resulted in 45 agents disconnecting and all user API requests
failing. The incident was detected within 2 minutes by automated monitoring and
resolved within 13 minutes by rolling back the configuration change.

The root cause was identified as a missing pre-flight validation that would have
prevented the incompatible configuration from being applied.

## Timeline

| Time (UTC) | Event |
|---|---|
| 14:03:00 | Config change applied (pool: 100 → 200) |
| 14:03:45 | NCC log: pool 85% utilized |
| 14:04:30 | PostgreSQL rejects connections |
| 14:05:00 | API error rate spikes |
| 14:05:15 | PagerDuty alert triggers |
| 14:07:00 | On-call acknowledges |
| 14:10:00 | Incident declared Sev 1 |
| 14:12:00 | Config rollback initiated |
| 14:14:00 | NCC reloaded with previous config |
| 14:16:00 | All agents reconnected |
| 14:20:00 | Monitoring confirms resolution |

## Root Cause

**Missing pre-flight validation** — The NCC configuration system does not
validate database pool size against the actual PostgreSQL max_connections
setting. The engineer applied a pool size of 200 while PostgreSQL was configured
for a maximum of 150 connections.

### 5 Whys Analysis

1. **Why did NCC become unresponsive?** → Database pool exhausted.
2. **Why was the pool exhausted?** → PostgreSQL rejected new connections.
3. **Why did PostgreSQL reject connections?** → max_connections (150) exceeded.
4. **Why was an incompatible config value applied?** → No pre-flight check.
5. **Why was there no pre-flight check?** → Validation tooling gap.

## Contributing Factors

1. PostgreSQL running at default max_connections (150) instead of production-scaled value
2. Configuration change applied during business hours without change freeze
3. No peer review required for NCC configuration changes
4. Engineer unfamiliar with system limits (recent hire)

## Impact Assessment

| Metric | Value |
|---|---|
| Duration | 13 minutes |
| Agents Disconnected | 45 |
| User Sessions Interrupted | 127 |
| API Requests Failed | ~15,000 |
| Revenue Impact | $0 (internal infrastructure only) |
| SLA Breach | Yes (99.5% vs 99.9% target) |

## Corrective Actions

| ID | Action | Owner | Due | Status |
|---|---|---|---|---|
| CA-001 | Pre-flight validation for DB pool size | eng-db-team | Feb 1 | In Progress |
| CA-002 | Increase PostgreSQL max_connections to 500 | ops-infra | Jan 20 | Done |

## Preventive Actions

| ID | Action | Owner | Due | Status |
|---|---|---|---|---|
| PA-001 | Config validation framework for all NCC settings | eng-platform | Mar 1 | Backlog |
| PA-002 | Peer review required for production config changes | ops-process | Jan 30 | In Review |
| PA-003 | Onboarding checklist includes system limits doc | eng-manager | Feb 15 | Planned |

## Lessons Learned

1. Configuration changes are a top source of incidents — invest in guardrails.
2. Default database settings are not safe for production — right-size on install.
3. Monitoring detected the issue quickly; response was effective within SLA.

## Approvals

| Role | Name | Signature | Date |
|---|---|---|---|
| RCA Lead | Jane Smith | J.S. | 2025-01-18 |
| Engineering Manager | Mike Johnson | M.J. | 2025-01-19 |
| VP of Engineering | Sarah Lee | S.L. | 2025-01-20 |
```

---

## RCA Review and Approval Process

### Workflow

```
Incident Resolved
       │
       ▼
RCA Trigger Decision (within SLA)
       │
       ▼
Assign RCA Lead
       │
       ▼
Data Collection (24-48 hours)
       │
       ▼
RCA Meeting #1: Timeline & 5 Whys
       │
       ▼
RCA Lead drafts report (48 hours)
       │
       ▼
RCA Meeting #2: Report review with team
       │
       ▼
Draft report circulated to stakeholders (review period: 3 business days)
       │
       ▼
Report finalized (incorporate feedback)
       │
       ▼
Approvals: Engineering Manager → VP Engineering (Sev 1 only)
       │
       ▼
Publish to Knowledge Base
       │
       ▼
Actions tracked in project management tool
       │
       ▼
30-day follow-up: Verify actions are effective
       │
       ▼
Report archived
```

### SLA Targets

| Incident Severity | Report Draft | Report Final | Actions Tracked |
|---|---|---|---|
| Sev 1 | 3 business days | 5 business days | 5 business days |
| Sev 2 | 5 business days | 8 business days | 10 business days |
| Sev 3 (recurring) | 8 business days | 12 business days | 15 business days |

### Review Checklist

The RCA Lead must confirm all items before submitting for approval:

- [ ] Timeline is complete with no unexplained gaps
- [ ] All log/evidence sources are cited
- [ ] Root cause is supported by evidence (not assumption)
- [ ] 5 Whys reaches a process/system root cause (not "human error")
- [ ] All corrective actions have owners and due dates
- [ ] Preventive actions address contributing factors
- [ ] Impact assessment includes quantitative data where possible
- [ ] Report is written in blameless language
- [ ] Action items are logged in the project management tool

### Blameless Culture Guidelines

This RCA process follows blameless principles:

1. **Focus on "what" and "how", not "who"** — Names may appear in timeline for factual accuracy, never for blame
2. **Assume good intent** — All actions were taken with the best available information at the time
3. **"Human error" is never a root cause** — Dig deeper to find the system/process gap
4. **Celebrate good decisions** — If someone made a correct decision under pressure, highlight it
5. **Share broadly** — All RCAs are published to the entire engineering organization

### RCA Archive

All finalized RCAs are stored in:

```
Location:  https://wiki.company.com/engineering/rcas/
Naming:    RCA-YYYY-NNN-Title.md
Index:     https://wiki.company.com/engineering/rcas/INDEX.md
```

The index is organized by:
- Date (most recent first)
- Service affected
- Root cause category (config, code, infrastructure, external, process)
- Severity

---

## Related Documentation

- [Troubleshooting](Troubleshooting.md)
- [SOP — Incident Response](SOP.md#incident-response-sop-severity-1-4)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
