# Narad Runbook — Rakshak Guard

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Security Ops / Risk Management

## Overview

Rakshak (Guard) is the P0 safety and protection engine that enforces hard limits, manages circuit breakers, detects anomalies, and provides the emergency halt mechanism across the entire AlgoIQ platform. It serves as the last line of defense before orders reach the exchange.

| Property | Value |
|----------|-------|
| Criticality | P0 |
| Language | Go |
| Port | 9096 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/rakshak/` |
| SLA | 99.99% uptime |
| Scope | Cross-engine — sits between all engines and exchange |

## Architecture

```
Strategy Engines → Surya (Execution)
                         ↓
                    Rakshak Guard ← Anomaly Detection
                    (Safety Layer)
                         ↓
                    Garuda Gateway → Exchange

Rakshak enforces:
├── Hard Limits (absolute caps)
├── Circuit Breakers (market-level)
├── Anomaly Detection (real-time)
├── Velocity Checks (order rate)
└── Emergency Halt (platform-wide)
```

## Health Checks

### Quick Health Check

```bash
# gRPC health probe
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/Health

# REST health endpoint
curl -s http://localhost:9096/health | jq .

# Process check
systemctl status rakshak-guard

# Emergency halt status
curl -s http://localhost:9096/api/v1/rakshak/halt/status | jq .
```

### Deep Health Diagnostics

```bash
# All active protections
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetProtectionStatus | jq .

# Hard limit enforcement stats
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetLimitEnforcementStats | jq .

# Anomaly detection status
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetAnomalyDetectorStatus | jq .

# Circuit breaker panel (all breakers)
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetCircuitBreakerPanel | jq .

# Velocity check stats
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetVelocityStats | jq .
```

## Circuit Breaker Activation

### Rakshak vs Garuda Circuit Breakers

| Aspect | Rakshak Circuit Breaker | Garuda Circuit Breaker |
|--------|------------------------|------------------------|
| Scope | Platform-wide safety | Per-upstream connectivity |
| Triggers | Market events, anomalies | Connection failures, errors |
| Action | Halt trading / segment | Stop routing to upstream |
| Override | Dual authorization | Ops manual reset |

### Circuit Breaker Triggers

| Breaker ID | Trigger | Default Threshold | Action |
|-----------|---------|-------------------|--------|
| CB-MARKET-MOVE | Excessive market movement | > 10% in 5 minutes | Halt segment |
| CB-ORDER-RATE | Abnormal order frequency | > 500 orders/sec | Throttle to 100/sec |
| CB-NOTIONAL | Excessive notional value | > 100Cr in 1 minute | Block new orders |
| CB-CANCEL-RATE | High cancel-to-fill ratio | > 90% cancel rate | Halt strategy |
| CB-PROFIT-DROP | Rapid P&L deterioration | > 20% drop in 1 minute | Halt account |
| CB-TICK-DROP | Stale market data | No tick > 5 seconds | Halt all strategies |

### Circuit Breaker Activation

```bash
# View current breaker panel
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetCircuitBreakerPanel | jq .

# Check why a breaker tripped
grpcurl -plaintext -d '{"breaker_id": "CB-MARKET-MOVE"}' \
  localhost:9096 rakshak.v1.RakshakService/GetBreakerTripReason | jq .

# Check breaker configuration
grpcurl -plaintext -d '{"breaker_id": "CB-MARKET-MOVE"}' \
  localhost:9096 rakshak.v1.RakshakService/GetBreakerConfig | jq .
```

### Manual Circuit Breaker Activation

```bash
# Halt entire platform
grpcurl -plaintext -d '{
  "breaker_id": "CB-EMERGENCY",
  "scope": "PLATFORM",
  "reason": "Exchange-wide circuit breaker detected — manual activation",
  "initiated_by": "risk-head@company.com"
}' localhost:9096 rakshak.v1.RakshakService/ActivateCircuitBreaker

# Halt specific segment
grpcurl -plaintext -d '{
  "breaker_id": "CB-MARKET-MOVE",
  "scope": "SEGMENT",
  "segment": "FUTURES_AND_OPTIONS",
  "reason": "Excessive volatility in F&O segment",
  "initiated_by": "risk-ops@company.com"
}' localhost:9096 rakshak.v1.RakshakService/ActivateCircuitBreaker

# Halt specific account
grpcurl -plaintext -d '{
  "breaker_id": "CB-ACCOUNT",
  "scope": "ACCOUNT",
  "account_id": "ACCT-001",
  "reason": "Suspicious trading pattern detected",
  "initiated_by": "risk-ops@company.com"
}' localhost:9096 rakshak.v1.RakshakService/ActivateCircuitBreaker
```

### Circuit Breaker Deactivation

```bash
# Requires risk head + CTO approval
grpcurl -plaintext -d '{
  "breaker_id": "CB-EMERGENCY",
  "action": "DEACTIVATE",
  "reason": "Exchange circuit breaker lifted. Market conditions stabilized.",
  "approvers": ["risk-head@company.com", "cto@company.com"],
  "initiated_by": "risk-ops@company.com"
}' localhost:9096 rakshak.v1.RakshakService/DeactivateCircuitBreaker
```

### Breaker Configuration Reference

```yaml
# /etc/algoiq/rakshak/circuit-breakers.yaml
breakers:
  CB-MARKET-MOVE:
    threshold_pct: 10
    window_seconds: 300
    action: HALT_SEGMENT
    auto_reactivate: false
    cooldown_seconds: 900

  CB-ORDER-RATE:
    threshold_per_second: 500
    throttle_per_second: 100
    window_seconds: 60
    action: THROTTLE
    auto_reactivate: true
    cooldown_seconds: 300

  CB-CANCEL-RATE:
    threshold_pct: 90
    window_seconds: 60
    action: HALT_STRATEGY
    auto_reactivate: false
    cooldown_seconds: 600

  CB-PROFIT-DROP:
    threshold_pct: 20
    window_seconds: 60
    action: HALT_ACCOUNT
    auto_reactivate: false
    cooldown_seconds: 1800
```

## Hard Limit Enforcement

### Limit Types

| Limit | Description | Default | Override Level |
|-------|-------------|---------|---------------|
| MAX_ORDER_QTY | Maximum single order quantity | Exchange-defined | Risk Head |
| MAX_ORDER_VALUE | Maximum single order notional | 10Cr | Risk Head |
| MAX_POSITION_QTY | Maximum net position per symbol | Exchange position limit | Risk Head + Compliance |
| MAX_DAILY_TURNOVER | Maximum daily traded value | 100Cr | CTO |
| MAX_OPEN_ORDERS | Maximum concurrent open orders | 1000 | Risk Ops |
| MAX_STRATEGY_COUNT | Max concurrently running strategies | 50 | CTO |
| MAX_LEVERAGE | Maximum leverage ratio | 5x | Risk Head + Compliance |

### Monitoring Hard Limits

```bash
# Current limit utilization
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetLimitUtilization | jq .

# Enforcements (blocks) in last hour
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetEnforcements | jq .

# Limit approaching (warning zone: > 80%)
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetLimitWarnings | jq .
```

### Modifying Hard Limits

```bash
# 1. View current limit config
grpcurl -plaintext -d '{"limit_type": "MAX_DAILY_TURNOVER"}' \
  localhost:9096 rakshak.v1.RakshakService/GetLimitConfig | jq .

# 2. Update limit with required approvals
grpcurl -plaintext -d '{
  "limit_type": "MAX_DAILY_TURNOVER",
  "account_id": "ACCT-001",
  "new_value": 150000000,       # 15Cr (increased from 10Cr)
  "reason": "Temporary increase for index rebalancing day",
  "approvers": ["risk-head@company.com", "cto@company.com"],
  "expiry": "2026-07-19T15:30:00+05:30"
}' localhost:9096 rakshak.v1.RakshakService/UpdateLimit

# 3. Verify
grpcurl -plaintext -d '{"limit_type": "MAX_DAILY_TURNOVER", "account_id": "ACCT-001"}' \
  localhost:9096 rakshak.v1.RakshakService/GetLimitConfig | jq .
```

## Anomaly Alerts

### Anomaly Detection Categories

| Category | Detection Method | Response |
|----------|-----------------|----------|
| Order Spoofing | Rapid order-cancel cycles | Alert + Investigate |
| Quote Stuffing | Order rate spike with low fill ratio | Throttle + Alert |
| Latency Arbitrage | Order timing vs market data timing gap | Alert |
| Fat Finger | Order size > 5x typical size | Block + Alert |
| Wash Trading | Self-trade pattern detection | Block + Compliance Alert |
| Layering | Multiple non-bona-fide orders at price levels | Alert + Investigate |
| Pinging | Small orders to detect hidden liquidity | Alert |
| Momentum Ignition | Orders intended to trigger other algos | Alert + Investigate |

### Anomaly Alert Diagnosis

```bash
# Recent anomaly alerts
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetAnomalyAlerts | jq .

# Specific alert details
grpcurl -plaintext -d '{"alert_id": "ANOM-12345"}' \
  localhost:9096 rakshak.v1.RakshakService/GetAnomalyDetails | jq .

# Alert by category (last 24 hours)
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetAnomalyBreakdown | jq .

# Configure anomaly detection sensitivity
grpcurl -plaintext -d '{
  "category": "FAT_FINGER",
  "sensitivity": "HIGH",
  "multiplier": 5.0           # block if order > 5x typical size
}' localhost:9096 rakshak.v1.RakshakService/UpdateAnomalyConfig
```

### Anomaly Response Procedure

```bash
# 1. Acknowledge the alert
grpcurl -plaintext -d '{
  "alert_id": "ANOM-12345",
  "action": "ACKNOWLEDGE",
  "acknowledged_by": "risk-ops@company.com"
}' localhost:9096 rakshak.v1.RakshakService/ManageAnomalyAlert

# 2. Investigate — check related orders
grpcurl -plaintext -d '{"alert_id": "ANOM-12345"}' \
  localhost:9096 rakshak.v1.RakshakService/GetAnomalyRelatedOrders | jq .

# 3. Take action:
#    Option A: Dismiss (false positive)
grpcurl -plaintext -d '{
  "alert_id": "ANOM-12345",
  "action": "DISMISS",
  "reason": "Legitimate large order — client pre-informed"
}' localhost:9096 rakshak.v1.RakshakService/ManageAnomalyAlert

#    Option B: Block strategy/account
grpcurl -plaintext -d '{
  "alert_id": "ANOM-12345",
  "action": "BLOCK_ACCOUNT",
  "account_id": "ACCT-001",
  "duration_seconds": 3600
}' localhost:9096 rakshak.v1.RakshakService/ManageAnomalyAlert

#    Option C: Escalate to compliance
#    Send email to compliance@company.com with alert details
```

### Anomaly Detection Tuning

```bash
# View current thresholds
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetAnomalyConfig | jq .

# Adjust false positive / false negative balance
grpcurl -plaintext -d '{
  "config": {
    "global_sensitivity": "MEDIUM",    # LOW / MEDIUM / HIGH
    "min_samples_for_baseline": 1000,
    "baseline_window_days": 30,
    "z_score_threshold": 3.0            # standard deviations for anomaly
  }
}' localhost:9096 rakshak.v1.RakshakService/UpdateAnomalyConfig
```

## Emergency Halt

### Emergency Halt vs Kill-Switch

| Aspect | Emergency Halt (Rakshak) | Kill-Switch (Vega) |
|--------|-------------------------|-------------------|
| Scope | Platform / Segment / Symbol | Account / Strategy |
| Trigger | Market-wide events | Risk limits |
| Authority | CTO / Risk Head | Risk Ops |
| Effect | Stops all order flow through gateway | Stops orders for specific accounts |

### Emergency Halt Activation

```bash
# Platform-wide emergency halt
curl -X POST http://localhost:9096/api/v1/rakshak/halt \
  -H "Content-Type: application/json" \
  -d '{
    "action": "ACTIVATE",
    "scope": "PLATFORM",
    "reason": "Exchange-wide trading halt — NSE circuit breaker at 10%",
    "initiated_by": "cto@company.com",
    "immediate": true
  }'

# Segment halt
curl -X POST http://localhost:9096/api/v1/rakshak/halt \
  -H "Content-Type: application/json" \
  -d '{
    "action": "ACTIVATE",
    "scope": "SEGMENT",
    "segment": "FUTURES_AND_OPTIONS",
    "reason": "F&O segment volatility halt — NSE F&O breaker at 5%",
    "initiated_by": "risk-head@company.com",
    "immediate": true
  }'

# Symbol halt (single instrument)
curl -X POST http://localhost:9096/api/v1/rakshak/halt \
  -H "Content-Type: application/json" \
  -d '{
    "action": "ACTIVATE",
    "scope": "SYMBOL",
    "symbols": ["RELIANCE-EQ"],
    "reason": "Price band hit — RELIANCE at 20% circuit",
    "initiated_by": "risk-ops@company.com",
    "immediate": true
  }'
```

### Emergency Halt Deactivation

```bash
# Verify market conditions allow resumption
# Check exchange status
curl -s "https://<exchange-api>/market-status" | jq .

# Verify all circuit breakers are clear
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetCircuitBreakerPanel | \
  jq '[.breakers[] | select(.state != "CLOSED")]'

# Deactivate (requires dual authorization)
curl -X POST http://localhost:9096/api/v1/rakshak/halt \
  -H "Content-Type: application/json" \
  -d '{
    "action": "DEACTIVATE",
    "scope": "PLATFORM",
    "reason": "NSE circuit breaker lifted. Trading to resume at 10:45 AM",
    "approvers": ["cto@company.com", "risk-head@company.com"],
    "initiated_by": "risk-ops@company.com"
  }'
```

### Emergency Halt Checklist

**Activation:**
- [ ] Verify the halt trigger is genuine (not a monitoring false alarm)
- [ ] Determine appropriate scope (Platform / Segment / Symbol)
- [ ] Activate halt via Rakshak API
- [ ] Confirm halt is active: `curl -s http://localhost:9096/api/v1/rakshak/halt/status`
- [ ] Cancel all open orders on exchange for affected scope
- [ ] Notify all stakeholders:
  - Trading Desk
  - Risk Management
  - Compliance
  - Exchange Support (if applicable)
  - Senior Management (CTO, Head of Business)
- [ ] Log the halt event with all details for audit

**Deactivation:**
- [ ] Verify the triggering condition has been resolved
- [ ] Verify exchange is accepting orders
- [ ] Verify no active circuit breakers remain
- [ ] Obtain dual authorization (Risk Head + CTO)
- [ ] Deactivate halt
- [ ] Confirm halt deactivated: status endpoint returns `active: false`
- [ ] Monitor initial order flow for anomalies (15 minutes)
- [ ] Notify stakeholders of resumption
- [ ] Schedule post-mortem within 24 hours

## Common Issues

### Issue 1: False Circuit Breaker Trip

**Symptoms:** Circuit breaker activated during normal market activity.

```bash
# Check what triggered the breaker
grpcurl -plaintext -d '{"breaker_id": "CB-ORDER-RATE"}' \
  localhost:9096 rakshak.v1.RakshakService/GetBreakerTripReason | jq .

# Check if threshold is too low for current market conditions
grpcurl -plaintext -d '{"breaker_id": "CB-ORDER-RATE"}' \
  localhost:9096 rakshak.v1.RakshakService/GetBreakerConfig | jq .

# Adjust threshold
grpcurl -plaintext -d '{
  "breaker_id": "CB-ORDER-RATE",
  "config": {
    "threshold_per_second": 1000     # increase from 500
  },
  "reason": "Market open period sees higher order rates — adjusting threshold"
}' localhost:9096 rakshak.v1.RakshakService/UpdateBreakerConfig

# Reset breaker
grpcurl -plaintext -d '{
  "breaker_id": "CB-ORDER-RATE",
  "action": "RESET",
  "reason": "False trip — threshold adjusted"
}' localhost:9096 rakshak.v1.RakshakService/DeactivateCircuitBreaker
```

### Issue 2: Anomaly Detection Overwhelming Alerts

**Symptoms:** Too many anomaly alerts generated, causing alert fatigue.

```bash
# Reduce sensitivity
grpcurl -plaintext -d '{
  "config": {
    "global_sensitivity": "LOW",
    "z_score_threshold": 4.0,        # increase from 3.0
    "min_consecutive_anomalies": 5   # require 5 consecutive anomalies
  }
}' localhost:9096 rakshak.v1.RakshakService/UpdateAnomalyConfig

# Suppress specific category temporarily
grpcurl -plaintext -d '{
  "category": "LATENCY_ARBITRAGE",
  "suppress": true,
  "duration_seconds": 3600,
  "reason": "Known network latency during ISP maintenance"
}' localhost:9096 rakshak.v1.RakshakService/SuppressAnomaly
```

### Issue 3: Halt Cannot Be Deactivated

**Symptoms:** Emergency halt status stuck, cannot release.

```bash
# Check for dependent circuit breakers still active
grpcurl -plaintext localhost:9096 rakshak.v1.RakshakService/GetCircuitBreakerPanel | \
  jq '[.breakers[] | select(.state != "CLOSED")]'

# Force clear all dependent breakers (requires escalation)
grpcurl -plaintext -d '{
  "action": "FORCE_CLEAR_ALL",
  "reason": "All market conditions normalized. Stuck breaker override.",
  "approvers": ["cto@company.com", "risk-head@company.com"],
  "initiated_by": "risk-ops@company.com"
}' localhost:9096 rakshak.v1.RakshakService/ForceClearBreakers

# Then deactivate halt
curl -X POST http://localhost:9096/api/v1/rakshak/halt \
  -H "Content-Type: application/json" \
  -d '{
    "action": "DEACTIVATE",
    "scope": "PLATFORM",
    "approvers": ["cto@company.com", "risk-head@company.com"],
    "initiated_by": "risk-ops@company.com"
  }'
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Rakshak process down | Sev 0 | Page immediately; no safety layer active |
| Emergency halt activated | Sev 1 | All hands on deck; notify exchange |
| Circuit breaker tripped (platform) | Sev 1 | Investigate immediately; notify risk |
| Anomaly alert — wash trade / manipulation | Sev 1 | Escalate to compliance immediately |
| Hard limit breached | Sev 2 | Review limit; escalate if repeated |
| Circuit breaker tripped (segment) | Sev 2 | Investigate within 5 minutes |
| Anomaly alert — fat finger | Sev 2 | Verify order; block if needed |
| Anomaly alert — other | Sev 3 | Acknowledge and review within 1 hour |

## Emergency Contacts

| Role | Contact | When |
|------|---------|------|
| CTO | cto@company.com / +91-XXXX-XXXXXX | Emergency halt, platform breaker |
| Head of Risk | risk-head@company.com / +91-XXXX-XXXXXX | Any breaker trip, hard limit changes |
| Risk Operations | risk-ops@company.com | All alerts, first responder |
| Compliance Officer | compliance@company.com / +91-XXXX-XXXXXX | Wash trade, manipulation alerts |
| Exchange Technical | exchange-tech@nse.co.in | Exchange-side issues |

## Related Documentation

- [RB_Vega.md](RB_Vega.md) — Vega Risk Engine (Kill-Switch)
- [RB_Garuda.md](RB_Garuda.md) — Garuda Gateway (Circuit Breakers)
- [RB_Surya.md](RB_Surya.md) — Surya Execution Engine
- [IncidentResponse.md](IncidentResponse.md) — Incident Response SOP
