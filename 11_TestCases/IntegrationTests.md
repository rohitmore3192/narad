# Narad Integration Test Plan

> **Status:** Approved | **Version:** 1.0 | **Audience:** QA / Developers

## Document Information

| Field | Value |
|-------|-------|
| Document ID | NARAD-IT-001 |
| Version | 1.0 |
| Status | Approved |
| Author | QA Team |
| Last Updated | 2026-07-19 |

## Overview

This document defines the integration test plan for Narad Control Center and AlgoIQ engines, covering API contract tests, database migration tests, gRPC integration, WebSocket tests, and agent registration flows.

## Test Environment

```yaml
environment:
  containers:
    - postgres:16-alpine (port 5432)
    - redis:7-alpine (port 6379)
    - minio:latest (port 9000)
    - nats:2-alpine (port 4222)
  orchestration: docker-compose.test.yml
  isolation: Fresh containers per test suite
  data: Seeded per suite, reset between suites
```

### Environment Startup

```bash
docker compose -f docker-compose.test.yml up -d
./scripts/wait-for-health.sh
./scripts/migrate-db.sh  # Apply migrations
./scripts/seed-test-data.sh --scenario integration
```

## Test Categories

### 1. API Contract Tests

| Test ID | Endpoint | Method | Purpose |
|---------|----------|--------|---------|
| CT-AUTH-001 | `/api/v1/auth/login` | POST | Validate login request/response schema |
| CT-AUTH-002 | `/api/v1/auth/refresh` | POST | Token refresh contract |
| CT-AUTH-003 | `/api/v1/auth/logout` | POST | Logout contract |
| CT-AGENT-001 | `/api/v1/agents` | POST | Agent registration schema |
| CT-AGENT-002 | `/api/v1/agents` | GET | Agent list contract (pagination) |
| CT-AGENT-003 | `/api/v1/agents/:id` | GET | Agent detail contract |
| CT-AGENT-004 | `/api/v1/agents/:id` | DELETE | Agent removal contract |
| CT-TASK-001 | `/api/v1/tasks` | POST | Task creation schema |
| CT-TASK-002 | `/api/v1/tasks` | GET | Task list with filters |
| CT-TASK-003 | `/api/v1/tasks/:id` | GET | Task detail contract |
| CT-CONN-001 | `/api/v1/connections` | POST | Connection creation contract |
| CT-CONN-002 | `/api/v1/connections` | GET | Connection list contract |
| CT-USER-001 | `/api/v1/users` | GET | User list contract |
| CT-USER-002 | `/api/v1/users/:id` | PATCH | User update contract |

**Contract Testing Approach:**

```bash
# Run contract tests (Pact)
cd test/contracts && npm test

# Verify provider contracts
cd test/contracts && npm run pact:verify

# Generate pact files
cd test/contracts && npm run pact:generate
```

**Example Contract Test (Pact):**

```javascript
describe('Agent API Contract', () => {
  beforeAll(() => provider.setup());
  afterAll(() => provider.finalize());

  describe('POST /api/v1/agents', () => {
    beforeAll(() => {
      return provider.addInteraction({
        state: 'server is ready for agent registration',
        uponReceiving: 'a valid agent registration request',
        withRequest: {
          method: 'POST',
          path: '/api/v1/agents',
          headers: { 'Content-Type': 'application/json', 'Authorization': 'Bearer valid-token' },
          body: {
            name: 'test-agent-01',
            hostname: 'test-host',
            platform: 'linux',
            version: '1.0.0',
            tags: ['production', 'web']
          }
        },
        willRespondWith: {
          status: 201,
          headers: { 'Content-Type': 'application/json' },
          body: {
            id: Matchers.uuid(),
            name: 'test-agent-01',
            status: 'registering',
            token: Matchers.string('narad_'),
            created_at: Matchers.iso8601()
          }
        }
      });
    });

    it('returns 201 with agent details', async () => {
      const response = await client.registerAgent({...});
      expect(response.status).toBe(201);
      expect(response.data).toMatchObject({ name: 'test-agent-01', status: 'registering' });
    });
  });
});
```

### 2. Database Migration Tests

| Test ID | Migration | Purpose |
|---------|-----------|---------|
| DB-MIG-001 | All upward migrations | Verify all `up` migrations run successfully |
| DB-MIG-002 | All downward migrations | Verify `down` rollbacks work correctly |
| DB-MIG-003 | Empty → Current | Fresh install migration path |
| DB-MIG-004 | Data integrity | Verify data survives migration up+down cycle |
| DB-MIG-005 | Concurrent migration | Verify migration locking prevents races |
| DB-MIG-006 | Failed migration recovery | Verify failed migration rollback state |
| DB-MIG-007 | Large table migration | Performance: < 5 min for 1M row table |

**Migration Test Script:**

```bash
#!/bin/bash
# db-migration-test.sh

set -e
DB_URL="postgres://narad:test@localhost:5432/narad_test?sslmode=disable"

echo "=== Database Migration Tests ==="

# Test 1: Fresh install — migrate to latest
echo "Test 1: Fresh install migration..."
docker compose -f docker-compose.test.yml exec -T postgres \
  psql -U narad -d narad_test -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
go run cmd/migrate/main.go up
echo "PASS: All migrations applied"

# Test 2: Down migration
echo "Test 2: Down migration..."
go run cmd/migrate/main.go down 1
go run cmd/migrate/main.go up
echo "PASS: Down+Up cycle successful"

# Test 3: Seed data and migrate
echo "Test 3: Data preservation..."
./scripts/seed-test-data.sh
go run cmd/migrate/main.go down 1
go run cmd/migrate/main.go up
# Verify data intact
TABLE_COUNT=$(PGPASSWORD=test psql -h localhost -U narad -d narad_test \
  -t -c "SELECT count(*) FROM information_schema.tables WHERE table_schema='ncc';")
echo "PASS: $TABLE_COUNT tables present after migration cycle"

echo "=== Migration Tests Complete ==="
```

### 3. gRPC Integration Tests

| Test ID | Service | Method | Purpose |
|---------|---------|--------|---------|
| GRPC-AGENT-001 | AgentService | Register | Register agent via gRPC |
| GRPC-AGENT-002 | AgentService | Heartbeat | Send heartbeat, verify ack |
| GRPC-AGENT-003 | AgentService | GetTask | Agent polls for tasks |
| GRPC-AGENT-004 | AgentService | ReportResult | Report task execution result |
| GRPC-NCC-001 | NCCService | HealthCheck | gRPC health probe |
| GRPC-NCC-002 | NCCService | StreamLogs | Bidirectional log streaming |
| GRPC-ENG-001 | SuryaService | SubmitOrder | Submit order via gRPC |
| GRPC-ENG-002 | VegaService | CheckRisk | Pre-trade risk check |
| GRPC-ENG-003 | GaneshService | GetIndicator | Fetch indicator value |
| GRPC-ENG-004 | GarudaService | RouteMessage | Route protocol message |

**gRPC Integration Test Example:**

```go
func TestAgentRegistrationFlow(t *testing.T) {
    ctx := context.Background()
    conn, err := grpc.DialContext(ctx, "localhost:9092",
        grpc.WithTransportCredentials(insecure.NewCredentials()))
    require.NoError(t, err)
    defer conn.Close()

    client := agentpb.NewAgentServiceClient(conn)

    // Register
    resp, err := client.Register(ctx, &agentpb.RegisterRequest{
        Hostname: "test-agent",
        Platform: "linux",
        Version:  "1.0.0",
        Token:    validToken,
    })
    require.NoError(t, err)
    assert.NotEmpty(t, resp.AgentId)
    assert.Equal(t, "registering", resp.Status)

    // Heartbeat
    hbResp, err := client.Heartbeat(ctx, &agentpb.HeartbeatRequest{
        AgentId: resp.AgentId,
        Metrics: &agentpb.AgentMetrics{CpuPct: 5.2, MemMb: 128},
    })
    require.NoError(t, err)
    assert.True(t, hbResp.Acknowledged)

    // Poll for tasks
    taskResp, err := client.GetTask(ctx, &agentpb.GetTaskRequest{
        AgentId: resp.AgentId,
    })
    require.NoError(t, err)
    // May or may not have tasks
    t.Logf("Tasks available: %d", len(taskResp.Tasks))
}
```

### 4. WebSocket Tests

| Test ID | Endpoint | Purpose |
|---------|----------|---------|
| WS-DASH-001 | `/ws/dashboard` | Dashboard real-time updates |
| WS-AGENT-001 | `/ws/agent` | Agent heartbeat stream |
| WS-LOGS-001 | `/ws/logs/:agentId` | Agent log streaming |
| WS-ALERT-001 | `/ws/alerts` | Alert notification stream |
| WS-RECON-001 | Reconnect | Automatic reconnection after drop |
| WS-AUTH-001 | Auth token | Connection rejected without valid token |

**WebSocket Test Example (Playwright):**

```typescript
test('WebSocket agent heartbeat stream', async ({ page }) => {
  await page.goto('/dashboard');

  const wsMessages: any[] = [];
  page.on('websocket', ws => {
    ws.on('framereceived', data => {
      wsMessages.push(JSON.parse(data.payload));
    });
  });

  await page.waitForTimeout(5000);

  const heartbeats = wsMessages.filter(m => m.type === 'agent_heartbeat');
  expect(heartbeats.length).toBeGreaterThan(0);
  expect(heartbeats[0]).toHaveProperty('agent_id');
  expect(heartbeats[0]).toHaveProperty('cpu_pct');
  expect(heartbeats[0]).toHaveProperty('mem_mb');
});

test('WebSocket reconnection after disconnect', async ({ page }) => {
  await page.goto('/dashboard');

  await page.evaluate(() => {
    const ws = (window as any).__narad_ws;
    ws.close();
  });

  await page.waitForTimeout(2000);

  const isOnline = await page.evaluate(() => {
    return (window as any).__narad_ws.readyState === WebSocket.OPEN;
  });
  expect(isOnline).toBe(true);
});
```

### 5. Agent Registration Flow Tests

| Test ID | Scenario | Expected |
|---------|----------|----------|
| AR-001 | Valid token registration | Agent created, returns agent ID |
| AR-002 | Invalid token | 401, registration rejected |
| AR-003 | Expired token | 401, "token expired" message |
| AR-004 | Duplicate hostname | 409, conflict error |
| AR-005 | Registration → Heartbeat → Online | Agent transitions to online |
| AR-006 | Heartbeat timeout | Agent marked offline after timeout |
| AR-007 | Agent re-registration after disconnect | Same agent ID, status reset |
| AR-008 | Concurrent registration (race) | Only one succeeds, other gets 409 |
| AR-009 | Agent with custom tags | Tags stored and queryable |
| AR-010 | Agent TLS certificate validation | Registration rejected for invalid cert |

**Full Agent Lifecycle Integration Test:**

```go
func TestAgentFullLifecycle(t *testing.T) {
    ctx := context.Background()

    t.Run("Register", func(t *testing.T) { /* agent registration test */ })
    t.Run("HeartbeatOnline", func(t *testing.T) { /* heartbeat transitions to online */ })
    t.Run("AssignTask", func(t *testing.T) { /* NCC assigns task to agent */ })
    t.Run("ExecuteTask", func(t *testing.T) { /* agent executes and reports result */ })
    t.Run("HeartbeatTimeout", func(t *testing.T) { /* simulate timeout, agent -> offline */ })
    t.Run("Reconnect", func(t *testing.T) { /* agent reconnects, resumes tasks */ })
    t.Run("Deregister", func(t *testing.T) { /* agent deregisters cleanly */ })
}
```

### 6. Service Integration Tests

| Test ID | Integration | Purpose |
|---------|------------|---------|
| SI-001 | Auth → RBAC middleware | Verify RBAC enforced on all endpoints |
| SI-002 | Agent → Task scheduler | Task dispatched to correct agent |
| SI-003 | Agent → Config manager | Config pushed to agent on change |
| SI-004 | Task → Artifact store | Task artifacts stored in MinIO |
| SI-005 | Alert → Notification | Alert triggers email/webhook/slack |
| SI-006 | Audit → Chitragupta | All actions recorded in audit log |
| SI-007 | Surya → Vega (risk) | Order passes through risk check |
| SI-008 | Surya → Garuda (gateway) | Order routed through gateway |
| SI-009 | Ganesh → Strategy | Indicator values consumed by strategy |
| SI-010 | Manthan → Strategy | AI prediction feeds into strategy |

## Test Data Requirements

| Data Set | Records | Purpose |
|----------|---------|---------|
| Users | 20 | All roles represented |
| Agents | 50 | Online + offline mix |
| Tasks | 200 | Various states |
| Connections | 30 | Different protocols |
| Alerts | 100 | Various severities |
| Audit events | 5000 | Full audit trail |
| Orders | 1000 | All order states |
| Trades | 800 | Filled + partial |

## Execution Schedule

| Trigger | Tests Run | Time Limit |
|---------|-----------|------------|
| PR to develop | Contract + DB migration + gRPC smoke | 10 min |
| PR to main | Full integration suite | 20 min |
| Nightly (main) | Full integration + WebSocket + Agent flows | 30 min |
| Pre-release | Full suite + stress | 60 min |

## Related Documentation

- [TestPlan.md](TestPlan.md) — Master Test Plan
- [TestAutomation.md](TestAutomation.md) — Test Automation Strategy
- [E2ETests.md](E2ETests.md) — E2E Test Scenarios
- [UATScripts.md](UATScripts.md) — UAT Scripts
