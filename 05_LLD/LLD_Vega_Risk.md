# Vega Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Vega is the Risk Engine performing pre-trade and post-trade risk checks with kill-switch capability.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9093)
- **Risk Dimensions:** 12 categories

## Risk Check Flow
```
Order → Vega Pre-Trade → [PASS/REJECT] → Surya → Exchange
Trade → Vega Post-Trade → [OK/BREACH] → Alert → Kill-Switch
```

## Risk Categories
| # | Category | Check |
|---|----------|-------|
| 1 | Position Limit | Max position per symbol/account |
| 2 | Order Value | Max order value |
| 3 | Daily Loss | Max daily P&L loss |
| 4 | Concentration | Max % of portfolio in single position |
| 5 | Leverage | Max leverage ratio |
| 6 | Exposure | Max gross/net exposure |
| 7 | Turnover | Max daily turnover |
| 8 | Circuit Breaker | Exchange-level limits |
| 9 | Price Band | Order price within N% of LTP |
| 10 | Liquidity | Max % of ADV |
| 11 | Margin | Sufficient margin available |
| 12 | Compliance | Regulatory checks |

## Kill-Switch Hierarchy
```
Level 1: Per Order → Level 2: Per Strategy → Level 3: Per Account → Level 4: System-Wide
```

## API
| Method | Endpoint | Description |
|--------|----------|-------------|
| `PreTradeCheck` | gRPC unary | Validate order before execution |
| `PostTradeCheck` | gRPC unary | Validate after execution |
| `ActivateKillSwitch` | gRPC unary | Emergency stop trading |
| `GetRiskLimits` | gRPC unary | Query current limits |
| `Health` | gRPC unary | Engine health |

## Performance
- Pre-trade check: < 100μs
- Post-trade check: < 50μs
- Kill-switch activation: < 1ms
