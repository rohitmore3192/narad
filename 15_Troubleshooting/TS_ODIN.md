# Narad Troubleshooting — ODIN Trading Platform

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Trading Ops / Support

## Overview

This guide covers troubleshooting for ODIN Trading Platform integration within the AlgoIQ ecosystem. ODIN is a widely-used trading terminal in Indian markets providing order management, risk management, and exchange connectivity.

## ODIN Integration Architecture

```
AlgoIQ Strategy Engine
    ↓
Surya Execution Engine
    ↓
Garuda Gateway (Protocol Translation)
    ↓
ODIN API / ODIN FIX Bridge
    ↓
ODIN Trading Platform
    ↓
Exchange (NSE / BSE / MCX)
```

## Issue 1: FIX Session Connectivity

**Severity:** Critical | **Error Code:** ODIN-FIX-001

**Symptoms:**
- ODIN FIX session shows `DISCONNECTED` in Surya
- Orders queued but not reaching ODIN
- Log: `"FIX session ODIN-PRIMARY: Connection refused"`

**Diagnosis:**

```bash
# Check if ODIN FIX engine is running on the ODIN server
# On ODIN server:
ps aux | grep ODIN
netstat -tlnp | grep <fix-port>

# Check network connectivity from AlgoIQ to ODIN
ping <odin-server-ip>
telnet <odin-server-ip> <fix-port>

# Check ODIN FIX session configuration
# File: /etc/algoiq/surya/fix-sessions.yaml
# - name: ODIN-PRIMARY
#   host: <odin-server-ip>
#   port: <fix-port>
#   sender_comp_id: <sender-id>
#   target_comp_id: ODIN

# Check Surya FIX logs
journalctl -u surya-execution -n 200 | grep "ODIN"
tail -100 /var/log/algoiq/surya/fix-session.log | grep ODIN
```

**Resolution:**

```bash
# 1. Verify ODIN FIX engine is accepting connections
# Contact ODIN admin to restart FIX engine if needed

# 2. Verify firewall rules
# On ODIN server or network firewall:
# Allow port <fix-port> from <algoiq-server-ip>

# 3. Verify FIX session credentials match
# SenderCompID, TargetCompID, and password must match ODIN configuration

# 4. Restart Surya FIX session
grpcurl -plaintext -d '{"session_id": "ODIN-PRIMARY"}' \
  localhost:9092 surya.v1.SuryaService/ForceSessionLogon

# 5. If sequence number mismatch
grpcurl -plaintext -d '{"session_id": "ODIN-PRIMARY"}' \
  localhost:9092 surya.v1.SuryaService/GetSequenceNumbers

# Reset if needed (coordinate with ODIN admin):
grpcurl -plaintext -d '{
  "session_id": "ODIN-PRIMARY",
  "reset_type": "MANUAL",
  "expected_next_sender_seq": 1,
  "expected_next_target_seq": 1
}' localhost:9092 surya.v1.SuryaService/ResetSessionSequence
```

## Issue 2: Order Routing Failures

**Severity:** Critical | **Error Code:** ODIN-ORD-001

**Symptoms:**
- Orders accepted by Surya but rejected by ODIN
- Log: `"ODIN rejected order: Invalid client code"`
- Order status stuck at `SENT` or `REJECTED`

**Common Rejection Reasons:**

| ODIN Rejection | Cause | Resolution |
|---------------|-------|------------|
| Invalid Client Code | Client ID not configured in ODIN | Add client code in ODIN Admin |
| Invalid Symbol/Series | Symbol not available for trading | Check symbol master; verify expiry |
| Branch Not Active | Trading branch disabled in ODIN | Activate branch in ODIN RMS |
| Exposure Limit Exceeded | ODIN RMS limit reached | Increase limit or square off |
| Order Value Exceeds Limit | Per-order value cap in ODIN | Adjust ODIN RMS settings |
| Product Type Mismatch | MIS/NRML mismatch | Verify product type in order |
| Market Closed | Trading outside market hours | Check market status |
| RMS Blocked | ODIN admin block active | Contact ODIN administrator |

**Diagnosis:**

```bash
# Check order rejection details
grpcurl -plaintext -d '{"order_id": "ORD-12345"}' \
  localhost:9092 surya.v1.SuryaService/GetOrderRejection | jq .

# Check recent ODIN-rejected orders
tail -200 /var/log/algoiq/surya/rejections.log | grep "ODIN"

# Check ODIN RMS status
# Via ODIN Admin GUI: RMS → Client Limits → [Client ID]
# Verify limits: Exposure, Order Value, Scrip-wise limits
```

**Resolution:**

```bash
# 1. Fix configuration mismatch in AlgoIQ
# Update symbol mapping, client code, or product type

# 2. If ODIN RMS limit issue, contact ODIN admin to:
#    - Increase client exposure limit
#    - Enable trading for the branch
#    - Remove RMS block

# 3. Bulk resend rejected orders after fix
grpcurl -plaintext -d '{
  "order_ids": ["ORD-12345", "ORD-12346"],
  "corrected": true
}' localhost:9092 surya.v1.SuryaService/ResendOrders
```

## Issue 3: Exchange Connectivity via ODIN

**Severity:** Critical | **Error Code:** ODIN-EXCH-001

**Symptoms:**
- ODIN connected to AlgoIQ but no exchange connectivity
- Log: `"ODIN exchange session NSE: Logout"`
- All orders rejected with "Exchange not connected"

**Diagnosis:**

```bash
# Check ODIN exchange session status
# On ODIN server: ODIN Admin → Exchange Status
# Verify: NSE/BSE/MCX sessions are "Logged In"

# Check if exchange circuit breaker is active
curl -s "https://www.nseindia.com/api/market-status" | jq .

# Check ODIN-to-exchange network
# On ODIN server:
ping <exchange-ip>
telnet <exchange-ip> <exchange-port>

# Check market hours
date  # Verify IST time
# NSE Cash: 9:15 AM - 3:30 PM IST
# NSE F&O: 9:15 AM - 3:30 PM IST
# MCX: 9:00 AM - 11:30 PM IST
```

**Resolution:**

```bash
# 1. If exchange circuit breaker active
# Wait for exchange to resume. Monitor exchange circulars.

# 2. If ODIN exchange session down
# Contact ODIN support to re-establish exchange connectivity

# 3. If outside market hours
# No action needed. Orders will be queued or rejected per configuration.

# 4. If ODIN version incompatible with exchange
# Coordinate ODIN upgrade. Exchange mandates minimum ODIN version.
```

## Issue 4: Market Data Feed Problems

**Severity:** High | **Error Code:** ODIN-MDF-001

**Symptoms:**
- Stale or missing market data in Ganesh analytics
- Log: `"ODIN market data feed: Timeout awaiting tick"`
- Strategy decisions based on stale prices

**Diagnosis:**

```bash
# Check market data feed health
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataFreshness | jq .

# Check ODIN market data connectivity
# On ODIN server: ODIN Admin → Market Watch
# Verify: Bid/Ask prices updating in real-time

# Check network bandwidth (market data is high-volume)
iftop -i eth0
nload

# Check for data gaps
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataGaps | jq .
```

**Resolution:**

```bash
# 1. Network bandwidth issue
# ODIN market data (Level 2) can exceed 10 Mbps
# Ensure adequate bandwidth between ODIN and AlgoIQ

# 2. Market data subscription issue
# Verify symbol subscriptions in ODIN
# ODIN Admin → Market Watch → Properties → Subscribed Symbols

# 3. Replay missing data
grpcurl -plaintext -d '{
  "symbols": ["NIFTY25JULFUT"],
  "start_time": "2026-07-19T09:00:00+05:30",
  "end_time": "2026-07-19T10:00:00+05:30",
  "source": "ODIN_BACKUP"
}' localhost:9090 ganesh.v1.GaneshService/RequestDataBackfill

# 4. Switch to backup market data source
# If ODIN feed is unreliable, switch to direct exchange feed
```

## Issue 5: ODIN Symbol Master Sync

**Severity:** Medium | **Error Code:** ODIN-SYM-001

**Symptoms:**
- Orders for valid symbols rejected: "Symbol not found"
- Newly listed symbols not available for trading
- Expired contracts still showing as available

**Diagnosis:**

```bash
# Check symbol master sync status
grpcurl -plaintext localhost:9091 lakshmi.v1.LakshmiService/GetSymbolMasterStatus | jq .

# Check last sync time
ls -la /var/lib/lakshmi/symbol-master/odin-symbols.json
cat /var/lib/lakshmi/symbol-master/odin-symbols.json | jq '.last_updated'

# Compare ODIN symbol count with exchange
# ODIN Admin → Symbol Master → Total Symbols
# Cross-check with NSE/BSE contract master
```

**Resolution:**

```bash
# 1. Force symbol master sync from ODIN
grpcurl -plaintext -d '{"source": "ODIN", "force": true}' \
  localhost:9091 lakshmi.v1.LakshmiService/SyncSymbolMaster

# 2. Manual symbol addition (if ODIN auto-sync fails)
# Edit /etc/algoiq/lakshmi/symbols-manual.json
# Add missing symbols

# 3. Purge expired symbols
grpcurl -plaintext -d '{"source": "ODIN", "expired_only": true}' \
  localhost:9091 lakshmi.v1.LakshmiService/PurgeSymbols
```

## Issue 6: ODIN RMS Configuration Drift

**Severity:** Medium | **Error Code:** ODIN-RMS-001

**Symptoms:**
- Orders passing AlgoIQ Vega risk but rejected by ODIN RMS
- Inconsistent risk limits between Vega and ODIN

**Diagnosis:**

```bash
# Compare Vega limits vs ODIN RMS limits
grpcurl -plaintext -d '{"account_id": "ACCT-001"}' \
  localhost:9093 vega.v1.VegaService/GetAllLimits | jq .

# Check ODIN RMS (manual comparison via ODIN Admin GUI)
# ODIN Admin → RMS → Client Limits → [Client ID]
# Compare: Exposure Limit, Per-Order Limit, Scrip Limit

# Identify mismatches
```

**Resolution:**

```bash
# Log a reconciliation ticket. Align limits:
# Option A: Update Vega to match ODIN (preferred — Vega is stricter)
# Option B: Update ODIN to match Vega (if ODIN is too restrictive)

# After alignment, verify
grpcurl -plaintext localhost:9093 vega.v1.VegaService/ReconcileODINLimits | jq .
```

## ODIN Diagnostic Checklist

```bash
#!/bin/bash
# odin-diag.sh

echo "=== ODIN Integration Diagnostic: $(date) ==="

# 1. ODIN Reachability
echo -n "ODIN Server Ping: "
ping -c 3 -W 2 <odin-server-ip> > /dev/null 2>&1 && echo "PASS" || echo "FAIL"

# 2. ODIN FIX Port
echo -n "ODIN FIX Port: "
nc -z -w 3 <odin-server-ip> <fix-port> 2>/dev/null && echo "PASS" || echo "FAIL"

# 3. FIX Session Status
echo "FIX Session:"
grpcurl -plaintext localhost:9092 surya.v1.SuryaService/ListFixSessions 2>/dev/null | \
  jq '.sessions[] | select(.session_id | contains("ODIN")) | {id: .session_id, status: .status}'

# 4. Order Rejection Rate (ODIN)
echo "ODIN Rejections (last hour):"
tail -1000 /var/log/algoiq/surya/rejections.log | grep -c "ODIN"

# 5. Market Data Freshness
echo "Market Data Freshness:"
grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/GetDataFreshness 2>/dev/null | \
  jq '.max_staleness_ms'

# 6. Symbol Master Sync
echo "Symbol Master Sync:"
grpcurl -plaintext localhost:9091 lakshmi.v1.LakshmiService/GetSymbolMasterStatus 2>/dev/null | jq .

echo "=== Diagnostic Complete ==="
```

## ODIN Support Contacts

| Contact | Purpose | Details |
|---------|---------|---------|
| ODIN Vendor Support | Technical issues | support@odin.co.in / 1800-XXX-XXXX |
| ODIN Admin (Internal) | RMS, client config | odin-admin@company.com |
| Exchange Technical | Exchange-side issues | tech-support@nse.co.in |

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| ODIN FIX session down during trading | Sev 1 | Page ODIN admin + trading ops |
| Orders rejected by ODIN RMS | Sev 2 | Contact ODIN admin within 5 min |
| Market data feed stopped | Sev 2 | Switch to backup feed; investigate |
| Symbol master out of sync | Sev 3 | Sync within 1 hour |
| ODIN version EOL | Sev 3 | Plan upgrade within 1 week |

## Related Documentation

- [TS_Engines.md](TS_Engines.md) — Engine Troubleshooting
- [RB_Surya.md](../12_Runbooks/RB_Surya.md) — Surya Execution Engine
- [RB_Garuda.md](../12_Runbooks/RB_Garuda.md) — Garuda Gateway
