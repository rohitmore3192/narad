# API Design Standards - Narad Platform

**Project:** Narad – Universal Connectivity & Communication Platform
**Version:** 1.0
**Document Type:** Standards & Conventions
**Organization:** Algo IQ Software Solutions Pvt. Ltd.

---

## 1. Overview

This document defines the API design standards for all Narad APIs. All APIs — whether REST, gRPC, or WebSocket — must conform to these standards to ensure consistency, predictability, and maintainability across the platform.

### Scope

- REST APIs (primary external and internal API style)
- gRPC services (Control Plane agent communication)
- WebSocket APIs (real-time data streams)
- GraphQL (future consideration — not in initial scope)

### Principles

| Principle | Description |
|---|---|
| **Consistency** | All APIs follow the same patterns, naming, error formats, and conventions |
| **Predictability** | A developer familiar with one Narad API can predict how another works |
| **Discoverability** | APIs are self-describing: links, pagination, OpenAPI specs |
| **Stability** | Backward compatibility within a major version. Breaking changes only with new major versions |
| **Security First** | Authentication and authorization on every endpoint. Encrypted transport |
| **Performance** | Efficient payloads, pagination, filtering, caching headers |

---

## 2. REST API Conventions

### 2.1 URL Structure

```
https://{host}/api/v{major}/{resource}[/{resource-id}][/{sub-resource}]
```

**Examples:**

```
GET    /api/v1/servers                    # List servers
POST   /api/v1/servers                    # Create server
GET    /api/v1/servers/{serverId}         # Get server by ID
PUT    /api/v1/servers/{serverId}         # Replace server
PATCH  /api/v1/servers/{serverId}         # Partial update server
DELETE /api/v1/servers/{serverId}         # Delete server
GET    /api/v1/servers/{serverId}/software # List software on server
GET    /api/v1/servers/{serverId}/metrics  # Get server metrics
```

**Rules:**
- Use **plural nouns** for resource names: `/servers`, not `/server`.
- Use **kebab-case** for multi-word resources: `/api-registry`, not `/apiRegistry` or `/api_registry`.
- Use **lowercase** for all URL segments.
- No trailing slashes.
- No file extensions in URLs (`.json`, `.xml` not needed — use `Accept` header).
- Resource IDs should be **UUIDs** or **URL-safe unique identifiers**.
- Sub-resources after the ID represent relationships: `/servers/{id}/software`.

### 2.2 HTTP Methods

| Method | Semantics | Idempotent | Safe | Request Body |
|---|---|---|---|---|
| `GET` | Retrieve resource(s) | Yes | Yes | No |
| `POST` | Create resource or trigger action | No | No | Yes |
| `PUT` | Replace resource (full update) | Yes | No | Yes (full) |
| `PATCH` | Partial update resource | No | No | Yes (partial) |
| `DELETE` | Remove resource | Yes | No | No |
| `HEAD` | Same as GET but no body | Yes | Yes | No |
| `OPTIONS` | CORS preflight / capability check | Yes | Yes | No |

**Additional rules:**
- `POST` is used for creating new resources and for **non-CRUD actions** (e.g., `POST /api/v1/servers/{id}/restart`).
- `PUT` requires sending the **complete** resource representation. Missing fields are set to defaults/null.
- `PATCH` sends only the fields to update. Use JSON Merge Patch (RFC 7396) or JSON Patch (RFC 6902). Narad uses JSON Merge Patch by default.
- `DELETE` is idempotent — deleting a non-existent resource returns `204 No Content` (same as successful delete).

### 2.3 HTTP Status Codes

#### 2.3.1 Success Codes

| Code | When to Use |
|---|---|
| `200 OK` | GET, PUT, PATCH succeeded. Response body contains the resource. |
| `201 Created` | POST succeeded. Response body contains the created resource. Include `Location` header with URL of new resource. |
| `202 Accepted` | Asynchronous operation accepted. Response body contains a tracking ID/URL to poll for status. |
| `204 No Content` | DELETE succeeded. Or PUT/PATCH with no response body needed. No response body. |

#### 2.3.2 Client Error Codes

| Code | When to Use |
|---|---|
| `400 Bad Request` | Malformed request, invalid JSON, validation errors. Response body contains error details. |
| `401 Unauthorized` | Missing or invalid authentication credentials. |
| `403 Forbidden` | Authenticated but not authorized for this action. |
| `404 Not Found` | Resource with given ID does not exist. Or endpoint does not exist. |
| `405 Method Not Allowed` | HTTP method not supported for this endpoint. |
| `406 Not Acceptable` | Requested content type (Accept header) not supported. |
| `409 Conflict` | Resource state conflict. Duplicate name, version conflict, optimistic lock failure. |
| `410 Gone` | Resource existed but was permanently deleted. Different from 404. |
| `413 Payload Too Large` | Request body exceeds size limit. |
| `415 Unsupported Media Type` | Content-Type not `application/json`. |
| `422 Unprocessable Entity` | Semantic validation error (valid JSON, invalid business logic). |
| `429 Too Many Requests` | Rate limit exceeded. Include `Retry-After` header. |

#### 2.3.3 Server Error Codes

| Code | When to Use |
|---|---|
| `500 Internal Server Error` | Unexpected error. Do not expose details to client. Log internally. |
| `502 Bad Gateway` | NCC acting as proxy received invalid response from upstream. |
| `503 Service Unavailable` | NCC temporarily unavailable (maintenance, overloaded). Include `Retry-After`. |
| `504 Gateway Timeout` | NCC acting as proxy timed out waiting for upstream. |

---

## 3. Request/Response Format

### 3.1 Content Type

- All requests and responses use `Content-Type: application/json` with `charset=utf-8`.
- Accept header: `Accept: application/json`.
- All endpoints accept and return JSON only (no XML, no form-encoded).

### 3.2 Request Format

**POST/PUT/PATCH bodies:**

```json
{
  "server_name": "prod-app-01",
  "environment": "production",
  "public_ip": "203.0.113.10",
  "private_ip": "10.0.1.100",
  "operating_system": "Ubuntu 22.04 LTS",
  "cpu_cores": 16,
  "ram_gb": 64,
  "storage_gb": 500,
  "owner": "infra-team",
  "department": "Engineering",
  "tags": ["production", "application", "us-east-1"]
}
```

**Rules:**
- Use **snake_case** for JSON property names to match Go and Rust conventions.
- Date/time fields use **ISO 8601** format with UTC timezone: `"2026-07-17T10:30:00Z"`.
- Boolean fields are `true`/`false` (not `1`/`0` or strings).
- Nullable fields use `null` (not omission — be explicit).
- Empty arrays: `[]`. Empty objects: `{}`.
- Don't include fields that the API doesn't accept (they will be ignored or rejected depending on strictness setting).

### 3.3 Success Response Format

**Single resource:**

```json
{
  "data": {
    "id": "srv-abc123",
    "server_name": "prod-app-01",
    "environment": "production",
    "status": "ONLINE",
    "created_at": "2026-07-17T10:00:00Z",
    "updated_at": "2026-07-17T10:30:00Z"
  }
}
```

**List of resources (paginated):**

```json
{
  "data": [
    { "id": "srv-abc123", "server_name": "prod-app-01", ... },
    { "id": "srv-def456", "server_name": "prod-app-02", ... }
  ],
  "pagination": {
    "next_cursor": "eyJsYXN0X2lkIjoic3J2LWRlZjQ1NiJ9",
    "has_more": true,
    "total": 1523,
    "limit": 50
  }
}
```

### 3.4 Error Response Format

**Standard error response:**

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Request validation failed. See details for field-level errors.",
    "details": [
      {
        "field": "server_name",
        "code": "REQUIRED",
        "message": "Server name is required"
      },
      {
        "field": "port",
        "code": "OUT_OF_RANGE",
        "message": "Port must be between 1 and 65535"
      }
    ],
    "correlation_id": "req-abc123",
    "documentation_url": "https://docs.narad.io/api/errors#validation_error"
  }
}
```

### 3.5 Standard Error Codes

| Error Code | HTTP Status | Description |
|---|---|---|
| `VALIDATION_ERROR` | 400 | Input validation failed |
| `INVALID_JSON` | 400 | Request body is not valid JSON |
| `MISSING_REQUIRED_FIELD` | 400 | A required field is missing |
| `INVALID_FIELD_VALUE` | 400 | A field has an invalid value |
| `AUTHENTICATION_REQUIRED` | 401 | Authentication is required |
| `INVALID_CREDENTIALS` | 401 | Invalid username/password or token |
| `TOKEN_EXPIRED` | 401 | JWT or API token has expired |
| `INSUFFICIENT_PERMISSIONS` | 403 | Authenticated but lacking required permission |
| `RESOURCE_NOT_FOUND` | 404 | Requested resource does not exist |
| `RESOURCE_ALREADY_EXISTS` | 409 | Resource with same unique key exists |
| `VERSION_CONFLICT` | 409 | Optimistic lock / version mismatch |
| `DEPENDENCY_CONFLICT` | 409 | Operation blocked by existing dependency |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_ERROR` | 500 | Unexpected internal error |
| `SERVICE_UNAVAILABLE` | 503 | Service temporarily unavailable |
| `UPSTREAM_TIMEOUT` | 504 | Upstream service timed out |

---

## 4. Pagination Standards

### 4.1 Cursor-Based Pagination (Preferred for large datasets)

```
GET /api/v1/servers?cursor={cursor}&limit=50
```

**Response:**

```json
{
  "data": [...],
  "pagination": {
    "next_cursor": "eyJsYXN0X2lkIjoiYWJjMTIzIn0=",
    "has_more": true,
    "total": 1523,
    "limit": 50
  }
}
```

**Rules:**
- `cursor`: opaque string (base64-encoded JSON containing last item's sort key). Omit for first page.
- `limit`: maximum items per page. Default: 50. Maximum: 100.
- `next_cursor`: provided when `has_more` is true. Client passes this as `cursor` for next page.
- `total`: total count of items matching query (approximate for very large datasets).
- Cursor-based pagination is stable when items are added/removed between requests.

### 4.2 Offset-Based Pagination (for smaller datasets)

```
GET /api/v1/alerts?offset=0&limit=25
```

**Response:**

```json
{
  "data": [...],
  "pagination": {
    "offset": 0,
    "limit": 25,
    "total": 87,
    "has_more": true
  }
}
```

**Rules:**
- `offset`: number of items to skip. Default: 0.
- `limit`: maximum items per page. Default: 25. Maximum: 100.
- Use only for datasets where total row count is < 10,000.

---

## 5. Filtering and Sorting

### 5.1 Filtering

```
GET /api/v1/servers?environment=production&status=ONLINE&search=app
```

**Supported filter operators:**

| Parameter Pattern | Example | Description |
|---|---|---|
| `{field}={value}` | `?status=ONLINE` | Exact match |
| `{field}__in={v1},{v2}` | `?status__in=ONLINE,DEGRADED` | Value in list |
| `{field}__not={value}` | `?status__not=OFFLINE` | Not equal |
| `{field}__gt={value}` | `?cpu__gt=80` | Greater than |
| `{field}__gte={value}` | `?cpu__gte=80` | Greater than or equal |
| `{field}__lt={value}` | `?cpu__lt=20` | Less than |
| `{field}__lte={value}` | `?cpu__lte=20` | Less than or equal |
| `{field}__contains={value}` | `?name__contains=prod` | Substring match |
| `{field}__startswith={value}` | `?name__startswith=prod` | Starts with |
| `{field}__isnull=true` | `?deleted_at__isnull=true` | IS NULL / IS NOT NULL |
| `search={text}` | `?search=api gateway` | Full-text search across indexed fields |

### 5.2 Sorting

```
GET /api/v1/servers?sort=-created_at,+server_name
```

- Prefix `-` for descending, `+` for ascending.
- Multiple sort fields comma-separated.
- Default sort: `-created_at` (newest first) for most resources.

---

## 6. API Versioning Strategy

### 6.1 URL-Based Versioning

```
/api/v1/servers
/api/v2/servers
```

- Major version in URL path: `v1`, `v2`, etc.
- Minor version changes (additive, backward-compatible) do NOT change the URL version.
- Breaking changes require a new major version.

### 6.2 Version Lifecycle

| Phase | Duration | Description |
|---|---|---|
| **Preview** | 1-2 sprints | New version available for testing. Subject to change. Prefixed with `v{next}-preview`. |
| **Stable** | Indefinite | Recommended version for production use. |
| **Deprecated** | 3 months minimum | Older version still functional but no new features. `Deprecation` and `Sunset` headers in responses. |
| **Sunset** | 3 months after deprecation | Version removed. Returns `410 Gone`. |

### 6.3 Deprecation Headers

Deprecated APIs include these response headers:

```
Deprecation: true
Sunset: Sat, 01 Jan 2027 00:00:00 GMT
Link: </api/v2/servers>; rel="successor-version"
```

### 6.4 Backward Compatibility Rules

Within a major version (e.g., all v1.x releases):

- **Allowed (non-breaking):**
  - Adding new endpoints
  - Adding new optional request fields
  - Adding new response fields
  - Adding new enum values (if clients handle unknown values gracefully)
  - Changing rate limits (increasing)
  - Changing pagination defaults (providing more items)

- **NOT Allowed (breaking — requires new major version):**
  - Removing or renaming endpoints
  - Removing or renaming request fields
  - Removing or renaming response fields
  - Changing field types
  - Changing field validation to be stricter
  - Changing error response format
  - Changing authentication mechanism
  - Removing enum values

---

## 7. Rate Limiting

### 7.1 Rate Limit Tiers

| Tier | Requests per Minute | Burst | Applies To |
|---|---|---|---|
| Anonymous | 30 | 10 | Unauthenticated requests |
| Authenticated User | 300 | 50 | Logged-in users |
| Agent | 1000 | 200 | Narad Agent to NCC |
| Admin | 1000 | 200 | Admin users |
| Internal Service | 5000 | 500 | NCC internal service-to-service |

### 7.2 Rate Limit Headers

All responses include rate limit headers:

```
X-RateLimit-Limit: 300
X-RateLimit-Remaining: 287
X-RateLimit-Reset: 1626526800
X-RateLimit-Reset-After: 42
```

### 7.3 Rate Limit Exceeded Response

```
HTTP/1.1 429 Too Many Requests
Retry-After: 42
X-RateLimit-Limit: 300
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1626526800

{
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Rate limit exceeded. Try again in 42 seconds.",
    "correlation_id": "req-abc123"
  }
}
```

### 7.4 Rate Limit Algorithm

- **Sliding Window Log** algorithm for accurate rate enforcement.
- Redis-backed for distributed rate limiting across NCC cluster nodes.
- Per-endpoint, per-IP, and per-user/agent rate limits can be configured.

---

## 8. Authentication Headers

### 8.1 JWT Bearer Token (User Authentication)

```
Authorization: Bearer eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 8.2 API Key (Service Authentication)

```
X-API-Key: nar_sk_live_abc123def456ghi789jkl
```

API keys prefixed: `nar_sk_live_` (production), `nar_sk_test_` (test).

### 8.3 Agent Certificate (mTLS Authentication)

Agent-to-NCC communication uses mutual TLS (mTLS). The agent's client certificate serves as authentication. No additional header required.

### 8.4 Agent Token (after mTLS handshake)

After initial mTLS authentication, agents receive a JWT for subsequent requests:

```
Authorization: Bearer nar_agent_eyJhbGciOi...
```

---

## 9. OpenAPI/Swagger Requirements

### 9.1 Specification Version

- **OpenAPI 3.1.0** is the required specification version.
- Every REST API endpoint must be documented in an OpenAPI spec.
- Spec files stored in `api/openapi/` directory.

### 9.2 Minimum Documentation Per Endpoint

```yaml
paths:
  /api/v1/servers:
    get:
      operationId: listServers
      summary: List all registered servers
      description: Returns a paginated list of servers. Supports filtering by environment, status, and tags.
      tags:
        - Servers
      parameters:
        - name: environment
          in: query
          schema:
            type: string
          description: Filter by environment (production, staging, uat, development)
        - name: status
          in: query
          schema:
            type: string
            enum: [ONLINE, OFFLINE, DEGRADED, UNKNOWN]
        - name: limit
          in: query
          schema:
            type: integer
            default: 50
            maximum: 100
      responses:
        '200':
          description: Paginated list of servers
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ServerListResponse'
        '401':
          $ref: '#/components/responses/Unauthorized'
        '403':
          $ref: '#/components/responses/Forbidden'
        '500':
          $ref: '#/components/responses/InternalError'
      security:
        - bearerAuth: []
```

### 9.3 Required Components

Every OpenAPI spec must include:
- `info` with `title`, `version`, `description`, and `contact`
- `servers` array with at least production and staging URLs
- `securitySchemes` for all supported auth methods
- `schemas` for all request and response bodies
- `responses` for reusable error responses
- `examples` for at least the happy path of each endpoint

### 9.4 Auto-Generation

- OpenAPI spec is the **source of truth**.
- Server code validates requests and responses against the spec.
- Client SDKs are generated from the spec.
- Documentation portal renders the spec as interactive docs.

---

## 10. API Deprecation Policy

### 10.1 Process

1. **Announcement:** Deprecation announced in release notes at least 1 release before removal.
2. **Deprecation Headers:** `Deprecation: true` and `Sunset: {date}` added to response headers.
3. **Warning Logs:** Server logs warning when deprecated endpoint is used.
4. **Metrics:** Track usage of deprecated endpoints. Notify consumers.
5. **Documentation:** Marked as deprecated in OpenAPI spec and docs portal.
6. **Sunset:** Endpoint returns `410 Gone` after sunset date.

### 10.2 Minimum Notice Periods

| Change Type | Notice Period |
|---|---|
| Deprecation of stable endpoint | 3 months |
| Breaking change within preview endpoint | 2 weeks |
| Sunset of deprecated endpoint | 3 months after deprecation |
| Security-related deprecation | May be immediate with CTO approval |

---

## 11. WebSocket API Conventions

### 11.1 Connection

```
wss://{host}/api/v1/ws/{channel}
```

### 11.2 Authentication

WebSocket connections authenticate either:
- Query parameter: `wss://host/api/v1/ws/events?token={jwt}`
- First message after connect: `{"type": "auth", "token": "..."}`

### 11.3 Message Format

All WebSocket messages are JSON:

**Client to Server:**

```json
{
  "type": "subscribe",
  "channel": "server-metrics",
  "payload": {
    "server_id": "srv-abc123"
  }
}
```

**Server to Client:**

```json
{
  "type": "metric_update",
  "channel": "server-metrics",
  "timestamp": "2026-07-17T10:30:00Z",
  "payload": {
    "server_id": "srv-abc123",
    "cpu_percent": 45.2,
    "memory_percent": 62.8
  }
}
```

### 11.4 Message Types

| Type | Direction | Description |
|---|---|---|
| `auth` | Client → Server | Authentication message |
| `subscribe` | Client → Server | Subscribe to a channel |
| `unsubscribe` | Client → Server | Unsubscribe from a channel |
| `ping` | Client → Server | Keepalive |
| `pong` | Server → Client | Keepalive response |
| `metric_update` | Server → Client | Real-time metric data |
| `alert` | Server → Client | Real-time alert notification |
| `status_change` | Server → Client | Agent/service/connection status change |
| `error` | Server → Client | Error message |
| `ack` | Server → Client | Acknowledgment of client action |

### 11.5 Reconnection

- Client must implement exponential backoff reconnection.
- Server tracks subscriptions per connection. On reconnect, client re-subscribes.
- Server discards subscriptions after 60 seconds of disconnection.

### 11.6 Heartbeat

- Server sends `ping` every 30 seconds.
- Client must respond with `pong` within 10 seconds.
- Connection closed after 3 missed pongs.

---

## 12. gRPC Service Definition Standards

### 12.1 Protobuf Version and Style

- Use **proto3** syntax.
- Follow [Google's Protobuf Style Guide](https://developers.google.com/protocol-buffers/docs/style).
- Package name: `narad.{module}.{version}` (e.g., `narad.registry.v1`).
- Go package option: `option go_package = "github.com/algoiq/narad/api/proto/registry/v1;registryv1";`

### 12.2 Service Definition

```protobuf
syntax = "proto3";

package narad.registry.v1;

option go_package = "github.com/algoiq/narad/api/proto/registry/v1;registryv1";

// ServerRegistryService manages server registration and lifecycle.
service ServerRegistryService {
  // RegisterServer registers a new server with the Narad Control Center.
  // Returns the assigned server ID and initial configuration.
  rpc RegisterServer(RegisterServerRequest) returns (RegisterServerResponse);

  // GetServer retrieves server details by ID.
  rpc GetServer(GetServerRequest) returns (GetServerResponse);

  // ListServers returns a filtered, paginated list of servers.
  rpc ListServers(ListServersRequest) returns (ListServersResponse);

  // UpdateServer updates server information.
  rpc UpdateServer(UpdateServerRequest) returns (UpdateServerResponse);

  // DeleteServer removes a server from the registry.
  rpc DeleteServer(DeleteServerRequest) returns (DeleteServerResponse);

  // WatchServerChanges streams server changes (add, update, delete).
  rpc WatchServerChanges(WatchServerChangesRequest) returns (stream ServerChangeEvent);
}
```

### 12.3 Message Definition

```protobuf
message RegisterServerRequest {
  string server_name = 1;           // Required. Human-readable server name.
  string environment = 2;           // Required. One of: production, staging, uat, development.
  string operating_system = 3;      // Required. OS name and version.
  string public_ip = 4;             // Optional. Public IP address.
  string private_ip = 5;            // Optional. Private IP address.
  int32 cpu_cores = 6;              // Optional. Number of CPU cores.
  int64 ram_bytes = 7;              // Optional. RAM in bytes.
  int64 storage_bytes = 8;          // Optional. Storage in bytes.
  string owner = 9;                 // Optional. Owner team or person.
  string department = 10;           // Optional. Department.
  repeated string tags = 11;        // Optional. Tags for categorization.
}

message RegisterServerResponse {
  string server_id = 1;             // Assigned server UUID.
  string agent_token = 2;           // JWT for agent authentication.
  ConfigSnapshot config = 3;        // Initial configuration for the agent.
}
```

### 12.4 Naming Conventions

| Element | Convention | Example |
|---|---|---|
| Service name | PascalCase, noun + "Service" | `ServerRegistryService` |
| RPC method | PascalCase, verb + noun | `RegisterServer`, `ListServers` |
| Request message | RPC name + "Request" | `RegisterServerRequest` |
| Response message | RPC name + "Response" | `RegisterServerResponse` |
| Message fields | snake_case | `server_name`, `cpu_cores` |
| Enum types | PascalCase | `ServerStatus` |
| Enum values | UPPER_SNAKE_CASE | `SERVER_STATUS_ONLINE` |

### 12.5 Error Handling

- Use gRPC standard status codes: `OK`, `INVALID_ARGUMENT`, `NOT_FOUND`, `ALREADY_EXISTS`, `PERMISSION_DENIED`, `UNAUTHENTICATED`, `RESOURCE_EXHAUSTED`, `INTERNAL`, `UNAVAILABLE`.
- Include detailed error information in `google.rpc.Status.details` for structured error reporting.
- Always include a `correlation_id` in response metadata.

### 12.6 Streaming

- Use **server streaming** for events, logs, or large result sets: `returns (stream Event)`
- Use **client streaming** for uploads or bulk operations: `stream Request) returns (Response)`
- Use **bidirectional streaming** for persistent connections (agent heartbeat): `stream AgentMessage) returns (stream ControlMessage)`
- Always include a mechanism for the client to cancel the stream.

---

## 13. GraphQL Considerations (Future)

GraphQL is **not** in the initial scope for Narad but may be considered for future dashboard query optimization.

### 13.1 When to Consider GraphQL

- Dashboard requires complex, nested queries across multiple entities
- Mobile or bandwidth-constrained clients need to minimize payload size
- Multiple client types need different data shapes from the same backend

### 13.2 If Adopted

- GraphQL endpoint at `/api/v1/graphql`
- Schema-first design: define schema, then implement resolvers
- Use DataLoader pattern to avoid N+1 queries
- Implement query complexity analysis and depth limiting to prevent abuse
- Authentication and authorization at resolver level
- Caching via persisted queries and CDN-friendly GET requests
- Continue to maintain REST and gRPC APIs as primary interfaces

---

## 14. API Design Review Checklist

Every new or modified API must pass this review:

- [ ] URL follows REST conventions (plural nouns, kebab-case, version prefix)
- [ ] HTTP method matches operation semantics
- [ ] Status codes are appropriate and consistent
- [ ] Request body schema documented with types and validation rules
- [ ] Response body schema documented for all status codes
- [ ] Error response follows standard format
- [ ] Pagination implemented for list endpoints (cursor-based preferred)
- [ ] Filtering and sorting supported where appropriate
- [ ] Authentication required (or explicitly documented as public)
- [ ] Authorization (RBAC) checks in place
- [ ] Rate limiting configured
- [ ] OpenAPI 3.1 spec complete and valid
- [ ] Deprecation plan documented (if replacing existing endpoint)
- [ ] API versioning strategy documented
- [ ] Contract tests written
- [ ] Code examples provided in API documentation
- [ ] Performance budget defined (expected p95 latency)
- [ ] Monitoring and alerting configured for the endpoint
- [ ] API reviewed by API Architect and consuming team(s)

---

## 15. API Governance

### 15.1 API Review Board

- **API Architect:** Final approval for API designs
- **Tech Lead:** Technical feasibility review
- **Frontend Lead:** Consumer perspective (for dashboard-facing APIs)
- **Security Architect:** Security review for sensitive APIs
- **Tech Writer:** Documentation quality review

### 15.2 API Change Process

1. API change proposed via API Design Document (or updated OpenAPI spec)
2. Reviewed by API Review Board
3. Approved changes implemented behind feature flag (if needed)
4. Contract tests updated
5. Documentation updated
6. Consumers notified (via changelog, email, or Slack)
7. Feature flag enabled progressively (canary → 10% → 50% → 100%)
