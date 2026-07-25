# Coding Standards - Narad Platform

**Project:** Narad – Universal Connectivity & Communication Platform
**Version:** 1.0
**Document Type:** Standards & Guidelines
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

## 1. Overview

This document defines the coding standards for all Narad components. Every contributor must follow these standards. Automated tooling enforces what can be enforced; code review enforces the rest.

### Components and Languages

| Component | Language | Framework |
|---|---|---|
| Narad Control Center (NCC) | Go 1.22+ | Standard library + selected packages |
| Narad Agent | Rust 1.78+ | tokio, tonic |
| Narad Dashboard | TypeScript 5.x | React 18+, Vite |
| Protobuf Definitions | Protocol Buffers 3 | buf |
| Infrastructure Scripts | Python 3.11+, Bash | Standard library |
| Database | PostgreSQL 15+ | SQL |

---

## 2. Go Coding Standards

### 2.1 Effective Go

All Go code must follow [Effective Go](https://go.dev/doc/effective_go) and the [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).

### 2.2 Project Structure

```
cmd/              # Main applications
  ncc/            # NCC server binary
  ncc-cli/        # CLI management tool
internal/         # Private application code (not importable externally)
  auth/
  config/
  registry/
  connection/
  routing/
  monitoring/
  alerting/
  rca/
  docs/
  ai/
  security/
pkg/              # Public library code (importable)
  api/
  middleware/
  logging/
  metrics/
  db/
  cache/
  events/
api/
  proto/          # Protobuf definitions
  openapi/        # OpenAPI specs
configs/          # Configuration files
scripts/          # Build and utility scripts
migrations/       # Database migration files
```

### 2.3 Naming Conventions

| Element | Convention | Example |
|---|---|---|
| Package | lowercase, single word, no underscores | `registry`, `routing` |
| File | snake_case | `server_service.go` |
| Interface | PascalCase, single-method interfaces end in -er | `ServerRepository`, `Reader` |
| Struct | PascalCase | `ServerRegistry`, `ConnectionConfig` |
| Function/Method | PascalCase (exported), camelCase (unexported) | `RegisterServer`, `validateInput` |
| Variable | camelCase | `serverID`, `maxRetries` |
| Constant | PascalCase or camelCase (NOT UPPER_CASE) | `DefaultTimeout`, `maxConnections` |
| Acronyms | All caps or all lower; be consistent | `HTTPServer` or `httpServer`, NOT `HttpServer` |
| Error variables | `err` prefix or `Err` prefix for sentinel errors | `err`, `ErrNotFound` |
| Test functions | `Test` + PascalCase | `TestRegisterServer` |
| Benchmark functions | `Benchmark` + PascalCase | `BenchmarkRouteResolution` |

### 2.4 Import Organization

```go
import (
    // Standard library
    "context"
    "fmt"
    "time"

    // Third-party packages
    "github.com/google/uuid"
    "github.com/rs/zerolog"

    // Internal packages
    "github.com/algoiq/narad/internal/config"
    "github.com/algoiq/narad/pkg/logging"
)
```

Organize in groups: stdlib, third-party, internal. Separate groups with blank lines. Use `goimports` to automate.

### 2.5 Error Handling Patterns

```go
// Always check errors
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doing something: %w", err)
}

// Sentinel errors
var ErrServerNotFound = errors.New("server not found")

// Custom error types
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on field %s: %s", e.Field, e.Message)
}

// Error wrapping with context
if err := service.Register(ctx, server); err != nil {
    log.Error().Err(err).Str("server_id", server.ID).Msg("failed to register server")
    return fmt.Errorf("registering server %s: %w", server.ID, err)
}
```

### 2.6 Concurrency Patterns

```go
// Context propagation
func (s *ServerService) ProcessServer(ctx context.Context, id string) error {
    // ctx is the first parameter
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    // ...
}

// errgroup for multiple goroutines
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error {
    return s.fetchMetrics(ctx)
})
g.Go(func() error {
    return s.fetchLogs(ctx)
})
if err := g.Wait(); err != nil {
    // handle error
}

// Graceful shutdown
sigCh := make(chan os.Signal, 1)
signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
<-sigCh

shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
server.Shutdown(shutdownCtx)
```

### 2.7 Performance

- Pre-allocate slices with known capacity: `ids := make([]string, 0, len(servers))`
- Use `strings.Builder` for string building in loops
- Use `sync.Pool` for frequently allocated objects
- Profile before optimizing: `go test -bench=. -benchmem -cpuprofile=cpu.out`
- Avoid allocations in hot paths

---

## 3. TypeScript / React Coding Standards

### 3.1 Project Structure

```
src/
  components/        # Shared UI components
    ui/              # Base UI primitives (Button, Input, etc.)
    layout/          # Layout components
    charts/          # Chart wrappers
    forms/           # Form components
  features/          # Feature-specific modules
    servers/         # Server registry feature
    software/        # Software registry feature
    apis/            # API registry feature
    connections/     # Connection manager feature
    monitoring/      # Monitoring feature
    alerts/          # Alert feature
    rca/             # RCA feature
    docs/            # Documentation feature
    ai/              # AI assistant feature
    admin/           # Admin feature
  hooks/             # Shared custom hooks
  services/          # API client services
  store/             # State management
  types/             # Shared type definitions
  utils/             # Utility functions
  styles/            # Global styles
```

### 3.2 Naming Conventions

| Element | Convention | Example |
|---|---|---|
| Component files | PascalCase.tsx | `ServerList.tsx` |
| Hook files | camelCase.ts, use prefix | `useServers.ts` |
| Utility files | camelCase.ts | `formatDate.ts` |
| Type files | camelCase.ts or types.ts | `server.ts`, `types.ts` |
| Component name | PascalCase | `ServerList`, `HealthGauge` |
| Hook name | camelCase, starts with `use` | `useServers`, `useWebSocket` |
| Function | camelCase | `fetchServers`, `formatBytes` |
| Variable | camelCase | `serverCount`, `isLoading` |
| Constant | UPPER_SNAKE_CASE | `MAX_RETRY_COUNT`, `API_BASE_URL` |
| Type/Interface | PascalCase | `Server`, `ConnectionConfig` |
| Enum members | UPPER_SNAKE_CASE | `ServerStatus.ONLINE` |
| Props type | ComponentName + Props | `ServerListProps` |
| CSS class | kebab-case (BEM optional) | `.server-list__item--active` |

### 3.3 Import Organization

```typescript
// External libraries
import React, { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Table, Button } from 'antd';

// Internal modules
import { ServerService } from '@/services/server.service';
import { useWebSocket } from '@/hooks/useWebSocket';
import { ServerStatusBadge } from '@/components/ui/ServerStatusBadge';

// Types
import type { Server, ServerListParams } from '@/types/server';

// Styles
import styles from './ServerList.module.css';
```

Use `@/` path alias for `src/`. Group imports: external libs → internal modules → types → styles.

### 3.4 Component Patterns

```typescript
import React from 'react';
import type { FC } from 'react';

interface ServerCardProps {
  server: Server;
  onSelect?: (id: string) => void;
  className?: string;
}

export const ServerCard: FC<ServerCardProps> = ({
  server,
  onSelect,
  className,
}) => {
  return (
    <div className={className}>
      <h3>{server.server_name}</h3>
      <ServerStatusBadge status={server.status} />
    </div>
  );
};
```

- Functional components with hooks only.
- Props defined as interface, co-located with component.
- Default export for page components; named export for shared components.
- Keep components under 200 lines. Extract sub-components and hooks.

### 3.5 State Management Patterns

```typescript
// Server state: use TanStack Query
const { data, isLoading, error } = useQuery({
  queryKey: ['servers', params],
  queryFn: () => ServerService.list(params),
});

// Client state: use Zustand
import { create } from 'zustand';

interface UIStore {
  sidebarOpen: boolean;
  toggleSidebar: () => void;
}

export const useUIStore = create<UIStore>((set) => ({
  sidebarOpen: true,
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
}));

// Form state: use React Hook Form + Zod
import { useForm } from 'react-hook-form';
import { z } from 'zod';

const serverSchema = z.object({
  server_name: z.string().min(1, 'Server name is required'),
  environment: z.enum(['production', 'staging', 'uat', 'development']),
  port: z.number().int().min(1).max(65535),
});

type ServerForm = z.infer<typeof serverSchema>;

const { register, handleSubmit, formState: { errors } } = useForm<ServerForm>({
  resolver: zodResolver(serverSchema),
});
```

---

## 4. Rust Coding Standards

### 4.1 Project Structure

```
narad-agent/
  src/
    main.rs
    lib.rs
    config.rs
    agent.rs
    state.rs
    ncc_client.rs
    heartbeat.rs
    tunnel/
      mod.rs
      manager.rs
      frame.rs
      multiplex.rs
      encryption.rs
      compression.rs
    proxy/
      mod.rs
      http.rs
      grpc.rs
      tcp.rs
    router.rs
    cache.rs
    metrics.rs
    health.rs
    discovery.rs
  tests/
    integration/
  benches/
```

### 4.2 Naming Conventions

| Element | Convention | Example |
|---|---|---|
| Crate | snake_case | `narad_agent` |
| Module | snake_case | `tunnel`, `heartbeat` |
| Type / Struct | PascalCase (CamelCase) | `TunnelManager`, `AgentConfig` |
| Trait | PascalCase | `TunnelHandler`, `HealthCheck` |
| Enum | PascalCase | `AgentState`, `FrameType` |
| Enum Variant | PascalCase | `AgentState::Ready` |
| Function | snake_case | `register_agent`, `send_heartbeat` |
| Method | snake_case | `tunnel.send_frame()` |
| Variable | snake_case | `agent_id`, `max_retries` |
| Constant | UPPER_SNAKE_CASE | `MAX_TUNNELS`, `DEFAULT_TIMEOUT` |
| Static | UPPER_SNAKE_CASE | `static CONFIG_PATH: &str = ...` |
| Macro | snake_case! | `log_error!` |
| Lifetime | short lowercase | `'a`, `'de`, `'ctx` |

### 4.3 Import Organization

```rust
// Standard library
use std::collections::HashMap;
use std::sync::Arc;
use std::time::Duration;

// External crates
use anyhow::{Context, Result};
use tokio::sync::RwLock;
use tonic::transport::Channel;
use tracing::{debug, error, info, instrument};

// Internal modules
use crate::config::AgentConfig;
use crate::tunnel::TunnelManager;
use crate::metrics::MetricsCollector;
```

### 4.4 Error Handling Patterns

```rust
use thiserror::Error;

#[derive(Debug, Error)]
pub enum AgentError {
    #[error("configuration error: {0}")]
    Config(String),

    #[error("registration failed: {0}")]
    RegistrationFailed(String),

    #[error("tunnel error for peer {peer_id}: {message}")]
    TunnelError { peer_id: String, message: String },

    #[error("heartbeat timeout after {0:?}")]
    HeartbeatTimeout(Duration),

    #[error(transparent)]
    Io(#[from] std::io::Error),

    #[error(transparent)]
    Tls(#[from] rustls::Error),
}

// Usage
pub async fn register(ctx: &Context) -> Result<Registration, AgentError> {
    let response = ctx.ncc_client.register(req).await
        .map_err(|e| AgentError::RegistrationFailed(e.to_string()))?;
    Ok(response.into_inner())
}
```

### 4.5 Async Patterns

```rust
use tokio::select;
use tokio::signal;
use tokio::time::{interval, timeout};
use tokio_util::sync::CancellationToken;

async fn run_heartbeat_loop(
    ctx: Arc<Context>,
    cancel: CancellationToken,
) {
    let mut ticker = interval(Duration::from_millis(250));

    loop {
        select! {
            _ = cancel.cancelled() => {
                info!("Heartbeat loop cancelled");
                break;
            }
            _ = ticker.tick() => {
                if let Err(e) = send_heartbeat(&ctx).await {
                    warn!("Heartbeat failed: {}", e);
                }
            }
        }
    }
}
```

---

## 5. Project Structure Conventions

### 5.1 Monorepo Layout

```
narad/
  cmd/                    # Go binaries
  internal/               # Go private packages
  pkg/                    # Go public packages
  api/
    proto/                # Protobuf definitions
    openapi/              # OpenAPI specs
  agent/                  # Rust agent workspace
    narad-agent/          # Agent binary crate
    narad-proto/          # Protobuf compilation crate
    narad-tunnel/         # Tunnel library crate
    narad-crypto/         # Crypto library crate
  dashboard/              # TypeScript/React frontend
  configs/                # Configuration templates
  scripts/                # Build, deploy, utility scripts
  migrations/             # Database migrations
  deployments/            # Kubernetes/Helm deployment files
  docs/                   # Documentation source
  tests/                  # Cross-service integration/E2E tests
  tools/                  # Development and build tools
```

### 5.2 File Naming

- Go: `snake_case.go` matching primary type or concept
- Rust: `snake_case.rs` matching module name
- TypeScript/React: `PascalCase.tsx` for components, `camelCase.ts` for everything else
- SQL migrations: `NNNNNN_description.up.sql` and `NNNNNN_description.down.sql`
- Config files: `config.{env}.yaml` or `config.{env}.json`
- Docker files: `Dockerfile.{component}` or `{component}.dockerfile`

---

## 6. Git Workflow

### 6.1 Branch Strategy

```
main                # Production-ready code
  └── develop       # Integration branch
       ├── feature/*   # Feature branches
       ├── fix/*       # Bug fix branches
       ├── chore/*     # Maintenance, refactoring
       ├── docs/*      # Documentation changes
       └── release/*   # Release preparation
```

### 6.2 Branch Naming

| Type | Pattern | Example |
|---|---|---|
| Feature | `feature/{short-description}` | `feature/server-registry` |
| Bug Fix | `fix/{ticket-id}-{short-desc}` | `fix/NAR-123-connection-timeout` |
| Hotfix | `hotfix/{short-description}` | `hotfix/cert-expiry-panic` |
| Chore | `chore/{short-description}` | `chore/update-dependencies` |
| Release | `release/{version}` | `release/1.2.0` |
| Docs | `docs/{short-description}` | `docs/api-standards-update` |

Branch names: lowercase, hyphen-separated, max 50 characters.

### 6.3 Commit Messages

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer(s)]
```

**Types:**
- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation only
- `style:` Formatting, whitespace (not code change)
- `refactor:` Code change that neither fixes bug nor adds feature
- `perf:` Performance improvement
- `test:` Adding or updating tests
- `chore:` Build process, tooling, dependencies
- `ci:` CI/CD changes
- `security:` Security-related changes

**Scopes (where applicable):**
`ncc`, `agent`, `dashboard`, `proto`, `db`, `config`, `docs`, `ci`, `deps`

**Examples:**
```
feat(ncc): add server registration gRPC endpoint

Implements the RegisterServer RPC with input validation and Vault
integration for initial cert issuance.

Closes NAR-456
```

```
fix(agent): prevent panic on tunnel reconnection timeout

The reconnect future was not being cancelled on agent shutdown,
causing a panic when the timer fired after the tunnel manager was dropped.

Fixes NAR-789
```

### 6.4 Pull Request Process

1. Create branch from `develop`
2. Make changes with conventional commits
3. Push branch and create PR
4. CI must pass (lint, test, build, security scan)
5. At least one peer review (see `SprintingRules.md` for review requirements)
6. Squash merge to `develop` with conventional commit message
7. Delete feature branch after merge

### 6.5 Release Process

1. Create `release/{version}` from `develop`
2. Bump version numbers in all relevant files
3. Update CHANGELOG.md
4. Final testing and bug fixes on release branch
5. Merge release branch to `main` (no squash — preserve history)
6. Tag `main` with version: `v1.2.0`
7. Merge `main` back to `develop` (to sync release fixes)
8. CI builds and deploys from tag

---

## 7. Code Review Checklist

See `SprintingRules.md` Section 7 for the full code review process. Quick reference:

### 7.1 What to Check

- [ ] Functionality: Code does what it claims. Edge cases handled.
- [ ] Security: Input validated. Auth checks present. No exposed secrets.
- [ ] Performance: No N+1 queries. Reasonable allocations. Efficient algorithms.
- [ ] Testing: Tests exist. Tests are meaningful. Coverage does not decrease.
- [ ] Maintainability: Code is readable. Complexity within limits. Naming clear.
- [ ] Observability: Logging at right levels. Metrics defined. Tracing propagated.
- [ ] API Design: Follows `APIStandards.md`. Consistent patterns.
- [ ] Database: Parameterized queries. Indexes adequate. Migration reversible.
- [ ] Concurrency: Race condition free. Proper synchronization. No deadlocks.

### 7.2 Review Etiquette

- Be respectful and constructive
- Be specific: explain why, not just what
- Review within 4 business hours (1 hour for critical fixes)
- Focus on logic, design, security, correctness (not style — linters handle that)

---

## 8. Performance Guidelines

### 8.1 General Principles

1. **Measure, don't guess:** Profile before optimizing.
2. **Optimize the hot path:** 80/20 rule — optimize the 20% of code that runs 80% of the time.
3. **Don't sacrifice readability for micro-optimizations:** Unless proven necessary by profiling.
4. **Choose the right data structure:** Map for lookups, slice for iteration, heap for priority queue.
5. **Cache at the right level:** Memory > Redis > Database. Invalidate on change.

### 8.2 Go-Specific

- Pre-allocate slices and maps with known capacity
- Use `sync.Pool` for recycled objects in high-throughput paths
- Avoid `reflect` and `interface{}` in hot paths
- Use `io.Copy` for efficient I/O
- Benchmark with `go test -bench=. -benchmem`

### 8.3 Rust-Specific

- Use `Arc` for shared data, avoid deep clones
- Use `Cow` for optionally-owned data
- Avoid unnecessary allocations: prefer stack over heap
- Use `bytes::Bytes` for zero-copy buffer operations
- Benchmark with `criterion`

### 8.4 Frontend-Specific

- Code-split at route boundaries: `React.lazy(() => import('./Page'))`
- Virtualize long lists: `react-window`, `react-virtuoso`
- Memoize expensive computations: `useMemo`
- Debounce rapid events: search input, window resize
- Optimize bundle: use `webpack-bundle-analyzer` or `rollup-plugin-visualizer`
- Lighthouse performance score: target ≥ 90

### 8.5 Database

- Use `EXPLAIN ANALYZE` on all queries against production-sized data
- Add indexes for all query WHERE/JOIN/ORDER BY columns
- Use connection pooling: min 10, max 100 connections
- Batch operations: use multi-row INSERT, not individual INSERT per row
- Use read replicas for read-heavy workloads

---

## 9. Security Guidelines

### 9.1 Input Validation

- Validate all input at the API boundary
- Use allowlists, not denylists
- Validate: type, length, format, range, business rules
- Sanitize output in UI: never use `dangerouslySetInnerHTML` without DOMPurify

### 9.2 Authentication & Authorization

- Every protected endpoint must verify authentication
- Every mutation must check authorization (RBAC)
- Use short-lived access tokens (15 min) + refresh tokens (24h)
- Store password hashes with bcrypt (cost 12+) or argon2id
- API keys stored as HMAC-SHA256 hash, not plaintext

### 9.3 Secrets

- **Never hardcode secrets** in source code, config, or env vars
- Use HashiCorp Vault for all secrets
- Config files reference Vault paths: `db_password: vault://secret/narad/db#password`
- Rotate secrets on schedule
- Logs must never contain secrets, tokens, or PII

### 9.4 Cryptography

- Use standard libraries: Go `crypto/*`, Rust `ring`/`rustls`
- Never implement custom cryptography
- TLS 1.3 minimum; disable older versions
- Certificates: RSA 2048-bit minimum or ECDSA P-256
- Random numbers: `crypto/rand` (Go), `OsRng` (Rust)

### 9.5 Dependencies

- Pin exact versions
- Monitor for CVEs (Dependabot, Renovate, Snyk)
- Review licenses for compatibility
- Generate SBOM for every release

---

## 10. Testing Patterns

### 10.1 Unit Testing

**Go:**
```go
func TestRegisterServer(t *testing.T) {
    tests := []struct {
        name    string
        input   RegisterServerRequest
        wantErr bool
        errCode string
    }{
        {"valid server", validRequest, false, ""},
        {"missing name", requestMissingName, true, "VALIDATION_ERROR"},
        {"invalid environment", requestInvalidEnv, true, "INVALID_FIELD_VALUE"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            svc := NewService(mockRepo)
            _, err := svc.Register(context.Background(), tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

**Rust:**
```rust
#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn test_register_agent_success() {
        let mut mock = MockNccClient::new();
        mock.expect_register_agent()
            .returning(|_| Ok(RegisterResponse::default()));

        let result = register_agent(&mock, &valid_config()).await;
        assert!(result.is_ok());
    }

    #[tokio::test]
    async fn test_register_agent_invalid_cert() {
        let mut mock = MockNccClient::new();
        mock.expect_register_agent()
            .returning(|_| Err(Status::unauthenticated("invalid cert")));

        let result = register_agent(&mock, &config_with_invalid_cert()).await;
        assert!(result.is_err());
    }
}
```

**TypeScript:**
```typescript
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ServerList } from './ServerList';

describe('ServerList', () => {
  it('renders server list when data loads', async () => {
    render(<ServerList />);
    await waitFor(() => {
      expect(screen.getByText('prod-app-01')).toBeInTheDocument();
    });
  });

  it('shows error state when API fails', async () => {
    server.use(
      http.get('/api/v1/servers', () => {
        return HttpResponse.json(
          { error: { code: 'INTERNAL_ERROR', message: 'Server error' } },
          { status: 500 }
        );
      })
    );

    render(<ServerList />);
    await waitFor(() => {
      expect(screen.getByText(/error loading servers/i)).toBeInTheDocument();
    });
  });
});
```

### 10.2 Table-Driven Tests (Go preferred pattern)

- Use table-driven tests for functions with multiple input/output scenarios.
- Name each test case descriptively.
- Use `t.Run()` for sub-tests (enables parallel execution and granular reporting).

### 10.3 Property-Based Testing

- Go: `gopter` or `rapid`
- Rust: `proptest`
- TypeScript: `fast-check`

Use property-based testing for:
- Parsers and serializers (roundtrip: encode → decode == original)
- Validators (any valid input should pass; any invalid input should fail)
- Mathematical operations (commutative, associative properties)

### 10.4 Integration Testing

```go
func TestServerAPI_Integration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer db.Close()

    // Setup service with real dependencies
    repo := postgres.NewServerRepository(db)
    svc := server.NewService(repo)
    handler := server.NewHandler(svc)

    // Test via HTTP
    router := setupRouter(handler)
    w := httptest.NewRecorder()
    req := httptest.NewRequest("POST", "/api/v1/servers", jsonBody)
    router.ServeHTTP(w, req)

    assert.Equal(t, 201, w.Code)
    var resp ServerResponse
    json.Unmarshal(w.Body.Bytes(), &resp)
    assert.NotEmpty(t, resp.Data.ID)
}
```

---

## 11. Documentation in Code

### 11.1 Go (GoDoc)

```go
// Package registry manages server, software, and API registries
// within the Narad Control Center.
package registry

// ServerRegistry maintains the inventory of all registered servers
// and provides methods for CRUD operations, health tracking, and
// relationship management.
type ServerRegistry struct {
    repo ServerRepository
    bus  EventBus
}

// Register creates a new server entry in the registry.
// It validates the input, generates a server ID, publishes a
// ServerRegistered event, and returns the created server.
//
// Returns ErrServerAlreadyExists if a server with the same unique
// identifier already exists in the same environment.
func (r *ServerRegistry) Register(ctx context.Context, input RegisterInput) (*Server, error) {
    // ...
}
```

### 11.2 Rust (RustDoc)

```rust
/// Manages the lifecycle of tunnels between Narad agents.
///
/// The `TunnelManager` handles:
/// - Establishing new tunnels to peer agents
/// - Accepting incoming tunnel connections
/// - Monitoring tunnel health and triggering reconnection
/// - Graceful shutdown of all active tunnels
///
/// # Examples
///
/// ```no_run
/// let manager = TunnelManager::new(config, cert_provider).await?;
/// manager.start().await?;
/// ```
pub struct TunnelManager { ... }

/// Opens a new tunnel to the specified peer agent.
///
/// # Errors
///
/// Returns `TunnelError::HandshakeFailed` if the TLS handshake fails.
/// Returns `TunnelError::AuthenticationFailed` if the peer's certificate is not trusted.
/// Returns `TunnelError::Timeout` if the peer does not respond within the configured timeout.
pub async fn open_tunnel(&self, peer: &PeerInfo) -> Result<TunnelHandle, TunnelError> {
    // ...
}
```

### 11.3 TypeScript (TSDoc)

```typescript
/**
 * Displays a paginated, filterable, and sortable list of registered servers.
 *
 * Features:
 * - Server-side pagination with configurable page size
 * - Filtering by environment, status, and tags
 * - Sorting by any column
 * - Quick actions: view details, edit, delete
 * - Real-time status updates via WebSocket
 *
 * @example
 * ```tsx
 * <ServerList
 *   onSelect={(server) => navigate(`/servers/${server.id}`)}
 *   defaultPageSize={25}
 * />
 * ```
 */
export const ServerList: FC<ServerListProps> = ({ onSelect, defaultPageSize = 50 }) => {
  // ...
};
```

---

## 12. Tooling Reference

| Purpose | Go | Rust | TypeScript |
|---|---|---|---|
| Formatting | `gofmt` / `goimports` | `rustfmt` | `prettier` |
| Linting | `golangci-lint` | `clippy` | `eslint` |
| Testing | `go test` | `cargo test` | `vitest` / `jest` |
| Coverage | `go test -cover` | `cargo llvm-cov` | `vitest --coverage` |
| Profiling | `pprof` | `perf` / `flamegraph` | Chrome DevTools |
| Benchmarking | `go test -bench` | `criterion` | N/A (use k6 for e2e) |
| Security Scan | `gosec` | `cargo-audit` | `npm audit` / `snyk` |
| Dependency Check | `go mod tidy` | `cargo update --dry-run` | `npm outdated` |
| Build | `go build` | `cargo build --release` | `vite build` |
| Doc Generation | `go doc` / `pkgsite` | `cargo doc` | `typedoc` |

---

## Appendix: Quick Reference Card

### Go Quick Reference

| Do | Don't |
|---|---|
| Use `context.Context` as first param | Pass contexts in structs |
| Wrap errors with `%w` | Compare error strings |
| Use `errgroup` for goroutine groups | Use `time.Sleep` for synchronization |
| Pre-allocate slices with known capacity | Allocate in tight loops |
| Use structured logging with `zerolog` | Use `fmt.Println` for logging |
| Define interfaces where consumed | Export interfaces from implementation packages |

### Rust Quick Reference

| Do | Don't |
|---|---|
| Use `thiserror` for library errors | `unwrap()` in production code |
| Use `anyhow` for application errors | Panic in library code |
| Use `tracing` crate for logging | Use `println!` for logging |
| Use `Arc<RwLock<T>>` for shared state | Use `unsafe` without strong justification |
| `#[instrument]` for function tracing | Log without correlation context |
| Derive common traits | Manually implement `Clone`, `Debug` |

### TypeScript Quick Reference

| Do | Don't |
|---|---|
| Use functional components with hooks | Use class components |
| Use `strict: true` in tsconfig | Use `any` type |
| Use TanStack Query for server state | Fetch in useEffect without caching |
| Use Zod for runtime validation | Trust API types without validation |
| Code-split at route boundaries | Single large bundle |
| Memoize with `useMemo`/`useCallback` | Premature optimization without measurement |
