# Narad Test Automation Strategy

> **Status:** Approved | **Version:** 1.0 | **Audience:** QA / Developers / DevOps

## Document Information

| Field | Value |
|-------|-------|
| Document ID | NARAD-TA-001 |
| Version | 1.0 |
| Status | Approved |
| Author | QA Lead |
| Last Updated | 2026-07-19 |

## Overview

This document defines the test automation strategy for Narad Control Center (NCC) and all AlgoIQ engines. It covers automation frameworks, coverage targets, CI/CD integration, and maintenance guidelines.

## Guiding Principles

1. **Automation First:** All regression-capable tests must be automated. Manual testing reserved for exploratory, UX, and ad-hoc validation.
2. **Shift-Left:** Automation integrated from unit test level through E2E; developers own unit tests, QA owns integration/E2E.
3. **Deterministic:** Tests must be deterministic and repeatable. No flaky tests in CI pipeline.
4. **Fast Feedback:** Unit tests < 2 minutes, integration < 10 minutes, E2E < 30 minutes in CI.
5. **Fail Fast:** Failures at lower test levels prevent promotion to higher levels.

## Technology Stack

| Layer | Tool | Framework | Language |
|-------|------|-----------|----------|
| Unit (Backend) | `go test` | testing + testify + gomock | Go |
| Unit (Frontend) | Vitest | @testing-library/react | TypeScript |
| API Testing | Playwright | Playwright Test | TypeScript |
| Integration (Go) | testcontainers-go | Docker + testcontainers | Go |
| E2E (UI) | Playwright | Playwright Test | TypeScript |
| Performance | k6 | k6 scripts | JavaScript |
| Contract Testing | Pact | Pact JS / Pact Go | TypeScript / Go |
| Visual Regression | Percy / Chromatic | Playwright screenshots | TypeScript |
| Security (SAST) | SonarQube / gosec | CI pipeline | - |
| Security (DAST) | OWASP ZAP | CI pipeline | - |
| BDD | Godog (Go Cucumber) | Gherkin | Go |

## Coverage Targets

| Component | Unit Coverage | Integration Coverage | E2E Coverage |
|-----------|--------------|---------------------|--------------|
| Core (auth, agent, task, tunnel) | >= 85% | >= 90% | P0 scenarios |
| Service (engines, gateway) | >= 80% | >= 85% | P1 scenarios |
| UI (dashboard, web console) | >= 70% | >= 75% | P0 + P1 scenarios |
| CLI (narad-cli) | >= 80% | >= 80% | Smoke scenarios |
| API (REST, gRPC) | >= 85% | >= 90% | - |

### Coverage Enforcement

```yaml
# .github/codecov.yml
coverage:
  status:
    project:
      core:
        target: 85%
        paths:
          - "ncc/**/*.go"
          - "agent/**/*.go"
      services:
        target: 80%
        paths:
          - "engines/**/*.go"
          - "gateway/**/*.go"
      ui:
        target: 70%
        paths:
          - "dashboard/**/*.{ts,tsx}"
```

## Unit Testing

### Go Backend (`go test`)

```bash
# Run all unit tests with race detection
go test -race -coverprofile=coverage.out -covermode=atomic ./...

# Run specific package
go test -race -v ./ncc/auth/...

# Generate coverage report
go tool cover -html=coverage.out -o coverage.html

# Run tests with build tags
go test -tags=unit ./...
```

**Test file conventions:**
- Files: `<name>_test.go` co-located with source
- Mocks: `//go:generate mockery --name InterfaceName`
- Table-driven tests preferred
- Use `testify/suite` for setup/teardown

**Example structure:**
```go
func TestOrderValidation(t *testing.T) {
    tests := []struct {
        name    string
        order   Order
        wantErr bool
    }{
        {"valid market order", Order{Type: Market, Qty: 100}, false},
        {"zero quantity", Order{Type: Limit, Qty: 0}, true},
        {"negative price", Order{Type: Limit, Price: -1}, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateOrder(tt.order)
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateOrder() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Frontend (Vitest / Jest)

```bash
# Run all frontend tests
cd dashboard && npm run test

# Run with coverage
cd dashboard && npm run test -- --coverage

# Run specific file
cd dashboard && npm run test -- AuthForm.test.tsx

# Watch mode (development)
cd dashboard && npm run test -- --watch
```

**Test structure:**
- `__tests__/` or co-located `*.test.{ts,tsx}`
- Use MSW for API mocking
- Use @testing-library for component tests
- Snapshot tests for stable UI components

## Integration Testing

### API Integration Tests (Playwright)

```bash
# Run API tests
cd test/api && npx playwright test

# Run with HTML report
cd test/api && npx playwright test --reporter=html

# Run specific suite
cd test/api && npx playwright test --grep "auth"

# Debug mode
cd test/api && npx playwright test --debug
```

### Go Integration Tests

```bash
# Run integration tests (requires testcontainers)
go test -tags=integration -v ./test/integration/... -count=1

# Run specific integration test
go test -tags=integration -v -run TestAgentRegistrationFlow ./test/integration/agent/...
```

**testcontainers-go setup:**
```go
func TestMain(m *testing.M) {
    ctx := context.Background()
    postgres, _ := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: testcontainers.ContainerRequest{
            Image: "postgres:16-alpine",
            Env: map[string]string{
                "POSTGRES_DB": "narad_test", "POSTGRES_USER": "narad", "POSTGRES_PASSWORD": "test",
            },
            ExposedPorts: []string{"5432/tcp"},
        },
        Started: true,
    })
    defer postgres.Terminate(ctx)
    // Run migrations, seed data, run tests
    code := m.Run()
    os.Exit(code)
}
```

## E2E Testing (Playwright)

```bash
# Install browsers
npx playwright install --with-deps chromium firefox webkit

# Run E2E tests
cd test/e2e && npx playwright test

# Run with UI
cd test/e2e && npx playwright test --ui

# Run specific browser
cd test/e2e && npx playwright test --project=chromium

# Generate tests (codegen)
npx playwright codegen https://ncc.company.com
```

### E2E Configuration

```typescript
// test/e2e/playwright.config.ts
export default defineConfig({
  testDir: './specs',
  timeout: 60000,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 2 : undefined,
  reporter: [['html'], ['junit', { outputFile: 'results.xml' }]],
  use: {
    baseURL: process.env.E2E_BASE_URL || 'http://localhost:8080',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    { name: 'firefox', use: { ...devices['Desktop Firefox'] } },
  ],
});
```

## CI/CD Integration

### Pipeline Structure

```
Push/PR Created
    |
    v
[Lint & Format Check] (2 min)
    |
    v
[Unit Tests — Go] (3 min)    [Unit Tests — Frontend] (3 min)    [SAST Scan] (2 min)
    |
    v
[Integration Tests] (10 min)
    |
    v
[API Tests] (8 min)
    |
    v
[E2E Tests] (15 min)         [Performance Smoke] (5 min)
    |
    v
[Build & Push Artifacts]
```

### GitHub Actions Example

```yaml
name: Test Suite
on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: golangci/golangci-lint-action@v5
      - run: cd dashboard && npm ci && npm run lint

  unit-go:
    needs: lint
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23" }
      - run: go test -race -coverprofile=coverage.out -covermode=atomic ./...
      - run: go tool cover -func=coverage.out
      - uses: codecov/codecov-action@v4

  unit-frontend:
    needs: lint
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: 20 }
      - run: cd dashboard && npm ci && npm run test -- --coverage

  integration:
    needs: [unit-go, unit-frontend]
    runs-on: ubuntu-24.04
    services:
      postgres:
        image: postgres:16-alpine
        env: { POSTGRES_DB: narad_test, POSTGRES_USER: narad, POSTGRES_PASSWORD: test }
        ports: ["5432:5432"]
      redis:
        image: redis:7-alpine
        ports: ["6379:6379"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.23" }
      - run: go test -tags=integration ./test/integration/... -v -count=1

  e2e:
    needs: integration
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - run: docker compose -f docker-compose.test.yml up -d
      - run: ./scripts/wait-for-health.sh
      - run: cd test/e2e && npx playwright test
      - uses: actions/upload-artifact@v4
        if: failure()
        with: { name: e2e-report, path: test/e2e/playwright-report/ }
```

## Test Data Management

```bash
# Seed test data
./scripts/seed-test-data.sh --env ci --scenario smoke

# Reset to clean state
./scripts/reset-test-data.sh --env ci

# Generate synthetic data
go run scripts/generate-test-data.go --records 10000 --output test/fixtures/
```

## Flaky Test Management

| Threshold | Action |
|-----------|--------|
| 1 flaky failure | Log and monitor |
| 3 flaky failures in a week | Create Jira ticket; mark as `@flaky` |
| 5 flaky failures in a week | Quarantine test (skip in CI) + fix within sprint |
| Flaky in production pipeline | Immediate quarantine + fix within 24 hours |

```bash
# Detect flaky tests
cd test/e2e && npx playwright test --repeat-each 5

# Quarantine a test
# Add tag: test.skip('flaky', async () => { ... });
```

## Maintenance Guidelines

1. **Test ownership:** Developer owns unit tests for their code. QA owns integration and E2E tests.
2. **Review requirement:** Test code requires same review rigor as production code.
3. **Refactoring:** When refactoring production code, update tests simultaneously.
4. **Deprecation:** Mark tests for deprecated features as `@deprecated` for one release before removal.
5. **New features:** No feature merges without corresponding automated tests.

## Related Documentation

- [TestPlan.md](TestPlan.md) — Master Test Plan
- [IntegrationTests.md](IntegrationTests.md) — Integration Test Plan
- [E2ETests.md](E2ETests.md) — E2E Test Scenarios
- [UATScripts.md](UATScripts.md) — UAT Scripts
