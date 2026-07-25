# Narad FAQ — Strategy & Trading

> **Status:** Approved | **Version:** 1.0

### Does Narad execute trades?
No. Narad is the connectivity and operations platform. Trading execution is handled by the AlgoIQ ecosystem engines (Surya for execution, ODIN for OMS).

### How does Narad integrate with trading systems?
Via the Connector Hub. Narad discovers trading engines, monitors their health, manages connections between them, and provides AI-driven operations support.

### What trading strategies are supported?
Narad's Knowledge Base documents 13 strategy categories (Arbitrage, Delta Neutral, Directional, Theta, Volatility, etc.) through the Strategy Library. Strategies themselves are developed in Strategy Factory and executed by Surya/Vega.

### Can AI generate trading strategies?
AI ALGO (a separate AlgoIQ product) uses genetic algorithms and ML for strategy generation. Narad's AI agents focus on infrastructure operations, not trading decisions.

### What exchanges are supported?
NSE, BSE, MCX, NCDEX via ODIN Trading Platform. FIX Protocol 4.4 for institutional connectivity.

### Where can I learn more about the AlgoIQ ecosystem?
See `21_AlgoIQ_Ecosystem/ProductCatalog.md` for all 23 products and `EngineCatalog.md` for all 10 engines.

### Is there a simulator for testing?
Yes — SimuTrade provides tick-by-tick market replay and Monte Carlo simulation. Trading Simulator is available for education with virtual money.
