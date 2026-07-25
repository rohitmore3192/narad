# Chitragupta Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Chitragupta is the Audit Engine — immutable event recording with hash chaining, WORM archiving, and regulatory compliance.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9099), Kafka consumer
- **Storage:** PostgreSQL (hot), WORM S3 (cold)

## Audit Categories (SEBI mandated)
| Category | Events | Retention |
|----------|--------|-----------|
| Order Events | New, Modify, Cancel, Fill | 7 years |
| Trade Events | Execution, Allocation | 7 years |
| User Actions | Login, Role Change, Config Change | 7 years |
| System Events | Start, Stop, Error, Health | 5 years |
| Security Events | Auth Fail, Permission Denied, Token Revoke | 7 years |
| Admin Actions | User CRUD, System Config | 7 years |
| API Access | All API calls with IP, User, Timestamp | 5 years |

## Hash Chaining
```
Event[N] → SHA-256(Event[N] + PrevHash) → PrevHash for Event[N+1]
Any tampering → chain breaks → alert
```

## WORM Archiving
- Hot storage: PostgreSQL, 30 days
- Warm storage: S3 Standard, 1 year
- Cold storage: S3 Glacier, 7 years
- WORM lock: Object Lock (Compliance mode)

## API
| Method | Endpoint | Description |
|--------|----------|-------------|
| `RecordEvent` | gRPC unary | Record audit event |
| `QueryAudit` | gRPC unary | Search audit trail |
| `VerifyChain` | gRPC unary | Validate hash chain integrity |
| `Export` | gRPC unary | Export audit data (CSV/JSON) |
| `Health` | gRPC unary | Engine health |

## Compliance
- SEBI Technical Advisory Committee guidelines
- ISO 27001 audit logging requirements
- GDPR data retention policies
- SOC 2 Type II compliance
