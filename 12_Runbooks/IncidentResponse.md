# Narad Runbook — Incident Response

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / On-Call Engineers

## Incident Severity Levels

| Level | Definition | Response | Escalation |
|-------|-----------|----------|------------|
| P1 - Critical | System down, data loss | Immediate (< 5 min) | CTO + VP Eng |
| P2 - High | Major feature broken | < 15 min | Engineering Lead |
| P3 - Medium | Partial degradation | < 1 hour | Team Lead |
| P4 - Low | Minor issue, cosmetic | < 24 hours | Sprint backlog |

## Incident Response Process

### 1. Detect
- Monitoring alert (Prometheus/AlertManager)
- User report via Slack/Email
- Automated health check failure

### 2. Triage
1. Acknowledge alert within SLA
2. Determine severity level
3. Create incident in RCA engine
4. Notify relevant teams

### 3. Contain
1. Stop the bleeding — isolate affected components
2. Disable failing tunnels: `PATCH /api/v1/tunnels/{id}/status`
3. Route traffic away from degraded servers

### 4. Eradicate
1. Identify root cause using AI RCA Investigator
2. Apply fix (restart service, rollback config, scale resources)
3. Verify fix resolves issue

### 5. Recover
1. Restore normal operations
2. Re-enable disabled components
3. Verify health scores return to normal

### 6. Post-Mortem
1. RCA report: `POST /api/v1/incidents/{id}/rca`
2. Timeline reconstruction
3. Action items with owners
4. Review in next sprint retrospective

## Common Incidents

### Server Goes Offline
```
1. Alert: narad_servers_online drops
2. Check: GET /api/v1/servers/{id}/health
3. If agent down: SSH to server, restart narad-agent
4. If network: Check firewall, DNS, connectivity
5. If hardware: Engage infrastructure team
```

### Database Connection Failures
```
1. Alert: API 500 errors spike
2. Check: pg_isready -h localhost -p 2022
3. If down: systemctl restart postgresql
4. If pool exhausted: Increase NARAD_DB_MAX_OPEN_CONNS
5. escalate: DBA on-call
```

### Tunnel Failures
```
1. Alert: tunnel status changes to "failed"
2. Check: GET /api/v1/tunnels/{id}
3. Verify agent healthy on both sides
4. Check mTLS certificates not expired
5. Force reconnect: POST /api/v1/tunnels/{id}/reconnect
```

## Escalation Matrix

| Level | Channel | Recipients |
|-------|---------|------------|
| P1 | PagerDuty + Phone | On-call SRE → CTO |
| P2 | PagerDuty + Slack | On-call SRE → Eng Lead |
| P3 | Slack | Team channel |
| P4 | Jira ticket | Sprint backlog |
