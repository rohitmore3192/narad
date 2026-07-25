# AlgoIQ Ecosystem — Engine Catalog

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Engineering / Architecture  
> **Audience:** Engineering, DevOps, SRE, Support

---

## Table of Contents

1. [Engine Overview](#engine-overview)
2. [Engine Matrix](#engine-matrix)
3. [Ganesh — Analytics Engine](#ganesh)
4. [Lakshmi — Data Engine](#lakshmi)
5. [Suchak — Notification Engine](#suchak)
6. [Surya — Execution Engine](#surya)
7. [Vega — Risk Engine](#vega)
8. [Garuda — Gateway Engine](#garuda)
9. [Kavach — Security Engine](#kavach)
10. [Rakshak — Guard Engine](#rakshak)
11. [Manthan — ML/AI Engine](#manthan)
12. [Chitragupta — Audit Engine](#chitragupta)
13. [Inter-Engine Communication](#inter-engine-communication)
14. [Engine Deployment Model](#deployment-model)

---

## Engine Overview

The AlgoIQ Ecosystem is powered by **10 engines**, each named after a deity/concept from Indian mythology reflecting its purpose. Every engine is an independent, horizontally scalable, stateless (where possible) microservice with well-defined API contracts, health endpoints, and operational runbooks.

---

## Engine Matrix

| Engine | Purpose | Criticality | Language | Protocol | Port Range |
|--------|---------|-------------|----------|----------|-------------|
| Ganesh | Analytics | P0 | Python/Go | gRPC + REST | 8100-8199 |
| Lakshmi | Data Management | P0 | Go | gRPC + REST | 8200-8299 |
| Suchak | Notifications | P1 | Go | gRPC + REST | 8300-8399 |
| Surya | Execution | P0 | Go/C++ | gRPC + FIX | 8400-8499 |
| Vega | Risk Management | P0 | Go | gRPC + REST | 8500-8599 |
| Garuda | External Gateway | P0 | Go | gRPC + REST | 8600-8699 |
| Kavach | Security & Auth | P0 | Go | gRPC + REST | 8700-8799 |
| Rakshak | Guard / Protection | P0 | Go | gRPC | 8800-8899 |
| Manthan | ML / AI | P1 | Python | gRPC + REST | 8900-8999 |
| Chitragupta | Audit & Logging | P0 | Go | gRPC | 9000-9099 |

---

## Ganesh — Analytics Engine {#ganesh}

### Purpose
Ganesh is the **analytics computation engine**. It performs all heavy quantitative calculations—Greeks computation, volatility surface modeling, risk metrics, P&L decomposition, and scenario analysis. Named after Lord Ganesha, the remover of obstacles, as it clears the path for data-driven trading decisions.

### Inputs
| Input | Source | Format | Frequency | Volume |
|-------|--------|--------|-----------|--------|
| Market Data (Tick) | Connector Hub | Binary/Protobuf | Real-time | ~50K ticks/sec |
| Options Chain | Connector Hub | JSON | Per tick | ~200KB/sec |
| Reference Data | Lakshmi | gRPC | On startup + hourly | ~50MB |
| Strategy Definitions | Lakshmi | gRPC | On change | ~10KB |
| Portfolio Positions | Lakshmi | gRPC | Per transaction | ~1KB/txn |
| Corporate Actions | Lakshmi | gRPC | Daily | ~5MB |

### Outputs
| Output | Consumer | Format | Frequency | SLA |
|--------|----------|--------|-----------|-----|
| Greeks (D,G,T,V,R) | TalkDelta, TalkOptions | gRPC Stream | Real-time | <10ms |
| Volatility Surface | TalkDelta, AI ALGO | gRPC | Per tick | <50ms |
| Risk Metrics (VaR, ES) | Vega, Strategy Governance | gRPC | Every 1s | <100ms |
| P&L Attribution | TalkOffice, Kuber Alpha | gRPC | On request | <500ms |
| Analytics Snapshots | Lakshmi | gRPC | Every 5 min | — |
| Anomaly Signals | Suchak, Rakshak | gRPC | Real-time | <10ms |

### Dependencies
| Dependency | Purpose | Criticality | Fallback |
|------------|---------|-------------|----------|
| Connector Hub | Market data ingress | P0 | Direct exchange feed |
| Lakshmi | Reference/position data | P0 | Local cache |
| Redis | Computation cache | P0 | In-memory only |
| PostgreSQL | Analytics storage | P1 | Write-ahead log |
| Infrastructure Manager | Service discovery | P0 | Static config |

### Core Algorithms

| Algorithm | Description | Complexity | Cache Strategy |
|-----------|-------------|------------|----------------|
| Black-Scholes-Merton | European option pricing | O(1) | Pre-computed grids |
| Barone-Adesi & Whaley | American option approximation | O(1) | LUT by moneyness |
| Heston Calibration | Stochastic vol calibration | O(n) per iteration | Per-symbol cache |
| SABR Model | Smile interpolation | O(1) | Per-strike cache |
| SVI Parameterization | Vol surface fitting | O(n) | Daily cached |
| Historical VaR | Value at Risk computation | O(n log n) | Rolling window |
| Monte Carlo VaR | Full revaluation VaR | O(n*m) | Parallelized |
| Greeks Aggregation | Portfolio-level Greeks | O(n) | Streaming |

### API Specification

#### gRPC Services
```protobuf
service GaneshAnalytics {
    rpc ComputeGreeks(GreeksRequest) returns (stream GreeksResponse);
    rpc ComputeVolSurface(VolSurfaceRequest) returns (VolSurfaceResponse);
    rpc ComputeRiskMetrics(RiskRequest) returns (RiskResponse);
    rpc ComputeScenario(ScenarioRequest) returns (ScenarioResponse);
    rpc ComputePnLAttribution(PnLRequest) returns (PnLResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
    rpc GetMetrics(MetricsRequest) returns (MetricsResponse);
}
```

#### REST Endpoints
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/v1/analytics/greeks/{symbol}` | Greeks for symbol |
| POST | `/api/v1/analytics/greeks/batch` | Batch Greeks |
| GET | `/api/v1/analytics/volsurface/{symbol}` | Vol surface |
| POST | `/api/v1/analytics/scenario` | Run scenario |
| GET | `/api/v1/analytics/health` | Health check |

### Database Schema (Key Tables)

```
ganesh.greeks_cache        — Computed Greeks with TTL
ganesh.vol_surface         — Volatility surface points
ganesh.risk_metrics        — VaR, ES, CVaR results
ganesh.analytics_snapshots — Periodic analytics snapshots
ganesh.computation_errors  — Error log for failed computations
ganesh.model_parameters    — Calibrated model parameters
```

### Logging
| Log Level | Content |
|-----------|---------|
| DEBUG | Input data samples, intermediate computation values |
| INFO | Computation start/end, timing, symbol, batch size |
| WARN | Data gaps, convergence issues, slow computations |
| ERROR | Computation failures, dependency failures, data corruption |
| AUDIT | Model parameter changes, calibration runs |

**Log Format:** JSON structured logging  
**Log Destination:** stdout (→ Loki via Promtail)  
**Retention:** 30 days (hot), 90 days (warm)

### Health Checks
| Check | Endpoint | Interval | Timeout | Critical |
|-------|----------|----------|---------|----------|
| Liveness | `/health/live` | 10s | 5s | Yes |
| Readiness | `/health/ready` | 10s | 5s | Yes |
| Lakshmi connectivity | Internal | 30s | 10s | Yes |
| Redis connectivity | Internal | 30s | 5s | Yes |
| PostgreSQL connectivity | Internal | 60s | 10s | No |
| Computation delay | Internal | 10s | — | Yes |
| Memory usage | Internal | 30s | — | Yes |

### Recovery Procedures

| Scenario | Recovery | RTO | RPO |
|----------|----------|-----|-----|
| Instance crash | Kubernetes auto-restart | <30s | 0 |
| Redis failure | Fail to in-memory cache | <5s | 5min cache loss |
| Lakshmi unavailable | Serve from local cache | <1s | 1h data staleness |
| Data corruption | Restore from Lakshmi snapshot | <5min | 0 |
| Full outage | Multi-AZ failover | <2min | 0 |

### Performance Requirements
| Metric | Target | Measured At |
|--------|--------|-------------|
| Greek computation latency | <5ms (p99) | API boundary |
| Vol surface computation | <50ms (p99) | API boundary |
| VaR computation | <100ms (p99) | API boundary |
| Throughput | 10K req/sec | Per pod |
| Memory | <4GB per pod | Steady state |
| CPU | <4 cores per pod | Peak load |

### Scaling Parameters
- **Horizontal:** Yes, stateless (except cache)
- **Min Pods:** 3
- **Max Pods:** 20
- **Scale Trigger:** CPU >70% OR request latency p99 >50ms
- **Cooldown:** 5 minutes

### Owner
**Team:** Quantitative Analytics Team  
**Primary:** quant-analytics-lead@algoiq.com  
**Secondary:** core-engineering@algoiq.com  
**Slack:** #eng-ganesh  
**On-Call Rotation:** Tier-2, shared with Lakshmi

---

## Lakshmi — Data Engine {#lakshmi}

### Purpose
Lakshmi is the **data management and persistence engine**, named after the goddess of wealth—reflecting that data is the ecosystem's most valuable asset. It provides a unified data access layer: ingesting, storing, versioning, and serving all reference data, market data archives, position data, and master data.

### Inputs
| Input | Source | Format | Frequency | Volume |
|-------|--------|--------|-----------|--------|
| Market Data Archive | Connector Hub | Protobuf/Parquet | Continuous | ~500MB/hr |
| Reference Data | Exchange Files, Vendors | CSV/JSON/XML | Daily | ~100MB |
| Master Data | Internal Systems | JSON | On change | ~5MB |
| Position Data | ODIN, TalkOffice | gRPC | Real-time | ~1MB/min |
| Corporate Actions | NSE/BSE feeds | XML | Daily | ~10MB |
| Strategy Definitions | Strategy Factory | JSON | On change | ~50KB |
| Engine Snapshots | All engines | gRPC | Configurable | ~200MB/day |

### Outputs
| Output | Consumer | Format | SLA |
|--------|----------|--------|-----|
| Reference Data | All engines | gRPC/REST | <10ms |
| Historical Market Data | SimuTrade, AI ALGO | gRPC Stream | <100ms per chunk |
| Position Snapshots | Vega, Ganesh, TalkOffice | gRPC | <50ms |
| Master Data | All products | gRPC | <10ms |
| Data Quality Reports | Monitoring Platform | JSON | Daily |
| Audit Trail | Chitragupta | gRPC Stream | Real-time |

### Dependencies
| Dependency | Purpose | Criticality | Fallback |
|------------|---------|-------------|----------|
| Connector Hub | Data ingress | P0 | Direct file feeds |
| PostgreSQL Cluster | Primary storage | P0 | Read replicas |
| Redis Cluster | Hot cache | P0 | In-memory |
| S3/MinIO | Cold storage/archive | P1 | Re-request from source |
| ClickHouse | Analytical queries | P1 | PostgreSQL fallback |
| Infrastructure Manager | Service discovery | P0 | Static config |

### API Specification

#### gRPC Services
```protobuf
service LakshmiData {
    rpc GetReferenceData(RefDataRequest) returns (RefDataResponse);
    rpc StreamMarketData(MarketDataRequest) returns (stream MarketDataChunk);
    rpc GetPositionSnapshot(PositionRequest) returns (PositionResponse);
    rpc GetMasterData(MasterDataRequest) returns (MasterDataResponse);
    rpc StoreSnapshot(SnapshotRequest) returns (SnapshotResponse);
    rpc QueryAnalytics(AnalyticsQuery) returns (AnalyticsResult);
    rpc GetDataQuality(DataQualityRequest) returns (DataQualityResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

#### REST Endpoints
| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/v1/data/reference/{type}/{key}` | Get reference data |
| GET | `/api/v1/data/market/{symbol}?from=&to=` | Market data query |
| GET | `/api/v1/data/positions?client=&asof=` | Position snapshot |
| GET | `/api/v1/data/masters/{entity}` | Master data |
| POST | `/api/v1/data/snapshot` | Store snapshot |

### Database Architecture

```
┌─────────────────────────────────┐
│         Lakshmi DB Cluster       │
├─────────────────────────────────┤
│  ┌──────────┐  ┌──────────┐     │
│  │ Primary   │──│ Standby 1 │    │  (Synchronous)
│  │ (RW)      │  │ (RO)      │    │
│  └──────────┘  └──────────┘     │
│       │                           │
│  ┌──────────┐  ┌──────────┐     │
│  │ Replica 1 │  │ Replica 2 │    │  (Asynchronous)
│  │ (RO)      │  │ (RO)      │    │
│  └──────────┘  └──────────┘     │
├─────────────────────────────────┤
│  ┌──────────┐  ┌──────────┐     │
│  │ ClickHouse│  │Redis      │    │
│  │ Analytical│  │Hot Cache  │    │
│  └──────────┘  └──────────┘     │
├─────────────────────────────────┤
│  ┌──────────────────┐           │
│  │ S3/MinIO Archive  │           │
│  └──────────────────┘           │
└─────────────────────────────────┘
```

### Data Retention Policy
| Data Type | Hot (Redis) | Warm (PG) | Cold (S3) | Archive (Glacier) |
|-----------|-------------|-----------|-----------|-------------------|
| Tick Data | 1 day | 30 days | 1 year | 7 years |
| OHLCV | 7 days | 1 year | 5 years | 10 years |
| Positions | 1 day | 90 days | 7 years | 10 years |
| Orders | 3 days | 90 days | 7 years | 10 years |
| Greeks | 1 day | 90 days | 1 year | — |
| Risk Metrics | 1 day | 1 year | 5 years | — |
| Master Data | Permanent | Permanent | 5 years | — |

### Health Checks
| Check | Endpoint | Interval | Critical |
|-------|----------|----------|----------|
| Liveness | `/health/live` | 10s | Yes |
| Readiness | `/health/ready` | 10s | Yes |
| PG Primary | Internal | 10s | Yes |
| PG Replica | Internal | 30s | No |
| Redis | Internal | 10s | Yes |
| S3 | Internal | 60s | No |
| ClickHouse | Internal | 60s | No |

### Recovery
| Scenario | Recovery | RTO | RPO |
|----------|----------|-----|-----|
| PG Primary failure | Promote standby | <30s | 0 |
| Redis failure | Rebuild from PG | <5min | 0 |
| Data corruption | Point-in-time recovery | <30min | <1min |
| Full cluster loss | Cross-region restore | <4hr | <5min |

### Owner
**Team:** Data Engineering Team  
**Primary:** data-engineering@algoiq.com  
**Slack:** #eng-lakshmi  
**On-Call:** Tier-2

---

## Suchak — Notification Engine {#suchak}

### Purpose
Suchak (Sanskrit for "messenger/informer") is the **notification and alerting engine**. It handles all outbound communications—alerts, trading calls, system notifications, client communications, and internal escalations across multiple channels.

### Inputs
| Input | Source | Format | Priority |
|-------|--------|--------|----------|
| Trading Signals | AI ALGO, AALAP | gRPC | High |
| System Alerts | Monitoring Platform | Webhook | Critical |
| Risk Violations | Rakshak, Vega | gRPC | Critical |
| Client Notifications | TalkOffice, AALAP | REST | Medium |
| Process Notifications | Algo Process Mgmt | REST | Medium |
| Market Alerts | VYUH Engine, SpreadWatch | gRPC | High |

### Outputs
| Channel | Technology | Rate Limit | Use Case |
|---------|------------|------------|----------|
| Push Notification | FCM / APNs | 10/sec/user | Trading calls, alerts |
| SMS | Twilio / Infobip | 5/min/user | Critical alerts |
| Email | SES / SendGrid | 50/hr/user | Reports, summaries |
| In-App | WebSocket | Unlimited | Real-time notifications |
| Slack | Webhook | 1/sec/channel | Internal alerts |
| Webhook | HTTP POST | 100/sec | External integrations |
| Voice Call | Twilio | 1/hr/user | Critical escalations |

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Kavach | Auth tokens for external services | P0 |
| Redis | Message queue and dedup | P0 |
| PostgreSQL | Template storage, audit | P1 |
| Infrastructure Manager | Service discovery | P0 |

### API Specification
```protobuf
service SuchakNotification {
    rpc SendNotification(NotificationRequest) returns (NotificationResponse);
    rpc SendBulk(BulkNotificationRequest) returns (stream BulkResponse);
    rpc GetDeliveryStatus(DeliveryRequest) returns (DeliveryResponse);
    rpc ManageSubscription(SubscriptionRequest) returns (SubscriptionResponse);
    rpc GetNotificationHistory(HistoryRequest) returns (HistoryResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Message Priority & SLA
| Priority | Description | Delivery SLA | Retry | Escalation |
|----------|-------------|--------------|-------|------------|
| P0-Critical | Risk violations, kill-switch | <1s | 5x (10s) | Voice call |
| P1-High | Trading signals, market alerts | <5s | 3x (30s) | SMS |
| P2-Medium | Reports, confirmations | <60s | 2x (5min) | Email |
| P3-Low | Newsletters, updates | <5min | 1x (1hr) | None |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 10s | Yes |
| Readiness | 10s | Yes |
| SMS Gateway | 60s | Yes |
| Email Gateway | 60s | No |
| Push Gateway | 60s | No |
| Message Queue Depth | 30s | Yes |
| Delivery Success Rate | 5min | Yes |

### Owner
**Team:** Platform Engineering  
**Primary:** platform-eng@algoiq.com  
**Slack:** #eng-suchak  
**On-Call:** Tier-2

---

## Surya — Execution Engine {#surya}

### Purpose
Surya (the Sun god—source of energy and action) is the **order execution engine**. It receives trading signals, converts them to executable orders, manages order lifecycle (placement → modification → cancellation → fill), handles order state machines, and provides execution quality analytics.

### Inputs
| Input | Source | Format | Latency Budget |
|-------|--------|--------|----------------|
| Trading Signals | AI ALGO, Strategy Factory | gRPC | 500μs |
| Market Data | Connector Hub | Multicast | 100μs |
| Position Updates | Lakshmi | gRPC | 1ms |
| Risk Checks | Vega, Rakshak | gRPC | 500μs |
| Order Modifications | ODIN, Delta XI | FIX | 1ms |

### Outputs
| Output | Consumer | Format | Latency Budget |
|--------|----------|--------|----------------|
| Orders (New/Modify/Cancel) | Connector Hub → Exchange | FIX 4.4 | 200μs |
| Execution Reports | Lakshmi, Chitragupta | gRPC | 500μs |
| Fill Notifications | ODIN, TalkOffice | gRPC | 1ms |
| Order State Changes | Monitoring | gRPC Stream | 500μs |
| Execution Quality | Lakshmi | gRPC | 10s (batch) |

### Order State Machine
```
               ┌─────────┐
               │  NEW    │
               └────┬────┘
                    │ Validate & Risk Check
         ┌──────────┼──────────┐
         ▼          ▼          ▼
    ┌─────────┐ ┌─────────┐ ┌──────────┐
    │REJECTED │ │ PENDING │ │QUEUED    │
    └─────────┘ └────┬────┘ └────┬─────┘
                     │            │
                     │ Accepted   │ Exchange Ack
                     ▼            ▼
               ┌──────────┐ ┌──────────┐
               │  OPEN    │ │ PENDING  │
               └────┬─────┘ │ REPLACE  │
                    │        └────┬─────┘
         ┌──────────┼──────┐     │
         ▼          ▼      ▼     ▼
    ┌─────────┐ ┌──────┐ ┌──────────┐
    │PARTIAL  │ │FILLED│ │REPLACED  │
    │FILL     │ └──────┘ └──────────┘
    └────┬────┘
         │ Remaining Qty > 0
         ▼
    ┌─────────┐
    │  OPEN   │ (Loop back)
    └─────────┘

    Any state ──► CANCELLED (upon user request or kill-switch)
    Any state ──► EXPIRED (EOD)
```

### Dependencies
| Dependency | Purpose | Criticality | Circuit Breaker |
|------------|---------|-------------|-----------------|
| Connector Hub | Exchange connectivity | P0 | 3 failures/10s |
| Vega | Pre-trade risk checks | P0 | Fail-closed |
| Rakshak | Position limits, kill-switch | P0 | Fail-closed |
| Lakshmi | Position reference | P0 | Retry with cache |
| Redis | Order state cache | P0 | In-memory fallback |

### API Specification
```protobuf
service SuryaExecution {
    rpc PlaceOrder(OrderRequest) returns (OrderResponse);
    rpc ModifyOrder(ModifyRequest) returns (ModifyResponse);
    rpc CancelOrder(CancelRequest) returns (CancelResponse);
    rpc GetOrderStatus(OrderStatusRequest) returns (OrderStatusResponse);
    rpc GetOrderBook(OrderBookRequest) returns (OrderBookResponse);
    rpc GetExecutionReport(stream ExecutionReport);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Performance Requirements
| Metric | Target |
|--------|--------|
| Order validation + risk check | <500μs (p99) |
| Order placement latency | <1ms end-to-end (p99) |
| Throughput | 50K orders/sec per pod |
| State machine transitions | <100μs per transition |
| Reject rate (system) | <0.001% |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 5s | Yes |
| Readiness | 5s | Yes |
| Vega connectivity | 5s | Yes |
| Rakshak connectivity | 5s | Yes |
| Connector Hub connectivity | 5s | Yes |
| Order queue depth | 1s | Yes |
| Reject rate | 10s | Yes |

### Recovery
| Scenario | Recovery |
|----------|----------|
| Order stuck in PENDING | Auto-cancel after 30s timeout |
| Risk engine unavailable | Fail-closed: reject all orders |
| Exchange disconnection | Buffer orders; auto-cancel on reconnect |
| Duplicate order detection | Idempotency key prevents duplicates |

### Owner
**Team:** Core Trading Systems  
**Primary:** core-trading@algoiq.com  
**Slack:** #eng-surya  
**On-Call:** Tier-1 (critical)

---

## Vega — Risk Engine {#vega}

### Purpose
Vega (named after the options Greek measuring volatility sensitivity) is the **real-time risk management engine**. It computes pre-trade and post-trade risk metrics, enforces risk limits, manages exposure monitoring, and provides risk analytics across all trading activities.

### Inputs
| Input | Source | Format | Latency Requirement |
|-------|--------|--------|---------------------|
| Pre-trade Risk Request | Surya | gRPC | <100μs |
| Positions | Lakshmi | gRPC Stream | Real-time |
| Market Data | Connector Hub | gRPC Stream | Real-time |
| Greeks | Ganesh | gRPC | Real-time |
| Risk Limits Config | Lakshmi | gRPC | On change |
| Margin Requirements | External (SPAN) | File/FIX | Daily + intraday |

### Risk Checks (Pre-Trade)
| Check | Description | Complexity | Blocking |
|-------|-------------|------------|----------|
| Order Value Limit | Max value per order | O(1) | Yes |
| Quantity Limit | Max quantity per order | O(1) | Yes |
| Price Band | Order price within allowed band | O(1) | Yes |
| Cumulative Exposure | Total exposure across positions | O(n) | Yes |
| Concentration Risk | Single instrument/segment exposure | O(1) | Yes |
| Turnover Limit | Daily turnover cap | O(1) | Yes |
| Loss Limit | Daily realized loss limit | O(1) | Yes |
| Margin Check | Sufficient margin available | O(1) | Yes |
| Trading Ban | Symbol/client on ban list | O(1) | Yes |
| Circuit Limits | Exchange-level circuit filters | O(1) | Yes |
| Kill-Switch | Global/segment kill-switch active | O(1) | Yes |

### Risk Checks (Post-Trade)
| Check | Description | Interval | Action |
|-------|-------------|----------|--------|
| VaR Breach | VaR exceeds threshold | Continuous | Alert → Squaring |
| Stress Loss | Stress scenario loss > limit | 5min | Alert |
| Leverage Ratio | Leverage above limit | Continuous | Alert → Restrict |
| Liquidity Risk | Position > X% of ADV | 15min | Alert |
| Correlation Risk | Portfolio correlation spike | 15min | Alert |
| Sector Concentration | Sector weight > limit | Continuous | Alert |

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Connector Hub | Market data | P0 |
| Lakshmi | Positions, risk config | P0 |
| Ganesh | Greeks, risk metrics | P0 |
| Rakshak | Enforcement coordination | P0 |
| Redis | Risk state cache | P0 |
| Kavach | Auth | P0 |

### API Specification
```protobuf
service VegaRisk {
    rpc PreTradeCheck(PreTradeRequest) returns (PreTradeResponse);
    rpc PostTradeCheck(PostTradeRequest) returns (PostTradeResponse);
    rpc GetRiskSnapshot(RiskSnapshotRequest) returns (RiskSnapshotResponse);
    rpc UpdateRiskLimits(RiskLimitRequest) returns (RiskLimitResponse);
    rpc GetExposureReport(ExposureRequest) returns (ExposureResponse);
    rpc ActivateKillSwitch(KillSwitchRequest) returns (KillSwitchResponse);
    rpc StreamRiskViolations(ViolationRequest) returns (stream ViolationEvent);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Kill-Switch Hierarchy
```
Level 1: Global      — Halt all trading across all strategies, clients, segments
Level 2: Segment     — Halt trading in specific segment (e.g., F&O, Cash)
Level 3: Strategy    — Halt specific strategy only
Level 4: Client      — Halt all trading for specific client
Level 5: Symbol      — Halt trading in specific symbol/contract
Level 6: Direction   — Halt Buy-only or Sell-only
```

### Performance Requirements
| Metric | Target |
|--------|--------|
| Pre-trade check latency | <100μs (p99) |
| Throughput | 100K checks/sec per pod |
| Kill-switch propagation | <10ms system-wide |
| Risk snapshot computation | <50ms |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 5s | Yes |
| Readiness | 5s | Yes |
| Lakshmi | 5s | Yes |
| Ganesh | 5s | Yes |
| Kill-switch propagation test | 60s | Yes |

### Owner
**Team:** Risk Engineering  
**Primary:** risk-eng@algoiq.com  
**Slack:** #eng-vega  
**On-Call:** Tier-1 (critical)

---

## Garuda — Gateway Engine {#garuda}

### Purpose
Garuda (the divine eagle, carrier of Vishnu) is the **external API gateway and integration engine**. It serves as the unified entry point for all external API consumers, handling authentication, rate limiting, request routing, protocol translation, and API versioning.

### Inputs
| Input | Source | Format |
|-------|--------|--------|
| External API Requests | Clients, Partners, Vendors | REST, WebSocket, FIX |
| Webhook Callbacks | External Services | HTTP POST |
| File Uploads | External Systems | SFTP, S3 |

### Outputs
| Output | Consumer | Format |
|--------|----------|--------|
| Routed Requests | All internal engines | gRPC |
| API Responses | External clients | REST/JSON |
| WebSocket Streams | External subscribers | WebSocket |
| Rate Limit Events | Monitoring | Metrics |

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Kavach | Authentication & authorization | P0 |
| Infrastructure Manager | Service discovery | P0 |
| Redis | Rate limiting, session cache | P0 |
| Chitragupta | API audit | P0 |

### API Specification
```protobuf
service GarudaGateway {
    rpc ProxyRequest(GatewayRequest) returns (GatewayResponse);
    rpc RegisterRoute(RouteConfig) returns (RouteResponse);
    rpc GetAPIMetrics(APIMetricsRequest) returns (APIMetricsResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Rate Limiting Tiers
| Tier | Requests/min | Burst | Concurrent | Users |
|------|-------------|-------|------------|-------|
| Platinum | 10,000 | 500 | 50 | Institutional clients |
| Gold | 5,000 | 200 | 25 | HNI clients |
| Silver | 1,000 | 50 | 10 | Retail clients |
| Internal | Unlimited | — | 100 | Internal services |
| Partner | 20,000 | 1000 | 100 | API partners |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 10s | Yes |
| Readiness | 10s | Yes |
| Kavach | 10s | Yes |
| All upstream routes | 30s | No |
| Rate limit state | 60s | No |

### Owner
**Team:** Platform Engineering  
**Primary:** platform-eng@algoiq.com  
**Slack:** #eng-garuda  
**On-Call:** Tier-1

---

## Kavach — Security Engine {#kavach}

### Purpose
Kavach (Sanskrit for "armor/protection") is the **security and authentication engine**. It handles authentication (SSO, MFA), authorization (RBAC), token management, API key validation, and session management for the entire ecosystem.

### Inputs
| Input | Source | Format |
|-------|--------|--------|
| Login Requests | Garuda, Web UIs | REST/gRPC |
| Token Validation | All engines | gRPC |
| Permission Checks | All engines | gRPC |
| API Key Requests | External systems | REST |
| User Provisioning | HR System (LDAP) | SCIM/Sync |

### Outputs
| Output | Consumer | Format |
|--------|----------|--------|
| JWT/Access Tokens | Clients, Engines | JWT |
| Refresh Tokens | Clients | Opaque token |
| Authorization Decisions | All engines | gRPC (bool + context) |
| Audit Events | Chitragupta | gRPC Stream |
| Session Data | Redis | Serialized |

### Authentication Flow
```
Client                Garuda              Kavach              LDAP/SSO
  │                     │                   │                    │
  │ 1. Login Request    │                   │                    │
  │────────────────────►│                   │                    │
  │                     │ 2. Auth Request   │                    │
  │                     │──────────────────►│                    │
  │                     │                   │ 3. Validate Creds  │
  │                     │                   │───────────────────►│
  │                     │                   │ 4. Creds Valid     │
  │                     │                   │◄───────────────────│
  │                     │                   │                    │
  │                     │ 5. JWT + Refresh  │                    │
  │                     │◄──────────────────│                    │
  │ 6. JWT + Refresh    │                   │                    │
  │◄────────────────────│                   │                    │
  │                     │                   │                    │
  │ 7. API Call + JWT   │                   │                    │
  │────────────────────►│                   │                    │
  │                     │ 8. Validate Token │                    │
  │                     │──────────────────►│                    │
  │                     │ 9. Token Valid    │                    │
  │                     │◄──────────────────│                    │
  │                     │                   │                    │
  │                     │ 10. Permission Check                   │
  │                     │───────────────────►│                   │
  │                     │ 11. Authorized     │                   │
  │                     │◄───────────────────│                   │
  │ 12. API Response    │                   │                    │
  │◄────────────────────│                   │                    │
```

### RBAC Model
| Role | Description | Access Scope |
|------|-------------|--------------|
| SuperAdmin | Full system access | All |
| Admin | Platform administration | System config, users |
| RiskManager | Risk oversight | Risk config, kill-switch |
| Compliance | Regulatory compliance | Audit, reports |
| StrategyHead | Strategy management | Strategy lifecycle |
| QuantDeveloper | Strategy development | Strategy Factory, SimuTrade |
| Trader | Trading operations | ODIN, TalkDelta, execution |
| Dealer | Order execution | ODIN, order placement |
| RMS | Risk management system | RMS checks, position mgmt |
| BackOffice | Operations | TalkOffice, reconciliation |
| Client | End client | Portfolio view, reports, calls |
| Viewer | Read-only access | All (read-only) |
| Auditor | Compliance audit | All audit logs |

### API Specification
```protobuf
service KavachSecurity {
    rpc Authenticate(AuthRequest) returns (AuthResponse);
    rpc ValidateToken(TokenRequest) returns (TokenResponse);
    rpc RefreshToken(RefreshRequest) returns (RefreshResponse);
    rpc CheckPermission(PermissionRequest) returns (PermissionResponse);
    rpc CreateAPIKey(APIKeyRequest) returns (APIKeyResponse);
    rpc RevokeAPIKey(RevokeRequest) returns (RevokeResponse);
    rpc GetSessionInfo(SessionRequest) returns (SessionResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Token Specification
| Attribute | Access Token | Refresh Token |
|-----------|-------------|---------------|
| Format | JWT (RS256) | Opaque (UUIDv7) |
| Lifetime | 15 minutes | 7 days |
| Rotation | Per request | On use |
| Storage | Authorization header | Secure HTTP-only cookie |
| Claims | sub, roles, perms, exp, iat, jti | — |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 10s | Yes |
| Readiness | 10s | Yes |
| LDAP/SSO | 30s | Yes |
| Redis (token store) | 10s | Yes |
| PostgreSQL (user store) | 10s | Yes |

### Owner
**Team:** Security Engineering  
**Primary:** security-eng@algoiq.com  
**Slack:** #eng-kavach  
**On-Call:** Tier-1

---

## Rakshak — Guard Engine {#rakshak}

### Purpose
Rakshak (Sanskrit for "protector/guard") is the **safety guard engine**. It acts as a protective layer that enforces hard limits, detects anomalies, prevents catastrophic failures, and provides circuit-breaking capabilities independent of the risk engine. It is the "last line of defense."

### Inputs
| Input | Source | Format |
|-------|--------|--------|
| Order Stream | Surya | gRPC Stream |
| Position Updates | Lakshmi | gRPC Stream |
| Market Data | Connector Hub | gRPC Stream |
| Kill-Switch Commands | Vega, Manual | gRPC/REST |
| Anomaly Signals | Ganesh, VYUH | gRPC |

### Outputs
| Output | Consumer | Format |
|--------|----------|--------|
| Block/Allow Decisions | Surya | gRPC (<50μs) |
| Kill-Switch Propagation | All engines | Broadcast |
| Anomaly Alerts | Suchak, Monitoring | gRPC |
| Guard State | Chitragupta | gRPC Stream |

### Guard Rules (Hard Limits)
| Rule | Parameter | Action |
|------|-----------|--------|
| Max Order Value | ₹50 Cr per order | Block + Alert |
| Max Daily Turnover | ₹500 Cr per client | Block + Alert |
| Max Position Value | ₹200 Cr per symbol | Block + Alert |
| Max Loss Per Day | ₹10 Cr per strategy | Kill strategy |
| Max Drawdown | 25% from peak | Kill strategy |
| Max Message Rate | 1000 msg/sec per client | Throttle |
| Max Open Orders | 500 per client | Reject new |
| Fat Finger Check | >10x avg order size | Hold for review |
| Price Spike | >5% in 1 second | Block orders in symbol |
| Stale Data | No data >5 seconds | Block all orders |

### Circuit Breaker States
```
          ┌──────────┐
          │  CLOSED  │ (Normal operation)
          └─────┬────┘
                │ Error rate > threshold
                ▼
          ┌──────────┐
          │   OPEN   │ (All requests blocked)
          └─────┬────┘
                │ Timeout expires
                ▼
          ┌──────────────┐
          │ HALF-OPEN    │ (Limited probing)
          └──────┬───────┘
                 │
        ┌────────┼────────┐
        │ Success         │ Failure
        ▼                 ▼
   ┌──────────┐    ┌──────────┐
   │  CLOSED  │    │   OPEN   │
   └──────────┘    └──────────┘
```

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Redis | State storage | P0 |
| Surya | Order stream | P0 |
| Vega | Coordination | P0 |
| Lakshmi | Reference data | P0 |
| Kavach | Auth | P0 |

### Performance Requirements
| Metric | Target |
|--------|--------|
| Decision latency | <50μs (p99) |
| Kill-switch propagation | <10ms |
| Throughput | 500K decisions/sec |
| False positive rate | <0.0001% |

### Owner
**Team:** Risk Engineering  
**Primary:** risk-eng@algoiq.com  
**Slack:** #eng-rakshak  
**On-Call:** Tier-1 (critical)

---

## Manthan — ML/AI Engine {#manthan}

### Purpose
Manthan (Sanskrit for "churning"—the churning of the ocean) is the **machine learning and AI engine**. It handles model training, serving, experiment tracking, feature engineering, and MLOps for all AI-powered features across the ecosystem.

### Inputs
| Input | Source | Format |
|-------|--------|--------|
| Training Data | Lakshmi | gRPC Stream / S3 |
| Feature Specifications | Strategy Factory | JSON |
| Model Configurations | MLflow | YAML |
| Inference Requests | AI ALGO, TalkDelta AI | gRPC |
| Labels / Feedback | AI ALGO, Traders | gRPC |

### Outputs
| Output | Consumer | Format |
|--------|----------|--------|
| Model Predictions | AI ALGO, TalkDelta AI | gRPC |
| Trained Models | S3 / Model Registry | Pickle/ONNX |
| Feature Vectors | Lakshmi | Parquet |
| Experiment Results | MLflow | Metrics |
| Drift Reports | Monitoring | JSON |

### Served Models
| Model | Type | Framework | Latency SLA | Update Freq |
|-------|------|-----------|-------------|-------------|
| Volatility Predictor | LSTM/Transformer | PyTorch | <50ms | Daily |
| Price Direction | XGBoost/LightGBM | ONNX | <10ms | Weekly |
| Regime Classifier | Random Forest | ONNX | <10ms | Monthly |
| Anomaly Detector | Isolation Forest | ONNX | <5ms | Weekly |
| Sentiment Analyzer | BERT/DistilBERT | PyTorch | <100ms | Weekly |
| Strategy Optimizer | Genetic Algorithm | Python | <5sec | On-demand |
| Options Fair Value | Neural Network | PyTorch | <20ms | Daily |
| Volume Predictor | Prophet/TFT | PyTorch | <50ms | Daily |

### MLOps Pipeline
```
Raw Data (Lakshmi)
      │
      ▼
Feature Engineering (Spark/Flink)
      │
      ▼
Feature Store (Feast)
      │
      ├──► Training Pipeline (Kubeflow)
      │         │
      │         ▼
      │    Model Training (PyTorch/XGBoost)
      │         │
      │         ▼
      │    Model Validation
      │         │
      │         ▼
      │    Model Registry (MLflow)
      │         │
      │         ├──► Deploy (Triton Inference Server)
      │         │         │
      │         │         ▼
      │         │    Inference Service (gRPC)
      │         │
      │         └──► Monitor (Drift Detection)
      │
      └──► Real-time Features (Redis/Feast Online)
```

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Lakshmi | Training data | P0 |
| S3/MinIO | Model storage | P0 |
| MLflow | Experiment tracking | P0 |
| Kubeflow | Pipeline orchestration | P0 |
| Triton Server | Model serving | P0 |
| Feast | Feature store | P1 |
| GPU Cluster | Training acceleration | P1 |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 10s | Yes |
| Readiness | 10s | Yes |
| Triton Server | 10s | Yes |
| MLflow | 30s | No |
| GPU availability | 60s | No |
| Model drift | 1hr | No |

### Owner
**Team:** AI/ML Research  
**Primary:** ml-research@algoiq.com  
**Slack:** #eng-manthan  
**On-Call:** Tier-2

---

## Chitragupta — Audit Engine {#chitragupta}

### Purpose
Chitragupta (the divine record-keeper) is the **audit and logging engine**. It captures, stores, indexes, and provides query access to all audit-relevant events across the ecosystem for compliance, debugging, and forensic analysis.

### Inputs
| Input | Source | Format |
|-------|--------|--------|
| Order Events | Surya | gRPC Stream |
| Execution Reports | Surya, ODIN | gRPC Stream |
| Risk Decisions | Vega, Rakshak | gRPC Stream |
| Auth Events | Kavach | gRPC Stream |
| API Requests | Garuda | gRPC Stream |
| Configuration Changes | All engines | gRPC Stream |
| User Actions | Web UIs | gRPC |
| System Events | All engines | gRPC Stream |

### Audit Categories
| Category | Retention | Storage | Immutable |
|----------|-----------|---------|-----------|
| Trading (orders, fills) | 10 years | PostgreSQL → S3 | Yes |
| Risk (decisions, violations) | 10 years | PostgreSQL → S3 | Yes |
| Authentication | 5 years | Elasticsearch → S3 | Yes |
| Configuration | Permanent | PostgreSQL | Yes (blockchain hash) |
| API Access | 3 years | Elasticsearch → S3 | Yes |
| User Activity | 3 years | Elasticsearch → S3 | Yes |
| System Health | 1 year | Elasticsearch | No |
| Debug Logs | 30 days | Loki | No |

### Immutability
All audit records are:
1. Written to an append-only PostgreSQL table
2. Hashed (SHA-256) with previous record hash (blockchain-style chaining)
3. Periodically archived to WORM (Write-Once-Read-Many) S3 storage
4. Digitally signed for tamper detection

### API Specification
```protobuf
service ChitraguptaAudit {
    rpc RecordEvent(EventRequest) returns (EventResponse);
    rpc QueryEvents(QueryRequest) returns (stream EventRecord);
    rpc GetAuditTrail(AuditTrailRequest) returns (stream EventRecord);
    rpc VerifyIntegrity(IntegrityRequest) returns (IntegrityResponse);
    rpc GetComplianceReport(ComplianceRequest) returns (ComplianceResponse);
    rpc HealthCheck(HealthRequest) returns (HealthResponse);
}
```

### Dependencies
| Dependency | Purpose | Criticality |
|------------|---------|-------------|
| Kafka | Event ingestion buffer | P0 |
| PostgreSQL | Immutable audit store | P0 |
| Elasticsearch | Searchable audit index | P0 |
| S3 (WORM) | Long-term archive | P1 |
| Kavach | Auth for query access | P0 |

### Health Checks
| Check | Interval | Critical |
|-------|----------|----------|
| Liveness | 10s | Yes |
| Readiness | 10s | Yes |
| Kafka | 10s | Yes |
| PostgreSQL | 10s | Yes |
| Elasticsearch | 30s | Yes |
| Event lag | 30s | Yes |

### Owner
**Team:** Platform Engineering / Compliance  
**Primary:** platform-eng@algoiq.com  
**Slack:** #eng-chitragupta  
**On-Call:** Tier-2

---

## Inter-Engine Communication {#inter-engine-communication}

### Protocol Preference
| Pattern | Protocol | Use Case |
|---------|----------|----------|
| Request-Response | gRPC Unary | Query, validation, single operation |
| Streaming (server) | gRPC Server Streaming | Real-time data push, event streams |
| Streaming (bidirectional) | gRPC Bidi Streaming | Order flow, negotiation |
| Fire-and-Forget | gRPC + async | Audit events, logs |
| Publish-Subscribe | Kafka | Multi-consumer event distribution |
| Request-Response (external) | REST/JSON | External API, webhooks |

### Service Mesh
- **Technology:** Istio + Envoy
- **Features:** mTLS, traffic splitting, circuit breaking, retries, timeouts
- **Observability:** Envoy metrics → Prometheus, traces → Jaeger

### Communication Matrix
```
          GAN LAK SUC SUR VEG GAR KAV RAK MAN CHI
GANESh     -  GR  -   -   GR  -   -   GR  GR  GR
LAKSHMI   GR  -   -   GR  GR  -   -   GR  GR  GR
SUCHAK    -   -   -   -   GR  -   GR  -   -   GR
SURYA     -   GR  -   -   GR  -   -   GR  -   GR
VEGA      GR  GR  GR  GR  -   -   -   GR  -   GR
GARUDA    -   -   -   -   -   -   GR  -   -   GR
KAVACH    -   -   -   -   -   GR  -   -   -   GR
RAKSHAK   -   GR  -   GR  GR  -   -   -   -   GR
MANTHAN   GR  GR  -   -   -   -   -   -   -   GR
CHITRAGUPTA - -   -   -   -   -   -   -   -   -
```
GR = gRPC communication active

---

## Engine Deployment Model {#deployment-model}

### Container Orchestration
- **Platform:** Kubernetes (EKS/AKS/GKE)
- **Pod Distribution:** Multi-AZ, anti-affinity rules
- **Resource Limits:** Defined per engine in Helm charts
- **Auto-scaling:** HPA (CPU/Memory/Custom metrics)
- **Node Pools:** Dedicated pools for latency-sensitive engines (Surya, Vega, Rakshak)

### Environment Configuration
| Environment | Scaling | Redundancy | Data Isolation |
|-------------|---------|------------|----------------|
| Production | Full HA (min 3 pods) | Multi-AZ | Strict |
| UAT | Reduced (min 2 pods) | Single-AZ | Separate DB |
| Staging | Minimal (min 1 pod) | None | Separate DB |
| Development | On-demand | None | Shared Dev DB |

### Health Endpoint Standard
Every engine MUST expose:
```
GET  /health/live     → 200 OK (process alive)
GET  /health/ready    → 200 OK (ready to serve)
GET  /health/metrics  → Prometheus metrics
GET  /health/info     → JSON: version, build, commit, uptime
```

### Logging Standard
- **Format:** JSON (structured)
- **Levels:** TRACE, DEBUG, INFO, WARN, ERROR, FATAL, AUDIT
- **Fields (required):** timestamp, level, engine, instance_id, trace_id, message
- **Fields (optional):** user_id, order_id, symbol, duration_ms, error_code

---

> **Next:** See [InfrastructureArchitecture.md](InfrastructureArchitecture.md) for infrastructure design.
