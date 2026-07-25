# Narad Runbook — Surya Execution Engine

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Trading Ops

## Overview

Surya is the P0 Execution Engine responsible for order routing, FIX session management, and trade execution. This runbook covers operational procedures, health checks, and incident response for Surya.

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go / C++ |
| Port | 9092 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/surya/` |
| SLA | 99.99% uptime |
| Latency SLA | < 1ms order acknowledgment |

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/Health

# REST health endpoint
curl -s http://localhost:9092/health | jq .

# Process check
systemctl status surya-execution
```

### Deep Health Diagnostics

```bash
# Check all FIX sessions
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ListFixSessions

# Check active order book depth
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetOrderBookSummary

# Check queue depth (pending orders)
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetQueueDepth

# Check last N order latencies
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetLatencyStats
```

### Health Check Script (Automated)

```bash
#!/bin/bash
# surya-health-check.sh

SURYA_PORT=9092
ALERT_EMAIL="trading-ops@company.com"
REPORT="/tmp/surya-health-$(date +%Y%m%d-%H%M).txt"

echo "=== Surya Health Check: $(date) ===" | tee "$REPORT"

# 1. Process
echo -n "Process: " | tee -a "$REPORT"
if systemctl is-active --quiet surya-execution; then
    echo "RUNNING" | tee -a "$REPORT"
else
    echo "DOWN — CRITICAL" | tee -a "$REPORT"
    mail -s "CRITICAL: Surya Process Down" "$ALERT_EMAIL" < "$REPORT"
    exit 1
fi

# 2. gRPC endpoint
echo -n "gRPC: " | tee -a "$REPORT"
if grpcurl -plaintext localhost:$SURYA_PORT list 2>/dev/null | grep -q "SuryaService"; then
    echo "RESPONDING" | tee -a "$REPORT"
else
    echo "UNREACHABLE" | tee -a "$REPORT"
fi

# 3. Queue depth
QUEUE=$(grpcurl -plaintext localhost:$SURYA_PORT surya.v1.SuryaService/GetQueueDepth 2>/dev/null | jq -r '.pending_orders')
echo "Pending orders: $QUEUE" | tee -a "$REPORT"
if [ "$QUEUE" -gt 500 ]; then
    echo "WARNING: Order queue depth > 500" | tee -a "$REPORT"
fi

# 4. FIX sessions
echo "FIX Sessions:" | tee -a "$REPORT"
grpcurl -plaintext localhost:$SURYA_PORT surya.v1.SuryaService/ListFixSessions 2>/dev/null | \
  jq -r '.sessions[] | "\(.session_id): \(.status)"' | tee -a "$REPORT"

# 5. Latency (p99)
LATENCY=$(grpcurl -plaintext localhost:$SURYA_PORT surya.v1.SuryaService/GetLatencyStats 2>/dev/null | jq -r '.p99_ms')
echo "Order ack latency p99: ${LATENCY}ms" | tee -a "$REPORT"
if [ "$(echo "$LATENCY > 5" | bc -l 2>/dev/null || echo 0)" -eq 1 ]; then
    echo "WARNING: p99 latency > 5ms" | tee -a "$REPORT"
fi
```

## Restart Procedures

### Graceful Restart (Trading Hours — Emergency Only)

```bash
# 1. Confirm no active parent orders in flight
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetOrderBookSummary | jq '.active_parent_orders'

# 2. Pause new order acceptance
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/PauseOrderAcceptance

# 3. Wait for in-flight orders to settle (timeout: 30s)
for i in $(seq 1 30); do
  ACTIVE=$(grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetQueueDepth | jq -r '.inflight')
  if [ "$ACTIVE" -eq 0 ]; then break; fi
  sleep 1
done

# 4. Graceful stop
systemctl stop surya-execution

# 5. Verify no orphaned child orders on exchange
# Check OMS/EMS GUI for any orphaned orders at exchange

# 6. Start Surya
systemctl start surya-execution

# 7. Wait for FIX session logons
sleep 10
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ListFixSessions | jq '.sessions[] | select(.status != "CONNECTED")'

# 8. Resume order acceptance
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ResumeOrderAcceptance
```

### Hard Restart (Non-Trading Hours)

```bash
systemctl stop surya-execution
sleep 5
systemctl start surya-execution
sleep 5
systemctl status surya-execution

# Verify all FIX sessions logged on
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ListFixSessions | \
  jq '.sessions[] | {id: .session_id, status: .status}'
```

## Order Flow Monitoring

### Order Lifecycle States

```
NEW → PENDING_RISK → RISK_APPROVED → PENDING_SENT → SENT → ACKNOWLEDGED
                                                                  ↓
           REJECTED ← PENDING_RISK ←─┐               PARTIALLY_FILLED
                                     │                      ↓
                              RISK_REJECTED              FILLED
```

### Monitoring Commands

```bash
# Real-time order flow tail
tail -f /var/log/algoiq/surya/order-flow.log | jq 'select(.event == "ORDER_ACK" or .event == "FILL")'

# Stuck order detection (orders in SENT state > 5s)
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetStuckOrders | jq .

# Order rejection rate (last 5 minutes)
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetRejectionStats | jq .

# Order throughput (orders/sec)
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetThroughput | jq .
```

### Alert Thresholds

| Metric | Warning | Critical |
|--------|---------|----------|
| Order queue depth | > 200 | > 500 |
| Order ack latency (p99) | > 3ms | > 10ms |
| Order rejection rate | > 1% | > 5% |
| FIX session disconnected | Any | > 2 |
| Unacknowledged orders | > 10 | > 50 |
| Stuck orders (>5s in SENT) | > 0 | > 5 |

## FIX Session Recovery

### FIX Session Architecture

```
AlgoIQ Strategy → Surya Engine → FIX Engine → Exchange
                                  ├── Session: NSE-CM (Cash Market)
                                  ├── Session: NSE-FO (Futures & Options)
                                  ├── Session: BSE-CM
                                  └── Session: MCX
```

### Session States

| State | Description | Action Required |
|-------|-------------|----------------|
| `CONNECTED` | Logged on, sequence numbers matched | None |
| `CONNECTING` | TCP connected, waiting for Logon | Wait (transient) |
| `DISCONNECTED` | No TCP connection | Investigate immediately |
| `LOGOUT_SENT` | Graceful logout in progress | Wait for reconnect |
| `SEQ_RESET` | Sequence number reset needed | Manual intervention |
| `SESSION_LOCKED` | Exchange locked session | Call exchange |

### Session Recovery Procedures

#### Standard Reconnect

```bash
# Force logon for a specific session
grpcurl -plaintext -d '{"session_id": "NSE-CM-PRIMARY"}' \
  localhost:9092 surya.v1.SuryaService/ForceSessionLogon

# Reconnect all disconnected sessions
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ReconnectAllSessions
```

#### Sequence Number Reset

```bash
# 1. Verify current sequence numbers
grpcurl -plaintext -d '{"session_id": "NSE-CM-PRIMARY"}' \
  localhost:9092 surya.v1.SuryaService/GetSequenceNumbers

# 2. Compare with exchange expected numbers
# If mismatch detected:

# 3. Request sequence reset (exchange approval required)
grpcurl -plaintext -d '{
  "session_id": "NSE-CM-PRIMARY",
  "reset_type": "MANUAL",
  "expected_next_sender_seq": 0,
  "expected_next_target_seq": 0,
  "reason": "Sequence mismatch after network outage"
}' localhost:9092 surya.v1.SuryaService/ResetSessionSequence
```

#### Complete Session Rebuild

```bash
# When session state is unrecoverable:
# 1. Logout and disable session
grpcurl -plaintext -d '{"session_id": "NSE-CM-PRIMARY", "action": "DISABLE"}' \
  localhost:9092 surya.v1.SuryaService/ManageSession

# 2. Clear persistent storage for session
rm -f /var/lib/surya/sessions/NSE-CM-PRIMARY/*.seq
rm -f /var/lib/surya/sessions/NSE-CM-PRIMARY/*.store

# 3. Re-enable session (will trigger fresh logon with seq reset)
grpcurl -plaintext -d '{"session_id": "NSE-CM-PRIMARY", "action": "ENABLE"}' \
  localhost:9092 surya.v1.SuryaService/ManageSession

# 4. Monitor logon
journalctl -u surya-execution -f | grep "NSE-CM-PRIMARY"
```

## Common Issues

### Issue 1: Stuck Orders

**Symptoms:** Orders remain in `SENT` state > 5 seconds with no acknowledgment.

**Diagnosis:**

```bash
# List stuck orders
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetStuckOrders | jq .

# Check FIX session status
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ListFixSessions | \
  jq '.sessions[] | select(.status != "CONNECTED")'

# Check exchange connectivity
tail -50 /var/log/algoiq/surya/fix-session.log | grep -E "ERROR|WARN|TIMEOUT"
```

**Resolution:**

```bash
# 1. If FIX session is connected but no ack, resend orders
grpcurl -plaintext -d '{"order_ids": ["ORD-001", "ORD-002"]}' \
  localhost:9092 surya.v1.SuryaService/ResendOrders

# 2. If FIX session is down, recover session first, then resend
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ReconnectAllSessions
sleep 5
grpcurl -plaintext -d '{"order_ids": ["ORD-001", "ORD-002"]}' \
  localhost:9092 surya.v1.SuryaService/ResendOrders

# 3. Cancel stuck orders if resend fails
grpcurl -plaintext -d '{"order_ids": ["ORD-001", "ORD-002"], "reason": "Stuck order"}' \
  localhost:9092 surya.v1.SuryaService/CancelOrders
```

### Issue 2: FIX Connection Drops

**Symptoms:** FIX session shows `DISCONNECTED`, orders queued but not sent.

**Diagnosis:**

```bash
# Check network to exchange
ping -c 5 <exchange-fix-ip>
telnet <exchange-fix-ip> <fix-port>

# Check FIX engine logs
journalctl -u surya-execution -n 200 | grep -A5 "Session.*disconnect"

# Check for exchange-side circuit breaker
curl -s "https://<exchange-api>/market-status" | jq .
```

**Resolution:**

```bash
# 1. Network issue — verify route and firewall
traceroute <exchange-fix-ip>
iptables -L -n | grep <exchange-fix-ip>

# 2. Exchange circuit breaker — wait for exchange to resume
# Monitor exchange status page

# 3. FIX engine crash — restart FIX engine component
systemctl restart surya-fix-engine

# 4. Full recovery
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ReconnectAllSessions
```

### Issue 3: Order Rejection Spike

**Symptoms:** Order rejection rate exceeding 5%.

**Diagnosis:**

```bash
# Check rejection reasons by category
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetRejectionStats | jq '.by_reason'

# Common rejection codes:
# Rej-1: Invalid price (check price band)
# Rej-2: Invalid quantity (check lot size)
# Rej-3: Position limit exceeded (check risk limits)
# Rej-4: Exchange circuit breaker active

# Check recent rejected orders
tail -200 /var/log/algoiq/surya/rejections.log | jq .
```

**Resolution:**

| Rejection Code | Cause | Action |
|---------------|-------|--------|
| Price out of band | Price outside exchange price band | Check strategy price logic |
| Invalid lot size | Order qty not in multiples | Adjust order quantity |
| Position limit | Risk limit breached | Check Vega risk engine limits |
| Circuit breaker | Exchange halted | Wait for exchange to resume |
| RMS block | Admin block active | Check RMS configuration |

### Issue 4: High Latency

**Symptoms:** Order acknowledgment latency exceeding SLA.

**Diagnosis:**

```bash
# Check end-to-end latency breakdown
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/GetLatencyBreakdown | jq .

# Check system resources
top -p $(pgrep surya-execution)
free -h
iostat -x 1 5

# Check GC pauses (Go runtime)
curl -s http://localhost:9092/debug/vars | jq '.memstats.PauseNs'
```

**Resolution:**

```bash
# 1. CPU bound — check for infinite loop or excessive computation
#    Restart if necessary during non-trading hours

# 2. Memory pressure — increase heap or reduce caching
#    Edit /etc/algoiq/surya/config.yaml
#    max_cache_orders: 10000  # reduce from default
#    systemctl restart surya-execution

# 3. Network latency to exchange
#    Check with network team; consider redundant network path

# 4. FIX engine queue buildup
#    Scale FIX engine threads:
#    fix_engine_threads: 8  # increase from default 4
#    systemctl restart surya-execution
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Surya process down | Sev 1 | Page trading ops immediately; halt all algo strategies |
| All FIX sessions disconnected | Sev 1 | Page trading ops + exchange support |
| Single FIX session down | Sev 2 | Investigate within 5 minutes; switch to backup session |
| Stuck orders detected | Sev 2 | Investigate within 2 minutes; cancel if unresponsive |
| Order rejection > 5% | Sev 2 | Investigate within 5 minutes; pause strategies if needed |
| Latency > 10ms (p99) | Sev 3 | Investigate during next maintenance window |

## Emergency Contacts

| Role | Contact | When |
|------|---------|------|
| Trading Operations Lead | ops-lead@company.com / +91-XXXX-XXXXXX | Sev 1/2 |
| Exchange Technical Support | exchange-tech@nse.co.in / +91-XXXX-XXXXXX | FIX session issues |
| Surya Dev Lead | surya-dev@company.com | Escalated incidents |
| Vega Risk Ops | vega-ops@company.com | Risk-related order issues |

## Related Documentation

- [RB_Vega.md](RB_Vega.md) — Vega Risk Engine
- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [IncidentResponse.md](IncidentResponse.md) — Incident Response SOP
- [Troubleshooting.md](Troubleshooting.md) — General Troubleshooting
