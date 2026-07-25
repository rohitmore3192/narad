# Code Quality Standards - Narad Platform

**Project:** Narad – Universal Connectivity & Communication Platform
**Version:** 1.0
**Document Type:** Standards & Guidelines
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

## 1. Overview

This document defines the code quality standards for all Narad components:
- **Control Center (NCC):** Go 1.22+
- **Agent:** Rust 1.78+
- **Dashboard / Frontend:** TypeScript 5.x + React 18+
- **Protobuf Definitions:** Protocol Buffers 3 (shared across Go and Rust)
- **Infrastructure / Scripts:** Python 3.11+, Bash, Docker

All code must pass automated quality gates in CI/CD before merge. Human code review verifies the aspects that cannot be automated.

---

## 2. Language-Specific Standards

### 2.1 Go (Control Center)

#### 2.1.1 Project Layout

Follow the [Standard Go Project Layout](https://github.com/golang-standards/project-layout):

```
cmd/
  ncc/                    # NCC main binary
  ncc-cli/                # CLI tool for NCC
internal/
  auth/                   # Authentication service (internal, not importable)
  config/                 # Configuration engine
  registry/               # Server/Software/API registries
  connection/             # Connection manager
  routing/                # Route orchestrator
  monitoring/             # Health monitoring
  alerting/               # Alert engine
  rca/                    # RCA engine
  docs/                   # Documentation module
  ai/                     # AI assistant
  security/               # RBAC, certificates, Vault integration
pkg/
  api/                    # API types and utilities (importable)
  middleware/              # HTTP/gRPC middleware
  logging/                # Logging utilities
  metrics/                # Metrics utilities
  db/                     # Database utilities
  cache/                  # Caching utilities
  events/                 # Event bus utilities
api/
  proto/                  # Protobuf definitions
  openapi/                # OpenAPI specifications
configs/                  # Configuration files
scripts/                  # Build, deploy, migration scripts
migrations/               # Database migrations
```

#### 2.1.2 Code Organization

- **One concept per file.** `server_service.go`, `server_repository.go`, `server_handler.go`
- **Interface first.** Define interfaces in the package that consumes them (Go convention: accept interfaces, return structs).
- **Package naming:** lowercase, single word, no underscores. `registry`, not `server_registry`.
- **File naming:** `snake_case.go` matching the primary type or concept.
- **Test files:** `*_test.go` in the same package for white-box tests; `*_test` package for black-box tests.

#### 2.1.3 Concurrency

- Use `context.Context` as the first parameter of every function that does I/O.
- Context must be propagated, not stored in structs.
- Use `errgroup` for managing groups of goroutines.
- Prefer channels for communication between goroutines; use mutexes only when channels are impractical.
- All goroutines must have a defined lifecycle (start and stop).
- Use `sync.WaitGroup` or `errgroup` to wait for goroutine completion.
- Never use `time.Sleep` for synchronization. Use channels, `sync.Cond`, or tickers.

#### 2.1.4 Error Handling

- Errors are values. Always check errors.
- Never use `panic` in library code. Reserve for truly unrecoverable situations in `main`.
- Use `fmt.Errorf` with `%w` to wrap errors and preserve the chain.
- Define custom error types for domain-specific errors:

```go
type ErrServerNotFound struct {
    ServerID string
}

func (e *ErrServerNotFound) Error() string {
    return fmt.Sprintf("server not found: %s", e.ServerID)
}
```

- Use `errors.Is` and `errors.As` for error inspection. Never compare error strings.
- Log errors at the boundary (handler level), not deep in the call stack, unless adding context.

#### 2.1.5 Logging

- Use `zerolog` for structured JSON logging.
- Log levels: `Debug` (development only), `Info` (normal operations), `Warn` (potential issues), `Error` (actual errors), `Fatal` (unrecoverable, calls os.Exit).
- Every log entry must include correlation ID.
- Log messages should be lowercase, no trailing punctuation.
- Use structured fields, not string interpolation: `log.Info().Str("server_id", id).Msg("server registered")`
- Never log secrets, tokens, passwords, or PII.

#### 2.1.6 Performance

- Pre-allocate slices when size is known: `make([]string, 0, expectedSize)`
- Use `strings.Builder` instead of `+=` for string concatenation in loops.
- Use `sync.Pool` for frequently allocated short-lived objects.
- Avoid allocations in hot paths (use `go test -benchmem` to verify).
- Database queries: always use parameterized queries. Use batch operations for bulk inserts.
- Cache frequently accessed data. Invalidate cache on change via event bus.
- Use connection pooling with sensible defaults.

---

### 2.2 Rust (Narad Agent)

#### 2.2.1 Project Layout

```
narad-agent/
  src/
    main.rs               # Entry point, CLI argument parsing
    agent.rs              # Agent struct and lifecycle
    state.rs              # Agent state machine
    config.rs             # Configuration loading and validation
    ncc_client.rs         # gRPC client to NCC
    heartbeat.rs          # Heartbeat engine
    tunnel/
      mod.rs              # Tunnel manager
      multiplex.rs        # Session multiplexing
      frame.rs            # Frame encoding/decoding
      encryption.rs       # TLS/WireGuard integration
      compression.rs      # Compression layer
      reconnect.rs        # Auto-reconnection
    proxy/
      mod.rs              # Proxy engine
      http.rs             # HTTP proxy
      grpc.rs             # gRPC proxy
      tcp.rs              # Raw TCP proxy
    router.rs             # Local router
    metrics.rs            # Metrics collector
    health.rs             # Health endpoint
    cache.rs              # Local cache
    discovery.rs          # Service discovery
tests/
  integration/            # Integration tests
benches/                  # Benchmarks
```

#### 2.2.2 Code Organization

- Use Rust 2021 edition.
- Modules organized by feature, not by type.
- One primary type per file (plus related helper types).
- `mod.rs` files expose the public API of the module.
- Prefer composition over inheritance (traits, not deep type hierarchies).
- Use `#[derive]` for common traits (Debug, Clone, Serialize, Deserialize) where appropriate.

#### 2.2.3 Error Handling

- Use `thiserror` for library error types.
- Use `anyhow` for application-level error handling (in `main` and high-level orchestration).
- Define domain-specific error enums:

```rust
#[derive(Debug, thiserror::Error)]
pub enum TunnelError {
    #[error("tunnel handshake failed: {0}")]
    HandshakeFailed(String),
    #[error("tunnel timeout after {0:?}")]
    Timeout(Duration),
    #[error("tunnel already exists: {id}")]
    AlreadyExists { id: TunnelId },
}
```

- Never `unwrap()` or `expect()` in production code paths. Use `?` or explicit match.
- Errors should be actionable. Include context (what was being done, relevant IDs).

#### 2.2.4 Async/Await

- Use `tokio` as the async runtime.
- Use `tonic` for gRPC.
- Prefer `tokio::spawn` for concurrent tasks.
- Use `tokio::select!` for racing operations with timeouts.
- Implement graceful shutdown via `tokio::signal` and `CancellationToken`.
- Avoid blocking operations in async contexts. Use `tokio::task::spawn_blocking` for CPU-bound work.

#### 2.2.5 Performance

- Use `Arc` for shared read-only data, `Arc<RwLock<T>>` for shared mutable data.
- Prefer stack allocation over heap allocation.
- Use `bytes::Bytes` for zero-copy byte buffers in hot paths.
- Profile with `cargo flamegraph` and `perf`.
- Benchmark with `criterion`.
- Target: agent binary < 30 MB, memory < 256 MB at idle.

#### 2.2.6 Logging

- Use `tracing` crate with `tracing-subscriber` for structured JSON output.
- Log levels: `TRACE` (very verbose), `DEBUG` (development), `INFO` (normal), `WARN` (potential issues), `ERROR` (errors).
- Use spans for operation context:

```rust
#[tracing::instrument(skip(ctx), fields(agent_id = %ctx.agent_id))]
async fn register_agent(ctx: &Context) -> Result<Registration, Error> {
    // ...
}
```

- Correlation IDs propagated via span fields.

---

### 2.3 TypeScript / React (Dashboard)

#### 2.3.1 Project Layout

```
dashboard/
  src/
    components/           # Shared/reusable components
      ui/                 # Base UI (Button, Input, Modal, etc.)
      layout/             # Layout components (Sidebar, Header, etc.)
      charts/             # Chart components
      forms/              # Form components
    features/             # Feature-specific components
      servers/            # Server registry pages
      software/           # Software registry pages
      apis/               # API registry pages
      connections/        # Connection manager pages
      monitoring/         # Monitoring pages
      alerts/             # Alert pages
      rca/                # RCA pages
      docs/               # Documentation pages
      ai/                 # AI assistant
      admin/              # Admin pages
    hooks/                # Custom React hooks
    services/             # API client services
    store/                # State management (Zustand or Redux Toolkit)
    types/                # TypeScript type definitions
    utils/                # Utility functions
    styles/               # Global styles, theme
    pages/                # Next.js pages or React Router routes
```

#### 2.3.2 Code Organization

- **Component file:** One component per file. Named export for the component.
- **Co-locate:** Styles, tests, and types co-located with the component they belong to.
- **Barrel exports:** `index.ts` files in directories re-export public API.
- **Feature folders:** Each major feature gets its own folder with `components/`, `hooks/`, `services/`, `types/`.

#### 2.3.3 TypeScript Strictness

- `strict: true` in `tsconfig.json`.
- No `any` types without explicit justification and `// eslint-disable-next-line` comment.
- Use `unknown` instead of `any` when type is truly unknown.
- Prefer `interface` for object types, `type` for unions and intersections.
- Use `readonly` modifier for immutable properties.
- Use `as const` for literal types.
- Exhaustive switch statements with `never` type for discriminated unions.

#### 2.3.4 React Best Practices

- Functional components only. No class components.
- Use hooks for state and side effects. Custom hooks for reusable logic.
- Keep components small (< 200 lines). Extract sub-components and hooks.
- Memoize expensive computations with `useMemo`. Memoize callbacks with `useCallback` only when passed to memoized children.
- Use `React.memo` for pure components that re-render often with same props.
- Avoid prop drilling. Use context for truly global state; Zustand/Redux for complex state.
- Error boundaries at feature boundaries. Catch and display user-friendly errors.
- Use `Suspense` for code-splitting and data loading boundaries.

#### 2.3.5 State Management

- **Server state:** React Query (TanStack Query) for all API data. Handles caching, refetching, optimistic updates.
- **Client state:** Zustand for global client state (UI state, user preferences, selections). Avoid Redux unless complex middleware chains are required.
- **Form state:** React Hook Form with Zod validation schemas.
- **URL state:** Use URL search params for shareable filters and pagination.

---

## 3. Linting Rules

### 3.1 Go Linting (golangci-lint)

```yaml
# .golangci.yml
linters:
  enable:
    - errcheck
    - gosimple
    - govet
    - ineffassign
    - staticcheck
    - unused
    - bodyclose
    - contextcheck
    - dupl
    - errname
    - exportloopref
    - gocognit
    - gocritic
    - gofmt
    - goimports
    - gosec
    - nilerr
    - noctx
    - prealloc
    - revive
    - unconvert
    - unparam
    - wastedassign
    - whitespace

linters-settings:
  gocognit:
    min-complexity: 15
  dupl:
    threshold: 100
  gosec:
    excludes:
      - G104  # Audit errors in defer (handled by errcheck)

issues:
  max-issues-per-linter: 0
  max-same-issues: 0
  exclude-generated: strict
```

### 3.2 Rust Linting (clippy)

```toml
# clippy.toml or Cargo.toml [lints.clippy]
cognitive-complexity-threshold = 25
too-many-arguments-threshold = 8

[lints.clippy]
# Warn on all clippy lints by default
all = "warn"
# Allow specific lints
needless_range_loop = "allow"

[lints.rust]
unsafe_code = "deny"
missing_docs = "warn"
```

### 3.3 TypeScript/React Linting (ESLint)

```json
{
  "extends": [
    "eslint:recommended",
    "plugin:@typescript-eslint/recommended",
    "plugin:@typescript-eslint/strict",
    "plugin:react/recommended",
    "plugin:react-hooks/recommended",
    "plugin:jsx-a11y/recommended",
    "prettier"
  ],
  "rules": {
    "@typescript-eslint/no-explicit-any": "error",
    "@typescript-eslint/explicit-function-return-type": "warn",
    "@typescript-eslint/no-unused-vars": ["error", { "argsIgnorePattern": "^_" }],
    "react/jsx-no-bind": "warn",
    "react/no-unused-prop-types": "error",
    "import/order": ["error", { "groups": ["builtin", "external", "internal", "parent", "sibling"] }]
  }
}
```

---

## 4. Code Complexity Limits

| Metric | Go | Rust | TypeScript | Tool |
|---|---|---|---|---|
| Cyclomatic Complexity | ≤ 15 | ≤ 15 | ≤ 15 | gocognit, clippy, ESLint complexity |
| Cognitive Complexity | ≤ 15 | ≤ 25 | ≤ 15 | SonarQube, clippy |
| Function Length | ≤ 80 lines | ≤ 100 lines | ≤ 80 lines | Manual review |
| File Length | ≤ 500 lines | ≤ 500 lines | ≤ 400 lines | Manual review |
| Parameters per Function | ≤ 5 | ≤ 8 | ≤ 5 | linter |
| Nesting Depth | ≤ 4 | ≤ 4 | ≤ 4 | linter |
| Return Statements | ≤ 4 per function | ≤ 4 per function | ≤ 4 per function | Manual review |

**Exceptions:** Generated code, test files, and `main()` functions may exceed these limits with justification. Exceptions must be documented in the code.

---

## 5. Test Coverage Requirements

### 5.1 Coverage Targets

| Module Type | Go | Rust | TypeScript |
|---|---|---|---|
| Core business logic | ≥ 85% | ≥ 85% | N/A (backend only) |
| API handlers | ≥ 80% | ≥ 80% | N/A |
| Service layer | ≥ 80% | ≥ 80% | N/A |
| Data access / Repository | ≥ 75% | ≥ 75% | N/A |
| Middleware / Interceptors | ≥ 85% | ≥ 85% | N/A |
| UI components | N/A | N/A | ≥ 70% |
| UI hooks | N/A | N/A | ≥ 80% |
| UI utilities | N/A | N/A | ≥ 80% |
| Shared utilities | ≥ 70% | ≥ 70% | ≥ 70% |
| Configuration loading | ≥ 60% | ≥ 60% | ≥ 60% |
| Generated code | Excluded | Excluded | Excluded |

### 5.2 Coverage Measurement

- **Go:** `go test -coverprofile=coverage.out ./...` + Codecov or Coveralls
- **Rust:** `cargo llvm-cov --lcov --output-path lcov.info` + Codecov
- **TypeScript:** Jest/Vitest with `--coverage` + Codecov

### 5.3 Coverage Policy

- Coverage is measured per package/module, not just overall.
- PR checks: coverage must not decrease from the baseline on `develop`.
- Packages with coverage below threshold must have a documented plan to improve coverage.
- Critical paths (auth, encryption, routing, health checks) must have 100% branch coverage.

---

## 6. Documentation Requirements in Code

### 6.1 Go Documentation

- Every exported function, type, constant, and variable must have a GoDoc comment.
- Comment format: `// FunctionName does X.` (starts with the name being documented).
- Package comment in `doc.go` or in any file at the top: `// Package registry manages server, software, and API registries.`
- Examples: provide `ExampleFunctionName` functions that appear in GoDoc.

### 6.2 Rust Documentation

- Every public item must have a doc comment (`///` for items, `//!` for modules).
- Use `# Examples` section for non-trivial functions.
- Use `# Errors` section for functions that return `Result`.
- Use `# Panics` section for functions that may panic.
- Use `# Safety` section for unsafe functions.

### 6.3 TypeScript Documentation

- Every exported component, hook, and utility function must have a TSDoc comment.
- Props interfaces documented: `/** Description of the prop */`
- Complex logic explained with inline comments (why, not what).
- React components: document props, behavior, and usage examples.

---

## 7. Security Best Practices in Code

### 7.1 Input Validation

- **All external input must be validated** at the API boundary before processing.
- Use allowlists (validate against known-good values), not denylists.
- Validate: type, length, format, range, and business rules.
- SQL injection prevention: always use parameterized queries. Never concatenate user input into SQL.
- XSS prevention: always encode output in UI. Use React's built-in XSS protection (never `dangerouslySetInnerHTML` without sanitization).

### 7.2 Authentication & Authorization

- Every protected endpoint must verify authentication.
- Every state-changing operation must verify authorization (RBAC check).
- JWT tokens: validate signature, issuer, audience, and expiry on every request.
- Use short-lived access tokens (15 minutes) with refresh tokens (24 hours).
- API keys: store hashed, not plaintext. Compare using constant-time comparison.

### 7.3 Secrets Management

- **Never hardcode secrets** in source code, config files, or environment variables in plaintext.
- Use HashiCorp Vault for secrets at rest and in transit.
- Configuration files reference Vault paths, not actual secrets.
- Rotate secrets on a schedule. Support zero-downtime rotation.
- Logs must never contain secrets, tokens, passwords, or PII.

### 7.4 Cryptography

- Use standard libraries (Go `crypto/*`, Rust `ring` or `rustls`). Never implement your own crypto.
- TLS 1.3 minimum. Disable TLS 1.2 and earlier.
- Cipher suites: only AEAD ciphers (AES-GCM, ChaCha20-Poly1305).
- Certificates: RSA 2048-bit minimum or ECDSA P-256. SHA-256 for signatures.
- Passwords: bcrypt (cost 12+) or argon2id. Never MD5, SHA-1, or unsalted hashes.
- Random numbers: `crypto/rand` (Go), `rand::rngs::OsRng` (Rust). Never `math/rand`.

### 7.5 Dependency Security

- Pin dependency versions (exact versions, not ranges).
- Regularly update dependencies (monthly dependency review).
- Monitor CVE databases for known vulnerabilities in dependencies.
- Use SBOM (Software Bill of Materials) — generate with Syft or CycloneDX.
- Review dependency licenses for compatibility.

---

## 8. Performance Considerations

### 8.1 General

- **Measure before optimizing.** Use profiling to identify actual bottlenecks.
- **Optimize for the common case.** Hot paths get the most attention.
- **Understand algorithmic complexity.** O(n^2) on large datasets is unacceptable.
- **Cache appropriately.** Cache invalidation is hard; use event-driven invalidation.
- **Batch operations.** Reduce round-trips. Use bulk inserts, batch API calls.

### 8.2 Go-Specific

- Minimize allocations in hot paths. Use `sync.Pool` for frequently allocated objects.
- Pre-allocate slices: `make([]T, 0, capacity)`.
- Use `strings.Builder` instead of `+` in loops.
- Use `io.Copy` / buffered I/O instead of manual Read/Write loops.
- Avoid reflection in hot paths.
- Use pprof to profile CPU and memory.

### 8.3 Rust-Specific

- Use `Arc` for shared ownership; `Rc` for single-threaded only.
- Avoid unnecessary clones. Use references and borrows.
- Use `Cow` (Clone on Write) for data that is usually read but occasionally modified.
- Use `smallvec` or `arrayvec` for small, fixed-size collections.
- Prefer stack allocation. Use `Box` only when heap allocation is truly needed.
- Use `bytes::Bytes` for zero-copy buffer operations.

### 8.4 Frontend-Specific

- Code-split at route boundaries (React.lazy + Suspense).
- Virtualize long lists (react-window or react-virtuoso).
- Debounce search inputs and resize handlers.
- Optimize images (WebP, lazy loading, responsive sizes).
- Minimize bundle size. Use bundle analyzer to identify large dependencies.
- Use Web Workers for CPU-intensive operations.
- Lighthouse performance score target: ≥ 90.

---

## 9. Error Handling Standards

### 9.1 Error Categories

| Category | Description | HTTP Status (if API) | Action |
|---|---|---|---|
| Validation Error | Invalid input | 400 Bad Request | Return field-level errors |
| Authentication Error | Not authenticated | 401 Unauthorized | Return auth error |
| Authorization Error | Not authorized | 403 Forbidden | Return forbidden error |
| Not Found Error | Resource not found | 404 Not Found | Return not found error |
| Conflict Error | Duplicate/resource conflict | 409 Conflict | Return conflict error |
| Rate Limit Error | Too many requests | 429 Too Many Requests | Return retry-after |
| Internal Error | Unexpected server error | 500 Internal Server | Log error, return generic message |

### 9.2 Error Message Guidelines

- Error messages should be **actionable**: tell the user what went wrong and how to fix it.
- Error messages should be **consistent**: same error type, same message format.
- Error messages should be **safe**: never expose internal details, stack traces, or sensitive data to clients.
- Error messages should be **localized** (future consideration; English by default).

### 9.3 Structured Error Response

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Request validation failed",
    "details": [
      {
        "field": "server_name",
        "code": "REQUIRED",
        "message": "Server name is required"
      },
      {
        "field": "port",
        "code": "INVALID_RANGE",
        "message": "Port must be between 1 and 65535"
      }
    ],
    "correlation_id": "abc-123-def"
  }
}
```

---

## 10. Logging Standards

### 10.1 Standard Log Schema

Every log entry must include:

```json
{
  "timestamp": "2026-07-17T10:30:00.000Z",
  "level": "info",
  "logger": "registry.server",
  "message": "server registered successfully",
  "correlation_id": "abc-123-def",
  "agent_id": "agent-001",
  "server_id": "srv-123",
  "trace_id": "trace-456",
  "span_id": "span-789",
  "module": "registry",
  "file": "server_service.go:42"
}
```

### 10.2 Log Level Usage

| Level | When to Use |
|---|---|
| TRACE | Extremely verbose. Function entry/exit, variable values. Dev only. |
| DEBUG | Diagnostic information. Dev/test environments. |
| INFO | Normal operations. Server started, connection established, API called. |
| WARN | Potential issues. Retry, degraded performance, approaching limits. |
| ERROR | Actual errors. Failed operation, timeout, unexpected state. |
| FATAL | Unrecoverable. Process exits. Only in main/init. |

### 10.3 Rules

- Always use structured logging (JSON format). No plain-text logs.
- Every log entry must have a correlation ID.
- Log at the appropriate level. Don't log errors as info, don't log debug in production.
- One log entry per event. Don't split a single event across multiple log lines.
- Never log secrets, tokens, passwords, API keys, or PII.
- Use rate limiting for high-frequency log events (e.g., per-second heartbeat logs at DEBUG only).

---

## 11. API Design Standards

See also: `07_APIs/APIStandards.md` for complete REST, gRPC, and WebSocket API standards.

### 11.1 Quick Reference

- **URL structure:** `/api/v{major}/resource` (e.g., `/api/v1/servers`)
- **HTTP methods:** GET (read), POST (create), PUT (replace), PATCH (partial update), DELETE (remove)
- **Status codes:** 200 (OK), 201 (Created), 204 (No Content), 400 (Bad Request), 401 (Unauthorized), 403 (Forbidden), 404 (Not Found), 409 (Conflict), 422 (Unprocessable), 429 (Rate Limited), 500 (Internal Server Error)
- **Response format:** Always JSON. Always wrap in `{ "data": ... }` for success, `{ "error": ... }` for errors.
- **Pagination:** Cursor-based (`?cursor=&limit=50`) for large collections. Offset-based (`?offset=0&limit=50`) for smaller collections.
- **Versioning:** URL-based (`/v1/`, `/v2/`). Backward compatible within a major version.

---

## 12. Database Query Standards

### 12.1 General Rules

- Always use parameterized queries. Never concatenate strings to build SQL.
- Use an ORM for simple CRUD (GORM for Go, Diesel or SeaORM for Rust — if applicable).
- Use raw SQL with parameterized queries for complex queries.
- Every query must have a timeout (use context).
- Use `EXPLAIN ANALYZE` on all new queries against production-sized data.
- Implement read/write split: writes to primary, reads to replica.

### 12.2 Indexing

- Every foreign key must have an index.
- Every column used in WHERE, JOIN, or ORDER BY must be indexed (if selective enough).
- Use composite indexes for queries with multiple conditions. Order columns by selectivity (most selective first).
- Monitor index usage. Remove unused indexes.
- Use partial indexes for queries that filter on a condition (e.g., `WHERE deleted_at IS NULL`).

### 12.3 Migration Rules

- Every migration must be reversible (provide a down migration).
- Test up and down migrations on a copy of production data.
- Never modify an existing migration. Create a new migration.
- Avoid long-running migrations on large tables (use online schema change tools if needed).
- Document the purpose and impact of each migration.

### 12.4 Query Patterns

- Avoid SELECT *. Select only needed columns.
- Avoid N+1 queries. Use JOINs or batch loads.
- Use LIMIT and pagination for all list queries.
- Use transactions for multi-statement operations that must be atomic.
- Use `FOR UPDATE` for read-then-write patterns to prevent race conditions.
- Consider eventual consistency for non-critical data.
