# Sprint 17: Routing Engine

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 17 |
| **Phase** | Phase 4 - Communication & Tunneling |
| **Name** | Routing Engine |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~90 hours |
| **Start Date** | Week 13, Day 1 |
| **End Date** | Week 14, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Smart Routing** - Build an intelligent request routing engine that dynamically selects optimal service endpoints based on real-time metrics, configured policies, and service health.
2. **Load Balancing** - Implement multiple load balancing algorithms (Round-Robin, Least Connections, Weighted, Latency-Based, Resource-Based) with per-service configurable strategies.
3. **Failover Management** - Develop automatic failover with configurable retry policies, fallback chains, and graceful degradation when primary endpoints are unavailable.
4. **Circuit Breaker** - Implement circuit breaker pattern to prevent cascading failures, with configurable thresholds, half-open probing, and automatic recovery.
5. **Retry Engine** - Build configurable retry logic with exponential backoff, jitter, idempotency awareness, and maximum retry limits.
6. **Routing Policy Engine** - Develop a policy-driven routing framework supporting traffic splitting (canary, blue-green), geo-routing, latency-based routing, and custom policy plugins.
7. **Routing Dashboard** - Deliver a real-time routing visualization dashboard showing traffic flow, endpoint health, circuit breaker states, and routing decision audit trails.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Service Discovery | Sprint 16 | In Progress | Critical - Endpoint resolution for routing |
| Tunnel Engine | Sprint 14 | In Progress | Critical - Traffic transport |
| Heartbeat & Health Engine | Sprint 15 | In Progress | Critical - Health-based routing decisions |
| Service Registry | Sprint 12 | In Progress | High - Service definitions |
| Connection Registry | Sprint 13 | In Progress | Medium - Connection-level routing context |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Dashboard components |

---

## Tasks

### Week 1 - Core Routing & Load Balancing

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **RTE-001** | Design Routing Engine architecture - routing pipeline stages, LB algorithm framework, circuit breaker state machine, policy engine plugin model | Architecture | 6h | Backend Lead | Sprint 16 (SDV-001) |
| **RTE-002** | Implement Request Router core - request interception, routing pipeline (resolve -> filter -> balance -> dispatch), routing context construction | Development | 8h | Backend-1 | RTE-001 |
| **RTE-003** | Build Load Balancer framework - abstract LB algorithm interface, endpoint weight management, LB strategy registry | Development | 6h | Backend-2 | RTE-002 |
| **RTE-004** | Implement Round-Robin LB - simple round-robin with atomic counter, weighted round-robin variant, sticky session support | Development | 4h | Backend-2 | RTE-003 |
| **RTE-005** | Implement Least-Connections LB - track active connections per endpoint, select minimum connections, handle ties with round-robin | Development | 6h | Backend-2 | RTE-003 |
| **RTE-006** | Implement Weighted LB - configurable per-endpoint weights (1-1000), dynamic weight adjustment based on health/latency, smooth weighted algorithm | Development | 6h | Backend-2 | RTE-003 |
| **RTE-007** | Implement Latency-Based LB - EWMA latency tracking per endpoint, select fastest responsive endpoint, penalty for recent failures, latency tiers | Development | 8h | Backend-1 | RTE-003 |
| **RTE-008** | Implement Resource-Based LB - endpoint CPU/memory/connection utilization from health engine, capacity-aware selection, overload avoidance | Development | 6h | Backend-1 | RTE-003, Sprint 15 (HBE-014) |
| **RTE-009** | Build LB Strategy Selector - per-service LB strategy configuration, dynamic strategy switching based on conditions, default strategy hierarchy | Development | 6h | Backend-2 | RTE-003 |

**Week 1 Total: 56 hours**

### Week 2 - Failover, Circuit Breaker & Dashboard

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **RTE-010** | Design Circuit Breaker pattern - states (Closed, Open, Half-Open), configurable thresholds, sliding window metrics, recovery strategy | Architecture | 4h | Backend Lead | RTE-001 |
| **RTE-011** | Implement Circuit Breaker - state machine, failure counting (count-based + time-based windows), half-open probing, automatic recovery | Development | 8h | Backend-1 | RTE-010 |
| **RTE-012** | Build Retry Engine - configurable retry policies (max attempts, backoff type, jitter), idempotency detection, retry budget, deadline propagation | Development | 6h | Backend-1 | RTE-002 |
| **RTE-013** | Implement Failover Manager - failover chain configuration, primary/secondary/tertiary endpoint ordering, failover triggers, fallback response generation | Development | 8h | Backend-2 | RTE-011, RTE-012 |
| **RTE-014** | Develop Routing Policy Engine - traffic splitting (percentage-based), canary routing (header/cookie-based), geo-routing (region affinity), latency-based routing, custom policy plugins | Development | 8h | Backend-2 | RTE-002 |
| **RTE-015** | Implement routing metrics collection - request count, latency histograms, error rates, circuit breaker state changes, LB decision logs per endpoint | Development | 6h | Backend-1 | RTE-002 |
| **RTE-016** | Build Routing API endpoints - routing configuration CRUD, LB strategy management, circuit breaker status, routing metrics, policy management | Development | 6h | Backend-2 | RTE-014 |
| **RTE-017** | Build Routing Dashboard - traffic flow Sankey diagram, endpoint health & latency grid, circuit breaker status indicators, LB decision inspector, policy configurator | Development | 10h | Frontend-1 | RTE-016 |
| **RTE-018** | Implement routing chaos testing - endpoint failure injection, latency injection, network partition simulation, verify failover & circuit breaker behavior | Testing | 8h | QA-1 | RTE-013 |
| **RTE-019** | Create Routing Engine integration tests - all LB algorithms, circuit breaker transitions, retry logic, failover chains, policy enforcement, routing metric accuracy | Testing | 8h | QA-1 | RTE-017 |

**Week 2 Total: 72 hours**
**Sprint Total: ~128 hours**

---

## Technical Deep-Dive: Load Balancing Algorithms

### Algorithm 1: Round-Robin

```
State:
  atomic_counter: uint64 (incremented atomically per request)

Algorithm:
  function round_robin_select(endpoints):
    if endpoints.empty(): return null
    index = atomic_counter.fetch_add(1) % endpoints.size()
    return endpoints[index]

Weighted Variant (Smooth Weighted Round-Robin):
  State per endpoint:
    current_weight: int (starts at 0)
    effective_weight: int (configurable, default = weight)

  Algorithm:
    function weighted_rr_select(endpoints):
      total_weight = sum(ep.effective_weight for ep in endpoints)
      best = null
      for ep in endpoints:
        ep.current_weight += ep.effective_weight
        if best == null or ep.current_weight > best.current_weight:
          best = ep
      best.current_weight -= total_weight
      return best

Use Case: Stateless services with uniform capacity
Complexity: O(1) for simple, O(N) for weighted
```

### Algorithm 2: Least-Connections

```
State per endpoint:
  active_connections: atomic<int32> (incremented on dispatch, decremented on response)

Algorithm:
  function least_connections_select(endpoints):
    if endpoints.empty(): return null
    best = endpoints[0]
    for ep in endpoints[1:]:
      if ep.active_connections < best.active_connections:
        best = ep
      elif ep.active_connections == best.active_connections:
        best = round_robin_tiebreak(best, ep)  // deterministic tiebreaker
    best.active_connections.fetch_add(1)  // reserve
    return best

Weighted Least-Connections:
  score = active_connections / weight
  Select endpoint with minimum score

Use Case: Services with variable processing time (DB queries, batch processing)
Complexity: O(N)
```

### Algorithm 3: Latency-Based

```
State per endpoint:
  latency_ewma: float64 (Exponentially Weighted Moving Average, α=0.2)
  recent_failures: sliding_window<timestamp> (last 60 seconds)
  penalty_factor: float64 (increases on failure, decays over time)

Algorithm:
  function latency_based_select(endpoints):
    scored = []
    for ep in endpoints:
      if ep.circuit_breaker.is_open(): continue  // skip
      effective_latency = ep.latency_ewma * ep.penalty_factor
      scored.append((effective_latency, ep))
    
    scored.sort_by_latency()
    
    // Select from lowest latency tier (within 20% of best)
    best_latency = scored[0].latency
    candidates = [ep for (lat, ep) in scored if lat <= best_latency * 1.20]
    return random_choice(candidates)  // spread load within tier

Penalty on Failure:
  penalty_factor *= 2.0 (capped at 100.0)
  Decays by factor of 0.9 every 10 seconds without failure
  Reset to 1.0 after 60 seconds of no failures

Use Case: Geographically distributed services, microservices with varying performance
Complexity: O(N log N)
```

### Algorithm 4: Resource-Based

```
State per endpoint (from Health Engine):
  cpu_percent: float64
  memory_percent: float64
  connection_utilization: float64 (active / max_connections)
  health_score: float64 (0-100)

Algorithm:
  function resource_based_select(endpoints):
    scored = []
    for ep in endpoints:
      if ep.health_score < 50: continue  // skip unhealthy
      // Composite resource score (lower = better)
      resource_score = (
        ep.cpu_percent * 0.4 +
        ep.memory_percent * 0.3 +
        ep.connection_utilization * 0.3
      )
      // Weighted composite: 70% resource, 30% health
      composite = resource_score * 0.7 + (100 - ep.health_score) * 0.3
      scored.append((composite, ep))
    
    scored.sort_by_score()  // ascending (lower score = less loaded)
    
    // Select from lowest-load tier (within 15% of best)
    best_score = scored[0].score
    candidates = [ep for (score, ep) in scored if score <= best_score * 1.15]
    return random_choice(candidates)

Use Case: Heterogeneous infrastructure, capacity-constrained edge nodes
Complexity: O(N log N)
```

---

## Circuit Breaker Pattern

### State Machine

```
                     +----------+
          +--------->|  CLOSED  |<--------+
          |          +----------+         |
          |               |              |
          |    failures   |              |
          |    threshold  |              |
          |    reached    |              |
          |               v              |
          |          +----------+        |
          |          |   OPEN   |        |
          |          +----------+        |
          |               |              |
          |    timeout    |              |
          |    expires    |              |
          |               v              |
          |          +----------+        |
          +----------|HALF-OPEN |--------+
   (failures)        +----------+  (successes)
                     probe allowed
```

### Configuration

```
CircuitBreakerConfig:
  failure_threshold: 5           // Consecutive failures to trip
  failure_rate_threshold: 0.50   // 50% failure rate in window trips
  sliding_window_size: 60        // Seconds for rate calculation
  minimum_requests: 10           // Minimum requests before rate-based tripping
  open_timeout_ms: 30000         // Time in OPEN before transitioning to HALF-OPEN
  half_open_max_requests: 3      // Max probe requests in HALF-OPEN
  success_threshold: 2           // Consecutive successes to close in HALF-OPEN
  
  // Half-open succeeds -> CLOSED (reset failure count)
  // Half-open fails -> OPEN (reset open timeout)
  
  excluded_exceptions:           // Don't count these as failures
    - ValidationException
    - NotFoundException
    - AuthenticationException
```

---

## Failover Flow

```
Primary Request Flow:
  Client Request
      |
      v
  Routing Pipeline
      |
      v
  Service Discovery Resolve -> Endpoints [A(primary), B(secondary), C(tertiary)]
      |
      v
  Health Filter -> Remove unhealthy endpoints (score < 50)
      |
      v
  Circuit Breaker Filter -> Remove open-circuit endpoints
      |
      v
  Policy Filter -> Apply traffic split, canary rules, geo-routing
      |
      v
  LB Select -> Choose best endpoint from remaining
      |
      v
  Dispatch Request
      |
      +-- SUCCESS --> Return Response
      |
      +-- FAILURE (retryable) -->
              |
              v
          Retry Engine:
            Attempt 1 (backoff 100ms + jitter)
              -> Fail -> Attempt 2 (backoff 200ms + jitter)
              -> Fail -> Attempt 3 (backoff 400ms + jitter)
              -> Fail -> MAX_RETRIES_EXCEEDED
              |
              v
          Failover to Secondary:
            Mark primary as failed (Circuit Breaker increment)
            Dispatch to Secondary (B)
            |
            +-- SUCCESS --> Return Response
            |
            +-- FAILURE -->
                Mark secondary as failed
                Failover to Tertiary (C)
                |
                +-- SUCCESS --> Return Response
                |
                +-- FAILURE -->
                    All endpoints exhausted
                    Return FALLBACK_RESPONSE or ERROR

Fallback Response Types:
  1. Cached response (stale-if-error)
  2. Static default response
  3. Graceful degradation response (partial data)
  4. Error response with retry-after header
```

---

## Retry Engine Details

```
RetryPolicy:
  max_attempts: 3
  backoff_type: exponential  // exponential | linear | fixed
  initial_backoff_ms: 100
  max_backoff_ms: 5000
  backoff_multiplier: 2.0
  jitter: true               // Add random jitter (±25%)
  jitter_factor: 0.25
  retry_on:                  // Retryable error types
    - TimeoutException
    - ConnectionRefusedException
    - ServiceUnavailableException (HTTP 503)
    - TooManyRequestsException (HTTP 429)
  do_not_retry_on:           // Non-retryable error types
    - ValidationException (HTTP 400)
    - AuthenticationException (HTTP 401, 403)
    - NotFoundException (HTTP 404)
    - ConflictException (HTTP 409)
  idempotency_detection:
    enabled: true
    methods: ["GET", "HEAD", "PUT", "DELETE", "OPTIONS"]
    custom_idempotency_header: "Idempotency-Key"
  deadline_ms: 30000          // Total time budget for retries
  max_total_backoff_ms: 10000 // Cap total backoff time
```

---

## Deliverables

### Backend Deliverables
1. **Request Router Core** - Interception, routing pipeline, context management
2. **Load Balancer Framework** - Pluggable LB algorithm interface with 5 implementations
3. **Load Balancing Algorithms** - Round-Robin, Least-Connections, Weighted, Latency-Based, Resource-Based
4. **Circuit Breaker** - State machine with sliding window metrics, half-open probing
5. **Retry Engine** - Exponential backoff, jitter, idempotency awareness, deadline propagation
6. **Failover Manager** - Failover chain execution, fallback responses, endpoint health tracking
7. **Routing Policy Engine** - Traffic splitting, canary, geo-routing, latency-based, custom plugins
8. **Routing Metrics Collector** - Request/latency/error metrics, LB decisions, circuit breaker events
9. **Routing Management API** - Configuration, status, metrics endpoints

### Frontend Deliverables
1. **Routing Dashboard** - Real-time traffic flow visualization
2. **Sankey Traffic Diagram** - Visual representation of request flow through routing pipeline
3. **Endpoint Health & Latency Grid** - Per-endpoint metrics with color-coded health indicators
4. **Circuit Breaker Status Panel** - Visual state indicators (green/yellow/red) with trip history
5. **Load Balancer Decision Inspector** - See which endpoint was selected and why
6. **Policy Configuration UI** - Visual policy builder for traffic splitting, canary, geo-routing
7. **Routing Audit Trail** - Historical log of routing decisions for debugging

### Documentation
1. Routing Engine Architecture Guide
2. Load Balancer Algorithm Reference
3. Circuit Breaker Configuration Guide
4. Routing Policy Authoring Guide

---

## Exit Criteria Checklist

- [ ] **RTE-C1**: All 5 load balancing algorithms correctly distribute traffic according to their respective logic
- [ ] **RTE-C2**: Weighted LB correctly handles dynamic weight updates from health engine within 5 seconds
- [ ] **RTE-C3**: Latency-based LB prefers endpoints with lower latency and penalizes recent failures
- [ ] **RTE-C4**: Circuit breaker correctly transitions: CLOSED -> OPEN on threshold breach, OPEN -> HALF-OPEN on timeout, HALF-OPEN -> CLOSED on success
- [ ] **RTE-C5**: Circuit breaker prevents cascading failures: when 80% of endpoints fail, remaining 20% are protected from overload
- [ ] **RTE-C6**: Retry engine applies correct exponential backoff with jitter, respects max attempts and deadline
- [ ] **RTE-C7**: Failover correctly chains through primary -> secondary -> tertiary -> fallback response
- [ ] **RTE-C8**: Routing policy engine correctly splits traffic 90/10 for canary deployments
- [ ] **RTE-C9**: Geo-routing prefers endpoints in the same region with <5% cross-region traffic when available
- [ ] **RTE-C10**: Routing pipeline processes requests with <1ms overhead (excluding network dispatch)
- [ ] **RTE-C11**: Routing handles 50,000 requests/second with <10ms p99 routing decision latency
- [ ] **RTE-C12**: Dashboard updates routing metrics in real-time (<2 second refresh)
- [ ] **RTE-C13**: All integration tests pass with >90% code coverage
- [ ] **RTE-C14**: Chaos tests pass: endpoint failures, network latency, partition all handled correctly

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer** | 2 | Backend-1 (Router Core, Latency LB, Resource LB, Circuit Breaker, Retry, Metrics), Backend-2 (LB Framework, RR, LC, Weighted LB, Failover, Policy Engine, API) | Routing pipeline, algorithms, resilience |
| **Frontend Developer** | 1 | Frontend-1 | Dashboard, Sankey diagram, policy UI |
| **QA Engineer** | 1 | QA-1 | Chaos testing, integration tests, performance benchmarks |
| **Backend Lead** | 1 (included in Backend-1) | | Architecture, algorithm design |
| **Total** | **4** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-071** | **Load balancer algorithm bugs** - Incorrect implementation could cause uneven distribution or starvation | Medium | Critical | Thorough unit testing with deterministic scenarios; property-based testing (QuickCheck); compare results against reference implementations; integration tests with known distributions |
| **RSK-072** | **Circuit breaker false positives** - Breaker opens due to transient errors, blocking legitimate traffic | Medium | High | Tune thresholds based on production data; sliding window vs consecutive count; half-open probing with limited blast radius; manual override capability; gradual recovery |
| **RSK-073** | **Retry amplification** - Multiple layers retrying creates thundering herd | Medium | High | Retry budget per request (max total retries across all layers); deadline propagation; retry-after header propagation; idempotency key required for non-idempotent methods |
| **RSK-074** | **Policy conflict resolution** - Multiple routing policies may produce conflicting decisions | Medium | Medium | Policy priority ordering; policy composition rules; conflict detection and alerting; explicit policy evaluation order in configuration |
| **RSK-075** | **Metrics collection overhead** - High-throughput routing metrics may consume significant resources | Medium | Medium | Sampling for high-volume metrics (1% for per-request, 100% for error); ring buffer for in-memory metrics; async batching to metrics store; configurable metric granularity |
| **RSK-076** | **Cold start routing** - Newly registered services have no latency/load data, causing suboptimal routing | Low | Medium | Warm-up period with optimistic weighting; default to round-robin for unproven endpoints; gradual promotion to latency-based after N samples; bootstrap from similar services |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning; RTE-001 Architecture design; routing pipeline design; LB algorithm review; circuit breaker FSM design; policy engine plugin model | Architecture document; Pipeline design; CB FSM diagram |
| **Day 2** | Tue | Router Core & LB Framework | RTE-002 Request Router core (pipeline stages); RTE-003 LB Framework (abstract interface, strategy registry); unit test scaffolding | Router pipeline functional; LB framework with strategy registry |
| **Day 3** | Wed | Simple LB Algorithms | RTE-004 Round-Robin (simple + weighted); RTE-005 Least-Connections; RTE-006 Weighted LB with smooth weighted algorithm | 3 LB algorithms implemented and unit tested |
| **Day 4** | Thu | Advanced LB Algorithms | RTE-007 Latency-Based LB with EWMA and penalty; RTE-008 Resource-Based LB with health integration; RTE-009 LB Strategy Selector | 5 LB algorithms complete; Strategy selector routes per-service config |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; LB algorithm benchmarking; integration with Sprint 16 Service Discovery for endpoint resolution; bug fixing | Mid-sprint demo: all 5 LB algorithms working with live service endpoints |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Circuit Breaker & Retry | RTE-010 CB architecture finalization; RTE-011 Circuit Breaker implementation (3 states); RTE-012 Retry Engine (backoff, jitter, idempotency) | CB state machine functional; Retry engine executing with backoff |
| **Day 7** | Tue | Failover & Policy Engine | RTE-013 Failover Manager (chains, fallback, triggers); RTE-014 Routing Policy Engine (traffic split, canary, geo, latency-based) | Failover chains executing; Policy engine routing by rules |
| **Day 8** | Wed | Metrics & API | RTE-015 Routing metrics collection; RTE-016 Routing API endpoints; begin integration of all components into unified routing pipeline | Metrics streaming; API serving configuration; Full pipeline end-to-end |
| **Day 9** | Thu | Dashboard & Chaos Testing | RTE-017 Routing Dashboard; RTE-018 Chaos testing (failures, latency, partition); performance benchmarking | Dashboard rendering live traffic; Chaos scenarios handled correctly |
| **Day 10** | Fri | Sprint Review & Retrospective | RTE-019 Integration tests complete; final demo; performance report; retro; backlog grooming for Sprint 18 | Sprint demo; Test report; Performance benchmark report; Retro notes; Sprint 18 readiness |

---

## Notes

1. **Routing Pipeline Architecture**: The routing pipeline is composed of pluggable stages. Each stage can modify the request context, filter endpoints, or short-circuit the pipeline. Stages are executed in order:

   ```
   Request -> [Resolve] -> [HealthFilter] -> [CBFiler] -> [PolicyFilter] -> [LBSelect] -> [Dispatch] -> Response
   ```

2. **Endpoint Affinity (Sticky Sessions)**: For stateful services, the router supports session affinity via:
   - Cookie-based affinity (NARAD_ROUTE cookie)
   - Header-based affinity (X-Narad-Route header)
   - Consistent hashing on a configurable key (e.g., user ID, session ID)
   - Affinity TTL with graceful fallback to other endpoints on expiry

3. **Load Balancer Strategy Hierarchy**: When no explicit LB strategy is configured for a service, the system applies this default hierarchy:
   1. If latency data is available (>10 samples): Latency-Based
   2. If resource metrics are available: Resource-Based
   3. If endpoint weights differ significantly: Weighted Round-Robin
   4. Default: Least-Connections

4. **Circuit Breaker Isolation**: Circuit breakers are per-endpoint (not per-service). This allows individual unhealthy endpoints to be isolated while healthy ones continue serving. A service-level circuit breaker can be configured as an additional protection layer.

5. **Retry Safety**: Non-idempotent HTTP methods (POST, PATCH) are never retried unless the request includes an `Idempotency-Key` header. This prevents duplicate operations. The router logs a warning when a non-idempotent retry is suppressed.

6. **Canary Routing**: The policy engine supports canary deployments via:
   - Header-based: `X-Canary: true` routes to canary endpoints
   - Percentage-based: 10% of traffic to canary (consistent hash on request ID)
   - Cookie-based: Users with canary cookie always routed to canary
   - Gradual ramp: Percentage increases from 1% to 100% over configurable duration

7. **Geo-Routing**: Services tagged with region metadata are preferentially routed to same-region endpoints. Cross-region routing occurs only when:
   - No same-region endpoints are healthy
   - Explicit cross-region policy is configured
   - Latency to same-region endpoint exceeds cross-region latency (unlikely but handled)

8. **Pre-Sprint 18 Preparation**: Sprint 18 (Narad Bridge SDK) will embed the routing client to enable SDK consumers to route requests through the Narad mesh. The router must expose a lightweight routing-only client library (request -> resolve -> route -> response) that can be embedded in SDKs.

9. **Performance Targets**:
   | Metric | Target |
   |--------|--------|
   | Routing decision latency (p50) | <100 microseconds |
   | Routing decision latency (p99) | <1 millisecond |
   | Max routing throughput (single node) | 100,000 req/s |
   | Circuit breaker state transition latency | <1 millisecond |
   | Policy evaluation latency (5 policies) | <500 microseconds |

10. **Definition of Done**:
    - All 5 LB algorithms independently verified with property-based tests
    - Circuit breaker FSM formally verified (all state transitions tested)
    - Chaos tests passed: endpoint failure, latency injection, partition, rapid toggle
    - Performance benchmarks meeting all targets
    - Dashboard visually correct with live data flowing
    - Integration tests >90% coverage
    - API documented and versioned
