# Narad Runbook — Chitragupta Audit Engine

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Compliance / Audit

## Overview

Chitragupta is the P1 Audit and Compliance Engine responsible for immutable audit logging, hash chain verification, SEBI regulatory compliance checks, and WORM (Write Once, Read Many) storage management. It provides the tamper-proof audit trail required for regulatory inspections.

| Property | Value |
|----------|-------|
| Criticality | P1 |
| Language | Go |
| Port | 9098 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/chitragupta/` |
| Storage | WORM-compliant (AWS S3 Object Lock / MinIO) |
| Compliance | SEBI, NSE, BSE regulatory requirements |

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/Health

# REST health endpoint
curl -s http://localhost:9098/health | jq .

# Process check
systemctl status chitragupta-audit

# WORM storage check
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageStatus | jq .
```

### Deep Health Diagnostics

```bash
# Hash chain integrity
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChain | jq .

# Audit log statistics
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetAuditStats | jq .

# Storage capacity
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageCapacity | jq .

# Compliance rule check status
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetComplianceStatus | jq .

# Event ingestion rate
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetIngestionRate | jq .
```

## Hash Chain Verification

### Hash Chain Architecture

```
Event[N-1]                Event[N]                Event[N+1]
┌─────────────┐          ┌─────────────┐          ┌─────────────┐
│ Data[N-1]   │          │ Data[N]     │          │ Data[N+1]   │
│ Timestamp   │          │ Timestamp   │          │ Timestamp   │
│ PrevHash ───┼─────────►│ PrevHash ───┼─────────►│ PrevHash    │
│ Hash[N-1]   │          │ Hash[N]     │          │ Hash[N+1]   │
└─────────────┘          └─────────────┘          └─────────────┘

Hash[N] = SHA3-256(Data[N] | Timestamp[N] | Hash[N-1])
```

### Hash Chain Verification Procedures

#### Full Chain Verification

```bash
# Verify entire hash chain (complete audit trail)
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChain | jq .

# Expected output:
# {
#   "chain_id": "audit-main",
#   "total_events": 12345678,
#   "first_event": { "timestamp": "2024-01-01T00:00:00Z", "hash": "abc123..." },
#   "last_event": { "timestamp": "2026-07-19T09:30:00Z", "hash": "xyz789..." },
#   "integrity": "VERIFIED",
#   "gaps": 0,
#   "verification_time_ms": 4500
# }
```

#### Date-Range Verification

```bash
# Verify a specific date range (for regulatory inspection)
grpcurl -plaintext -d '{
  "chain_id": "audit-main",
  "start_time": "2026-07-01T00:00:00Z",
  "end_time": "2026-07-19T23:59:59Z"
}' localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChainRange | jq .
```

#### Single Event Verification

```bash
# Verify integrity of a specific event
grpcurl -plaintext -d '{"event_id": "EVT-12345678"}' \
  localhost:9098 chitragupta.v1.ChitraguptaService/VerifyEvent | jq .
```

### Hash Chain Breach — Recovery

**Symptoms:** `VerifyHashChain` returns `integrity: BREACH` or gaps detected.

```bash
# 1. Locate the breach point
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/FindChainBreach | jq .

# Output identifies:
# - First mismatched event ID
# - Expected hash vs actual hash
# - Timestamp of breach

# 2. Check for storage corruption
grpcurl -plaintext -d '{"event_id": "EVT-XXXXX"}' \
  localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageObject | jq .

# 3. If storage corruption confirmed:
#    a. Mark affected range for investigation
grpcurl -plaintext -d '{
  "chain_id": "audit-main",
  "start_event": "EVT-XXXXX",
  "end_event": "EVT-YYYYY",
  "reason": "Storage corruption detected",
  "investigator": "compliance@company.com"
}' localhost:9098 chitragupta.v1.ChitraguptaService/MarkBreachRange

#    b. Rebuild chain from backup
grpcurl -plaintext -d '{
  "chain_id": "audit-main",
  "start_event": "EVT-XXXXX",
  "end_event": "EVT-YYYYY",
  "source": "BACKUP"
}' localhost:9098 chitragupta.v1.ChitraguptaService/RebuildChainRange

# 4. Verify rebuilt chain
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChain | jq .
```

## Audit Export Procedures

### Export Formats

| Format | Purpose | Regulatory Requirement |
|--------|---------|----------------------|
| JSON | API consumption, analysis | SEBI electronic submission |
| CSV | Spreadsheet analysis | Internal review |
| PDF (Signed) | Regulatory submission | SEBI hard-copy archive |
| SQL Dump | Database restore | Internal backup |

### Standard Export

```bash
# Export order audit trail (SEBI format)
grpcurl -plaintext -d '{
  "format": "JSON",
  "date_range": {
    "start": "2026-07-01T00:00:00+05:30",
    "end": "2026-07-19T23:59:59+05:30"
  },
  "filters": {
    "event_types": ["ORDER_NEW", "ORDER_MODIFY", "ORDER_CANCEL", "ORDER_FILL"],
    "accounts": ["ACCT-001", "ACCT-002"]
  },
  "output_path": "/exports/sebi-audit-2026-07.json"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ExportAuditLog

# Export trade log
grpcurl -plaintext -d '{
  "format": "CSV",
  "date_range": {
    "start": "2026-07-19T09:00:00+05:30",
    "end": "2026-07-19T15:30:00+05:30"
  },
  "filters": {
    "event_types": ["TRADE_EXECUTION"]
  },
  "output_path": "/exports/trades-2026-07-19.csv"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ExportAuditLog

# Export with hash chain proof
grpcurl -plaintext -d '{
  "format": "JSON",
  "date_range": {
    "start": "2026-07-01T00:00:00+05:30",
    "end": "2026-07-15T23:59:59+05:30"
  },
  "include_hash_proof": true,
  "output_path": "/exports/sebi-audit-with-proof.json"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ExportAuditLog
```

### Regulatory Submission Export

```bash
# SEBI-prescribed format for algorithmic trading audit
grpcurl -plaintext -d '{
  "format": "PDF",
  "preset": "SEBI_ALGO_AUDIT",
  "date": "2026-07-19",
  "include_sections": [
    "order_log",
    "trade_log",
    "risk_checks",
    "kill_switch_log",
    "circuit_breaker_log",
    "system_health_log",
    "access_log"
  ],
  "sign": true,
  "signer": "compliance-officer@company.com",
  "output_path": "/exports/sebi-daily-audit-2026-07-19.pdf"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ExportRegulatoryReport
```

### Export Verification

```bash
# Verify an exported file's integrity
grpcurl -plaintext -d '{
  "export_path": "/exports/sebi-audit-2026-07.json",
  "verify_hash_chain": true
}' localhost:9098 chitragupta.v1.ChitraguptaService/VerifyExport

# Expected output:
# {
#   "export_path": "/exports/sebi-audit-2026-07.json",
#   "record_count": 150000,
#   "hash_chain_verified": true,
#   "no_gaps": true,
#   "signature_valid": true
# }
```

## SEBI Compliance Checks

### Automated Compliance Verification

```bash
# Run full SEBI compliance check suite
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/RunComplianceCheck | jq .

# Check specific SEBI requirements
grpcurl -plaintext -d '{"regulation": "SEBI_ALGO_TRADING_2021"}' \
  localhost:9098 chitragupta.v1.ChitraguptaService/CheckRegulation | jq .
```

### SEBI Regulatory Requirements Checklist

| Requirement ID | Description | Check |
|---------------|-------------|-------|
| SEBI-AT-001 | All orders must be tagged with algo/non-algo flag | Auto-verified |
| SEBI-AT-002 | Order-to-trade audit trail (end-to-end) | Hash chain verified |
| SEBI-AT-003 | Risk controls logged per order | Vega integration |
| SEBI-AT-004 | Kill-switch logs with timestamps | Rakshak integration |
| SEBI-AT-005 | System health logs retained for 5 years | WORM storage |
| SEBI-AT-006 | Access logs with user identification | IAM audit |
| SEBI-AT-007 | Annual system audit by CISA/CISSP | Manual |
| SEBI-AT-008 | Exchange-approved algorithms only | Config check |
| SEBI-AT-009 | Latency measurement and logging | Surya integration |
| SEBI-AT-010 | Order placement without manual intervention proof | Algo tag audit |

### Compliance Dashboard

```bash
# Daily compliance summary
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetDailyComplianceSummary | jq .

# Compliance gaps (items needing attention)
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetComplianceGaps | jq .

# Generate compliance certificate
grpcurl -plaintext -d '{
  "date": "2026-07-19",
  "sign": true,
  "signer": "compliance-officer@company.com"
}' localhost:9098 chitragupta.v1.ChitraguptaService/GenerateComplianceCertificate
```

### Handling Compliance Failures

```bash
# 1. Identify failing checks
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetComplianceGaps | jq .

# 2. Investigate root cause
# - Missing audit events? Check ingestion pipeline
# - Missing required fields? Check upstream engine configuration
# - Missing signatures? Check signer certificate validity

# 3. Remediate
# - Backfill missing events (if from upstream)
# - Update engine configs to include required fields
# - Renew signer certificates

# 4. Re-run compliance check
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/RunComplianceCheck | jq .
```

## WORM Storage Issues

### WORM Storage Architecture

```
Chitragupta Engine
    ↓
WORM Storage Layer
    ├── Primary: AWS S3 Object Lock (Compliance Mode)
    ├── Secondary: MinIO (Retention Mode)
    └── Backup: Tape archive (off-site)
```

### Storage Health Monitoring

```bash
# Storage status
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageStatus | jq .

# Capacity details
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageCapacity | jq .

# Data retention compliance
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetRetentionStatus | jq .
```

### Storage Alert Thresholds

| Metric | Warning | Critical |
|--------|---------|----------|
| Storage capacity (WORM) | > 70% | > 85% |
| WORM write failures | > 0 | > 10/min |
| Retention policy violations | > 0 | Any |
| Replication lag (secondary) | > 1 hour | > 4 hours |
| Backup age (last successful) | > 24 hours | > 72 hours |

### Common WORM Issues

#### Issue 1: WORM Write Failure

```bash
# Check storage endpoint
aws s3api head-bucket --bucket chitragupta-worm-archive --region ap-south-1

# Check IAM permissions
aws iam get-role --role-name chitragupta-worm-writer

# Check bucket Object Lock configuration
aws s3api get-object-lock-configuration --bucket chitragupta-worm-archive

# Resolution:
# 1. Verify AWS credentials are valid
# 2. Verify bucket exists and Object Lock is enabled
# 3. Check network connectivity to S3 endpoint
# 4. Switch to secondary storage if primary is unreachable
grpcurl -plaintext -d '{
  "storage": "SECONDARY",
  "reason": "Primary WORM storage unreachable"
}' localhost:9098 chitragupta.v1.ChitraguptaService/SwitchStorage
```

#### Issue 2: Retention Period Configuration

```bash
# Current retention settings
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetRetentionConfig | jq .

# Update retention periods
grpcurl -plaintext -d '{
  "order_logs_days": 3650,        # 10 years (SEBI requirement)
  "trade_logs_days": 3650,
  "system_health_days": 1825,     # 5 years
  "access_logs_days": 1825,
  "compliance_reports_days": 3650
}' localhost:9098 chitragupta.v1.ChitraguptaService/UpdateRetentionConfig
```

#### Issue 3: Storage Capacity Near Limit

```bash
# 1. Check current usage
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetStorageCapacity | jq .

# 2. Archive old data per retention policy
# Data beyond retention period can be archived to cold storage
grpcurl -plaintext -d '{
  "before_date": "2021-07-19",
  "archive_target": "GLACIER",
  "verify_before_delete": true
}' localhost:9098 chitragupta.v1.ChitraguptaService/ArchiveAndPrune

# 3. Request storage expansion
# AWS S3: increase bucket size (effectively unlimited, but cost impacts)
# MinIO: expand cluster or add disks
```

## Restart Procedures

### Graceful Restart

```bash
# 1. Verify no active exports or compliance checks
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetActiveOperations | jq .

# 2. Flush write buffer to WORM storage
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/FlushBuffers

# 3. Stop ingestion
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/PauseIngestion

# 4. Stop Chitragupta
systemctl stop chitragupta-audit

# 5. Start Chitragupta
systemctl start chitragupta-audit

# 6. Resume ingestion
sleep 5
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/ResumeIngestion

# 7. Verify hash chain intact
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChain | jq .
```

### Hard Restart

```bash
systemctl stop chitragupta-audit
sleep 5
systemctl start chitragupta-audit
sleep 10

# Verify
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/Health
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/VerifyHashChain | jq .
```

## Audit Event Ingestion Monitoring

```bash
# Check ingestion pipeline health
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetIngestionStatus | jq .

# Event backlog
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetIngestionBacklog | jq .

# Dropped events (critical — indicates potential compliance gap)
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/GetDroppedEvents | jq .

# Replay dropped events
grpcurl -plaintext -d '{
  "start_time": "2026-07-19T09:00:00Z",
  "end_time": "2026-07-19T10:00:00Z"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ReplayEvents
```

## Common Issues

### Issue 1: Hash Chain Mismatch After Engine Restart

```bash
# Typical cause: Events buffered in memory but not flushed before crash
# Resolution:
grpcurl -plaintext localhost:9098 chitragupta.v1.ChitraguptaService/FindChainBreach | jq .
grpcurl -plaintext -d '{"event_id": "LAST_KNOWN_GOOD"}' \
  localhost:9098 chitragupta.v1.ChitraguptaService/RebuildFromLastGood | jq .
```

### Issue 2: Compliance Report Generation Timeout

```bash
# Large date ranges can timeout
# Use chunked export
grpcurl -plaintext -d '{
  "format": "JSON",
  "date_chunks": [
    {"start": "2026-07-01", "end": "2026-07-10"},
    {"start": "2026-07-11", "end": "2026-07-19"}
  ],
  "output_path_pattern": "/exports/sebi-audit-chunk-{index}.json"
}' localhost:9098 chitragupta.v1.ChitraguptaService/ExportAuditLogChunked
```

### Issue 3: WORM Storage Certificate Expiry

```bash
# Check certificate for signed WORM objects
openssl x509 -in /etc/algoiq/chitragupta/certs/signing-cert.pem -noout -dates

# Renew if expired
# Follow Certificate Renewal SOP
# Update Chitragupta config with new cert path
systemctl reload chitragupta-audit
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Hash chain integrity breached | Sev 1 | Page security + compliance; begin forensic investigation |
| WORM storage write failures | Sev 1 | Switch to secondary; investigate primary immediately |
| Compliance check failures (SEBI-critical) | Sev 1 | Notify compliance officer within 1 hour |
| Event ingestion stopped | Sev 1 | Page immediately; compliance gap risk |
| Event ingestion latency > 5 minutes | Sev 2 | Investigate within 15 minutes |
| Storage capacity > 85% | Sev 2 | Expand or archive within 4 hours |
| Compliance report generation failure | Sev 3 | Fix within 24 hours |

## Regulatory Contacts

| Entity | Contact | Purpose |
|--------|---------|---------|
| SEBI Technical Committee | sebi-tech@sebi.gov.in | Regulatory queries, audit submissions |
| NSE Surveillance | surveillance@nse.co.in | Exchange-side audit requests |
| BSE Inspection | inspection@bseindia.com | Exchange-side audit requests |
| External Auditor (CISA) | auditor@auditfirm.com | Annual system audit |

## Related Documentation

- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [IncidentResponse.md](IncidentResponse.md) — Incident Response SOP
- [SOP.md](SOP.md) — Standard Operating Procedures
- [../10_Security/](../10_Security/) — Security & Compliance Documentation
