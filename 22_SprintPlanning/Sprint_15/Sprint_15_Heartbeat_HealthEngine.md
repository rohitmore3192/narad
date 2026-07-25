# Sprint 15: Heartbeat & Health Engine

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 15 |
| **Phase** | Phase 4 - Communication & Tunneling |
| **Name** | Heartbeat & Health Engine |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~84 hours |
| **Start Date** | Week 9, Day 1 |
| **End Date** | Week 10, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Heartbeat Protocol** - Design and implement a lightweight, low-overhead heartbeat protocol for liveness detection between all Narad mesh participants (nodes, services, connections, tunnels).
2. **Adaptive Heartbeat Algorithm** - Build an intelligent heartbeat interval adjuster that dynamically tunes heartbeat frequency based on network conditions, node importance, and historical stability.
3. **Health Check Engine** - Implement a pluggable health check framework supporting multiple check types: TCP connect, HTTP endpoint, gRPC health service, custom script, process alive, and resource thresholds.
4. **Health Scoring System** - Develop a composite health scoring model aggregating heartbeat responses, health check results, resource metrics, and error rates into a unified 0-100 health score.
5. **Failure Detection & Alerting** - Build configurable failure detection with hysteresis (prevent flap), multi-level alerting (Warning, Critical, Down), and notification routing.
6. **Health Dashboard** - Deliver a real-time health monitoring dashboard with node/service status grids, heartbeat timeline charts, health score trends, and alert panels.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Tunnel Engine | Sprint 14 | In Progress | Critical - Heartbeats flow through Narad tunnels |
| Node Agent Framework | Sprint 10 | Complete | Critical - Health checks execute on agents |
| Software Registry | Sprint 11 | In Progress | High - Entities to monitor |
| Service Registry | Sprint 12 | In Progress | High - Services to health-check |
| Connection Registry | Sprint 13 | In Progress | Medium - Connection health monitoring |
| Notification Service | Sprint 9 | Complete | Medium - Alert delivery |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Dashboard charts |

---

## Tasks

### Week 1 - Heartbeat Protocol & Adaptive Algorithm

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **HBE-001** | Design Heartbeat & Health Engine architecture - heartbeat protocol spec, health check plugin interface, health scoring model, event flow | Architecture | 6h | Backend Lead | Sprint 14 (TUN-001) |
| **HBE-002** | Implement Heartbeat Protocol core - heartbeat frame format, sequence numbering, timestamp tracking, echo request/response | Development | 8h | Backend-1 | HBE-001 |
| **HBE-003** | Build Heartbeat Sender/Receiver - configurable heartbeat transmission, timeout management, missed beat counter, last-seen timestamp | Development | 6h | Backend-1 | HBE-002 |
| **HBE-004** | Implement Adaptive Heartbeat Algorithm - base interval calculation, dynamic adjustment factors, stability tracking, burst detection | Development | 10h | Backend-2 | HBE-001, HBE-003 |
| **HBE-005** | Build heartbeat interval optimization - network RTT-based tuning, node-role-based weighting, time-of-day patterns, load-based throttling | Development | 6h | Backend-2 | HBE-004 |
| **HBE-006** | Implement batch heartbeat aggregation - mesh-wide heartbeat collation, hierarchical heartbeat tree (node->region->global), heartbeat relay | Development | 8h | Backend-1 | HBE-003 |
| **HBE-007** | Develop Heartbeat Protocol conformance tests - timing accuracy, sequence integrity, loss detection, replay protection | Testing | 6h | QA-1 | HBE-003 |

**Week 1 Total: 50 hours**

### Week 2 - Health Checks, Scoring & Dashboard

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **HBE-008** | Design Health Check plugin interface - abstract base, registration mechanism, check lifecycle, result schema | Architecture | 4h | Backend Lead | HBE-001 |
| **HBE-009** | Implement TCP Connect health check - TCP SYN to host:port, RTT measurement, timeout handling, connection refusal detection | Development | 6h | Backend-2 | HBE-008 |
| **HBE-010** | Implement HTTP endpoint health check - GET request, expected status code, response body regex, certificate validation, redirect following | Development | 6h | Backend-2 | HBE-008 |
| **HBE-011** | Implement gRPC health check - gRPC Health Checking Protocol (grpc.health.v1.Health/Check), streaming health watch | Development | 4h | Backend-2 | HBE-008 |
| **HBE-012** | Implement process/resource health checks - process alive (PID check), CPU threshold, memory threshold, disk space threshold, file descriptor count | Development | 6h | Backend-1 | HBE-008 |
| **HBE-013** | Implement custom script health check - execute arbitrary script/binary, capture exit code and stdout, timeout enforcement, sandboxing | Development | 4h | Backend-1 | HBE-008 |
| **HBE-014** | Build Health Scoring System - weighted composite score (heartbeat 30%, checks 50%, resources 20%), decay function for aging data, trend analysis | Development | 8h | Backend-1 | HBE-003, HBE-009 |
| **HBE-015** | Implement Failure Detection & Alerting - hysteresis state machine (Up -> Degraded -> Warning -> Critical -> Down), flap detection, notification routing | Development | 8h | Backend-2 | HBE-014 |
| **HBE-016** | Build Health Check Scheduler - scheduled check execution, concurrency limiting, check timeout enforcement, retry policy per check | Development | 6h | Backend-1 | HBE-008 |
| **HBE-017** | Implement Health API endpoints - current health status, history query, check results, alert configuration, health score trends | Development | 6h | Backend-2 | HBE-014 |
| **HBE-018** | Build Health Monitoring Dashboard - status grid, heartbeat timeline, health score sparklines, check detail panel, alert timeline, configuration panel | Development | 10h | Frontend-1 | HBE-017 |
| **HBE-019** | Create Health Engine integration tests - heartbeat protocol, all check types, scoring accuracy, alerting pipeline, scheduler correctness | Testing | 8h | QA-1 | HBE-018 |

**Week 2 Total: 76 hours**
**Sprint Total: ~126 hours**

---

## Technical Deep-Dive: Heartbeat Protocol

### Heartbeat Frame Format

```
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|    Version (8)   |     Type (8)                  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|               Sequence Number (32)               |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Timestamp - Seconds (32)               |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|          Timestamp - Nanoseconds (32)            |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|              TTL / Hop Limit (8)                 |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|               Source Node ID (64)                |
|                                                  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|             Destination Node ID (64)             |
|                                                  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|              Optional Extensions (variable)      |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+

Types:
  0x01 - HEARTBEAT_REQUEST
  0x02 - HEARTBEAT_RESPONSE
  0x03 - HEARTBEAT_RELAY (hop-by-hop)
```

### Heartbeat Exchange Flow

```
  Source Node (A)                              Target Node (B)
       |                                            |
       |-- HEARTBEAT_REQUEST -------------------> |
       |   Seq=N, TS=T1_send, TTL=64               |
       |                                            |
       |   [Node B records T1_recv immediately]    |
       |                                            |
       |<-- HEARTBEAT_RESPONSE --------------------|
       |   Seq=N, TS=T1_send(echo),                 |
       |   T2_send, T1_recv, T2_recv                |
       |                                            |
       |   [Node A records T2_recv immediately]     |
       |                                            |
       |   RTT = T2_recv - T1_send                  |
       |   One-way approx = RTT / 2                 |
       |   Clock offset = (T1_recv - T1_send) -     |
       |                  one-way latency            |
```

### Adaptive Heartbeat Algorithm

```
Algorithm: AdaptiveHeartbeatInterval

Constants:
  MIN_INTERVAL_MS    = 100   (100ms absolute minimum)
  MAX_INTERVAL_MS    = 60000 (60s absolute maximum)
  DEFAULT_INTERVAL_MS = 1000  (1s default)
  STABILITY_WINDOW   = 30    (30 samples)

Input Factors:
  base_interval     - Configured base heartbeat interval
  network_rtt_ms    - Smoothed RTT from last N heartbeats (EWMA, α=0.2)
  node_priority     - Priority weight (Critical=1.0, High=0.8, Normal=0.6, Low=0.4)
  stability_score   - 0.0 (unstable) to 1.0 (stable) based on missed heartbeats / failures
  time_of_day       - Business hours scaling factor
  load_factor       - Current node CPU/memory load (0.0 idle to 1.0 saturated)

Adjustment Formula:

  rtt_factor = clamp(network_rtt_ms / 100, 0.5, 2.0)
  priority_factor = 2.0 - node_priority  (Critical=1.0x, Low=1.6x)
  stability_factor = 2.0 - stability_score  (Stable=1.0x, Unstable=2.0x)
  tod_factor = is_business_hours ? 1.0 : 1.5
  load_factor = 1.0 + (load_factor * 0.5)

  adjusted_interval = base_interval 
                      * rtt_factor 
                      * priority_factor 
                      * stability_factor 
                      * tod_factor 
                      * load_factor

  final_interval = clamp(adjusted_interval, MIN_INTERVAL_MS, MAX_INTERVAL_MS)

Burst Detection:
  If RTT increases >3x standard deviation for 3 consecutive heartbeats:
    Immediately reduce interval to MIN(adjusted_interval / 2, 200ms)
    Enter BURST_MODE for 10 heartbeats, then re-evaluate

Missed Beat Handling:
  If no response within 3 * final_interval:
    Send immediate probe heartbeat
    If probe fails within 5 * final_interval:
      Mark node as SUSPECT (degraded)
    If probe also fails within 10 * final_interval:
      Mark node as DOWN
      Trigger failure notification
```

### Health Check Types

#### Type 1: TCP Connect Check
```
{
  "type": "tcp_connect",
  "config": {
    "host": "localhost",
    "port": 5432,
    "timeout_ms": 2000,
    "ip_version": "auto"  // auto | ipv4 | ipv6
  },
  "result": {
    "status": "pass",     // pass | fail | warn
    "rtt_ms": 1.23,
    "error": null
  }
}
```

#### Type 2: HTTP Endpoint Check
```
{
  "type": "http_endpoint",
  "config": {
    "url": "https://api.example.com/health",
    "method": "GET",
    "expected_status": 200,
    "expected_body_regex": "\"status\":\\s*\"ok\"",
    "headers": { "Authorization": "Bearer ***" },
    "timeout_ms": 5000,
    "follow_redirects": true,
    "validate_tls": true
  },
  "result": {
    "status": "pass",
    "http_status": 200,
    "rtt_ms": 45.67,
    "body_matched": true,
    "tls_expiry_days": 89
  }
}
```

#### Type 3: gRPC Health Check
```
{
  "type": "grpc_health",
  "config": {
    "endpoint": "localhost:50051",
    "service_name": "",   // empty = overall server health
    "tls": true,
    "timeout_ms": 3000
  },
  "result": {
    "status": "pass",
    "serving_status": "SERVING",  // UNKNOWN | SERVING | NOT_SERVING
    "rtt_ms": 3.45
  }
}
```

#### Type 4: Process Alive Check
```
{
  "type": "process_alive",
  "config": {
    "pid_file": "/var/run/oms-engine.pid",
    "process_name": "oms-engine",
    "min_uptime_seconds": 60,
    "check_children": true
  },
  "result": {
    "status": "pass",
    "pid": 12345,
    "uptime_seconds": 86400,
    "cpu_percent": 12.5,
    "memory_mb": 512
  }
}
```

#### Type 5: Resource Threshold Check
```
{
  "type": "resource_threshold",
  "config": {
    "resources": [
      { "metric": "cpu_percent", "warn": 80, "critical": 95 },
      { "metric": "memory_percent", "warn": 85, "critical": 95 },
      { "metric": "disk_percent", "path": "/data", "warn": 80, "critical": 90 },
      { "metric": "fd_count", "warn": 50000, "critical": 65000 }
    ]
  },
  "result": {
    "status": "warn",
    "checks": [
      { "metric": "cpu_percent", "value": 82.3, "status": "warn" },
      { "metric": "memory_percent", "value": 45.1, "status": "pass" },
      { "metric": "disk_percent", "value": 76.2, "status": "pass" },
      { "metric": "fd_count", "value": 34000, "status": "pass" }
    ]
  }
}
```

#### Type 6: Custom Script Check
```
{
  "type": "custom_script",
  "config": {
    "command": "/opt/narad/checks/check_db_replication.sh",
    "args": ["--timeout", "10"],
    "timeout_ms": 15000,
    "exit_code_success": [0],
    "exit_code_warn": [10, 11],
    "stdout_regex": "REPLICATION_OK"
  },
  "result": {
    "status": "pass",
    "exit_code": 0,
    "stdout": "REPLICATION_OK | lag=0.5s | state=streaming",
    "stderr": "",
    "duration_ms": 2345
  }
}
```

### Health Scoring Model

```
Composite Health Score = Σ (Component_Score_i * Weight_i)

Components:
1. Heartbeat Health (Weight: 30%)
   Score = (1.0 - missed_ratio) * 100
   missed_ratio = missed_beats / (missed_beats + received_beats) in sliding window
   Clamped to [0, 100]

2. Health Check Results (Weight: 50%)
   Score = (Σ check_score_i / N_checks)
   Per-check scoring:
     pass  = 100
     warn  = 50
     fail  = 0

3. Resource Health (Weight: 20%)
   Score = 100 - max(resource_penalty_i)
   Per-resource penalty:
     If value < warn:    penalty = 0
     If value < critical: penalty = 25 * (value - warn) / (critical - warn)
     If value >= critical: penalty = 25 + 75 * (value - critical) / (100 - critical)

4. Decay Function:
   Scores older than CONFIG.health_score_ttl (default 300s) decay:
     decay_factor = max(0, 1 - (age - ttl) / (2 * ttl))
     effective_score = score * decay_factor

5. Trend Analysis:
   Linear regression over last 10 data points (30s window)
   Trend direction: improving | stable | degrading
   Degrading with absolute score < 60 triggers early warning
```

### Failure Detection State Machine with Hysteresis

```
                                    +------+
                                    |  UP  |
                                    +------+
                                   /        \
                     N failures   /          \  N successes
                     in window   /            \  in window
                                v              v
                          +--------+    +----------+
                          |DEGRADED|    |DEGRADED_V|
                          |  (v)   |    |  (^)     |
                          +--------+    +----------+
                           |                    |
              continued    |                    | continued
              failures     |                    | successes
                           v                    v
                      +---------+          +------+
                      | WARNING |          |  UP  |
                      +---------+          +------+
                           |
              continued    |
              failures     |
                           v
                      +----------+
                      | CRITICAL |
                      +----------+
                           |
              continued    |
              failures     |
                           v
                      +------+
                      | DOWN |
                      +------+

Flap Detection:
  If node transitions between UP and DEGRADED more than 3 times in 5 minutes:
    Lock state at DEGRADED for 60 seconds (flap_suppression)
    Emit FLAP_DETECTED event

Escalation Delays:
  UP -> DEGRADED:    Immediate
  DEGRADED -> WARNING: 30s sustained
  WARNING -> CRITICAL: 60s sustained
  CRITICAL -> DOWN:    90s sustained
  Any -> UP:           Immediate upon receiving healthy heartbeat
```

---

## Deliverables

### Backend Deliverables
1. **Heartbeat Protocol Implementation** - Full heartbeat request/response with sequence tracking and RTT measurement
2. **Adaptive Heartbeat Algorithm** - Dynamic interval adjustment with burst detection and missed beat handling
3. **Batch Heartbeat Aggregator** - Mesh-wide heartbeat collation with hierarchical relay
4. **Health Check Plugin Framework** - Abstract plugin interface with registration and lifecycle management
5. **Health Check Plugins** - TCP Connect, HTTP Endpoint, gRPC Health, Process Alive, Resource Threshold, Custom Script
6. **Health Check Scheduler** - Configurable schedule engine with concurrency limits and timeout enforcement
7. **Health Scoring System** - Composite scoring with weighted components, decay function, and trend analysis
8. **Failure Detection Engine** - Hysteresis state machine with flap detection and escalation delays
9. **Alerting Pipeline** - Multi-level alerting (Warning, Critical, Down) with notification routing
10. **Health API** - Current status, history, trends, check results, configuration endpoints

### Frontend Deliverables
1. **Health Monitoring Dashboard** - Unified health grid showing all monitored entities with status badges
2. **Heartbeat Timeline Chart** - Real-time timeline showing heartbeat send/receive events with RTT overlay
3. **Health Score Trend Chart** - Time-series line chart showing composite health score over time
4. **Health Check Detail Panel** - Per-entity check results with expandable check-type details
5. **Alert Panel** - Real-time alert feed with filtering, acknowledgment, and escalation status
6. **Health Configuration Panel** - UI for configuring health checks, heartbeat intervals, thresholds, and alert rules

### Documentation
1. Narad Heartbeat Protocol Specification
2. Health Check Plugin Developer Guide
3. Health Scoring Model Reference
4. Alerting Configuration Guide

---

## Exit Criteria Checklist

- [ ] **HBE-C1**: Heartbeat protocol correctly measures RTT within ±5ms accuracy on LAN
- [ ] **HBE-C2**: Adaptive algorithm converges to stable interval within 30 samples (<30 seconds at 1s base)
- [ ] **HBE-C3**: Batch heartbeat aggregation correctly relays across a 3-level hierarchy (node -> region -> global)
- [ ] **HBE-C4**: All 6 health check types produce correct results against known-good and known-bad endpoints
- [ ] **HBE-C5**: Health Scoring System produces intuitive scores: healthy node >90, degraded node 60-80, failing node <50
- [ ] **HBE-C6**: Failure detection correctly identifies DOWN nodes within 3x heartbeat interval (no false negatives)
- [ ] **HBE-C7**: Flap detection suppresses state changes when node oscillates >3 times in 5 minutes
- [ ] **HBE-C8**: Alerts fire within 5 seconds of state transition to WARNING or worse
- [ ] **HBE-C9**: Health Check Scheduler executes 1000 checks/minute without missing schedules
- [ ] **HBE-C10**: Dashboard updates health status within 2 seconds of actual state change
- [ ] **HBE-C11**: Heartbeat overhead <1% of available bandwidth on 100 Mbps link
- [ ] **HBE-C12**: All integration tests pass with >90% code coverage
- [ ] **HBE-C13**: Health API documented and validated with OpenAPI linter
- [ ] **HBE-C14**: Alert notifications delivered to all configured channels (SMTP, Slack, Webhook, SMS)

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer** | 2 | Backend-1 (Heartbeat, Scoring, API), Backend-2 (Health Checks, Failure Detection, Alerting) | Protocol, algorithms, checks, alerting |
| **Frontend Developer** | 1 | Frontend-1 | Dashboard, charts, configuration UI |
| **QA Engineer** | 1 | QA-1 | Conformance tests, integration tests, chaos testing |
| **Backend Lead** | 1 (included in Backend-2) | | Architecture, protocol design |
| **Total** | **4** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-051** | **Adaptive algorithm instability** - Factors may interact to produce oscillating intervals | Medium | High | Extensive simulation testing with 10,000+ synthetic nodes; damping factor on interval changes (max 2x change per adjustment); manual override capability; algorithm A/B testing framework |
| **RSK-052** | **Heartbeat storm** - Large mesh (1000+ nodes) may generate excessive heartbeat traffic | Medium | High | Batch aggregation with hierarchical relay; heartbeat multiplexing over shared tunnels; configurable mesh fanout limits |
| **RSK-053** | **Clock skew between nodes** - NTP drift causes inaccurate RTT measurement | Medium | Medium | Use one-way delay estimation (not just RTT/2); clock offset tracking per node pair; flag nodes with excessive skew (>100ms) |
| **RSK-054** | **Health check false positives** - Transient network issues cause spurious failures | High | Medium | Retry with exponential backoff; consecutive failure threshold before state change (default 3); fast recovery path for transient failures |
| **RSK-055** | **Custom script security risks** - Arbitrary script execution on agents | Medium | High | Script sandboxing (seccomp/AppContainer); allowlist of approved scripts; script signature verification; resource limits (CPU, memory, time); audit logging of all script executions |
| **RSK-056** | **Alert fatigue** - Too many alerts desensitize operators | Medium | Medium | Alert deduplication; alert grouping by root cause; configurable quiet periods; alert severity-based throttling; daily digest option |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning; HBE-001 Architecture design; heartbeat protocol spec draft; health check plugin interface design; review Sprint 14 tunnel integration points | Architecture document; Protocol spec draft v0.1 |
| **Day 2** | Tue | Heartbeat Protocol Core | HBE-002 Heartbeat frame encode/decode; HBE-003 Sender/Receiver with sequence tracking and timestamp management | Heartbeat frames exchanged between 2 nodes; RTT measured |
| **Day 3** | Wed | Adaptive Algorithm - Core | HBE-004 Adaptive algorithm (all 6 factors); parameter tuning with simulated RTT data; burst detection logic | Algorithm adjusts interval dynamically; burst mode activates on RTT spikes |
| **Day 4** | Thu | Adaptive Algorithm - Integration & Batch | HBE-005 Dynamic tuning with real network conditions; HBE-006 Batch heartbeat aggregation with hierarchical relay; HBE-007 Conformance tests begin | Batch aggregation relays across 3-level hierarchy; Adaptive algorithm passes simulation tests |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; heartbeat protocol end-to-end test on 5-node mesh; conformance test results review; bug fixing | Mid-sprint demo: heartbeat running on mesh with adaptive intervals |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Health Check Plugins | HBE-008 Plugin interface finalization; HBE-009 TCP check; HBE-010 HTTP check; HBE-011 gRPC check | 3 health check plugins functional; plugin registration working |
| **Day 7** | Tue | More Checks & Scheduler | HBE-012 Process/Resource checks; HBE-013 Custom script check; HBE-016 Health check scheduler | All 6 check types functional; Scheduler executing checks on schedule |
| **Day 8** | Wed | Scoring & Failure Detection | HBE-014 Health Scoring System; HBE-015 Failure Detection & Alerting; HBE-017 Health API | Health scores computing; State machine transitions working; Alerts firing |
| **Day 9** | Thu | Dashboard & Integration | HBE-018 Health Monitoring Dashboard; end-to-end integration testing; chaos testing (kill nodes, flood network) | Dashboard fully functional; System survives chaos tests gracefully |
| **Day 10** | Fri | Sprint Review & Retrospective | HBE-019 Integration tests complete; final demo; protocol spec finalization; retro; backlog grooming for Sprint 16 | Sprint demo; Test report; Protocol spec v1.0; Retro notes; Sprint 16 readiness |

---

## Notes

1. **Heartbeat Transport Priority**: Heartbeats MUST use the Real-time priority stream (Priority 0) on Narad tunnels (Sprint 14) to ensure minimal latency. Heartbeat frames are limited to 128 bytes max to keep overhead negligible.

2. **Clock Synchronization**: All Narad nodes SHOULD run NTP with stratum <5. The heartbeat protocol calculates and reports clock offset between node pairs. Nodes with offset >1 second are flagged in the dashboard.

3. **Heartbeat Budget**: Each node has a configurable heartbeat budget (default: 500 heartbeats/second) to prevent overwhelming the network. If the budget is exceeded, lower-priority target heartbeats are dropped with a log warning.

4. **Health Check Isolation**: Health checks execute in isolated contexts (separate threads/processes). A hung health check must not block the health engine. Each check has a hard timeout; if exceeded, the check is killed and reported as "timeout" with status "warn".

5. **Scoring Visualization**: The dashboard uses a color gradient for health scores:
   - 90-100: Green (Healthy)
   - 75-89: Yellow-Green (Slightly Degraded)
   - 50-74: Yellow (Degraded)
   - 25-49: Orange (Warning)
   - 0-24: Red (Critical/Down)

6. **Alert Routing**: Alerts route through the Notification Service with the following priority mapping:
   | Severity | Channel | Repeat Interval |
   |----------|---------|-----------------|
   | DOWN | SMS + Email + Slack + Webhook | 5 minutes |
   | CRITICAL | Email + Slack + Webhook | 15 minutes |
   | WARNING | Slack + Webhook | 1 hour |
   | DEGRADED | Webhook only | 4 hours |

7. **Pre-Sprint 16 Preparation**: Sprint 16 (Service Discovery) will consume health data to determine which services are available for discovery. The Health API must expose a `healthy_services` endpoint that returns all services with health score >75.

8. **Chaos Engineering Test Plan**:
   | Scenario | Expected Behavior |
   |----------|-------------------|
   | Kill a node process | Detected as DOWN within 3x heartbeat interval |
   | Packet loss 50% | Adaptive algorithm reduces interval; some missed beats tolerated |
   | Full network partition | Nodes in minority partition marked DOWN; majority partition remains UP |
   | DNS failure for HTTP check | HTTP check reports fail with DNS resolution error |
   | Disk full on agent | Resource threshold check triggers WARNING |
   | CPU 100% on agent | Heartbeat may be delayed; adaptive algorithm factors load; resource check triggers WARNING |

9. **Metrics Collection**: All heartbeat and health check data is persisted to the metrics store with configurable retention (default: 7 days at full resolution, 30 days at 1-minute rollup, 365 days at 1-hour rollup).

10. **Definition of Done**:
    - Heartbeat protocol spec reviewed and approved
    - Adaptive algorithm validated with >95% accuracy in simulation
    - All 6 health check plugins unit tested with mock endpoints
    - Failure detection FSM verified (all transitions tested)
    - Chaos tests passed (5 scenarios)
    - Dashboard renders with <500ms initial load, <100ms update latency
    - Integration tests >90% code coverage
    - API documentation complete and validated
