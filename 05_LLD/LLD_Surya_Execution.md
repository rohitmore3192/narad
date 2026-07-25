# Surya Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Surya is the Execution Engine handling order lifecycle, FIX 4.4 communication, and exchange connectivity.

## Architecture
- **Language:** Go (orchestration) + C++ (hot path)
- **Communication:** gRPC (9092), FIX 4.4 (exchange)
- **State Machine:** Order → New → PartiallyFilled → Filled / Cancelled / Rejected

## Order State Machine
```
CREATED → PENDING → NEW → PARTIALLY_FILLED → FILLED
                   ↓        ↓
              REJECTED  CANCELLED
```

## API Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| `SubmitOrder` | gRPC unary | Submit new order |
| `CancelOrder` | gRPC unary | Cancel existing order |
| `ModifyOrder` | gRPC unary | Modify order parameters |
| `OrderStatus` | gRPC unary | Query order state |
| `Health` | gRPC unary | Engine health |

## FIX 4.4 Message Flow
```
Client → NewOrderSingle (35=D) → Surya → Exchange
Exchange → ExecutionReport (35=8) → Surya → Client
```

## Performance
- Order ack: < 1ms
- Throughput: 50K orders/sec
- Latency (wire-to-wire): < 100μs
- SLA: 99.99% uptime

## Risk Gates
All orders pass through Vega pre-trade checks before reaching exchange.
