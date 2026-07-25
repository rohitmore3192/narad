# AlgoIQ Ecosystem — Product Catalog

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Product Management  
> **Audience:** All Stakeholders, Engineering, Sales, Support

---

## Table of Contents

1. [Overview](#overview)
2. [Product Matrix](#product-matrix)
3. [Trading Platforms](#trading-platforms)
4. [Analytics & Research](#analytics--research)
5. [Strategy & Governance](#strategy--governance)
6. [Infrastructure & Connectivity](#infrastructure--connectivity)
7. [Training & Simulation](#training--simulation)
8. [Knowledge & Documentation](#knowledge--documentation)
9. [Dependency Map](#dependency-map)
10. [Status Definitions](#status-definitions)

---

## Overview

The AlgoIQ Ecosystem comprises **22 products** spanning the entire algorithmic trading lifecycle—from market research and strategy design through live execution, monitoring, and continuous improvement. Each product is purpose-built, modular, and interoperable via the **Connector Hub** and common infrastructure layer.

---

## Product Matrix

| # | Product | Category | Status | Criticality | Users |
|---|---------|----------|--------|-------------|-------|
| 1 | ODIN Trading Platform | Trading Platform | Production | P0 | Traders, RMS |
| 2 | TalkDelta | Analytics | Production | P0 | Traders, Analysts |
| 3 | TalkOptions | Analytics | Production | P1 | Options Traders |
| 4 | TalkOffice | Operations | Production | P0 | Back-Office, RMS |
| 5 | AI ALGO | Strategy Engine | Production | P0 | Quants, Traders |
| 6 | Strategy Factory | Strategy Engine | Production | P0 | Quants, Developers |
| 7 | Kuber Alpha | Portfolio | Production | P0 | Portfolio Managers |
| 8 | Delta XI | Execution | Production | P0 | Traders |
| 9 | VYUH Engine | Analytics | Production | P1 | Quant Analysts |
| 10 | Theta Yantra | Analytics | Production | P1 | Options Strategists |
| 11 | SpreadWatch | Monitoring | Production | P1 | Options Traders |
| 12 | TalkDelta AI | AI/ML | UAT | P1 | Researchers |
| 13 | SimuTrade | Simulation | Production | P1 | Quants, Traders |
| 14 | Trading Simulator | Simulation | Production | P2 | Trainees, Clients |
| 15 | AALAP Trading Calls | Advisory | Production | P0 | Clients, Advisors |
| 16 | DXCC | Clearing | Production | P0 | Clearing, RMS |
| 17 | Algo Process Management | Governance | Production | P0 | Compliance, Ops |
| 18 | Strategy Governance System | Governance | Production | P0 | Risk, Compliance |
| 19 | Connector Hub | Infrastructure | Production | P0 | Engineering |
| 20 | Infrastructure Manager | Infrastructure | Production | P0 | DevOps, SRE |
| 21 | Monitoring Platform | Infrastructure | Production | P0 | SRE, Support |
| 22 | Knowledge Base | Documentation | Production | P2 | All |
| 23 | Architecture Explorer | Documentation | Production | P2 | Engineering |

---

## Trading Platforms

### 1. ODIN Trading Platform

| Attribute | Detail |
|-----------|--------|
| **Category** | Trading Platform |
| **Purpose** | Primary order management and execution platform for equities, derivatives, currency, and commodity segments. ODIN connects to multiple exchanges (NSE, BSE, MCX, NCDEX) and provides a unified interface for order routing, position management, and RMS controls. |
| **Target Users** | Traders, Dealers, Risk Managers, RMS Administrators |
| **Key Features** | Multi-exchange order routing, real-time position keeping, pre-trade RMS checks, basket orders, spread orders, cover orders, bracket orders, market depth visualization, order slicing, algo order support, comprehensive trade blotter, integrated margin calculator |
| **Dependencies** | Connector Hub, Infrastructure Manager, Monitoring Platform |
| **Interfaces** | Exchange APIs (NSE/BSE/MCX/NCDEX), WebSocket (market data), REST (order management), FIX 4.4 (institutional) |
| **Database** | PostgreSQL (positions), Redis (cache), InfluxDB (metrics) |
| **Status** | Production — Active |
| **Version** | 5.3.2 |
| **SLA** | 99.99% uptime during market hours |

---

### 4. TalkOffice

| Attribute | Detail |
|-----------|--------|
| **Category** | Operations |
| **Purpose** | Back-office and middle-office operations suite handling trade reconciliation, settlement, P&L computation, client reporting, margin utilization tracking, and regulatory reporting. Acts as the bridge between trading and finance. |
| **Target Users** | Back-Office Team, Finance, RMS, Compliance, Operations Managers |
| **Key Features** | T+1 trade reconciliation, exchange obligation matching, fund payout processing, client ledger management, margin shortfall alerts, DP billing, contract note generation, GST computation, SEBI reporting, audit trail, bulk upload processing |
| **Dependencies** | Connector Hub, ODIN Trading Platform, DXCC, Infrastructure Manager |
| **Interfaces** | Exchange BO files, CDSL/NSDL APIs, Bank APIs, GST Portal |
| **Database** | PostgreSQL (core), Redis (queue), Elasticsearch (logs) |
| **Status** | Production — Active |
| **Version** | 4.1.0 |
| **SLA** | 99.9% uptime, T+1 settlement by 11:00 AM |

---

## Analytics & Research

### 2. TalkDelta

| Attribute | Detail |
|-----------|--------|
| **Category** | Analytics |
| **Purpose** | Comprehensive derivatives analytics platform providing real-time option Greeks computation, volatility surface analysis, payoff visualizations, and scenario modeling. Powers informed trading decisions through quantitative metrics. |
| **Target Users** | Options Traders, Derivatives Analysts, Quants, Portfolio Managers |
| **Key Features** | Real-time Greeks (Delta, Gamma, Theta, Vega, Rho), implied volatility computation, volatility skew/smile charts, option chain analytics, payoff diagrams, open interest analysis, PCR analysis, max pain calculation, rollover analysis, strategy builder with P&L simulation, correlation matrix, heat maps |
| **Dependencies** | Connector Hub (market data), Theta Yantra, SpreadWatch |
| **Interfaces** | WebSocket (live data), REST (analytics API) |
| **Database** | PostgreSQL (analytics storage), Redis (real-time cache), InfluxDB (time-series) |
| **Status** | Production — Active |
| **Version** | 3.2.5 |

---

### 3. TalkOptions

| Attribute | Detail |
|-----------|--------|
| **Category** | Analytics |
| **Purpose** | Specialized options trading analytics focused on strategy construction, multi-leg analysis, and options-specific risk metrics. Includes an interactive option chain with advanced filtering and strategy recommendations. |
| **Target Users** | Options Traders, HNI Desk, Advisory Teams |
| **Key Features** | Multi-leg strategy builder, strategy Greeks aggregation, scenario analysis, what-if modeling, option chain with custom filters, open interest build-up alerts, unusual activity detection, options flow analysis, FII/DII activity tracking, earnings play analysis, weekly/monthly expiry analytics |
| **Dependencies** | TalkDelta, Connector Hub, Theta Yantra |
| **Interfaces** | WebSocket, REST |
| **Database** | Shared with TalkDelta |
| **Status** | Production — Active |
| **Version** | 2.8.1 |

---

### 9. VYUH Engine

| Attribute | Detail |
|-----------|--------|
| **Category** | Analytics Engine |
| **Purpose** | Advanced pattern recognition and market microstructure analysis engine. Detects technical patterns, order flow anomalies, and market regime shifts using statistical and machine learning models. |
| **Target Users** | Quant Analysts, Strategy Developers, Researchers |
| **Key Features** | Pattern recognition (head & shoulders, flags, wedges, etc.), market regime classification (trending/ranging/volatile), order flow imbalance detection, volume profile analysis, VWAP deviation alerts, anomaly scoring, market depth clustering, sector rotation signals |
| **Dependencies** | Connector Hub, Lakshmi (data), Surya (execution) |
| **Interfaces** | REST API, WebSocket stream, gRPC (internal) |
| **Database** | PostgreSQL, ClickHouse (analytical queries) |
| **Status** | Production — Active |
| **Version** | 2.1.0 |

---

### 10. Theta Yantra

| Attribute | Detail |
|-----------|--------|
| **Category** | Analytics Engine |
| **Purpose** | Specialized theta and time-decay analytics engine. Models options time decay, computes optimal theta harvesting strategies, and provides temporal risk decomposition for options portfolios. |
| **Target Users** | Options Strategists, Theta Traders, Portfolio Managers |
| **Key Features** | Theta decay curves, time-weighted Greeks, theta/gamma ratio optimization, optimal holding period computation, calendar spread analysis, diagonal spread modeling, theta-neutral portfolio construction, weekend decay modeling, event-volatility-adjustment |
| **Dependencies** | Connector Hub, TalkDelta, Lakshmi |
| **Interfaces** | REST API, gRPC |
| **Database** | PostgreSQL, InfluxDB |
| **Status** | Production — Active |
| **Version** | 1.7.3 |

---

### 11. SpreadWatch

| Attribute | Detail |
|-----------|--------|
| **Category** | Monitoring / Analytics |
| **Purpose** | Real-time spread monitoring and arbitrage opportunity detection system. Tracks spread relationships across instruments, exchanges, and calendar contracts to identify mispricing and execution opportunities. |
| **Target Users** | Arbitrage Traders, Options Traders, Market Makers |
| **Key Features** | Real-time spread tracking, calendar spread analysis, inter-exchange arbitrage detection, put-call parity violation alerts, box spread pricing, butterfly spread valuation, synthetic position equivalence checks, spread fair value computation, execution cost-adjusted opportunities, spread history and mean-reversion signals |
| **Dependencies** | Connector Hub, TalkDelta, Delta XI |
| **Interfaces** | WebSocket, REST |
| **Database** | Redis (fast cache), PostgreSQL (history), InfluxDB (metrics) |
| **Status** | Production — Active |
| **Version** | 1.4.2 |

---

### 12. TalkDelta AI

| Attribute | Detail |
|-----------|--------|
| **Category** | AI / Machine Learning |
| **Purpose** | AI-powered analytics layer that enhances TalkDelta with predictive capabilities. Uses deep learning for volatility forecasting, regime prediction, sentiment analysis, and anomaly detection. |
| **Target Users** | Quant Researchers, Strategy Developers, Senior Traders |
| **Key Features** | Volatility surface prediction (LSTM/Transformer), market sentiment from news/social media, anomaly detection in order flow, regime change probability models, options mispricing detection, reinforcement learning for strategy optimization, NLP for RBI/macro event parsing, auto-Greeks calibration |
| **Dependencies** | TalkDelta, Connector Hub, Lakshmi, Manthan |
| **Interfaces** | REST API (model serving), gRPC (training pipeline) |
| **Database** | PostgreSQL, S3 (model artifacts), MLflow (experiment tracking) |
| **Status** | UAT — Final validation |
| **Version** | 0.9.4 |

---

## Strategy & Governance

### 5. AI ALGO

| Attribute | Detail |
|-----------|--------|
| **Category** | Strategy Engine |
| **Purpose** | AI-powered algorithmic strategy generation and execution platform. Combines quantitative modeling with machine learning to create, backtest, optimize, and execute trading strategies across asset classes. |
| **Target Users** | Quant Traders, Algo Developers, Portfolio Managers |
| **Key Features** | Genetic algorithm for strategy evolution, automated feature engineering, walk-forward optimization, Monte Carlo robustness testing, multi-objective optimization (Sharpe, drawdown, win rate), strategy ensemble creation, dynamic parameter adaptation, regime-based strategy switching, paper trading bridge, production deployment pipeline |
| **Dependencies** | Strategy Factory, Connector Hub, Lakshmi, Ganesh, Surya, Suchak |
| **Interfaces** | REST API, gRPC, WebSocket (live signals) |
| **Database** | PostgreSQL, MLflow, Kafka (event stream) |
| **Status** | Production — Active |
| **Version** | 3.5.0 |

---

### 6. Strategy Factory

| Attribute | Detail |
|-----------|--------|
| **Category** | Strategy Development Platform |
| **Purpose** | End-to-end strategy development, backtesting, and validation platform. Provides a visual and code-based environment for designing, testing, and deploying trading strategies with integrated data, analytics, and simulation. |
| **Target Users** | Strategy Developers, Quants, Traders |
| **Key Features** | Visual strategy builder (drag-and-drop), Python API for custom logic, integrated backtesting engine with realistic slippage/commission models, walk-forward analysis, stress testing, parameter sensitivity heatmaps, strategy versioning and diff, peer review workflow, CI/CD pipeline for strategies, result visualization and PDF reporting |
| **Dependencies** | Connector Hub, SimuTrade, Lakshmi, AI ALGO |
| **Interfaces** | REST API, gRPC, Web UI |
| **Database** | PostgreSQL, Redis, MinIO (strategy artifacts) |
| **Status** | Production — Active |
| **Version** | 2.9.1 |

---

### 17. Algo Process Management

| Attribute | Detail |
|-----------|--------|
| **Category** | Governance / Process |
| **Purpose** | Centralized process orchestration for the algorithmic trading lifecycle. Manages workflows, approvals, audits, and compliance checkpoints from strategy conception to production deployment and retirement. |
| **Target Users** | Compliance Officers, Process Managers, Strategy Heads, Risk Team |
| **Key Features** | Configurable workflow engine, role-based approval chains, automated compliance checks, audit trail generation, SLA tracking, escalation management, change request management, process health dashboard, integration with SEBI audit requirements, document generation for regulatory submissions |
| **Dependencies** | Strategy Governance System, Infrastructure Manager, Chitragupta |
| **Interfaces** | REST API, Web UI |
| **Database** | PostgreSQL, Elasticsearch (audit logs) |
| **Status** | Production — Active |
| **Version** | 1.3.4 |

---

### 18. Strategy Governance System

| Attribute | Detail |
|-----------|--------|
| **Category** | Governance |
| **Purpose** | Governance framework for strategy oversight, risk control, and regulatory compliance. Enforces pre-trade and post-trade risk checks, position limits, exposure caps, and compliance rules across all strategies. |
| **Target Users** | Risk Management, Compliance, Strategy Heads, Auditors |
| **Key Features** | Pre-trade risk checks (order value, quantity, price bands), dynamic position limits, sector/cap exposure limits, kill-switch mechanism, strategy-level circuit breakers, regulatory rule engine (SEBI, exchange), margin requirement validation, concentration risk monitoring, custom rule definition, real-time violation alerts |
| **Dependencies** | Algo Process Management, Rakshak, Chitragupta |
| **Interfaces** | REST API, gRPC (low-latency risk checks) |
| **Database** | PostgreSQL, Redis (rule cache) |
| **Status** | Production — Active |
| **Version** | 2.2.0 |

---

## Execution & Portfolio

### 7. Kuber Alpha

| Attribute | Detail |
|-----------|--------|
| **Category** | Portfolio Management |
| **Purpose** | Portfolio construction, optimization, and management platform. Implements modern portfolio theory, risk parity, and custom allocation models to manage multi-strategy portfolios across clients. |
| **Target Users** | Portfolio Managers, Wealth Managers, Advisory Desk |
| **Key Features** | Mean-variance optimization, risk-parity allocation, Black-Litterman model, factor-based allocation, multi-period rebalancing, tax-aware portfolio management, drawdown control overlays, portfolio stress testing, attribution analysis, benchmark tracking, client-level customization, goal-based investing |
| **Dependencies** | Connector Hub, TalkDelta, Surya, Lakshmi |
| **Interfaces** | REST API, Web UI |
| **Database** | PostgreSQL, Redis |
| **Status** | Production — Active |
| **Version** | 2.4.1 |

---

### 8. Delta XI

| Attribute | Detail |
|-----------|--------|
| **Category** | Execution Engine |
| **Purpose** | Low-latency execution engine for algorithmic strategies. Handles order slicing, smart order routing, execution algorithm management (TWAP, VWAP, POV, Implementation Shortfall), and venue analysis. |
| **Target Users** | Algo Traders, Execution Desk |
| **Key Features** | Smart order routing, execution algorithms (TWAP/VWAP/POV/IS), dark pool integration, iceberg orders, IOC/FOK support, latency monitoring, fill ratio analysis, slippage measurement, venue performance ranking, anti-gaming logic, market impact minimization |
| **Dependencies** | ODIN Trading Platform, Connector Hub, Surya, Vega |
| **Interfaces** | FIX 4.4, gRPC, WebSocket |
| **Database** | Redis, PostgreSQL |
| **Status** | Production — Active |
| **Version** | 3.1.2 |

---

### 15. AALAP Trading Calls

| Attribute | Detail |
|-----------|--------|
| **Category** | Advisory |
| **Purpose** | Automated advisory and trading call distribution system. Generates, validates, and distributes trading recommendations to clients via multiple channels (app, SMS, email) with performance tracking. |
| **Target Users** | Advisory Clients, Relationship Managers, Research Team |
| **Key Features** | Automated call generation from strategies, multi-channel distribution (Push/App/SMS/Email), entry/exit/target/stop-loss tracking, success ratio analytics, performance attribution, call-level P&L, client-wise performance, auto-square-off integration, compliance-approved message templates, call audit trail |
| **Dependencies** | AI ALGO, Strategy Factory, Connector Hub, Suchak |
| **Interfaces** | REST API, SMS Gateway, Push Notification API, Email SMTP |
| **Database** | PostgreSQL, Redis |
| **Status** | Production — Active |
| **Version** | 2.0.3 |

---

### 16. DXCC

| Attribute | Detail |
|-----------|--------|
| **Category** | Clearing & Settlement |
| **Purpose** | Derivatives clearing and custody management system. Handles trade allocation, clearing member integration, collateral management, and settlement processing. |
| **Target Users** | Clearing Team, RMS, Finance |
| **Key Features** | Trade allocation to clearing members, collateral optimization, margin utilization tracking, give-up/take-up processing, SPAN margin computation, delivery management, corporate action processing, clearing member reconciliation, CTCL integration, EOD position carry-forward |
| **Dependencies** | ODIN Trading Platform, TalkOffice, Connector Hub |
| **Interfaces** | Exchange Clearing APIs, Clearing Member APIs, FIX |
| **Database** | PostgreSQL |
| **Status** | Production — Active |
| **Version** | 2.5.0 |

---

## Training & Simulation

### 13. SimuTrade

| Attribute | Detail |
|-----------|--------|
| **Category** | Simulation |
| **Purpose** | Advanced strategy simulation environment providing realistic market replay, paper trading, and what-if analysis. Enables strategy validation under historical and synthetic market conditions. |
| **Target Users** | Quants, Strategy Developers, Traders |
| **Key Features** | Historical market replay (tick-by-tick), synthetic data generation, Monte Carlo simulation, stress scenario simulation, latency-aware order simulation, realistic fill modeling (queue position, pro-rata), strategy competition mode, batch backtesting, interactive simulation controls (pause/resume/scrub), performance heatmaps |
| **Dependencies** | Lakshmi (data), Connector Hub, Strategy Factory |
| **Interfaces** | REST API, gRPC, Web UI |
| **Database** | PostgreSQL, S3 (simulation data) |
| **Status** | Production — Active |
| **Version** | 2.3.0 |

---

### 14. Trading Simulator

| Attribute | Detail |
|-----------|--------|
| **Category** | Training / Simulation |
| **Purpose** | Educational trading simulator for client and trainee education. Provides a risk-free environment with virtual money to learn trading concepts, practice strategies, and build confidence. |
| **Target Users** | Clients, Trainees, Students, Sales Demos |
| **Key Features** | Virtual trading account with configurable balance, real-time paper trading, learning modules and quizzes, performance leaderboard, certification tracking, strategy practice templates, risk management tutorials, market terminology glossary, progress dashboard, mentor assignment |
| **Dependencies** | Connector Hub (market data only) |
| **Interfaces** | Web UI, Mobile (responsive) |
| **Database** | PostgreSQL |
| **Status** | Production — Active |
| **Version** | 1.8.0 |

---

## Infrastructure & Connectivity

### 19. Connector Hub

| Attribute | Detail |
|-----------|--------|
| **Category** | Infrastructure |
| **Purpose** | Central connectivity and integration layer providing unified, normalized access to all external systems—exchanges, market data vendors, banks, depositories, and third-party services. Abstracts complexity and provides consistent interfaces. |
| **Target Users** | Engineering, Integration Teams, DevOps |
| **Key Features** | Protocol translation (FIX/WebSocket/REST/gRPC), message normalization, connection pooling, rate limiting, circuit breakers, retry logic with backoff, health monitoring, traffic logging, message replay, latency metrics, hot-swappable adapters, pluggable vendor support |
| **Dependencies** | Infrastructure Manager, Monitoring Platform |
| **Interfaces** | Internal: gRPC, REST, WebSocket; External: varies |
| **Database** | Redis, PostgreSQL |
| **Status** | Production — Active |
| **Version** | 4.0.1 |

---

### 20. Infrastructure Manager

| Attribute | Detail |
|-----------|--------|
| **Category** | Infrastructure / DevOps |
| **Purpose** | Central infrastructure orchestration and management platform. Handles deployment, scaling, configuration management, and service discovery across the entire ecosystem. |
| **Target Users** | DevOps, SRE, Engineering |
| **Key Features** | Service discovery (Consul), container orchestration (Kubernetes), configuration management (Vault/Consul KV), automated scaling, health checking, rolling deployments, blue-green/canary deployments, resource monitoring, cost optimization, infrastructure-as-code (Terraform), CI/CD pipeline integration |
| **Dependencies** | None (foundational) |
| **Interfaces** | Kubernetes API, Terraform, Helm, REST |
| **Database** | Consul KV, etcd |
| **Status** | Production — Active |
| **Version** | 3.0.2 |

---

### 21. Monitoring Platform

| Attribute | Detail |
|-----------|--------|
| **Category** | Infrastructure / Observability |
| **Purpose** | Unified observability platform providing metrics, logging, tracing, and alerting for all ecosystem components. Enables proactive issue detection and rapid incident response. |
| **Target Users** | SRE, DevOps, Support, Engineering |
| **Key Features** | Metrics collection (Prometheus), log aggregation (ELK Stack), distributed tracing (Jaeger), customizable dashboards (Grafana), alerting with escalation policies, anomaly detection, SLA tracking, synthetic monitoring, business metrics, resource utilization forecasting, incident correlation |
| **Dependencies** | Infrastructure Manager |
| **Interfaces** | Prometheus exporters, OpenTelemetry, REST |
| **Database** | Prometheus TSDB, Elasticsearch, PostgreSQL |
| **Status** | Production — Active |
| **Version** | 2.6.1 |

---

## Knowledge & Documentation

### 22. Knowledge Base (Narad)

| Attribute | Detail |
|-----------|--------|
| **Category** | Documentation |
| **Purpose** | Central knowledge repository for the AlgoIQ Ecosystem. Houses all technical, functional, operational, and governance documentation in a structured, searchable format. |
| **Target Users** | All ecosystem participants |
| **Key Features** | Structured documentation hierarchy (24 categories), full-text search, cross-references, version tracking, document status workflow, role-based access, integrated with Architecture Explorer |
| **Dependencies** | None |
| **Status** | Production — Active |
| **Version** | 1.0.0 |

---

### 23. Architecture Explorer

| Attribute | Detail |
|-----------|--------|
| **Category** | Documentation / Visualization |
| **Purpose** | Interactive architecture visualization tool providing real-time views of the ecosystem—service topology, data flows, dependency graphs, and infrastructure mappings. |
| **Target Users** | Engineering, Architects, DevOps |
| **Key Features** | Interactive service dependency graph, real-time health overlay, data flow animations, architecture decision record (ADR) integration, C4 model views (Context/Container/Component/Code), automated diagram generation from infrastructure state, drift detection between documented and actual architecture |
| **Dependencies** | Infrastructure Manager, Monitoring Platform |
| **Status** | Production — Active |
| **Version** | 1.2.0 |

---

## Dependency Map

```
Infrastructure Manager (foundational)
    └── Monitoring Platform
    └── Connector Hub
            ├── ODIN Trading Platform
            │       ├── Delta XI
            │       │       └── SpreadWatch
            │       └── DXCC
            │              └── TalkOffice
            ├── TalkDelta
            │       ├── TalkOptions
            │       ├── Theta Yantra
            │       ├── SpreadWatch
            │       └── TalkDelta AI
            ├── VYUH Engine
            ├── Lakshmi (Data Engine)
            │       ├── AI ALGO
            │       │       ├── Strategy Factory
            │       │       │       └── SimuTrade
            │       │       └── AALAP Trading Calls
            │       ├── Kuber Alpha
            │       └── VYUH Engine
            ├── Ganesh (Analytics Engine)
            │       └── AI ALGO
            ├── Surya (Execution Engine)
            │       ├── Delta XI
            │       └── AI ALGO
            ├── Suchak (Notification Engine)
            │       └── AALAP Trading Calls
            └── Vega (Risk Engine)
                    └── Delta XI
```

---

## Status Definitions

| Status | Description |
|--------|-------------|
| **Concept** | Idea phase—no development started |
| **Design** | Architecture and design in progress |
| **Development** | Active development |
| **Alpha** | Internal testing |
| **UAT** | User acceptance testing |
| **Production** | Live and operational |
| **Deprecated** | Still running but being phased out |
| **Retired** | Shut down |

---

> **Next:** See [EngineCatalog.md](EngineCatalog.md) for detailed engine specifications.
