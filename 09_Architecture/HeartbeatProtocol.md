# Narad Heartbeat Protocol Specification

## 1. Overview

The Heartbeat Protocol is a lightweight, high-frequency mechanism used by Narad Agents to report their health status to the Narad Control Center (NCC). It operates over the persistent gRPC control channel between each Agent and the NCC, providing continuous liveness monitoring, metrics piggybacking, and rapid failure detection.

### Core Requirements

| Requirement | Metric |
|---|---|
| **Frequency** | Configurable 250-500ms interval |
| **Latency** | < 5ms processing overhead per heartbeat |
| **Payload** | Agent status + key metrics in a compact binary format |
| **Failure Detection** | 3 missed = DEGRADED, 5 missed = DISCONNECTED |
| **Adaptability** | Dynamically adjust interval based on network conditions |
| **Batching** | Combine multiple agent heartbeats in a single message at NCC side |

---

## 2. Protocol Overview

```mermaid
sequenceDiagram
    participant AGENT as Narad Agent
    participant NCC as Narad Control Center

    Note over AGENT,NCC: Persistent gRPC bidirectional stream

    AGENT->>NCC: StreamHeartbeats (opens stream)

    loop Every 250-500ms
        AGENT->>NCC: HeartbeatFrame {
            agent_id, sequence, timestamp,
            status: HEALTHY,
            cpu, memory, active_conns,
            tunnel_states, metrics_snapshot
        }
        NCC->>AGENT: HeartbeatAck {
            sequence, timestamp_received,
            commands: [],
            delta_config: null
        }
    end

    Note over NCC: --- Agent goes silent ---

    Note over NCC: 3 missed (750ms - 1500ms)
    NCC->>NCC: Mark agent DEGRADED
    NCC->>NCC: Alert: AgentDegraded

    Note over NCC: 5 missed (1250ms - 2500ms)
    NCC->>NCC: Mark agent DISCONNECTED
    NCC->>NCC: Alert: AgentDisconnected
    NCC->>NCC: Trigger failover for affected routes

    Note over AGENT: --- Agent recovers ---
    AGENT->>NCC: HeartbeatFrame { reconnect: true }
    NCC->>AGENT: HeartbeatAck { full_sync: true, config_snapshot }
    NCC->>NCC: Mark agent HEALTHY
```

---

## 3. Heartbeat Message Format

### 3.1 Heartbeat Frame (Agent → NCC)

```protobuf
message HeartbeatFrame {
  // Identification
  string agent_id = 1;               // UUID of the agent
  uint64 sequence = 2;               // Monotonically increasing sequence number
  int64 timestamp_sent_ns = 3;       // Unix timestamp in nanoseconds (agent's clock)
  bool is_reconnect = 4;             // True if this is first heartbeat after reconnection

  // Agent Status
  AgentStatus status = 5;            // Current agent status
  
  // Resource Metrics
  float cpu_usage_percent = 6;       // CPU usage (0.0-100.0)
  float memory_usage_percent = 7;    // Memory usage (0.0-100.0)
  uint64 memory_used_bytes = 8;      // Absolute memory used
  uint64 memory_total_bytes = 9;     // Total system memory
  float disk_usage_percent = 10;     // Disk usage (0.0-100.0)
  uint32 open_file_descriptors = 11; // Current open FDs
  float load_average_1m = 12;        // System load 1-minute average
  float load_average_5m = 13;        // System load 5-minute average
  
  // Network Metrics
  uint64 bytes_sent_total = 14;      // Cumulative bytes sent since agent start
  uint64 bytes_received_total = 15;  // Cumulative bytes received since agent start
  uint32 active_tunnels = 16;        // Number of active tunnels
  uint32 active_channels = 17;       // Total active channels across all tunnels
  uint32 messages_processed = 18;    // Total messages processed since last heartbeat
  uint32 messages_failed = 19;       // Total messages failed since last heartbeat
  float p50_latency_ms = 20;         // 50th percentile latency
  float p95_latency_ms = 21;         // 95th percentile latency
  float p99_latency_ms = 22;         // 99th percentile latency
  
  // Tunnel Health Summary
  repeated TunnelHealthBrief tunnel_summaries = 23;
  
  // Service Health
  repeated ServiceHealthBrief service_summaries = 24;
  
  // Error Summary
  uint32 total_errors_since_last = 25;
  repeated ErrorTypeCount error_counts = 26;
  
  // Uptime
  uint64 uptime_seconds = 27;        // Agent uptime in seconds
  
  // Clock Drift Estimate
  int64 clock_offset_estimate_ns = 28; // Estimated offset from NCC clock
  
  // Adaptive Heartbeat Parameters
  float network_rtt_ms = 29;         // Measured RTT to NCC
  float network_jitter_ms = 30;      // Measured jitter to NCC
  float packet_loss_percent = 31;    // Observed message loss rate
  uint32 suggested_interval_ms = 32; // Agent's suggested heartbeat interval
}

enum AgentStatus {
  HEALTHY = 0;       // Running normally
  DEGRADED = 1;      // Some issues detected
  BUSY = 2;          // High load, but healthy
  STARTING = 3;      // Agent booting up
  DRAINING = 4;      // Graceful shutdown in progress
  UNKNOWN = 5;       // Unknown (should not happen)
}

message TunnelHealthBrief {
  string tunnel_id = 1;
  string dest_agent_id = 2;
  TunnelState tunnel_state = 3;
  float rtt_ms = 4;
  uint32 active_channels = 5;
  float health_score = 6;
}

message ServiceHealthBrief {
  string service_name = 1;
  ServiceState state = 2;
  uint32 active_connections = 3;
  float error_rate = 4;
  float avg_response_ms = 5;
}

message ErrorTypeCount {
  string error_code = 1;
  uint32 count = 2;
}
```

### 3.2 Heartbeat ACK Frame (NCC → Agent)

```protobuf
message HeartbeatAck {
  // Echo fields
  uint64 sequence = 1;               // Echo of the heartbeat's sequence number
  int64 timestamp_received_ns = 2;   // When NCC received the heartbeat (NCC clock)
  int64 original_timestamp_ns = 3;   // Echo of agent's timestamp_sent_ns
  
  // Commands from NCC to Agent
  repeated AgentCommand commands = 4;
  
  // Configuration updates (piggybacked to save round trips)
  ConfigDelta config_delta = 5;
  
  // Route updates
  RouteDelta route_delta = 6;
  
  // NCC acknowledgment of agent status
  AgentStatus acknowledged_status = 7;
  
  // Heartbeat configuration
  HeartbeatConfig heartbeat_config = 8;
  
  // Clock synchronization
  int64 ncc_clock_ns = 9;            // Current NCC clock time (for NTP-like sync)
  
  // Full sync requested
  bool full_sync_requested = 10;     // Agent should re-sync all state
}

message AgentCommand {
  enum CommandType {
    RESTART = 0;
    DRAIN = 1;
    UPDATE_CONFIG = 2;
    ROTATE_CERTS = 3;
    ENABLE_DEBUG = 4;
    DISABLE_DEBUG = 5;
    RECONNECT_TUNNEL = 6;
    CLOSE_TUNNEL = 7;
    UPDATE_HEARTBEAT_INTERVAL = 8;
    FLUSH_CACHE = 9;
  }
  CommandType type = 1;
  bytes payload = 2;                 // Command-specific data
  int64 deadline_ns = 3;            // Must execute by this time
  string command_id = 4;            // Unique command ID for tracking
}

message HeartbeatConfig {
  uint32 interval_ms = 1;            // Desired heartbeat interval
  uint32 missed_degraded = 2;        // Missed count before DEGRADED
  uint32 missed_disconnected = 3;    // Missed count before DISCONNECTED
  bool adaptive_enabled = 4;         // Whether adaptive mode is enabled
  uint32 adaptive_min_ms = 5;        // Minimum adaptive interval
  uint32 adaptive_max_ms = 6;        // Maximum adaptive interval
  float adaptive_jitter_factor = 7;  // Jitter factor for adaptive mode
}
```

---

## 4. Heartbeat Timing

### 4.1 Interval Configuration

| Parameter | Default | Min | Max | Description |
|---|---|---|---|---|
| `interval_ms` | 300ms | 100ms | 5000ms | Desired heartbeat interval |
| `missed_degraded` | 3 | 2 | 10 | Missed heartbeats before DEGRADED |
| `missed_disconnected` | 5 | 3 | 20 | Missed heartbeats before DISCONNECTED |
| `adaptive_enabled` | true | — | — | Enable adaptive interval |
| `adaptive_min_ms` | 200ms | 100ms | — | Minimum adaptive interval |
| `adaptive_max_ms` | 500ms | — | 10000ms | Maximum adaptive interval |
| `adaptive_jitter` | 0.1 (10%) | 0.0 | 0.5 | Random jitter added to interval |
| `heartbeat_timeout_ms` | 1500ms | 500ms | 10000ms | NCC-side timeout for a single heartbeat |

### 4.2 Jitter

To prevent heartbeat synchronization (where all agents send simultaneously), each heartbeat interval is randomized:

```
actual_interval = interval_ms * (1 + random(-jitter, +jitter))
```

For example, with `interval_ms=300` and `jitter=0.1`:
- Actual intervals range from 270ms to 330ms
- Prevents correlated bursts at the NCC

---

## 5. Missed Heartbeat Thresholds

### 5.1 Detection Logic (NCC Side)

```
State Machine (per agent):

HEALTHY + [3 missed heartbeats] → DEGRADED
HEALTHY + [5 missed heartbeats] → DISCONNECTED (escalates through DEGRADED)
DEGRADED + [2 more missed]     → DISCONNECTED
DEGRADED + [first ACK]         → HEALTHY (quick recovery)
DISCONNECTED + [first ACK]     → HEALTHY (with full_sync flag)
```

### 5.2 Missed Heartbeat Counter

```go
// Simplified tracking logic on NCC side
type AgentHeartbeatTracker struct {
    AgentID           string
    LastSequence      uint64
    LastHeartbeatTime time.Time
    MissedCount       uint32
    Status            AgentStatus
    
    // Adaptive parameters
    ExpectedInterval  time.Duration
    JitterWindow      time.Duration
}

func (t *AgentHeartbeatTracker) CheckTimeout(now time.Time) AgentStatus {
    timeout := t.ExpectedInterval + t.JitterWindow
    elapsed := now.Sub(t.LastHeartbeatTime)
    
    // Calculate how many heartbeats should have been received
    expectedCount := int(elapsed / t.ExpectedInterval)
    t.MissedCount = uint32(expectedCount)
    
    switch {
    case t.MissedCount >= MissedDisconnected:
        return DISCONNECTED
    case t.MissedCount >= MissedDegraded:
        return DEGRADED
    default:
        return HEALTHY
    }
}
```

### 5.3 Time-Based Thresholds Table

| Interval | 3 Missed (DEGRADED) | 5 Missed (DISCONNECTED) |
|---|---|---|
| 250ms | 750ms | 1250ms |
| 300ms | 900ms | 1500ms |
| 500ms | 1500ms | 2500ms |
| 1000ms | 3000ms | 5000ms |

---

## 6. Heartbeat Tracking Algorithm

### 6.1 NCC-Side Tracking

The NCC maintains a **heartbeat tracker** for every connected agent:

```
HeartbeatTracker {
    agent_id: UUID
    state: HEALTHY | DEGRADED | DISCONNECTED
    
    // Sequence tracking
    last_sequence: uint64
    last_timestamp: int64 (NCC time when last heartbeat received)
    last_agent_timestamp: int64 (agent's timestamp from last heartbeat)
    
    // Interval tracking
    expected_interval_ms: uint32
    actual_intervals: RingBuffer(16)  // Last 16 actual intervals
    avg_interval_ms: float           // Running average
    interval_stddev_ms: float        // Running standard deviation
    
    // Miss tracking
    missed_count: uint32
    total_missed: uint64 (lifetime)
    
    // Gap detection
    gap_count: uint64  // Number of sequence gaps detected
    max_gap: uint64    // Largest sequence gap
    
    // Clock tracking
    estimated_clock_offset_ns: int64
    clock_drift_rate: float  // ppm
    
    // Health history
    state_transitions: []StateTransition
    last_state_change: int64
    
    // Metrics
    delivery_rate: float  // heartbeats received / heartbeats expected
}
```

### 6.2 Sequence Gap Detection

When a heartbeat is received, the NCC checks the sequence number for gaps:

```
function processHeartbeat(heartbeat):
    agent = trackers[heartbeat.agent_id]
    
    // Check for missed heartbeats
    if heartbeat.sequence > agent.last_sequence + 1:
        // There was a gap
        gap_size = heartbeat.sequence - agent.last_sequence - 1
        agent.gap_count += 1
        agent.max_gap = max(agent.max_gap, gap_size)
        agent.missed_count += gap_size
        
        // Log the gap
        logger.Warn("Heartbeat sequence gap detected",
            "agent", heartbeat.agent_id,
            "expected", agent.last_sequence + 1,
            "received", heartbeat.sequence,
            "gap_size", gap_size)
    
    // Update tracking
    agent.last_sequence = heartbeat.sequence
    agent.last_timestamp = now()
    agent.last_agent_timestamp = heartbeat.timestamp_sent_ns
    agent.missed_count = 0  // Reset on successful receive
    
    // Update interval stats
    actual_interval = now() - agent.last_timestamp
    agent.actual_intervals.push(actual_interval)
    agent.avg_interval_ms = agent.actual_intervals.mean()
    agent.interval_stddev_ms = agent.actual_intervals.stdev()
    
    // Update clock offset
    rtt_estimate = now() - heartbeat.timestamp_sent_ns
    agent.estimated_clock_offset_ns = heartbeat.timestamp_sent_ns + (rtt_estimate / 2) - now()
    
    // Check state transitions
    if agent.state == DEGRADED:
        transitionAgentState(agent, HEALTHY)
    elif agent.state == DISCONNECTED:
        transitionAgentState(agent, HEALTHY)
        requestFullSync(agent)
```

### 6.3 State Transition Actions

| Transition | NCC Actions | Agent Impact |
|---|---|---|
| HEALTHY → DEGRADED | - Log warning<br>- Emit `agent.degraded` alert<br>- Begin tracking degradation duration | No immediate impact |
| DEGRADED → HEALTHY | - Log recovery<br>- Clear alert | — |
| DEGRADED → DISCONNECTED | - Log error<br>- Emit `agent.disconnected` alert<br>- Mark all routes through this agent as unhealthy<br>- Trigger failover for dependent services<br>- Stop sending config updates | Services rerouted |
| DISCONNECTED → HEALTHY | - Log recovery<br>- Clear alert<br>- Request full config sync<br>- Recalculate routes | Agent re-syncs all state |
| ANY → HEALTHY (reconnect) | Same as DISCONNECTED → HEALTHY | Full re-sync |

---

## 7. Adaptive Heartbeat

### 7.1 Adaptation Algorithm

The heartbeat interval dynamically adjusts based on network conditions and agent load:

```
function computeAdaptiveInterval(heartbeat):
    // Factors affecting interval
    network_factor = 1.0
    load_factor = 1.0
    error_factor = 1.0
    
    // 1. Network latency: lower latency → faster heartbeats
    if heartbeat.network_rtt_ms < 10:
        network_factor = 0.7  // Very fast: increase frequency
    elif heartbeat.network_rtt_ms < 50:
        network_factor = 1.0  // Normal
    elif heartbeat.network_rtt_ms < 200:
        network_factor = 1.5  // Slower: reduce frequency
    else:
        network_factor = 2.0  // Very slow: significantly reduce
    
    // 2. Agent load: higher load → reduce heartbeat frequency
    if heartbeat.cpu_usage_percent > 80:
        load_factor = 2.0
    elif heartbeat.cpu_usage_percent > 60:
        load_factor = 1.5
    elif heartbeat.cpu_usage_percent > 40:
        load_factor = 1.2
    else:
        load_factor = 1.0
    
    // 3. Error rate: more errors → more frequent checks
    total_rate = heartbeat.messages_failed / max(heartbeat.messages_processed, 1)
    if total_rate > 0.05:
        error_factor = 0.5  // Increase frequency for faster detection
    elif total_rate > 0.01:
        error_factor = 0.8
    else:
        error_factor = 1.0
    
    // Compute new interval
    new_interval = base_interval * network_factor * load_factor * error_factor
    
    // Clamp to allowed range
    new_interval = clamp(new_interval, adaptive_min_ms, adaptive_max_ms)
    
    return new_interval
```

### 7.2 Adaptation State Machine

```mermaid
stateDiagram-v2
    [*] --> NORMAL: Initial connection
    
    NORMAL --> FAST: Low RTT (<10ms) + low load
    NORMAL --> SLOW: High RTT (>200ms) or high load
    
    FAST --> NORMAL: RTT increases or load increases
    FAST --> SLOW: High error rate
    
    SLOW --> NORMAL: RTT decreases or load decreases
    SLOW --> FAST: Error rate increases (need faster detection)
    
    note right of FAST: Interval: 200-250ms<br/>CPU overhead: ~2%
    note right of NORMAL: Interval: 300-400ms<br/>CPU overhead: ~1%
    note right of SLOW: Interval: 400-500ms<br/>CPU overhead: ~0.5%
```

### 7.3 Adaptation Boundaries

| State | Interval Range | Conditions |
|---|---|---|
| **FAST** | 200-250ms | RTT < 10ms, CPU < 40%, Error rate > 1% |
| **NORMAL** | 300-400ms | Default state; normal conditions |
| **SLOW** | 400-500ms | RTT > 200ms OR CPU > 60% |

---

## 8. Metrics Collection

### 8.1 Per-Agent Heartbeat Metrics

```
# Heartbeat delivery metrics
narad_heartbeat_sent_total{agent_id}
narad_heartbeat_received_total{agent_id}
narad_heartbeat_missed_total{agent_id}
narad_heartbeat_sequence_gaps_total{agent_id}
narad_heartbeat_delivery_rate{agent_id}   # 0.0 to 1.0

# Timing metrics
narad_heartbeat_interval_ms{agent_id, quantile="0.5"}
narad_heartbeat_interval_ms{agent_id, quantile="0.95"}
narad_heartbeat_interval_ms{agent_id, quantile="0.99"}
narad_heartbeat_rtt_ms{agent_id, quantile="0.5"}
narad_heartbeat_rtt_ms{agent_id, quantile="0.99"}
narad_heartbeat_jitter_ms{agent_id}

# State metrics
narad_heartbeat_agent_state{agent_id}     # Gauge: 0=HEALTHY, 1=DEGRADED, 2=DISCONNECTED
narad_heartbeat_degraded_duration_seconds{agent_id}
narad_heartbeat_state_transitions_total{agent_id, from_state, to_state}

# Resource metrics (extracted from heartbeat)
narad_agent_cpu_usage_percent{agent_id}
narad_agent_memory_usage_percent{agent_id}
narad_agent_disk_usage_percent{agent_id}
narad_agent_open_fds{agent_id}
narad_agent_load_average_1m{agent_id}
narad_agent_uptime_seconds{agent_id}

# Tunnel metrics (extracted from heartbeat summaries)
narad_agent_active_tunnels{agent_id}
narad_agent_active_channels{agent_id}
narad_agent_bytes_sent_total{agent_id}
narad_agent_bytes_received_total{agent_id}

# Error metrics
narad_agent_errors_total{agent_id, error_code}
narad_agent_error_rate{agent_id}

# Adaptive heartbeat metrics
narad_heartbeat_adaptive_interval_ms{agent_id}
narad_heartbeat_adaptive_state{agent_id, state}
```

### 8.2 Global NCC Metrics

```
# NCC-side metrics
narad_ncc_connected_agents
narad_ncc_agents_degraded
narad_ncc_agents_disconnected
narad_ncc_heartbeats_received_total
narad_ncc_heartbeat_processing_time_ms{quantile}
narad_ncc_heartbeat_misses_detected_total
narad_ncc_heartbeat_tracker_count
narad_ncc_heartbeat_tracker_memory_bytes
narad_ncc_state_transitions_total{from_state, to_state}
```

### 8.3 Metric Aggregation at NCC

```
Aggregation Pipeline:
  1. Agent sends HeartbeatFrame every ~300ms
  2. NCC receives → parses → validates → updates tracker
  3. NCC publishes raw metric event to Event Bus
  4. Metrics Aggregator consumes events:
     a. Updates Prometheus counters/gauges in real-time
     b. Computes 1-minute, 5-minute, 15-minute rolling aggregates
     c. Detects anomalies (spike in errors, latency increase)
  5. Aggregated metrics available at /metrics endpoint
  6. Grafana dashboards query Prometheus for visualization
```

---

## 9. Integration with Health Monitoring

### 9.1 Health Monitoring Pipeline

```mermaid
flowchart TD
    HB[Heartbeat Received] --> PARSE[Parse & Validate]
    PARSE --> TRACK[Update Heartbeat Tracker]
    TRACK --> CHECK{Health Check}
    
    CHECK -->|"Missed >= 3"| DEGRADE[Mark DEGRADED]
    CHECK -->|"Missed >= 5"| DISCONN[Mark DISCONNECTED]
    CHECK -->|"All OK"| HEALTHY[Mark HEALTHY]
    
    DEGRADE --> ALERT1[Emit AgentDegraded Alert]
    DISCONN --> ALERT2[Emit AgentDisconnected Alert]
    DISCONN --> ROUTE[Unmark routes through this agent]
    DISCONN --> FAILOVER[Trigger failover]
    
    HEALTHY --> METRICS[Update Prometheus Metrics]
    METRICS --> DASHBOARD[Grafana Dashboard]
    
    ALERT1 --> NOTIFY{Notification Router}
    ALERT2 --> NOTIFY
    
    NOTIFY -->|CRITICAL| PAGER[PagerDuty / OpsGenie]
    NOTIFY -->|WARNING| SLACK[Slack / Teams]
    NOTIFY -->|INFO| LOGS[Log Aggregation]
```

### 9.2 Alert Definitions

```yaml
alerts:
  - name: AgentHeartbeatMissed
    expr: narad_heartbeat_missed_total{job="narad"} > 0
    for: 0s
    severity: warning
    annotations:
      summary: "Agent {{ $labels.agent_id }} has missed heartbeats"
      
  - name: AgentDegraded
    expr: narad_heartbeat_agent_state == 1
    for: 10s
    severity: warning
    annotations:
      summary: "Agent {{ $labels.agent_id }} is DEGRADED"
      description: "Missed {{ $labels.agent_id }} heartbeats; degradation for {{ $value }}s"
      
  - name: AgentDisconnected
    expr: narad_heartbeat_agent_state == 2
    for: 5s
    severity: critical
    annotations:
      summary: "Agent {{ $labels.agent_id }} is DISCONNECTED"
      description: "No heartbeat from {{ $labels.agent_id }} for >5 missed intervals"
      runbook_url: "https://wiki.narad.internal/runbooks/agent-disconnected"
      
  - name: HighHeartbeatLatency
    expr: histogram_quantile(0.99, narad_heartbeat_rtt_ms) > 500
    for: 1m
    severity: warning
    annotations:
      summary: "High heartbeat RTT (p99 > 500ms)"
      
  - name: HeartbeatDeliveryDrop
    expr: narad_heartbeat_delivery_rate < 0.9
    for: 1m
    severity: warning
    annotations:
      summary: "Heartbeat delivery rate dropped below 90%"

  - name: AgentHighCPU
    expr: narad_agent_cpu_usage_percent > 90
    for: 2m
    severity: warning
    annotations:
      summary: "Agent {{ $labels.agent_id }} CPU > 90%"
```

---

## 10. Heartbeat Protocol Optimization

### 10.1 Batching at NCC

When NCC receives many heartbeats simultaneously, it processes them in batches to amortize overhead:

```
Batching Strategy:
  - Batch window: 5ms
  - Max batch size: 500 heartbeats
  - Processing:
    1. Accumulate incoming heartbeats for up to 5ms
    2. Sort by agent_id for cache-friendly processing
    3. Process all trackers in batch
    4. Emit aggregated metrics
```

### 10.2 Delta Compression

The heartbeat can be **delta-compressed** to reduce wire size for sequential heartbeats from the same agent:

```
Delta Heartbeat {
    sequence: uint64           // Always included
    timestamp_sent_ns: int64   // Always included
    
    // Delta fields (only included if changed)
    optional_delta = {
        cpu_usage_percent_delta: float
        memory_usage_percent_delta: float
        // ... other fields as delta
        any_status_change: AgentStatus  // Only sent on change
    }
    
    // Always included at reduced frequency (every 10th heartbeat)
    full_metrics_snapshot: FullMetrics  // Every 3 seconds
}
```

### 10.3 Binary Encoding Optimizations

- Protobuf varint encoding for sequence numbers and counters
- Use `sint32`/`sint64` for signed values to optimize negative zero
- Pack repeated fields to reduce tag overhead
- Avoid `string` for well-known identifiers; use `uint64` hashes

---

## 11. Configuration Reference

```yaml
heartbeat:
  # Timing
  interval_ms: 300
  min_interval_ms: 100
  max_interval_ms: 5000
  jitter_factor: 0.1
  
  # Thresholds
  missed_degraded: 3
  missed_disconnected: 5
  max_consecutive_gaps: 10
  
  # Adaptive
  adaptive_enabled: true
  adaptive_min_ms: 200
  adaptive_max_ms: 500
  adaptive_rtt_threshold_fast_ms: 10
  adaptive_rtt_threshold_slow_ms: 200
  adaptive_cpu_threshold_high: 80
  adaptive_cpu_threshold_medium: 60
  adaptive_error_threshold_high: 0.05
  adaptive_error_threshold_medium: 0.01
  
  # Metrics
  metrics_push_interval: 1s
  metrics_aggregation_window: 60s
  
  # Optimization
  delta_compression_enabled: true
  full_metrics_every_n: 10
  batch_window_ms: 5
  batch_max_size: 500
  
  # Clock Sync
  clock_sync_enabled: true
  max_clock_offset_ns: 100000000  # 100ms
```
