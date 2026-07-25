# Algo IQ Success Metrics Tracking

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal
**Owner:** Business Operations

---

## Table of Contents

1. [Overview](#1-overview)
2. [Business Metrics](#2-business-metrics)
3. [Technology Metrics](#3-technology-metrics)
4. [Operations Metrics](#4-operations-metrics)
5. [Dashboard Templates](#5-dashboard-templates)
6. [Data Collection Methodology](#6-data-collection-methodology)
7. [Reporting Frequency](#7-reporting-frequency)
8. [Target vs Actual Tracking](#8-target-vs-actual-tracking)
9. [Trend Analysis](#9-trend-analysis)

---

## 1. Overview

### 1.1 Purpose

This document defines the comprehensive set of success metrics for the Algo IQ ecosystem. It establishes what to measure, how to measure it, reporting cadences, targets, and trend analysis methodology to drive data-informed decision making across business, technology, and operations dimensions.

### 1.2 Metrics Framework

The success metrics framework is organized into three pillars aligned with organizational objectives:

| Pillar | Focus | Key Stakeholders |
|--------|-------|-----------------|
| Business Metrics | Growth, revenue, client engagement | Leadership, Sales, Product |
| Technology Metrics | Reliability, performance, security | Engineering, SRE, CTO |
| Operations Metrics | Efficiency, quality, client satisfaction | Operations, Support, Compliance |

### 1.3 Metric Categories

Each metric is categorized by:

| Attribute | Description |
|-----------|-------------|
| Category | Business, Technology, or Operations |
| Tier | T1 (critical - board level), T2 (important - management), T3 (informational - team level) |
| Frequency | Real-time, Daily, Weekly, Monthly, Quarterly |
| Owner | Role responsible for the metric |
| Data Source | System/source of truth for the data |

---

## 2. Business Metrics

### 2.1 Client & Revenue Metrics

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| BIZ-001 | Active Brokers | Number of broker partners integrated and active | T1 | Monthly | VP Sales | 15 | 25 |
| BIZ-002 | Active Clients | Number of unique clients with at least one active strategy | T1 | Monthly | VP Sales | 500 | 1,000 |
| BIZ-003 | Total AUM | Total assets under management via Algo IQ | T1 | Daily | Finance | INR 500 Cr | INR 1,000 Cr |
| BIZ-004 | Monthly Active Users | Unique users logging into platform in past 30 days | T2 | Weekly | Product | 300 | 500 |
| BIZ-005 | Client Retention Rate | Percentage of clients retained over trailing 12 months | T1 | Monthly | Customer Success | 90% | 95% |
| BIZ-006 | Net Revenue Retention | Revenue retained from existing clients (incl. expansion) | T1 | Monthly | Finance | 110% | 130% |
| BIZ-007 | Monthly Recurring Revenue | Subscription + recurring usage-based revenue | T1 | Monthly | Finance | INR 5 Cr | INR 10 Cr |
| BIZ-008 | Average Revenue Per Client | Total MRR / Active clients | T2 | Monthly | Finance | INR 1L | INR 1.5L |
| BIZ-009 | Client Acquisition Cost | Total sales & marketing spend / New clients acquired | T2 | Quarterly | Marketing | INR 50,000 | INR 30,000 |
| BIZ-010 | Customer Lifetime Value | ARPC x Average client lifetime (months) | T1 | Quarterly | Finance | INR 30L | INR 50L |
| BIZ-011 | LTV:CAC Ratio | CLTV / CAC | T1 | Quarterly | Finance | 5:1 | 8:1 |
| BIZ-012 | Subscription Plan Mix | Percentage of clients by subscription tier | T2 | Quarterly | Product | See breakdown | - |

**Subscription Plan Mix Targets:**

| Plan | Target % |
|------|----------|
| Basic (up to 3 strategies, basic analytics) | 40% |
| Professional (up to 15 strategies, advanced analytics) | 35% |
| Enterprise (unlimited strategies, custom integrations, dedicated support) | 20% |
| Institutional (white-label, API access, co-location) | 5% |

### 2.2 Trading Activity Metrics

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target |
|-----------|------------|-------------|------|-----------|-------|---------------|
| BIZ-020 | Daily Order Volume | Total number of orders placed per trading day | T2 | Daily | Operations | 50,000 - 1,00,000 |
| BIZ-021 | Daily Traded Value | Total value of trades executed per trading day | T1 | Daily | Finance | INR 100 Cr - INR 500 Cr |
| BIZ-022 | Active Strategies | Number of unique strategies running in live mode | T2 | Weekly | Product | 200 |
| BIZ-023 | Strategies Per Client | Average number of active strategies per client | T3 | Monthly | Product | 2 - 3 |
| BIZ-024 | Strategy Success Rate | Percentage of strategies with positive P&L over 3 months | T2 | Monthly | Product | 60% |
| BIZ-025 | Exchange-wise Volume | Traded value breakdown by exchange (NSE, BSE, MCX) | T2 | Monthly | Operations | Per exchange targets |
| BIZ-026 | Segment-wise Volume | Traded value breakdown by segment (Equity, F&O, Currency, Commodity) | T2 | Monthly | Product | Per segment targets |
| BIZ-027 | Broker-wise Volume | Traded value breakdown by broker partner | T2 | Monthly | Sales | Per broker targets |

### 2.3 Product Engagement Metrics

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target |
|-----------|------------|-------------|------|-----------|-------|---------------|
| BIZ-040 | Daily Active Strategies (Live) | Strategies executing in live mode on a trading day | T2 | Daily | Product | 150 |
| BIZ-041 | Backtests Run | Number of backtests executed per week | T2 | Weekly | Product | 500/week |
| BIZ-042 | Paper Trading Strategies | Number of strategies in paper trading mode | T3 | Weekly | Product | 100 |
| BIZ-043 | Strategy Builder Sessions | Active sessions in the strategy builder | T3 | Weekly | Product | 200/day |
| BIZ-044 | Dashboard Views | Page views of Surya dashboards | T3 | Weekly | Product | 1,000/day |
| BIZ-045 | Feature Adoption Rate | % of clients using a specific feature (measured per feature) | T2 | Monthly | Product | 50% within 90 days |
| BIZ-046 | Time to First Strategy | Time from onboarding to first strategy creation | T2 | Monthly | Customer Success | < 7 days |
| BIZ-047 | Time to First Live Trade | Time from onboarding to first live trade | T2 | Monthly | Customer Success | < 21 days |
| BIZ-048 | NPS Score | Net Promoter Score from quarterly client surveys | T1 | Quarterly | Customer Success | 50+ |
| BIZ-049 | CSAT Score | Client satisfaction score from support interactions | T2 | Monthly | Support | 4.5/5 |

---

## 3. Technology Metrics

### 3.1 Platform Availability & Reliability

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| TECH-001 | Overall Platform Uptime | Percentage uptime of the Narad platform | T1 | Real-time / Monthly | SRE | 99.9% | 99.99% |
| TECH-002 | NCC Uptime | Uptime of Narad Control Center | T1 | Real-time | SRE | 99.95% | 99.99% |
| TECH-003 | SSOC Uptime | Uptime of Secure Service Operations Center | T1 | Real-time | SRE | 99.95% | 99.99% |
| TECH-004 | API Gateway Uptime | Uptime of public API endpoints | T1 | Real-time | SRE | 99.9% | 99.99% |
| TECH-005 | Tunnel Gateway Uptime | Uptime of tunnel termination points | T1 | Real-time | SRE | 99.95% | 99.99% |
| TECH-006 | Agent Connectivity Rate | Percentage of agents connected and healthy | T1 | Real-time | SRE | 99.5% | 99.9% |
| TECH-007 | Database Uptime | PostgreSQL cluster availability | T1 | Real-time | SRE | 99.99% | 99.999% |

### 3.2 Performance & Latency

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| TECH-020 | API Response Time (p50) | Median API response time | T1 | Real-time | Backend | < 100ms | < 50ms |
| TECH-021 | API Response Time (p95) | 95th percentile API response time | T1 | Real-time | Backend | < 500ms | < 200ms |
| TECH-022 | API Response Time (p99) | 99th percentile API response time | T1 | Real-time | Backend | < 1s | < 500ms |
| TECH-023 | Tunnel Latency (p50) | Median tunnel round-trip latency | T2 | Real-time | SRE | < 20ms | < 10ms |
| TECH-024 | Tunnel Latency (p95) | 95th percentile tunnel latency | T2 | Real-time | SRE | < 50ms | < 30ms |
| TECH-025 | Tunnel Throughput | Aggregate tunnel data throughput | T2 | Real-time | SRE | N/A (monitor trend) | - |
| TECH-026 | Order Decision Latency | Time from market data to order decision (TalkDelta) | T1 | Real-time | Algo IQ | < 1ms | < 100us |
| TECH-027 | Order Round-Trip Latency | Time from decision to exchange acknowledgment | T1 | Real-time | Algo IQ | < 50ms | < 10ms |
| TECH-028 | Market Data Latency | Delay between exchange tick and internal availability | T1 | Real-time | Algo IQ | < 5ms | < 1ms |
| TECH-029 | Kafka Consumer Lag | Consumer group lag (audit and market data topics) | T2 | Real-time | SRE | < 1,000 messages | < 100 messages |
| TECH-030 | Database Query Time (p95) | 95th percentile database query execution time | T2 | Real-time | Backend | < 50ms | < 20ms |

### 3.3 Capacity & Scaling

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Target |
|-----------|------------|-------------|------|-----------|-------|--------|
| TECH-040 | Max Concurrent Agents | Maximum number of simultaneously connected agents | T2 | Weekly | SRE | 1,000+ |
| TECH-041 | Max Concurrent Tunnels | Maximum active tunnels | T2 | Weekly | SRE | 5,000+ |
| TECH-042 | Max API Requests/Second | Peak API throughput capacity | T2 | Weekly | Backend | 10,000 req/s |
| TECH-043 | CPU Utilization (NCC) | Average CPU usage across NCC instances | T3 | Real-time | SRE | < 60% |
| TECH-044 | Memory Utilization (NCC) | Average memory usage across NCC instances | T3 | Real-time | SRE | < 70% |
| TECH-045 | Database Connections | Active database connections | T2 | Real-time | SRE | < 60% of max_connections |
| TECH-046 | Disk Utilization | Storage usage percentage | T3 | Real-time | SRE | < 75% |
| TECH-047 | Network Bandwidth Saturation | Percentage of available bandwidth used | T2 | Real-time | SRE | < 70% |
| TECH-048 | Auto-Scaling Events | Number of scale-up/scale-down events per day | T3 | Daily | SRE | Monitor trend |

### 3.4 Security & Compliance

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Target |
|-----------|------------|-------------|------|-----------|-------|--------|
| TECH-060 | Failed Authentication Rate | Percentage of auth attempts that fail | T2 | Real-time | Security | < 2% |
| TECH-061 | Permission Denied Events | RBAC access denied events per hour | T2 | Real-time | Security | < 10/hour (non-attack) |
| TECH-062 | Certificate Expiry Warnings | Number of certificates within 30 days of expiry | T2 | Daily | Security | 0 (auto-renewal handles) |
| TECH-063 | Vulnerabilities (Critical/High) | Count of open critical/high vulnerabilities | T1 | Daily | Security | 0 critical, < 5 high |
| TECH-064 | Vulnerability Age | Average days since vulnerability identified | T2 | Weekly | Security | < 7 days (critical), < 30 days (high) |
| TECH-065 | Audit Trail Completeness | Percentage of expected audit events actually logged | T1 | Hourly | Compliance | 100% |
| TECH-066 | Security Incident Count | Number of security incidents per month | T1 | Monthly | Security | 0 |
| TECH-067 | DDoS Mitigation Events | Number of DDoS attacks detected and mitigated | T2 | Monthly | Security | Monitor |

### 3.5 Deployment & Change

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| TECH-080 | Deployment Frequency | Number of deployments to production per week | T2 | Weekly | DevOps | 3-5 | 10+ |
| TECH-081 | Deployment Lead Time | Time from commit to production deployment | T2 | Weekly | DevOps | < 4 hours | < 1 hour |
| TECH-082 | Deployment Success Rate | Percentage of deployments that succeed | T1 | Weekly | DevOps | 95% | 99% |
| TECH-083 | Mean Time to Recover (MTTR) | Average time to recover from a deployment failure | T1 | Weekly | SRE | < 30 minutes | < 10 minutes |
| TECH-084 | Change Failure Rate | Percentage of deployments causing service degradation | T1 | Weekly | DevOps | < 5% | < 1% |
| TECH-085 | Feature Flag Adoption | Percentage of changes using feature flags | T2 | Monthly | DevOps | 80% | 100% |

---

## 4. Operations Metrics

### 4.1 Client Onboarding

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| OPS-001 | Onboarding Time (End-to-End) | Time from signed contract to first login | T1 | Monthly | Customer Success | < 3 business days | < 1 business day |
| OPS-002 | KYC Verification Time | Time for KYC document verification | T2 | Monthly | Compliance | < 4 hours | < 1 hour |
| OPS-003 | Broker Integration Time | Time to complete broker API integration | T2 | Monthly | Engineering | < 2 business days | < 1 business day |
| OPS-004 | First Strategy Approval Time | Time from strategy submission to compliance approval | T2 | Monthly | Compliance | < 1 business day | < 4 hours |
| OPS-005 | Exchange Approval Time | Time for exchange strategy approval | T3 | Monthly | Compliance | < 5 business days | < 3 business days |
| OPS-006 | Onboarding CSAT | Client satisfaction with onboarding process | T1 | Monthly | Customer Success | 4.5/5 | 4.8/5 |
| OPS-007 | Onboarding Drop-off Rate | Percentage of clients who start but don't complete onboarding | T1 | Monthly | Product | < 10% | < 5% |

### 4.2 Support & Issue Resolution

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| OPS-020 | Support Tickets Created | Total support tickets per week | T2 | Weekly | Support | Monitor trend | - |
| OPS-021 | First Response Time | Average time to first response on support tickets | T1 | Weekly | Support | < 1 hour | < 15 minutes |
| OPS-022 | Mean Time to Resolution | Average time to resolve a support ticket | T1 | Weekly | Support | < 4 hours (standard), < 1 hour (critical) | < 2 hours / < 30 min |
| OPS-023 | Ticket Resolution Rate | Percentage of tickets resolved within SLA | T1 | Weekly | Support | 95% | 99% |
| OPS-024 | Ticket Escalation Rate | Percentage of tickets escalated to L2/L3 | T2 | Weekly | Support | < 15% | < 10% |
| OPS-025 | Self-Service Resolution Rate | Percentage of issues resolved via docs/FAQ without ticket | T2 | Monthly | Product | 60% | 80% |
| OPS-026 | Support CSAT | Client satisfaction with support interactions | T1 | Weekly | Support | 4.5/5 | 4.8/5 |
| OPS-027 | Bug Reports per Week | New bugs reported by clients per week | T2 | Weekly | QA | Monitor trend | - |

### 4.3 Incident Management

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Current Target | Stretch Target |
|-----------|------------|-------------|------|-----------|-------|---------------|----------------|
| OPS-040 | Total Incidents | Number of incidents per month, by severity | T1 | Monthly | SRE | SEV1: 0, SEV2: < 3, SEV3: < 10 | SEV1: 0, SEV2: < 1, SEV3: < 5 |
| OPS-041 | MTTA (Mean Time to Acknowledge) | Time from incident start to acknowledgment | T1 | Monthly | SRE | < 5 minutes | < 1 minute |
| OPS-042 | MTTR (Mean Time to Resolve) | Time from incident start to resolution | T1 | Monthly | SRE | SEV1: < 1h, SEV2: < 4h, SEV3: < 24h | SEV1: < 30m, SEV2: < 2h |
| OPS-043 | Incident Recurrence Rate | Percentage of incidents that recur within 30 days | T1 | Monthly | SRE | < 5% | 0% |
| OPS-044 | Post-Incident Review Completion | Percentage of SEV1/SEV2 incidents with PIR within 48h | T2 | Monthly | SRE | 100% | 100% |
| OPS-045 | Incident Action Item Closure | Percentage of PIR action items closed on time | T2 | Monthly | SRE | 90% | 100% |
| OPS-046 | Change-Induced Incidents | Percentage of incidents caused by changes | T1 | Monthly | DevOps | < 15% | < 5% |

### 4.4 Algo IQ Operational Metrics

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Target |
|-----------|------------|-------------|------|-----------|-------|--------|
| OPS-060 | OTR Compliance | Percentage of trading days with OTR within limits | T1 | Daily | Compliance | 100% |
| OPS-061 | Risk Limit Breaches | Number of pre-trade risk limit breaches prevented | T1 | Daily | Risk Manager | Monitor (should catch all) |
| OPS-062 | Strategy Stop Events | Number of strategies automatically stopped by RMS | T1 | Daily | Risk Manager | Monitor trend |
| OPS-063 | Order Rejection Rate (Exchange) | Percentage of orders rejected by exchange | T2 | Daily | Operations | < 1% |
| OPS-064 | Broker Connectivity Uptime | Uptime of connections to broker APIs | T1 | Real-time | Operations | 99.9% |
| OPS-065 | Market Data Feed Uptime | Uptime of real-time market data feed | T1 | Real-time | Operations | 99.95% |
| OPS-066 | Daily Settlement Accuracy | Percentage of trades correctly settled end-of-day | T1 | Daily | Operations | 100% |
| OPS-067 | Compliance Report Timeliness | Percentage of regulatory reports filed on time | T1 | Monthly | Compliance | 100% |

### 4.5 Team & Process Metrics

| Metric ID | Metric Name | Description | Tier | Frequency | Owner | Target |
|-----------|------------|-------------|------|-----------|-------|--------|
| OPS-080 | Team Velocity | Story points completed per sprint | T2 | Sprint | Engineering Manager | Monitor trend |
| OPS-081 | Sprint Completion Rate | Percentage of committed stories completed | T2 | Sprint | Engineering Manager | 85% |
| OPS-082 | Code Review Cycle Time | Time from PR open to merge | T2 | Weekly | Engineering Manager | < 4 hours |
| OPS-083 | Build Pipeline Duration | Time from commit to deployable artifact | T2 | Weekly | DevOps | < 15 minutes |
| OPS-084 | Test Coverage | Percentage of code covered by tests | T2 | Weekly | QA | > 80% |
| OPS-085 | Documentation Freshness | Percentage of docs updated within last 90 days | T3 | Monthly | Documentation Team | > 90% |
| OPS-086 | Employee Satisfaction | Internal eNPS or satisfaction survey | T1 | Quarterly | HR | 50+ |

---

## 5. Dashboard Templates

### 5.1 Executive Dashboard

**Audience:** CTO, CEO, VP-level
**Update Frequency:** Real-time (with daily snapshot)
**Layout:**

```
+--------------------------------------------------+--------------------------------------------------+
| BIZ-001: Active Brokers      | 12 / 15           | BIZ-002: Active Clients        | 387 / 500        |
| (Target: 15)                  | [=========>  ]    | (Target: 500)                   | [=======>    ]   |
+--------------------------------------------------+--------------------------------------------------+
| BIZ-003: Total AUM           | INR 342 Cr        | BIZ-007: MRR                   | INR 3.8 Cr       |
| (Target: INR 500 Cr)          | [========>   ]    | (Target: INR 5 Cr)              | [=======>    ]   |
+--------------------------------------------------+--------------------------------------------------+
| TECH-001: Platform Uptime     | 99.93%           | TECH-006: Agent Connectivity    | 99.7%            |
| (Target: 99.9%)               | [GREEN]           | (Target: 99.5%)                 | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| OPS-040: Incidents (MTD)     | SEV1: 0          | OPS-042: MTTR (SEV2)           | 2.5 hours        |
|                                | SEV2: 1          | (Target: < 4h)                  | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| BIZ-048: NPS Score           | 48               | BIZ-005: Retention Rate         | 91%              |
| (Target: 50+)                 | [YELLOW]          | (Target: 90%)                   | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| Monthly Revenue Trend                          | Client Acquisition Trend                        |
| [Line chart: Last 12 months MRR]              | [Bar chart: Last 12 months new clients]         |
+--------------------------------------------------+--------------------------------------------------+
```

### 5.2 Technology/SRE Dashboard

**Audience:** SRE, DevOps, Engineering Managers
**Update Frequency:** Real-time
**Layout:**

```
+--------------------------------------------------+--------------------------------------------------+
| Service Health Status                                                        |
| NCC: GREEN | SSOC: GREEN | API GW: GREEN | TUNNEL GW: GREEN | DB: GREEN    |
+--------------------------------------------------+--------------------------------------------------+
| TECH-021: API Latency p95     | 320ms            | TECH-024: Tunnel Latency p95    | 38ms             |
| (Target: < 500ms)              | [GREEN]           | (Target: < 50ms)                 | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| TECH-043: CPU (NCC Avg)       | 42%              | TECH-044: Memory (NCC Avg)      | 58%              |
| (Target: < 60%)                | [GREEN]           | (Target: < 70%)                  | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| TECH-029: Kafka Consumer Lag  | 450 msgs          | TECH-045: DB Connections        | 45 / 200         |
| (Target: < 1,000)              | [GREEN]           | (Target: < 60% max)              | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| TECH-062: Certs Expiring < 30d| 0                 | TECH-063: Critical Vulns        | 0                |
| (Target: 0)                    | [GREEN]           | (Target: 0)                      | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| API Response Time (p50/p95/p99) - Last 24h      | Tunnel Throughput - Last 24h                    |
| [Multi-line time series chart]                   | [Area chart]                                     |
+--------------------------------------------------+--------------------------------------------------+
| Deployment History - Last 7 days                | Error Rate by Service - Last 6h                  |
| [Timeline chart with success/failure markers]    | [Stacked bar chart by service]                   |
+--------------------------------------------------+--------------------------------------------------+
```

### 5.3 Business/Revenue Dashboard

**Audience:** Sales, Finance, Leadership
**Update Frequency:** Daily
**Layout:**

```
+--------------------------------------------------+--------------------------------------------------+
| Daily Traded Value          | INR 78 Cr         | Daily Order Volume            | 42,150            |
| (Yesterday)                  |                    | (Yesterday)                    |                    |
+--------------------------------------------------+--------------------------------------------------+
| Active Clients              | 387               | Active Brokers                | 12                |
| [Monthly trend sparkline]   |                    | [Monthly trend sparkline]      |                    |
+--------------------------------------------------+--------------------------------------------------+
| MRR                         | INR 3.8 Cr        | ARPC                          | INR 98,200        |
| [Monthly trend sparkline]   |                    | [Monthly trend sparkline]      |                    |
+--------------------------------------------------+--------------------------------------------------+
| Client Growth (12 months)                     | Revenue Growth (12 months)                       |
| [Bar chart: new/active/churned per month]      | [Stacked area: new/expansion/churned revenue]    |
+--------------------------------------------------+--------------------------------------------------+
| Strategy Mix by Type                         | Subscription Plan Distribution                   |
| [Pie chart: Options/Futures/Equity/Crypto]     | [Bar chart: Basic/Pro/Enterprise/Institutional]   |
+--------------------------------------------------+--------------------------------------------------+
```

### 5.4 Operations/Support Dashboard

**Audience:** Support, Operations, Customer Success
**Update Frequency:** Real-time
**Layout:**

```
+--------------------------------------------------+--------------------------------------------------+
| Open Tickets                | 23                | Avg First Response Time       | 42 min            |
| (By priority: P1:1, P2:5)   |                    | (Target: < 1h)                 | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| Tickets Resolved Today      | 47                | Resolution Rate (SLA)         | 96%               |
|                               |                    | (Target: 95%)                  | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| OPS-060: OTR Status          | COMPLIANT         | OPS-061: Risk Breaches Today  | 3 prevented       |
| (Today)                       | [GREEN]            |                                 | [INFO]             |
+--------------------------------------------------+--------------------------------------------------+
| OPS-063: Order Rejection %   | 0.3%              | OPS-064: Broker Connectivity  | 99.95%            |
| (Target: < 1%)                | [GREEN]            | (Target: 99.9%)                 | [GREEN]           |
+--------------------------------------------------+--------------------------------------------------+
| Ticket Volume - Last 7 days                   | Ticket Resolution Time - Last 7 days             |
| [Bar chart: created vs resolved per day]       | [Box plot: resolution time distribution]          |
+--------------------------------------------------+--------------------------------------------------+
| Client Onboarding Pipeline                    | Support CSAT Trend - Last 30 days                |
| [Funnel: Contracted -> KYC -> Active]          | [Line chart: daily average CSAT]                  |
+--------------------------------------------------+--------------------------------------------------+
```

### 5.5 Algo IQ Trading Dashboard

**Audience:** Algo IQ Team, Compliance, Operations
**Update Frequency:** Real-time (during market hours)
**Layout:**

```
+--------------------------------------------------+--------------------------------------------------+
| Active Live Strategies       | 127               | Paper Trading Strategies      | 43                |
| (Today)                       |                    | (Today)                         |                    |
+--------------------------------------------------+--------------------------------------------------+
| Orders Placed (Today)        | 38,450            | Traded Value (Today)          | INR 67 Cr         |
| [Sparkline - per hour]       |                    | [Sparkline - per hour]          |                    |
+--------------------------------------------------+--------------------------------------------------+
| TECH-026: Decision Latency   | 0.45ms            | TECH-027: Round-Trip Latency  | 32ms              |
| (p50)                         |                    | (p50)                           |                    |
+--------------------------------------------------+--------------------------------------------------+
| OTR (Current)                | 42:1              | RMS Breaches (Today)          | 2 prevented       |
| (Limit: 100:1)                | [GREEN]            |                                  | [INFO]             |
+--------------------------------------------------+--------------------------------------------------+
| Strategy P&L (Top 10 - Today)                 | Exchange-wise Order Distribution                |
| [Horizontal bar chart: green/red]              | [Pie chart: NSE/BSE/MCX]                         |
+--------------------------------------------------+--------------------------------------------------+
| Order Flow Timeline - Last 5 min              | Risk Limit Utilization - Top Strategies          |
| [Sankey: Decision -> RMS -> OMS -> Exchange]   | [Gauge chart per strategy: position, loss, margin]|
+--------------------------------------------------+--------------------------------------------------+
```

---

## 6. Data Collection Methodology

### 6.1 Data Sources

| Data Category | Source System | Collection Method | Granularity |
|--------------|---------------|-------------------|-------------|
| Business Metrics | Internal DB, CRM, Billing System | Daily ETL pipeline | Transaction-level |
| Platform Uptime | Prometheus + Blackbox Exporter | Scraped every 15s | Per-component |
| API Performance | API Gateway metrics, Prometheus | Scraped every 15s | Per-endpoint |
| Infrastructure Metrics | Prometheus + Node Exporter | Scraped every 30s | Per-node/pod |
| Database Metrics | PostgreSQL Exporter | Scraped every 30s | Per-query level |
| Security Events | Audit log pipeline (Kafka) | Streaming | Per-event |
| Support Metrics | Support ticketing system | API integration | Per-ticket |
| Trading Metrics | OMS, RMS, TalkDelta internal metrics | Streaming | Per-order |
| Client Satisfaction | Survey platform | Scheduled collection | Per-survey |

### 6.2 Data Pipeline Architecture

```
Source Systems --> Kafka --> Stream Processing --> Time-Series DB / Data Warehouse --> Dashboards
                            |
                            +--> Alerting Engine --> PagerDuty / Slack / Email
                            |
                            +--> Data Lake (S3) --> Analytics / ML Pipelines
```

### 6.3 Data Quality Controls

| Control | Description | Frequency |
|---------|-------------|-----------|
| Completeness Check | Verify all expected data points are present | Hourly |
| Freshness Check | Verify data is within expected latency window | Real-time |
| Anomaly Detection | Automated detection of metric outliers | Continuous |
| Reconciliation | Cross-reference metrics across sources | Daily |
| Null/Zero Check | Flag metrics with unexpected null or zero values | Real-time |
| Schema Validation | Validate data conforms to expected schema | Per-ingestion |

### 6.4 Metric Calculation Methodologies

**Uptime Calculation:**
```
Uptime % = (Total Time - Downtime) / Total Time * 100
Where:
  - Downtime = Sum of all periods where service health check returned non-200
  - Total Time = Reporting period duration
  - Excludes planned maintenance windows (with prior notification)
```

**p95 Latency Calculation:**
```
For a given time window:
1. Collect all latency samples
2. Sort ascending
3. p95 = value at index floor(0.95 * N)
4. Recalculated every 5 minutes
```

**Client Retention Rate:**
```
Retention Rate = Clients at end of period - New clients acquired during period / Clients at start of period * 100
```

---

## 7. Reporting Frequency

### 7.1 Reporting Calendar

| Report Type | Frequency | Distribution | Audience |
|------------|-----------|-------------|----------|
| Real-time Dashboard | Continuous | Grafana (view access) | SRE, DevOps, Operations |
| Daily Status Report | Daily (9:00 AM IST) | Email + Slack | Engineering, Operations leads |
| Weekly Business Review | Weekly (Monday 10:00 AM) | Meeting + Slides | Leadership team |
| Monthly Business Review | Monthly (1st week) | Meeting + Report | Board, Leadership, Investors |
| Quarterly Business Review | Quarterly | Board presentation | Board of Directors |
| Incident Report | Per incident | Email + Post-mortem doc | All stakeholders |
| Compliance Report | Monthly / Quarterly | Formal submission | SEBI / Exchanges |
| Client Success Report | Monthly | Internal report | Customer Success, Product |
| SLA Compliance Report | Monthly | Internal report | Operations, Legal |

### 7.2 Report Templates

**Daily Status Report Structure:**

```
Subject: Narad Daily Status Report - [Date]

1. Platform Health:
   - Overall Uptime: [XX.XX%]
   - Agent Connectivity: [XX.X%]
   - Active Incidents: [Count]

2. Trading Activity (Previous Day):
   - Traded Value: [Amount]
   - Total Orders: [Count]
   - Active Strategies: [Count]

3. Operational Highlights:
   - Tickets Created: [Count] | Resolved: [Count]
   - Onboarding: [Count] new clients
   - Risk Events: [Count]

4. Upcoming:
   - Planned Changes: [List]
   - Scheduled Maintenance: [List]
```

**Weekly Business Review Structure:**

```
Agenda:
1. Business Update (10 min)
   - Client acquisition, Revenue, AUM trends
   - Pipeline update

2. Product Update (10 min)
   - Feature releases, adoption metrics
   - Backlog progress

3. Technology Update (10 min)
   - Uptime, performance, incidents
   - Capacity and scale

4. Operations Update (10 min)
   - Support metrics, onboarding
   - Compliance status

5. Risks & Blockers (10 min)
   - Key risks, mitigation
   - Decisions needed
```

---

## 8. Target vs Actual Tracking

### 8.1 Target Setting Methodology

| Metric Type | Target Setting Approach | Review Frequency |
|-------------|------------------------|-----------------|
| Growth metrics | Based on annual plan + stretch goals | Quarterly review |
| Reliability metrics | Industry standard + continuous improvement | Monthly review |
| Performance metrics | Based on SLAs and user experience research | Monthly review |
| Efficiency metrics | Historical trend + process improvement goals | Monthly review |

### 8.2 Target Tracking Format

Each metric is tracked against its target using a standardized status indicator:

| Status | Criteria | Indicator |
|--------|----------|-----------|
| On Track | Actual >= 95% of target | GREEN circle |
| At Risk | Actual between 80% and 94% of target | YELLOW triangle |
| Off Track | Actual < 80% of target | RED diamond |
| No Target | Metric is for monitoring only | GRAY circle |

### 8.3 Monthly Target Review Template

```
Metric: BIZ-002 - Active Clients
-------------------------------------------------
Target: 500 | Actual: 387 | Status: YELLOW
Trend: [Upward arrow - 12% MoM growth]
Gap: 113 clients to target
Projected achievement: Month 8 (vs target Month 6)
Key actions:
  1. Accelerate broker integration (2 pending)
  2. Launch referral program (planned Week 3)
  3. Increase marketing spend in Tier-2 cities
Owner: VP Sales | Next review: [Date]
```

### 8.4 Quarterly OKR Alignment

| Objective | Key Results | Related Metrics |
|-----------|------------|-----------------|
| Scale the platform to 1,000 active clients | KR1: 500 active clients by Q2; KR2: < 3 day onboarding; KR3: 90%+ client retention | BIZ-002, OPS-001, BIZ-005 |
| Achieve 99.99% platform reliability | KR1: 99.99% uptime; KR2: < 1h MTTR for SEV1; KR3: 0 critical vulnerabilities | TECH-001, OPS-042, TECH-063 |
| Launch 3 new broker integrations | KR1: ICICI Direct live; KR2: Groww live; KR3: Motilal Oswal live | BIZ-001 |
| Launch TalkDelta v3 with AI strategies | KR1: AI strategy builder shipped; KR2: 20% strategy success rate improvement; KR3: 50% feature adoption | BIZ-046, BIZ-024 |

---

## 9. Trend Analysis

### 9.1 Trend Analysis Methodology

| Analysis Type | Description | Frequency | Tool |
|--------------|-------------|-----------|------|
| Moving Average | 7-day and 30-day moving average for key metrics | Weekly | Grafana / Spreadsheet |
| Year-over-Year Comparison | Compare current period with same period last year | Monthly | Spreadsheet / BI Tool |
| Seasonality Analysis | Identify day-of-week, month-of-year patterns | Quarterly | Statistical analysis |
| Cohort Analysis | Track client behavior by onboarding cohort | Monthly | BI Tool |
| Correlation Analysis | Identify relationships between metrics | Monthly | Statistical analysis |
| Forecasting | Predict future values based on historical trends | Monthly | ML models / Statistical |

### 9.2 Key Trends to Monitor

| Trend | Metrics | Why Important |
|-------|---------|---------------|
| Client Growth Rate | BIZ-002 MoM growth % | Indicates market traction |
| Revenue per Client Trend | BIZ-008 over time | Indicates monetization effectiveness |
| Churn Rate Trend | 1 - BIZ-005 | Early warning for product/market issues |
| Latency Degradation | TECH-021/022/023 over weeks | Indicates scaling issues before they become critical |
| Error Rate Trend | TECH-063, error logs | Indicates quality improvement or degradation |
| Support Ticket Volume Trend | OPS-020 | Indicates product maturity or new issues |
| MTTR Trend | OPS-042 | Indicates operational maturity improvement |
| Deployment Frequency Trend | TECH-080 | Indicates engineering velocity |

### 9.3 Anomaly Detection

The system implements automated anomaly detection on all T1 metrics:

| Detection Method | Use Case |
|-----------------|----------|
| Standard deviation (3-sigma rule) | Latency, error rate, throughput metrics |
| Percentile-based thresholds | Revenue, AUM (business-sensitive) |
| Time-series decomposition | Seasonal metrics (trading volume) |
| ML-based (Isolation Forest) | Complex multi-variate anomalies |

### 9.4 Trend Review Schedule

| Review | Frequency | Participants | Focus |
|--------|-----------|-------------|-------|
| Daily Stand-up | Daily | Engineering, Operations | Immediate metric changes, incidents |
| Weekly Metrics Review | Weekly | Department leads | Weekly trends, target vs actual |
| Monthly Business Review | Monthly | Leadership team | Month-over-month, YTD trends |
| Quarterly Strategic Review | Quarterly | Board / Leadership | Long-term trends, OKR progress |
| Annual Planning | Annual | Leadership | Year-over-year, goal setting |

### 9.5 Trend Reporting Example

```
Metric: Active Clients (BIZ-002)
Period: Jan - Jun 2026

Month     | Jan    | Feb    | Mar    | Apr    | May    | Jun
Actual    | 220    | 248    | 275    | 310    | 348    | 387
Target    | 250    | 300    | 350    | 400    | 450    | 500
Variance  | -30    | -52    | -75    | -90    | -102   | -113
MoM Growth| 12.2%  | 12.7%  | 10.9%  | 12.7%  | 12.3%  | 11.2%

Analysis:
- Consistent MoM growth of 11-13%, indicating steady market traction
- Actual trailing target by widening gap (from -30 to -113)
- If current trend continues, target of 500 will be reached by Month 8 (August)
- Recommendation: Accelerate broker integrations and launch referral program

Forecast (next 3 months):
Month     | Jul (F) | Aug (F) | Sep (F)
Forecast  | 432     | 484     | 542
Confidence| 85%     | 70%     | 55%
```

---

## Appendix A: Full Metrics Catalog (Alphabetical)

| ID | Name | Category | Tier |
|----|------|----------|------|
| BIZ-001 | Active Brokers | Business | T1 |
| BIZ-002 | Active Clients | Business | T1 |
| BIZ-003 | Total AUM | Business | T1 |
| BIZ-004 | Monthly Active Users | Business | T2 |
| BIZ-005 | Client Retention Rate | Business | T1 |
| BIZ-006 | Net Revenue Retention | Business | T1 |
| BIZ-007 | Monthly Recurring Revenue | Business | T1 |
| BIZ-008 | Average Revenue Per Client | Business | T2 |
| BIZ-009 | Client Acquisition Cost | Business | T2 |
| BIZ-010 | Customer Lifetime Value | Business | T1 |
| BIZ-011 | LTV:CAC Ratio | Business | T1 |
| BIZ-012 | Subscription Plan Mix | Business | T2 |
| BIZ-020 | Daily Order Volume | Business | T2 |
| BIZ-021 | Daily Traded Value | Business | T1 |
| BIZ-022 | Active Strategies | Business | T2 |
| BIZ-023 | Strategies Per Client | Business | T3 |
| BIZ-024 | Strategy Success Rate | Business | T2 |
| BIZ-040 | Daily Active Strategies (Live) | Business | T2 |
| BIZ-048 | NPS Score | Business | T1 |
| BIZ-049 | CSAT Score | Business | T2 |
| TECH-001 | Overall Platform Uptime | Technology | T1 |
| TECH-021 | API Response Time (p95) | Technology | T1 |
| TECH-027 | Order Round-Trip Latency | Technology | T1 |
| TECH-063 | Vulnerabilities (Critical/High) | Technology | T1 |
| TECH-080 | Deployment Frequency | Technology | T2 |
| TECH-082 | Deployment Success Rate | Technology | T1 |
| TECH-083 | Mean Time to Recover (MTTR) | Technology | T1 |
| TECH-084 | Change Failure Rate | Technology | T1 |
| OPS-001 | Onboarding Time (End-to-End) | Operations | T1 |
| OPS-007 | Onboarding Drop-off Rate | Operations | T1 |
| OPS-021 | First Response Time | Operations | T1 |
| OPS-022 | Mean Time to Resolution | Operations | T1 |
| OPS-024 | Ticket Escalation Rate | Operations | T2 |
| OPS-026 | Support CSAT | Operations | T1 |
| OPS-040 | Total Incidents | Operations | T1 |
| OPS-041 | MTTA (Acknowledge) | Operations | T1 |
| OPS-042 | MTTR (Resolve) | Operations | T1 |
| OPS-043 | Incident Recurrence Rate | Operations | T1 |
| OPS-060 | OTR Compliance | Operations | T1 |
| OPS-061 | Risk Limit Breaches | Operations | T1 |
| OPS-063 | Order Rejection Rate (Exchange) | Operations | T2 |
| OPS-066 | Daily Settlement Accuracy | Operations | T1 |
| OPS-067 | Compliance Report Timeliness | Operations | T1 |

---

## Appendix B: Dashboard Access Matrix

| Dashboard | Admin | Operator | Developer | Viewer | Auditor | Executive |
|-----------|-------|----------|-----------|--------|---------|-----------|
| Executive Dashboard | Full | View | - | View | - | Full |
| Technology/SRE Dashboard | Full | Full | View | View | View | View |
| Business/Revenue Dashboard | Full | View | - | View | View | Full |
| Operations/Support Dashboard | Full | Full | View | View | View | View |
| Algo IQ Trading Dashboard | Full | Full | View | - | View | View |

---

**Document Maintainer:** Business Operations
**Review Cycle:** Quarterly (targets reviewed; metrics added/removed as needed)
**Next Review:** October 2026
