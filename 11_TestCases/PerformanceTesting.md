# Narad Performance Testing Specification

## Table of Contents

1. [Performance Test Types](#performance-test-types)
2. [Key Metrics and Thresholds](#key-metrics-and-thresholds)
3. [Test Scenarios](#test-scenarios)
4. [Load Generation Strategy](#load-generation-strategy)
5. [Performance Test Environment](#performance-test-environment)
6. [Results Analysis Criteria](#results-analysis-criteria)
7. [Pass/Fail Criteria](#passfail-criteria)
8. [Recommended Tools](#recommended-tools)

---

## Performance Test Types

### Test Type Matrix

| Test Type | Purpose | Frequency | Duration | Load Profile |
|-----------|---------|-----------|----------|-------------|
| **Load Test** | Validate system behavior under expected load | Weekly | 1-2 hours | Steady ramp to 100% of expected peak |
| **Stress Test** | Find breaking point and recovery behavior | Per release | 2-4 hours | Ramp beyond 100% until failure |
| **Endurance Test** | Detect memory leaks, resource exhaustion over time | Per release | 8-24 hours | 70% of expected peak, sustained |
| **Spike Test** | Validate behavior under sudden traffic surges | Per release | 1 hour | Instant spike to 3x peak, hold 5 min, recover |
| **Scalability Test** | Verify linear scaling with resources | Per release | 2-3 hours | Fixed load, vary pod count from 1 to max |
| **Baseline Test** | Establish performance baseline after changes | Weekly / On major change | 30 min | Single user, measure raw latency |
| **Capacity Test** | Determine max capacity at acceptable latency | Pre-production | 4 hours | Incremental ramp until SLO violation |

### Load Profiles

```
Profile 1: Normal Business Hours
  ┌─┐      ┌─┐      ┌─┐
  │ │ ┌──┐ │ │ ┌──┐ │ │ ┌──┐
──┘ └─┘  └─┘ └─┘  └─┘ └─┘  └────────
  100 RPS base, sine wave +-20 RPS, 5 min period

Profile 2: Peak Hours
  ┌──────────┐
  │          │          ┌──────────┐
──┘          └──────────┘          └────
  500 RPS peak, stays for 1 hour, drops to 200 RPS

Profile 3: Spike Event
  ┌─┐
  │ │
  │ │
──┘ └─────────────────────────────
  1500 RPS instant spike, hold 5 min, return to 100 RPS
```

---

## Key Metrics and Thresholds

### API Performance Metrics

| Metric | Target | Warning Threshold | Critical Threshold | Measurement |
|--------|--------|-------------------|-------------------|-------------|
| **p50 Latency** | < 50ms | > 100ms | > 200ms | 1-min rolling window |
| **p95 Latency** | < 200ms | > 500ms | > 1000ms | 1-min rolling window |
| **p99 Latency** | < 500ms | > 1000ms | > 2000ms | 1-min rolling window |
| **Requests Per Second** | 500 RPS (sustained) | N/A | N/A | Average over test |
| **Error Rate** | < 0.1% | > 1% | > 5% | Per test phase |
| **Time to First Byte** | < 100ms | > 200ms | > 500ms | p95 |

### Agent Communication Metrics

| Metric | Target | Warning | Critical | Notes |
|--------|--------|---------|----------|-------|
| **Agent Connect Time** | < 2s | > 5s | > 10s | Time to establish gRPC connection |
| **Heartbeat Latency** | < 100ms | > 500ms | > 2000ms | Round-trip time |
| **Max Concurrent Agents** | 1000 | N/A | N/A | Per NCC instance (3 instances) |
| **Agent Reconnect Rate** | < 5/min | > 20/min | > 50/min | During normal operation |
| **Command Dispatch Time** | < 200ms | > 1s | > 5s | From NCC to agent receipt |

### Task Execution Metrics

| Metric | Target | Warning | Critical | Notes |
|--------|--------|---------|----------|-------|
| **Task Queue Time** | < 5s | > 30s | > 60s | Wait time before dispatch |
| **Task Execution Time** | Varies by type | > 2x baseline | > 5x baseline | Per task type |
| **Task Throughput** | 100 tasks/min | < 50/min | < 10/min | Completed tasks |
| **Task Failure Rate** | < 1% | > 5% | > 10% | Excluding task logic errors |
| **Task Scheduling Latency** | < 100ms | > 500ms | > 1000ms | Create to scheduled state |

### Database Metrics

| Metric | Target | Warning | Critical | Notes |
|--------|--------|---------|----------|-------|
| **Query p95 Latency** | < 50ms | > 100ms | > 500ms | All query types |
| **Write Transaction p95** | < 100ms | > 250ms | > 1000ms | INSERT/UPDATE/DELETE |
| **Connection Pool Utilization** | < 70% | > 80% | > 90% | Active / total connections |
| **Cache Hit Ratio** | > 95% | < 90% | < 80% | PostgreSQL buffer cache |
| **Replication Lag** | < 1s | > 5s | > 30s | Primary to replica |
| **Transaction Rate** | > 1000 TPS | < 500 TPS | < 100 TPS | Commits per second |

### System Resource Metrics

| Metric | Target | Warning | Critical | Notes |
|--------|--------|---------|----------|-------|
| **CPU Utilization** | < 70% | > 80% | > 90% | Per NCC pod |
| **Memory Utilization** | < 75% | > 85% | > 95% | Of container limit |
| **Disk I/O Latency** | < 10ms | > 50ms | > 100ms | p95 await |
| **Network Throughput** | < 70% of bandwidth | > 80% | > 90% | Per NIC |
| **File Descriptors** | < 50% of limit | > 70% | > 85% | Open FDs |
| **Goroutines** | < 10000 | > 50000 | > 100000 | Per NCC instance |
| **GC Pause Time** | < 10ms | > 50ms | > 100ms | Go GC p99 |

---

## Test Scenarios

### Module 1: Authentication & API Gateway

| ID | Scenario | Type | Virtual Users | Duration | Ramp | Target RPS |
|----|----------|------|---------------|----------|------|-----------|
| PERF-AUTH-01 | Login throughput | Load | 100 → 500 | 30 min | 5 min ramp-up | 300 |
| PERF-AUTH-02 | Token refresh rate | Load | 200 | 15 min | Immediate | 200 |
| PERF-AUTH-03 | Concurrent login burst | Spike | 1000 | 5 min | Instant | 1000 |
| PERF-AUTH-04 | Authenticated API access | Endurance | 300 | 4 hours | 2 min ramp-up | 300 |
| PERF-AUTH-05 | RBAC permission check latency | Load | 500 | 20 min | 2 min ramp-up | 500 |

### Module 2: Agent Management

| ID | Scenario | Type | Agents | Duration | Description |
|----|----------|------|--------|----------|-------------|
| PERF-AGENT-01 | Agent registration burst | Spike | 200 → 1000 | 10 min | Mass agent registration |
| PERF-AGENT-02 | Steady-state heartbeats | Endurance | 500 | 8 hours | 500 agents sending heartbeat every 30s |
| PERF-AGENT-03 | Agent configuration push | Load | 500 | 15 min | Push config to all agents simultaneously |
| PERF-AGENT-04 | Agent disconnect/reconnect storm | Stress | 500 | 20 min | 80% disconnect, then reconnect within 60s |
| PERF-AGENT-05 | Max concurrent agents | Stress | Ramp 100/min | Until failure | Find max connected agents limit |

### Module 3: Task Scheduling & Execution

| ID | Scenario | Type | Tasks | Duration | Description |
|----|----------|------|-------|----------|-------------|
| PERF-TASK-01 | Task creation throughput | Load | 50/sec | 30 min | Continuous task creation |
| PERF-TASK-02 | Concurrent task execution | Load | 100 concurrent | 30 min | 100 tasks running simultaneously |
| PERF-TASK-03 | Task queue depth recovery | Stress | 10,000 queued | 1 hour | Queue 10k tasks, then scale agents, measure drain time |
| PERF-TASK-04 | Large task dispatch | Load | 100/min | 20 min | Tasks with large payloads (1MB+) |
| PERF-TASK-05 | Task retry storm | Stress | 500 failing | 15 min | All tasks fail → retry logic stress |
| PERF-TASK-06 | Mixed workload | Endurance | Varies | 8 hours | Mix of short, medium, long tasks |

### Module 4: Artifact Management

| ID | Scenario | Type | Size | Duration | Description |
|----|----------|------|------|----------|-------------|
| PERF-ART-01 | Small artifact upload throughput | Load | 1 MB | 30 min | 100 uploads/min |
| PERF-ART-02 | Large artifact upload | Load | 1 GB | Per upload | Single large file, measure throughput |
| PERF-ART-03 | Concurrent large uploads | Stress | 1 GB x 10 | Until complete | 10 simultaneous large uploads |
| PERF-ART-04 | Artifact download throughput | Load | 100 MB | 20 min | 50 concurrent downloads |
| PERF-ART-05 | Artifact streaming (log tail) | Endurance | Stream | 4 hours | Continuous log streaming from agents |

### Module 5: API Endpoints (High Throughput)

| ID | Scenario | Endpoints | Target RPS | Duration |
|----|----------|-----------|-----------|----------|
| PERF-API-01 | GET /agents list | `/api/v1/agents` | 200 | 15 min |
| PERF-API-02 | GET /tasks list with filter | `/api/v1/tasks?status=*` | 300 | 15 min |
| PERF-API-03 | POST /tasks create | `/api/v1/tasks` | 100 | 20 min |
| PERF-API-04 | GET /tasks/{id} detail | `/api/v1/tasks/{id}` | 500 | 15 min |
| PERF-API-05 | GET /artifacts list | `/api/v1/artifacts` | 200 | 10 min |
| PERF-API-06 | Mixed read/write workload | All | 400 combined | 30 min |

### Module 6: Database Under Load

| ID | Scenario | Type | Duration | Description |
|----|----------|------|----------|-------------|
| PERF-DB-01 | Heavy write throughput | Stress | 30 min | 1000 writes/sec (task creation, status updates) |
| PERF-DB-02 | Heavy read throughput | Load | 20 min | 5000 reads/sec (agent listings, task queries) |
| PERF-DB-03 | Concurrent read/write mix | Load | 30 min | 70% read / 30% write at 3000 ops/sec |
| PERF-DB-04 | Long-running query impact | Stress | 15 min | Generate report queries while normal load runs |
| PERF-DB-05 | Connection pool exhaustion | Stress | Until failure | Ramp connections until pool exhausted |

### Module 7: WebSocket / Real-time

| ID | Scenario | Type | Connections | Duration | Description |
|----|----------|------|-------------|----------|-------------|
| PERF-WS-01 | Agent log streaming | Load | 100 | 30 min | 100 agents streaming logs |
| PERF-WS-02 | UI dashboard refreshes | Load | 200 | 20 min | 200 concurrent dashboard sessions |
| PERF-WS-03 | Max concurrent WebSocket | Stress | Ramp 50/min | Until failure | Find max WS connections |
| PERF-WS-04 | Message broadcast throughput | Load | 500 | 15 min | NCC broadcasting to all connected clients |

---

## Load Generation Strategy

### Load Generator Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Load Generator Cluster                  │
│                                                          │
│  ┌────────────────┐  ┌────────────────┐                 │
│  │  k6 Controller │  │ k6 Worker 1    │                 │
│  │  (Orchestrator)│  │ (Load Gen)     │                 │
│  └───────┬────────┘  └───────┬────────┘                 │
│          │                    │                          │
│  ┌───────▼────────┐  ┌───────▼────────┐                 │
│  │ k6 Worker 2    │  │ k6 Worker 3    │  ... more       │
│  │ (Load Gen)     │  │ (Load Gen)     │                 │
│  └────────────────┘  └────────────────┘                 │
│                                                          │
│  ┌────────────────────────────────────────────┐         │
│  │         InfluxDB / Prometheus               │         │
│  │         (k6 results + app metrics)          │         │
│  └────────────────────────────────────────────┘         │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                 System Under Test (SUT)                   │
│                                                          │
│    NCC (3 pods) → PostgreSQL → Redis → MinIO             │
└─────────────────────────────────────────────────────────┘
```

### k6 Execution Configuration

```json
{
  "execution": {
    "scenarios": {
      "ramp_up_load": {
        "executor": "ramping-vus",
        "startVUs": 0,
        "stages": [
          { "duration": "2m", "target": 100 },
          { "duration": "5m", "target": 100 },
          { "duration": "3m", "target": 300 },
          { "duration": "10m", "target": 300 },
          { "duration": "2m", "target": 500 },
          { "duration": "10m", "target": 500 },
          { "duration": "3m", "target": 0 }
        ]
      },
      "spike_test": {
        "executor": "ramping-arrival-rate",
        "startRate": 100,
        "timeUnit": "1s",
        "preAllocatedVUs": 50,
        "maxVUs": 2000,
        "stages": [
          { "duration": "1m", "target": 100 },
          { "duration": "10s", "target": 1500 },
          { "duration": "5m", "target": 1500 },
          { "duration": "1m", "target": 100 }
        ]
      },
      "endurance_test": {
        "executor": "constant-arrival-rate",
        "rate": 350,
        "timeUnit": "1s",
        "duration": "8h",
        "preAllocatedVUs": 100,
        "maxVUs": 500
      }
    }
  },
  "thresholds": {
    "http_req_duration": ["p(95)<200", "p(99)<500"],
    "http_req_failed": ["rate<0.001"],
    "http_reqs": ["rate>450"],
    "checks": ["rate>0.99"]
  }
}
```

### k6 Test Script Structure

```javascript
import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Trend, Counter, Rate, Gauge } from 'k6/metrics';

const loginTrend = new Trend('login_duration');
const taskCreateTrend = new Trend('task_create_duration');
const agentListTrend = new Trend('agent_list_duration');

const errorRate = new Rate('errors');
const taskCreateCounter = new Counter('tasks_created');

const BASE_URL = 'https://ncc-perf.narad.example.com';

export function setup() {
  const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, JSON.stringify({
    email: 'perf-test@narad.io',
    password: 'perf-test-password',
  }), { headers: { 'Content-Type': 'application/json' } });

  const token = loginRes.json('access_token');
  return { token };
}

export default function (data) {
  const headers = {
    'Authorization': `Bearer ${data.token}`,
    'Content-Type': 'application/json',
  };

  group('Agent List', () => {
    const res = http.get(`${BASE_URL}/api/v1/agents?limit=50`, { headers, tags: { name: 'AgentList' } });
    agentListTrend.add(res.timings.duration);
    check(res, { 'Agent list OK': (r) => r.status === 200 });
  });

  group('Task Create', () => {
    const payload = JSON.stringify({
      name: `perf-test-${__VU}-${__ITER}`,
      type: 'shell',
      config: { command: 'echo hello' },
      priority: 'normal',
    });
    const res = http.post(`${BASE_URL}/api/v1/tasks`, payload, { headers, tags: { name: 'TaskCreate' } });
    taskCreateTrend.add(res.timings.duration);
    const ok = check(res, { 'Task created': (r) => r.status === 201 });
    if (ok) taskCreateCounter.add(1);
  });

  group('Metrics', () => {
    http.get(`${BASE_URL}/api/v1/metrics/summary`, { headers, tags: { name: 'MetricsSummary' } });
  });

  sleep(Math.random() * 3 + 1);
}

export function teardown(data) {
  http.post(`${BASE_URL}/api/v1/auth/logout`, null, {
    headers: { 'Authorization': `Bearer ${data.token}` },
  });
}
```

### Load Generation Best Practices

1. **Warm-up period:** 2-5 minutes of gradual ramp (excluded from results)
2. **Think time:** Realistic delays between user actions (randomized 1-5 seconds)
3. **Data randomization:** Avoid caching effects by varying query parameters
4. **Token refresh:** Simulate real token lifecycle in endurance tests
5. **Error handling:** Continue test on non-critical errors, log for analysis
6. **Cooldown:** Gradual ramp-down period (excluded from results)
7. **Unique data:** Use unique task names, agent IDs to avoid conflicts

---

## Performance Test Environment

### Environment Specification

| Component | Spec | Notes |
|-----------|------|-------|
| **NCC** | 3 pods × 4 vCPU, 8GB RAM | Matches production |
| **PostgreSQL** | 1 primary × 4 vCPU, 16GB RAM, 500GB SSD | Matches production |
| **PostgreSQL Replica** | 1 replica × 4 vCPU, 16GB RAM | Read scaling |
| **Redis** | 1 primary × 2 vCPU, 4GB RAM | Matches production |
| **MinIO** | 1 instance × 2 vCPU, 4GB RAM, 500GB disk | Matches production |
| **Kubernetes** | 3 worker nodes × 8 vCPU, 32GB RAM | Dedicated cluster |
| **Network** | 10 Gbps internal | Same as production VPC |
| **Region** | us-east-1 | Same as production |

### Environment Isolation

```
Production VPC
├── Production EKS Cluster
└── (NOT shared with performance testing)

Performance VPC
├── Performance EKS Cluster (dedicated)
│   ├── narad-ncc (3 pods)
│   ├── narad-postgres
│   ├── narad-redis
│   └── narad-minio
├── Load Generator VMs (4 × 4 vCPU, 8GB)
└── Monitoring (Prometheus + Grafana)

Tooling VPC
└── k6 Controller + Results DB (InfluxDB)
```

### Pre-Test Environment Checklist

- [ ] Environment provisioned at production scale
- [ ] All services healthy (verified via health endpoints)
- [ ] Test data seeded (at least 100 organizations, 500 agents, 10,000 tasks)
- [ ] Database backups completed (for restore if needed)
- [ ] Monitoring dashboards configured and accessible
- [ ] Load generators tested and reachable
- [ ] Network latency between load generators and SUT measured (< 5ms LAN)
- [ ] All feature flags and rate limits set to production values
- [ ] Notification services configured (or disabled to avoid spam)
- [ ] Alert rules silenced during test (to avoid false alerts)

### Post-Test Environment Checklist

- [ ] All test metrics exported to analysis tools
- [ ] Resource usage returned to baseline
- [ ] Test data cleaned up
- [ ] Database restored if needed
- [ ] Alert rules re-enabled
- [ ] Test report generated

---

## Results Analysis Criteria

### Analysis Dimensions

| Dimension | Metrics Analyzed | Visualization | Target Audience |
|-----------|-----------------|---------------|-----------------|
| **Latency** | p50, p95, p99, max, avg by endpoint | Percentile graphs over time | Developers, SRE |
| **Throughput** | RPS, TPS, tasks/min vs. latency | Throughput-latency correlation | SRE, Architects |
| **Error Rate** | Error count, error type distribution | Error rate over time | QA, SRE |
| **Resource Usage** | CPU, memory, disk, network per pod | Resource graphs, correlation | SRE, DevOps |
| **Saturation Point** | RPS at which latency exceeds threshold | Capacity curve | Architects |
| **Recovery Time** | Time from spike end to p95 < 200ms | Recovery graph | SRE |

### Performance Data Collection

```
Source                                   → Storage        → Analysis
─────────────────────────────────────────────────────────────────
k6 (test metrics)                        → InfluxDB        → Grafana dashboard
NCC application (/metrics)               → Prometheus      → Grafana dashboard
PostgreSQL exporter                      → Prometheus      → Grafana dashboard
Redis exporter                           → Prometheus      → Grafana dashboard
Node exporter (system)                   → Prometheus      → Grafana dashboard
Kubernetes metrics (kube-state-metrics)  → Prometheus      → Grafana dashboard
k6 HTML report                           → Artifacts       → Developer review
Application logs (during test)           → Loki            → Log analysis
```

### Correlation Analysis

The following correlations MUST be analyzed for each test:

1. **Latency vs. Throughput:** Is latency linear or exponential as throughput increases?
2. **Error Rate vs. Load:** At what load level do errors begin to appear?
3. **CPU vs. Throughput:** Is CPU utilization proportional to throughput?
4. **Memory vs. Time:** Is there a memory leak (continuous growth over time)?
5. **DB Connections vs. Latency:** Does connection pool saturation correlate with latency spikes?
6. **GC Events vs. Latency:** Do GC pauses cause latency spikes?

### Anomaly Detection

| Anomaly | Symptom | Investigation |
|---------|---------|--------------|
| Latency spike without load increase | External dependency slow (DB, Redis, network) | Check dependency metrics at spike time |
| Error burst at specific load level | Resource limit reached | Check connection pool, file descriptors, memory |
| Memory growth over time | Memory leak | Profile heap, check goroutine count |
| Periodic latency spikes | GC pauses, cron jobs, cache expiry | Check GC logs, scheduled tasks |
| Throughput plateau despite low CPU | I/O bottleneck or lock contention | Profile I/O, check lock contention |

---

## Pass/Fail Criteria

### Overall Test Pass/Fail

| Test Type | Pass Criteria | Fail Criteria |
|-----------|--------------|--------------|
| **Load Test** | All metrics within warning thresholds for duration | Any critical threshold breached for > 5 minutes |
| **Stress Test** | System recovers within 2 minutes after load reduced; no crashes | Crash requiring restart; recovery > 5 minutes |
| **Endurance Test** | No resource exhaustion; no memory leaks; all metrics stable | Memory growth > 20% of limit; degraded performance over time |
| **Spike Test** | p95 latency returns to < 500ms within 60s of spike end | Sustained degradation > 2 minutes after spike |
| **Scalability Test** | Throughput scales >= 80% linearly with pod count | < 50% linear scaling; negative scaling |
| **Baseline Test** | No more than 10% degradation from previous baseline | > 10% regression without explainable cause |

### Per-Scenario Pass/Fail

| Metric | Pass | Conditional Pass | Fail |
|--------|------|-----------------|------|
| p95 Latency | < 200ms | 200ms - 500ms (requires investigation) | > 500ms |
| Error Rate | < 0.1% | 0.1% - 1% (requires RCA) | > 1% |
| CPU Usage | < 70% | 70% - 85% (requires review) | > 85% sustained |
| Memory Usage | < 75% | 75% - 90% (requires review) | > 90% sustained |
| DB Conn Pool | < 70% | 70% - 85% | > 85% |
| Throughput | > 80% of target | 50% - 80% | < 50% of target |

### Performance Regression Criteria

A release is blocked if:

1. **Any** critical metric threshold is breached and cannot be resolved
2. **Any** endpoint shows > 50% latency increase from previous release without justification
3. **Throughput** drops > 20% from previous release
4. **Memory leak** is detected in endurance test
5. **New** error patterns emerge under load that were not present before

### Sign-off Matrix

| Role | Sign-off Required For |
|------|----------------------|
| **Performance Engineer** | All test types - technical approval |
| **SRE Lead** | Stress, endurance, capacity tests - operational approval |
| **Engineering Manager** | Pre-release performance report - release approval |
| **Product Owner** | Performance SLA compliance for customer-facing features |

---

## Recommended Tools

### Primary Tools

| Tool | Version | Purpose | License | Why Chosen |
|------|---------|---------|---------|------------|
| **k6** | 0.50+ | Load generation, performance test scripting | Open Source (AGPL) | Code-first, JavaScript scripting, native Prometheus integration, cloud execution |
| **Grafana k6** | Cloud | Distributed test execution, result storage | Commercial (free tier) | Multi-region load generation, trend analysis, team collaboration |

### Supplementary Tools

| Tool | Version | Purpose | When to Use |
|------|---------|---------|-------------|
| **JMeter** | 5.6+ | Complex protocol testing, GUI-based scenarios | JDBC testing, JMS, complex correlation extraction |
| **wrk2** | 4.x | Micro-benchmarks, constant-throughput testing | Quick single-endpoint latency tests, coordinated omission correction |
| **hey** | 0.1.4 | Quick HTTP benchmarking | Ad-hoc developer testing |
| **vegeta** | 12.11+ | HTTP load testing as a library | Go-native testing, pipeline integration |
| **ghz** | 0.120+ | gRPC load testing | Agent gRPC performance testing |
| **pgbench** | 16+ | PostgreSQL benchmarking | Database-level TPS testing |
| **redis-benchmark** | 7+ | Redis performance testing | Redis throughput testing |

### Analysis and Visualization Tools

| Tool | Purpose |
|------|---------|
| **Grafana** | Real-time dashboards during test, post-test analysis |
| **Prometheus** | Metrics collection from SUT |
| **k6 Cloud / InfluxDB** | k6 test result storage and trending |
| **pyroscope** | Continuous profiling (CPU, memory, allocations) |
| **pprof** | Go profiling (CPU, heap, goroutine, mutex) |
| **Loki** | Log correlation during test |
| **Jaeger** | Trace analysis for slow requests during test |

### Tool Configuration Matrix

```bash
# k6 - Primary load testing
k6 run --out json=results.json --out influxdb=http://influxdb:8086/k6 script.js

# ghz - gRPC load testing
ghz --insecure \
  --proto narad/v1/connect.proto \
  --call narad.v1.ConnectService/Connect \
  --total 10000 \
  --concurrency 50 \
  --connections 10 \
  ncc-perf.narad.example.com:9090

# pgbench - Database benchmarking
pgbench -h postgres-perf -U narad -d narad \
  -c 50 -j 4 -T 600 \
  -P 30 --progress-timestamp \
  -f queries.sql

# wrk2 - Constant throughput latency testing
wrk2 -t 4 -c 100 -d 60s -R 500 --latency \
  -H "Authorization: Bearer ${TOKEN}" \
  https://ncc-perf.narad.example.com/api/v1/agents

# vegeta - HTTP attack
echo "GET https://ncc-perf.narad.example.com/api/v1/health" | \
  vegeta attack -rate=1000 -duration=60s | \
  vegeta report -type=text
```

### CI Integration for Performance

```yaml
# GitHub Actions - Performance Baseline Job
perf-baseline:
  runs-on: ubuntu-24.04
  if: github.ref == 'refs/heads/main'
  needs: [deploy-staging]
  steps:
    - name: Run Performance Baseline
      run: |
        k6 run scripts/baseline.js \
          --out json=perf-baseline.json \
          -e BASE_URL=https://ncc-staging.narad.example.com

    - name: Compare with Previous Baseline
      run: |
        ./scripts/compare-baseline.sh perf-baseline.json

    - name: Report Results
      uses: actions/upload-artifact@v4
      with:
        name: perf-baseline-report
        path: perf-baseline.json

    - name: Check for Regression
      run: |
        python ./scripts/perf-regression-check.py perf-baseline.json
```

### Performance Test Runbook

```bash
#!/bin/bash
# Execute a full performance test suite

set -euo pipefail

TEST_DATE=$(date +%Y%m%d_%H%M)
RESULTS_DIR="./results/${TEST_DATE}"
mkdir -p "$RESULTS_DIR"

echo "=== Narad Performance Test Suite ==="
echo "Date: $(date)"
echo "Environment: ${PERF_ENV:-staging}"
echo ""

# 1. Baseline Test
echo "[1/6] Running Baseline Test..."
k6 run scripts/baseline.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/baseline.json" \
  -e BASE_URL="${BASE_URL}"

# 2. Load Test
echo "[2/6] Running Load Test..."
k6 run scripts/load-test.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/load-test.json" \
  -e BASE_URL="${BASE_URL}"

# 3. Stress Test
echo "[3/6] Running Stress Test..."
k6 run scripts/stress-test.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/stress-test.json" \
  -e BASE_URL="${BASE_URL}"

# 4. Spike Test
echo "[4/6] Running Spike Test..."
k6 run scripts/spike-test.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/spike-test.json" \
  -e BASE_URL="${BASE_URL}"

# 5. Endurance Test
echo "[5/6] Running Endurance Test (4 hours)..."
k6 run scripts/endurance-test.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/endurance-test.json" \
  -e BASE_URL="${BASE_URL}" &

# 6. Agent Load Test
echo "[6/6] Running Agent Connectivity Test..."
k6 run scripts/agent-load-test.js \
  --tag testid="${TEST_DATE}" \
  --out "json=${RESULTS_DIR}/agent-test.json" \
  -e BASE_URL="${BASE_URL}"

wait

# Generate Report
echo "Generating performance report..."
python scripts/generate-perf-report.py \
  --results-dir "$RESULTS_DIR" \
  --output "${RESULTS_DIR}/report.md"

echo "=== Performance Test Suite Complete ==="
echo "Report: ${RESULTS_DIR}/report.md"
```
