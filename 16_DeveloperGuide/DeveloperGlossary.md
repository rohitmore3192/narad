# Narad Developer Glossary — Complete Technology Reference

**Version:** 1.0 | **Audience:** All Development Team Members | **Last Updated:** 2026-07-18

---

## How to Use This Glossary

Every technology choice in Narad has a specific role. This glossary explains:
- **What** each tool does
- **Why** we chose it over alternatives
- **Where** it lives in the codebase
- **How** developers interact with it daily

---

## Section 1: Language Runtimes

### Go (GoLang) v1.22+

| | |
|---|---|
| **What** | Statically typed, compiled language by Google. Designed for concurrency, networking, and cloud services. |
| **Why Narad uses it** | Go is the primary language for the Narad Control Center (NCC). It compiles to a single static binary (no runtime dependencies), has excellent concurrency via goroutines, and the AlgoIQ team has deep Go expertise. |
| **Where** | `ncc/` — all backend code. 35 source files across 8 packages. |
| **Key concepts** | **Goroutines** — lightweight threads. **Channels** — typed conduits for goroutine communication. **Interfaces** — implicit satisfaction for decoupling. **Context** — request-scoped values, cancellation, deadlines. |
| **Daily use** | `go build ./cmd/ncc` to compile. `go test ./... -race` to run tests. `go mod tidy` to sync dependencies. |

### Rust v1.80+

| | |
|---|---|
| **What** | Systems programming language focused on memory safety without garbage collection. Zero-cost abstractions, fearless concurrency. |
| **Why Narad uses it** | The Narad Agent must be extremely lightweight (< 50 MB RAM, < 2% CPU). Rust provides C++ performance with memory safety guarantees. The agent runs on every managed server — resource efficiency is critical. |
| **Where** | `agent/` — 6 source files. `narad-agent/src/` for the agent binary, `narad-proto/` for protobuf definitions. |
| **Key concepts** | **Ownership** — every value has exactly one owner. **Borrowing** — references without taking ownership. **Lifetimes** — compiler-verified reference validity. **Async/await** via `tokio` — non-blocking I/O. |
| **Daily use** | `cargo build --release` to compile. `cargo test` to run tests. `cargo clippy` to lint. |

### TypeScript v5.5+

| | |
|---|---|
| **What** | JavaScript with static type checking. Compiles to plain JavaScript. |
| **Why Narad uses it** | The React dashboard uses TypeScript for type safety across components, API responses, and state. Catches errors at compile time. |
| **Where** | `dashboard/src/` — 15 `.tsx` files. |
| **Key concepts** | **Interfaces/Types** — define shapes of objects. **Generics** — reusable components with type parameters. **Strict mode** — no implicit any, no unchecked nulls. |
| **Daily use** | `npm run dev` for hot-reload dev server. `npm run build` for production build. `npx tsc --noEmit` for type checking. |

---

## Section 2: Backend Frameworks

### chi (Go HTTP Router) v5.1

| | |
|---|---|
| **What** | Lightweight, idiomatic Go HTTP router. Composable middleware, URL parameters, route groups. |
| **Why Narad uses it** | chi is minimal — it doesn't force a framework pattern. It supports middleware chaining, route grouping, and URL params natively. No reflection, no magic. |
| **Where** | `cmd/ncc/main.go` — all 200+ routes defined with chi. |
| **Pattern** | `r.Get("/api/v1/servers", handler.List)` — simple method-based routing. `r.Group(func(r chi.Router) { r.Use(authMiddleware) })` — scoped middleware groups. |

### tonic (Rust gRPC Framework) v0.12

| | |
|---|---|
| **What** | Rust implementation of gRPC. Uses `tokio` for async, `prost` for protobuf code generation. |
| **Why Narad uses it** | The agent communicates with NCC via gRPC bidirectional streams. tonic provides the Rust client for this. High performance, strongly typed. |
| **Where** | `agent/narad-agent/src/agent.rs` — `AgentServiceClient` for registration, heartbeat, tunnel requests. |
| **Pattern** | `let mut client = AgentServiceClient::new(channel); client.register_agent(request).await?;` |

### Google gRPC (Go) v1.65

| | |
|---|---|
| **What** | High-performance RPC framework. Uses HTTP/2, protobuf serialization, bidirectional streaming. |
| **Why Narad uses it** | Agent ↔ NCC communication uses gRPC for 250ms heartbeat streaming. More efficient than REST for telemetry. Protobuf is 10x smaller than JSON. |
| **Where** | `ncc/internal/grpcserver/grpc.go` — gRPC server for agent registration, heartbeat, tunnel orchestration. |

---

## Section 3: Database & Storage

### PostgreSQL 16

| | |
|---|---|
| **What** | Open-source relational database. ACID compliant, JSONB support, full-text search, row-level security. |
| **Why Narad uses it** | Primary operational data store. 35 tables for all registries, configurations, logs, and AI task data. PostgreSQL was chosen over MySQL for its superior JSONB support (flexible metadata schemas), full-text search (tsvector), and row-level security (multi-tenancy readiness). |
| **Where** | `ncc/internal/database/database.go` — auto-migration creates all 35 tables on startup. `ncc/scripts/seed.sql` — development seed data. |
| **Docker** | `docker-compose.yml` — `postgres:16-alpine` on port 5432. |
| **Daily use** | `psql -U narad -d narad` to connect. Auto-migration runs on every NCC start — no manual migration commands needed. |

### Redis 7

| | |
|---|---|
| **What** | In-memory data structure store. Used as cache, message broker (pub/sub), and session store. |
| **Why Narad uses it** | Sub-millisecond cache reads for dashboard data. Session storage for JWT refresh tokens. Pub/sub for real-time config change notifications between NCC instances. Rate limiting counters via INCR + EXPIRE. |
| **Where** | `ncc/internal/infra/infra.go` — `RedisClient` with connection pooling, health checks. |
| **Docker** | `docker-compose.yml` — `redis:7-alpine` on port 6379. |

### Protocol Buffers (protobuf/proto3)

| | |
|---|---|
| **What** | Language-neutral serialization format by Google. Binary, strongly typed, schema-based. |
| **Why Narad uses it** | All Agent ↔ NCC communication uses protobuf. 10x smaller than JSON, schema-enforced, backward/forward compatible field evolution. |
| **Where** | `ncc/api/proto/agent/v1/agent.proto` — Go definitions. `agent/proto/agent.proto` — Rust definitions. |
| **Generation** | `scripts/generate_proto.sh` — runs `protoc` for Go and `tonic-build` for Rust. |

### JSONB (PostgreSQL)

| | |
|---|---|
| **What** | Binary JSON storage in PostgreSQL. Indexable, queryable via `->` and `->>` operators, supports GIN indexes. |
| **Why Narad uses it** | Entities like connectors, SDK clients, and services carry flexible metadata that varies by type. JSONB allows storing arbitrary key-value metadata without schema changes. |
| **Where** | `config`, `metadata`, `port_bindings` columns across connections, connectors, service_instances tables. |

---

## Section 4: Frontend Stack

### React 18

| | |
|---|---|
| **What** | JavaScript library for building user interfaces. Component-based, declarative, virtual DOM. |
| **Why Narad uses it** | The dashboard is a React SPA with 12 pages. React's component model maps to the Narad UI design system. Large ecosystem for charts, icons, and routing. |
| **Where** | `dashboard/src/` — 15 TSX files. |
| **Daily use** | `npm run dev` starts Vite dev server with HMR on port 5173. |

### Vite 5

| | |
|---|---|
| **What** | Next-generation frontend build tool. Uses native ES modules for dev (instant HMR), Rollup for production builds. |
| **Why Narad uses it** | 10x faster than webpack for dev. Native TypeScript support. Built-in CSS module support. The dashboard build takes ~1.5 seconds. |
| **Where** | `dashboard/vite.config.ts` — configured with React plugin and API proxy. |

### Tailwind CSS 3

| | |
|---|---|
| **What** | Utility-first CSS framework. Composes styles from small, single-purpose classes instead of writing custom CSS. |
| **Why Narad uses it** | Maps directly to the Narad Design System tokens. Dark mode via `class` strategy. No CSS file bloat — only used classes in production (18KB final). |
| **Where** | `dashboard/tailwind.config.js` — extended with Narad primary colors, Inter font family. |
| **Tokens mapped** | Colors (primary-50 through primary-900), typography (text-xs through text-4xl), spacing (p-1 through p-12), borders, shadows, breakpoints. |

### Lucide React

| | |
|---|---|
| **What** | Open-source icon library with 1000+ consistent SVG icons. MIT licensed. |
| **Why Narad uses it** | The Design System specifies Lucide as the primary icon library. Stroke-based, consistent 24px grid, rounded caps. |
| **Where** | `AppShell.tsx` — 12 icons for navigation. Each page uses specific icons (BellRing for alerts, BrainCircuit for AI, GitFork for topology). |

### Recharts 2

| | |
|---|---|
| **What** | Composable charting library built on React and D3. Line charts, bar charts, pie charts, gauges. |
| **Why Narad uses it** | The Dashboard spec defines multiple chart widgets (latency line chart, throughput bar chart, health gauge). Recharts is the React-native charting solution. |
| **Where** | Used in Dashboard.tsx for metric visualizations (sparklines, gauges). |

### React Router DOM 6

| | |
|---|---|
| **What** | Declarative routing for React. URL-based navigation, nested routes, lazy loading. |
| **Why Narad uses it** | The dashboard has 12 routes (`/`, `/servers`, `/ai`, `/topology`, etc.). React Router provides client-side navigation without page reloads. |
| **Where** | `App.tsx` — defines all routes. `AppShell.tsx` — uses `useLocation()` for active nav highlighting. |

---

## Section 5: Security

### JWT (JSON Web Tokens) — RS256

| | |
|---|---|
| **What** | Compact, URL-safe token format. RS256 = RSA signature with SHA-256. Asymmetric: private key signs, public key verifies. |
| **Why Narad uses it** | Human authentication uses RS256 JWTs for stateless auth. Any NCC instance can validate tokens using the public key — no shared secret needed for horizontal scaling. |
| **Where** | `ncc/internal/auth/jwt.go` — `TokenService` generates/validates access tokens (15 min TTL) and refresh tokens (7 day TTL). |
| **Flow** | Login → receive access_token + refresh_token → attach `Authorization: Bearer <token>` to requests → refresh when expired. |

### bcrypt

| | |
|---|---|
| **What** | Password hashing function. Intentionally slow (configurable cost factor) to resist brute-force attacks. |
| **Why Narad uses it** | Cost factor 12 means ~250ms per hash — slow enough to deter attackers, fast enough for login UX. Salts are embedded in the hash. |
| **Where** | `ncc/internal/auth/password.go` — `HashPassword()` and `VerifyPassword()`. |

### TOTP (Time-based One-Time Password)

| | |
|---|---|
| **What** | Algorithm that generates a 6-digit code from a shared secret + current time. RFC 6238. |
| **Why Narad uses it** | MFA (Multi-Factor Authentication) uses TOTP. Users scan a QR code with Google Authenticator or similar app. Codes change every 30 seconds. |
| **Where** | `ncc/internal/auth/password.go` — `GenerateTOTPSecret()`, `ValidateTOTP()`, `GenerateTOTPQRCode()`. |

### mTLS (Mutual TLS) 1.3

| | |
|---|---|
| **What** | Both client AND server present certificates for mutual authentication. Standard TLS only authenticates the server. |
| **Why Narad uses it** | All Agent ↔ NCC and Agent ↔ Agent communication uses mTLS for Zero Trust. Every connection is authenticated in both directions. |
| **Where** | Configured in agent TLS config. NCC gRPC server enforces mTLS on port 8443. |

### RBAC (Role-Based Access Control)

| | |
|---|---|
| **What** | Access control based on user roles. Each role has a set of permissions. Users are assigned roles. |
| **Why Narad uses it** | 6 roles defined: super_admin, admin, operator, developer, viewer, auditor. 13 granular permissions (servers:read, users:write, etc.). Middleware checks role on every protected endpoint. |
| **Where** | `ncc/internal/auth/models.go` — role/permission definitions. `ncc/internal/auth/middleware.go` — `RequireRole()` guard. |

### HashiCorp Vault

| | |
|---|---|
| **What** | Secrets management and PKI platform. Stores secrets, issues certificates, encrypts data. |
| **Why Narad uses it** | Certificate lifecycle management — Vault acts as the internal CA. Issues X.509 certs for agents, rotates automatically. Secret storage for API keys, database passwords. |
| **Configuration** | NCC config has `vault` section with address, AppRole auth, PKI path. |

---

## Section 6: Messaging & Events

### NATS

| | |
|---|---|
| **What** | Lightweight, high-performance messaging system. Publish/subscribe, request/reply, at-least-once delivery. |
| **Why Narad uses it** | Internal event bus for NCC. Metrics ingestion, config change notifications, alert evaluation events. Chosen over Kafka for simplicity — single binary, < 20 MB, no ZooKeeper. |
| **Where** | `ncc/internal/infra/infra.go` — `NATSClient` with publish/subscribe. |
| **Docker** | `docker-compose.yml` — `nats:2-alpine` on ports 4222 (client), 8222 (monitoring). |

### WebSocket (RFC 6455)

| | |
|---|---|
| **What** | Full-duplex communication over a single TCP connection. Upgrades from HTTP. |
| **Why Narad uses it** | Real-time dashboard updates. WebSocket Hub manages multiple clients, channel subscriptions, and broadcast. |
| **Where** | `ncc/internal/server/websocket.go` — `WSHub` with register/unregister/broadcast. |
| **Endpoint** | `ws://localhost:8080/ws` — connect from dashboard for real-time metrics. |

### gRPC Bidirectional Streaming

| | |
|---|---|
| **What** | Both client and server can send a stream of messages independently over a single gRPC connection. |
| **Why Narad uses it** | Agent heartbeat uses bidirectional streaming. Agent sends heartbeat every 250ms. NCC sends config deltas and commands back. Efficient — single TCP connection for both directions. |
| **proto** | `service AgentService { rpc HeartbeatStream(stream Heartbeat) returns (stream HeartbeatResponse); }` |

---

## Section 7: Observability

### Prometheus

| | |
|---|---|
| **What** | Open-source monitoring and alerting toolkit. Pulls metrics from targets, stores time-series, queries with PromQL. |
| **Why Narad uses it** | Industry standard for metrics. Narad exports metrics at `/metrics` in Prometheus format. Grafana dashboards auto-provisioned. |
| **Where** | `ncc/internal/infra/infra.go` — 5 Prometheus metrics registered (http_requests_total, http_request_duration, servers_online, active_connections, active_tunnels). |
| **Metrics** | `narad_http_requests_total{method,path,status}`, `narad_servers_online`, `narad_active_alerts`, etc. |

### Grafana

| | |
|---|---|
| **What** | Open-source analytics and visualization platform. Connects to Prometheus, creates dashboards, alerts. |
| **Why Narad uses it** | Pre-built dashboard templates for server health, API latency, connection status. Operators don't need to build dashboards from scratch. |
| **Docker** | `docker-compose.yml` — `grafana/grafana:latest` on port 3000. Anonymous auth enabled for demo. |

### zerolog

| | |
|---|---|
| **What** | High-performance, zero-allocation JSON logger for Go. Structured logging with context. |
| **Why Narad uses it** | All NCC logs are structured JSON with zerolog. Fields like `user_id`, `agent_id`, `correlation_id` are attached for queryability. Console writer for development, JSON writer for production (Loki). |
| **Where** | Every Go file uses `log.Info().Str("key", val).Msg("message")` pattern. |

### tracing-subscriber (Rust)

| | |
|---|---|
| **What** | Rust logging and tracing framework. Structured, async-aware, supports JSON output. |
| **Why Narad uses it** | The Agent uses `tracing-subscriber` for structured logging with env-filter for dynamic log levels. |
| **Where** | `agent/narad-agent/src/main.rs` — initializes tracing with JSON format and env filter. |

---

## Section 8: Infrastructure

### Docker

| | |
|---|---|
| **What** | Containerization platform. Packages applications with their dependencies into isolated containers. |
| **Why Narad uses it** | Consistent runtime across dev/staging/production. Docker Compose for local development (6 services). Dockerfiles for NCC, Agent, Dashboard. |
| **Files** | `docker-compose.yml` — 6 services. `docker/Dockerfile.ncc` — multi-stage Go build. `docker/Dockerfile.dashboard` — Node dev server. `docker/Dockerfile.agent` — multi-stage Rust build. |

### Kubernetes (k3s)

| | |
|---|---|
| **What** | Container orchestration. Automates deployment, scaling, and management of containerized applications. |
| **Why Narad uses it** | Production deployment target. k3s for lightweight on-premises deployments. HPA (Horizontal Pod Autoscaler) for NCC scaling. Helm charts for templated deployment. |
| **Status** | Production deployment architecture designed. Helm charts pending (Sprint 30+). |

### GitHub Actions

| | |
|---|---|
| **What** | CI/CD platform integrated with GitHub. Automates build, test, and deployment workflows on push/PR. |
| **Why Narad uses it** | 5 jobs in CI pipeline: lint-go, test-go (with PostgreSQL service), lint-agent, test-agent, lint-dash. Runs on every PR to main. |
| **File** | `.github/workflows/ci.yml` — defines all 5 jobs. |

---

## Section 9: AI & ML Stack

### DeepSeek V4 Pro

| | |
|---|---|
| **What** | Large Language Model optimized for reasoning, code generation, and infrastructure analysis. |
| **Why Narad uses it** | Central reasoning brain for the AI Operations Platform. Handles RCA investigation, infrastructure optimization, failure prediction. Selected for superior reasoning on technical domains. |
| **Routing** | LLM Router sends `rca`, `optimization`, `infrastructure` tasks to DeepSeek. |
| **Client** | `ncc/internal/aiops/llm.go` — `DeepSeekClient` with endpoint and API key configuration. |

### OpenAI (GPT)

| | |
|---|---|
| **What** | Large Language Model by OpenAI. Strong at documentation, knowledge synthesis, and natural language. |
| **Why Narad uses it** | Handles documentation generation, knowledge base management, executive summaries. Route: `documentation`, `knowledge`, `executive_summary` tasks. |
| **Client** | `ncc/internal/aiops/llm.go` — `OpenAIClient`. |

### Claude (Anthropic)

| | |
|---|---|
| **What** | Large Language Model by Anthropic. Strong at architecture review, design validation, safety-critical analysis. |
| **Why Narad uses it** | Handles `architecture_review` and `design_validation` tasks. Emphasizes safety and accuracy. |
| **Client** | `ncc/internal/aiops/llm.go` — `ClaudeClient`. |

### Local AI Model

| | |
|---|---|
| **What** | Self-hosted model running within Narad's infrastructure. No external API calls. |
| **Why Narad uses it** | Handles offline operations, sensitive data processing, edge AI. No data leaves the network. Falls back when cloud LLMs are unavailable. |
| **Routing** | `sensitive_data`, `offline`, `edge_ai` tasks route to local model. |

### RAG (Retrieval-Augmented Generation)

| | |
|---|---|
| **What** | AI technique that retrieves relevant documents from a knowledge base and feeds them to the LLM as context before generating a response. |
| **Why Narad uses it** | AI Assistant answers platform questions by searching the Knowledge Base and documentation instead of relying on LLM training data. Responses are grounded in Narad's actual state. |
| **Future** | Full RAG pipeline pending — currently uses direct DB queries as context. |

---

## Section 10: Development Tools

### sqlx (Go) v1.4

| | |
|---|---|
| **What** | Go library that extends `database/sql` with named parameters, struct scanning, and compile-time query verification. |
| **Why Narad uses it** | All database operations use sqlx. `db.Get(&dest, query, args...)` scans single rows. `db.Select(&dest, query, args...)` scans multiple rows. `db.NamedExec()` for named parameters. |
| **Where** | Every `repository.go` file in `ncc/internal/`. |

### sysinfo (Rust) v0.31

| | |
|---|---|
| **What** | Rust library for collecting system information: CPU, memory, disk, network, processes, temperatures. |
| **Why Narad uses it** | The Agent uses sysinfo to collect hardware metrics every 250ms for heartbeat reporting. Cross-platform (Linux, Windows, macOS). |
| **Where** | `agent/narad-agent/src/metrics.rs` — `MetricsCollector` wraps `sysinfo::System`. |

### clap (Rust) v4

| | |
|---|---|
| **What** | Command-line argument parser for Rust. Derive-based API generates CLI from struct definitions. |
| **Why Narad uses it** | The Agent binary supports `--config`, `--log-level`, `--version` flags via clap derive macros. |
| **Where** | `agent/narad-agent/src/main.rs` — `Cli` struct with `#[derive(Parser)]`. |

### buf (Protobuf Tooling)

| | |
|---|---|
| **What** | Modern protobuf toolchain. Linting, breaking change detection, code generation. |
| **Why Narad uses it** | Ensures protobuf compatibility across Go and Rust codebases. Prevents breaking proto changes. |
| **Command** | `buf generate` — generates Go and Rust code from proto files. |

### golangci-lint

| | |
|---|---|
| **What** | Fast Go linter aggregator. Runs 50+ linters in parallel. Configurable via `.golangci.yml`. |
| **Why Narad uses it** | CI pipeline runs `golangci-lint run ./...` on every PR. Enforces coding standards, catches bugs, prevents code smells. |
| **Command** | `make lint-ncc` or `golangci-lint run ./...` |

### clippy (Rust Linter)

| | |
|---|---|
| **What** | Official Rust linter. 450+ lint rules covering correctness, performance, style, complexity. |
| **Why Narad uses it** | CI runs `cargo clippy -- -D warnings` — treats warnings as errors. Ensures idiomatic Rust. |
| **Command** | `make lint-agent` or `cargo clippy -- -D warnings` |

### ESLint + Prettier (TypeScript)

| | |
|---|---|
| **What** | ESLint — static analysis for JavaScript/TypeScript. Prettier — opinionated code formatter. |
| **Why Narad uses it** | Consistent code style across the dashboard. ESLint catches unused variables, missing dependencies. Prettier enforces formatting. |
| **Command** | `npm run lint` and `npm run format` |

---

## Section 11: Libraries & Helpers

| Library | Language | Purpose | File |
|---|---|---|---|
| `go-chi/cors` | Go | CORS middleware for cross-origin requests | `main.go` |
| `golang-jwt/jwt/v5` | Go | JWT token creation and validation | `auth/jwt.go` |
| `google/uuid` | Go | UUID v4 generation | `server/uuid.go` |
| `skip2/go-qrcode` | Go | QR code generation for MFA setup | `auth/password.go` |
| `x/crypto/bcrypt` | Go | Password hashing with bcrypt | `auth/password.go` |
| `gorilla/websocket` | Go | WebSocket server implementation | `server/websocket.go` |
| `prometheus/client_golang` | Go | Prometheus metrics registration and export | `infra/infra.go` |
| `redis/go-redis/v9` | Go | Redis client with connection pooling | `infra/infra.go` |
| `nats-io/nats.go` | Go | NATS messaging client | `infra/infra.go` |
| `jmoiron/sqlx` | Go | Extended database/sql with struct scanning | All repositories |
| `lib/pq` | Go | PostgreSQL driver | `database/database.go` |
| `rs/zerolog` | Go | Structured JSON logging | All files |
| `serde` + `serde_json` + `serde_yaml` | Rust | Serialization/deserialization for JSON and YAML | `agent/src/config.rs` |
| `tokio` | Rust | Async runtime for Rust (equivalent to Go goroutines) | `agent/src/main.rs` |
| `rustls` + `tokio-rustls` | Rust | TLS 1.3 implementation in pure Rust | Agent TLS config |
| `chrono` | Rust | Date and time library | Agent heartbeat timestamps |
| `num_cpus` | Rust | CPU core count detection | Agent hardware info |
| `tokio-stream` | Rust | Stream utilities for async iteration | Agent heartbeat stream |
| `tailwindcss` | JS | Utility-first CSS framework | Dashboard styling |
| `lucide-react` | JS | SVG icon library (1000+ icons) | Dashboard navigation |
| `recharts` | JS | Charting library for React | Dashboard metrics |
| `react-router-dom` | JS | Client-side routing for React | Dashboard navigation |

---

## Section 12: Architecture Concepts

| Concept | Definition | Narad Implementation |
|---|---|---|
| **Control Plane** | Central management component that makes decisions about routing, policies, and configuration | NCC — Go-based REST + gRPC server |
| **Data Plane** | Runtime path through which actual traffic flows | Narad Agents + encrypted tunnels between them |
| **Hub-and-Spoke** | Central hub connects to distributed spokes | NCC (hub) ↔ Agents (spokes) via gRPC |
| **Modular Monolith** | Single deployment with well-separated domain boundaries | NCC has 20+ services in one Go binary, designed for future microservice extraction |
| **Event-Driven** | Components communicate via events rather than direct calls | AI Orchestrator uses event bus for agent coordination |
| **C4 Model** | Architecture visualization: Context → Container → Component → Code | HLD documents describe C4 Levels 1-3 |
| **Zero Trust** | Never trust, always verify — every connection authenticated | mTLS on all internal communication |
| **Circuit Breaker** | Stops cascading failures by failing fast when downstream is unhealthy | Connection Manager has configurable circuit breaker thresholds |
| **Exponential Backoff** | Increasing wait times between retry attempts | Agent reconnection: 1s → 2s → 5s → 10s → 30s → 60s |
| **Digital Twin** | Real-time virtual replica of physical infrastructure | `aiops/intelligence.go` — snapshot and simulate before changes |
| **Knowledge Graph** | Semantic network connecting entities with typed relationships | `aiops/intelligence.go` — query servers, services, dependencies |

---

## Section 13: Database Table Reference

| Table | Purpose | Key Columns |
|---|---|---|
| `users` | Human user accounts | email, password_hash, role, mfa_enabled, failed_login_attempts |
| `sessions` | Active user sessions | user_id, refresh_token, user_agent, ip_address |
| `refresh_tokens` | JWT refresh token rotation with reuse detection | user_id, family, token_hash, is_used |
| `servers` | Physical/virtual machine inventory | name, environment, public_ip, status, cpu_cores |
| `agents` | Narad Agent registrations | server_id, agent_version, status, last_heartbeat |
| `agent_commands` | Queued commands for agent execution | agent_id, command_type, params, executed |
| `software` | Installed software catalog | server_id, name, version, type, health_url |
| `software_versions` | Version history per software entry | software_id, version, changelog |
| `software_dependencies` | Directed dependency graph | software_id, depends_on_id, dependency_type |
| `software_health_checks` | Health check configurations | software_id, type, endpoint, interval_sec |
| `services` | Logical service registry | name, type, criticality, sla_target |
| `service_instances` | Running instances of services | service_id, server_id, host, port, status |
| `service_capabilities` | Capabilities exposed by services | service_id, capability, version, protocol |
| `connections` | Communication links between entities | source_id, dest_id, protocol, status, latency_ms |
| `connection_templates` | Reusable connection configurations | name, protocol, auth_type, encryption |
| `tunnels` | Encrypted agent-to-agent tunnels | source_agent_id, dest_agent_id, status, compression |
| `backup_tunnels` | Redundant tunnel paths for failover | primary_tunnel_id, source_agent_id, dest_agent_id |
| `route_policies` | Per-service routing strategies | service_name, strategy, primary_dc, max_retries |
| `organizations` | Top-level tenant/company | name, slug |
| `environments` | Deployment tiers within an org | organization_id, name, type, color |
| `sites` | Physical/logical locations | environment_id, name, provider, region |
| `site_server_assignments` | Server-to-site mapping | site_id, server_id |
| `connectors` | External system connectors | name, category, protocol, status |
| `sdk_clients` | Registered SDK clients | name, language, api_key |
| `system_metrics` | Time-series hardware metrics | server_id, cpu_percent, ram_percent, recorded_at |
| `logs` | Centralized log storage | level, source, message, correlation_id |
| `audit_logs` | Immutable audit trail | actor, action, resource, old_value, new_value |
| `alert_rules` | Alert condition definitions | name, metric, condition, threshold, severity |
| `alerts` | Triggered alert instances | rule_id, message, status, acknowledged_by |
| `incidents` | Operational incident tracking | title, severity, status, affected_services |
| `incident_timeline` | Chronological incident events | incident_id, event_type, message |
| `rca_reports` | Root cause analysis reports | incident_id, root_cause, resolution, confidence |
| `certificates` | TLS certificate registry | name, domain, issuer, expires_at, status |
| `documents` | Documentation/KB articles | title, content, category, status |
| `ai_tasks` | AI agent task execution log | agent, action, status, confidence |
| `approval_requests` | AI governance approval queue | task_id, agent, action, status |

---

## Section 14: Quick Reference — Common Commands

```bash
# Development
make dev              # Start Docker + NCC + Dashboard
make up               # Start Docker services only
make run-ncc          # Start NCC (requires Go)
make run-dash         # Start Dashboard dev server
make test             # Run all tests

# Build
make build            # Build all components
make build-ncc        # Build NCC binary
make build-agent      # Build Agent binary (requires Rust)
make build-dash       # Build Dashboard for production

# Code Quality
make lint             # Lint all components
make fmt              # Format all components

# Database
psql -U narad -d narad                                    # Connect to PostgreSQL
psql -U narad -d narad -f ncc/scripts/seed.sql            # Load seed data

# Docker
docker compose up -d                                       # Start all services
docker compose down                                        # Stop all services
docker compose logs -f ncc                                 # Follow NCC logs

# API Testing
curl http://localhost:8080/api/v1/health                   # Health check
curl -X POST http://localhost:8080/api/v1/auth/register \  # Register user
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"TestPass1","display_name":"Admin"}'

# Access URLs
http://localhost:5173          # Dashboard
http://localhost:8080/metrics  # Prometheus metrics
http://localhost:3000          # Grafana
http://localhost:8222          # NATS monitoring
```

---

*Glossary maintained by the Narad platform team. Updated with each sprint.*
