# Narad Admin Guide — Backup & Restore

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / System Administrators

## Backup Strategy

| Backup Type | Frequency | Retention | Tool |
|------------|-----------|-----------|------|
| Database (Full) | Daily | 30 days | pg_dump |
| Database (WAL) | Continuous | 7 days | WAL archiving |
| Configuration | On change | 90 days | Narad backup API |
| Certificates | Weekly | 1 year | Vault snapshot |
| Knowledge Base | Weekly | 90 days | Git mirror |

## Database Backup

```bash
# Full backup
pg_dump -h localhost -p 2022 -U narad -d narad -F c -f narad-backup-$(date +%Y%m%d).dump

# Restore
pg_restore -h localhost -p 2022 -U narad -d narad narad-backup-20260718.dump
```

## Configuration Backup

```bash
# Via API
curl -X POST -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/system/backup \
  -d '{"type":"full","comment":"Pre-upgrade backup"}'

# List backups
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/system/backups

# Export backup
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/system/backups/{id}/export \
  -o narad-backup.json
```

## Backup Automation

### Windows Task Scheduler
```powershell
$action = New-ScheduledTaskAction -Execute "pg_dump" `
  -Argument "-h localhost -p 2022 -U narad -d narad -F c -f D:\backups\narad-$(Get-Date -Format yyyyMMdd).dump"
$trigger = New-ScheduledTaskTrigger -Daily -At 2am
Register-ScheduledTask -TaskName "NaradBackup" -Action $action -Trigger $trigger
```

### Linux Cron
```bash
0 2 * * * pg_dump -h localhost -p 2022 -U narad -d narad -F c -f /backups/narad-$(date +\%Y\%m\%d).dump
```

## Disaster Recovery

| Scenario | RTO | RPO | Procedure |
|----------|-----|-----|-----------|
| DB failure | 15 min | 5 min | Failover to replica |
| NCC failure | 5 min | < 1 min | HA node assumes control |
| Site failure | 30 min | 5 min | DR site activation |
| Total loss | 4 hours | 24 hours | Full restore from backup |

## Recovery Test Schedule

- Database restore test: Monthly
- Configuration restore: Quarterly  
- Full DR drill: Bi-annually
