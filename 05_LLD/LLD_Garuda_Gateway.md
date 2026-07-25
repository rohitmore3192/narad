# Garuda Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Garuda is the API Gateway — the single entry point for all external API requests with rate limiting, protocol translation, and request routing.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9096), REST proxy
- **Features:** Rate limiting, authentication, protocol translation (REST↔gRPC), request validation, circuit breaking

## Gateway Flow
```
Client → Garuda (REST) → Auth Check (Kavach) → Rate Limit → Route → Engine (gRPC) → Response
```

## API Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| `ProxyRequest` | gRPC unary | Forward request to target engine |
| `GetStatus` | gRPC unary | Gateway health + routing table |
| `UpdateRoute` | gRPC unary | Modify routing configuration |
| `Health` | gRPC unary | Engine health |

## Rate Limiting Tiers
| Tier | Requests/sec | Burst |
|------|-------------|-------|
| External | 100 | 200 |
| Partner | 500 | 1000 |
| Internal | 5000 | 10000 |

## Circuit Breaker
- Failure threshold: 5 errors in 60s
- Open duration: 30s
- Half-open: Allow 1 probe request
