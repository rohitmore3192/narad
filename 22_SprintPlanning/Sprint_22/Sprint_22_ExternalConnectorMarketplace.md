# Sprint 22 - External Connector Marketplace

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 22 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | External Connector Marketplace |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 178 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 22 delivers the Narad External Connector Marketplace — a plugin-based ecosystem that enables Narad to integrate with external trading platforms, message brokers, and market data providers. This sprint implements native connectors for FIX Protocol (Financial Information eXchange), XTS Trading API, Zerodha Kite Connect, Angel One SmartAPI, and TradingView webhook integration, plus high-performance message broker connectors for Apache Kafka, NATS, and RabbitMQ.

The marketplace architecture follows a plugin model where each connector is a self-contained Go module implementing the `IConnectorPlugin` interface. Third-party developers can build and publish connectors using the Connector SDK. A marketplace UI within the Narad Web Console allows users to browse, install, configure, and monitor connectors. Each connector runs in a sandboxed environment with resource limits and crash isolation.

---

## 2. Objectives

- Design and implement the **`IConnectorPlugin` interface** and **Connector SDK** with lifecycle management, configuration schema, health checks, and event streaming.
- Implement **FIX Protocol Connector** (v4.4, 5.0, 5.0 SP2) supporting session management, message routing, and sequence number tracking.
- Implement **XTS Trading API Connector** for algorithmic trading with order placement, position management, and market data streaming.
- Implement **Zerodha Kite Connect Connector** with Websocket tick streaming, historical data, order management, and position/portfolio access.
- Implement **Angel One SmartAPI Connector** with SmartWebSocket v2, order placement, and market data.
- Implement **TradingView Webhook Connector** for receiving trading alerts as HTTP webhooks and translating them to Narad signals.
- Implement **Apache Kafka Connector** with producer/consumer groups, schema registry integration, and exactly-once semantics.
- Implement **NATS Connector** with JetStream, request-reply, and pub-sub patterns.
- Implement **RabbitMQ Connector** with exchanges, queues, bindings, and dead-letter handling.
- Build the **Connector Marketplace UI** — browse, search, install, configure, start/stop/restart connectors.
- Author the **Connector Development Guide** for third-party developers.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 13** | Agent Orchestration Engine | Connectors run as managed plugins under agent orchestration |
| **Sprint 18** | WebSocket & Streaming Framework | WebSocket infrastructure shared by Zerodha, Angel One connectors |
| **Sprint 7/8** | Vault / Security | Connector secrets (API keys, passwords) stored in Vault |
| **Sprint 14** | Narad Web Console | Marketplace UI rendered within the console |
| **Sprint 21** | Database Connector Framework | Connector metadata stored in PostgreSQL |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Connector SDK** (`connectorsdk` Go module) with `IConnectorPlugin`, `IConnectorConfig`, `IConnectorMetrics`, and lifecycle hooks.
- **FIX Protocol Connector** — QuickFIX/Go based, session management, message store (file/SQL), sequence reset.
- **XTS Trading API Connector** — Full integration with XTS REST API and WebSocket streams.
- **Zerodha Kite Connect Connector** — Kite Ticker, Kite Connect API v3 integration.
- **Angel One SmartAPI Connector** — SmartAPI v2, SmartWebSocket v2 integration.
- **TradingView Webhook Connector** — HTTP server with webhook endpoint, JSON-to-signal translation.
- **Apache Kafka Connector** — Producer/consumer, Avro schema registry, consumer group rebalancing.
- **NATS Connector** — Core NATS and JetStream integration with durable consumers.
- **RabbitMQ Connector** — Exchange/queue topology management, consumer acknowledgments.
- **Connector Marketplace UI** — React-based marketplace with install, configure, monitor capabilities.
- **Connector Sandbox** — Resource limits (CPU, memory, network), crash isolation, graceful shutdown.
- **Integration Tests** — Docker-based integration tests for Kafka, NATS, RabbitMQ; mock server tests for broker APIs.

### 4.2 Documentation Deliverables
- Connector Development Guide (SDK usage, plugin packaging, publishing)
- FIX Protocol Connector Setup Guide
- Broker API Connector Setup Guides (XTS, Zerodha, Angel One, TradingView)
- Message Broker Connector Setup Guides (Kafka, NATS, RabbitMQ)
- Connector Marketplace Administration Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP22-01** | Design Connector SDK — `IConnectorPlugin` interface, lifecycle (Init → Start → Stop → Cleanup), metrics, config schema, event bus | Architecture | 10 | — |
| **SP22-02** | Implement Connector SDK core — plugin loader, manifest parser, sandbox runtime, health check framework | Development | 12 | SP22-01 |
| **SP22-03** | Implement FIX Protocol Connector — engine setup (QuickFIX/Go), session management, message store, routing table | Development | 18 | SP22-01 |
| **SP22-04** | Implement FIX Connector — admin messages (Logon/Logout/Heartbeat/ResendRequest/SequenceReset/Reject) | Development | 10 | SP22-03 |
| **SP22-05** | Implement FIX Connector — application messages (NewOrderSingle/Cancel/Replace/ExecutionReport), market data (MarketDataRequest/Snapshot) | Development | 12 | SP22-03 |
| **SP22-06** | Implement XTS Trading API Connector — REST client, auth token management, order placement/modification/cancellation | Development | 14 | SP22-01 |
| **SP22-07** | Implement XTS Trading API Connector — WebSocket market data stream, order update stream, position stream | Development | 10 | SP22-06 |
| **SP22-08** | Implement Zerodha Kite Connect Connector — Kite Ticker WebSocket, tick data processing, OHLC generation | Development | 14 | SP22-01 |
| **SP22-09** | Implement Zerodha Kite Connect Connector — REST API for orders, positions, holdings, historical data | Development | 10 | SP22-08 |
| **SP22-10** | Implement Angel One SmartAPI Connector — SmartWebSocket v2, authentication, token subscription, tick processing | Development | 12 | SP22-01 |
| **SP22-11** | Implement Angel One SmartAPI Connector — REST API for order placement, RMS limits, position book, holdings | Development | 8 | SP22-10 |
| **SP22-12** | Implement TradingView Webhook Connector — HTTP server, webhook endpoint, payload parsing, signal mapping engine | Development | 8 | SP22-01 |
| **SP22-13** | Implement TradingView Webhook Connector — alert JSON schema validation, rate limiting, IP whitelisting, security | Development | 6 | SP22-12 |
| **SP22-14** | Implement Apache Kafka Connector — producer with batching, compression, idempotency; consumer with group management | Development | 14 | SP22-01 |
| **SP22-15** | Implement Kafka Connector — Avro schema registry integration, exactly-once semantics, topic auto-creation | Development | 8 | SP22-14 |
| **SP22-16** | Implement NATS Connector — core NATS pub-sub, request-reply, queue groups | Development | 10 | SP22-01 |
| **SP22-17** | Implement NATS Connector — JetStream integration, durable consumers, stream management, KV store | Development | 8 | SP22-16 |
| **SP22-18** | Implement RabbitMQ Connector — connection/channel management, exchange/queue/topology declarations | Development | 10 | SP22-01 |
| **SP22-19** | Implement RabbitMQ Connector — consumer acknowledgments, dead-letter exchanges, retry with backoff, publisher confirms | Development | 8 | SP22-18 |
| **SP22-20** | Build Connector Marketplace UI — browse page with grid, search, filter by category (Trading/Messaging/Custom) | Development | 14 | SP22-02 |
| **SP22-21** | Build Connector Marketplace UI — detail page with description, version, author, install button, configuration form | Development | 10 | SP22-20 |
| **SP22-22** | Build Connector Marketplace UI — monitoring page with live metrics, logs, start/stop/restart controls, status | Development | 12 | SP22-20 |
| **SP22-23** | Implement connector sandbox — resource limits (cgroups v2), crash isolation, restart policy, stdout/stderr capture | Development | 10 | SP22-02 |
| **SP22-24** | Write integration tests — FIX connector against QuickFIX test acceptor | Testing | 8 | SP22-03, SP22-04, SP22-05 |
| **SP22-25** | Write integration tests — Kafka connector with Testcontainers, produce/consume, consumer group failover | Testing | 8 | SP22-14, SP22-15 |
| **SP22-26** | Write integration tests — NATS connector with nats-server test instance, JetStream stream/consumer tests | Testing | 6 | SP22-16, SP22-17 |
| **SP22-27** | Write integration tests — RabbitMQ connector with Testcontainers, topology validation, DLQ tests | Testing | 6 | SP22-18, SP22-19 |
| **SP22-28** | Write mock-based tests for XTS, Zerodha, Angel One, TradingView connectors | Testing | 10 | SP22-06 through SP22-13 |
| **SP22-29** | Write Connector Development Guide — SDK tutorial, plugin packaging, manifest format, publishing to marketplace | Documentation | 8 | SP22-01, SP22-02 |
| **SP22-30** | Write connector setup guides (FIX, XTS, Zerodha, Angel One, TradingView, Kafka, NATS, RabbitMQ) | Documentation | 10 | All connector tasks |

---

## 6. Plugin Architecture

### 6.1 `IConnectorPlugin` Interface
```
IConnectorPlugin
├── GetManifest() → ConnectorManifest       // Metadata, version, schema
├── Init(ctx, config) → error               // One-time initialization
├── Start(ctx) → error                      // Begin operation
├── Stop(ctx) → error                       // Graceful shutdown
├── HealthCheck() → HealthStatus            // Liveness/readiness probe
├── GetMetrics() → ConnectorMetrics         // Runtime metrics
├── GetConfigurationSchema() → JSONSchema   // Config UI generation
├── ValidateConfiguration(config) → error   // Pre-flight config check
└── GetEventStream() → <-chan ConnectorEvent // Event stream for UI
```

### 6.2 Connector Sandbox Architecture
```
┌────────────────────────────────────────────────┐
│                 Narad Agent                     │
│  ┌──────────────────────────────────────────┐  │
│  │        Connector Host Process             │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐  │  │
│  │  │Connector │ │Connector │ │Connector │  │  │
│  │  │Process 1 │ │Process 2 │ │Process 3 │  │  │
│  │  │(sandbox) │ │(sandbox) │ │(sandbox) │  │  │
│  │  └──────────┘ └──────────┘ └──────────┘  │  │
│  │       │ gRPC       │ gRPC       │ gRPC     │  │
│  │  ┌─────────────────────────────────────┐  │  │
│  │  │      Connector Control Plane        │  │  │
│  │  │  (Lifecycle, Config, Health, Logs)  │  │  │
│  │  └─────────────────────────────────────┘  │  │
│  └──────────────────────────────────────────┘  │
└────────────────────────────────────────────────┘
```

### 6.3 Connector Manifest Format
```json
{
  "name": "zerodha-kite-connect",
  "version": "1.0.0",
  "category": "trading",
  "author": "Narad Labs",
  "description": "Connects Narad to Zerodha Kite trading platform",
  "minNaradVersion": "1.0.0",
  "configuration": { "$ref": "config-schema.json" },
  "permissions": ["network.outbound", "file.read", "vault.read"],
  "resourceLimits": {
    "maxMemoryMB": 256,
    "maxCPUPercent": 50
  }
}
```

---

## 7. Connector Implementation Details

### 7.1 FIX Protocol Connector
| Aspect | Implementation Detail |
|---|---|
| **Engine** | QuickFIX/Go library |
| **Versions** | FIX.4.4, FIX.5.0, FIX.5.0 SP2 |
| **Session Management** | Initiator and acceptor modes, daily sequence reset |
| **Message Store** | File-based (default) or PostgreSQL-backed |
| **Transport** | TCP with SSL/TLS encryption |
| **Heartbeat** | Configurable interval (default 30 seconds) |
| **Logon** | Username/password or SSL certificate-based |
| **Supported Messages** | Logon, Logout, Heartbeat, TestRequest, ResendRequest, Reject, SequenceReset, NewOrderSingle, OrderCancelRequest, OrderCancelReplaceRequest, ExecutionReport, MarketDataRequest, MarketDataSnapshotFullRefresh, SecurityList, SecurityDefinition |

### 7.2 XTS Trading API Connector
| Aspect | Implementation Detail |
|---|---|
| **Auth** | OAuth 2.0 Bearer token with auto-refresh |
| **REST Endpoints** | Order placement, modification, cancellation, order book, trade book, position book, holding book |
| **WebSocket Streams** | Market depth (level 1/2), order updates, position updates, trade confirmation |
| **Rate Limiting** | Respect XTS rate limits with token bucket algorithm |
| **Reconnect** | Exponential backoff: 1s, 2s, 4s, 8s, 16s, 30s max |

### 7.3 Zerodha Kite Connect Connector
| Aspect | Implementation Detail |
|---|---|
| **Auth** | Kite Connect API key + access token; automatic token refresh |
| **Kite Ticker** | WebSocket connection to Kite Ticker for real-time ticks |
| **Tick Modes** | LTP, Quote, Full |
| **Subscription Limit** | 200 instruments per WebSocket connection; automatically manage multiple connections |
| **REST API** | Orders, positions, holdings, historical data (minute/day), margins, instruments master |
| **OHLC Generation** | Server-side OHLC aggregation from tick data at configurable intervals |

### 7.4 Angel One SmartAPI Connector
| Aspect | Implementation Detail |
|---|---|
| **Auth** | Angel One Client ID + Password + TOTP for 2FA; JWT token management |
| **SmartWebSocket v2** | Token-based authentication, subscription management |
| **Feed Types** | Order feed, position feed, trade feed |
| **REST API** | Order placement (regular, bracket, cover), RMS limits, position conversion, holding details |
| **Heartbeat** | 30-second heartbeat, auto-reconnect on disconnect |

### 7.5 TradingView Webhook Connector
| Aspect | Implementation Detail |
|---|---|
| **Protocol** | HTTP POST with JSON payload |
| **Endpoint** | `/api/v1/connectors/tradingview/webhook` |
| **Authentication** | HMAC-SHA256 signature verification on webhook payload |
| **Payload Format** | TradingView alert JSON with configurable field mapping |
| **Signal Translation** | Map TradingView alert fields to Narad signal format (symbol, action, quantity, price, stop-loss, take-profit) |
| **Rate Limiting** | Per-source IP rate limiting (default 10 req/sec) |
| **IP Whitelisting** | Restrict webhook acceptance to known TradingView IP ranges |

### 7.6 Apache Kafka Connector
| Aspect | Implementation Detail |
|---|---|
| **Library** | `confluent-kafka-go` |
| **Producer** | Idempotent, transactional, compression (snappy/lz4/zstd) |
| **Consumer** | Consumer groups, manual offset commit, rebalance listeners |
| **Schema Registry** | Confluent Schema Registry with Avro/Protobuf/JSON-Schema support |
| **Exactly-Once** | Kafka transactions for atomic produce-consume |
| **Topic Management** | Auto-create topics with configurable partitions and replication factor |

### 7.7 NATS Connector
| Aspect | Implementation Detail |
|---|---|
| **Library** | `nats.go` |
| **Core NATS** | Pub-sub, request-reply, queue groups |
| **JetStream** | Durable consumers, stream management, pull/push consumers |
| **KV Store** | NATS Key-Value store for configuration sharing between agents |
| **Connection** | TLS, JWT/NKey authentication, auto-reconnect |

### 7.8 RabbitMQ Connector
| Aspect | Implementation Detail |
|---|---|
| **Library** | `amqp091-go` |
| **Exchanges** | Direct, Fanout, Topic, Headers |
| **Queues** | Durable, exclusive, auto-delete with TTL and max-length |
| **Consumers** | Manual acknowledgment, QoS prefetch, consumer cancel notification |
| **Dead Letter** | DLX routing for rejected/nacked messages, poison message handling |
| **Publisher Confirms** | Asynchronous publisher confirms for write guarantees |

---

## 8. Marketplace UI Design

### 8.1 Pages
| Page | Description |
|---|---|
| **Marketplace Home** | Featured connectors, categories (Trading, Messaging, Data Providers, Custom), search bar with autocomplete |
| **Connector Detail** | Full description, version history, author info, rating, install count, configuration preview, install/update button |
| **My Connectors** | List of installed connectors with status (running/stopped/error), quick actions (start/stop/restart/configure) |
| **Connector Monitor** | Per-connector metrics dashboard: message throughput, latency, error rate, connection status, resource usage |
| **Connector Logs** | Live log viewer with search, filter, and download capabilities |

### 8.2 Wireframe (Home Page)
```
┌──────────────────────────────────────────────────────────┐
│ [Narad Logo]   Connector Marketplace   [Search...]  [?]  │
├──────────────────────────────────────────────────────────┤
│ [All] [Trading] [Messaging] [Data] [Custom]              │
├──────────┬──────────┬──────────┬───────────┬────────────┤
│ Zerodha  │ Angel1   │ XTS      │ TradingVw │ FIX        │
│ Kite     │ SmartAPI │ Trading  │ Webhook   │ Protocol   │
│ ★★★★☆    │ ★★★★☆    │ ★★★☆☆    │ ★★★★★     │ ★★★★☆      │
│ 1.2K     │ 890      │ 450      │ 2.1K      │ 3.4K       │
│ installs │ installs │ installs │ installs  │ installs   │
│ [Install]│ [Install]│ [Install]│ [Install] │ [Install]  │
├──────────┼──────────┼──────────┼───────────┼────────────┤
│ Kafka    │ NATS     │ RabbitMQ │           │            │
│ ★★★★★    │ ★★★★☆    │ ★★★★☆    │           │            │
│ 5.1K     │ 2.3K     │ 3.8K     │           │            │
│ [Install]│ [Install]│ [Install]│           │            │
└──────────┴──────────┴──────────┴───────────┴────────────┘
```

---

## 9. Exit Criteria Checklist

- [x] Connector SDK published with complete Go module documentation
- [x] All 8 connectors fully implemented and passing unit tests
- [x] FIX connector passes integration tests with QuickFIX test acceptor
- [x] XTS, Zerodha, Angel One connectors pass mock-based integration tests
- [x] TradingView webhook endpoint accepts, validates, and translates alerts correctly
- [x] Kafka connector produces and consumes messages with exactly-once semantics
- [x] NATS connector handles JetStream streams and durable consumers correctly
- [x] RabbitMQ connector handles DLQ routing, publisher confirms, and consumer recovery
- [x] Connector Marketplace UI functional — browse, install, configure, monitor
- [x] Connector sandbox isolates crashes and enforces resource limits
- [x] Connector Development Guide published
- [x] All connector setup guides completed
- [x] Unit test coverage ≥ 80%
- [x] Integration tests pass in CI
- [x] No critical or high severity bugs
- [x] Code passes linting and security scanning

---

## 10. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Architect / Tech Lead** | 1 | Connector SDK design, plugin architecture, sandbox design |
| **Backend Developer (Trading)** | 2 | FIX, XTS, Zerodha, Angel One connectors |
| **Backend Developer (Messaging)** | 1 | Kafka, NATS, RabbitMQ connectors |
| **Backend Developer** | 1 | TradingView webhook connector, security, validation |
| **Frontend Developer** | 1 | Marketplace UI (browse, install, monitor) |
| **QA Engineer** | 1 | Integration tests, mock servers, regression |
| **Technical Writer** | 0.5 | Connector development guide, setup guides |

**Total Team Size:** 7.5 FTE

---

## 11. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R22-01** | Broker API rate limits blocking development/testing | High | Medium | Implement mock servers for all broker APIs early. Use recorded API responses for offline testing. Implement token bucket rate limiter on connector side. |
| **R22-02** | FIX protocol complexity and message sequencing errors | Medium | High | Use battle-tested QuickFIX/Go engine. Write exhaustive tests for all message types and edge cases (gap fills, sequence resets). |
| **R22-03** | WebSocket connection instability from trading brokers | High | Medium | Implement robust reconnection with exponential backoff. Buffer events during disconnection. Resume from last processed sequence number. |
| **R22-04** | Kafka consumer group rebalancing causing message duplication | Medium | High | Implement idempotent consumers. Use Kafka transactions for exactly-once. Document deduplication strategy. |
| **R22-05** | Connector sandbox isolation breaking on different OS environments | Medium | Medium | Test sandbox on Linux (cgroups v2), macOS, and Windows. Provide degraded sandbox (process isolation only) where cgroups unavailable. |
| **R22-06** | Broker API credentials leaked in connector logs | Low | Critical | Redact all credential fields in logs at the connector SDK level. Use secure string types. Integrate with Vault for all credential storage. |
| **R22-07** | Third-party connector security vulnerabilities | Medium | High | Implement mandatory code review for marketplace-published connectors. Static analysis scanning. Restricted permission model. |

---

## 12. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP22-01: SDK architecture, interface design, manifest format | Architecture |
| **Day 2** | SP22-02 (complete): SDK core implementation; SP22-03 (start): FIX engine setup | SDK, FIX |
| **Day 3** | SP22-03 (complete), SP22-04: FIX session mgmt + admin messages | FIX |
| **Day 4** | SP22-05: FIX application messages; SP22-06 (start): XTS REST client | FIX, XTS |
| **Day 5** | SP22-06 (complete), SP22-07: XTS REST + WebSocket; SP22-08 (start): Zerodha Kite Ticker | XTS, Zerodha |
| **Day 6** | SP22-08 (complete), SP22-09: Zerodha ticker + REST; SP22-10 (start): Angel One SmartWebSocket | Zerodha, Angel One |
| **Day 7** | SP22-10 (complete), SP22-11: Angel One WebSocket + REST; SP22-12 (start): TradingView webhook | Angel One, TradingView |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP22-12 (complete), SP22-13: TradingView webhook + security; SP22-14 (start): Kafka connector | TradingView, Kafka |
| **Day 9** | SP22-14 (complete), SP22-15: Kafka producer/consumer + schema registry | Kafka |
| **Day 10** | SP22-16, SP22-17: NATS core + JetStream | NATS |
| **Day 11** | SP22-18, SP22-19: RabbitMQ exchanges/queues + DLQ/recovery | RabbitMQ |
| **Day 12** | SP22-20, SP22-21: Marketplace UI — browse + detail pages | Frontend |
| **Day 13** | SP22-22, SP22-23: Marketplace UI — monitoring + sandbox | Frontend, Sandbox |
| **Day 14** | SP22-24 through SP22-28: All integration tests; SP22-29, SP22-30: Documentation; Bug fixes | Testing, Docs |

---

## 13. Notes

1. **Trading connectors require special security handling.** API keys and access tokens must be stored in Vault, never in configuration files. All trading API calls must go through a secure sidecar that logs access attempts.

2. **The FIX connector is the most complex** due to the protocol's session-level message sequencing. Sequence number gaps, resend requests, and logout conditions must be handled per the FIX specification.

3. **Broker WebSocket connections may be unstable** in real-world conditions. All trading connectors must buffer events during disconnection windows and replay them upon reconnection to avoid data loss.

4. **The Connector SDK must be stable before marketplace launch.** Third-party developers will build against this interface. Breaking changes to the SDK after v1.0 require a deprecation cycle.

5. **Message broker connectors must handle backpressure.** When consumers cannot keep up, the connector must apply backpressure to producers or implement buffering with configurable limits.

6. **Connector resource limits** default to 256MB RAM and 50% CPU per connector process, configurable per connector type. Trading connectors may need higher limits for tick processing.

7. **The marketplace should support connector versioning** — users should be able to install specific versions and see changelogs between versions.

8. **All connectors must emit structured logs** in JSON format, tagged with `connector_id`, `connector_type`, and `connector_version` for centralized logging.

9. **Connector health status** is reported as: `HEALTHY` (green), `DEGRADED` (yellow — e.g., high latency, reconnecting), `UNHEALTHY` (red — disconnected or error state).

10. **TradingView webhook endpoint must be publicly accessible** if Narad is self-hosted. Provide documentation on securing the endpoint with TLS, API keys, and IP whitelisting.
