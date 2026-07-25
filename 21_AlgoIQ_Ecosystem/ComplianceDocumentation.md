# Algo IQ Compliance Documentation

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Confidential
**Owner:** Compliance Team

---

## Table of Contents

1. [Overview](#1-overview)
2. [Regulatory Framework](#2-regulatory-framework)
3. [Strategy Governance Compliance](#3-strategy-governance-compliance)
4. [Client Consent and Disclosure Requirements](#4-client-consent-and-disclosure-requirements)
5. [Audit Trail Requirements](#5-audit-trail-requirements)
6. [Risk Disclosure Documentation](#6-risk-disclosure-documentation)
7. [Exchange Compliance Requirements](#7-exchange-compliance-requirements)
8. [Data Retention Policies](#8-data-retention-policies)
9. [Privacy Compliance](#9-privacy-compliance)
10. [Internal Compliance Processes](#10-internal-compliance-processes)
11. [Compliance Reporting](#11-compliance-reporting)

---

## 1. Overview

### 1.1 Purpose

This document defines the comprehensive compliance framework for the Algo IQ ecosystem, ensuring adherence to all applicable regulations governing algorithmic trading in India. It covers SEBI regulations, exchange requirements, data protection laws, and internal governance standards.

### 1.2 Scope

This compliance framework applies to:

- TalkDelta Strategy Engine: Strategy creation, backtesting, deployment lifecycle
- Ganesh Risk Management System: Pre-trade and post-trade risk controls
- Surya Analytics Engine: Reporting, audit trail, performance measurement
- Order Management System (OMS): Order routing and execution
- All client-facing components of the Algo IQ ecosystem

### 1.3 Regulatory Authorities

| Authority | Jurisdiction | Applicable Regulations |
|-----------|-------------|----------------------|
| SEBI | India | SEBI Act 1992, SEBI (Algorithmic Trading) Circulars |
| NSE | National Stock Exchange | NSE Algo Trading Framework |
| BSE | Bombay Stock Exchange | BSE Algo Trading Guidelines |
| MCX | Multi Commodity Exchange | MCX Algo Trading Regulations |
| RBI | India | Foreign Exchange Management Act |
| MeitY | India | Information Technology Act, Data Protection |

### 1.4 Compliance Principles

| Principle | Description |
|-----------|-------------|
| Transparency | All algorithmic activities are fully disclosed to exchanges, brokers, and clients |
| Accountability | Every order can be traced to a specific strategy, user, and decision point |
| Risk Control | Automated pre-trade and post-trade risk checks on every order |
| Auditability | Complete, immutable audit trail of all trading activities |
| Client Protection | Informed consent, risk disclosure, and fair treatment |
| Data Privacy | Compliance with data protection laws for all client and trading data |

---

## 2. Regulatory Framework

### 2.1 SEBI Algorithmic Trading Regulations

**Key SEBI Circulars and Regulations:**

| Reference | Title | Key Requirements |
|-----------|-------|-----------------|
| SEBI/HO/MRD/DP/CIR/P/2018/62 | Algorithmic Trading Framework | Annual system audit, exchange approval, risk controls |
| SEBI/HO/MRD/DSA/CIR/P/2016/12 | Strengthening of Algo Trading | Enhanced supervision, unique algo ID, order-to-trade ratio |
| SEBI/HO/MRD/DP/CIR/P/2019/15 | Additional Risk Controls | Price bands, quantity limits, cumulative limits |
| SEBI Master Circular for Stock Brokers | Comprehensive Algo Guidelines | Approval workflow, testing, empanelment |

**Core SEBI Requirements:**

1. **Exchange Approval:** Every algorithmic trading strategy must be approved by the exchange before going live
2. **Unique Algo ID:** Each strategy must have a unique identifier registered with the exchange
3. **Annual System Audit:** Algorithmic trading systems must undergo annual audit by a CISA/CISA-qualified or equivalent auditor
4. **Risk Management:** Mandatory pre-order risk controls including price bands, quantity limits, and order rate limits
5. **Audit Trail:** Complete, time-stamped audit trail of all orders, trades, and system events
6. **Order-to-Trade Ratio:** Monitoring and compliance with exchange-specified order-to-trade ratio limits
7. **Kill Switch:** Ability to immediately stop all algo trading from a single control point

### 2.2 Exchange-Specific Requirements

#### National Stock Exchange (NSE)

| Requirement | Implementation |
|-------------|---------------|
| Algo Strategy Registration | Each strategy registered with NSE via broker; unique algo ID generated |
| Pre-Approval Testing | Strategy must pass NSE test environment testing (mock trading session) |
| Order Rate Limits | Maximum orders per second: 50 (base), higher with exchange approval |
| Auto-Risk Reduction Mode | NSE can place member in risk reduction mode, auto-cancelling all outstanding orders |
| Co-Location Compliance | If using co-location, additional certifications required |
| Annual Audit | CA/CISA-certified auditor must submit report to NSE by specified date |

#### Bombay Stock Exchange (BSE)

| Requirement | Implementation |
|-------------|---------------|
| Algo Registration | Similar to NSE - unique identifier, approval workflow |
| Trading System Audit | System security audit report required |
| Risk Management | Mandatory pre-trade risk controls configured in OMS |
| Disaster Recovery | DR site testing results reported to exchange |

### 2.3 Regulatory Risk Matrix

| Regulatory Risk | Impact | Likelihood | Mitigation |
|----------------|--------|-----------|------------|
| Unapproved strategy going live | High | Low | Ganesh enforces approval-gate; strategy cannot execute without approved status |
| Missing audit trail | High | Low | Immutable trade log; WORM storage; automated completeness checks |
| Risk limit breach | High | Medium | Real-time RMS enforcement; circuit breakers; kill switch |
| Client consent missing | High | Low | Digital consent capture; mandatory consent before strategy deployment |
| Data retention violation | Medium | Low | Automated retention policies; audit reporting |
| Order-to-trade ratio violation | Medium | Medium | Real-time OTR monitoring; automatic throttling |

---

## 3. Strategy Governance Compliance

### 3.1 Strategy Lifecycle Governance

Every strategy in TalkDelta must pass through governed stages:

```
CREATION --> BACKTESTING --> COMPLIANCE REVIEW --> PAPER TRADING --> 
EXCHANGE APPROVAL --> LIVE DEPLOYMENT --> MONITORING --> DEACTIVATION
```

### 3.2 Stage Gates and Approvals

| Stage | Gate | Approver | Evidence Required |
|-------|------|----------|-------------------|
| Creation | Strategy Definition | Developer self-serve | Strategy code, parameters, description |
| Backtesting | Backtest Completion | Automated system check | Backtest report: metrics, drawdown, Sharpe ratio |
| Compliance Review | Internal Approval | Compliance Officer | Backtest report, risk assessment, strategy documentation |
| Paper Trading | Simulation Period | Automated + Compliance | Minimum 5 days paper trading results |
| Exchange Approval | Exchange Submission | Broker + Exchange | Strategy details, risk parameters, test results |
| Live Deployment | Final Approval | Compliance Officer + Risk Manager | Exchange approval confirmation, risk limits configured |
| Monitoring | Continuous | Ganesh RMS | Real-time risk metrics, deviation alerts |
| Deactivation | Strategy Retirement | Developer or Compliance | Deactivation reason, final performance report |

### 3.3 Strategy Documentation Requirements

Each strategy must have:

1. **Strategy Description Document:**
   - Strategy name and unique ID
   - Trading logic description (plain language)
   - Markets and instruments traded
   - Entry and exit conditions
   - Position sizing methodology
   - Risk parameters and limits
   - Expected behavior in various market conditions

2. **Backtest Report:**
   - Period of historical data used
   - Performance metrics (returns, Sharpe, Sortino, max drawdown)
   - Win rate, profit factor, expectancy
   - Number of trades, average holding period
   - Impact of slippage and commissions
   - Out-of-sample test results

3. **Risk Assessment:**
   - Maximum position size
   - Maximum daily loss limit
   - Maximum drawdown limit
   - Correlation with existing strategies
   - Stress test results
   - Worst-case scenario analysis

### 3.4 Strategy Versioning and Change Management

| Change Type | Approval Required | Re-Testing Required | Re-Approval by Exchange |
|------------|-------------------|---------------------|------------------------|
| Minor parameter change (within limits) | Developer | No (monitoring only) | No |
| Risk limit increase | Compliance Officer | Yes (paper trading) | Yes |
| Logic/algorithm change | Compliance Officer | Yes (backtest + paper) | Yes |
| New instrument/market | Compliance Officer | Yes (full cycle) | Yes |
| Strategy deactivation | Developer + Compliance | No | Notification only |

---

## 4. Client Consent and Disclosure Requirements

### 4.1 Required Client Disclosures

Before a client can use any Algo IQ product, the following must be disclosed and acknowledged:

| Disclosure | Content | Format |
|-----------|---------|--------|
| Algorithmic Trading Risk Disclosure | Risks specific to algorithmic trading: system failures, rapid losses, latency issues, market impact | Mandatory document; electronic acceptance |
| Strategy-Specific Risk Disclosure | Risks of the specific strategy: max drawdown history, concentration risk, market-specific risks | Per-strategy document |
| Broker Agreement | Terms of broker relationship, commission structure, execution policies | Broker-provided; acknowledged in Algo IQ |
| Data Usage Consent | How client data is used, shared, and protected | Privacy policy; opt-in consent |
| SEBI Rights Disclosure | Client rights under SEBI regulations: grievance redressal, dispute resolution | Standard SEBI format |

### 4.2 Digital Consent Management

The Algo IQ platform implements a digital consent workflow:

1. **Presentation:** Client is presented with disclosure documents in-app
2. **Acknowledgment:** Client must scroll through entire document (tracked)
3. **Confirmation:** Client explicitly checks acknowledgment checkbox
4. **Electronic Signature:** Aadhaar-based eSign or OTP-based verification
5. **Timestamp:** System records exact timestamp of consent
6. **Storage:** Consent stored immutably in audit trail
7. **Renewal:** Annual re-consent required for ongoing services

### 4.3 Client Onboarding Checklist

- [ ] KYC verification completed (via broker or CERSAI)
- [ ] PAN verification completed
- [ ] Bank account verification completed
- [ ] Risk profiling questionnaire completed
- [ ] Algo trading risk disclosure acknowledged
- [ ] Broker agreement signed
- [ ] Data usage consent obtained
- [ ] Initial risk limits agreed and configured
- [ ] Demo/training session completed (if first-time algo user)
- [ ] Emergency contact details provided

---

## 5. Audit Trail Requirements

### 5.1 SEBI Audit Trail Mandates

Per SEBI regulations, the following must be logged with exact timestamps:

| Event Category | Events to Log | Retention |
|---------------|---------------|-----------|
| Order Events | Order generation (strategy decision), order placement, order modification, order cancellation, order rejection, order execution | 10 years |
| Trade Events | Trade confirmation, trade allocation, trade settlement | 10 years |
| Strategy Events | Strategy deployment, parameter change, strategy start/stop, approval events | 10 years |
| System Events | User login/logout, configuration changes, system errors, connectivity events | 10 years |
| Risk Events | Risk limit check (pass/fail), circuit breaker trigger, kill switch activation | 10 years |
| User Actions | All user interactions with trading systems, including parameter changes and overrides | 10 years |

### 5.2 Audit Trail Architecture

```
Strategy Engine (TalkDelta)
        |
        v
    Order Decision Log  ----  All strategy decision events
        |
        v
    RMS Check Log (Ganesh) ----  Pre-trade risk check results
        |
        v
    Order Sent Log (OMS) ----  Order sent to exchange
        |
        v
    Exchange Acknowledgment Log ----  Exchange response
        |
        v
    Trade Confirmation Log ----  Final trade record
        |
        v
    Immutable Storage (WORM) ----  Append-only, encrypted, HMAC-chained
```

### 5.3 Audit Trail Data Schema

```json
{
  "event_id": "at-20260717-00123456",
  "timestamp": "2026-07-17T10:30:45.123456+05:30",
  "sequence_number": 123456,
  "event_type": "order.placed",
  "source": "talkdelta-engine-v2.1.0",
  "strategy": {
    "id": "strat-delta-001",
    "name": "Nifty ITM Call Spread",
    "version": "v2.1.3",
    "algo_id_exchange": "ALGO-NSE-12345"
  },
  "client": {
    "id": "client-7890",
    "broker_client_id": "BRK-45678"
  },
  "order": {
    "order_id": "ord-20260717-001",
    "exchange_order_id": "20260717-NSE-0001-1234567",
    "symbol": "NIFTY",
    "exchange": "NSE",
    "segment": "FNO",
    "instrument_type": "OPTIDX",
    "strike_price": 24500,
    "option_type": "CE",
    "expiry": "2026-07-27",
    "action": "BUY",
    "quantity": 50,
    "price": 125.50,
    "order_type": "LIMIT",
    "product_type": "NRML",
    "validity": "DAY"
  },
  "risk_checks": {
    "position_limit": {"result": "PASS", "current": 100, "max": 500},
    "daily_loss_limit": {"result": "PASS", "current_pnl": -15000, "max_loss": -50000},
    "price_band": {"result": "PASS", "order_price": 125.50, "ref_price": 124.00, "band_percent": 10},
    "order_rate_limit": {"result": "PASS", "current_rate": 15, "max_rate": 50},
    "margin_check": {"result": "PASS", "required_margin": 313750, "available_margin": 5000000}
  },
  "result": "SUCCESS",
  "latency": {
    "decision_to_send_ms": 2,
    "send_to_ack_ms": 45
  },
  "hmac": "a1b2c3d4e5f6789012345678...",
  "prev_event_hmac": "z9y8x7w6v5u4t3s2r1q0..."
}
```

### 5.4 Audit Trail Integrity

| Mechanism | Description |
|-----------|-------------|
| HMAC Chaining | Each audit record includes HMAC of the previous record, creating an immutable chain |
| WORM Storage | Write-Once-Read-Many storage (S3 Object Lock with Compliance mode) |
| Periodic Merkle Proof | Hourly Merkle tree root published to external witness |
| Digital Signatures | All audit records signed with system signing key |
| Integrity Verification | Automated integrity check every 15 minutes; alert on mismatch |
| Replication | Audit logs replicated to at least two geographically separate locations |

---

## 6. Risk Disclosure Documentation

### 6.1 Standard Risk Disclosure Statement

The following standard risk disclosure must be presented to every Algo IQ client:

**ALGORITHMIC TRADING RISK DISCLOSURE STATEMENT**

1. Algorithmic trading involves the use of computer programs to automatically generate and execute trading decisions. While algorithmic trading can provide benefits, it also involves significant risks.

2. System Failures: Computer systems, networks, and software may fail, causing orders to not be executed according to the strategy's design or at all. This could result in financial losses.

3. Rapid Market Changes: In volatile market conditions, algorithmic strategies may generate a large number of orders in a short period, potentially resulting in significant losses before the system can be stopped.

4. Technical Risks: Latency in data feeds, order routing delays, or exchange system issues may affect strategy performance.

5. Strategy Limitations: Past performance (including backtested performance) is not indicative of future results. Strategies may perform differently in live markets due to market impact, liquidity constraints, and other factors.

6. Regulatory Risks: Changes in regulations, exchange rules, or tax laws may affect strategy viability and profitability.

7. No Guarantee of Profit: There is no guarantee that any strategy will be profitable. All trading involves risk of loss.

### 6.2 Strategy-Specific Risk Disclosure Template

```
STRATEGY RISK DISCLOSURE: [Strategy Name]
Strategy ID: [ID]
Version: [Version]

This strategy involves the following specific risks:

1. Market Risk: [Description of market conditions strategy may underperform]
2. Concentration Risk: [Maximum position concentration details]
3. Leverage Risk: [Leverage used, if any]
4. Liquidity Risk: [Instruments and potential liquidity constraints]
5. Model Risk: [Assumptions and limitations of the strategy model]

Historical Performance (Backtest):
- Period: [Dates]
- Total Return: [X%]
- Maximum Drawdown: [X%]
- Sharpe Ratio: [X]
- Win Rate: [X%]
- Total Trades: [N]

Paper Trading Performance:
- Period: [Dates]
- Total Return: [X%]
- Maximum Drawdown: [X%]

Risk Limits Configured:
- Maximum Position Size: [Value]
- Daily Loss Limit: [Value]
- Maximum Drawdown Limit: [Value]

I acknowledge that I have read and understood the risks associated with this strategy.
Client Signature: __________ Date: __________
```

---

## 7. Exchange Compliance Requirements

### 7.1 Strategy Approval Submission Package

When submitting a strategy for exchange approval, the following package is required:

| Document | Description | Responsibility |
|----------|-------------|---------------|
| Strategy Technical Document | Full description of strategy logic, parameters, and behavior | Development Team |
| Backtest Report | Comprehensive backtest results with methodology | Development Team |
| Risk Parameters | Defined risk limits and controls | Compliance + Risk |
| System Architecture | Overview of trading system and connectivity | Engineering Team |
| Compliance Declaration | Statement of compliance with SEBI/exchange norms | Compliance Officer |
| Broker Authorization | Broker's authorization to submit for exchange approval | Broker |

### 7.2 Exchange Connectivity Compliance

| Requirement | Implementation |
|-------------|---------------|
| Dedicated connectivity (leased line) | For high-frequency strategies; documented circuit ID |
| Redundancy | Primary + backup connectivity; documented failover procedure |
| Bandwidth monitoring | Real-time bandwidth usage; alerting on anomalies |
| Security certification | System security audit; penetration test report |
| BCP/DR | Business continuity plan; disaster recovery site test results |

### 7.3 Order-to-Trade Ratio (OTR) Compliance

| Parameter | Exchange Limit | Monitoring | Action on Breach |
|-----------|---------------|-----------|-----------------|
| Daily OTR | 100:1 (varies by exchange) | Real-time monitoring via Ganesh RMS | Automatic order throttling; alert to Compliance |
| Concurrent orders | 500 (exchange-defined) | Real-time count | Queue excess orders; alert |
| Modified orders | Included in OTR calculation | Tracked per-order modification chain | Included in OTR monitoring |

### 7.4 Exchange Audit Requirements

| Audit Type | Frequency | Scope | Auditor Qualification |
|-----------|-----------|-------|----------------------|
| System Audit (NSE/BSE) | Annual | Complete trading system, risk controls, connectivity, security | CISA / DISA / CISM qualified |
| Algo Strategy Audit | Per-deployment | Strategy logic, risk parameters, backtest methodology | Internal Compliance + External Auditor |
| Security Audit | Annual | Network security, access controls, encryption, vulnerability assessment | CERT-IN empaneled auditor |
| DR Drill | Semi-annual | Failover testing, data recovery, connectivity restoration | Self + Exchange observers |

---

## 8. Data Retention Policies

### 8.1 Retention Schedule

| Data Category | Retention Period | Storage | Justification |
|--------------|-----------------|---------|---------------|
| Order logs | 10 years | WORM + Cold Storage | SEBI requirement |
| Trade logs | 10 years | WORM + Cold Storage | SEBI requirement |
| Strategy definitions | 10 years | Immutable DB | SEBI requirement |
| Audit trail | 10 years | WORM + Offsite backup | SEBI requirement |
| Client KYC documents | 10 years after account closure | Encrypted storage | PMLA requirement |
| Client consent records | 10 years after account closure | Immutable DB | SEBI requirement |
| Backtest reports | 10 years | Archived storage | Audit reference |
| System logs (non-trade) | 3 years | Loki + Cold storage | Operational need |
| Performance metrics | 10 years | Time-series DB | Business analytics |
| Communication records | 10 years | Archived storage | SEBI requirement (client communications) |
| Error logs | 3 years | Loki + Cold storage | Debugging |
| Access logs | 10 years | WORM storage | Security audit |

### 8.2 Data Destruction Policy

| Data State | Destruction Method | Verification |
|-----------|-------------------|-------------|
| Active database records | Logical deletion + periodic purge | Query verification |
| Backups | Expired backups automatically deleted | Backup catalog audit |
| Cold storage (S3 Glacier) | Lifecycle policy deletes after retention | S3 inventory reports |
| WORM storage | Data remains until compliance lock expires | Compliance lock verification |
| Test/Dev environments | Anonymized/synthetic data only | Periodic audit |
| Client-requested deletion | Deletion within 30 days of verified request | Confirmation + audit log |

### 8.3 Data Classification

| Classification | Examples | Access Control | Encryption |
|---------------|----------|---------------|------------|
| Restricted | Client PII, KYC documents, bank details | Role-based (Compliance + select admins) | AES-256 at rest + TLS in transit |
| Confidential | Strategy IP, trade data, P&L, risk parameters | Role-based (need-to-know) | AES-256 at rest + TLS in transit |
| Internal | System logs, performance metrics, operational data | Role-based (team-level) | AES-256 at rest |
| Public | Marketing materials, published documentation | Open access | Not applicable |

---

## 9. Privacy Compliance

### 9.1 Applicable Privacy Regulations

| Regulation | Jurisdiction | Key Requirements |
|-----------|-------------|-----------------|
| IT Act 2000 (India) | India | Data protection, reasonable security practices |
| IT (Reasonable Security Practices) Rules 2011 | India | ISO 27001 equivalent security standards |
| Digital Personal Data Protection Act 2023 | India | Consent management, data principal rights, breach notification |
| GDPR (if EU clients) | EU | Data subject rights, DPO appointment, cross-border data transfer |

### 9.2 Data Principal Rights (per DPDP Act 2023)

| Right | Implementation in Algo IQ |
|-------|--------------------------|
| Right to access | Clients can request summary of personal data held via SSOC portal or API |
| Right to correction | Self-service profile updates; KYC correction via support |
| Right to erasure | Account closure + data deletion (subject to regulatory retention) |
| Right to grievance redressal | In-app grievance filing; response within 30 days |
| Right to nominate | Nominee designation for account |

### 9.3 Consent Management

| Consent Type | Collection Method | Validity Period | Withdrawal Mechanism |
|-------------|-------------------|-----------------|---------------------|
| Trading services consent | Digital signature during onboarding | Until withdrawn | Portal/API withdrawal |
| Marketing communications | Opt-in checkbox | Until withdrawn | Unsubscribe link |
| Data sharing with brokers | Explicit consent per broker | Ongoing | Service may be limited if withdrawn |
| Analytics/improvement | Opt-in consent | Until withdrawn | Portal opt-out |

### 9.4 Data Breach Notification

| Requirement | Timeline | Recipients |
|------------|----------|-----------|
| Breach detection | Immediate internal notification | CISO + Compliance Officer |
| Internal assessment | Within 24 hours | Incident Response Team |
| Regulator notification (DPDP) | Within 72 hours of becoming aware | Data Protection Board of India |
| Affected data principal notification | Without unreasonable delay | Affected clients |
| Exchange notification (if trading data) | Within 24 hours | Relevant exchanges |
| Public disclosure (if required) | Per regulatory guidance | Via official website |

---

## 10. Internal Compliance Processes

### 10.1 Compliance Organization

| Role | Responsibility |
|------|---------------|
| Chief Compliance Officer (CCO) | Overall compliance oversight; regulatory liaison |
| Compliance Manager | Day-to-day compliance operations; strategy approvals |
| Risk Manager | Risk parameter configuration; risk monitoring |
| Compliance Analyst | Strategy review; audit trail monitoring; report generation |
| Internal Auditor | Independent assessment of compliance controls |
| External Auditor | Annual system audit for exchange submission |

### 10.2 Compliance Calendar

| Activity | Frequency | Month | Owner |
|----------|-----------|-------|-------|
| Strategy approvals review | Continuous | - | Compliance Manager |
| Risk parameter review | Monthly | Every month | Risk Manager |
| OTR report submission | Monthly (to exchange) | By 7th of next month | Compliance Analyst |
| Internal compliance audit | Quarterly | Mar, Jun, Sep, Dec | Internal Auditor |
| Client consent renewal | Annual | Anniversary of onboarding | Automated + Compliance |
| Annual system audit (NSE) | Annual | Dec-Feb (per exchange cycle) | External Auditor |
| Annual system audit (BSE) | Annual | Apr-Jun (per exchange cycle) | External Auditor |
| DR drill | Semi-annual | Mar, Sep | Engineering + Compliance |
| Policy review | Annual | Jan | CCO |
| Regulatory update review | Monthly | Every month | Compliance Manager |
| Compliance training | Annual | Jun | CCO |

### 10.3 Compliance Monitoring

| Monitor | Method | Alert Threshold |
|---------|--------|----------------|
| Unapproved strategy deployment | Ganesh pre-execution gate | Immediate block + alert |
| Risk limit breach | Ganesh real-time RMS | Immediate block + alert |
| OTR approaching limit | Real-time counter | Alert at 80% of limit, block at 100% |
| Missing audit trail entries | Hourly completeness check | Alert if >0 missing |
| Client consent expiry | Daily scan | Alert 30 days before expiry |
| Strategy drift (behavior change) | ML-based anomaly detection | Alert on >2 sigma deviation |
| Unauthorized access attempts | Audit log monitoring | Alert on >3 attempts in 5 minutes |

### 10.4 Incident Reporting to Regulators

| Incident Type | Report To | Timeline | Format |
|--------------|-----------|----------|--------|
| System failure affecting trading | Exchange (NSE/BSE) | Within 24 hours | Incident report |
| Data breach | DPB India + Exchange | Within 72 hours | Breach notification |
| Regulatory violation | SEBI | Per SEBI guidelines | Formal submission |
| Client complaint escalation | Exchange Grievance Cell | Within 15 days | Grievance response |
| Material change to system | Exchange | 15 days before change | Change notification |

---

## 11. Compliance Reporting

### 11.1 Standard Compliance Reports

| Report | Content | Frequency | Audience |
|--------|---------|-----------|----------|
| Daily Compliance Summary | Day's trading activity, risk events, OTR, incidents | Daily | Compliance + Risk |
| Strategy Performance Report | Per-strategy: P&L, drawdown, risk metrics vs limits | Weekly | Compliance + Strategy Owners |
| Monthly Compliance Report | All compliance metrics, incidents, regulatory updates | Monthly | CCO + Management |
| Quarterly Board Report | High-level compliance status, major issues, trends | Quarterly | Board / Senior Management |
| Annual Compliance Certificate | Annual compliance status, audit results, recommendations | Annual | Exchange + SEBI |
| Regulatory Filing Package | Exchange-required reports, filings, and declarations | Per exchange calendar | Exchange |

### 11.2 Compliance Dashboard (Surya)

The Surya Analytics Engine provides a real-time compliance dashboard:

| Dashboard Panel | Metrics | Visualization |
|----------------|---------|---------------|
| Strategy Status Overview | Active, Paper Trading, Pending Approval, Deactivated | Status cards |
| OTR Tracker | Daily OTR (actual vs limit), per-strategy OTR | Line chart + gauge |
| Risk Limit Utilization | Position limit %, loss limit %, margin utilization % | Gauges |
| Approval Queue | Strategies pending compliance review | Table with aging |
| Audit Trail Completeness | Expected vs actual events, gaps detected | Stat + timeline |
| Consent Status | Active, expiring soon (<30d), expired | Bar chart |
| Incident Log | Recent compliance incidents, severity, resolution | Table |
| Regulatory Calendar | Upcoming filings, audits, renewals | Calendar widget |

### 11.3 Compliance Metrics and KPIs

| KPI | Target | Measurement |
|-----|--------|-------------|
| Strategy approval turnaround time | < 3 business days | Average time from submission to approval |
| OTR compliance rate | 100% below limit | Daily OTR / Exchange limit |
| Risk limit breach events | 0 | Count of breaches per month |
| Audit trail completeness | 100% | (Events logged / Events expected) x 100 |
| Client consent currency | 100% | Active clients with valid consent / Total active clients |
| Incident response time | < 4 hours | Time from detection to containment |
| Regulatory filing timeliness | 100% on time | Filings submitted / Filings due |
| Audit finding resolution | < 30 days | Time from finding to resolution |

### 11.4 Escalation Matrix

| Issue | Level 1 (T+0) | Level 2 (T+4h) | Level 3 (T+24h) |
|-------|--------------|----------------|-----------------|
| Risk limit breach | Compliance Analyst | CCO | SEBI (if material) |
| Unauthorized trading | Compliance Manager | CCO | Exchange + SEBI |
| System outage | Engineering Lead | CCO | Exchange notification |
| Data breach | CISO + CCO | CEO | DPB India + Exchange |
| Client complaint | Support + Compliance Analyst | Compliance Manager | Exchange Grievance (day 15) |

---

## Appendix A: Reference Documents

| Document | Location |
|----------|----------|
| SEBI Master Circular for Algorithmic Trading | SEBI Website |
| NSE Algorithmic Trading Framework | NSE Member Portal |
| BSE Algorithmic Trading Guidelines | BSE Member Portal |
| IT Act 2000 & Rules | MeitY Website |
| DPDP Act 2023 | MeitY Website |
| ISO 27001:2022 | ISO Standards |
| Narad Security Architecture | 10_Security/SecurityArchitecture.md |
| Narad RBAC Model | 10_Security/RBACModel.md |
| Incident Response Runbook | 12_Runbooks/IncidentResponse.md |

## Appendix B: Compliance Checklist for New Strategy Deployment

- [ ] Strategy document completed and reviewed
- [ ] Backtest completed with satisfactory results
- [ ] Risk parameters defined (position limit, loss limit, drawdown limit)
- [ ] OTR impact assessment completed
- [ ] Compliance Officer approval obtained
- [ ] Paper trading completed (minimum 5 days)
- [ ] Paper trading results reviewed by Compliance
- [ ] Exchange approval package prepared
- [ ] Broker submitted to exchange
- [ ] Exchange approval received
- [ ] Risk limits configured in Ganesh RMS
- [ ] Kill switch tested and documented
- [ ] Client consent obtained (if client-specific strategy)
- [ ] Audit trail configuration verified
- [ ] Monitoring dashboards configured
- [ ] Post-deployment review scheduled (day 1, day 7, day 30)

---

**Document Maintainer:** Compliance Team
**Review Cycle:** Quarterly (or as per regulatory changes)
**Next Review:** October 2026
