# Narad - Load Testing Specification

## Document Information

| Field | Value |
|---|---|
| Project | Narad - Distributed Agent Management System |
| Document Type | Load Testing Specification |
| Version | 1.0.0 |
| Last Updated | 2026-07-17 |
| Owner | Performance Engineering Team |
| Load Testing Tool | k6 (primary) / vegeta (secondary) |

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Load Test Scenarios](#2-load-test-scenarios)
3. [Concurrent Connection Tests](#3-concurrent-connection-tests)
4. [Throughput Tests](#4-throughput-tests)
5. [Latency Under Load](#5-latency-under-load)
6. [Resource Utilization Under Load](#6-resource-utilization-under-load)
7. [Soak Testing (24-Hour)](#7-soak-testing-24-hour)
8. [Spike Testing](#8-spike-testing)
9. [Capacity Planning Thresholds](#9-capacity-planning-thresholds)
10. [Load Generation Tools & Scripts](#10-load-generation-tools--scripts)
11. [Reporting Format](#11-reporting-format)
12. [Test Environment Specification](#12-test-environment-specification)

---

## 1. Introduction

### 1.1 Purpose

This document defines the comprehensive load testing strategy for the Narad Distributed Agent Management System. Load testing validates that the system meets performance requirements under expected and peak load conditions, identifies bottlenecks, and establishes capacity planning baselines.

### 1.2 Performance Requirements (from SRS)

| ID | Requirement | Target |
|---|---|---|
| PERF-001 | API response time (p95) | < 200 ms |
| PERF-003 | Agent heartbeat processing throughput | 10,000/sec per CC instance |
| PERF-004 | Metrics ingestion throughput | 100,000 data points/sec |
| PERF-005 | Dashboard rendering with 10,000 servers | < 3 seconds |
| PERF-006 | Concurrent WebSocket connections | 10,000 per CC instance |
| PERF-007 | Database query response (p95) | < 50 ms |

### 1.3 Load Test Objectives

| Objective | Measurement |
|---|---|
| Determine maximum throughput before degradation | Requests/sec at p95 > 200ms |
| Identify system bottlenecks | Resource saturation points |
| Verify horizontal scaling efficiency | Throughput vs. instance count linearity |
| Establish capacity planning baselines | Resources per 1,000 agents |
| Validate stability under sustained load | 24-hour soak test pass |
| Verify recovery from load spikes | Response time recovery after spike |
| Ensure no memory leaks under load | Memory trend over 24 hours |

---

## 2. Load Test Scenarios

### 2.1 Scenario Overview

| Scenario ID | Name | Description | Target Load | Duration |
|---|---|---|---|---|
| **LS-01** | Baseline / Smoke | Verify system operates under minimal load | 10 agents, 10 req/s | 5 minutes |
| **LS-02** | Expected Load | Simulate normal production load | 1,000 agents, 100 req/s | 30 minutes |
| **LS-03** | Peak Load (2x) | Simulate 2x expected peak | 2,000 agents, 200 req/s | 30 minutes |
| **LS-04** | Peak Load (5x) | Simulate 5x expected peak (stress test) | 5,000 agents, 500 req/s | 15 minutes |
| **LS-05** | Breakpoint Test | Find system breaking point | Gradually increase until failure | Until break |
| **LS-06** | Soak Test | Sustained expected load | 1,000 agents, 100 req/s | 24 hours |
| **LS-07** | Spike Test | Sudden load spikes | 100 → 5,000 agents in 30s | 15 minutes |
| **LS-08** | Concurrent Connections | Max WebSocket connections | 10,000 WS connections | 30 minutes |
| **LS-09** | API Endpoint Load | Individual endpoint throughput | Per-endpoint max | 5 min each |
| **LS-10** | Metrics Ingestion | High-volume metric writes | 100,000 points/sec | 30 minutes |
| **LS-11** | Heartbeat Processing | High-frequency heartbeats | 10,000 heartbeats/sec | 15 minutes |
| **LS-12** | Mixed Workload | Realistic mixed read/write | Varied | 1 hour |

### 2.2 Load Profile Definition

Each scenario defines a **Virtual User (VU)** profile:

```
VU Profile: {
  stages: [duration, target VUs],
  rampUp: duration,
  steadyState: duration,
  rampDown: duration
}
```

| Scenario | Ramp-Up | Steady State | Ramp-Down | Max VUs |
|---|---|---|---|---|
| LS-01 Baseline | 30s | 5 min | 30s | 10 |
| LS-02 Expected | 2 min | 30 min | 1 min | 100 |
| LS-03 Peak 2x | 3 min | 30 min | 1 min | 200 |
| LS-04 Peak 5x | 5 min | 15 min | 1 min | 500 |
| LS-05 Breakpoint | 15 min (linearly increasing) | N/A | N/A | 1000 |
| LS-06 Soak | 5 min | 24 hours | 2 min | 100 |
| LS-07 Spike | 30s spike to 500, hold 2 min, back to 10 | | | 500 |
| LS-08 Connections | 5 min | 30 min | 2 min | 10,000 |
| LS-09 API Per-Endpoint | 1 min | 5 min | 30s | 50 |
| LS-10 Metrics | 2 min | 30 min | 1 min | 200 |
| LS-11 Heartbeat | 2 min | 15 min | 1 min | 500 |
| LS-12 Mixed | 3 min | 60 min | 2 min | 150 |

---

## 3. Concurrent Connection Tests

### 3.1 WebSocket Connection Test (LS-08)

**Objective**: Verify the Control Center can maintain 10,000 concurrent WebSocket connections (simulated agents).

**Test Configuration**:

| Parameter | Value |
|---|---|
| Target connections | 10,000 |
| Ramp-up rate | 100 connections/second |
| Connection hold time | 30 minutes |
| Heartbeat interval per connection | 30 seconds |
| Message size (heartbeat) | ~500 bytes |
| Heartbeat response required | Yes (round-trip time measured) |

**Success Criteria**:

| Metric | Threshold |
|---|---|
| All connections established | 100% success (no connection refused) |
| Connection establishment time (p95) | < 1 second |
| Heartbeat round-trip time (p95) | < 50 ms |
| Connection drop rate during test | < 0.1% |
| Memory usage (CC) | < 4 GB |
| CPU usage (CC) | < 80% |

**k6 Script Reference**: See Section 10, `ws-connection-test.js`

### 3.2 WebSocket Connection Churn Test

**Objective**: Verify system handles frequent agent connects/disconnects.

| Parameter | Value |
|---|---|
| Connect/disconnect cycle | Every 30 seconds |
| Total connections at any time | 5,000 |
| New connections per cycle | 500 connect, 500 disconnect |
| Duration | 15 minutes |

**Success Criteria**:

| Metric | Threshold |
|---|---|
| Connect success rate | > 99.9% |
| Connection tracking accuracy | No stale connections in registry |
| Agent status updates correct | No status inconsistencies after churn |

---

## 4. Throughput Tests

### 4.1 API Throughput by Endpoint (LS-09)

Each endpoint is tested individually to establish baseline throughput.

| Endpoint | Method | Target req/s | VUs | Test Duration |
|---|---|---|---|---|
| List Servers (paginated, 20/page) | `GET /api/v1/servers` | 200 | 50 | 5 min |
| Get Server Detail | `GET /api/v1/servers/{id}` | 500 | 50 | 5 min |
| Update Server | `PUT /api/v1/servers/{id}` | 100 | 30 | 5 min |
| List Agents | `GET /api/v1/agents` | 200 | 50 | 5 min |
| List Alerts | `GET /api/v1/alerts` | 200 | 50 | 5 min |
| Acknowledge Alert | `POST /api/v1/alerts/{id}/acknowledge` | 50 | 20 | 5 min |
| Get Metrics (time range) | `GET /api/v1/servers/{id}/metrics` | 100 | 30 | 5 min |
| Login | `POST /api/v1/auth/login` | 50 | 20 | 5 min |
| List Audit Logs | `GET /api/v1/audit-logs` | 100 | 30 | 5 min |
| Dashboard Summary | `GET /api/v1/dashboard/summary` | 100 | 30 | 5 min |

**Success Criteria**:

| Metric | Threshold |
|---|---|
| Each endpoint meets target req/s | >= target |
| p95 latency at target throughput | < 200 ms |
| Error rate at target throughput | < 0.1% |
| Database connection pool utilization | < 80% |

### 4.2 Heartbeat Throughput (LS-11)

**Objective**: Verify the system processes 10,000 heartbeats per second.

**Test Configuration**:

| Parameter | Value |
|---|---|
| Simulated agents | 10,000 |
| Heartbeat rate | 1 heartbeat/sec per agent |
| Total throughput | 10,000 heartbeats/sec |
| Heartbeat payload size | ~500 bytes JSON |
| Duration | 15 minutes |

**Success Criteria**:

| Metric | Threshold |
|---|---|
| Heartbeat processing rate | >= 10,000/sec |
| Heartbeat processing latency (p95) | < 50 ms |
| Heartbeat loss rate | < 0.01% |
| Database write throughput | Sustained at required rate |
| Message queue (if used) backlog | Not growing (stable or empty) |

### 4.3 Metrics Ingestion Throughput (LS-10)

**Objective**: Verify the system ingests 100,000 metric data points per second.

**Test Configuration**:

| Parameter | Value |
|---|---|
| Simulated agents | 2,000 |
| Metrics per heartbeat | 50 metric points |
| Heartbeat interval | 1 second |
| Total throughput | 100,000 metric points/sec |
| Batch size | 500 metric points per insert |
| Duration | 30 minutes |

**Success Criteria**:

| Metric | Threshold |
|---|---|
| Ingestion rate | >= 100,000 points/sec |
| Insert latency (p95) | < 20 ms |
| Metric point loss rate | < 0.01% |
| Database disk I/O | Not saturated |
| Metrics table growth | As expected (no abnormal bloat) |

---

## 5. Latency Under Load

### 5.1 Latency Measurements

| Metric | Definition | Collection |
|---|---|---|
| **p50 (median)** | 50th percentile latency | k6 built-in |
| **p95** | 95th percentile latency | k6 built-in |
| **p99** | 99th percentile latency | k6 built-in |
| **p99.9** | 99.9th percentile latency | Custom aggregation |
| **Min / Max** | Minimum and maximum observed | k6 built-in |
| **Mean** | Average latency | k6 built-in |

### 5.2 Latency Targets by Load Level

| Load Level | Agents | API req/s | p50 | p95 | p99 |
|---|---|---|---|---|---|
| **Idle** | 0 | < 5 | < 20 ms | < 50 ms | < 100 ms |
| **Normal** | 1,000 | 100 | < 50 ms | < 200 ms | < 500 ms |
| **Peak (2x)** | 2,000 | 200 | < 80 ms | < 300 ms | < 750 ms |
| **Stress (5x)** | 5,000 | 500 | < 150 ms | < 500 ms | < 1000 ms |
| **Breakpoint** | At limit | At limit | Track degradation curve | | |

### 5.3 Latency Distribution Analysis

For each load test, capture and analyze:

1. **Latency histogram**: Distribution across buckets (0-50ms, 50-100ms, 100-200ms, 200-500ms, 500ms+)
2. **Long-tail analysis**: Percentage of requests > 500ms, > 1s, > 5s
3. **Correlation with resource usage**: Does latency spike correlate with CPU/Memory/DB saturation?
4. **Endpoint-specific latency**: Which endpoints degrade first under load?

---

## 6. Resource Utilization Under Load

### 6.1 Monitored Resources

| Resource | Component | Metric | Collection Tool |
|---|---|---|---|
| CPU Usage | Control Center | % utilization (per core) | Prometheus / cAdvisor |
| Memory Usage | Control Center | RSS / Working Set (MB) | Prometheus / cAdvisor |
| GC Stats | Go App | GC pause time, GC frequency | Go `/debug/vars` endpoint |
| Goroutines | Go App | Active goroutine count | Go `/debug/vars` endpoint |
| Heap Usage | Go App | Heap in use (MB) | Go `/debug/vars` endpoint |
| Disk I/O | Database | Read/Write IOPS, throughput | Prometheus / node_exporter |
| DB Connections | Database | Active/idle connections | Database metrics |
| DB Query Performance | Database | Slow queries, locks, deadlocks | Database slow query log |
| Network I/O | All | Bytes in/out, packet rate | Prometheus / node_exporter |
| Redis Memory | Cache | Used memory, hit rate | Redis INFO |
| File Descriptors | CC Process | Open file descriptors | `/proc/{pid}/limits` |

### 6.2 Resource Thresholds

| Resource | Warning Threshold | Critical Threshold | Action |
|---|---|---|---|
| CC CPU Usage | > 70% sustained | > 90% sustained | Scale horizontally |
| CC Memory Usage | > 70% of limit | > 85% of limit | Increase memory limit or fix leak |
| Go GC Pause (p99) | > 10 ms | > 50 ms | Tune GC (`GOGC`), reduce allocations |
| Goroutine Count | > 10,000 | > 50,000 | Goroutine leak investigation |
| DB CPU Usage | > 70% | > 85% | Scale DB, add read replicas |
| DB Connections (active) | > 80% of pool | > 95% of pool | Increase pool size, optimize queries |
| DB Slow Queries (> 1s) | > 10/minute | > 50/minute | Query optimization |
| Redis Memory | > 70% of max | > 85% of max | Increase cache size, tune TTLs |
| Open File Descriptors | > 50% of limit | > 80% of limit | Increase ulimit, check for leaks |
| Network Bandwidth | > 60% of capacity | > 80% of capacity | Scale network, enable compression |

### 6.3 Resource Utilization Tracking

For each load test scenario, capture:

| Timestamp | CPU % | Memory MB | Goroutines | DB Conn | DB CPU % | Redis MB | Net Mbps |
|---|---|---|---|---|---|---|---|
| [T+0] | [X] | [X] | [X] | [X] | [X] | [X] | [X] |
| [T+ramp] | [X] | [X] | [X] | [X] | [X] | [X] | [X] |
| [T+steady] | [X] | [X] | [X] | [X] | [X] | [X] | [X] |
| [T+end] | [X] | [X] | [X] | [X] | [X] | [X] | [X] |

---

## 7. Soak Testing (24-Hour)

### 7.1 Objective

Verify system stability under sustained expected load for 24 hours. Detect memory leaks, resource exhaustion, log bloat, and performance degradation over time.

### 7.2 Test Configuration (LS-06)

| Parameter | Value |
|---|---|
| Simulated agents | 1,000 |
| API request rate | 100 req/s (mixed read/write) |
| Heartbeat rate | 30 second interval per agent |
| Metrics collection | 30 second interval per agent |
| Alert evaluation | 30 second interval |
| Duration | 24 hours |

### 7.3 Monitoring Schedule

| Time | Check |
|---|---|
| Every 5 minutes | Automated health check (API + WS) |
| Every 1 hour | Capture resource snapshot (CPU, Memory, DB, Goroutines) |
| Every 6 hours | Generate interim load test report |
| At 24 hours | Full teardown with final resource capture |

### 7.4 Soak Test Success Criteria

| Metric | Threshold |
|---|---|
| Memory growth over 24 hours | < 10% (no memory leak) |
| Goroutine count stability | Variance < 5% after warm-up |
| Database connection count stability | No connection leak |
| File descriptor count stability | No FD leak |
| Log file growth rate | Acceptable (log rotation working) |
| Response time degradation | < 10% increase from T+1h to T+24h |
| Error rate | Consistent, < 0.1% |
| No crashes or restarts | Zero unplanned restarts |
| Database disk growth | Within expected bounds for metric retention |

### 7.5 Memory Leak Detection

```bash
# Continuous memory profiling during soak test
# Capture Go heap profile every hour
for i in $(seq 1 24); do
  curl -s http://narad-cc:8080/debug/pprof/heap > heap_hour_${i}.prof
  sleep 3600
done

# Compare profiles to detect leaks
go tool pprof -base heap_hour_1.prof heap_hour_24.prof
```

---

## 8. Spike Testing

### 8.1 Objective

Verify system handles sudden, extreme increases in load and recovers gracefully when load returns to normal.

### 8.2 Spike Scenarios

#### Spike Scenario 1: Agent Connection Storm

| Parameter | Value |
|---|---|
| Pre-spike load | 100 agents |
| Spike | 5,000 agents within 30 seconds |
| Spike hold | 2 minutes |
| Post-spike | Return to 100 agents |
| Iterations | 3 cycles |

**Success Criteria**:
- All agents connect successfully during spike
- No connection refused errors
- Response time returns to baseline within 60 seconds after spike
- No crashes or OOM during spike

#### Spike Scenario 2: API Request Burst

| Parameter | Value |
|---|---|
| Pre-spike load | 50 req/s |
| Spike | 1000 req/s within 10 seconds |
| Spike hold | 1 minute |
| Post-spike | Return to 50 req/s |

**Success Criteria**:
- Rate limiting activates (429 responses) for requests exceeding configured limit
- System continues serving at rate limit, not crashing
- Response time returns to baseline within 30 seconds after spike

#### Spike Scenario 3: Metrics Flood

| Parameter | Value |
|---|---|
| Pre-spike load | 1,000 metric points/sec |
| Spike | 500,000 metric points/sec for 30 seconds |
| Post-spike | Return to 1,000 points/sec |

**Success Criteria**:
- Message queue buffers excess (backpressure)
- No metric data loss (all data eventually persisted)
- Processing catches up within 5 minutes after spike

### 8.3 Spike Test Monitoring

| Metric | Expected Behavior |
|---|---|
| API latency | Spike during burst, recover within threshold |
| Queue depth | Increase during burst, drain to zero after |
| CPU usage | Spike to near 100%, return to baseline |
| Memory usage | Increase, stabilize, no OOM |
| Error rate | Transient increase during burst, return to < 0.1% |

---

## 9. Capacity Planning Thresholds

### 9.1 Scaling Triggers

| Metric | Threshold | Scaling Action |
|---|---|---|
| CC CPU (average across instances) | > 70% for 5 minutes | Add 1 CC instance |
| CC Memory (average) | > 75% for 5 minutes | Increase memory limit or add instance |
| API p95 latency | > 200 ms for 5 minutes | Investigate bottleneck; consider scaling |
| Message queue depth | > 100,000 for 5 minutes | Add consumer instances |
| DB CPU | > 70% for 10 minutes | Add read replica or scale up |
| DB connections (usage %) | > 80% for 5 minutes | Increase pool size or add replica |
| Agent connection count | > 8,000 per CC instance | Add CC instance (target: 10,000/instance) |

### 9.2 Resource Per 1,000 Agents

> Based on empirical data from load tests (to be filled after testing).

| Resource | Baseline (1,000 agents) | Marginal per +1,000 agents |
|---|---|---|
| CC CPU (cores) | [TBD from testing] | [TBD] |
| CC Memory (GB) | [TBD from testing] | [TBD] |
| DB CPU (cores) | [TBD from testing] | [TBD] |
| DB Memory (GB) | [TBD from testing] | [TBD] |
| DB Storage (GB/month) | [TBD from testing] | [TBD] |
| Network Bandwidth (Mbps) | [TBD from testing] | [TBD] |
| Redis Memory (MB) | [TBD from testing] | [TBD] |

### 9.3 Capacity Planning Formula

```
CC Instances Needed = CEIL(total_agents / 10,000) * redundancy_factor(1.5)
DB CPU Needed       = base_cpu + (total_agents / 1000 * cpu_per_1000)
DB Storage          = total_agents * metrics_per_agent * retention_days * bytes_per_metric_point
```

---

## 10. Load Generation Tools & Scripts

### 10.1 Tool Selection

| Tool | Purpose | Justification |
|---|---|---|
| **k6** | Primary load generator | JavaScript scripting, excellent metrics, cloud/CI integration, WebSocket support |
| **vegeta** | API endpoint testing | Simple CLI, good for quick individual endpoint tests |
| **custom Rust tool** | Agent simulation | Simulates realistic agent behavior (WS, heartbeats, metrics push) |

### 10.2 k6 Scripts

#### 10.2.1 API Load Test (`k6/api-load-test.js`)

```javascript
import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Rate, Trend, Counter } from 'k6/metrics';
import { randomIntBetween } from 'https://jslib.k6.io/k6-utils/1.2.0/index.js';

// Custom metrics
const errorRate = new Rate('errors');
const serverListLatency = new Trend('server_list_latency');
const serverDetailLatency = new Trend('server_detail_latency');
const loginLatency = new Trend('login_latency');

// Test configuration
export const options = {
  stages: [
    { duration: '2m', target: 50 },   // Ramp up to 50 VUs
    { duration: '30m', target: 50 },  // Stay at 50 VUs for 30 min
    { duration: '1m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<200'],     // 95% of requests < 200ms
    http_req_failed: ['rate<0.01'],       // Error rate < 1%
    'server_list_latency': ['p(95)<200'],
    'server_detail_latency': ['p(95)<150'],
    'login_latency': ['p(95)<300'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const AUTH_TOKEN = __ENV.AUTH_TOKEN || '';

export default function () {
  const headers = {
    'Authorization': `Bearer ${AUTH_TOKEN}`,
    'Content-Type': 'application/json',
  };

  // Simulate real user behavior with weighted actions
  const action = Math.random();

  if (action < 0.30) {
    // 30%: List servers
    group('List Servers', () => {
      const res = http.get(`${BASE_URL}/api/v1/servers?page=1&page_size=20`, { headers });
      check(res, {
        'status is 200': (r) => r.status === 200,
        'has data array': (r) => r.json('data') !== undefined,
      });
      errorRate.add(res.status !== 200);
      serverListLatency.add(res.timings.duration);
    });
  } else if (action < 0.50) {
    // 20%: Get server detail
    group('Server Detail', () => {
      const serverId = `a1b2c3d4-e5f6-7890-abcd-ef1234567890`;
      const res = http.get(`${BASE_URL}/api/v1/servers/${serverId}`, { headers });
      check(res, { 'status is 200': (r) => r.status === 200 });
      errorRate.add(res.status !== 200);
      serverDetailLatency.add(res.timings.duration);
    });
  } else if (action < 0.65) {
    // 15%: List alerts
    group('List Alerts', () => {
      const res = http.get(`${BASE_URL}/api/v1/alerts?severity=critical&acknowledged=false`, { headers });
      check(res, { 'status is 200': (r) => r.status === 200 });
      errorRate.add(res.status !== 200);
    });
  } else if (action < 0.80) {
    // 15%: Get dashboard summary
    group('Dashboard Summary', () => {
      const res = http.get(`${BASE_URL}/api/v1/dashboard/summary`, { headers });
      check(res, { 'status is 200': (r) => r.status === 200 });
      errorRate.add(res.status !== 200);
    });
  } else if (action < 0.90) {
    // 10%: Get metrics
    group('Get Metrics', () => {
      const serverId = `a1b2c3d4-e5f6-7890-abcd-ef1234567890`;
      const from = new Date(Date.now() - 3600000).toISOString();
      const res = http.get(
        `${BASE_URL}/api/v1/servers/${serverId}/metrics?metric_type=cpu_usage&from=${from}&interval=60`,
        { headers }
      );
      check(res, { 'status is 200': (r) => r.status === 200 });
      errorRate.add(res.status !== 200);
    });
  } else {
    // 10%: Search audit logs
    group('Audit Logs', () => {
      const res = http.get(`${BASE_URL}/api/v1/audit-logs?page=1&page_size=20`, { headers });
      check(res, { 'status is 200': (r) => r.status === 200 });
      errorRate.add(res.status !== 200);
    });
  }

  // Random think time between 100ms and 2s
  sleep(randomIntBetween(1, 20) / 10);
}
```

#### 10.2.2 WebSocket Connection Test (`k6/ws-connection-test.js`)

```javascript
import ws from 'k6/ws';
import { check, sleep } from 'k6';
import { Counter, Trend, Rate } from 'k6/metrics';

const connectTime = new Trend('ws_connect_time');
const heartbeatRTT = new Trend('ws_heartbeat_rtt');
const connectionErrors = new Rate('ws_connection_errors');
const messagesReceived = new Counter('ws_messages_received');

export const options = {
  stages: [
    { duration: '2m', target: 1000 },   // Ramp
    { duration: '30m', target: 1000 },  // Steady
    { duration: '1m', target: 0 },      // Ramp down
  ],
  thresholds: {
    'ws_connect_time': ['p(95)<1000'],
    'ws_heartbeat_rtt': ['p(95)<50'],
    'ws_connection_errors': ['rate<0.001'],
  },
};

const WS_URL = __ENV.WS_URL || 'wss://narad-cc:443/agent';
const AGENT_COUNT = 1000;

// Pre-generate agent IDs
const agentIds = Array.from({ length: AGENT_COUNT }, (_, i) =>
  `loadtest-agent-${String(i).padStart(6, '0')}`
);

export default function () {
  const agentId = agentIds[__VU % agentIds.length];

  const startTime = Date.now();

  const res = ws.connect(WS_URL, {
    headers: {
      'X-Agent-ID': agentId,
      'Authorization': 'Bearer loadtest-token',
    },
  }, function (socket) {
    connectTime.add(Date.now() - startTime);

    socket.on('open', () => {
      // Send registration message
      socket.send(JSON.stringify({
        type: 'agent.hello',
        id: generateUUID(),
        timestamp: new Date().toISOString(),
        payload: {
          agent_id: agentId,
          version: '2.1.0-test',
          hostname: `loadtest-host-${agentId}`,
          os: 'Linux',
          cpu_cores: 4,
          ram_gb: 8,
        },
      }));

      // Start heartbeat loop
      socket.setInterval(() => {
        const hbStart = Date.now();
        socket.send(JSON.stringify({
          type: 'agent.heartbeat',
          id: generateUUID(),
          timestamp: new Date().toISOString(),
          payload: {
            agent_id: agentId,
            version: '2.1.0-test',
            status: 'online',
            metrics_snapshot: {
              cpu_usage: Math.random() * 100,
              mem_usage: Math.random() * 100,
              disk_usage: Math.random() * 100,
            },
          },
        }));
      }, 30000); // Every 30 seconds
    });

    socket.on('message', (message) => {
      messagesReceived.add(1);
      try {
        const msg = JSON.parse(message);
        if (msg.type === 'cc.ack' || msg.type === 'cc.pong') {
          // Could calculate RTT if we track message IDs
        }
      } catch (e) {
        // Ignore parse errors
      }
    });

    socket.on('close', () => {
      // Connection closed; reconnect logic handled by k6
    });

    socket.on('error', (e) => {
      connectionErrors.add(1);
    });

    socket.setTimeout(() => {
      // Keep connection alive for test duration
    }, 1800000); // 30 minutes
  });

  if (!res) {
    connectionErrors.add(1);
  }

  sleep(1);
}

function generateUUID() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function(c) {
    const r = Math.random() * 16 | 0;
    const v = c === 'x' ? r : (r & 0x3 | 0x8);
    return v.toString(16);
  });
}
```

#### 10.2.3 Metrics Ingestion Test (`k6/metrics-ingestion-test.js`)

```javascript
import ws from 'k6/ws';
import { Counter, Trend, Rate } from 'k6/metrics';

const metricsIngested = new Counter('metrics_ingested');
const ingestionRate = new Trend('ingestion_rate_per_sec');
const ingestionErrors = new Rate('ingestion_errors');

export const options = {
  stages: [
    { duration: '2m', target: 200 },
    { duration: '30m', target: 200 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    'ingestion_rate_per_sec': ['value>100000'],
    'ingestion_errors': ['rate<0.0001'],
  },
};

const WS_URL = __ENV.WS_URL || 'wss://narad-cc:443/agent';
const METRICS_PER_PUSH = 50; // 50 metric points per message
const PUSH_INTERVAL_SEC = 1; // Every second

// 200 VUs x 50 metrics x 1/sec = 10,000 points/sec
// Need 10x more for 100,000 target; deploy 2000 VUs or increase metrics per push

export default function () {
  const agentId = `metrics-agent-${__VU}`;

  ws.connect(WS_URL, {}, function (socket) {
    socket.on('open', () => {
      socket.send(JSON.stringify({
        type: 'agent.hello',
        payload: { agent_id: agentId, version: '2.1.0-test' },
      }));

      socket.setInterval(() => {
        const metrics = [];
        for (let i = 0; i < METRICS_PER_PUSH; i++) {
          metrics.push({
            type: 'cpu_usage',
            value: Math.random() * 100,
            unit: 'percent',
            timestamp: new Date().toISOString(),
          });
        }

        socket.send(JSON.stringify({
          type: 'agent.metrics_push',
          payload: { agent_id: agentId, metrics },
        }));

        metricsIngested.add(METRICS_PER_PUSH);
      }, PUSH_INTERVAL_SEC * 1000);
    });
  });
}
```

### 10.3 Helper Scripts

#### Run All Load Tests (`scripts/run-load-tests.sh`)

```bash
#!/bin/bash
# Run all load test scenarios for Narad
set -euo pipefail

K6="k6 run"
RESULTS_DIR="./load-test-results/$(date +%Y%m%d_%H%M%S)"
mkdir -p "$RESULTS_DIR"

export BASE_URL="${BASE_URL:-http://localhost:8080}"
export WS_URL="${WS_URL:-ws://localhost:8080/agent}"
export AUTH_TOKEN="${AUTH_TOKEN:-}"

echo "=== Narad Load Test Suite ==="
echo "Results directory: $RESULTS_DIR"
echo "Base URL: $BASE_URL"

run_test() {
  local name="$1"
  local script="$2"
  echo ""
  echo "--- Running: $name ---"
  $K6 "$script" \
    --out json="$RESULTS_DIR/${name}.json" \
    --summary-export="$RESULTS_DIR/${name}_summary.json" \
    --tag test_name="$name" \
    --tag test_date="$(date -Iseconds)"
}

# Scenario order
run_test "ls01_baseline"      "k6/api-load-test.js"
run_test "ls08_ws_connections" "k6/ws-connection-test.js"
run_test "ls09_api_endpoints"  "k6/api-load-test.js"
run_test "ls10_metrics"        "k6/metrics-ingestion-test.js"
run_test "ls11_heartbeat"      "k6/ws-connection-test.js"
run_test "ls02_expected"       "k6/api-load-test.js"

echo ""
echo "=== All tests complete ==="
echo "Results in: $RESULTS_DIR"
```

---

## 11. Reporting Format

### 11.1 Load Test Report Template

```markdown
# Narad Load Test Report

**Test Date**: [YYYY-MM-DD]
**Test Duration**: [Start] to [End] UTC
**Test Executor**: [Name]
**System Version**: Control Center v[X.Y.Z], Agent v[X.Y.Z]
**Environment**: [Load Test Environment]

---

## 1. Executive Summary

| Metric | Value |
|---|---|
| Overall Result | [PASS / FAIL / PASS WITH OBSERVATIONS] |
| Target Throughput Achieved | [Yes / No] |
| Target Latency Achieved | [Yes / No] |
| Critical Bottlenecks Found | [N] |
| Recommendations | [Brief summary] |

## 2. Test Configuration

| Parameter | Value |
|---|---|
| CC Instances | [N] |
| CC CPU per instance | [cores] |
| CC Memory per instance | [GB] |
| Database Type | [MySQL/PostgreSQL] |
| Database Size | [CPU / Memory / Storage] |
| Redis | [Yes/No, config] |
| Load Generator Instances | [N] |

## 3. Scenario Results

### LS-02: Expected Load

| Metric | Target | Actual | Status |
|---|---|---|---|
| Agents simulated | 1,000 | [N] | [Pass/Fail] |
| API req/s sustained | 100 | [N] | [Pass/Fail] |
| Heartbeat rate | 33/sec | [N] | [Pass/Fail] |
| Metrics ingestion | 3,333/sec | [N] | [Pass/Fail] |
| API p50 latency | < 50 ms | [X] ms | [Pass/Fail] |
| API p95 latency | < 200 ms | [X] ms | [Pass/Fail] |
| API p99 latency | < 500 ms | [X] ms | [Pass/Fail] |
| Error rate | < 0.1% | [X]% | [Pass/Fail] |
| CC CPU (avg) | < 70% | [X]% | [Pass/Fail] |
| CC Memory (avg) | < 2 GB | [X] GB | [Pass/Fail] |
| DB CPU (avg) | < 70% | [X]% | [Pass/Fail] |

### LS-04: Peak Load (5x)

[Same format as above]

### LS-06: Soak Test (24-Hour)

| Metric | Value |
|---|---|
| Start memory (MB) | [X] |
| End memory (MB) | [Y] |
| Memory growth % | [Z%] |
| Memory leak detected? | [Yes/No] |
| Goroutine count start | [N] |
| Goroutine count end | [N] |
| Goroutine leak detected? | [Yes/No] |
| DB connection count (stable?) | [Yes/No] |
| Response time degradation | [X%] |

## 4. Latency Distribution

| Percentile | Idle | Normal Load | Peak Load | Stress Load |
|---|---|---|---|---|
| p50 | [X] ms | [X] ms | [X] ms | [X] ms |
| p95 | [X] ms | [X] ms | [X] ms | [X] ms |
| p99 | [X] ms | [X] ms | [X] ms | [X] ms |
| p99.9 | [X] ms | [X] ms | [X] ms | [X] ms |
| Max | [X] ms | [X] ms | [X] ms | [X] ms |

## 5. Resource Utilization

[Include charts/graphs for:]
- CPU utilization over time
- Memory utilization over time
- Goroutine count over time
- DB connection count over time
- Network throughput over time
- Disk I/O over time

## 6. Bottlenecks Identified

| # | Component | Bottleneck | Impact | Recommendation |
|---|---|---|---|---|
| 1 | [Component] | [Description] | [Impact on performance] | [How to resolve] |
| 2 | | | | |

## 7. Comparison to Previous Run

| Metric | Previous Run | This Run | Change | Trend |
|---|---|---|---|---|
| Max throughput | [N] req/s | [N] req/s | +/- X% | [Good/Bad] |
| p95 latency at 100 req/s | [X] ms | [Y] ms | +/- X% | [Good/Bad] |
| Memory usage at idle | [X] MB | [Y] MB | +/- X% | [Good/Bad] |

## 8. Recommendations

### Immediate Actions
1. [Action item]
2. [Action item]

### Performance Improvements
1. [Improvement]
2. [Improvement]

### Capacity Planning
- Current capacity: [N] agents per CC instance
- Projected growth: [N] agents/month
- Scaling needed by: [Date]
- Recommended action: [Scale horizontally / vertically / optimize]

## 9. Appendix

### Raw k6 Output
[Link to raw JSON output]

### Monitoring Dashboards
- Grafana: [Link]
- Prometheus: [Link]

### Test Scripts Used
- `k6/api-load-test.js`
- `k6/ws-connection-test.js`
- `k6/metrics-ingestion-test.js`
```

---

## 12. Test Environment Specification

### 12.1 Load Test Environment

| Resource | Specification | Count |
|---|---|---|
| Control Center | 4 CPU, 8 GB RAM, Go 1.22+ | 1-3 (test scaling) |
| Database | 8 CPU, 32 GB RAM, 500 GB SSD, MySQL 8.0 | 1 |
| Redis | 2 CPU, 4 GB RAM, Redis 7.x | 1 |
| Load Generator (k6) | 4 CPU, 8 GB RAM | 1-3 |
| Network | 10 Gbps internal | |

### 12.2 Environment Isolation

- Load test environment must be **completely isolated** from development, staging, and production.
- Use dedicated VMs or Kubernetes namespace.
- Database must contain realistic data volume (use scaled-up test data).
- For accurate results, do not run other workloads on the same infrastructure.

### 12.3 Pre-Test Checklist

- [ ] Environment provisioned and verified healthy
- [ ] Application deployed with correct version
- [ ] Database migrated and seeded with test data
- [ ] Monitoring dashboards configured (Grafana)
- [ ] Log aggregation configured (Loki)
- [ ] Alerting temporarily silenced (for test environment)
- [ ] Load generator has network access to CC
- [ ] Authentication tokens generated for load test VUs
- [ ] Database backup taken
- [ ] Test scripts validated (dry run with 1 VU)

### 12.4 Post-Test Cleanup

- [ ] Stop all load generators
- [ ] Capture final resource snapshots
- [ ] Export and archive test results
- [ ] Tear down or reset environment
- [ ] Restore alerting configuration
- [ ] Publish test report

---

## Notes

- All load test scripts should be version-controlled in the `narad` repository under `tests/load/`.
- Load tests should be executed:
  - **Nightly**: Baseline + Expected Load (automated)
  - **Per release**: Full suite including Soak Test (manual + automated)
  - **On infrastructure change**: Smoke load test (automated)
- Performance degradation > 10% from previous release should block the release.
- k6 cloud execution is recommended for large-scale tests requiring distributed load generation.
