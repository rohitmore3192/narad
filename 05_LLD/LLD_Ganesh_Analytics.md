# Ganesh Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Ganesh is the Analytics Engine handling Greeks calculation, volatility surface construction, VaR computation, and scenario analysis for option trading.

## Architecture
- **Language:** Python (analytics) + Go (API server)
- **Communication:** gRPC on port 9090
- **Database:** Read-only access to Lakshmi (market data)

## Component Diagram
```
Ganesh Engine
├── Greeks Calculator     → Black-Scholes, Binomial, Monte Carlo
├── Volatility Surface    → SVI parameterization, interpolation
├── VaR Engine            → Historical, Parametric, Monte Carlo
├── Scenario Analyzer     → "What-if" engine, stress testing
├── gRPC API Server       → Health, Calculate, Surface, Scenario
└── Cache Layer           → Redis for pre-computed results
```

## API Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| `CalculateGreeks` | gRPC unary | Compute all Greeks for an option chain |
| `BuildSurface` | gRPC unary | Construct volatility surface |
| `ComputeVaR` | gRPC unary | Calculate Value-at-Risk |
| `RunScenario` | gRPC unary | Execute scenario analysis |
| `Health` | gRPC unary | Engine health check |

## Data Flow
1. Market data arrives via Lakshmi (Kafka: `market.ticks`)
2. Ganesh subscribes to relevant symbols
3. Computations cached in Redis (TTL: 60s for Greeks, 300s for surfaces)
4. Results served via gRPC to ODIN, TalkDelta, Strategy Factory

## Performance Requirements
- Greeks: < 10ms per option chain
- Vol Surface: < 100ms per underlying
- VaR (99%, 1-day): < 500ms
- Max concurrent requests: 100

## Monitoring
- Prometheus metrics: `ganesh_calculation_duration_seconds`, `ganesh_cache_hit_ratio`
- Health: `grpcurl -plaintext localhost:9090 ganesh.v1.GaneshService/Health`
