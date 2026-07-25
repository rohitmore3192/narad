# Narad Runbook — Engine Operations

> **Status:** Approved | **Version:** 1.0

## Overview

This runbook covers operational procedures for the 10 AlgoIQ engines that Narad manages. Each engine has specific health checks, restart procedures, and monitoring thresholds.

## Ganesh — Analytics Engine

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Python/Go |
| Port | 9090 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/ganesh/` |

**Restart:** `systemctl restart ganesh-engine`
**Verify:** `grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/Health`

## Lakshmi — Data Engine

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go |
| Port | 9091 (gRPC) |
| DB Size | Monitor if > 80% disk |
| Cache | Redis hit rate > 95% |

**Restart:** `systemctl restart lakshmi-engine`
**Verify:** Check data ingestion rate in Grafana

## Surya — Execution Engine

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go/C++ |
| Port | 9092 (gRPC) |
| SLA | 99.99% uptime |
| Latency | < 1ms order ack |

**Critical Alert:** ANY order processing delay.

## Vega — Risk Engine

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go |
| Port | 9093 (gRPC) |

**Kill Switch:** `POST /api/v1/vega/kill-switch` (immediate halt of all trading)

## Common Engine Procedures

### Health Check All Engines
```bash
for port in 9090 9091 9092 9093 9094 9095 9096 9097 9098 9099; do
  grpcurl -plaintext localhost:$port list 2>/dev/null && echo ":$port OK" || echo ":$port DOWN"
done
```

### Restart All Engines (Maintenance Window)
```bash
systemctl stop ganesh lakshmi surya vega kavach suchak garuda rakshak manthan chitragupta
sleep 5
systemctl start ganesh lakshmi surya vega kavach suchak garuda rakshak manthan chitragupta
```

### Check Engine Logs
```bash
journalctl -u ganesh-engine -n 100 --no-pager
journalctl -u surya-engine -n 100 --no-pager
```
