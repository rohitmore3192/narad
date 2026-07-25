# Sprint 16: Service Discovery

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 16 |
| **Phase** | Phase 4 - Communication & Tunneling |
| **Name** | Service Discovery |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~82 hours |
| **Start Date** | Week 11, Day 1 |
| **End Date** | Week 12, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Service Registration Protocol** - Design and implement a lightweight service registration protocol enabling Narad-managed services to self-register, update, and deregister with the discovery mesh.
2. **Name Resolution Engine** - Build a distributed name resolution system that maps logical service names to physical endpoints, supporting multiple resolution strategies (DNS-like, gossip-based, centralized).
3. **Service Catalogue** - Implement a dynamic, queryable service catalogue with metadata indexing, tag-based searching, version filtering, and capability-based discovery.
4. **Cache Strategy** - Develop a multi-level caching architecture (L1 in-memory, L2 local persistent, L3 remote) with TTL-based invalidation, write-through updates, and cache coherence protocols.
5. **Health-Aware Discovery** - Integrate with Sprint 15 Health Engine to automatically exclude unhealthy services from discovery results and promote recovered services.
6. **Discovery Dashboard** - Deliver a service discovery explorer UI with real-time service browsing, endpoint resolution testing, and discovery statistics.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Service Registry | Sprint 12 | In Progress | Critical - Service entities registered |
| Tunnel Engine | Sprint 14 | In Progress | Critical - Discovery traffic over tunnels |
| Heartbeat & Health Engine | Sprint 15 | In Progress | Critical - Health-aware filtering |
| Node Agent Framework | Sprint 10 | Complete | High - Discovery agents on nodes |
| Certificate Authority (PKI) | Sprint 8 | Complete | Medium - Secure discovery |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Dashboard components |

---

## Tasks

### Week 1 - Registration Protocol & Name Resolution

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SDV-001** | Design Service Discovery architecture - registration protocol, resolution strategies, catalogue schema, cache topology, consistency model | Architecture | 6h | Backend Lead | Sprint 12 (SVR), Sprint 15 (HBE) |
| **SDV-002** | Implement Service Registration Protocol - REGISTER, UPDATE, DEREGISTER, HEARTBEAT messages with TTL, versioning, and metadata payload | Development | 10h | Backend-1 | SDV-001 |
| **SDV-003** | Build service registration agent module - client library for services to self-register, background re-registration, graceful deregistration on shutdown | Development | 8h | Backend-2 | SDV-002 |
| **SDV-004** | Implement name resolution core - service name -> endpoint mapping, resolution strategies (direct, recursive, iterative), CNAME-like aliasing | Development | 8h | Backend-1 | SDV-001 |
| **SDV-005** | Build Gossip-based resolution - SWIM-like gossip protocol, failure detection via gossip, eventual consistency, anti-entropy mechanism | Development | 10h | Backend-2 | SDV-004 |
| **SDV-006** | Implement centralized resolution fallback - authoritative catalogue server, zone-based delegation, master-slave replication of catalogue | Development | 6h | Backend-1 | SDV-004 |
| **SDV-007** | Build Service Catalogue data store - in-memory index with persistent backing, metadata schemas, query DSL, versioned entries | Development | 8h | Backend-1 | SDV-001 |
| **SDV-008** | Implement catalogue query engine - tag search, version range filter, capability match, geo-proximity sort, health status filter | Development | 6h | Backend-2 | SDV-007 |

**Week 1 Total: 62 hours**

### Week 2 - Caching, Health Integration & Dashboard

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SDV-009** | Design multi-level cache architecture - L1 (in-memory LRU), L2 (SQLite local), L3 (Redis/Catalogue remote), invalidation protocol | Architecture | 4h | Backend Lead | SDV-001 |
| **SDV-010** | Implement L1 in-memory cache - thread-safe LRU with TTL, max size eviction, hit/miss statistics, cache stampede protection | Development | 6h | Backend-1 | SDV-009 |
| **SDV-011** | Implement L2 local persistent cache - SQLite-backed, survives process restart, write-through to L1, async write-back to L3 | Development | 6h | Backend-1 | SDV-009 |
| **SDV-012** | Implement L3 remote cache integration - Redis-backed, shared across nodes, pub/sub invalidation, cache coherence via version vectors | Development | 6h | Backend-2 | SDV-009 |
| **SDV-013** | Build cache invalidation protocol - TTL-based expiry, explicit invalidation on service deregistration, change notification via pub/sub | Development | 4h | Backend-2 | SDV-012 |
| **SDV-014** | Integrate Health Engine for health-aware discovery - filter unhealthy services (score <50), promote recovered services, health-based weighting in results | Development | 6h | Backend-1 | Sprint 15 (HBE-014), SDV-004 |
| **SDV-015** | Implement Discovery API endpoints - register, deregister, resolve, list, search, health-filtered query, cache statistics | Development | 6h | Backend-2 | SDV-004, SDV-007 |
| **SDV-016** | Build Service Discovery Explorer UI - service browser with tree/table views, resolution tester, endpoint viewer, cache inspector | Development | 10h | Frontend-1 | SDV-015 |
| **SDV-017** | Implement registration simulator - generate synthetic service registrations, deregistrations, and updates for load/scale testing | Testing | 6h | QA-1 | SDV-003 |
| **SDV-018** | Create Service Discovery integration tests - registration protocol, name resolution accuracy, cache coherence, health integration, gossip convergence | Testing | 8h | QA-1 | SDV-016 |

**Week 2 Total: 62 hours**
**Sprint Total: ~124 hours**

---

## Technical Deep-Dive: Service Registration Protocol

### Message Types

| Message | Code | Direction | Description |
|---------|------|-----------|-------------|
| **REGISTER** | 0x01 | Service -> Discovery | Register a new service with metadata |
| **REGISTER_ACK** | 0x02 | Discovery -> Service | Confirm registration with assigned Service ID |
| **UPDATE** | 0x03 | Service -> Discovery | Update existing service metadata |
| **UPDATE_ACK** | 0x04 | Discovery -> Service | Confirm update |
| **DEREGISTER** | 0x05 | Service -> Discovery | Remove service from catalogue |
| **DEREGISTER_ACK** | 0x06 | Discovery -> Service | Confirm deregistration |
| **HEARTBEAT** | 0x07 | Service -> Discovery | Periodic liveness signal (renews TTL) |
| **HEARTBEAT_ACK** | 0x08 | Discovery -> Service | Confirm heartbeat |
| **QUERY** | 0x10 | Client -> Discovery | Query the service catalogue |
| **QUERY_RESPONSE** | 0x11 | Discovery -> Client | Catalogue query results |
| **RESOLVE** | 0x20 | Client -> Discovery | Resolve service name to endpoint |
| **RESOLVE_RESPONSE** | 0x21 | Discovery -> Client | Resolution result |
| **GOSSIP_SYNC** | 0x30 | Discovery -> Discovery | Gossip protocol state sync |
| **GOSSIP_ACK** | 0x31 | Discovery -> Discovery | Gossip sync acknowledgement |

### REGISTER Message Format

```
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|  Version (8) | Message Type (8): 0x01           |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|              Message ID (32)                     |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|              TTL in seconds (32)                 |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|          Service Name Length (16)                |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Service Name (variable)                |
|     (e.g., "oms-engine.production.trading")      |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|        Instance ID Length (16)                   |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|         Instance ID (variable)                   |
|         (UUID v4, node-unique)                   |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Node ID (64)                           |
|                                                  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|          Endpoint Count (8)                      |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|       Endpoints Array (variable)                 |
|   Per endpoint:                                  |
|     Protocol (8): TCP=1, HTTP=2, gRPC=3, etc.   |
|     Address Length (16)                          |
|     Address (variable): host:port or URL         |
|     Weight (16): load balancing weight (0-1000) |
|     Geo Region (8)                               |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|          Metadata Length (16)                    |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|          Metadata (variable, JSON)               |
|   {                                              |
|     "version": "2.3.1",                          |
|     "tags": ["production", "trading", "oms"],    |
|     "capabilities": ["fix-4.4", "rest-api"],     |
|     "health_check_url": "/health",                |
|     "dependencies": ["db-postgres-main"],        |
|     "max_connections": 100,                      |
|     "region": "us-east-1",                       |
|     "zone": "us-east-1a"                          |
|   }                                              |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
```

---

## Name Resolution Algorithm

### Service Naming Convention

```
Format: <service-name>.<namespace>.<domain>

Examples:
  oms-engine.production.trading
  market-data-gateway.staging.research
  risk-engine.production.risk
  payment-gateway.production.finance

Resolution Order:
  1. Exact match on full qualified name
  2. Wildcard match (<service>.*.<domain>)
  3. Alias resolution (CNAME-like)
  4. Default/fallback for namespace
```

### Resolution Flow

```
resolve(service_name, requirements) -> List<ResolvedEndpoint>

Algorithm:
  1. Check L1 Cache (in-memory)
     if cache_hit and not_expired:
       return apply_filters(cached_endpoints, requirements)

  2. Check L2 Cache (local persistent)
     if cache_hit and not_expired:
       promote_to_l1(cached_endpoints)
       return apply_filters(cached_endpoints, requirements)

  3. Directed Resolution (target catalogue server)
     if catalogue_reachable:
       endpoints = catalogue.resolve(service_name)
       cache_all_levels(endpoints)
       return apply_filters(endpoints, requirements)

  4. Gossip Resolution (peer-to-peer, eventual)
     if gossip_enabled:
       query_gossip_peers(service_name, timeout=2s)
       endpoints = aggregate_peer_responses()
       if endpoints:
         cache_all_levels(endpoints)
         return apply_filters(endpoints, requirements)

  5. DNS-like Resolution (if applicable)
     if service_name matches dns_pattern:
       endpoints = dns_resolve(service_name)
       return apply_filters(endpoints, requirements)

  6. Return empty/error
     return RESOLUTION_FAILED

Filter Application (apply_filters):
  1. Health filter: exclude endpoints with health_score < min_health
  2. Version filter: match version range constraint
  3. Capability filter: match required capabilities
  4.Tag filter: match required tags
  5. Geo filter: prefer endpoints in same/adjoining regions
  6. Load filter: prefer endpoints with lower current load
  7. Sort: by weight * (1 / load_factor) * health_score
```

---

## Cache Strategy

### Multi-Level Cache Architecture

```
Client Application
      |
      v
+------------------+
|   L1: In-Memory   |  <-- Fastest (~50ns), Per-process
|   LRU Cache        |      Capacity: 10,000 entries
|   TTL: 30s         |      Eviction: LRU + TTL expiry
+------------------+
      |  (miss)
      v
+------------------+
|  L2: Local Disk   |  <-- Fast (~1ms), Per-node
|  SQLite Cache      |      Capacity: 100,000 entries
|  TTL: 5min         |      Eviction: TTL expiry + DB vacuum
+------------------+
      |  (miss)
      v
+------------------+
|  L3: Redis/Remote |  <-- Moderate (~5ms), Shared cluster
|  Redis Cluster     |      Capacity: 1,000,000 entries
|  TTL: 15min        |      Eviction: TTL expiry
+------------------+
      |  (miss)
      v
+------------------+
|  Catalogue Server  |  <-- Authority, Source of Truth
|  (Authoritative)   |      Always consulted on L3 miss
+------------------+
```

### Cache Coherence Protocol

```
Write Path (Service Registration Change):
  1. Catalogue Server: Update (authoritative write)
  2. Catalogue -> Redis: Publish invalidation event on channel "svc:<name>"
  3. Redis -> All subscribed nodes: Deliver invalidation
  4. Each Node:
     a. Remove entry from L1 immediately
     b. Mark entry as stale in L2 (lazy re-fetch on next access)
     c. Optionally pre-fetch and warm cache for critical services

Read Path:
  1. Check L1 -> return if valid
  2. Check L2 -> promote to L1 -> return if valid
  3. Check L3 -> write-through to L2 and L1 -> return
  4. Query Catalogue -> write-through all levels -> return

Consistency Model: Eventual Consistency
  - Max staleness: L1 TTL (30s) + network propagation delay
  - Critical services: Reduced TTL (5s) in L1
  - Write latency: <100ms to Catalogue; invalidation propagates in <500ms
```

### Cache Stampede Protection

```
When a popular cache entry expires:
  1. First requester acquires a per-key lock (mutex)
  2. First requester fetches from upstream (L2/L3/Catalogue)
  3. Subsequent requesters wait on the lock (with timeout)
  4. Once populated, lock released, all requesters served from cache
  5. Timeout on lock: fall back to stale data if available, else error
```

---

## Deliverables

### Backend Deliverables
1. **Service Registration Protocol** - Full message protocol with REGISTER, UPDATE, DEREGISTER, HEARTBEAT
2. **Service Registration Agent** - Client library for self-registration with auto-re-registration and graceful shutdown
3. **Name Resolution Engine** - Multi-strategy resolver (direct, gossip, centralized, DNS-like)
4. **Gossip Protocol Implementation** - SWIM-like gossip for decentralized discovery with anti-entropy
5. **Centralized Catalogue Server** - Authoritative catalogue with zone delegation and master-slave replication
6. **Service Catalogue Data Store** - In-memory indexed store with persistent backing and query DSL
7. **Multi-Level Cache System** - L1 (LRU memory), L2 (SQLite), L3 (Redis) with coherence protocol
8. **Health-Aware Integration** - Filter unhealthy services, promote recovered, health-based weighting
9. **Discovery API** - Registration, resolution, query, cache stats endpoints

### Frontend Deliverables
1. **Service Discovery Explorer** - Interactive service browser with expandable service tree
2. **Resolution Tester** - Tool to test service name resolution and view resolved endpoints
3. **Endpoint Viewer** - Detail view showing all endpoints for a service with health, load, and geo information
4. **Cache Inspector** - Visibility into L1/L2/L3 cache state, hit rates, and invalidation events
5. **Discovery Statistics** - Real-time stats: registration rate, resolution rate, cache hit ratio, gossip convergence time

### Documentation
1. Service Registration Protocol Specification
2. Service Discovery Architecture Guide
3. Name Resolution Configuration Guide
4. Cache Tuning & Operations Guide

---

## Exit Criteria Checklist

- [ ] **SDV-C1**: Service Registration Protocol correctly handles REGISTER, UPDATE, DEREGISTER, HEARTBEAT with all edge cases
- [ ] **SDV-C2**: Registration agent automatically re-registers on TTL expiry and gracefully deregisters on shutdown
- [ ] **SDV-C3**: Name resolution returns correct endpoints for exact match, wildcard, and alias queries
- [ ] **SDV-C4**: Gossip protocol converges to consistent state across 10 nodes within 5 seconds of a change
- [ ] **SDV-C5**: Centralized catalogue correctly delegates queries across zones
- [ ] **SDV-C6**: Catalogue query engine correctly filters by tags, version range, capabilities, geo, and health
- [ ] **SDV-C7**: L1 cache hit rate >90% for frequently accessed services under normal load
- [ ] **SDV-C8**: Cache coherence: invalidation propagates to all nodes within 500ms of a service change
- [ ] **SDV-C9**: Health-aware discovery correctly excludes services with health score <50
- [ ] **SDV-C10**: Discovery handles 10,000 registered services with <50ms p99 resolution latency
- [ ] **SDV-C11**: All integration tests pass with >90% code coverage
- [ ] **SDV-C12**: Discovery Explorer UI loads service catalogue (1000+ services) in <2 seconds

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer** | 2 | Backend-1 (Protocol, Resolution, Cache), Backend-2 (Registration Agent, Gossip, Catalogue, API) | Core discovery engine, protocols, agents |
| **Frontend Developer** | 1 | Frontend-1 | Explorer UI, resolution tester, cache inspector |
| **QA Engineer** | 1 | QA-1 | Registration simulation, integration tests, scale testing |
| **Backend Lead** | 1 (included in Backend-1) | | Architecture, protocol design |
| **Total** | **4** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-061** | **Gossip convergence delays** - Large mesh may take long to converge, serving stale data | Medium | High | Implement read-repair on resolution; hybrid gossip + centralized fallback; convergence monitoring with alert thresholds; configurable gossip fanout |
| **RSK-062** | **Split-brain during network partition** - Two halves of mesh may register conflicting service states | Medium | High | Version vectors for conflict detection; last-writer-wins with timestamp; partition healing with merge strategy; operator-mediated conflict resolution |
| **RSK-063** | **Cache stampede on popular service** - Many clients request same expired entry simultaneously | Medium | Medium | Per-key mutex locking; request coalescing; probabilistic early expiration (XFetch algorithm); stale-while-revalidate pattern |
| **RSK-064** | **Registration flood** - 1000+ services registering simultaneously after mesh restart | Medium | Medium | Registration rate limiting; jitter on re-registration intervals; batch registration endpoint; staggered TTLs |
| **RSK-065** | **Security: Rogue service registration** - Unauthorized services could register and hijack traffic | Low | Critical | mTLS for all registration traffic; service identity tied to PKI certificate; registration authorization policies; service name namespace ownership |
| **RSK-066** | **Catalogue corruption** - Persistent store corruption loses service data | Low | High | Write-ahead logging (WAL); periodic snapshots; checksum verification; automated recovery from gossip peers on corruption detection |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning; SDV-001 Architecture design; registration protocol spec; cache topology decision (Redis vs embedded); naming convention workshop | Architecture document; Protocol spec draft; Naming convention approved |
| **Day 2** | Tue | Registration Protocol | SDV-002 Registration protocol messages (REGISTER, UPDATE, DEREGISTER, HEARTBEAT); SDV-003 Registration agent library (self-register, re-register, graceful shutdown) | Protocol messages encoded/decoded; Agent library skeleton |
| **Day 3** | Wed | Registration Agent & Name Resolution | SDV-003 Agent library complete; SDV-004 Name resolution core (exact match, wildcard, alias); SDV-006 Centralized resolution fallback | Agent auto-registers and re-registers; Resolver returns endpoints |
| **Day 4** | Thu | Gossip Protocol & Catalogue | SDV-005 Gossip-based resolution (SWIM-like); SDV-007 Service Catalogue data store; SDV-008 Catalogue query engine | Gossip sync between 3 nodes; Catalogue storing/querying services |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; end-to-end registration + resolution flow; gossip convergence test; bug fixing | Mid-sprint demo: service registered, resolved via gossip, endpoints returned |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Multi-Level Cache | SDV-009 Cache architecture finalization; SDV-010 L1 in-memory LRU cache; SDV-011 L2 SQLite local cache | L1 and L2 caches functional with TTL eviction |
| **Day 7** | Tue | L3 Cache & Invalidation | SDV-012 L3 Redis remote cache; SDV-013 Cache invalidation protocol; cache coherence testing | 3-level cache operational; Invalidation propagates correctly |
| **Day 8** | Wed | Health Integration & API | SDV-014 Health Engine integration; SDV-015 Discovery API endpoints; SDV-017 Registration simulator for load testing | Unhealthy services filtered; API serving resolution requests |
| **Day 9** | Thu | Dashboard & Integration | SDV-016 Discovery Explorer UI; end-to-end integration testing; scale testing (10K services); bug fixing | Dashboard fully functional; Scale test results within performance targets |
| **Day 10** | Fri | Sprint Review & Retrospective | SDV-018 Integration tests complete; final demo; protocol spec final; retro; Sprint 17 readiness | Sprint demo; Test report; Protocol spec v1.0; Retro notes |

---

## Notes

1. **Service Naming Convention**: Service names follow a hierarchical dot-separated format: `<name>.<namespace>.<domain>`. Namespaces are organization-defined (production, staging, development, testing). Domains are functional groupings (trading, risk, finance, research). This naming convention maps naturally to DNS and enables delegation.

2. **TTL Management**: Each service registration includes a TTL (default 30 seconds). Services must re-register or send HEARTBEAT before TTL expiry. If TTL expires without renewal, the service is automatically deregistered. Critical services should use TTL=10s; batch/background services can use TTL=120s.

3. **Gossip Protocol Details**:
   - Protocol: SWIM-like (Scalable Weakly-consistent Infection-style Membership)
   - Gossip interval: 1 second (configurable)
   - Fanout: 3 peers per round
   - Ping timeout: 500ms
   - Indirect ping: 2 intermediaries before marking suspect
   - Suspect timeout: 5 seconds before marking failed
   - Anti-entropy: Full state sync every 60 seconds with random peer

4. **Consistency Guarantees**: The discovery system provides eventual consistency. Under normal conditions, a service registration change is visible to all nodes within 5 seconds (gossip convergence + cache TTL). During partition, stale data may be served up to TTL duration.

5. **Service Identity**: Each service instance is identified by a tuple of (Service Name, Instance ID). The Instance ID is a UUID v4 generated at service startup. This allows multiple instances of the same service to register independently. Resolution returns all healthy instances with load balancing weights.

6. **Security Model**:
   - All registration traffic requires mTLS with Narad-issued certificates
   - Service names are namespaced; services can only register under their authorized namespace
   - Registration authorization: verified against service certificate CN/SAN
   - Resolution is read-only and available to any authenticated Narad client

7. **Pre-Sprint 17 Preparation**: Sprint 17 (Routing Engine) will consume resolved endpoints for load balancing and failover. The resolution API must return structured endpoint data including load weight, current health score, geo region, and protocol information.

8. **DNS Integration**: For services that already have DNS entries, the discovery system can act as a DNS server (port 53) and respond to A/AAAA/SRV queries by resolving service names to IP addresses. This enables legacy applications to benefit from Narad discovery without code changes.

9. **Performance Targets**:
   | Operation | P50 | P95 | P99 |
   |-----------|-----|-----|-----|
   | Register service | <5ms | <10ms | <20ms |
   | Resolve (L1 hit) | <0.1ms | <0.5ms | <1ms |
   | Resolve (L2 hit) | <2ms | <5ms | <10ms |
   | Resolve (L3 hit) | <10ms | <20ms | <50ms |
   | Resolve (miss) | <30ms | <50ms | <100ms |
   | Gossip convergence (10 nodes) | <2s | <5s | <10s |

10. **Definition of Done**:
    - Registration protocol spec reviewed and approved
    - Gossip convergence verified on 10-node test mesh
    - Cache coherence validated with chaos testing (node restart, network partition)
    - Health-aware filtering tested with degraded/healthy services
    - Scale test: 10,000 services, resolution p99 <50ms
    - Dashboard renders catalogue with 0 console errors
    - Integration tests >90% code coverage
