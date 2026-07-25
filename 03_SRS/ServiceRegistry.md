# Service Registry — Design Specification

## Document Information

| Field | Value |
|---|---|
| Document Type | Module Design |
| Version | v1.0.0 |
| Status | Review |
| Sprint | 12 |
| Owner | Backend Engineer |

---

## 1. Overview

The Service Registry catalogs logical services within the ecosystem — internal engines (Ganesh, Lakshmi, Surya), APIs, databases, AI services, and third-party systems. It tracks service instances, capabilities, and health.

## 2. Data Model

```sql
CREATE TABLE services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) CHECK (type IN ('engine','api','database','ai_service','third_party','custom')),
    description TEXT,
    owner_team VARCHAR(255),
    criticality VARCHAR(20) CHECK (criticality IN ('critical','high','medium','low')),
    sla_target DECIMAL(5,4),      -- e.g., 0.9999 for 99.99%
    documentation_url TEXT,
    runbook_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE service_instances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID REFERENCES services(id),
    server_id UUID REFERENCES servers(id),
    software_id UUID REFERENCES software_entries(id),
    host VARCHAR(255),
    port INT,
    status VARCHAR(20) CHECK (status IN ('starting','healthy','degraded','unhealthy','draining','stopped')),
    is_ready BOOLEAN DEFAULT false,
    last_heartbeat TIMESTAMPTZ,
    metadata JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE service_capabilities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID REFERENCES services(id),
    capability VARCHAR(255) NOT NULL,  -- e.g., "order_execution", "market_data"
    version VARCHAR(50),
    protocol VARCHAR(50),              -- rest, grpc, tcp
    endpoint VARCHAR(500),
    metadata JSONB
);

CREATE TABLE service_dependencies (
    service_id UUID REFERENCES services(id),
    depends_on_service_id UUID REFERENCES services(id),
    dependency_type VARCHAR(50),       -- required, optional, conditional
    PRIMARY KEY (service_id, depends_on_service_id)
);
```

## 3. Service Types & Registration

| Type | Examples | Registration Method |
|---|---|---|
| **Internal Engine** | Ganesh (analytics), Lakshmi (data), Surya (execution), Chitragupta (audit) | Engine connector framework |
| **API** | REST/gRPC endpoints exposed by services | API Registry auto-linking |
| **Database** | PostgreSQL, Redis, SQL Server, MySQL, SQLite | Database connector framework |
| **AI Service** | ML model serving, LLM endpoints | Manual + auto-discovery |
| **Third-Party** | Kafka, NATS, RabbitMQ, FIX, XTS, Zerodha, TradingView | External connector marketplace |

## 4. Instance Lifecycle

```
[Starting] → [Healthy] ⇄ [Degraded] → [Unhealthy] → [Stopped]
                 ↓                        ↓
            [Draining]              [Restarting]
```

| State | Description | Routing Behavior |
|---|---|---|
| `starting` | Instance booting up | No traffic |
| `healthy` | Liveness + readiness OK | Receives traffic |
| `degraded` | High latency or partial failures | Reduced traffic weight |
| `unhealthy` | Health check failed | No traffic |
| `draining` | Graceful shutdown in progress | No new requests; existing complete |
| `stopped` | Instance terminated | Removed from registry |

## 5. Capability Exchange

Services advertise their capabilities. Other services query capabilities to discover available functionality:

```
Service "ganesh-engine" advertises:
  - capability: "market_data_analysis"
  - capability: "indicator_computation"
  - capability: "signal_generation"

Service "surya-engine" queries:
  GET /api/v1/services/capabilities?q=order_execution
  → Returns: suya-engine, odin-platform
```

## 6. API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/services` | List services |
| `POST` | `/api/v1/services` | Register service |
| `GET` | `/api/v1/services/{id}` | Service details |
| `GET` | `/api/v1/services/{id}/instances` | List instances |
| `POST` | `/api/v1/services/{id}/instances` | Register instance |
| `PATCH` | `/api/v1/services/{id}/instances/{instanceId}` | Update instance health |
| `GET` | `/api/v1/services/capabilities` | Search capabilities |

---

*Document Status: Review*
