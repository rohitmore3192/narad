# Architecture Decision Records — Narad

## Document Information

| Field | Value |
|---|---|
| Document Type | Architecture Decision Records (ADRs) |
| Version | v1.0.0 |
| Status | Review |
| Owner | Architect / Tech Lead |
| Last Updated | 2026-07-18 |

---

## ADR-001: Use Go for Narad Control Center

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Architect

### Context
The Narad Control Center (NCC) is the central hub of the platform. It needs high concurrency, low latency, efficient resource usage, and the ability to compile to a single static binary. AlgoIQ's engineering team has deep Go expertise.

### Decision
Build the NCC in **Go 1.22+** using the standard library + minimal dependencies (`chi` for routing, `sqlx` for database, `tonic` for gRPC client).

### Alternatives Considered
- **Java/Spring Boot:** Rejected — heavier resource footprint, slower startup, less team familiarity
- **Python/FastAPI:** Rejected — GIL limits concurrency, weaker type safety
- **Rust:** Rejected for NCC — steeper learning curve; Go is sufficient for control plane workloads

### Consequences
- Single binary deployment simplifies ops
- Excellent gRPC and concurrency support
- Team already proficient in Go
- May need to extract to microservices at scale (Go supports this well)

---

## ADR-002: Use Rust for Narad Agent

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Architect

### Context
The Narad Agent runs on every managed server. It must have minimal resource footprint (< 50 MB RAM, < 2% CPU idle), strong security guarantees, and reliable performance.

### Decision
Build the Narad Agent in **Rust** using `tokio` for async runtime, `tonic` for gRPC, and `rustls` for TLS.

### Alternatives Considered
- **Go:** Rejected — larger binary size, higher memory baseline, GC pauses
- **C++:** Rejected — memory safety concerns, build complexity, slower development

### Consequences
- < 30 MB statically linked binary, < 50 MB RAM idle
- Memory safety guarantees without GC
- Rust learning investment required for the team
- Excellent tunnel performance with zero-cost abstractions

---

## ADR-003: Use PostgreSQL as Primary Database

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Data Engineer

### Context
Narad needs an ACID-compliant relational database for registries, configuration, audit trails, and metadata. It requires JSON support for flexible metadata schemas and full-text search for documentation.

### Decision
Use **PostgreSQL 16** as the primary operational data store.

### Alternatives Considered
- **MySQL 8.0:** Rejected — weaker JSON support, no full-text search parity
- **etcd:** Rejected — not suitable for relational data; useful only for config
- **MongoDB:** Rejected — lacks ACID transactions needed for registries

### Consequences
- JSONB for flexible entity metadata
- Full-text search for documentation (tsvector)
- Row-level security for multi-tenancy (future)
- Read replicas for dashboard query offloading

---

## ADR-004: Use Redis for Caching and Pub/Sub

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead

### Context
Narad needs a high-performance cache for dashboard data, session storage, rate limiting, and a pub/sub mechanism for real-time config change notifications.

### Decision
Use **Redis 7** with Sentinel for high availability.

### Alternatives Considered
- **Memcached:** Rejected — no pub/sub, no data structures beyond key-value
- **NATS (for caching):** Rejected — NATS is a message broker, not a cache

### Consequences
- Sub-millisecond cache reads for dashboard
- Rate limiting via INCR + EXPIRE
- Pub/sub for config hot-reload notifications
- Session store with configurable TTL

---

## ADR-005: Use NATS as Internal Message Bus

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Architect

### Context
Narad needs asynchronous messaging for metrics ingestion, alert evaluation, audit logging, and event-driven communication between domain services.

### Decision
Use **NATS** as the internal message bus with at-least-once delivery guarantees.

### Alternatives Considered
- **Kafka:** Rejected — higher operational overhead; not needed at current scale
- **RabbitMQ:** Rejected — heavier; NATS is simpler and Go-native
- **Redis Streams:** Rejected for messaging — better suited as cache

### Consequences
- Lightweight, high-throughput messaging
- Go-native client library
- Simpler operations than Kafka
- May migrate to Kafka if event volume exceeds NATS limits

---

## ADR-006: Use mTLS 1.3 for All Internal Communication

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Security Lead

### Context
Narad is a Zero Trust platform. All communication between agents, NCC, and external systems must be encrypted and mutually authenticated.

### Decision
Enforce **mTLS 1.3** on all NCC ↔ Agent and Agent ↔ Agent communication. Use HashiCorp Vault as the PKI backend for certificate lifecycle management.

### Alternatives Considered
- **WireGuard only:** Rejected — excellent for tunnels but doesn't cover NCC ↔ Agent control channel
- **TLS without mutual auth:** Rejected — violates Zero Trust principle
- **IPSec:** Rejected — complex to manage at scale

### Consequences
- Every connection is authenticated and encrypted
- Vault handles certificate issuance, rotation, and revocation
- Certificate pinning adds an extra security layer
- Slightly higher connection setup overhead (acceptable)

---

## ADR-007: Use JWT (RS256) for Human Authentication

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Security Lead

### Context
Narad's web dashboard needs stateless authentication for human users. Must support SSO integration with enterprise identity providers (Okta, Azure AD).

### Decision
Use **JWT with RS256** (asymmetric signing) for human authentication, with refresh token rotation. Support OIDC for SSO.

### Alternatives Considered
- **Session-based auth:** Rejected — requires sticky sessions, doesn't scale horizontally
- **HS256 (symmetric):** Rejected — requires shared secret across all services, harder key rotation
- **API Keys only:** Rejected — not suitable for human user sessions

### Consequences
- Stateless — any NCC instance can validate tokens
- Asymmetric keys enable service-to-service token validation
- Refresh token rotation mitigates token theft
- OIDC integration point for enterprise SSO

---

## ADR-008: REST (OpenAPI 3.1) + gRPC + WebSocket for APIs

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Architect

### Context
Narad serves multiple client types: web dashboard (REST), agents (streaming telemetry), SDKs (gRPC), and real-time dashboards (WebSocket).

### Decision
- **REST (OpenAPI 3.1)** for dashboard and management APIs
- **gRPC bidirectional streaming** for agent communication (heartbeat, config deltas)
- **WebSocket** for real-time dashboard updates

### Alternatives Considered
- **REST for everything:** Rejected — inefficient for streaming telemetry at 250ms
- **gRPC-web for dashboard:** Rejected — limited browser support, added complexity
- **GraphQL:** Rejected — adds complexity; REST is sufficient for management APIs

### Consequences
- Protocol choice matches use case optimally
- OpenAPI 3.1 for documentation, SDK generation, and validation
- gRPC streaming for efficient agent telemetry
- WebSocket for real-time dashboard updates

---

## ADR-009: Modular Monolith for NCC (with Microservice Extraction Path)

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead, Architect

### Context
The NCC has 20+ domain services. A microservice architecture adds operational complexity, network latency, and data consistency challenges. However, some services may need independent scaling later.

### Decision
Start with a **modular monolith** in Go with clearly separated domain packages. Design service boundaries so individual modules can be extracted into microservices if needed.

### Alternatives Considered
- **Microservices from day 1:** Rejected — premature distribution; high operational cost
- **Single monolith without boundaries:** Rejected — leads to spaghetti code

### Consequences
- Single deployment unit reduces ops complexity
- Clear domain boundaries via Go packages and interfaces
- Communication via in-process method calls (fast)
- Extraction path: add gRPC interface → deploy separately → route traffic
- Event bus (NATS) already in place for async communication

---

## ADR-010: Use Protobuf for Agent-NCC Communication

**Status:** Accepted  
**Date:** 2026-07-17  
**Deciders:** Tech Lead

### Context
Narad Agents send heartbeat data at 250ms intervals. The protocol must be efficient, strongly typed, and support bidirectional streaming.

### Decision
Use **Protocol Buffers (proto3)** for all Agent ↔ NCC communication over gRPC bidirectional streams.

### Alternatives Considered
- **JSON over WebSocket:** Rejected — larger payload, no schema enforcement, slower parsing
- **MessagePack:** Rejected — no schema evolution story
- **Cap'n Proto:** Rejected — smaller ecosystem than protobuf

### Consequences
- Compact binary format (< 1KB per heartbeat)
- Strong typing and schema evolution
- Bidirectional streaming via gRPC
- Code generation for Go and Rust
- Backward/forward compatible schema changes

---

## ADR-011: React + TypeScript for Dashboard

**Status:** Accepted  
**Date:** 2026-07-18  
**Deciders:** Tech Lead, Frontend Lead

### Context
The Narad dashboard needs a rich, interactive UI with real-time updates, topology visualization, charts, and responsive design.

### Decision
Use **React 18+ with TypeScript**, Tailwind CSS for styling, and a component library based on shadcn/ui patterns.

### Alternatives Considered
- **Vue 3:** Rejected — smaller AlgoIQ team experience
- **Angular:** Rejected — heavier; not ideal for dashboard-centric SPA
- **Svelte:** Rejected — smaller ecosystem, fewer charting libraries

### Consequences
- TypeScript for type safety across the frontend
- Tailwind for consistent design tokens
- React ecosystem for charting (recharts/echarts), D3.js for topology
- Large community and hiring pool

---

## ADR-012: Docker + Kubernetes for Deployment

**Status:** Accepted  
**Date:** 2026-07-18  
**Deciders:** Tech Lead, DevOps Lead

### Context
Narad must deploy on cloud, on-premises, and hybrid environments. Need consistent packaging, scaling, and orchestration.

### Decision
Package all components as **Docker containers** orchestrated by **Kubernetes** (k3s for on-premises, managed K8s for cloud).

### Alternatives Considered
- **Nomad:** Rejected — smaller ecosystem than K8s
- **Docker Compose (production):** Rejected — no auto-scaling, no self-healing
- **VM-based:** Rejected — heavier, slower deployments

### Consequences
- Consistent deployment across environments
- HPA for auto-scaling NCC
- Helm charts for templated deployment
- Docker Compose for local development
- k3s for lightweight on-premises deployments

---

*Document Status: Review*
*Next Review: Per ADR update cycle*
