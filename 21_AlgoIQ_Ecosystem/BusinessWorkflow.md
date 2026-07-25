# AlgoIQ Ecosystem — Business Workflow

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Operations / Process Management  
> **Audience:** All Teams, Compliance, Management

---

## Table of Contents

1. [Overview](#overview)
2. [Workflow Summary](#workflow-summary)
3. [Step 1: Market Research](#step-1-market-research)
4. [Step 2: Opportunity Discovery](#step-2-opportunity-discovery)
5. [Step 3: Strategy Design](#step-3-strategy-design)
6. [Step 4: Strategy Validation](#step-4-strategy-validation)
7. [Step 5: Risk Assessment](#step-5-risk-assessment)
8. [Step 6: Governance Approval](#step-6-governance-approval)
9. [Step 7: Client Onboarding](#step-7-client-onboarding)
10. [Step 8: Portfolio Allocation](#step-8-portfolio-allocation)
11. [Step 9: Live Trading](#step-9-live-trading)
12. [Step 10: Monitoring](#step-10-monitoring)
13. [Step 11: Analytics](#step-11-analytics)
14. [Step 12: Continuous Improvement](#step-12-continuous-improvement)
15. [Cross-Cutting Concerns](#cross-cutting-concerns)

---

## Overview

The AlgoIQ Business Workflow defines the end-to-end operating model for algorithmic trading—from market research through strategy design, governance, live trading, and continuous improvement. This **12-step process** ensures every trading strategy is rigorously researched, validated, risk-assessed, approved, and monitored in a compliant and auditable manner.

The process is governed by the **Algo Process Management** and **Strategy Governance System** products, with data flowing through the **Connector Hub** and all actions recorded by **Chitragupta**.

---

## Workflow Summary

| Step | Name | Duration | Owner | Decision Gate |
|------|------|----------|-------|---------------|
| 1 | Market Research | Ongoing | Research Team | — |
| 2 | Opportunity Discovery | 1-3 days | Quant Analysts | Research Lead review |
| 3 | Strategy Design | 3-14 days | Quant Developers | Peer review |
| 4 | Strategy Validation | 3-7 days | Quant Developers | Validation report |
| 5 | Risk Assessment | 1-3 days | Risk Team | Risk sign-off |
| 6 | Governance Approval | 1-5 days | Strategy Head | Approval gate |
| 7 | Client Onboarding | 3-10 days | RM + Back-Office | KYC complete |
| 8 | Portfolio Allocation | 1-2 days | Portfolio Manager | Allocation approved |
| 9 | Live Trading | Ongoing | Traders + RMS | Daily RMS check |
| 10 | Monitoring | Real-time 24x7 | SRE + RMS | Auto-alerts |
| 11 | Analytics | Daily/Weekly/Monthly | Analytics Team | Monthly review |
| 12 | Continuous Improvement | Ongoing | All teams | Quarterly review |

---

## Step 1: Market Research

### Purpose
Systematic analysis of market conditions, macroeconomic factors, sector trends, and regulatory developments to identify the trading environment context for strategy development.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Research Head | Research direction, resource allocation |
| Senior Research Analyst | Macro analysis, sector studies |
| Research Analyst | Data collection, screening, preliminary analysis |
| Data Engineer (Lakshmi) | Data pipeline maintenance |

### Tools Used
| Tool | Purpose |
|------|---------|
| TalkDelta | Options market analytics, volatility study |
| VYUH Engine | Pattern recognition, market regime detection |
| Lakshmi | Historical data access, reference data |
| TalkDelta AI | Sentiment analysis, volatility forecasting |
| SpreadWatch | Spread relationship analysis |

### Inputs
- Macroeconomic indicators (GDP, inflation, interest rates, currency)
- Sector rotation data and fund flow analysis
- Global market correlations
- Regulatory announcements (RBI, SEBI, Government)
- Corporate earnings calendar
- Historical volatility and correlation matrices
- Institutional flow data (FII/DII)

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Market Research Report | PDF/Dashboard | Research Head, Strategy Team |
| Opportunity Heatmap | Interactive dashboard | Quant Developers |
| Sector Outlook Document | Document | Portfolio Managers |
| Research Data Pack | Database/S3 | Step 2 (Opportunity Discovery) |

### Timeline
- **Cycle:** Continuous with weekly reviews
- **Deep dive research:** 1-4 weeks per theme
- **Scheduled reviews:** Monday morning (market outlook), Friday EOD (weekly wrap)

### Key Activities
1. Daily market scan — indices, sectors, FII/DII, VIX, currency
2. Weekly deep dive into 1-2 sectors or themes
3. Correlation and regime analysis using VYUH Engine
4. Options market analysis — IV skew, PCR, max pain
5. News and event tracking with sentiment overlay
6. Publication of weekly research note

---

## Step 2: Opportunity Discovery

### Purpose
Convert market research insights into specific, actionable trading opportunities with defined edge, timeframe, and preliminary risk-reward assessment.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Quant Research Lead | Opportunity prioritization |
| Quant Analyst | Quantitative screening, back-of-envelope testing |
| Senior Trader | Practical feasibility assessment |

### Tools Used
| Tool | Purpose |
|------|---------|
| VYUH Engine | Pattern screening, anomaly detection |
| TalkDelta / TalkOptions | Options mispricing detection |
| SpreadWatch | Arbitrage opportunity scanning |
| SimuTrade | Quick historical simulation |

### Inputs
- Market Research Reports (from Step 1)
- Historical market data (Lakshmi)
- Current market data (Connector Hub)
- Existing strategy performance data

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Opportunity Brief (1-pager) | Document | Strategy Design team |
| Preliminary Metrics | Spreadsheet/Dashboard | Quant Developers |
| Feasibility Assessment | Document | Research Lead |

### Opportunity Brief Template
```
OPPORTUNITY BRIEF
─────────────────
ID: OPP-{YYYY}-{NNN}
Date: [Date]
Author: [Name]

1. OPPORTUNITY DESCRIPTION
   — What is the market inefficiency or edge?

2. THEORETICAL BASIS
   — Why does this opportunity exist?
   — Why is it exploitable?
   — Why hasn't it been arbitraged away?

3. PRELIMINARY METRICS
   — Estimated Win Rate: XX%
   — Estimated Risk:Reward: 1:X
   — Estimated Capacity: Rs. X Cr
   — Estimated Sharpe (preliminary): X.XX

4. MARKET CONDITIONS
   — Applicable segment: [Equity/F&O/Currency/Commodity]
   — Market regime: [Trending/Ranging/Volatile]
   — Timeframe: [Intraday/Swing/Positional]

5. COMPETITIVE LANDSCAPE
   — Are others doing this? Known competition?

6. REGULATORY CONSIDERATIONS
   — Any SEBI/exchange restrictions?

7. RECOMMENDATION
   — [Proceed to Design / More Research / Reject]
```

### Decision Gate
| Gate | Approver | Criteria |
|------|----------|----------|
| GO / NO-GO for Strategy Design | Research Lead + Quant Lead | Positive feasibility, clear edge, regulatory compliant |

---

## Step 3: Strategy Design

### Purpose
Translate the opportunity into a precise, implementable trading strategy with defined entry logic, exit logic, position sizing, and risk parameters. This step includes iterative development and peer review.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Quant Developer (Lead) | Primary strategy implementation |
| Quant Developer (Peer) | Code review, pair programming |
| Senior Trader | Domain expertise, practical constraints |
| Data Engineer | Data quality assurance |

### Tools Used
| Tool | Purpose |
|------|---------|
| Strategy Factory | Visual + code-based strategy development |
| Lakshmi | Historical data for development |
| SimuTrade | Iterative testing during development |
| Ganesh | Analytics computation (Greeks, metrics) |
| AI ALGO | Advanced model development, feature engineering |

### Inputs
- Approved Opportunity Brief (from Step 2)
- Historical market data for the instrument/segment
- Existing strategy library (for reference and avoiding duplication)
- Risk framework and limits documentation

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Strategy Code (v1.0) | Python/DSL in Strategy Factory | Step 4 (Validation) |
| Strategy Specification Document | Document | Peer reviewers |
| Initial Parameter Set | Configuration | Backtesting |
| Design Review Notes | Document | Governance record |

### Strategy Design Process

```
Phase A: Specification (1-2 days)
  1. Define strategy type (Directional / Delta Neutral / Arbitrage / etc.)
  2. Define entry conditions (technical, fundamental, quantitative)
  3. Define exit conditions (target, stop-loss, trailing, time-based)
  4. Define position sizing logic (fixed, Kelly, volatility-adjusted)
  5. Define trading session (intraday / BTST / positional)
  6. Define instrument universe

Phase B: Implementation (2-7 days)
  1. Code entry logic in Strategy Factory
  2. Code exit logic
  3. Code position sizing and risk controls
  4. Implement data validation and edge case handling
  5. Unit test individual components
  6. Integration test with SimuTrade (sample data)

Phase C: Peer Review (1-2 days)
  1. Code review by another quant developer
  2. Logic review by senior trader
  3. Data quality review by data engineer
  4. Address review comments
  5. Final sign-off by Quant Lead
```

### Strategy Documentation Requirements
| Section | Required | Description |
|---------|----------|-------------|
| Strategy Name & ID | Yes | Unique identifier |
| Strategy Type | Yes | Category from strategy taxonomy |
| Underlying Logic | Yes | Detailed entry/exit/position sizing algorithm |
| Assumptions | Yes | Explicit assumptions made |
| Limitations | Yes | Known limitations and edge cases |
| Parameter Descriptions | Yes | All configurable parameters with descriptions |
| Risk Controls | Yes | Built-in risk management |
| Data Dependencies | Yes | Required data fields and sources |

---

## Step 4: Strategy Validation

### Purpose
Rigorous backtesting, forward testing, and stress testing of the strategy to validate its performance, robustness, and identify any issues before production.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Quant Developer | Backtesting execution and analysis |
| Quant Lead | Validation methodology review |
| Independent Reviewer | Independent validation (mandatory for P0 strategies) |

### Tools Used
| Tool | Purpose |
|------|---------|
| SimuTrade | Full backtesting engine with realistic fills |
| Strategy Factory | Backtesting orchestration and reporting |
| Lakshmi | Historical tick data, corporate actions |
| Ganesh | Analytics during backtesting simulation |
| AI ALGO | Walk-forward optimization, Monte Carlo |

### Inputs
- Strategy code v1.0 (from Step 3)
- Historical data (minimum 3 years for positional, 1 year for intraday)
- Validation methodology document

### Validation Tests
| Test | Description | Pass Criteria |
|------|-------------|---------------|
| In-Sample Backtest | Performance on training period | Sharpe > 1.0, Max DD < 25% |
| Out-of-Sample Test | Performance on unseen period | Sharpe within 20% of in-sample |
| Walk-Forward Analysis | Rolling optimization and testing | Consistent performance across windows |
| Monte Carlo Simulation | 1000+ randomized trade sequences | 95th percentile DD acceptable |
| Stress Test — 2008 | Performance during 2008 crash | Survivable drawdown |
| Stress Test — COVID 2020 | Performance during COVID crash | Survivable drawdown |
| Stress Test — Custom | Custom scenarios (election, budget) | As defined |
| Parameter Sensitivity | Vary each parameter +/-20% | No catastrophic performance change |
| Regime Test | Performance across market regimes | Acceptable in all target regimes |
| Slippage Sensitivity | Increasing slippage assumptions | Profitability at 3x expected slippage |
| Commission Sensitivity | Various cost structures | Net profitable at max brokerage |
| Capacity Test | Volume/turnover scaling analysis | Scalable to target capacity |

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Backtest Report | PDF/Dashboard | Step 5 (Risk Assessment) |
| Performance Metrics | Structured data | Lakshmi (stored) |
| Validation Certificate | Document (signed) | Governance |
| Issues Log | Document | Developer |

### Backtest Report Template
```
BACKTEST REPORT
───────────────
Strategy ID: STR-{YYYY}-{NNN}
Strategy Name: [Name]
Version: [Version]
Date: [Date]

1. PERFORMANCE SUMMARY
   ┌──────────────────┬──────────┬──────────┐
   │ Metric           │ In-Sample│ Out-Sample│
   ├──────────────────┼──────────┼──────────┤
   │ Total Return     │ XX%      │ XX%      │
   │ Annualized Return│ XX%      │ XX%      │
   │ Sharpe Ratio     │ X.XX     │ X.XX     │
   │ Sortino Ratio    │ X.XX     │ X.XX     │
   │ Max Drawdown     │ -XX%     │ -XX%     │
   │ Win Rate         │ XX%      │ XX%      │
   │ Avg Win / Avg Loss│ X.XX    │ X.XX     │
   │ Profit Factor    │ X.XX     │ X.XX     │
   │ Calmar Ratio     │ X.XX     │ X.XX     │
   │ Total Trades     │ XXXX     │ XXXX     │
   └──────────────────┴──────────┴──────────┘

2. EQUITY CURVE (chart)

3. DRAWDOWN PROFILE (chart)

4. MONTHLY RETURNS HEATMAP

5. STRESS TEST RESULTS

6. PARAMETER SENSITIVITY HEATMAPS

7. WALK-FORWARD PERFORMANCE TABLE

8. ISSUES AND LIMITATIONS

9. SIGN-OFF
   Developer: [Name, Date]
   Reviewer:  [Name, Date]
```

### Decision Gate
| Gate | Approver | Criteria |
|------|----------|----------|
| Proceed to Risk Assessment | Quant Lead | All validation tests pass, report complete |

---

## Step 5: Risk Assessment

### Purpose
Comprehensive risk evaluation of the strategy from all dimensions—market risk, operational risk, liquidity risk, and regulatory risk. Defines risk limits and monitoring parameters.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Risk Manager | Risk assessment methodology and sign-off |
| Quant Developer | Provide strategy details and backtest data |
| Compliance Officer | Regulatory risk assessment |

### Tools Used
| Tool | Purpose |
|------|---------|
| Vega | Risk metric computation (VaR, ES, stress) |
| Ganesh | Greeks and risk decomposition |
| SimuTrade | Stress scenario simulation |
| Strategy Governance System | Risk limit configuration |

### Risk Assessment Dimensions

| Dimension | Assessment | Tool | Output |
|-----------|-----------|------|--------|
| Market Risk | VaR (95%, 99%), Expected Shortfall, Greeks | Vega, Ganesh | Risk metrics report |
| Liquidity Risk | Position size vs ADV, market depth analysis | Vega | Liquidity score |
| Concentration Risk | Correlation with existing strategies | Vega | Correlation matrix |
| Operational Risk | System dependencies, failure modes | Manual | Risk register |
| Regulatory Risk | SEBI compliance, exchange rules | Manual | Compliance checklist |
| Model Risk | Model assumptions, data quality | Manual | Model risk assessment |
| Counterparty Risk | Clearing member exposure | DXCC | Counterparty limits |
| Tail Risk | Extreme event scenarios | Vega/SimuTrade | Tail risk report |

### Risk Limits Definition

| Limit Type | Definition | Example |
|-----------|------------|---------|
| Max Position Value | Maximum notional position per strategy | Rs. 50 Cr |
| Max Daily Turnover | Maximum turnover per day | Rs. 200 Cr |
| Max Loss Per Day | Maximum realized loss before auto-square-off | Rs. 5 Cr |
| Max Drawdown | Maximum drawdown from peak before strategy halt | 25% |
| Max Leverage | Maximum leverage multiplier | 3x |
| Max Single Instrument | Maximum exposure to single instrument | 20% of portfolio |
| Max Sector Exposure | Maximum exposure to single sector | 30% of portfolio |
| Max Correlation | Maximum correlation with existing strategies | 0.7 |
| Stop-Loss (Hard) | Hard stop-loss per trade | 2% of entry |
| Stop-Loss (Trailing) | Trailing stop parameters | 3% from peak |
| Time Stop | Auto-exit if not in profit within N minutes/hours | 30 minutes |

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Risk Assessment Report | Document | Step 6 (Governance) |
| Risk Limits Configuration | Vega configuration | Production deployment |
| Risk Monitoring Dashboard | Grafana dashboard | RMS team |
| Compliance Checklist | Document (signed) | Compliance records |

### Decision Gate
| Gate | Approver | Criteria |
|------|----------|----------|
| Risk Sign-off | Risk Manager | All risk dimensions within acceptable limits, limits defined |

---

## Step 6: Governance Approval

### Purpose
Formal governance review and approval of the strategy for production deployment. Ensures all regulatory, risk, and operational requirements are met before the strategy trades with real capital.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Strategy Head | Final approval authority |
| Risk Committee | Risk review and recommendation |
| Compliance Officer | Regulatory compliance verification |
| CTO / Engineering Lead | Technical readiness verification |

### Tools Used
| Tool | Purpose |
|------|---------|
| Algo Process Management | Workflow orchestration and tracking |
| Strategy Governance System | Approval lifecycle management |
| Chitragupta | Complete audit trail |

### Governance Approval Workflow

```
1. SUBMISSION
   Strategy Developer submits approval request
   Package includes: Backtest Report + Risk Assessment + Strategy Spec

2. COMPLIANCE REVIEW (1-2 days)
   — Verify SEBI algo trading compliance
   — Verify exchange-specific rules
   — Verify client communication requirements
   — Compliance Officer sign-off

3. RISK COMMITTEE REVIEW (1-2 days)
   — Review risk assessment
   — Validate risk limits are appropriate
   — Ensure portfolio-level risk impact acceptable
   — Risk Committee recommendation

4. TECHNICAL REVIEW (1 day)
   — Verify strategy code is production-ready
   — Verify monitoring is configured
   — Verify kill-switch integration
   — Verify data pipeline reliability

5. FINAL APPROVAL (1 day)
   — Strategy Head reviews complete package
   — If approved: Strategy status → "Approved"
   — If rejected: Return with comments
   — If conditional: Approve with specific constraints

6. POST-APPROVAL
   — Strategy registered in Strategy Governance System
   — Risk limits loaded into Vega
   — Monitoring dashboards configured
   — Deployment pipeline enabled
```

### Approval Package Checklist
| Document | Required | Verified By |
|----------|----------|------------|
| Strategy Specification | Yes | Quant Lead |
| Backtest Report | Yes | Independent Reviewer |
| Risk Assessment Report | Yes | Risk Manager |
| Compliance Checklist | Yes | Compliance Officer |
| Code Review Sign-off | Yes | Peer Developer |
| Infrastructure Readiness | Yes | DevOps |
| Client Communication Plan | If applicable | RM/Compliance |
| Rollout Plan | Yes | Strategy Head |

### Decision Gate
| Decision | Authority | Effect |
|----------|----------|--------|
| Approved | Strategy Head | Strategy proceeds to deployment |
| Approved with Conditions | Strategy Head | Deploy with specified limits or monitoring |
| Rejected | Strategy Head | Returned to Step 3 with feedback |
| Escalated | Risk Committee | Requires CTO/CEO sign-off |

---

## Step 7: Client Onboarding

### Purpose
Onboard clients who will participate in the strategy, ensuring KYC compliance, risk profiling, agreement execution, and technical setup for trade execution and reporting.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Relationship Manager (RM) | Client communication and onboarding |
| Back-Office Team | KYC verification, documentation |
| Compliance Officer | Final compliance check |
| IT Support | Technical setup (app access, API keys) |

### Tools Used
| Tool | Purpose |
|------|---------|
| TalkOffice | Client management, documentation |
| DXCC | Clearing account setup |
| Kavach | User account creation, RBAC |
| AALAP Trading Calls | Call service subscription |

### Client Onboarding Process

```
Phase A: Pre-Onboarding (1-2 days)
  1. Client eligibility check (net worth, experience, risk appetite)
  2. Strategy suitability assessment
  3. Send information memorandum (strategy details, risks, fees)
  4. Client acknowledgment of risks

Phase B: Documentation (2-5 days)
  1. KYC verification (PAN, Aadhaar, bank details)
  2. Risk profiling questionnaire
  3. Strategy agreement / PMS agreement execution
  4. Power of Attorney (POA) for trading account (if applicable)
  5. Fee structure acceptance
  6. Exchange registration (UCC creation)

Phase C: Account Setup (1-2 days)
  1. Trading account activation (ODIN)
  2. Demat account mapping (if equity delivery)
  3. Bank account mapping for funds
  4. Margin/limits allocation
  5. User account creation (Kavach)
  6. Mobile app / web platform access provisioning

Phase D: Go-Live (1 day)
  1. Welcome communication
  2. Platform walkthrough (if needed)
  3. Test trade execution (if paper)
  4. Strategy allocation activation
  5. Client marked as "Active"
```

### Client Risk Profiling

| Risk Profile | Max Allocation to Algos | Max Drawdown Tolerance | Allowed Strategies |
|-------------|------------------------|----------------------|-------------------|
| Conservative | 20% | 10% | Arbitrage, Delta Neutral, Hedging |
| Moderate | 40% | 20% | + Directional (swing), Theta |
| Aggressive | 60% | 30% | + Intraday, Volatility |
| Very Aggressive | 80% | 40% | All strategies |

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Completed KYC | Digital records | Back-Office, Compliance |
| Signed Agreement | Digital (e-sign) | Legal, Compliance |
| Active Trading Account | System (ODIN, DXCC) | Trading systems |
| Client Welcome Kit | Email/App | Client |

---

## Step 8: Portfolio Allocation

### Purpose
Allocate capital to strategies based on client profiles, portfolio optimization models, and risk constraints. Determine position sizes and rebalancing rules.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Portfolio Manager | Allocation decisions, optimization |
| Risk Manager | Allocation limits validation |
| Strategy Head | Strategy weight recommendations |
| Back-Office | Allocation setup in systems |

### Tools Used
| Tool | Purpose |
|------|---------|
| Kuber Alpha | Portfolio optimization and allocation |
| Vega | Risk-based allocation constraints |
| TalkOffice | Allocation execution in back-office |
| ODIN | Trading limits setup |

### Allocation Methodology

```
Input Parameters:
  — Client risk profile
  — Client capital allocation
  — Strategy expected return and risk
  — Strategy correlation matrix
  — Liquidity constraints
  — Regulatory limits

Optimization Models:
  1. Equal Weight (simple, for <5 strategies)
  2. Risk Parity (equal risk contribution from each strategy)
  3. Mean-Variance Optimization (max Sharpe for given risk)
  4. Black-Litterman (incorporates manager views)
  5. Minimum Variance (most conservative)
  6. Custom Constraints (client-specific)

Output:
  — Strategy-wise allocation amounts/percentages
  — Position size limits per instrument
  — Rebalancing schedule
  — Cash buffer requirement
```

### Allocation Review Checklist

| Check | Status |
|-------|--------|
| Allocation within client risk profile? | [ ] |
| Strategy within approved capacity? | [ ] |
| Correlation diversification acceptable? | [ ] |
| Liquidity adequate for allocation? | [ ] |
| Margin requirement covered? | [ ] |
| Regulatory limits respected? | [ ] |
| Rebalancing plan defined? | [ ] |
| Rollback plan defined? | [ ] |

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Allocation Plan | Document + System config | Step 9 (Live Trading) |
| Risk Budget Allocation | Vega configuration | RMS |
| Client Allocation Statement | Report | Client |
| System Configuration | ODIN/Vega/Lakshmi | IT/Operations |

### Decision Gate
| Gate | Approver | Criteria |
|------|----------|----------|
| Allocation Approved | Portfolio Manager + Risk Manager | All checks passed, within limits |

---

## Step 9: Live Trading

### Purpose
Execute the strategy in live markets with real capital, following the defined entry/exit logic, risk controls, and monitoring protocols.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Trader / Dealer | Monitor execution, handle exceptions |
| RMS Operator | Real-time risk monitoring |
| SRE / DevOps | System health monitoring |
| Quant Developer (on-call) | Strategy behavior monitoring |

### Tools Used
| Tool | Purpose |
|------|---------|
| ODIN Trading Platform | Order management and execution |
| Delta XI | Execution algorithms and smart routing |
| Surya | Order processing and state management |
| Vega | Pre-trade and post-trade risk checks |
| Rakshak | Hard limits and kill-switch |
| AI ALGO | Strategy signal generation |
| AALAP | Trading call distribution (if advisory) |

### Live Trading Daily Cycle

```
Pre-Market (08:00 — 09:15)
  — System health checks (all engines, connectivity)
  — Data feed validation (market data flowing correctly)
  — Position and margin verification
  — Corporate action adjustments
  — Pre-market risk checks
  — Strategy activation (GO signal)

Market Hours (09:15 — 15:30)
  — Continuous strategy execution
  — Real-time risk monitoring (Vega)
  — Order management (Surya → Delta XI → ODIN)
  — Exception handling (failed orders, partial fills)
  — Intraday P&L tracking
  — Mid-session review (12:30)
  — Kill-switch readiness (at all times)

Post-Market (15:30 — 16:30)
  — Position reconciliation
  — Trade verification with exchange
  — EOD risk report generation
  — Margin utilization update
  — Strategy performance snapshot
  — Data archival

End-of-Day (16:30 — 18:00)
  — Daily P&L computation
  — Client-wise allocation reconciliation
  — Corporate action processing
  — Next-day preparation
  — Strategy parameter review (if needed)
```

### Order Lifecycle in Production

```
Signal Generated (AI ALGO / Strategy Factory)
  |
  v
Pre-Trade Risk Check (Vega) — <100 microseconds
  |
  +--> REJECTED --> Logged to Chitragupta --> Notification (Suchak)
  |
  v (APPROVED)
Order Created (Surya)
  |
  v
Execution Algorithm (Delta XI)
  |
  v
Order Routed (Connector Hub --> Exchange)
  |
  v
Execution Report Received
  |
  v
Fill Processed (Surya --> Lakshmi)
  |
  v
Post-Trade Risk Check (Vega)
  |
  v
Position Updated (Lakshmi --> All Consumers)
  |
  v
Client Notified (Suchak / AALAP)
```

### Exception Handling

| Exception | Response | Escalation |
|-----------|----------|------------|
| Order rejected by exchange | Retry with correction OR skip | Trader notification |
| Partial fill | Handle remaining quantity per strategy rules | Log only |
| Connection loss to exchange | Buffer orders, auto-cancel on reconnect | SRE P1 |
| Risk limit breach | Immediate block, square if configured | RMS notification |
| Data feed gap | Halt new orders, manage existing | SRE P1 |
| Kill-switch triggered | Immediate stop all orders | IRT P0 |

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Trade Blotter (real-time) | ODIN/Dashboard | Traders, RMS |
| EOD Trade File | CSV/API | Back-Office |
| Daily P&L Report | Dashboard/PDF | All stakeholders |
| Risk Violation Log | Chitragupta | Compliance |
| Order Audit Trail | Chitragupta | Regulators |

---

## Step 10: Monitoring

### Purpose
Continuous 24x7 monitoring of all production systems, strategies, risks, and infrastructure to detect and respond to anomalies before they become incidents.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| SRE Team | Infrastructure and system monitoring (24x7) |
| RMS Team | Risk monitoring (market hours) |
| Trading Desk | Strategy performance monitoring (market hours) |
| Security Team | Security monitoring (24x7 SOC) |

### Tools Used
| Tool | Purpose |
|------|---------|
| Monitoring Platform | Unified monitoring, alerting, dashboards |
| Grafana | Visualization and dashboards |
| Prometheus | Metrics collection |
| Loki + Elasticsearch | Log aggregation and search |
| Jaeger | Distributed tracing |
| Suchak | Alert notification routing |
| SpreadWatch | Spread and arbitrage monitoring |

### Monitoring Dimensions

| Dimension | Metrics Monitored | Alert Threshold | Severity |
|-----------|------------------|-----------------|----------|
| System Health | CPU, Memory, Disk, Pod status | >80% CPU, Pod not ready | P1-P2 |
| Network | Latency, packet loss, bandwidth | >50ms added latency | P1 |
| Database | Query latency, connections, replication lag | >100ms p99, lag >5s | P1 |
| Order Flow | Order rate, reject rate, fill rate | Reject >1%, fill <80% | P1 |
| Market Data | Tick rate, gap detection | Gap >5 seconds | P0 |
| Strategy Performance | P&L, drawdown, Sharpe deviation | DD > limit, Sharpe drop | P1-P2 |
| Risk Limits | Exposure, VaR, leverage | >90% of limit | P1 |
| Security | Failed logins, unusual access | >5 failures/5min | P1-P2 |
| Business | Client AUM, turnover, revenue | Deviation from target | P2 |

### Alert Routing Matrix

| Alert Source | P0 | P1 | P2 | P3 |
|-------------|----|----|----|----|
| System Health | SRE (phone) | SRE (Slack) | SRE (ticket) | Log only |
| Trading/Risk | IRT (phone) | RMS (Slack) | RMS (ticket) | Log only |
| Security | CISO (phone) | Security (Slack) | Security (ticket) | Log only |
| Business | CTO (phone) | Manager (Slack) | Manager (ticket) | Log only |

### Monitoring Dashboards (Standard Set)

| Dashboard | Audience | Refresh | Key Panels |
|-----------|----------|---------|-----------|
| Executive Summary | CTO, CEO | 5 min | System health, AUM, P&L, active strategies |
| Trading Floor | Traders, RMS | 10 sec | Order flow, positions, risk limits, P&L |
| Operations Center | SRE, DevOps | 1 min | Service health, infra metrics, alerts |
| Strategy Performance | Quant Team | EOD | Strategy-wise metrics, comparison, drawdown |
| Risk Dashboard | RMS, Risk Committee | 1 min | VaR, exposure, concentration, violations |

---

## Step 11: Analytics

### Purpose
Comprehensive analysis of strategy performance, trading costs, client outcomes, and business metrics. Provides data-driven insights for performance attribution and improvement.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Analytics Team | Performance analytics, attribution |
| Quant Team | Strategy performance deep-dive |
| Portfolio Manager | Client-level performance review |
| Risk Team | Risk analytics and reporting |
| Management | Business performance review |

### Tools Used
| Tool | Purpose |
|------|---------|
| TalkDelta | Greeks and risk contribution analysis |
| Ganesh | P&L attribution, risk decomposition |
| Lakshmi | Historical data for analytics |
| Kuber Alpha | Portfolio analytics |
| TalkOffice | Client-level reporting |
| Monitoring Platform | Dashboards and reports |

### Analytics Cadence

| Frequency | Report | Audience | Content |
|-----------|--------|----------|---------|
| Daily | Daily Performance Flash | Traders, RMS, Management | Previous day P&L, top movers, risk metrics |
| Weekly | Strategy Performance Review | Quant Team, Strat Head | Strategy-wise performance, attribution, issues |
| Weekly | Risk Analytics Report | Risk Committee | VaR trend, stress test results, violations |
| Monthly | Client Performance Report | Clients, RMs | Portfolio performance, strategy contribution, fees |
| Monthly | Business Performance Review | Management | Revenue, AUM, client growth, costs |
| Quarterly | Strategy Governance Review | Board / Committee | All strategies review, continue/modify/retire decisions |
| Annual | Annual Performance and Audit | Board, Auditors | Full year analysis, audit trail, compliance |

### Key Analytics Metrics

**Strategy-Level:**
| Metric | Formula | Target |
|--------|---------|--------|
| Sharpe Ratio | (Return — RF) / StdDev | > 1.0 |
| Sortino Ratio | (Return — RF) / Downside StdDev | > 1.5 |
| Information Ratio | Active Return / Tracking Error | > 0.5 |
| Win Rate | Winning Trades / Total Trades | > 45% |
| Profit Factor | Gross Profit / Gross Loss | > 1.5 |
| Expectancy | (Win% * AvgWin) — (Loss% * AvgLoss) | > 0 |
| Max Drawdown Duration | Days from peak to recovery | < 60 days |
| Turnover Ratio | Traded Value / Average AUM | As per strategy |

**Client-Level:**
| Metric | Description |
|--------|-------------|
| Time-Weighted Return (TWR) | Strategy manager performance |
| Money-Weighted Return (MWR) | Client actual experience |
| Alpha | Excess return over benchmark |
| Beta | Market sensitivity |
| Expense Ratio | Total cost / AUM |

### P&L Attribution

```
Total Strategy P&L
  |
  +-- Alpha (Skill) — Return above factor model
  |
  +-- Beta (Market) — Return from market exposure
  |
  +-- Sector — Return from sector allocation
  |
  +-- Style Factors — Value, Momentum, Size, Quality, Volatility
  |
  +-- Trading Costs
  |     +-- Brokerage
  |     +-- Exchange fees
  |     +-- STT / Stamp Duty / GST
  |     +-- Slippage / Impact Cost
  |
  +-- Funding Costs — Interest on leveraged positions
  |
  +-- Residual — Unexplained
```

### Outputs
| Output | Format | Consumer |
|--------|--------|----------|
| Daily Performance Flash | Email/Dashboard | All stakeholders |
| Strategy Analytics Dashboard | Grafana | Quant Team |
| Client Portfolio Reports | PDF (auto-generated) | Clients |
| Attribution Report | Dashboard | Portfolio Managers |
| Business Analytics | Dashboard | Management |

---

## Step 12: Continuous Improvement

### Purpose
Systematic review and improvement of all aspects of the ecosystem—strategy performance, operational efficiency, technology, and client experience. Drives the flywheel of continuous enhancement.

### Responsible Roles
| Role | Responsibility |
|------|---------------|
| Strategy Head | Strategy improvement prioritization |
| Engineering Lead | Technology improvement roadmap |
| Operations Head | Process improvement |
| Product Manager | Client feedback and feature requests |
| All Teams | Retrospective participation |

### Tools Used
| Tool | Purpose |
|------|---------|
| Algo Process Management | Process metrics and optimization |
| Strategy Factory | Strategy iteration |
| AI ALGO | Strategy optimization, parameter tuning |
| Monitoring Platform | Performance baselines and trends |

### Improvement Cycle

```
PLAN (Quarterly)
  — Review strategy performance vs expectations
  — Review operational metrics (uptime, incident count, MTTR)
  — Review client feedback and NPS
  — Review technology debt and platform roadmap
  — Identify top 5 improvement initiatives
  — Prioritize by impact and effort

DO (Sprint-based)
  — Execute improvement initiatives in sprints
  — Strategy: modify logic, optimize parameters, retire underperformers
  — Technology: upgrade libraries, improve infra, automate
  — Process: streamline workflows, reduce approvals, improve docs
  — Client: new features, better reporting, faster onboarding

CHECK (Monthly)
  — Measure improvement impact
  — Compare against baselines
  — Client satisfaction survey
  — Incident post-mortem action items tracking

ACT (Ongoing)
  — Incorporate learnings into new strategies
  — Update documentation and KB (Narad)
  — Train team members
  — Share best practices across teams
```

### Strategy Lifecycle Decisions

| Decision | Trigger | Process |
|----------|---------|---------|
| **Continue** | Strategy performing within expectations | No action needed |
| **Optimize** | Performance declining but fixable | Parameter tuning, logic refinement within Step 3-4-5-6 |
| **Pause** | Temporary issue (market, technical) | Suspend trading, monitor, resume when conditions improve |
| **Reduce** | Risk concerns but partial value | Reduce allocation by 50%+ |
| **Retire** | Consistent underperformance, obsolescence | Full capital withdrawal, archive strategy, client communication |
| **Replace** | Better alternative available | Retire old, onboard new with transition plan |

### Strategy Retirement Process

```
1. RETIREMENT DECISION
   — Performance consistently below benchmarks for 6+ months
   OR strategy edge no longer exists (market evolution)
   OR regulatory changes make strategy non-compliant

2. CLIENT COMMUNICATION (30 days notice)
   — Explanation of retirement decision
   — Capital return timeline
   — Alternative strategy recommendations

3. CAPITAL WITHDRAWAL
   — Square all open positions
   — Calculate final P&L
   — Return capital to clients

4. STRATEGY ARCHIVAL
   — Strategy status: Production --> Retired
   — All code, configs, reports archived
   — Audit trail preserved (10 years)
   — Knowledge retention in KB
```

### Continuous Improvement Metrics

| Metric | Baseline | Target | Review Frequency |
|--------|----------|--------|-----------------|
| Strategy Sharpe (average) | Current | +10% YoY | Quarterly |
| System Uptime | Current | 99.99% | Monthly |
| MTTR (Mean Time to Resolve) | Current | -20% YoY | Monthly |
| Incident Count | Current | -30% YoY | Monthly |
| Client NPS | Current | +5 points YoY | Quarterly |
| Strategy Approval Time | Current | -25% YoY | Quarterly |
| Client Onboarding Time | Current | -20% YoY | Monthly |
| Technology Debt | Current | Tracked and reducing | Monthly |

---

## Cross-Cutting Concerns

### Audit Trail
Every step in this workflow produces audit events recorded by Chitragupta. All decisions, approvals, changes, and executions are:
- Time-stamped to microsecond precision
- Attributed to specific users
- Immutable and tamper-evident
- Retained per regulatory requirements (5-10 years)

### Notifications (Suchak)
| Event | Channel | Recipients |
|-------|---------|-----------|
| Strategy approval granted | Email + Slack | Developer, Strategy Head |
| Strategy rejection | Email + Slack | Developer |
| Risk limit breach | Push + SMS + Slack | RMS, Trader |
| Kill-switch activation | All channels | IRT |
| Client onboarding complete | Email | RM, Client |
| Daily P&L | Email | Client, RM |
| Strategy retirement notice | Email | Client, RM |

### Integration Points
All workflow steps are integrated with:
- **Algo Process Management:** Workflow state machine, SLA tracking, escalations
- **Strategy Governance System:** Approval workflows, risk limits, compliance checks
- **Chitragupta:** Complete immutable audit trail
- **Suchak:** Automated notifications at every gate
- **Monitoring Platform:** Performance and health dashboards

---

> **Next:** See [StrategyLibrary.md](StrategyLibrary.md) for the strategy catalog.
