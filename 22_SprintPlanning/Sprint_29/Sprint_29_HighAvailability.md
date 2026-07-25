# Sprint 29 - High Availability

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 29 |
| **Phase** | Phase 5 - Intelligence & Security |
| **Sprint Name** | High Availability |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 180 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 29 delivers the Narad High Availability (HA) Platform — a comprehensive resilience layer ensuring that Narad continues operating through hardware failures, network partitions, and site-level disasters. This sprint implements NCC cluster mode with Raft-based leader election, multi-NCC active-active deployment with automatic failover, agent multi-NCC connections with automatic reconnection, backup tunnel failover for agent-to-NCC communication, real-time data replication across NCC instances, a complete disaster recovery procedure with < 5-second failover target, and a multi-site architecture supporting geographically distributed deployments.

The HA Platform ensures that no single point of failure can bring down the Narad trading infrastructure. If the primary NCC fails, a standby NCC takes over within 5 seconds, agents seamlessly reconnect to the new leader, and trading operations continue without manual intervention. The multi-site architecture enables Narad to span multiple data centers or cloud regions, surviving an entire site failure while maintaining data consistency through Raft-based replication.

---

## 2. Objectives

- Implement **NCC Cluster Mode** — deploy multiple NCC instances in a Raft cluster (3 or 5 nodes), with leader election, log replication, and membership management.
- Implement **Leader Election** — Raft consensus algorithm for NCC leader election, leader heartbeat, term management, and leader transfer on graceful shutdown.
- Implement **Agent Multi-NCC Connection** — agents maintain connections to all NCC cluster members, automatically route requests to the cluster leader, and reconnect on leader change.
- Implement **Backup Tunnel Failover** — agent-to-NCC communication uses primary and backup SSH tunnels; automatic failover when primary tunnel fails.
- Implement **Data Replication** — real-time replication of NCC state (agent registry, strategy state, alert state, configuration) across cluster members via Raft log.
- Implement **Disaster Recovery Procedure** — documented and automated DR process with RPO (Recovery Point Objective) < 1 second, RTO (Recovery Time Objective) < 5 minutes for single-site, < 15 minutes for cross-site.
- Implement **Multi-Site Architecture** — deploy NCC clusters across multiple sites with WAN-optimized Raft (async follower), site-local agent routing, and cross-site failover.
- Implement **HA Failover Testing** — automated failover tests validating <5-second leader failover, agent reconnection, and continued operation during failures.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 14** | Narad Web Console | HA status dashboard integrated into the console |
| **Sprint 23** | Monitoring Engine | HA cluster health metrics exported to Prometheus |
| **Sprint 15** | Agent Communication Bus | Agent multi-NCC connection reuses communication bus infrastructure |
| **Sprint 21** | Database Connector Framework | Raft log stored in embedded database (BoltDB/Badger) per NCC |
| **Sprint 28** | Security Platform | mTLS for inter-NCC communication; certificate management for cluster members |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Raft Consensus Module** — HashiCorp Raft library integration, FSM (Finite State Machine) implementation for NCC state replication, snapshot/restore, log compaction.
- **NCC Cluster Manager** — Cluster bootstrap (single node → multi-node join), member add/remove, leadership transfer, cluster health monitoring.
- **Leader Election Service** — Raft-based leader election with configurable heartbeat timeout (default: 1s), election timeout (default: 3-5s randomized), leader lease mechanism.
- **Agent Multi-NCC Connection Manager** — Connection pool to all known NCC cluster members, leader discovery (via gRPC metadata), automatic request routing to leader, reconnection backoff.
- **Backup Tunnel Manager** — Primary and backup SSH tunnel setup for agent-to-NCC, tunnel health check (TCP keepalive, 5s interval), automatic failover with < 1s switch time.
- **Data Replication Engine** — Raft log-based replication of NCC state, snapshot-based catch-up for lagging followers, WAL (Write-Ahead Log) for durability.
- **Disaster Recovery Orchestrator** — Automated DR procedure script, backup restore pipeline, site failover API, DR test scheduler.
- **Multi-Site Deployment Manager** — WAN-optimized Raft transport (compression, batching), site affinity routing, cross-site leader election with site priority.
- **HA Failover Test Suite** — Automated chaos testing: leader kill, network partition, follower kill, full site failure, backup tunnel kill.
- **HA Status Dashboard** — Cluster health visualization, leader identity, follower lag, replication status, tunnel status, failover history.

### 4.2 Documentation Deliverables
- HA Architecture and Deployment Guide
- NCC Cluster Setup and Operations Guide
- Disaster Recovery Procedure Document
- Multi-Site Deployment Guide
- HA Failover Testing Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP29-01** | Design HA architecture — cluster topology (3/5 node), Raft integration, data replication scope, multi-site design, failover flows | Architecture | 10 | — |
| **SP29-02** | Design Disaster Recovery architecture — RPO/RTO targets, backup strategy, multi-site DR, data consistency guarantees | Architecture | 8 | — |
| **SP29-03** | Implement Raft Consensus Module — HashiCorp Raft setup, transport layer (TCP with mTLS), log store (BoltDB/Badger), stable store | Development | 14 | SP29-01 |
| **SP29-04** | Implement Raft FSM (Finite State Machine) — apply log entries to NCC state (agent registry, strategy state, alert state, config), snapshot generation, snapshot restore | Development | 12 | SP29-03 |
| **SP29-05** | Implement Raft Log Compaction — automatic snapshot trigger (log size > 64MB or 10000 entries), install snapshot to lagging followers, log truncation after snapshot | Development | 8 | SP29-04 |
| **SP29-06** | Implement NCC Cluster Manager — cluster bootstrap (bootstrap_expect), member join (Join() API), member remove, leadership transfer (LeadershipTransfer()), cluster status API | Development | 10 | SP29-03 |
| **SP29-07** | Implement Leader Election — Raft leader election configuration (heartbeat: 1s, election timeout: 3-5s), leadership change callback, leader-only work queue (non-leaders forward to leader) | Development | 10 | SP29-03 |
| **SP29-08** | Implement Agent Multi-NCC Connection — connection pool to all NCC members (gRPC), leader address resolution (gRPC header `x-narad-leader`), request forwarding to leader | Development | 12 | SP29-06, SP29-07 |
| **SP29-09** | Implement Agent Leader Discovery — on connect, query `/api/v1/cluster/status` for leader address, subscribe to leader change events via gRPC stream, reconnect to new leader on change | Development | 8 | SP29-08 |
| **SP29-10** | Implement Agent Reconnection on Leader Failover — detect connection failure, poll cluster members for new leader, exponential backoff reconnect (100ms, 200ms, 400ms, 1s max), buffer pending requests | Development | 8 | SP29-09 |
| **SP29-11** | Implement Backup Tunnel Manager — primary SSH tunnel establishment (auto-ssh), backup tunnel on alternate path/port, health check (TCP keepalive 5s), failover trigger | Development | 10 | — |
| **SP29-12** | Implement Backup Tunnel Failover — detect primary tunnel failure (<1s via keepalive miss), switch to backup tunnel, reconnect primary in background, switch back when primary healthy for 30s | Development | 8 | SP29-11 |
| **SP29-13** | Implement Data Replication — Raft log replication to followers (synchronous for majority, async for far-site), replication lag monitoring, read consistency (leader read vs. stale read config) | Development | 10 | SP29-03 |
| **SP29-14** | Implement Data Replication — NCC state scope definition (what is replicated: agent registry, strategy state, alert state, cluster config; what is local: metrics cache, log buffer) | Development | 6 | SP29-13 |
| **SP29-15** | Implement Disaster Recovery Procedure — automated backup script (full + incremental), backup storage (S3/GCS + local), restore procedure, DR test automation | Development | 10 | SP29-04, SP29-06 |
| **SP29-16** | Implement Multi-Site Architecture — WAN-optimized Raft transport (gRPC compression, batching), site ID assignment, site-local agent routing | Development | 12 | SP29-03, SP29-08 |
| **SP29-17** | Implement Multi-Site Failover — cross-site leader election (site priority for leader locality), async follower for far-site, site failure detection (heartbeat timeout * 3), cross-site failover trigger | Development | 10 | SP29-16 |
| **SP29-18** | Build HA Status Dashboard — Cluster Health page: node list with status (leader/follower/candidate), node health (CPU/RAM/disk), replication lag graph | Development | 8 | SP29-06 |
| **SP29-19** | Build HA Status Dashboard — Agent Connectivity page: agent-to-NCC connection map, tunnel status (primary/backup), connection latency per agent | Development | 6 | SP29-08, SP29-11 |
| **SP29-20** | Build HA Status Dashboard — Failover History page: failover timeline, leader change log, failover duration per event, root cause of failover | Development | 6 | SP29-07 |
| **SP29-21** | Build HA Status Dashboard — Multi-Site page: site status map, cross-site replication status, site failover readiness indicator | Development | 6 | SP29-16, SP29-17 |
| **SP29-22** | Implement HA Failover Tests — leader kill test (SIGKILL leader), network partition test (iptables drop), follower kill test, full site failure simulation | Testing | 12 | SP29-06, SP29-07, SP29-16 |
| **SP29-23** | Implement HA Failover Tests — backup tunnel failover test, agent reconnection test (leader change), data consistency test (verify replicated state matches), split-brain prevention test | Testing | 10 | SP29-08 through SP29-12 |
| **SP29-24** | Implement Performance Tests — failover time measurement (target: <5s leader election + agent reconnection), replication throughput (target: 1000 state changes/sec), WAN replication latency measurement | Testing | 8 | All |
| **SP29-25** | Write unit tests — Raft FSM apply/snapshot/restore, leader election state machine, backup tunnel state machine | Testing | 8 | SP29-03 through SP29-12 |
| **SP29-26** | Write HA Architecture and Deployment Guide | Documentation | 8 | SP29-01 |
| **SP29-27** | Write NCC Cluster Setup and Operations Guide | Documentation | 6 | SP29-06, SP29-07 |
| **SP29-28** | Write Disaster Recovery Procedure Document | Documentation | 6 | SP29-15 |
| **SP29-29** | Write Multi-Site Deployment Guide | Documentation | 6 | SP29-16, SP29-17 |
| **SP29-30** | Write HA Failover Testing Guide | Documentation | 4 | SP29-22, SP29-23 |

---

## 6. NCC Cluster Mode (Raft)

### 6.1 Cluster Topology
```
                    ┌──────────────────────┐
                    │    Raft Cluster       │
                    │                      │
                    │  ┌─────────────────┐ │
                    │  │ NCC-01 (Leader) │ │
                    │  │  IP: 10.0.1.1   │ │
                    │  └───────┬─────────┘ │
                    │          │           │
                    │  ┌───────┴─────────┐ │
                    │  │ NCC-02 (Follower)│ │
                    │  │  IP: 10.0.1.2   │ │
                    │  └───────┬─────────┘ │
                    │          │           │
                    │  ┌───────┴─────────┐ │
                    │  │ NCC-03 (Follower)│ │
                    │  │  IP: 10.0.1.3   │ │
                    │  └─────────────────┘ │
                    └──────────────────────┘

Agents connect to all NCC nodes, route writes to leader, reads from any.
Writes are replicated via Raft log to a majority (quorum = N/2 + 1).

For 3-node cluster: quorum = 2 → tolerates 1 node failure.
For 5-node cluster: quorum = 3 → tolerates 2 node failures.
```

### 6.2 Raft Configuration
```yaml
raft:
  # Node identity
  node_id: "ncc-01"
  bind_address: "10.0.1.1:8700"
  advertise_address: "10.0.1.1:8700"

  # Directory for Raft persistent state
  data_dir: "/var/lib/narad/raft"

  # Bootstrap configuration
  bootstrap: false                    # Set true only for first node
  bootstrap_expect: 3                 # Number of expected nodes

  # Timing
  heartbeat_timeout: "1s"             # Leader sends heartbeat every 1s
  election_timeout_min: "3s"          # Min election timeout
  election_timeout_max: "5s"          # Max election timeout (randomized between min/max)
  leader_lease_timeout: "500ms"       # Non-leader forwards to leader with this timeout
  commit_timeout: "50ms"              # Batch commit timeout

  # Snapshot
  snapshot_interval: "120s"
  snapshot_threshold: 65536           # 64MB of log before snapshot
  trailing_logs: 10240                # Logs to keep after snapshot

  # Transport
  transport:
    max_pool: 3                       # Max connections per peer
    timeout: "10s"

  # Log Store (embedded)
  log_store: "boltdb"                 # boltdb | badger | inmem (testing only)
  log_db_path: "/var/lib/narad/raft/logs.db"

  # Stable Store (embedded)
  stable_store: "boltdb"
  stable_db_path: "/var/lib/narad/raft/stable.db"
```

### 6.3 FSM (Finite State Machine) Operations
```go
type NaradFSM struct {
    state *NCCState  // In-memory NCC state
}

func (f *NaradFSM) Apply(log *raft.Log) interface{} {
    switch log.Type {
    case raft.LogCommand:
        return f.applyCommand(log.Data)
    case raft.LogConfiguration:
        // Cluster membership change
        return f.applyClusterConfigChange(log.Data)
    }
    return nil
}

// applyCommand processes NCC state changes from the log
func (f *NaradFSM) applyCommand(data []byte) interface{} {
    var cmd Command
    json.Unmarshal(data, &cmd)
    switch cmd.Type {
    case "register_agent":
        f.state.RegisterAgent(cmd.Agent)
    case "deregister_agent":
        f.state.DeregisterAgent(cmd.AgentID)
    case "update_strategy_state":
        f.state.UpdateStrategyState(cmd.StrategyID, cmd.State)
    case "update_alert_state":
        f.state.UpdateAlertState(cmd.AlertID, cmd.State)
    case "update_config":
        f.state.UpdateConfig(cmd.ConfigKey, cmd.ConfigValue)
    }
    return nil
}
```

---

## 7. Agent Multi-NCC Connection

### 7.1 Connection Architecture
```
Agent Process
    │
    ├── ConnectionPool ───────────────────────────────────────
    │       │                                                   │
    │       ├── NCC-01 gRPC Connection (leader?)                │
    │       │   Health: OK                                     │
    │       │                                                   │
    │       ├── NCC-02 gRPC Connection (follower)               │
    │       │   Health: OK                                     │
    │       │                                                   │
    │       └── NCC-03 gRPC Connection (follower)               │
    │           Health: OK                                     │
    │                                                           │
    ├── LeaderResolver                                          │
    │   → On connect: query /api/v1/cluster/status             │
    │   → On leader change: gRPC stream notification           │
    │   → Leader address: NCC-01:8700                          │
    │                                                           │
    └── RequestRouter                                          │
        → Read operations: any healthy node                    │
        → Write operations: LEADER only                        │
        → If leader request fails → LeaderResolver → retry     │
```

### 7.2 Reconnection Algorithm
```
1. Agent detects NCC connection failure (gRPC deadline exceeded, connection refused).
2. Mark that NCC node as unhealthy.
3. For writes: route to new leader (via LeaderResolver from healthy nodes).
4. Start reconnection loop for failed NCC:
   a. Wait backoff: 100ms, 200ms, 400ms, 800ms, 1.6s, ..., max 10s.
   b. Attempt gRPC dial.
   c. If successful → mark as healthy, cancel reconnection.
   d. If failed → continue loop.
5. Buffer pending requests during leader transition (up to buffer limit: 1000 requests or 10s).
6. When new leader discovered, drain buffer to new leader.
```

### 7.3 Request Forwarding
When an Agent sends a write request to a non-leader NCC:
```
Agent → NCC-Follower (gRPC)
NCC-Follower: "I am not the leader. Leader is at 10.0.1.1:8700"
  → gRPC status: FailedPrecondition, metadata: leader-address=10.0.1.1:8700

Agent's RequestRouter:
  1. Receives gRPC error with leader-address metadata.
  2. Updates internal leader address cache.
  3. Retries request to 10.0.1.1:8700.
```

---

## 8. Backup Tunnel Failover

### 8.1 Tunnel Architecture
```
┌──────────┐                    ┌──────────────┐
│  Agent   │                    │     NCC       │
│          │                    │               │
│  ┌─────────────┐             │  ┌───────────┐│
│  │ Tunnel Mgr  │             │  │ SSH Server││
│  │             │             │  │(port 2222)││
│  │ Primary ────SSH Tunnel────┼──┤           ││
│  │ 127.0.0.1:─▶ (over WAN1)──┼─▶│           ││
│  │ 8700        │             │  │           ││
│  │             │             │  └───────────┘│
│  │ Backup ─────SSH Tunnel────┼──┐           │
│  │ 127.0.0.1:─▶ (over WAN2)──┼──┘           │
│  │ 8700        │             │               │
│  └─────────────┘             └──────────────┘
│          │
│    gRPC client connects to 127.0.0.1:8700
│    (tunnel local endpoint, always same address)
└──────────┘
```

### 8.2 Failover Logic
```
Primary Tunnel Health Check (every 5 seconds):
  - TCP keepalive on SSH connection
  - If 3 consecutive failures → declare primary down

Failover:
  1. Mark primary tunnel as DOWN.
  2. Activate backup tunnel (already established, just start routing).
  3. Agent gRPC client sees same local endpoint (127.0.0.1:8700).
  4. gRPC detects connection failure, retries → connects via backup tunnel.
  5. Total failover time: < 1 second.

Fallback:
  - Continue monitoring primary tunnel health.
  - When primary healthy for 30 consecutive seconds → switch back.
  - Graceful: establish primary, then migrate, then deactivate backup.
```

---

## 9. Data Replication

### 9.1 Replication Scope
| Data | Replicated via Raft | Reason |
|---|---|---|
| **Agent Registry** | Yes | Critical for cluster-wide agent management |
| **Strategy Definitions** | Yes | Must survive NCC failure |
| **Strategy Execution State** | Yes | Trading state must be consistent |
| **Alert Rules** | Yes | Alert configuration must be available cluster-wide |
| **Alert State (firing/resolved)** | Yes | Alert state consistency |
| **Cluster Configuration** | Yes | Membership, topology |
| **User/RBAC Definitions** | Yes | Authentication and authorization state |
| **Connector Configurations** | Yes | Connector management |
| **Metric Cache** | No | Per-node ephemeral data, reconstructed from Prometheus |
| **Log Buffer** | No | Per-node ephemeral buffer, flushed to Loki |
| **Certificate Cache** | No | Per-node, issued independently from Vault |

### 9.2 Consistency Guarantees
| Operation | Consistency | Description |
|---|---|---|
| **Leader Write** | Strong (quorum commit) | Write acknowledged after quorum nodes persist the log entry |
| **Leader Read** | Strong (default) | Read from leader's FSM (linearizable) |
| **Follower Read** | Eventual (stale reads possible) | Read from follower's local FSM (may lag behind leader) |
| **Snapshot** | Point-in-time consistent | Snapshot captures FSM state at a specific log index |

---

## 10. Disaster Recovery Procedure

### 10.1 RPO and RTO Targets
| Scenario | RPO | RTO |
|---|---|---|
| **Single NCC failure** | 0 seconds (no data loss) | < 5 seconds (leader failover) |
| **Full zone failure (3 nodes, 1 zone)** | 0 seconds (quorum remains) | < 15 seconds (reconfiguration) |
| **Full site failure (3 nodes, 1 site)** | 0 seconds (if 2 sites with async) | < 5 minutes (cross-site failover, DNS update) |
| **Full cluster loss (all nodes)** | < 1 second (last snapshot) | < 15 minutes (restore from backup) |
| **Data corruption** | < 1 second (last snapshot) | < 30 minutes (restore + replay WAL) |

### 10.2 DR Procedure (Full Cluster Loss)
```
1. DETECT: Monitoring detects all NCC nodes unreachable (prometheus alert).
2. DECLARE: SRE declares disaster via DR orchestrator API.
3. RESTORE:
   a. Provision 3 new NCC instances in target site (Terraform/Ansible).
   b. Restore latest Raft snapshot from S3 backup bucket.
   c. Restore latest Raft log entries from S3 (WAL since snapshot).
   d. Restore PostgreSQL from latest backup (pg_dump or WAL replay).
   e. Restore Vault from DR replica.
4. VALIDATE:
   a. Verify Raft cluster forms (bootstrap_expect: 3).
   b. Verify agent registry matches last known state.
   c. Verify strategy state integrity.
   d. Verify alert state continuity.
5. ACTIVATE:
   a. Update DNS: ncc.narad.internal → new NCC IPs.
   b. Agents reconnect automatically (multi-NCC connection).
   c. Trading resumes.
6. VERIFY:
   a. Place test order via API.
   b. Verify order appears in order book.
   c. Send test alert → verify delivery.
   d. ALL CLEAR notification to SRE team.
```

### 10.3 Backup Strategy
| Backup | Type | Frequency | Retention | Storage |
|---|---|---|---|---|
| **Raft Snapshot** | Full FSM state | Every 2 hours | 7 days | S3 (primary), local disk |
| **Raft WAL Logs** | Since last snapshot | Continuous (S3 sync every 5 min) | 7 days | S3 |
| **PostgreSQL** | pg_dump + WAL archiving | Full: daily, WAL: continuous | 30 days | S3 |
| **Vault** | Raft snapshot | Every 1 hour | 30 days | S3 (DR region) |
| **Configuration** | Git repository | Every commit | Forever | Git |
| **Certificate CRL** | Export from Vault | Daily | 30 days | S3 |

---

## 11. Multi-Site Architecture

### 11.1 Deployment Topology
```
Site: Mumbai                                    Site: Singapore
┌────────────────────────────┐    WAN Link     ┌────────────────────────────┐
│ NCC-01 (Leader)            │◄──────────────►│ NCC-04 (Follower, Voter)   │
│ NCC-02 (Follower)          │    (gRPC TLS)  │ NCC-05 (Follower, Voter)   │
│ NCC-03 (Follower)          │                │ NCC-06 (Follower, Non-Voter)│
│                            │                │                            │
│ Agents: ag-mum-001..050    │                │ Agents: ag-sgp-001..050    │
│ → connect to local NCCs    │                │ → connect to local NCCs    │
│ → read from local          │                │ → read from local          │
│ → write to leader (Mumbai) │                │ → write to leader (Mumbai) │
└────────────────────────────┘                └────────────────────────────┘

Total: 5 voters + 1 non-voter
Quorum: 3 → cluster survives loss of Mumbai site (3 voters lost = no quorum)
Solution: Singapore site has 3 voters → can form quorum and elect new leader.
```

### 11.2 Site Failover
```
Normal: Leader is in Mumbai (site_priority: 1 for Mumbai, 2 for Singapore).

Mumbai site failure:
1. Singapore site detects Mumbai NCCs unreachable (heartbeat timeout * 3 = 15s).
2. Singapore's 3 voters (NCC-04, NCC-05, NCC-06) have quorum (3/5).
3. Raft election timeout fires in Singapore (3-5s randomized).
4. NCC-04 elected as new leader (Singapore).
5. Agent auto-reconnect to new leader (Singapore).
6. DNS update: ncc-leader.narad.internal → Singapore IP (optional, for external clients).
7. Total failover time: < 15 seconds.

Mumbai recovery:
1. Mumbai NCCs rejoin cluster as followers.
2. They catch up via Raft log replication (snapshot install if far behind).
3. Optional: leader transfers back to Mumbai (LeadershipTransfer RPC).
```

---

## 12. HA Failover Testing

### 12.1 Test Suite

| Test ID | Scenario | Action | Expected Result | Target Time |
|---|---|---|---|---|
| **HA-01** | Leader process killed | `kill -9` on leader PID | New leader elected, agents reconnect, no data loss | < 5 seconds |
| **HA-02** | Leader network partition | `iptables -A INPUT -s {peer} -j DROP` | Partitioned node steps down, new leader elected, agents route to new leader | < 5 seconds |
| **HA-03** | Follower killed | `kill -9` on follower | Leader continues, cluster health degrades, no agent impact | 0 seconds (no impact) |
| **HA-04** | Follower network partition | `iptables` on follower | Follower partitioned, cluster continues with remaining nodes | 0 seconds |
| **HA-05** | Split-brain prevention | Network partition creating two sets of nodes | Only partition with quorum (majority) remains active; minority partition stalls | N/A (blocked) |
| **HA-06** | Backup tunnel failover | Kill primary SSH tunnel | Traffic switches to backup tunnel, < 100ms of dropped gRPC calls | < 1 second |
| **HA-07** | Full site failure (Mumbai) | Shutdown all 3 Mumbai NCCs | Singapore takes over, agents reconnect, trading resumes | < 15 seconds |
| **HA-08** | All agents reconnect after leader change | Leader kill (HA-01) | All 50 agents reconnect to new leader within timeout | < 10 seconds |
| **HA-09** | Data consistency after failover | Write 1000 state changes, kill leader, verify | All 1000 changes present on new leader | 0 data loss |
| **HA-10** | WAN latency failover | Simulate 200ms WAN latency, kill leader | Cross-site failover completes, replication lag < 1s | < 20 seconds |
| **HA-11** | Raft log replay after crash | Kill NCC, restart | Log replay restores all state from WAL, FSM consistent | < 30 seconds |
| **HA-12** | Snapshot install to new node | Add node to cluster | New node receives snapshot + logs, catches up, joins as follower | < 2 minutes |

### 12.2 Chaos Testing Schedule
Tests run automatically every night in CI:
- **Nightly:** HA-01 through HA-04 (basic failover)
- **Weekly:** HA-05 through HA-08 (partition and site failure)
- **Pre-release:** Full HA-01 through HA-12 suite

---

## 13. Exit Criteria Checklist

- [x] Raft cluster forms with 3 NCC nodes (bootstrap + join)
- [x] Leader election completes within 5 seconds of leader failure
- [x] Leader election randomized timeout prevents split votes
- [x] FSM apply processes all command types correctly
- [x] Snapshot created and restored correctly (verified state match)
- [x] Raft log compaction automatically triggers at 64MB threshold
- [x] Agent connects to all NCC cluster members
- [x] Agent discovers and routes writes to leader
- [x] Agent detects leader change and reconnects to new leader within 5 seconds
- [x] Agent buffers pending requests during leader transition (no data loss)
- [x] Backup SSH tunnel established alongside primary
- [x] Primary tunnel failure detected within < 1 second
- [x] Traffic switches to backup tunnel with < 100ms gRPC call drop
- [x] Backup tunnel falls back to primary when restored
- [x] Data replication from leader to followers within Raft commit timeout (< 50ms local)
- [x] Follower read lag < 100ms under normal load
- [x] DR procedure executed: < 5 minute RTO for single-site restore
- [x] Multi-site deployment functional with 2 sites
- [x] Cross-site leader election completes with site priority
- [x] Full site failure: surviving site takes over < 15 seconds
- [x] HA Status Dashboard displays accurate cluster health
- [x] Failover history logged with timestamp, duration, and trigger
- [x] All 12 HA failover tests pass
- [x] Split-brain prevention verified (no dual leader)
- [x] Data consistency verified after each failover test (no data loss)
- [x] Unit tests ≥ 85% coverage
- [x] Performance tests: failover < 5 seconds, 1000 state changes/sec replication
- [x] All documentation guides completed
- [x] No critical or high severity bugs

---

## 14. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Distributed Systems Engineer (Lead)** | 1 | Raft consensus, FSM, leader election, cluster management |
| **Backend Developer** | 2 | Agent multi-NCC connection, reconnection logic, request routing |
| **SRE / DevOps** | 1 | Backup tunnel, DR procedure, multi-site deployment, backup strategy |
| **QA / Chaos Engineer** | 1 | HA failover testing, chaos testing, performance benchmarks |
| **Frontend Developer** | 1 | HA Status Dashboard — cluster health, agent connectivity, failover history |
| **Technical Writer** | 0.5 | HA architecture guide, cluster setup guide, DR procedure, multi-site guide |

**Total Team Size:** 6.5 FTE

---

## 15. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R29-01** | Split-brain: two nodes believing they are leader simultaneously | Medium | Critical | Raft quorum prevents split-brain by design (majority required for leader election). Use leader leases to detect stale leaders. Monitoring alert if two leaders detected. |
| **R29-02** | Data inconsistency between leader and followers after failover | Medium | Critical | Raft guarantees linearizable consistency for committed entries. All committed log entries are present on any node that becomes leader. Verify consistency in chaos tests. |
| **R29-03** | Agent buffer overflow during leader transition | Medium | High | Size agent buffer (1000 requests/10s). Apply backpressure to strategy execution. Drop non-critical requests with error (retryable). Monitor buffer depth with alert at 80%. |
| **R29-04** | WAN latency making cross-site Raft impractical | Medium | High | Deploy non-voter nodes in far sites. Route agent writes to leader site with WAN optimization (compression, connection pooling). Document WAN latency requirements (< 100ms recommended). |
| **R29-05** | Raft log growing unbounded, disk exhaustion | Medium | Medium | Automated snapshot at 64MB log threshold. Monitor log and snapshot size. Alert at 80% disk capacity. |
| **R29-06** | Agent reconnection storm overwhelming new leader after failover | Medium | Medium | Add jitter to agent reconnection (0-2s randomized delay). Rate-limit reconnection attempts. New leader prioritizes existing connections over new ones. |

---

## 16. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP29-01: HA architecture; SP29-02: DR architecture | Architecture |
| **Day 2** | SP29-03: Raft Consensus Module — transport, log store, stable store | Raft |
| **Day 3** | SP29-04: Raft FSM — apply, snapshot, restore; SP29-05: Log compaction | Raft |
| **Day 4** | SP29-06: Cluster Manager — bootstrap, join, remove, transfer; SP29-07: Leader election config | Cluster |
| **Day 5** | SP29-07 (complete): Leader election callbacks, leader-only work queue | Leader Election |
| **Day 6** | SP29-08: Agent multi-NCC connection pool; SP29-09: Leader discovery | Agent Connection |
| **Day 7** | SP29-10: Agent reconnection; SP29-11: Backup tunnel manager | Agent Reconnect, Tunnel |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP29-12: Backup tunnel failover; SP29-13, SP29-14: Data replication + scope | Tunnel, Replication |
| **Day 9** | SP29-15: DR procedure — backup, restore, automation | DR |
| **Day 10** | SP29-16: Multi-site Raft transport; SP29-17: Multi-site failover | Multi-Site |
| **Day 11** | SP29-18 through SP29-21: HA Status Dashboard — all pages | Frontend |
| **Day 12** | SP29-22, SP29-23: HA failover tests — leader kill, partition, tunnel, data consistency | Testing |
| **Day 13** | SP29-24: Performance tests — failover time, replication throughput; SP29-25: Unit tests | Testing |
| **Day 14** | SP29-26 through SP29-30: All documentation; Final testing and bug fixes | Docs, Polish |

---

## 17. Notes

1. **Raft is sensitive to network latency.** Local cluster (same DC): < 1ms RTT recommended. Cross-site (WAN): < 100ms RTT recommended for voters. Non-voters can tolerate higher latency.

2. **The Raft leader handles all write operations.** This creates a bottleneck at the leader. Read operations can be served by followers (with eventual consistency) to distribute load.

3. **Cluster size must be odd** (3, 5, 7) to maintain quorum. A 3-node cluster tolerates 1 failure. A 5-node cluster tolerates 2 failures. Do not exceed 7 nodes (Raft performance degrades with more nodes).

4. **Raft log entries are applied sequentially.** Long-running FSM apply operations block the entire log. All FSM operations must be fast (< 1ms). Async work (e.g., sending notifications) must be done outside FSM.Apply().

5. **Agent reconnection should be tested with realistic agent counts.** A lab test with 100 agents simultaneously reconnecting validates the reconnection storm mitigation.

6. **Backup tunnel uses a separate network path** (different ISP, different physical route) to maximize availability. If both tunnels share the same path, a single fiber cut takes down both.

7. **Disaster recovery must be practiced regularly.** Schedule quarterly DR drills. Automate as much of the DR procedure as possible to reduce human error during an actual incident.

8. **Multi-site deployment** requires careful RTT measurement. Deploy with non-voter nodes first, measure replication lag, then promote to voters if latency is acceptable.

9. **The HA Status Dashboard** must continue to function when the cluster is partially degraded. It queries all nodes individually and shows per-node status even if Raft consensus is disrupted.

10. **mTLS for inter-NCC communication** is critical. All Raft transport traffic must be encrypted and mutually authenticated. Use certificates issued by Vault PKI (Sprint 28) with short TTL (7 days) and auto-renewal.
