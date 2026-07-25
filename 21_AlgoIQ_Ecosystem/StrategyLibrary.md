# AlgoIQ Ecosystem — Strategy Library

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Quant / Strategy Management  
> **Audience:** Quant Developers, Traders, Risk, Compliance

---

## Table of Contents

1. [Strategy Categories](#strategy-categories)
2. [Strategy Template Format](#strategy-template)
3. [Strategy Lifecycle](#strategy-lifecycle)
4. [Strategy Governance Workflow](#strategy-governance)
5. [Performance Metrics Template](#performance-metrics)
6. [Strategy Documentation Requirements](#documentation-requirements)
7. [Strategy Naming Convention](#naming-convention)
8. [Strategy Parameter Schema](#parameter-schema)
9. [Strategy Risk Classification](#risk-classification)

---

## Strategy Categories

### 1. Arbitrage Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| ARB-CAL-* | Calendar arbitrage — same underlying, different expiries | ARB-CAL-001: Nifty Weekly-Monthly spread |
| ARB-SYN-* | Synthetic arbitrage — put-call parity, futures-options | ARB-SYN-002: Synthetic long vs futures |
| ARB-INS-* | Inter-exchange arbitrage | ARB-INS-003: NSE-BSE cash arbitrage |
| ARB-ETF-* | ETF arbitrage — ETF vs basket of underlying | ARB-ETF-004: Nifty ETF vs basket |
| ARB-COV-* | Convertible arbitrage | ARB-COV-005: Convertible bond vs equity |
| ARB-MER-* | Merger arbitrage | ARB-MER-006: Pre/post merger spread |

**Risk Profile:** Low risk, market neutral, low return per trade, high volume, high capital

**Key Metrics:**
- Spread capture ratio: >80%
- Win rate: >85%
- Max drawdown: <5%
- Sharpe target: >2.0

---

### 2. Delta Neutral Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| DNE-GEX-* | Gamma scalping — long gamma, scalp delta | DNE-GEX-001: Nifty straddle gamma scalp |
| DNE-MM-* | Market making — bid-ask spread capture | DNE-MM-002: Options market making |
| DNE-DSP-* | Dispersion trading — index vs constituents vol | DNE-DSP-003: Nifty vs top 10 stocks |
| DNE-VRP-* | Volatility risk premium harvesting | DNE-VRP-004: Short strangle delta hedged |

**Risk Profile:** Low to medium risk, delta hedged, profits from gamma/theta/vol

**Key Metrics:**
- Delta exposure: <5% of notional at all times
- Gamma exposure: Positive preferred
- Sharpe target: >1.5
- Max drawdown: <10%

---

### 3. Directional Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| DIR-TRD-* | Trend following — momentum, moving average cross | DIR-TRD-001: EMA crossover with ADX filter |
| DIR-MEA-* | Mean reversion — overbought/oversold | DIR-MEA-002: RSI mean reversion |
| DIR-BRK-* | Breakout trading — support/resistance breaks | DIR-BRK-003: Opening range breakout |
| DIR-PAT-* | Pattern-based — chart pattern recognition | DIR-PAT-004: Flag pattern breakout |
| DIR-MOM-* | Momentum — relative strength, rate of change | DIR-MOM-005: 52-week high momentum |
| DIR-PUL-* | Pullback trading — trend continuation | DIR-PUL-006: Moving average pullback |

**Risk Profile:** Medium to high risk, directional exposure, significant drawdowns possible

**Key Metrics:**
- Win rate: >40%
- Profit factor: >1.5
- Max drawdown: <20%
- Sharpe target: >1.0

---

### 4. Theta Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| THT-STR-* | Short strangle — sell OTM call + put | THT-STR-001: Nifty weekly short strangle |
| THT-STD-* | Short straddle — sell ATM call + put | THT-STD-002: Bank Nifty short straddle |
| THT-IRN-* | Iron condor — short strangle with wings | THT-IRN-003: Nifty iron condor |
| THT-CAL-* | Calendar spread — sell near, buy far | THT-CAL-004: Options calendar spread |
| THT-RAT-* | Ratio spread — sell more, buy fewer | THT-RAT-005: 1x2 ratio put spread |
| THT-BFL-* | Butterfly spread — limited risk theta | THT-BFL-006: Iron butterfly |

**Risk Profile:** Medium risk, time decay advantage, vulnerable to sharp moves

**Key Metrics:**
- Theta/Delta ratio: >0.3
- Win rate: >65%
- Max drawdown: <15%
- Sharpe target: >1.2

---

### 5. Volatility Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| VOL-RV-* | Realized vs Implied volatility | VOL-RV-001: Long cheap vol, short rich vol |
| VOL-IVR-* | IV rank/percentile based | VOL-IVR-002: Low IV rank long vega |
| VOL-VRP-* | Volatility risk premium | VOL-VRP-003: Systematic VRP harvesting |
| VOL-EVE-* | Event volatility — earnings, budget | VOL-EVE-004: Pre-earnings vol crush |
| VOL-ARB-* | Volatility arbitrage — futures vs options vol | VOL-ARB-005: VIX futures vs options vol |
| VOL-REG-* | Volatility regime switching | VOL-REG-006: High vol / Low vol regime |

**Risk Profile:** Medium risk, volatility dependent, requires vol surface modeling

**Key Metrics:**
- Vega exposure: Managed per limits
- Volatility forecasting accuracy: >60%
- Sharpe target: >1.3
- Correlation to market: <0.3 (preferred)

---

### 6. Opportunity Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| OPP-EVE-* | Event-driven — results, dividends, splits | OPP-EVE-001: Pre-results option strategy |
| OPP-COR-* | Corporate action driven — buyback, rights | OPP-COR-002: Buyback arbitrage |
| OPP-IND-* | Index rebalancing — addition/deletion | OPP-IND-003: Index inclusion trade |
| OPP-EXP-* | Expiry day — weekly/monthly expiry | OPP-EXP-004: Expiry day gamma effects |
| OPP-SEA-* | Seasonal patterns — month-end, holidays | OPP-SEA-005: Month-end window dressing |
| OPP-SEC-* | Sector rotation — cyclical, defensive | OPP-SEC-006: Sector momentum rotation |

**Risk Profile:** Variable, event-dependent, time-bound execution

**Key Metrics:**
- Event prediction accuracy: >65%
- Average holding period: Event-specific
- Sharpe target: >1.5
- Capacity-constrained: Yes

---

### 7. Portfolio Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| POR-AA-* | Asset allocation — strategic/tactical | POR-AA-001: Dynamic equity-debt allocation |
| POR-RP-* | Risk parity — equal risk contribution | POR-RP-002: Multi-asset risk parity |
| POR-FCT-* | Factor-based — value, momentum, quality | POR-FCT-003: Multi-factor equity model |
| POR-MOM-* | Momentum — cross-sectional, time-series | POR-MOM-004: Cross-sectional momentum |
| POR-BLH-* | Buy-low-hold — value with catalysts | POR-BLH-005: Deep value with triggers |
| POR-GIP-* | Goal-based investing portfolio | POR-GIP-006: Retirement glide-path |

**Risk Profile:** Low to medium, diversified, longer holding periods

**Key Metrics:**
- Portfolio turnover: <100% annual
- Tracking error: <8%
- Information ratio: >0.5
- Max drawdown: <15%

---

### 8. Intraday Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| INT-ORB-* | Opening range breakout | INT-ORB-001: 5-min ORB |
| INT-SCP-* | Scalping — small quick profits | INT-SCP-002: Order flow scalping |
| INT-VAP-* | VWAP-based | INT-VAP-003: VWAP reversion |
| INT-MOM-* | Intraday momentum | INT-MOM-004: Gap and go |
| INT-REV-* | Intraday reversals | INT-REV-005: Afternoon reversal |
| INT-BOS-* | Break of structure | INT-BOS-006: Previous day high/low break |

**Risk Profile:** Medium to high risk, same-day exit, high turnover

**Key Metrics:**
- Win rate: >45%
- Profit factor: >1.3
- Max daily loss: <3% of capital
- Trading hours: 09:15 — 15:10

---

### 9. Swing Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| SWG-PUL-* | Pullback to moving average | SWG-PUL-001: 20 EMA pullback |
| SWG-FLG-* | Flag/pennant patterns | SWG-FLG-002: Bull flag breakout |
| SWG-SUP-* | Support/resistance bounce | SWG-SUP-003: Key level bounce |
| SWG-MOM-* | Swing momentum | SWG-MOM-004: ADX swing |
| SWG-RSI-* | RSI-based swings | SWG-RSI-005: RSI divergence |
| SWG-VOL-* | Volatility contraction/expansion | SWG-VOL-006: NR7 breakouts |

**Risk Profile:** Medium risk, 2-10 day holding, overnight risk

**Key Metrics:**
- Win rate: >50%
- Average holding period: 3-7 days
- Max drawdown: <12%
- Sharpe target: >1.2

---

### 10. Positional Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| POS-TRD-* | Trend following — medium-term | POS-TRD-001: 50/200 DMA crossover |
| POS-VAL-* | Value investing — fundamentals-based | POS-VAL-002: Low P/E + high ROE |
| POS-GRO-* | Growth investing — earnings growth | POS-GRO-003: Earnings momentum |
| POS-QUA-* | Quality — high ROCE, low debt | POS-QUA-004: Quality at reasonable price |
| POS-DIV-* | Dividend yield — high dividend | POS-DIV-005: Dividend aristocrats |
| POS-SML-* | Small-cap / Mid-cap | POS-SML-006: Small-cap momentum |

**Risk Profile:** Medium risk, weeks to months holding, fundamental analysis

**Key Metrics:**
- Win rate: >55%
- Average holding period: 30-90 days
- Max drawdown: <18%
- Sharpe target: >1.0

---

### 11. AI / ML Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| AIM-NLP-* | NLP-based — news, sentiment, events | AIM-NLP-001: RBI policy sentiment trading |
| AIM-PRE-* | Price prediction — deep learning | AIM-PRE-002: LSTM price direction |
| AIM-OPT-* | Options pricing — ML fair value | AIM-OPT-003: Neural net fair value options |
| AIM-REG-* | Regime prediction — market state | AIM-REG-004: Random forest regime classifier |
| AIM-RL-* | Reinforcement learning — policy optimization | AIM-RL-005: DQN for trade execution |
| AIM-ENS-* | Ensemble models — model stacking | AIM-ENS-006: Ensemble of 5 models |

**Risk Profile:** Variable, model-dependent, requires continuous monitoring

**Key Metrics:**
- Model accuracy: >55% (direction)
- Feature stability PSI: <0.1
- Data drift detection: Daily
- Model retraining: Weekly to monthly

---

### 12. Hedging Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| HDG-DLT-* | Delta hedging — portfolio protection | HDG-DLT-001: Futures hedge for portfolio |
| HDG-PUT-* | Protective puts — downside protection | HDG-PUT-002: Nifty put hedge |
| HDG-CLR-* | Collar — funded put with short call | HDG-CLR-003: Zero-cost collar |
| HDG-TAL-* | Tail risk hedging — deep OTM protection | HDG-TAL-004: Deep OTM put ladder |
| HDG-DYN-* | Dynamic hedging — responsive adjustment | HDG-DYN-005: Dynamic delta hedge |
| HDG-CRS-* | Cross-asset hedging | HDG-CRS-006: Currency hedge for equities |

**Risk Profile:** Low risk (protective), cost may drag returns

**Key Metrics:**
- Hedge effectiveness: >80%
- Cost of hedge: <2% annual
- Correlation with hedged asset: Strong negative
- VIX sensitivity: Positive during crashes

---

### 13. Quantitative Strategies

| Strategy ID Pattern | Description | Example |
|---------------------|-------------|---------|
| QNT-FCT-* | Factor investing — systematic factors | QNT-FCT-001: Value + Momentum + Quality |
| QNT-STA-* | Statistical arbitrage — pairs/cointegration | QNT-STA-002: Cointegrated pairs |
| QNT-MTL-* | Multi-timeframe — signal fusion | QNT-MTL-003: Multi-TF trend |
| QNT-ALT-* | Alternative data — satellite, social, web | QNT-ALT-004: Satellite-based commodity |
| QNT-GLB-* | Global macro — currency, rates, commodities | QNT-GLB-005: Carry trade systematic |
| QNT-MKT-* | Market microstructure — order book | QNT-MKT-006: Order book imbalance |

**Risk Profile:** Medium risk, quantitative edge, systematic execution

**Key Metrics:**
- Sharpe target: >1.5
- Capacity: Generally high
- Model decay monitoring: Monthly
- Factor turnover: <50% monthly

---

## Strategy Template Format {#strategy-template}

### Standard Strategy Specification Document

```yaml
strategy:
  id: "STR-YYYY-NNN"
  name: "Descriptive Strategy Name"
  version: "1.0.0"
  category: "Directional / Trend Following"
  sub_category: "Moving Average Crossover"
  status: "Backtested"
  
metadata:
  author: "Quant Developer Name"
  created_date: "YYYY-MM-DD"
  last_modified: "YYYY-MM-DD"
  approved_by: ""
  approval_date: ""
  production_date: ""
  
strategy_logic:
  description: >
    Detailed plain-English description of what the strategy does,
    the market inefficiency it exploits, and why it should work.
  
  entry_conditions:
    - condition_id: "ENT-001"
      description: "20 EMA crosses above 50 EMA"
      logic: "ema_20 > ema_50 AND prev_ema_20 <= prev_ema_50"
      timeframe: "15-minute"
      
    - condition_id: "ENT-002"
      description: "ADX above 25 for trend confirmation"
      logic: "adx_14 > 25"
      timeframe: "15-minute"
      
  exit_conditions:
    - condition_id: "EXT-001"
      description: "Stop-loss at 2% below entry"
      logic: "price <= entry_price * 0.98"
      type: "STOP_LOSS"
      
    - condition_id: "EXT-002"
      description: "Target at 4% above entry"  
      logic: "price >= entry_price * 1.04"
      type: "TARGET"
      
    - condition_id: "EXT-003"
      description: "Trailing stop at 3% from peak"
      logic: "price <= peak_price * 0.97"
      type: "TRAILING_STOP"
      
    - condition_id: "EXT-004"
      description: "Time stop — exit if not in profit after 10 bars"
      logic: "bars_held >= 10 AND pnl <= 0"
      type: "TIME_STOP"

  position_sizing:
    method: "VOLATILITY_ADJUSTED"
    description: "Position sized to risk 2% of capital per trade"
    formula: "position_size = (capital * 0.02) / (entry_price * ATR_14 * multiplier)"
    max_position_pct: 0.10
    max_leverage: 1.0
    
  filters:
    - filter_id: "FLT-001"
      description: "No trading during first 15 minutes"
      logic: "time > 09:30"
      
    - filter_id: "FLT-002"
      description: "Stock price above Rs. 100"
      logic: "close > 100"
      
    - filter_id: "FLT-003"
      description: "Minimum volume filter"
      logic: "volume > sma(volume, 20) * 1.5"

parameters:
  ema_fast: 20
  ema_slow: 50
  adx_period: 14
  adx_threshold: 25
  stop_loss_pct: 0.02
  target_pct: 0.04
  trailing_stop_pct: 0.03
  time_stop_bars: 10
  risk_per_trade_pct: 0.02
  atr_period: 14
  min_price: 100
  volume_multiplier: 1.5
  exclude_first_minutes: 15

universe:
  segment: "NSE_EQ"
  type: "CASH"
  symbols: []  # Empty = dynamic universe
  symbol_filter: "NIFTY_500 AND FUTURES_AVAILABLE"
  
schedule:
  trading_days: ["MONDAY","TUESDAY","WEDNESDAY","THURSDAY","FRIDAY"]
  session: "INTRADAY"
  start_time: "09:30"
  end_time: "15:10"
  exit_before_close: true
  exit_minutes_before: 20

risk_parameters:
  max_position_value: 50000000
  max_daily_turnover: 200000000
  max_daily_loss: 5000000
  max_drawdown_pct: 0.25
  max_leverage: 3.0
  max_correlation_with_existing: 0.70

performance_targets:
  target_sharpe: 1.2
  target_return_annual: 0.20
  max_drawdown_acceptable: 0.20
  min_win_rate: 0.40
  min_profit_factor: 1.50

data_requirements:
  - field: "open"
    type: "OHLCV"
    frequency: "15min"
    source: "Lakshmi"
  - field: "high"
    type: "OHLCV"
    frequency: "15min"
    source: "Lakshmi"
  - field: "low"
    type: "OHLCV"
    frequency: "15min"
    source: "Lakshmi"
  - field: "close"
    type: "OHLCV"
    frequency: "15min"
    source: "Lakshmi"
  - field: "volume"
    type: "OHLCV"
    frequency: "15min"
    source: "Lakshmi"

dependencies:
  engines:
    - "Surya"
    - "Vega"
    - "Rakshak"
    - "Lakshmi"
  services:
    - "Connector Hub"
    - "Monitoring Platform"
    
tags:
  - "trend-following"
  - "ema-crossover"
  - "technical"
  - "nifty-500"
```

---

## Strategy Lifecycle {#strategy-lifecycle}

### Lifecycle States

```
                    ┌──────────┐
                    │  DRAFT   │
                    └────┬─────┘
                         │ Complete specification + peer review
                         ▼
                    ┌──────────┐
                    │BACKTESTED│
                    └────┬─────┘
                         │ Pass all validation tests
                         ▼
                    ┌──────────┐
                    │PAPER TRADE│ (Optional: 1-4 weeks live data)
                    └────┬─────┘
                         │ Pass governance approval
                         ▼
                    ┌──────────┐
                    │ APPROVED │
                    └────┬─────┘
                         │ Deploy to production
                         ▼
                    ┌──────────┐
                    │PRODUCTION│
                    └────┬─────┘
                         │
              ┌──────────┼──────────┐
              ▼          ▼          ▼
         ┌────────┐ ┌────────┐ ┌──────────┐
         │ PAUSED │ │OPTIMIZE│ │ RETIRED  │
         └───┬────┘ └───┬────┘ └──────────┘
             │          │
             │Resume    │Revalidate
             ▼          ▼
         ┌────────┐ ┌──────────┐
         │PRODUCTION│BACKTESTED│
         └────────┘ └──────────┘
```

### State Descriptions

| State | Description | Allowed Actions | Exit Criteria |
|-------|-------------|----------------|---------------|
| **Draft** | Strategy idea being coded and iterated upon | Edit, test, delete | Code complete + peer reviewed |
| **Backtested** | Strategy has passed backtesting validation | View, edit parameters, governance submit | Approval decision |
| **Paper Trade** | Strategy running on live data with simulated capital | Monitor, analyze, adjust | Sufficient live data period |
| **Approved** | Strategy cleared for production deployment | Deploy, view | Deployment complete |
| **Production** | Strategy trading with real capital | Monitor, pause, optimize, retire | Performance or compliance trigger |
| **Paused** | Temporarily suspended (market/technical/client) | Resume, retire | Resume or retire decision |
| **Optimize** | Under active improvement, not trading live | Edit, backtest, validate | New backtest version ready |
| **Retired** | Permanently decommissioned | View, export, archive | N/A (terminal state) |

### Lifecycle Transitions

| From | To | Trigger | Required Approvals |
|------|-----|---------|-------------------|
| Draft | Backtested | Code complete, peer reviewed | Quant Lead |
| Backtested | Paper Trade | Validation passed | Quant Lead |
| Paper Trade | Backtested | Issues found during paper trading | Auto (with notes) |
| Backtested | Approved | Governance approval complete | Strategy Head, Risk, Compliance |
| Approved | Production | Deployment completed | Operations |
| Production | Paused | Manual pause or risk trigger | Risk Manager |
| Production | Optimize | Performance below baseline | Strategy Head |
| Production | Retired | Decision to retire | Strategy Head |
| Paused | Production | Resume conditions met | Risk Manager |
| Optimize | Backtested | New version ready for validation | Quant Lead |
| Any | Retired | Strategic decision | Strategy Head |

---

## Strategy Governance Workflow {#strategy-governance}

### Governance Roles

| Role | Responsibilities | Authority |
|------|-----------------|-----------|
| Strategy Developer | Create, test, modify strategies | Submit for approval |
| Quant Lead | Technical review and sign-off | Approve backtesting, reject strategies |
| Independent Reviewer | Independent validation of results | Required sign-off for P0 strategies |
| Risk Manager | Risk assessment and limits | Veto power, kill-switch authority |
| Compliance Officer | Regulatory compliance review | Veto power on regulatory grounds |
| Strategy Head | Final approval authority | Approve / Reject / Return for modification |
| Strategy Committee | Quarterly review of all strategies | Retire, reallocate, strategic decisions |

### Governance Checklist

```
STRATEGY GOVERNANCE CHECKLIST
──────────────────────────────

STRATEGY DETAILS
  Strategy ID: STR-____-____
  Strategy Name: ____________________________
  Version: ________
  Developer: ____________________________
  Date Submitted: ______________

TECHNICAL REVIEW (Quant Lead)
  [ ] Code reviewed and approved
  [ ] Logic matches specification
  [ ] Edge cases handled
  [ ] Unit tests passing
  [ ] Integration tests passing
  Reviewer: ____________ Date: ________

VALIDATION REVIEW (Independent — for P0 only)
  [ ] Backtest methodology validated
  [ ] Data quality verified
  [ ] Results independently reproduced
  [ ] Stress tests adequate
  [ ] Walk-forward analysis acceptable
  Reviewer: ____________ Date: ________

RISK REVIEW (Risk Manager)
  [ ] Risk assessment completed
  [ ] Risk limits defined and approved
  [ ] Kill-switch parameters configured
  [ ] Correlation with existing strategies acceptable
  [ ] Liquidity analysis completed
  [ ] Worst-case scenario assessed
  Reviewer: ____________ Date: ________

COMPLIANCE REVIEW (Compliance Officer)
  [ ] SEBI algo trading compliance verified
  [ ] Exchange regulations met
  [ ] Client communication compliant
  [ ] No insider trading concerns
  [ ] Data usage compliant
  Reviewer: ____________ Date: ________

FINAL APPROVAL (Strategy Head)
  [ ] All above reviews completed and signed
  [ ] Strategy aligns with business objectives
  [ ] Resource allocation confirmed
  [ ] Client suitability assessed

  Decision: [ ] APPROVED  [ ] APPROVED WITH CONDITIONS  [ ] REJECTED
  Conditions (if any): ________________________________
  Strategy Head: ____________ Date: ________
```

---

## Performance Metrics Template {#performance-metrics}

### Standard Monthly Performance Report

```yaml
report:
  strategy_id: "STR-YYYY-NNN"
  strategy_name: "Strategy Name"
  reporting_period: "YYYY-MM"
  report_date: "YYYY-MM-DD"
  as_of: "YYYY-MM-DD"

returns:
  month_return: 0.00
  ytd_return: 0.00
  since_inception_return: 0.00
  annualized_return: 0.00
  best_month: 0.00
  worst_month: 0.00
  positive_months_pct: 0.00
  average_monthly_return: 0.00
  
risk_metrics:
  volatility_annual: 0.00
  downside_deviation: 0.00
  max_drawdown: 0.00
  max_drawdown_duration_days: 0
  var_95_daily: 0.00
  var_99_daily: 0.00
  expected_shortfall_95: 0.00
  beta_to_nifty: 0.00
  correlation_to_nifty: 0.00
  
risk_adjusted_returns:
  sharpe_ratio: 0.00
  sortino_ratio: 0.00
  calmar_ratio: 0.00
  information_ratio: 0.00
  treynor_ratio: 0.00
  omega_ratio: 0.00
  
trading_statistics:
  total_trades: 0
  winning_trades: 0
  losing_trades: 0
  win_rate: 0.00
  average_win: 0.00
  average_loss: 0.00
  avg_win_avg_loss_ratio: 0.00
  profit_factor: 0.00
  expectancy: 0.00
  average_holding_period_hours: 0
  max_consecutive_wins: 0
  max_consecutive_losses: 0
  
exposure:
  average_exposure_pct: 0.00
  max_exposure_pct: 0.00
  min_exposure_pct: 0.00
  average_leverage: 0.00
  
turnover:
  monthly_turnover: 0.00
  annualized_turnover: 0.00
  average_daily_trades: 0.00
  
costs:
  total_brokerage: 0.00
  total_exchange_fees: 0.00
  total_taxes: 0.00
  estimated_slippage: 0.00
  cost_as_pct_of_pnl: 0.00
  net_of_costs_return: 0.00
  
attribution:
  alpha: 0.00
  beta_contribution: 0.00
  sector_contribution: 0.00
  style_factor_contribution: 0.00
  
benchmark_comparison:
  benchmark: "NIFTY 50 TRI"
  benchmark_return: 0.00
  excess_return: 0.00
  tracking_error: 0.00
  up_capture: 0.00
  down_capture: 0.00
```

---

## Strategy Documentation Requirements {#documentation-requirements}

### Mandatory Documents by Lifecycle Stage

| Document | Draft | Backtested | Approved | Production | Retired |
|----------|-------|------------|----------|------------|---------|
| Strategy Specification | Required | Required | Required | Required | Archived |
| Backtest Report | — | Required | Required | Required | Archived |
| Risk Assessment | — | Required | Required | Required | Archived |
| Compliance Checklist | — | — | Required | Required | Archived |
| Governance Approval | — | — | Required | Required | Archived |
| Deployment Runbook | — | — | Required | Required | Archived |
| Monitoring Configuration | — | — | Required | Required | Archived |
| Monthly Performance Report | — | — | — | Required | Archived |
| Client Communication | — | — | If applicable | If applicable | Required |
| Retirement Notice | — | — | — | — | Required |

### Documentation Storage

| Location | Content | Access |
|----------|---------|--------|
| Strategy Factory | Strategy code, backtest configs | Quant team |
| Lakshmi | Performance data, metrics | All (RBAC) |
| Knowledge Base (Narad) | Design docs, reports | All (RBAC) |
| Chitragupta | Audit trail, approval records | Compliance, Audit |
| S3 (Archive) | All historical versions | Retention policy |

---

## Strategy Naming Convention {#naming-convention}

### Strategy ID Format

```
{STR}-{YYYY}-{NNN}

Where:
  STR  = Fixed prefix
  YYYY = Year of creation
  NNN  = Sequential number (zero-padded, 3 digits)
  
Example: STR-2026-001
```

### Strategy Name Format

```
{CATEGORY_ABBR}—{UNDERLYING}—{LOGIC_BRIEF}—{TIMEFRAME}

Where:
  CATEGORY_ABBR = 3-letter category abbreviation
  UNDERLYING    = Primary instrument/index (e.g., NIFTY, BANKNIFTY)
  LOGIC_BRIEF   = Brief logic description (max 30 chars)
  TIMEFRAME     = INTRA / SWING / POSITIONAL

Example: DIR—NIFTY—EMA_CROSSOVER_ADX—INTRA
```

### Version Format

```
MAJOR.MINOR.PATCH

MAJOR: Logic change that fundamentally alters the strategy
MINOR: Parameter optimization or new filter addition
PATCH: Bug fix or minor adjustment

Examples:
  v1.0.0 — Initial approved version
  v1.1.0 — Added volume filter
  v1.1.1 — Fixed stop-loss calculation bug
  v2.0.0 — Changed entry logic from EMA cross to breakout
```

---

## Strategy Parameter Schema {#parameter-schema}

### Common Parameters

| Parameter | Type | Description | Typical Range |
|-----------|------|-------------|---------------|
| `max_position_value` | float | Maximum notional position value | 1L — 50Cr |
| `risk_per_trade_pct` | float | Capital at risk per trade | 0.005 — 0.05 |
| `max_daily_turnover` | float | Maximum daily traded value | 1Cr — 500Cr |
| `stop_loss_pct` | float | Hard stop-loss percentage | 0.01 — 0.05 |
| `target_pct` | float | Target profit percentage | 0.01 — 0.10 |
| `trailing_stop_pct` | float | Trailing stop from peak | 0.01 — 0.10 |
| `time_stop_bars` | int | Max bars before forced exit | 5 — 100 |
| `max_leverage` | float | Maximum leverage multiplier | 1.0 — 5.0 |
| `position_sizing_method` | enum | Position sizing algorithm | FIXED, KELLY, VOL_ADJ, EQUAL |

### Parameter Constraints

| Constraint Type | Description | Example |
|----------------|-------------|---------|
| Range | Min/Max allowed values | `stop_loss_pct` between 0.005 and 0.10 |
| Dependency | Must satisfy condition relative to other param | `target_pct > stop_loss_pct` |
| Integer Only | Must be whole number | `time_stop_bars` must be integer |
| Enum | Must be from predefined list | `position_sizing_method` in [FIXED, KELLY, VOL_ADJ] |

---

## Strategy Risk Classification {#risk-classification}

| Risk Class | Description | Max DD Limit | Leverage Limit | Required Approvals |
|-----------|-------------|-------------|---------------|-------------------|
| Class A — Very Low | Arbitrage, risk-free strategies | 5% | 5x | Quant Lead + Risk |
| Class B — Low | Delta neutral, hedging | 10% | 3x | Quant Lead + Risk |
| Class C — Medium | Directional swing, theta | 20% | 3x | Quant Lead + Risk + Compliance |
| Class D — High | Intraday directional, event | 25% | 5x | Quant Lead + Risk + Compliance + Strat Head |
| Class E — Very High | Leveraged, AI, experimental | 30% | 10x | All approvals + Committee |

---

> **Next:** See [../README.md](../README.md) for knowledge base navigation.
