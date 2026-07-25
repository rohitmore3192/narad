# Narad Developer Guide

## Table of Contents

1. [Development Environment Setup](#development-environment-setup)
2. [Repository Structure](#repository-structure)
3. [Coding Standards](#coding-standards)
4. [Branch Strategy (Git Flow)](#branch-strategy-git-flow)
5. [Commit Message Conventions](#commit-message-conventions)
6. [How to Add a New Protocol Handler](#how-to-add-a-new-protocol-handler)
7. [How to Add a New Authentication Method](#how-to-add-a-new-authentication-method)
8. [How to Add a New Alert Channel](#how-to-add-a-new-alert-channel)
9. [API Contribution Guidelines](#api-contribution-guidelines)
10. [Testing Requirements](#testing-requirements)
11. [Documentation Requirements](#documentation-requirements)
12. [PR Review Process](#pr-review-process)

---

## Development Environment Setup

### Prerequisites

| Tool | Minimum Version | Purpose |
|---|---|---|
| **Go** | 1.22+ | Backend (NCC) |
| **Rust** | 1.80+ | Agent (Narad Agent) |
| **Node.js** | 20 LTS | Frontend (NCC Web UI) |
| **Docker** | 24+ | Local development dependencies |
| **Docker Compose** | 2.20+ | Multi-container orchestration for dev |
| **Git** | 2.40+ | Version control |
| **Make** | 4.0+ | Build automation |
| **protoc** | 25+ | Protocol buffer compilation |
| **golangci-lint** | 1.55+ | Go linting |
| **pre-commit** | 3.6+ | Pre-commit hooks |

### Initial Setup

```bash
# 1. Clone the repository
git clone git@github.com:narad/narad.git
cd narad

# 2. Install pre-commit hooks
pre-commit install
pre-commit install --hook-type commit-msg

# 3. Set up development dependencies
make dev-setup

# The command above:
# - Starts PostgreSQL and Redis via Docker Compose
# - Installs Go dependencies
# - Installs Node.js dependencies
# - Generates protocol buffer code
# - Creates a development config file

# 4. Verify setup
make check
# Runs: lint, test, build — all should pass
```

### Docker Compose Development Stack

```yaml
# docker-compose.dev.yml
version: "3.8"
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: narad
      POSTGRES_PASSWORD: narad_dev
      POSTGRES_DB: narad_ncc
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

volumes:
  pgdata:
```

### Running NCC Locally

```bash
# Start dependencies
docker compose -f docker-compose.dev.yml up -d

# Run database migrations
go run ./cmd/narad-ncc migrate --direction up

# Start NCC in development mode
go run ./cmd/narad-ncc serve --config dev/ncc.dev.yaml

# NCC will be available at:
# Web UI:  https://localhost:8443
# API:     https://localhost:8443/api/v1
# Metrics: https://localhost:8443/metrics
```

### Running Agent Locally (for testing)

```bash
# Run agent pointing to local NCC
go run ./cmd/narad-agent serve --config dev/agent.dev.yaml

# The dev config pre-configures:
# - NCC host: localhost
# - TLS skip verify: true (dev only)
# - Test token
```

### IDE Configuration

**VS Code recommended extensions:**
- `golang.go`
- `ms-vscode.vscode-typescript-next`
- `zxh404.vscode-proto3`
- `esbenp.prettier-vscode`

**VS Code settings (`.vscode/settings.json`):**
```json
{
  "go.lintTool": "golangci-lint",
  "go.formatTool": "goimports",
  "go.useLanguageServer": true,
  "editor.formatOnSave": true,
  "[go]": {
    "editor.codeActionsOnSave": {
      "source.organizeImports": "explicit"
    }
  }
}
```

---

## Repository Structure

```
narad/
├── cmd/
│   ├── narad-ncc/          # NCC entry point
│   │   └── main.go
│   └── narad-agent/        # Agent entry point
│       └── main.go
├── internal/
│   ├── ncc/                # NCC core logic
│   │   ├── api/            # REST & gRPC API handlers
│   │   ├── auth/           # Authentication & authorization
│   │   ├── db/             # Database layer (migrations, queries)
│   │   ├── license/        # License management
│   │   ├── policy/         # Access policy engine
│   │   └── service/        # Business logic services
│   ├── agent/              # Agent core logic
│   │   ├── tunnel/         # Tunnel establishment & management
│   │   ├── discovery/      # Service discovery
│   │   └── heartbeat/      # Heartbeat & keepalive
│   ├── common/             # Shared code
│   │   ├── crypto/         # TLS, certificate management
│   │   ├── logging/        # Structured logging
│   │   ├── metrics/        # Prometheus metrics
│   │   └── config/         # Configuration parsing
│   └── protocol/           # Protocol handler interface
│       ├── tcp/
│       ├── http/
│       └── grpc/
├── web/                    # NCC Web UI (React/TypeScript)
│   ├── src/
│   │   ├── components/     # Reusable UI components
│   │   ├── pages/          # Page-level components
│   │   ├── hooks/          # Custom React hooks
│   │   ├── api/            # API client
│   │   └── utils/          # Utility functions
│   ├── public/
│   └── package.json
├── proto/                  # Protocol buffer definitions
│   ├── ncc/
│   │   └── v1/
│   └── agent/
│       └── v1/
├── docs/                   # Documentation source
├── dev/                    # Development configs & scripts
├── test/                   # Integration & E2E tests
├── scripts/                # Build & release scripts
├── deployments/            # Kubernetes, Terraform, Ansible
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

### Key Packages

| Package | Responsibility |
|---|---|
| `internal/ncc/api` | HTTP/gRPC handlers, middleware, request validation |
| `internal/ncc/auth` | JWT, LDAP, SAML, OAuth, RBAC |
| `internal/ncc/db` | SQL migrations, query builders, repository pattern |
| `internal/ncc/policy` | Policy evaluation engine (OPA-based) |
| `internal/agent/tunnel` | mTLS tunnel setup, data multiplexing, flow control |
| `internal/agent/discovery` | Port scanning, process detection, platform integrations |
| `internal/common/crypto` | Certificate generation, CSR handling, TLS config |
| `internal/protocol` | Protocol handler interface and implementations |

---

## Coding Standards

### Go

#### Naming

```go
// Package names: lowercase, single word, no underscores
package tunnel

// Exported functions: PascalCase
func EstablishConnection(ctx context.Context, req *ConnectRequest) (*Connection, error) { ... }

// Unexported functions: camelCase
func validateRequest(req *ConnectRequest) error { ... }

// Interfaces: PascalCase, often with "er" suffix for single-method
type TunnelManager interface { ... }
type Dialer interface { ... }

// Acronyms are all uppercase or all lowercase based on case position
var tlsConfig *tls.Config   // not tLSConfig
var apiURL string            // not apiUrl
var NCCEndpoint string       // not NccEndpoint

// Constants: PascalCase (not ALL_CAPS)
const DefaultBufferSize = 65536
```

#### Formatting

- All Go code **must** pass `gofmt` and `goimports`
- Line length: prefer under 120 characters, hard limit 160
- Function length: prefer under 50 lines, hard limit 100
- File length: prefer under 500 lines, hard limit 1000
- One declaration per line for variables and constants

#### Comments

```go
// Package-level comment describing the package's purpose.
// This appears in godoc.
package tunnel

// EstablishConnection creates a new encrypted tunnel between two agents.
// The tunnel is established using mTLS with the agent's certificate.
// Returns a Connection handle and any error that occurred during setup.
func EstablishConnection(ctx context.Context, req *ConnectRequest) (*Connection, error) {
    // ...
}

// DO NOT add inline comments that state the obvious:
// bad:  x := 42 // assign 42 to x

// DO add inline comments for non-obvious logic:
// The keepalive interval is set to 3/4 of the firewall timeout
// to ensure the connection is refreshed before the firewall kills it.
interval := firewallTimeout * 3 / 4
```

#### Error Handling

```go
// Always wrap errors with context
if err != nil {
    return fmt.Errorf("failed to dial agent %s: %w", agentID, err)
}

// Define sentinel errors at package level
var (
    ErrAgentNotFound    = errors.New("agent not found")
    ErrTunnelRefused    = errors.New("tunnel refused by target agent")
    ErrTokenExpired     = errors.New("agent token expired")
)

// Use custom error types for structured error information
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for field %q: %s", e.Field, e.Message)
}
```

#### Context Usage

```go
// All long-running operations MUST accept context.Context as first parameter
func (s *Server) HandleRequest(ctx context.Context, req *Request) (*Response, error) {
    // Respect context cancellation
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    case result := <-s.processAsync(req):
        return result, nil
    }
}

// NEVER use context.Background() outside of main/test
// Use the context from the caller
```

### TypeScript / React

#### Naming

```typescript
// Components: PascalCase
function AgentCard(props: AgentCardProps): JSX.Element { ... }

// Functions: camelCase
function fetchAgents(group: string): Promise<Agent[]> { ... }

// Interfaces/Types: PascalCase
interface AgentConnection { ... }
type ConnectionStatus = 'online' | 'offline' | 'degraded';

// Files: PascalCase for components, camelCase for utilities
// AgentCard.tsx, useAgentList.ts, apiClient.ts

// Hooks: start with "use"
function useAgentStatus(agentId: string) { ... }
```

#### Formatting

- Prettier with default config from `web/.prettierrc`
- ESLint with config from `web/.eslintrc.js`
- Single quotes for strings
- Trailing commas in multiline objects/arrays
- Semicolons required

### General

- **No commented-out code** in committed files
- **No `TODO` comments without a ticket reference**: `// TODO(PROJ-1234): Implement retry`
- **No hardcoded secrets**: use environment variables or config files
- **No `console.log`** in production code paths (use the logging package)
- **No panics** in library code (return errors)

---

## Branch Strategy (Git Flow)

### Branches

| Branch | Purpose | Protected? |
|---|---|---|
| `main` | Production-ready code. Deployable at any time. | Yes (requires PR + review + CI pass) |
| `develop` | Integration branch for features. | Yes (requires PR + review + CI pass) |
| `feature/*` | New features and non-urgent bug fixes. | No |
| `bugfix/*` | Urgent bug fixes for develop. | No |
| `hotfix/*` | Critical production fixes. Branches from `main`. | No |
| `release/*` | Release preparation. Branches from `develop`. | Yes |

### Workflow

```
main ─────────────────────────────────●────●────────
                                       \  /
release/3.6.0 ────────●────●──────────●──●
                     /    /           /
develop ─────●─────●────●──●─────────●────────────
            /     /        \       /
feature/A ─●─────●          \     /
feature/B ─●─────●─────●─────●───●
```

### Feature Branch Workflow

```bash
# 1. Create branch from develop
git checkout develop
git pull origin develop
git checkout -b feature/add-udp-protocol-handler

# 2. Work, commit often
git add -p
git commit -m "feat(protocol): add UDP protocol handler skeleton"

# 3. Keep up to date with develop
git fetch origin
git rebase origin/develop
# OR (if you prefer merges):
git merge origin/develop

# 4. Push and create PR
git push -u origin feature/add-udp-protocol-handler
# Create PR on GitHub targeting `develop`

# 5. After PR merged, delete branch
git checkout develop
git pull origin develop
git branch -d feature/add-udp-protocol-handler
```

### Hotfix Workflow

```bash
# 1. Branch from main
git checkout main
git pull origin main
git checkout -b hotfix/fix-tls-certificate-reload

# 2. Fix and commit
git commit -m "fix(agent): reload TLS certificate on SIGHUP"

# 3. Create PR targeting main
git push -u origin hotfix/fix-tls-certificate-reload

# 4. After merge to main, merge main back to develop
git checkout develop
git merge main
```

---

## Commit Message Conventions

### Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types

| Type | Description |
|---|---|
| `feat` | New feature |
| `fix` | Bug fix |
| `docs` | Documentation only |
| `style` | Formatting, missing semicolons, etc; no code change |
| `refactor` | Code change that neither fixes a bug nor adds a feature |
| `perf` | Code change that improves performance |
| `test` | Adding or updating tests |
| `chore` | Build process, tooling, dependencies |
| `ci` | CI/CD configuration changes |
| `revert` | Revert a previous commit |

### Scope

The package or component being changed. Examples:
- `ncc`, `agent`, `protocol`, `api`, `auth`, `db`, `tunnel`, `ui`, `cli`, `docs`

### Subject

- Maximum 72 characters
- Imperative mood ("add" not "added")
- No period at end
- Start lowercase (after the colon)

### Body (optional but recommended for feat/fix)

- Explain **what** and **why**, not **how**
- Wrap at 72 characters
- Separate from subject by a blank line

### Footer (optional)

- Reference issues: `Closes #123`, `Fixes #456`
- Breaking changes: `BREAKING CHANGE: <description>`

### Examples

```
feat(protocol): add UDP protocol handler support

Implements UDP tunneling using DTLS for encryption. The handler
supports both connected and unconnected UDP sockets. This enables
use cases like DNS forwarding and VOIP traffic through Narad.

Limitations:
- No guaranteed delivery (UDP is best-effort)
- Max datagram size: 65507 bytes

Closes #2345
```

```
fix(agent): prevent goroutine leak on tunnel reconnect

The tunnel reconnection logic was spawning a new goroutine for
each reconnect attempt without cancelling the previous one.
This caused goroutine count to grow linearly over time.

Fixed by using context cancellation to clean up old goroutines
before starting a new reconnect cycle.

Fixes #2891
```

```
docs: add troubleshooting section for connection drops

Closes #3001
```

```
chore(deps): bump github.com/redis/go-redis/v9 from 9.4.0 to 9.5.1
```

---

## How to Add a New Protocol Handler

### Overview

Protocol handlers implement the `ProtocolHandler` interface defined in
`internal/protocol/handler.go`:

```go
// ProtocolHandler is the interface all protocol implementations must satisfy.
type ProtocolHandler interface {
    // Name returns the protocol name (e.g., "tcp", "http", "grpc").
    Name() string

    // HandleConnection manages a proxied connection through the tunnel.
    // It reads from src (your application) and writes to dst (the tunnel),
    // and vice versa. Returns when the connection is closed.
    HandleConnection(ctx context.Context, src net.Conn, dst net.Conn) error

    // ValidateConfig checks if the provided configuration is valid.
    ValidateConfig(cfg Config) error

    // Metrics returns protocol-specific metrics collectors.
    Metrics() MetricsCollector
}
```

### Step-by-Step Guide

#### Step 1 — Create the Package

```bash
mkdir -p internal/protocol/websocket
```

#### Step 2 — Implement the Handler

```go
// internal/protocol/websocket/handler.go
package websocket

import (
    "context"
    "fmt"
    "net"

    "github.com/narad/narad/internal/protocol"
)

type Handler struct {
    config Config
    metrics *Metrics
}

type Config struct {
    ReadBufferSize  int `yaml:"read_buffer_size"`
    WriteBufferSize int `yaml:"write_buffer_size"`
    EnableCompression bool `yaml:"enable_compression"`
}

func NewHandler(cfg Config) *Handler {
    return &Handler{
        config:  cfg,
        metrics: newMetrics(),
    }
}

func (h *Handler) Name() string {
    return "websocket"
}

func (h *Handler) HandleConnection(ctx context.Context, src, dst net.Conn) error {
    h.metrics.connectionsActive.Inc()
    defer h.metrics.connectionsActive.Dec()

    // Implement WebSocket framing, upgrade negotiation, etc.
    // Read from src → frame as WebSocket → write to dst
    // Read from dst → unframe WebSocket → write to src

    return protocol.BidirectionalCopy(ctx, src, dst, h.config.ReadBufferSize)
}

func (h *Handler) ValidateConfig(cfg protocol.Config) error {
    if cfg.Port == 0 {
        return fmt.Errorf("port is required for WebSocket handler")
    }
    return nil
}

func (h *Handler) Metrics() protocol.MetricsCollector {
    return h.metrics
}
```

#### Step 3 — Register the Handler

```go
// internal/protocol/registry.go
package protocol

var registry = map[string]func(Config) (ProtocolHandler, error){
    "tcp":       func(cfg Config) (ProtocolHandler, error) { return tcp.NewHandler(cfg), nil },
    "http":      func(cfg Config) (ProtocolHandler, error) { return http.NewHandler(cfg), nil },
    "grpc":      func(cfg Config) (ProtocolHandler, error) { return grpc.NewHandler(cfg), nil },
    "websocket": func(cfg Config) (ProtocolHandler, error) { return websocket.NewHandler(cfg), nil }, // NEW
}

func GetHandler(name string, cfg Config) (ProtocolHandler, error) {
    constructor, ok := registry[name]
    if !ok {
        return nil, fmt.Errorf("unknown protocol: %s", name)
    }
    return constructor(cfg)
}
```

#### Step 4 — Add Connection Type (Database Migration)

```sql
-- internal/ncc/db/migrations/025_add_websocket_protocol.up.sql
-- Add 'websocket' to the valid protocol enum
ALTER TYPE protocol_type ADD VALUE IF NOT EXISTS 'websocket';
```

#### Step 5 — Update Validation

```go
// internal/common/config/validation.go
var validProtocols = []string{"tcp", "http", "grpc", "websocket"} // Add new protocol

func ValidateProtocol(p string) error {
    for _, v := range validProtocols {
        if p == v {
            return nil
        }
    }
    return fmt.Errorf("invalid protocol %q: must be one of %v", p, validProtocols)
}
```

#### Step 6 — Add Tests

```go
// internal/protocol/websocket/handler_test.go
func TestWebSocketHandler_HandleConnection(t *testing.T) {
    // Set up test connections
    // Create handler
    // Test normal WebSocket communication
    // Test error conditions
    // Test context cancellation
}
```

#### Step 7 — Update Frontend

In `web/src/api/constants.ts`, add:
```typescript
export const PROTOCOL_TYPES = ['tcp', 'http', 'grpc', 'websocket'] as const;
```

In the connection form, add the WebSocket option to the protocol dropdown.

#### Step 8 — Update Documentation

- Add protocol to the list in User Guide and Admin Guide
- Document any protocol-specific configuration options
- Update FAQ if applicable

---

## How to Add a New Authentication Method

### Overview

Authentication providers implement the `AuthProvider` interface in `internal/ncc/auth/provider.go`:

```go
type AuthProvider interface {
    Name() string
    Authenticate(ctx context.Context, credentials Credentials) (*User, error)
    ValidateConfig(cfg map[string]interface{}) error
    HealthCheck(ctx context.Context) error
}
```

### Step-by-Step Guide

#### Step 1 — Create the Provider Package

```bash
mkdir -p internal/ncc/auth/oauth
```

#### Step 2 — Implement the Provider

```go
// internal/ncc/auth/oauth/provider.go
package oauth

import (
    "context"
    "fmt"

    "github.com/narad/narad/internal/ncc/auth"
    "golang.org/x/oauth2"
)

type Provider struct {
    config       *oauth2.Config
    userInfoURL  string
    attrMapping  AttributeMapping
}

type AttributeMapping struct {
    Username string `yaml:"username"` // Claim or userinfo field for username
    Email    string `yaml:"email"`
    Groups   string `yaml:"groups"`
}

func NewProvider(cfg map[string]interface{}) (*Provider, error) {
    // Parse configuration
    // Set up OAuth2 config with endpoints
    return &Provider{...}, nil
}

func (p *Provider) Name() string { return "oauth" }

func (p *Provider) Authenticate(ctx context.Context, creds auth.Credentials) (*auth.User, error) {
    // Exchange authorization code for token
    // Fetch user info
    // Map attributes to User struct
    // Return User (auto-provision if not exists based on config)
    return user, nil
}

func (p *Provider) ValidateConfig(cfg map[string]interface{}) error {
    // Validate required fields: client_id, client_secret, endpoints
    return nil
}

func (p *Provider) HealthCheck(ctx context.Context) error {
    // Optionally verify the OAuth provider is reachable
    return nil
}
```

#### Step 3 — Register the Provider

```go
// internal/ncc/auth/registry.go
func init() {
    RegisterProvider("ldap", func(cfg map[string]interface{}) (AuthProvider, error) {
        return ldap.NewProvider(cfg)
    })
    RegisterProvider("saml", func(cfg map[string]interface{}) (AuthProvider, error) {
        return saml.NewProvider(cfg)
    })
    RegisterProvider("oauth", func(cfg map[string]interface{}) (AuthProvider, error) {  // NEW
        return oauth.NewProvider(cfg)
    })
}
```

#### Step 4 — Add Configuration

```yaml
# In ncc.yaml
auth:
  providers:
    - type: oauth
      name: "Google Workspace"
      config:
        client_id: "..."
        client_secret: "..."
        endpoint:
          auth_url: "https://accounts.google.com/o/oauth2/auth"
          token_url: "https://oauth2.googleapis.com/token"
        user_info_url: "https://openidconnect.googleapis.com/v1/userinfo"
        scopes: ["openid", "email", "profile"]
        attribute_mapping:
          username: "email"
          email: "email"
          groups: ""  # OAuth doesn't provide groups natively
```

#### Step 5 — Add UI Integration

- Add OAuth login button on the login page
- Handle OAuth redirect callback
- Store and refresh OAuth tokens

#### Step 6 — Add Tests

- Unit tests for configuration validation
- Unit tests for attribute mapping
- Integration tests with a mock OAuth server

---

## How to Add a New Alert Channel

### Overview

Alert channels implement the `AlertChannel` interface in `internal/ncc/alerts/channel.go`:

```go
type AlertChannel interface {
    Name() string
    Send(ctx context.Context, alert Alert) error
    ValidateConfig(cfg map[string]interface{}) error
}
```

### Step-by-Step Guide

```go
// internal/ncc/alerts/teams/teams.go
package teams

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/narad/narad/internal/ncc/alerts"
)

type Channel struct {
    webhookURL string
    client     *http.Client
}

func NewChannel(cfg map[string]interface{}) (*Channel, error) {
    url, ok := cfg["webhook_url"].(string)
    if !ok || url == "" {
        return nil, fmt.Errorf("webhook_url is required")
    }
    return &Channel{
        webhookURL: url,
        client:     &http.Client{},
    }, nil
}

func (c *Channel) Name() string { return "teams" }

func (c *Channel) Send(ctx context.Context, alert alerts.Alert) error {
    card := c.buildAdaptiveCard(alert)
    body, _ := json.Marshal(card)

    req, err := http.NewRequestWithContext(ctx, "POST", c.webhookURL, bytes.NewReader(body))
    if err != nil {
        return fmt.Errorf("failed to create request: %w", err)
    }
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.client.Do(req)
    if err != nil {
        return fmt.Errorf("failed to send to Teams: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 300 {
        return fmt.Errorf("teams webhook returned status %d", resp.StatusCode)
    }
    return nil
}

func (c *Channel) ValidateConfig(cfg map[string]interface{}) error {
    if _, ok := cfg["webhook_url"]; !ok {
        return fmt.Errorf("webhook_url is required")
    }
    return nil
}

func (c *Channel) buildAdaptiveCard(alert alerts.Alert) map[string]interface{} {
    // Build a Microsoft Teams Adaptive Card
    return map[string]interface{}{
        "type": "message",
        "attachments": []map[string]interface{}{
            {
                "contentType": "application/vnd.microsoft.card.adaptive",
                "content": map[string]interface{}{
                    "type": "AdaptiveCard",
                    "body": []map[string]interface{}{
                        {"type": "TextBlock", "text": fmt.Sprintf("**%s**", alert.Title), "weight": "bolder"},
                        {"type": "TextBlock", "text": alert.Description},
                        {"type": "FactSet", "facts": []map[string]string{
                            {"title": "Severity", "value": alert.Severity},
                            {"title": "Source", "value": alert.Source},
                        }},
                    },
                },
            },
        },
    }
}
```

### Registration

```go
// internal/ncc/alerts/registry.go
func init() {
    RegisterChannel("email", func(cfg map[string]interface{}) (AlertChannel, error) { return email.New(cfg) })
    RegisterChannel("slack", func(cfg map[string]interface{}) (AlertChannel, error) { return slack.New(cfg) })
    RegisterChannel("pagerduty", func(cfg map[string]interface{}) (AlertChannel, error) { return pagerduty.New(cfg) })
    RegisterChannel("opsgenie", func(cfg map[string]interface{}) (AlertChannel, error) { return opsgenie.New(cfg) })
    RegisterChannel("webhook", func(cfg map[string]interface{}) (AlertChannel, error) { return webhook.New(cfg) })
    RegisterChannel("teams", func(cfg map[string]interface{}) (AlertChannel, error) { return teams.New(cfg) }) // NEW
}
```

---

## API Contribution Guidelines

### REST API Design

- Base path: `/api/v1/`
- Resource names: plural nouns (`/agents`, `/connections`, `/policies`)
- Nested resources: `/agents/{id}/connections`
- Use standard HTTP methods:
  - `GET` — read
  - `POST` — create
  - `PUT` — full update
  - `PATCH` — partial update
  - `DELETE` — delete
- Use standard HTTP status codes:
  - `200` — success
  - `201` — created
  - `204` — no content (successful delete)
  - `400` — bad request (validation error)
  - `401` — unauthorized
  - `403` — forbidden
  - `404` — not found
  - `409` — conflict
  - `429` — rate limited
  - `500` — internal server error

### API Versioning

- Version in URL path: `/api/v1/`, `/api/v2/`
- Backward-compatible changes do not require a version bump
- Breaking changes require a new major version
- Old versions are deprecated for 6 months before removal

### Request/Response Format

```json
// POST /api/v1/connections
// Request
{
  "name": "my-connection",
  "source_agent": "agent-abc123",
  "target_agent": "agent-def456",
  "target_port": 5432,
  "protocol": "tcp",
  "tags": ["env:production"]
}

// Response (201 Created)
{
  "data": {
    "id": "conn-ghi789",
    "name": "my-connection",
    "source_agent": "agent-abc123",
    "target_agent": "agent-def456",
    "target_port": 5432,
    "protocol": "tcp",
    "status": "active",
    "created_at": "2025-01-15T10:30:00Z",
    "created_by": "user-jkl012"
  }
}

// Error Response
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "target_port must be between 1 and 65535",
    "details": [
      {"field": "target_port", "message": "value 0 is out of range"}
    ]
  }
}
```

### API Endpoint Checklist

When adding a new API endpoint, ensure:
- [ ] Swagger/OpenAPI annotations are complete
- [ ] Input validation is thorough
- [ ] Authentication and authorization checks are in place
- [ ] Rate limiting is considered
- [ ] Audit log entry is created for mutating operations
- [ ] API tests cover success and error cases
- [ ] Documentation is updated

---

## Testing Requirements

### Test Categories

| Category | Scope | Framework | Required Coverage |
|---|---|---|---|
| **Unit Tests** | Individual functions/methods | Go: `testing` + `testify`; TS: `vitest` | >80% line coverage |
| **Integration Tests** | Multiple packages together | Go: `testing` + testcontainers | Key flows covered |
| **End-to-End Tests** | Full system | Playwright (UI) + Go (CLI) | Critical user journeys |
| **Performance Tests** | Specific operations | Go benchmarks + k6 | Before major releases |
| **Security Tests** | Vulnerability scanning | Trivy, gosec, npm audit | Every build |

### Running Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests (requires Docker)
make test-integration

# End-to-end tests
make test-e2e

# Test with coverage report
make test-coverage
# Opens coverage.html in browser

# Run tests for a specific package
go test ./internal/agent/tunnel/... -v

# Run a specific test
go test ./internal/agent/tunnel/ -run TestEstablishConnection -v
```

### Writing Tests

```go
// Use table-driven tests for multiple scenarios
func TestValidatePort(t *testing.T) {
    tests := []struct {
        name    string
        port    int
        wantErr bool
        errMsg  string
    }{
        {"valid port", 8080, false, ""},
        {"port too low", 0, true, "must be between 1 and 65535"},
        {"port too high", 99999, true, "must be between 1 and 65535"},
        {"privileged port", 443, false, ""},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidatePort(tt.port)
            if tt.wantErr {
                require.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

### Pre-Commit Checks

All commits must pass:
```bash
# Runs automatically via pre-commit hook
make check

# Which runs:
# 1. gofmt/goimports (format check)
# 2. golangci-lint (linting)
# 3. go vet (static analysis)
# 4. go test ./... (unit tests)
# 5. npm run lint (frontend lint)
# 6. npm run typecheck (TypeScript check)
# 7. Commit message format check
```

---

## Documentation Requirements

### Code Documentation

- Every exported function, type, and package must have a doc comment
- Doc comments must start with the name of the element being documented
- Use complete sentences with proper punctuation

### Architecture Decision Records (ADR)

For significant architectural decisions, create an ADR:

```markdown
# ADR-001: Use gRPC for Agent-NCC Communication

**Status:** Accepted
**Date:** 2025-01-15
**Deciders:** Architecture team

## Context
We need a communication protocol between agents and NCC that supports
bidirectional streaming, is efficient at scale, and has strong typing.

## Decision
Use gRPC with protocol buffers for all agent-to-NCC communication.

## Alternatives Considered
1. **WebSockets + JSON** — More firewall-friendly but less efficient,
   no built-in type safety, manual stream management.
2. **HTTP/2 Server-Sent Events** — Half-duplex only, not suitable for
   bidirectional communication.
3. **Raw TCP + custom protocol** — Maximum control but requires building
   and maintaining serialization, framing, and flow control.

## Consequences
- Positive: Strong typing, efficient binary serialization, bidirectional
  streaming, built-in deadlines/cancellation.
- Negative: Requires protobuf toolchain, less debuggable than JSON,
  potential issues with HTTP/2-unaware proxies.
```

### Changelog

Every release must have a changelog entry in `CHANGELOG.md` following
[Keep a Changelog](https://keepachangelog.com/) format.

---

## PR Review Process

### Before Submitting a PR

- [ ] Code compiles and all tests pass locally
- [ ] New tests cover the changes
- [ ] Documentation is updated (if applicable)
- [ ] No commented-out code or debug prints
- [ ] Commit messages follow conventions
- [ ] Branch is rebased on latest `develop` (or `main` for hotfixes)
- [ ] PR description explains **what**, **why**, and any **breaking changes**

### PR Description Template

```markdown
## Summary
Brief description of the change.

## Motivation
Why is this change needed? Link to issue if applicable.

## Changes
- Change 1
- Change 2

## Testing
- [ ] Unit tests added/updated
- [ ] Integration tests added/updated
- [ ] Manual testing performed (describe)

## Screenshots (if UI change)
Before / After

## Breaking Changes
- [ ] No breaking changes
- [ ] Breaking changes (describe migration path)

## Checklist
- [ ] Code follows project coding standards
- [ ] All tests pass (`make test`)
- [ ] Linting passes (`make lint`)
- [ ] Documentation updated
- [ ] Commit messages follow convention

Closes #ISSUE_NUMBER
```

### Reviewer Checklist

- [ ] Code logic is correct and understandable
- [ ] Error handling is appropriate
- [ ] Edge cases are handled
- [ ] Performance implications are considered
- [ ] Security implications are considered
- [ ] Tests cover the changes adequately
- [ ] Documentation is clear and accurate
- [ ] No obvious code duplication
- [ ] Dependencies are appropriate and minimal

### Merge Requirements

| Branch Target | Requirements |
|---|---|
| `develop` | 1 approval, CI passes, no merge conflicts |
| `main` | 2 approvals (including 1 from core maintainer), CI passes, QA sign-off (for features) |
| `release/*` | 2 approvals, CI passes, full regression test suite passes |

### After Merge

- Delete the feature branch
- Update any related issues
- If the PR fixes a bug, verify the fix in the next release candidate
- If it's a hotfix to `main`, merge `main` back to `develop`

---

## Related Documentation

- [Installation Guide](../12_Runbooks/InstallationGuide.md)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
- [User Guide](../18_UserGuide/UserGuide.md)
