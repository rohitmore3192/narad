# Narad Admin Guide — Infrastructure Management

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / DevOps / System Administrators

## Overview

This guide covers infrastructure management for Narad Enterprise deployments including server provisioning, network configuration, storage, and scaling.

## Server Requirements

| Tier | vCPU | RAM | Disk | Purpose |
|------|------|-----|------|---------|
| NCC Control Center | 4+ | 8 GB | 50 GB SSD | Central orchestration |
| Narad Agent Node | 1+ | 256 MB | 200 MB | Server monitoring |
| Database (PG) | 2+ | 4 GB | 100 GB SSD | Primary data store |
| Redis Cache | 1+ | 2 GB | 20 GB SSD | Caching & pub/sub |
| NATS | 1+ | 1 GB | 10 GB | Message bus |

## Network Architecture

### Required Ports

| Port | Component | Direction | Protocol |
|------|-----------|-----------|----------|
| 8080 | NCC API | Inbound | HTTP/HTTPS |
| 8443 | Agent gRPC | Inbound | mTLS |
| 5432 | PostgreSQL | Inbound | TCP |
| 6379 | Redis | Inbound | TCP |
| 4222 | NATS | Inbound | TCP |
| 8222 | NATS Monitor | Inbound | HTTP |
| 5173 | Dashboard | Inbound | HTTP |

### Firewall Rules

```bash
# Windows
netsh advfirewall firewall add rule name="Narad NCC" dir=in action=allow protocol=TCP localport=8080
netsh advfirewall firewall add rule name="Narad Agent" dir=in action=allow protocol=TCP localport=8443

# Linux
ufw allow 8080/tcp
ufw allow 8443/tcp
```

## Storage

| Data Type | Storage Type | Retention | Backup |
|-----------|-------------|-----------|--------|
| Database | SSD/NVMe | Permanent | Daily pg_dump |
| Logs | SSD | 30 days | Weekly archive |
| Metrics | SSD | 90 days | None |
| Audit | WORM/S3 | 7 years | Immutable |

## Scaling

| Component | Scale Method | Max Units |
|-----------|-------------|-----------|
| NCC | Horizontal (HA) | 3 nodes |
| Agent | Per-server | 10,000 agents |
| PostgreSQL | Read replicas | 5 replicas |
| Redis | Cluster | 3 shards |
| NATS | Cluster | 3 nodes |

## High Availability

- NCC: Active-Passive with Raft consensus (3 nodes)
- Database: Streaming replication with automatic failover
- Redis: Sentinel with 3 monitors
- NATS: Clustered with Raft

## Monitoring Integrations

```yaml
metrics:
  prometheus: enabled
  grafana: optional
  alertmanager: enabled
logging:
  loki: optional
  elasticsearch: optional
tracing:
  jaeger: optional
  opentelemetry: enabled
```
