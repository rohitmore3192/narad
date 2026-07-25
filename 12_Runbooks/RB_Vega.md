# Narad Runbook — Vega Risk Engine

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Risk Management / Trading Ops

## Overview

Vega is the P0 Risk Engine responsible for pre-trade risk checks, post-trade surveillance, margin monitoring, and the central kill-switch. This runbook covers operational procedures, risk breach response, and escalation.

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go |
| Port | 9093 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/vega/` |
| Risk Checks | Pre-trade, In-flight, Post-trade |
| Kill Switch | `POST /api/v1/vega/kill-switch` |

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9093 vega.v1.VegaService/Health

# REST health endpoint
curl -s http://localhost:9093/health | jq .

# Process check
systemctl status vega-risk

# Check kill-switch status
curl -s http://localhost:9093/api/v1/vega/kill-switch/status | jq .
```

### Deep Health Diagnostics

```bash
# Active risk limits and current utilization
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetAllLimits | jq .

# Risk check throughput (checks/sec)
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetThroughput | jq .

# Recent risk rejections
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetRecentRejections | jq .

# Margin utilization by account
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetMarginUtilization | jq .
```

## Risk Limit Breaches

### Limit Types and Priorities

| Limit Type | Priority | Breach Action | Description |
|-----------|----------|--------------|-------------|
| Hard Stop | P0 | Kill-switch | Absolute maximum loss / exposure |
| Order Value | P1 | Block order | Per-order monetary limit |
| Position Limit | P1 | Block order | Maximum net position per symbol |
| Daily Loss | P1 | Block all new | Cumulative P&L threshold |
| Exposure | P2 | Alert + throttle | Total market exposure |
| Concentration | P2 | Alert | Single symbol concentration |
| Soft Warning | P3 | Alert only | Approaching limits |

### Breach Response Procedure

#### P0 Breach — Hard Stop Triggered

```bash
# 1. Confirm breach is genuine (not a data issue)
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetBreachDetails | jq .

# 2. Verify kill-switch activation
curl -s http://localhost:9093/api/v1/vega/kill-switch/status | jq .

# 3. Check all strategies halted
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetStrategyStatus | jq .

# 4. Square off positions if required
# (Manual via OMS or automated via square-off script)
/opt/algoiq/scripts/emergency-square-off.sh

# 5. Notify stakeholders
# Template: "Vega Hard Stop triggered at [TIME]. Reason: [BREACH_DETAILS].
# All strategies halted. Square-off in progress. ETA: [TIME]."
```

#### P1 Breach — Order Block Active

```bash
# 1. Identify the blocked strategy/account
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetBreachDetails | jq .
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetBlockedStrategies | jq .

# 2. Review and adjust limits if appropriate
# Edit /etc/algoiq/vega/limits.yaml
# - account: ACCT-001
#   daily_loss_limit: 500000  # was 250000

# 3. Apply updated limits
grpcurl -plaintext -d @ localhost:9093 vega.v1.VegaService/UpdateLimits <<EOF
{
  "account_id": "ACCT-001",
  "limits": {
    "daily_loss_limit": 500000
  },
  "reason": "Limit increase per risk committee approval",
  "approver": "risk-head@company.com"
}
EOF

# 4. Clear active blocks
grpcurl -plaintext -d '{"account_id": "ACCT-001", "action": "CLEAR_ORDER_BLOCK"}' \
  localhost:9093 vega.v1.VegaService/ManageBlock

# 5. Resume strategies
grpcurl -plaintext -d '{"account_id": "ACCT-001", "action": "RESUME"}' \
  localhost:9093 vega.v1.VegaService/ManageStrategy
```

#### P2 Breach — Alert Only

```bash
# 1. Acknowledge alert in monitoring system
narad-ncc alert acknowledge --id <alert-id>

# 2. Review exposure and decide action
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetExposureBreakdown | jq .

# 3. If reducing exposure, coordinate with trading desk
# 4. Document in risk log
```

## Kill-Switch Activation Procedure

### When to Activate Kill-Switch

- Hard stop risk limit breached
- Erroneous orders detected (fat-finger, algo malfunction)
- Exchange circuit breaker activated
- Market-wide event (flash crash, regulatory halt)
- Security incident (compromised trading account)
- Manual directive from Risk Head or CTO

### Activation

```bash
# Global kill-switch — halts ALL trading across ALL accounts
curl -X POST http://localhost:9093/api/v1/vega/kill-switch \
  -H "Content-Type: application/json" \
  -d '{
    "action": "ACTIVATE",
    "scope": "GLOBAL",
    "reason": "Hard stop limit breached — ACCT-001 loss > 5Cr",
    "activated_by": "risk-ops@company.com",
    "square_off": true
  }'

# Account-specific kill-switch
curl -X POST http://localhost:9093/api/v1/vega/kill-switch \
  -H "Content-Type: application/json" \
  -d '{
    "action": "ACTIVATE",
    "scope": "ACCOUNT",
    "account_id": "ACCT-001",
    "reason": "Suspicious order pattern detected",
    "activated_by": "risk-ops@company.com",
    "square_off": false
  }'
```

### Deactivation (Release)

```bash
# Requires dual authorization (two approvers)
curl -X POST http://localhost:9093/api/v1/vega/kill-switch \
  -H "Content-Type: application/json" \
  -d '{
    "action": "DEACTIVATE",
    "scope": "GLOBAL",
    "reason": "Hard stop resolved. Positions squared off. RMS reset.",
    "approvers": ["risk-head@company.com", "cto@company.com"],
    "deactivated_by": "risk-ops@company.com"
  }'

# Verify kill-switch released
curl -s http://localhost:9093/api/v1/vega/kill-switch/status | jq '.active'
# Expected: false
```

### Kill-Switch Activation Checklist

- [ ] Verify kill-switch activation — confirm in logs and status endpoint
- [ ] Confirm all strategies halted — no new orders being generated
- [ ] Cancel all open orders on exchange (via OMS/EMS)
- [ ] Initiate square-off if needed (manual or automated)
- [ ] Notify: Trading Desk, Risk Head, Compliance, CTO
- [ ] Log activation reason, time, and approver in incident record
- [ ] Monitor positions and P&L until situation resolved
- [ ] Obtain dual approval before deactivation
- [ ] Perform post-mortem within 24 hours
- [ ] Update risk limits based on findings

## Margin Monitoring

### Margin Calculation Overview

```
Total Margin Required = VAR Margin + ELM Margin + Additional Margin
  - VAR: Value at Risk (SPAN-based for F&O)
  - ELM: Extreme Loss Margin
  - Additional: Ad-hoc margins (delivery, special, etc.)
```

### Monitoring Commands

```bash
# Overall margin status
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetMarginSummary | jq .

# Account-level margin details
grpcurl -plaintext -d '{"account_id": "ACCT-001"}' \
  localhost:9093 vega.v1.VegaService/GetMarginDetails | jq .

# Margin shortfall alerts
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetMarginAlerts | jq .

# Realtime margin utilization stream
grpcurl -plaintext -d '{"account_id": "ACCT-001"}' \
  localhost:9093 vega.v1.VegaService/StreamMarginUpdates
```

### Margin Breach Response

| Shortfall % | Action | Timeline |
|------------|--------|----------|
| < 10% | Alert trading desk | Informational |
| 10-25% | Block new positions | Immediate |
| 25-50% | Square off partial positions | Within 15 minutes |
| > 50% | Kill-switch + full square off | Immediate |

## Post-Trade Check Failures

### Post-Trade Validation Checks

| Check | Description | Failure Consequence |
|-------|-------------|-------------------|
| Trade count mismatch | Executed vs expected fills | Alert + reconciliation |
| Price deviation | Fill price vs expected price | Investigate execution quality |
| Quantity mismatch | Filled qty vs ordered qty | Alert + position correction |
| Duplicate trade | Same order filled twice | Investigate exchange feed |
| Missing trade | Order marked filled but no trade | Reconcile with exchange |
| Wash trade detection | Self-trade detected | Compliance alert |
| Market manipulation pattern | Spoofing / layering | Compliance escalation |

### Diagnosis Commands

```bash
# Recent post-trade check failures
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetPostTradeFailures | jq .

# Detailed trade reconciliation for a symbol
grpcurl -plaintext -d '{"symbol": "NIFTY25JULFUT", "date": "2026-07-19"}' \
  localhost:9093 vega.v1.VegaService/ReconcileTrades | jq .

# Audit trail for a specific trade
grpcurl -plaintext -d '{"trade_id": "TRD-12345"}' \
  localhost:9093 vega.v1.VegaService/GetTradeAudit | jq .
```

### Resolution

```bash
# 1. Run full reconciliation
grpcurl -plaintext -d '{"symbol": "NIFTY25JULFUT", "date": "2026-07-19"}' \
  localhost:9093 vega.v1.VegaService/ForceReconciliation | jq .

# 2. Correct position if mismatch found
grpcurl -plaintext -d '{
  "account_id": "ACCT-001",
  "symbol": "NIFTY25JULFUT",
  "correction_qty": -100,
  "reason": "Position reconciliation correction — duplicate fill"
}' localhost:9093 vega.v1.VegaService/CorrectPosition

# 3. Report to exchange if exchange-side error
# Use exchange trade correction interface
```

## Escalation

### Escalation Matrix

| Level | Role | Trigger | Contact |
|-------|------|---------|---------|
| L1 | Risk Ops Engineer | Any risk alert | PagerDuty rotation |
| L2 | Senior Risk Manager | P0/P1 breach, kill-switch | risk-manager@company.com |
| L3 | Head of Risk | Kill-switch activation, >10% margin shortfall | risk-head@company.com |
| L4 | CTO | Kill-switch lasting >30 minutes | cto@company.com |
| L5 | Compliance Officer | Wash trade, market manipulation | compliance@company.com |

### Escalation Communication Template

```
Subject: [SEVERITY] Vega Risk Alert — [BREACH_TYPE]

Time: [TIMESTAMP]
Account: [ACCOUNT_ID]
Breach Type: [HARD_STOP / ORDER_BLOCK / MARGIN / POST_TRADE]
Details: [Specific metrics and thresholds breached]
Action Taken: [Kill-switch / Order block / Alert]
Current Status: [ACTIVE / RESOLVED / MONITORING]
Next Steps: [Required actions]
ETA to Resolution: [TIME]
```

## Common Issues

### Issue 1: False Positive Rejections

**Symptoms:** Legitimate orders rejected by risk checks.

```bash
# Check the specific rejection
grpcurl -plaintext -d '{"order_id": "ORD-12345"}' \
  localhost:9093 vega.v1.VegaService/GetRejectionReason | jq .

# Verify risk limits are up to date
grpcurl -plaintext -d '{"account_id": "ACCT-001"}' \
  localhost:9093 vega.v1.VegaService/GetAllLimits | jq .

# Check if position feed is delayed (stale positions cause false breaches)
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetPositionFeedStatus | jq .
```

### Issue 2: Margin Calculation Lag

**Symptoms:** Margin utilization not updating in real-time.

```bash
# Check margin calculation pipeline
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetMarginPipelineStatus | jq .

# Force margin recalculation
grpcurl -plaintext -d '{"account_id": "ACCT-001"}' \
  localhost:9093 vega.v1.VegaService/ForceMarginRecalc

# Check SPAN file update status
ls -la /var/lib/vega/span-files/
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetSpanFileStatus | jq .
```

### Issue 3: Post-Trade Check Backlog

**Symptoms:** Post-trade checks queued, not processing in real-time.

```bash
# Check queue depth
grpcurl -plaintext localhost:9093 vega.v1.VegaService/GetPostTradeQueueDepth | jq .

# Increase worker count (edit config)
# /etc/algoiq/vega/config.yaml
# post_trade_workers: 8  # increase from default 4

systemctl restart vega-risk
```

## Related Documentation

- [RB_Surya.md](RB_Surya.md) — Surya Execution Engine
- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [IncidentResponse.md](IncidentResponse.md) — Incident Response SOP
- [Troubleshooting.md](Troubleshooting.md) — General Troubleshooting
