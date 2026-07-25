# Lakshmi Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Lakshmi is the Data Engine — the single source of truth for all market, reference, position, and risk data.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9091) + Kafka consumer/producer
- **Storage:** PostgreSQL (primary), ClickHouse (analytics), Redis (cache)

## Data Domains
| Domain | Source | Update Frequency | Retention |
|--------|--------|-----------------|-----------|
| Market Data | Exchange feeds | Real-time | 30 days |
| Reference Data | Master files | Daily | Permanent |
| Position Data | Surya (execution) | Real-time | 7 years |
| Risk Data | Vega (risk) | Real-time | 7 years |
| Corporate Actions | External feeds | Daily | Permanent |

## API Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| `QueryMarketData` | gRPC streaming | Subscribe to market data stream |
| `GetReference` | gRPC unary | Fetch reference data by ISIN/symbol |
| `QueryPositions` | gRPC unary | Position query with filters |
| `IngestData` | gRPC unary | External data ingestion |
| `Health` | gRPC unary | Engine health |

## Kafka Topics
| Topic | Direction | Purpose |
|-------|-----------|---------|
| `market.ticks` | Consume | Real-time market data |
| `market.snapshots` | Produce | Aggregated snapshots |
| `reference.updates` | Consume | Reference data changes |
| `orders.events` | Consume | Order lifecycle events |

## Performance
- Write throughput: 100K msgs/sec
- Read latency: < 5ms p99 from cache
- Storage: 500 GB/day market data ingestion
