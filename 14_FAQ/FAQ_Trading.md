# Narad FAQ — Trading

> **Status:** Approved | **Version:** 1.0 | **Audience:** Traders / Operations / Support

## Order Types

### What order types does AlgoIQ support?
AlgoIQ supports all standard Indian market order types:

| Order Type | Description | NSE | BSE | MCX |
|-----------|-------------|-----|-----|-----|
| Market (MKT) | Execute immediately at best available price | Yes | Yes | Yes |
| Limit (LMT) | Execute at specified price or better | Yes | Yes | Yes |
| Stop-Loss (SL) | Trigger when price reaches stop level, then market | Yes | Yes | Yes |
| Stop-Loss Limit (SL-L) | Trigger at stop, then place limit order | Yes | Yes | Yes |
| Immediate-or-Cancel (IOC) | Execute immediately, cancel unfilled | Yes | Yes | Yes |
| All-or-None (AON) | Execute full quantity or nothing | No | No | No |
| Cover Order (CO) | Market order with compulsory stop-loss | Yes | Yes | No |
| Bracket Order (BO) | Entry + target + stop-loss as a group | Yes | Yes | No |
| After Market Order (AMO) | Pre-placed for next trading session | Yes | Yes | No |
| Iceberg/Disclosed Qty | Show only part of total quantity | Yes | Yes | No |

### How do I place a bracket order?
Bracket orders require three legs: entry, profit target, and stop-loss. AlgoIQ automatically manages all three legs once the entry is filled. Use the `OrderType: BRACKET` field along with `TargetPrice` and `StopLossPrice` parameters. All three legs share the same order ID.

### Can I modify an order after placement?
Yes. You can modify price, quantity, and trigger price of unfilled orders. Filled or partially-filled orders cannot be modified; cancel and place a new order instead.

## Margin & Risk

### How is margin calculated?
AlgoIQ calculates margin based on exchange-defined methodology:
- **Cash (CNC):** VAR + ELM (delivery margin)
- **Futures:** Initial Margin (SPAN + Exposure)
- **Options (Buy):** Premium only
- **Options (Sell):** Initial Margin + Premium (marked-to-market)
- **Intraday (MIS):** VAR + ELM (varies by broker)

Vega Risk Engine pulls SPAN files daily from the exchange and calculates real-time margin requirements.

### What is VAR and ELM?
- **VAR (Value at Risk):** Statistical measure of potential loss. NSE calculates using SPAN methodology.
- **ELM (Extreme Loss Margin):** Additional margin to cover extreme market movements (typically 2-5% for equities).

### What are position limits?
Position limits restrict the maximum quantity of contracts/ shares an entity can hold. These are set by:
- **Exchange-defined:** SEBI-mandated market-wide position limits
- **Client-level:** Broker-defined limits per trading account
- **AlgoIQ-defined:** Additional internal risk limits per strategy

Vega enforces all three levels before any order reaches the exchange.

### What happens when I exceed my margin?
1. Vega Risk Engine blocks new orders for the account
2. Existing positions remain, but cannot be increased
3. If margin shortfall exceeds 50%, automatic square-off may be triggered
4. An alert is sent to the trading desk and risk management

### What is the kill-switch and when is it used?
The kill-switch immediately halts all trading for an account or the entire platform. It is activated when:
- Hard stop loss limit breached
- Erroneous orders detected (e.g., fat-finger errors)
- Market-wide circuit breaker triggered by exchange
- Security incident detected
- Manual directive from Risk Head or CTO

## Market Timings

### What are Indian market trading hours?

| Market | Segment | Pre-Open | Normal Trading | Post-Close |
|--------|---------|----------|---------------|------------|
| NSE | Equity Cash | 9:00-9:15 AM | 9:15 AM-3:30 PM | 3:30-3:40 PM |
| NSE | F&O | - | 9:15 AM-3:30 PM | - |
| BSE | Equity Cash | 9:00-9:15 AM | 9:15 AM-3:30 PM | 3:30-3:40 PM |
| BSE | F&O | - | 9:15 AM-3:30 PM | - |
| MCX | Commodities | - | 9:00 AM-11:30 PM | - |
| NCDEX | Agri Commodities | - | 9:00 AM-5:00 PM | - |

### What is the pre-open session?
NSE/BSE pre-open (9:00-9:15 AM):
- 9:00-9:08: Order collection period
- 9:08-9:12: Order matching (no new orders)
- 9:12-9:15: Buffer period (transition to continuous trading)

During pre-open, only limit orders are accepted. The opening price is discovered through a call auction.

### When is the Muhurat trading session?
Muhurat trading is a special symbolic session held on Diwali day (usually October/November). The session typically runs for 60-90 minutes in the evening. Exact timings are announced by exchanges closer to the date.

### Is trading available on weekends?
No. Indian stock exchanges operate Monday to Friday. Saturday and Sunday are closed. Exchanges are also closed on scheduled trading holidays published in advance.

## FIX Protocol

### What version of FIX does AlgoIQ support?
FIX Protocol version 4.4 with Indian market customizations. We support FIX sessions for NSE, BSE, and MCX.

### What FIX message types are supported?

| MsgType | Name | Direction |
|---------|------|-----------|
| D | New Order Single | AlgoIQ → Exchange |
| F | Order Cancel Request | AlgoIQ → Exchange |
| G | Order Cancel/Replace Request | AlgoIQ → Exchange |
| 8 | Execution Report | Exchange → AlgoIQ |
| 0 | Heartbeat | Bidirectional |
| 1 | Test Request | Bidirectional |
| 2 | Resend Request | Bidirectional |
| 3 | Reject | Bidirectional |
| 4 | Sequence Reset | Bidirectional |
| 5 | Logout | Bidirectional |
| A | Logon | Bidirectional |

### What is the FIX heartbeat interval?
Default heartbeat interval is 30 seconds. If no messages are exchanged within this interval, a heartbeat is sent. If three consecutive heartbeats miss (90 seconds), the session is considered disconnected.

### How does FIX sequence number recovery work?
Sequence numbers track every message exchanged between AlgoIQ and the exchange. If a gap is detected:
1. The receiving side sends a Resend Request (MsgType 2) for missing sequence numbers
2. The sending side retransmits the missing messages
3. If messages are no longer available, a Sequence Reset (MsgType 4) is performed
4. Sequence reset requires exchange approval and sets sequence numbers to a new agreed-upon base

## Exchange Connectivity

### What exchanges does AlgoIQ connect to?
- **NSE (National Stock Exchange):** Cash, F&O, Currency Derivatives
- **BSE (Bombay Stock Exchange):** Cash, F&O, Currency Derivatives
- **MCX (Multi Commodity Exchange):** Commodity Futures & Options
- **NCDEX:** Agricultural Commodities (via ODIN bridge)

### How many FIX sessions are maintained?
Minimum 2 sessions per exchange segment (primary + backup). For high-volume segments, 4+ sessions with load balancing:
- NSE Cash: 2 sessions
- NSE F&O: 4 sessions (high volume)
- BSE Cash: 2 sessions
- MCX: 2 sessions

### What happens when an exchange session fails?
1. Garuda Gateway detects session failure and routes to backup session
2. If all sessions to an exchange are down, orders are queued
3. If exchange itself is down (circuit breaker), trading is halted at Rakshak level
4. Alerts are triggered at Sev 1 (exchange-level) or Sev 2 (session-level)

### How is exchange latency measured?
AlgoIQ measures round-trip latency from order send to acknowledgment receipt:
- Internal: Surya → Garuda → FIX Engine (< 100 microseconds)
- Exchange link: FIX Engine → Exchange → FIX Engine (< 2 ms typical, varies by colocation)
- End-to-end p99: < 5 ms target

## Settlement

### What are the settlement cycles in India?

| Segment | Settlement Cycle | Effective Date |
|---------|-----------------|----------------|
| Equity Cash | T+1 | From February 2023 |
| F&O | Daily MTM + Final Settlement | Expiry day |
| Currency Derivatives | T+2 | - |
| Commodities | T+1 or T+2 | By commodity |

### What is MTM (Mark-to-Market)?
MTM is the daily settlement of profit/loss on open positions. At the end of each trading day:
1. Open positions are valued at the closing price
2. Profit/loss is calculated against the previous day's closing or entry price
3. The difference is credited/debited from the trading account
4. Positions are then carried forward at the new closing price

### What happens on expiry day?
- All open F&O positions must be settled by expiry day end
- Physical settlement: Resulting stock delivery/ receipt
- Cash settlement: Profit/loss credited/debited
- Options: ITM options are exercised; OTM options expire worthless
- AlgoIQ sends alerts 2 days before expiry for position management

## Corporate Actions

### How does AlgoIQ handle corporate actions?
AlgoIQ automatically adjusts for:
- **Dividends:** Adjusts option strike prices; no action for equity holders
- **Stock Splits:** Adjusts quantity and price proportionally
- **Bonus Issues:** Adjusts position quantities
- **Rights Issues:** Alerts generated; manual action required
- **Mergers/Demergers:** Symbol mapping updated; alerts generated
- **Delisting:** Trading blocked; position alerts generated

The Lakshmi Data Engine pulls corporate action data daily and updates the symbol master.

### What happens to my positions during a stock split?
Positions are automatically adjusted. For a 2:1 split:
- Quantity: Doubled
- Average Price: Halved
- P&L: Unchanged

All adjustments are logged in the audit trail.

### How do I know about upcoming corporate actions?
AlgoIQ sends alerts for:
- Upcoming dividends (1 week before ex-date)
- Stock splits (1 week before record date)
- F&O contract expiry (2 days before)
- Symbol changes/delisting (immediate)

## Algo-Specific FAQs

### Can multiple strategies trade the same account?
Yes, with proper configuration. Vega tracks positions per strategy within an account. Risk limits are enforced at both account level (aggregate) and strategy level (individual).

### What happens if my strategy generates too many orders?
Rakshak Guard enforces:
- Order rate limiting: Max 500 orders/sec (configurable)
- Cancel rate monitoring: Alert if cancel-to-fill ratio > 90%
- Repeated API errors trigger temporary strategy suspension

### How do I backtest my strategy?
Use the Ganesh Analytics engine:
1. Upload historical data via the Data Import API
2. Configure strategy parameters in the Strategy Editor
3. Run backtest with date range and initial capital
4. Review results: P&L, Sharpe ratio, drawdown, win rate
5. Optimize parameters and re-run

### Can I co-locate my AlgoIQ servers at the exchange?
Yes. AlgoIQ supports NSE colocation. The agent runs on colocated servers with direct exchange connectivity for ultra-low latency. Contact your account manager for colocation setup.

## Related Documentation

- [FAQ_Technical.md](FAQ_Technical.md) — Technical FAQ
- [FAQ_Strategy.md](FAQ_Strategy.md) — Strategy FAQ
- [FAQ_Security.md](FAQ_Security.md) — Security FAQ
- [FAQ_General.md](FAQ_General.md) — General FAQ
