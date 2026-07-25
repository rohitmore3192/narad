# Narad Runbook — Garuda Gateway

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Network Ops / Trading Ops

## Overview

Garuda is the P0 Gateway Engine responsible for protocol translation, rate limiting, circuit breaking, and traffic management for all external exchange and vendor connections. This runbook covers operational procedures for rate limiter tuning, protocol error recovery, and circuit breaker management.

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go |
| Port | 9097 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/garuda/` |
| Protocols | FIX 4.4, HTTP/REST, WebSocket, gRPC, Native Exchange APIs |
| SLA | 99.99% uptime |

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/Health

# REST health endpoint
curl -s http://localhost:9097/health | jq .

# Process check
systemctl status garuda-gateway

# Check active connections
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetConnectionStats | jq .
```

### Deep Health Diagnostics

```bash
# All upstream connections
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/ListUpstreams | jq .

# Rate limiter status per upstream
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRateLimiterStatus | jq .

# Circuit breaker status per upstream
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerStatus | jq .

# Protocol translation stats
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetTranslationStats | jq .

# Active routing table
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRoutingTable | jq .
```

## Rate Limiting Issues

### Rate Limiter Architecture

```
Client → [Rate Limiter] → Garuda Gateway → Upstream (Exchange/Vendor)

Limiter Types:
├── Token Bucket: Per-connection rate limits
├── Leaky Bucket: Request smoothing
├── Sliding Window: Burst detection
└── Concurrency Limiter: Max in-flight requests
```

### Rate Limit Diagnostics

```bash
# Current rate limit configuration
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRateLimiterConfig | jq .

# Rate limit hits (last 5 minutes)
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRateLimitHits | jq .

# Throttled connections
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetThrottledConnections | jq .

# Check if rate limit triggered by specific client
tail -200 /var/log/algoiq/garuda/rate-limiter.log | grep "THROTTLED\|BLOCKED"
```

### Common Rate Limiting Scenarios

#### Scenario 1: Legitimate Traffic Being Throttled

```bash
# 1. Identify the throttled upstream
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetThrottledConnections | jq .

# 2. Check current limits
grpcurl -plaintext -d '{"upstream": "NSE-FIX"}' \
  localhost:9097 garuda.v1.GarudaService/GetRateLimiterConfig | jq .

# 3. Increase rate limit (with approval)
grpcurl -plaintext -d '{
  "upstream": "NSE-FIX",
  "rate_limit": {
    "requests_per_second": 200,     # increase from 100
    "burst_size": 50,               # increase from 25
    "concurrency_limit": 100        # increase from 50
  },
  "reason": "Increased algo activity during market open",
  "approved_by": "network-ops@company.com"
}' localhost:9097 garuda.v1.GarudaService/UpdateRateLimiter

# 4. Verify
grpcurl -plaintext -d '{"upstream": "NSE-FIX"}' \
  localhost:9097 garuda.v1.GarudaService/GetRateLimiterConfig | jq .
```

#### Scenario 2: Exchange Rate Limiting Garuda

```bash
# 1. Check if exchange is throttling us
grpcurl -plaintext -d '{"upstream": "NSE-FIX"}' \
  localhost:9097 garuda.v1.GarudaService/GetUpstreamThrottleStatus | jq .

# 2. If exchange is throttling, reduce our outbound rate
grpcurl -plaintext -d '{
  "upstream": "NSE-FIX",
  "rate_limit": {
    "requests_per_second": 50
  },
  "reason": "Exchange rate limiting — reducing outbound to match",
  "approved_by": "network-ops@company.com"
}' localhost:9097 garuda.v1.GarudaService/UpdateRateLimiter

# 3. Enable request queuing with backpressure
grpcurl -plaintext -d '{
  "upstream": "NSE-FIX",
  "backpressure": {
    "enabled": true,
    "max_queue_size": 10000,
    "queue_strategy": "FIFO"
  }
}' localhost:9097 garuda.v1.GarudaService/ConfigureBackpressure
```

#### Scenario 3: Burst Traffic Causing Rejections

```bash
# 1. Switch to burst-tolerant algorithm
grpcurl -plaintext -d '{
  "upstream": "NSE-FIX",
  "algorithm": "SLIDING_WINDOW",
  "window_size_ms": 1000,
  "burst_multiplier": 3
}' localhost:9097 garuda.v1.GarudaService/UpdateRateLimiterAlgorithm
```

## Protocol Translation Errors

### Supported Protocol Translations

| From | To | Purpose |
|------|----|---------|
| gRPC (Internal) | FIX 4.4 (Exchange) | Order routing |
| gRPC (Internal) | REST (Exchange API) | Market data |
| gRPC (Internal) | WebSocket (Vendor) | Real-time feeds |
| FIX 4.4 (Exchange) | gRPC (Internal) | Execution reports |
| NATS (Internal) | Kafka (External) | Data pipeline |

### Diagnosing Protocol Translation Errors

```bash
# Translation error log
tail -200 /var/log/algoiq/garuda/protocol-errors.log | jq .

# Translation error rate by protocol pair
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetTranslationStats | \
  jq '.by_protocol_pair'

# Specific message trace
grpcurl -plaintext -d '{"message_id": "MSG-12345"}' \
  localhost:9097 garuda.v1.GarudaService/TraceMessage | jq .

# Schema validation failures
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetSchemaErrors | jq .
```

### Common Translation Errors

#### Error: FIX Tag Validation Failure

```bash
# Example: Required FIX tag missing or invalid type
# Log: "FIX translation error: missing required tag 38 (OrderQty)"

# Diagnosis:
grpcurl -plaintext -d '{"message_id": "MSG-12345"}' \
  localhost:9097 garuda.v1.GarudaService/TraceMessage | jq .

# Resolution:
# 1. Identify which internal service sent the malformed message
# 2. Fix the source (usually Surya or strategy engine)
# 3. Check FIX dictionary configuration
cat /etc/algoiq/garuda/fix-dictionary.yaml | grep "tag: 38"

# 4. If tag is optional but being validated as required, update dictionary
# /etc/algoiq/garuda/fix-dictionary.yaml
# - tag: 38
#   name: OrderQty
#   required: true   # verify this is correct per exchange spec
```

#### Error: Encoding Mismatch

```bash
# Log: "Unable to decode message — unknown encoding: application/x-protobuf"

# Check registered encodings
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetSupportedEncodings | jq .

# Add encoding support if needed
grpcurl -plaintext -d '{
  "encoding": "application/x-protobuf",
  "proto_file": "/etc/algoiq/garuda/protos/order.proto",
  "message_type": "OrderRequest"
}' localhost:9097 garuda.v1.GarudaService/RegisterEncoding
```

#### Error: Message Size Exceeded

```bash
# Log: "Message exceeds max size: 5242880 bytes (limit: 1048576)"

# Check max message size config
cat /etc/algoiq/garuda/config.yaml | grep max_message_size

# Increase limit if appropriate
# /etc/algoiq/garuda/config.yaml
# max_message_size: 10485760  # increase to 10MB

systemctl reload garuda-gateway
```

## Circuit Breaker Recovery

### Circuit Breaker States

```
        ┌──────────┐
        │  CLOSED  │ (Normal operation)
        └────┬─────┘
             │ errors > threshold
             ▼
        ┌──────────┐
        │   OPEN   │ (Requests blocked — fail fast)
        └────┬─────┘
             │ wait timeout elapsed
             ▼
        ┌──────────┐
        │ HALF_OPEN │ (Limited probe requests)
        └────┬─────┘
             │ probe succeeds
             ▼
        ┌──────────┐
        │  CLOSED  │ (Normal operation resumed)
        └──────────┘
```

### Circuit Breaker Diagnostics

```bash
# All circuit breaker states
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerStatus | jq .

# History of circuit breaker trips
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerHistory | jq .

# Specific upstream details
grpcurl -plaintext -d '{"upstream": "NSE-REST-API"}' \
  localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerDetails | jq .
```

### Circuit Breaker Tripped — Recovery

```bash
# 1. Identify the tripped circuit
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerStatus | \
  jq '.breakers[] | select(.state == "OPEN")'

# 2. Investigate root cause
# Check upstream health
curl -s https://<exchange-api>/health
# Check network
ping <exchange-host>
traceroute <exchange-host>
# Check our error logs
journalctl -u garuda-gateway -n 200 | grep "circuit.*OPEN"

# 3. If upstream is healthy (false trip), manually reset
grpcurl -plaintext -d '{
  "upstream": "NSE-REST-API",
  "action": "RESET",
  "reason": "False positive trip — upstream is healthy",
  "approved_by": "network-ops@company.com"
}' localhost:9097 garuda.v1.GarudaService/ManageCircuitBreaker

# 4. If upstream is degraded, wait for recovery
#    Circuit breaker will automatically transition to HALF_OPEN
#    Check auto-recovery settings:
grpcurl -plaintext -d '{"upstream": "NSE-REST-API"}' \
  localhost:9097 garuda.v1.GarudaService/GetCircuitBreakerDetails | \
  jq '.config.half_open_max_requests, .config.open_timeout_ms'

# 5. Adjust threshold if false trips are frequent
grpcurl -plaintext -d '{
  "upstream": "NSE-REST-API",
  "config": {
    "error_threshold_percent": 50,     # increase from 30%
    "min_requests_before_trip": 20,     # increase from 10
    "open_timeout_ms": 30000,           # reduce from 60000
    "half_open_max_requests": 5         # increase from 3
  },
  "reason": "Tuning for known intermittent exchange slowness",
  "approved_by": "network-ops@company.com"
}' localhost:9097 garuda.v1.GarudaService/UpdateCircuitBreaker
```

### Circuit Breaker Configuration Reference

```yaml
# /etc/algoiq/garuda/config.yaml
circuit_breakers:
  defaults:
    error_threshold_percent: 50        # % of failures to trip
    min_requests_before_trip: 10       # Min requests before evaluating
    open_timeout_ms: 60000             # Time before transitioning to half-open
    half_open_max_requests: 3          # Max probe requests in half-open
    sliding_window_size_ms: 30000      # Evaluation window duration
    success_threshold: 3               # Consecutive successes to close

  upstreams:
    NSE-FIX:
      error_threshold_percent: 30      # More sensitive — FIX sessions critical
      open_timeout_ms: 15000           # Faster recovery attempt
    NSE-REST-API:
      error_threshold_percent: 50
      open_timeout_ms: 60000
    BLOOMBERG-WS:
      error_threshold_percent: 40
      open_timeout_ms: 30000
```

## Routing Table Updates

### Routing Architecture

```
Internal Request → Garuda Gateway
    ├── Symbol Routing (by instrument type)
    │   ├── Equity Cash → NSE-CM / BSE-CM
    │   ├── F&O          → NSE-FO
    │   └── Commodity    → MCX
    ├── Protocol Routing (by connection type)
    │   ├── Orders      → FIX Session
    │   ├── Market Data → REST / WebSocket
    │   └── Analytics   → gRPC
    └── Priority Routing (by account/tier)
        ├── Tier-1 → Primary upstream
        └── Tier-2 → Secondary (fallback)
```

### Updating Routing Rules

```bash
# View current routing table
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRoutingTable | jq .

# Add a new route
grpcurl -plaintext -d '{
  "route": {
    "name": "NSE-FO-ORDER",
    "match": {
      "segment": "FUTURES_AND_OPTIONS",
      "message_type": "NEW_ORDER_SINGLE"
    },
    "target": {
      "upstream": "NSE-FO-FIX-PRIMARY",
      "fallback": "NSE-FO-FIX-SECONDARY"
    },
    "priority": 100
  }
}' localhost:9097 garuda.v1.GarudaService/AddRoute

# Update existing route
grpcurl -plaintext -d '{
  "route_name": "NSE-FO-ORDER",
  "update": {
    "target": {
      "upstream": "NSE-FO-FIX-TERTIARY",
      "fallback": "NSE-FO-FIX-PRIMARY"
    }
  },
  "reason": "Primary FIX session maintenance — routing to tertiary"
}' localhost:9097 garuda.v1.GarudaService/UpdateRoute

# Remove a route
grpcurl -plaintext -d '{
  "route_name": "DEPRECATED-ROUTE",
  "reason": "Old exchange segment decommissioned"
}' localhost:9097 garuda.v1.GarudaService/RemoveRoute

# Reload routing table from config file
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/ReloadRoutingTable
```

### Failover / Fallback Testing

```bash
# Simulate primary upstream failure
grpcurl -plaintext -d '{
  "upstream": "NSE-FO-FIX-PRIMARY",
  "action": "SIMULATE_FAILURE"
}' localhost:9097 garuda.v1.GarudaService/ManageUpstream

# Verify traffic routed to fallback
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetRoutingStats | jq .

# Restore primary
grpcurl -plaintext -d '{
  "upstream": "NSE-FO-FIX-PRIMARY",
  "action": "RESTORE"
}' localhost:9097 garuda.v1.GarudaService/ManageUpstream
```

## Restart Procedures

### Graceful Restart

```bash
# 1. Verify no critical in-flight transactions
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetInFlightMessages | jq .

# 2. Drain incoming requests (stop accepting new)
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/DrainIncoming

# 3. Wait for in-flight messages to complete (timeout: 30s)
for i in $(seq 1 30); do
  INFLIGHT=$(grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetInFlightMessages | jq '.count')
  if [ "$INFLIGHT" -eq 0 ]; then break; fi
  sleep 1
done

# 4. Stop Garuda
systemctl stop garuda-gateway

# 5. Start Garuda
systemctl start garuda-gateway

# 6. Verify upstream connections re-established
sleep 10
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/ListUpstreams | \
  jq '.upstreams[] | {name: .name, status: .connection_status}'
```

### Hard Restart

```bash
systemctl stop garuda-gateway
sleep 5
systemctl start garuda-gateway
sleep 10

# Verify all upstreams connected
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/ListUpstreams | \
  jq '[.upstreams[] | select(.connection_status != "CONNECTED")] | length'
# Expected: 0
```

## Common Issues

### Issue 1: Connection Pool Exhaustion

**Symptoms:** New connection attempts failing, upstream connection errors.

```bash
# Check connection pool stats
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetConnectionPoolStats | jq .

# Increase pool size
cat /etc/algoiq/garuda/config.yaml | grep pool_size

# Edit /etc/algoiq/garuda/config.yaml
# upstreams:
#   NSE-FIX:
#     connection_pool:
#       min_idle: 5
#       max_active: 50    # increase from 25
#       max_idle_timeout_ms: 300000

systemctl reload garuda-gateway
```

### Issue 2: TLS Handshake Failures with Upstream

```bash
# Check TLS errors
journalctl -u garuda-gateway -n 200 | grep "TLS\|certificate"

# Verify certificates
openssl s_client -connect <upstream-host>:<port> -showcerts

# Update certificates if expired
# /etc/algoiq/garuda/certs/
# - upstream-ca.pem
# - upstream-client.pem
# - upstream-client-key.pem

systemctl reload garuda-gateway
```

### Issue 3: Message Queue Backlog

**Symptoms:** Increasing queue depth in internal message buffers.

```bash
# Check queue depths
grpcurl -plaintext localhost:9097 garuda.v1.GarudaService/GetQueueDepths | jq .

# Increase consumer concurrency
# /etc/algoiq/garuda/config.yaml
# consumer:
#   max_goroutines: 100    # increase from 50
#   batch_size: 50         # increase from 25

systemctl reload garuda-gateway
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Garuda process down | Sev 1 | Page network ops; all external connectivity lost |
| All upstream connections down | Sev 1 | Page network ops + exchange support |
| Circuit breaker OPEN on critical upstream | Sev 2 | Investigate within 5 minutes |
| Rate limiter blocking > 10% of traffic | Sev 2 | Review limits within 15 minutes |
| Protocol translation error rate > 1% | Sev 2 | Investigate translation pipeline |
| Single non-critical upstream down | Sev 3 | Switch to fallback; investigate within 1 hour |

## Related Documentation

- [RB_Surya.md](RB_Surya.md) — Surya Execution Engine
- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [IncidentResponse.md](IncidentResponse.md) — Incident Response SOP
- [TS_Connectivity.md](../15_Troubleshooting/TS_Connectivity.md) — Connectivity Troubleshooting
