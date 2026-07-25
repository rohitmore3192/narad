# Rakshak Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Rakshak is the Guard Engine — the last line of defense enforcing hard limits, circuit breakers, and anomaly detection.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9097)
- **Position:** Between Vega (risk) and Surya (execution)

## Guard Layers
```
Order → Vega Pre-Trade → Rakshak Hard Limits → Surya → Exchange
                               ↓ (if breached)
                          Kill-Switch Activated
```

## Hard Limits
| Limit Type | Scope | Default |
|-----------|-------|---------|
| Max Order Value | System | ₹100 Cr |
| Max Position | Per Account | ₹500 Cr |
| Max Daily Loss | Per Account | ₹10 Cr |
| Max Orders/Min | Per Account | 100 |
| Max Exposure | System | ₹1000 Cr |

## Anomaly Detection
- Price movement > 5% in 1 second → Halt
- Order rate spike > 3x normal → Throttle
- Unusual symbol activity → Flag for review

## API
| Method | Endpoint | Description |
|--------|----------|-------------|
| `CheckLimits` | gRPC unary | Enforce hard limits |
| `ActivateCircuitBreaker` | gRPC unary | Emergency halt |
| `GetBreakerStatus` | gRPC unary | Query status |
| `Health` | gRPC unary | Engine health |
