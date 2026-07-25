# Narad Secure Tunnel Protocol

## 1. Overview

The Narad Secure Tunnel Protocol (NSTP) establishes, maintains, and recovers encrypted, multiplexed tunnels between Narad agents. Each tunnel is a long-lived TCP connection that carries multiple **logical channels** — each representing a distinct service-to-service communication stream. NSTP operates above the Narad Communication Protocol (NCP) and provides session management, keep-alive, reconnection, and telemetry.

### Design Objectives

| Objective | Mechanism |
|---|---|
| **Security** | mTLS 1.3 with perfect forward secrecy; session key rotation every 1 hour |
| **Multiplexing** | Up to 65,535 logical channels per tunnel |
| **Resilience** | Automatic reconnection with exponential backoff + jitter |
| **Observability** | Per-tunnel and per-channel metrics exposed to Prometheus |
| **Low Latency** | Connection pooling and pre-warming for frequently accessed peers |

---

## 2. Tunnel Establishment Handshake

### 2.1 Handshake Sequence

```mermaid
sequenceDiagram
    participant A_INIT as Agent A (Initiator)
    participant B_RESP as Agent B (Responder)
    participant NCC as Narad Control Center

    Note over A_INIT: Decides to connect to Agent B

    A_INIT->>NCC: ResolvePeer(agent_id="B")
    NCC->>A_INIT: PeerInfo { ip, port, cert_fingerprint, session_key }

    A_INIT->>B_RESP: TCP SYN
    B_RESP->>A_INIT: TCP SYN-ACK

    Note over A_INIT,B_RESP: --- TLS 1.3 Handshake ---
    A_INIT->>B_RESP: ClientHello (supported_versions, cipher_suites, key_share)
    B_RESP->>A_INIT: ServerHello (selected_version, cipher_suite, key_share) + {Certificate, CertificateVerify, Finished}
    A_INIT->>B_RESP: {Certificate, CertificateVerify, Finished}

    Note over A_INIT,B_RESP: --- mTLS Established ---

    A_INIT->>B_RESP: NCP Frame: SYN (OpenTunnel) {
        tunnel_id: "tun-A-to-B-001",
        agent_id: "A",
        supported_versions: [1],
        capabilities: ["multiplexing", "compression.zstd", "priority"],
        session_nonce: <random 256-bit>,
        auth_challenge: <random 128-bit>
    }

    B_RESP->>A_INIT: NCP Frame: ACK (OpenTunnelResponse) {
        tunnel_id: "tun-A-to-B-001",
        agent_id: "B",
        selected_version: 1,
        agreed_capabilities: ["multiplexing", "compression.zstd"],
        session_nonce: <random 256-bit>,
        auth_response: HMAC(auth_challenge, shared_secret)
    }

    Note over A_INIT,B_RESP: --- Tunnel ACTIVE ---
```

### 2.2 Handshake Steps (Detailed)

| Step | From | To | Action | Timeout |
|---|---|---|---|---|
| 1 | Agent A | NCC | Resolve peer B's address and certificate | 2 seconds |
| 2 | Agent A | Agent B | TCP connect (SYN, SYN-ACK, ACK) | 5 seconds |
| 3 | Agent A | Agent B | TLS 1.3 ClientHello | 3 seconds |
| 4 | Agent B | Agent A | TLS 1.3 ServerHello + Certificate* + Finished | 5 seconds |
| 5 | Agent A | Agent B | Client Certificate* + Finished | 5 seconds |
| 6 | Agent A | Agent B | NCP OpenTunnel (SYN) | 3 seconds |
| 7 | Agent B | Agent A | NCP OpenTunnelResponse (ACK) | 3 seconds |
| 8 | Both | Both | Tunnel is ACTIVE; begin heartbeat | — |

`*` Certificates are validated against the fingerprint obtained from NCC.

### 2.3 Connection Pooling

To reduce handshake latency for frequently accessed peers, agents maintain a **connection pool**:

```
Pool Configuration:
  max_idle_tunnels_per_peer: 3
  max_total_tunnels: 500
  idle_timeout: 300 seconds (5 minutes)
  max_lifetime: 3600 seconds (1 hour)
  health_check_interval: 30 seconds
```

When Agent A needs to reach Agent B:
1. Check pool for an existing idle tunnel to B
2. If found and healthy, reuse immediately
3. If not found, attempt to create a new tunnel
4. If pool is full, evict the least-recently-used idle tunnel

---

## 3. Session Key Negotiation

### 3.1 Key Derivation

After mTLS is established, each tunnel derives **session keys** independently:

```
# Python-like pseudocode
master_secret = TLS 1.3 exporter("narad-tunnel-v1", context=handshake_hash)

# Derive keys using HKDF-SHA256
session_encryption_key = HKDF-Expand(master_secret, "narad-session-enc", 32)
session_mac_key        = HKDF-Expand(master_secret, "narad-session-mac", 32)
session_nonce_seed     = HKDF-Expand(master_secret, "narad-session-nonce", 12)

# Per-message encryption (AES-256-GCM)
nonce = session_nonce_seed XOR message_counter
ciphertext, auth_tag = AES-256-GCM-Encrypt(session_encryption_key, nonce, plaintext, aad=header)
```

### 3.2 Key Rotation

| Parameter | Value |
|---|---|
| Rotation interval | 3600 seconds (1 hour) |
| Grace period | 300 seconds (both keys valid during rotation) |
| Max key age | 7200 seconds (force re-handshake after 2 hours) |
| Rotation trigger | Timer-based OR after 2^32 messages |

**Rotation Process:**
1. Agent initiates new key negotiation over the existing encrypted tunnel
2. Both agents compute new session keys
3. Agent A sends `KEY_ROTATE` message with new key fingerprint
4. Agent B acknowledges; both switch to new keys
5. Old keys valid for 300 seconds to decrypt in-flight messages

---

## 4. Multiplexing

### 4.1 Channel Model

Each tunnel supports up to **65,535 logical channels** (Channel ID 0 is reserved as the **Control Channel**). Each channel operates independently with its own flow control and lifecycle.

```mermaid
graph LR
    subgraph "Tunnel (TCP Connection)"
        CH0["Channel 0<br/>(Control)"]
        CH1["Channel 1<br/>Service A ↔ Service B"]
        CH2["Channel 2<br/>Service A ↔ Service C"]
        CH3["Channel 3<br/>Service D ↔ Service E"]
        CH_N["Channel N"]
    end

    AGENT_A["Agent A"] --> CH0
    AGENT_A --> CH1
    AGENT_A --> CH2
    AGENT_A --> CH3

    AGENT_B["Agent B"] --> CH0
    AGENT_B --> CH1

    AGENT_C["Agent C"] --> CH2

    AGENT_D["Agent E"] --> CH3
```

### 4.2 Channel Creation

```
Initiating Agent                              Responding Agent
─────────────────                            ─────────────────
1. Allocate local channel ID (e.g., 42)
2. Send SYN on Channel 0:
   { channel_id: 42, flags: SYN,
     source_service: "billing-api",
     dest_service: "payment-gateway",
     initial_credits: 16,
     metadata: { "x-request-id": "abc123" } }
                                          3. On SYN received:
                                             - Validate dest_service exists locally
                                             - Check resource limits
                                             - Allocate local resources
                                             - Send ACK on Channel 0:
                                               { channel_id: 42, flags: ACK,
                                                 initial_credits: 16 }
4. Channel ACTIVE
                                          5. Channel ACTIVE
```

### 4.3 Channel Teardown

```
# Graceful teardown
Agent A → Agent B:  Frame { channel_id: N, flags: FIN }
Agent B → Agent A:  Frame { channel_id: N, flags: FIN | ACK }  (after draining)
Agent A: Close channel

# Force teardown (error)
Agent A → Agent B:  Frame { channel_id: N, flags: RST, error_code: XXX }
Agent B: Immediately close channel
```

### 4.4 Channel State Machine

```mermaid
stateDiagram-v2
    [*] --> OPENING: SYN sent/received
    OPENING --> ACTIVE: ACK received
    ACTIVE --> DRAINING: FIN sent
    DRAINING --> CLOSED: FIN+ACK received
    ACTIVE --> CLOSED: RST received
    OPENING --> CLOSED: Timeout or RST
    CLOSED --> [*]
```

---

## 5. Frame Structure for Tunneled Data

Each NSTP frame wraps an NCP message with additional tunnel-level metadata:

```
  0                   1                   2                   3
  0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                        Tunnel ID (64-bit)                       |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                     Frame Sequence (64-bit)                     |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                     Previous Frame Hash (64-bit)                |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                                                               |
 |          Encapsulated NCP Frame (variable length)              |
 |                                                               |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                       HMAC-SHA256 (256-bit)                     |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

| Field | Size | Description |
|---|---|---|
| Tunnel ID | 8 bytes | Unique tunnel identifier assigned at creation |
| Frame Sequence | 8 bytes | Monotonically increasing per-tunnel sequence number (anti-replay) |
| Previous Frame Hash | 8 bytes | First 8 bytes of SHA-256 of previous frame's HMAC (tamper-evident chain) |
| Encapsulated NCP Frame | variable | The full NCP frame (header + body + CRC) |
| HMAC-SHA256 | 32 bytes | HMAC computed over Tunnel ID + Frame Sequence + Previous Hash + Encapsulated Frame |

**Total overhead per tunneled frame: 56 bytes** (above NCP overhead)

---

## 6. Keep-Alive Mechanism

### 6.1 Keep-Alive Parameters

| Parameter | Default | Description |
|---|---|---|
| `keep_alive_interval` | 10 seconds | Interval between PING frames when idle |
| `keep_alive_timeout` | 30 seconds | Time to wait for PONG before considering tunnel dead |
| `keep_alive_retries` | 3 | Number of PING retries before declaring tunnel broken |
| `idle_threshold` | 5 seconds | Time without data before sending keep-alive PINGs |

### 6.2 Keep-Alive Flow

```mermaid
sequenceDiagram
    participant A as Agent A
    participant B as Agent B

    Note over A,B: No data for 5 seconds

    loop Every 10 seconds while idle
        A->>B: PING (tunnel_id, ping_seq)
        B->>A: PONG (tunnel_id, ping_seq, echo)
    end

    Note over A: PING sent at T=0
    Note over A: No PONG at T=10s: retry 1
    A->>B: PING (tunnel_id, ping_seq + 1)
    Note over A: No PONG at T=20s: retry 2
    A->>B: PING (tunnel_id, ping_seq + 2)
    Note over A: No PONG at T=30s: retry 3
    A->>B: PING (tunnel_id, ping_seq + 3)
    Note over A: No PONG at T=40s: TUNNEL DEAD
    A->>A: Transition to RECONNECTING
```

### 6.3 PING/PONG Format

```
PING Frame {
  tunnel_id: uint64
  timestamp_sent: int64 (nanoseconds)
  ping_sequence: uint32
}

PONG Frame {
  tunnel_id: uint64
  timestamp_sent: int64 (echo of PING timestamp)
  timestamp_received: int64 (when PING was received)
  ping_sequence: uint32 (echo)
  rtt_estimate_ns: int64
  server_load: float (0.0 to 1.0)
}
```

---

## 7. Tunnel Reconnection Logic

### 7.1 Exponential Backoff with Jitter

When a tunnel fails, the agent attempts reconnection with **exponential backoff** and **random jitter** to avoid thundering herd problems:

```
backoff = min(max_delay, base_delay * 2^attempt)
actual_delay = backoff * (1 + random(0, jitter_factor))
```

| Parameter | Default Value |
|---|---|
| `base_delay` | 1 second |
| `max_delay` | 120 seconds |
| `jitter_factor` | 0.3 (30%) |
| `max_attempts` | 10 (after which, escalate to NCC) |

### 7.2 Reconnection Sequence

```mermaid
sequenceDiagram
    participant A as Agent A (Tunnel Failed)
    participant NCC as Control Center
    participant B as Agent B

    Note over A: Tunnel to B is DOWN
    A->>NCC: TunnelStatusReport(tunnel_id, state=RECONNECTING)

    loop Reconnection Attempts
        A->>A: Wait (backoff delay)
        A->>B: TCP SYN
        alt Connection succeeds
            A->>B: Full handshake (TLS + NCP)
            A->>NCC: TunnelStatusReport(state=ACTIVE)
            Note over A,B: Resume data on all channels
        else Connection fails
            A->>A: Increment attempt counter
            alt attempt > 5
                A->>NCC: TunnelStatusReport(state=FAILED)
                A->>NCC: RequestAlternateRoute(dest=B)
            end
        end
    end
```

### 7.3 Backoff Table

| Attempt | Delay (no jitter) | Delay (with 30% jitter) |
|---|---|---|
| 1 | 1s | 1.0 - 1.3s |
| 2 | 2s | 2.0 - 2.6s |
| 3 | 4s | 4.0 - 5.2s |
| 4 | 8s | 8.0 - 10.4s |
| 5 | 16s | 16.0 - 20.8s |
| 6 | 32s | 32.0 - 41.6s |
| 7 | 64s | 64.0 - 83.2s |
| 8 | 120s (cap) | 120.0 - 156.0s |
| 9 | 120s | 120.0 - 156.0s |
| 10 | 120s | 120.0 - 156.0s |

---

## 8. Tunnel Metrics

### 8.1 Per-Tunnel Metrics

Every tunnel emits the following metrics at 1-second intervals:

| Metric Name | Type | Description |
|---|---|---|
| `narad_tunnel_state` | Gauge | Current tunnel state (enum) |
| `narad_tunnel_rtt_ns` | Histogram | Round-trip time in nanoseconds |
| `narad_tunnel_bytes_sent` | Counter | Total bytes sent on this tunnel |
| `narad_tunnel_bytes_received` | Counter | Total bytes received on this tunnel |
| `narad_tunnel_messages_sent` | Counter | Total frames sent |
| `narad_tunnel_messages_received` | Counter | Total frames received |
| `narad_tunnel_active_channels` | Gauge | Number of active channels |
| `narad_tunnel_channel_creations` | Counter | Total channel creation attempts |
| `narad_tunnel_channel_failures` | Counter | Total channel creation failures |
| `narad_tunnel_reconnections` | Counter | Total reconnection attempts |
| `narad_tunnel_uptime_seconds` | Gauge | Seconds since tunnel became ACTIVE |
| `narad_tunnel_send_queue_depth` | Gauge | Current depth of send buffer |
| `narad_tunnel_backpressure_events` | Counter | Number of backpressure events |
| `narad_tunnel_crc_errors` | Counter | CRC32 verification failures |
| `narad_tunnel_hmac_errors` | Counter | HMAC verification failures |

### 8.2 Metric Labels

All tunnel metrics carry these labels:

```
{ tunnel_id, source_agent_id, dest_agent_id, datacenter }
```

### 8.3 Tunnel Health Score

A composite health score is computed from metrics:

```
health_score = (
    w1 * (1 / (1 + rtt_ms / 100)) +     # Latency factor
    w2 * (1 - error_rate) +              # Error factor
    w3 * (1 - backpressure_rate) +       # Congestion factor
    w4 * uptime_factor                   # Stability factor
) * 100
```

| Weight | Value | Factor |
|---|---|---|
| w1 | 0.30 | Latency |
| w2 | 0.30 | Errors |
| w3 | 0.25 | Congestion |
| w4 | 0.15 | Stability |

Scores:
- **>= 90**: Healthy (GREEN)
- **70-89**: Degraded (YELLOW)
- **< 70**: Unhealthy (RED)

---

## 9. Tunnel Lifecycle State Machine

```mermaid
stateDiagram-v2
    [*] --> CREATING: Initiate TCP connect

    CREATING --> ACTIVE: TLS + NCP handshake success
    CREATING --> FAILED: Max retries exceeded
    CREATING --> CLOSING: Shutdown during creation

    ACTIVE --> DEGRADED: High latency / packet loss
    DEGRADED --> ACTIVE: Conditions improve
    DEGRADED --> RECONNECTING: Keep-alive timeout
    DEGRADED --> CLOSING: Graceful shutdown

    RECONNECTING --> ACTIVE: Reconnection success
    RECONNECTING --> FAILED: Max reconnection attempts
    RECONNECTING --> CLOSING: Manual close

    ACTIVE --> CLOSING: GOAWAY received
    CLOSING --> CLOSED: All channels drained, TCP closed
    FAILED --> CLOSED: Cleanup complete

    CLOSED --> [*]
```

### 9.1 State Definitions

| State | Description | Data Flow | Heartbeat |
|---|---|---|---|
| **CREATING** | TCP connecting, TLS handshake in progress, NCP OpenTunnel exchange | No | No |
| **ACTIVE** | Tunnel fully operational; channels can be opened and data flows | Yes | Yes (every 10s) |
| **DEGRADED** | Tunnel is active but experiencing high latency, packet loss, or errors | Reduced | Yes (every 1s) |
| **RECONNECTING** | Tunnel lost; attempting reconnection with backoff | No | No |
| **CLOSING** | Graceful shutdown; draining channels, sending GOAWAY | Existing only | No |
| **CLOSED** | Terminal state; all resources released | No | No |
| **FAILED** | Unrecoverable error; manual intervention or route change needed | No | No |

### 9.2 State Transition Triggers

| From | To | Trigger |
|---|---|---|
| CREATING | ACTIVE | Successful TLS + NCP handshake |
| CREATING | FAILED | 10 failed connection attempts |
| CREATING | CLOSING | Agent shutdown signal |
| ACTIVE | DEGRADED | RTT > 500ms for 5 seconds OR error rate > 5% |
| DEGRADED | ACTIVE | RTT < 500ms AND error rate < 1% for 10 seconds |
| DEGRADED | RECONNECTING | 3 consecutive missed PONGs (30 seconds) |
| RECONNECTING | ACTIVE | Successful re-handshake |
| RECONNECTING | FAILED | 10 reconnection attempts exhausted |
| ANY | CLOSING | GOAWAY received or shutdown command |
| CLOSING | CLOSED | Drain timeout (30s) or all channels closed |

### 9.3 State Transition Diagram (Detailed)

```mermaid
flowchart TD
    CREATING -->|"Handshake OK"| ACTIVE
    CREATING -->|"10 failures"| FAILED
    CREATING -->|"Shutdown"| CLOSING

    ACTIVE -->|"RTT>500ms OR err>5%"| DEGRADED
    ACTIVE -->|"GOAWAY"| CLOSING

    DEGRADED -->|"RTT<500ms AND err<1% for 10s"| ACTIVE
    DEGRADED -->|"3 missed PONGs"| RECONNECTING
    DEGRADED -->|"Shutdown"| CLOSING

    RECONNECTING -->|"Re-handshake OK"| ACTIVE
    RECONNECTING -->|"10 attempts"| FAILED
    RECONNECTING -->|"Manual close"| CLOSING

    CLOSING -->|"Drain complete"| CLOSED

    FAILED -->|"Cleanup"| CLOSED

    CLOSED -->|"Re-initiate"| CREATING
```

---

## 10. Tunnel Multiplexing Architecture (Internal)

```
┌─────────────────────────────────────────────────────────┐
│                   Tunnel Manager                        │
│  ┌───────────────────────────────────────────────────┐  │
│  │              Connection Pool                       │  │
│  │  Peer B: [Tunnel-1 (ACTIVE), Tunnel-2 (IDLE)]     │  │
│  │  Peer C: [Tunnel-3 (ACTIVE)]                      │  │
│  │  Peer D: [Tunnel-4 (DEGRADED), Tunnel-5 (IDLE)]   │  │
│  └───────────────────────────────────────────────────┘  │
│                                                         │
│  ┌───────────────────────────────────────────────────┐  │
│  │            Multiplexer (per tunnel)                │  │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐           │  │
│  │  │ Chan 1  │  │ Chan 2  │  │ Chan N  │   ...     │  │
│  │  │(billing)│  │(auth)   │  │(cache)  │           │  │
│  │  │ TXQ RXQ │  │ TXQ RXQ │  │ TXQ RXQ │           │  │
│  │  └────┬────┘  └────┬────┘  └────┬────┘           │  │
│  │       │            │            │                 │  │
│  │  ┌────▼────────────▼────────────▼────────────┐   │  │
│  │  │        Frame Scheduler (Priority Queue)   │   │  │
│  │  └─────────────────────┬─────────────────────┘   │  │
│  └────────────────────────┼─────────────────────────┘  │
│                           │                            │
│              ┌────────────▼─────────────┐              │
│              │    Encryption Layer      │              │
│              │    (AES-256-GCM)         │              │
│              └────────────┬─────────────┘              │
│                           │                            │
│              ┌────────────▼─────────────┐              │
│              │    TCP Socket            │              │
│              └──────────────────────────┘              │
└─────────────────────────────────────────────────────────┘
```

### 10.1 Frame Scheduler

The frame scheduler within each tunnel's multiplexer uses a **weighted priority queue**:

```
Scheduling algorithm:
  1. Control Channel (0) messages: always highest priority
  2. PING / PONG: high priority (prevent false timeouts)
  3. DATA channel messages: sorted by priority field
  4. Channel priority derived from service priority in routing table
```

---

## 11. Security Considerations

### 11.1 Anti-Replay Protection

Each tunnel frame carries a monotonically increasing frame sequence number. The receiver maintains a sliding window of recently seen sequence numbers:

```
anti_replay_window: 1024 frames
replay_policy: DROP_AND_LOG

IF frame.sequence <= last_seen_sequence - window_size:
    DROP (too old, possible replay)
ELSE IF frame.sequence in seen_window:
    DROP (duplicate, possible replay)
ELSE:
    ACCEPT; add to seen_window; advance window
```

### 11.2 Tamper Detection

The Previous Frame Hash field creates a hash chain linking all frames chronologically. Tampering with any frame in the stream will be detected because the next frame's hash won't verify.

### 11.3 Rate Limiting

| Limit | Value | Enforcement |
|---|---|---|
| Max new tunnels per peer per second | 3 | Token bucket |
| Max channels per tunnel | 65,535 | Hard limit |
| Max channel creations per second | 100 | Token bucket |
| Max bytes per second per tunnel | Configurable (default: 1 Gbps) | Token bucket |

---

## 12. Configuration Reference

```yaml
tunnel:
  # Connection
  connect_timeout: 15s
  handshake_timeout: 30s
  max_message_size: 16MB
  
  # Pooling
  max_idle_tunnels_per_peer: 3
  max_total_tunnels: 500
  idle_timeout: 300s
  max_tunnel_lifetime: 3600s
  
  # Keep-alive
  keep_alive_interval: 10s
  keep_alive_timeout: 30s
  keep_alive_retries: 3
  
  # Reconnection
  reconnect_base_delay: 1s
  reconnect_max_delay: 120s
  reconnect_jitter: 0.3
  reconnect_max_attempts: 10
  
  # Security
  tls_min_version: "1.3"
  cipher_suites:
    - TLS_AES_256_GCM_SHA384
    - TLS_CHACHA20_POLY1305_SHA256
  session_key_rotation_interval: 3600s
  anti_replay_window: 1024
  
  # Rate Limiting
  max_new_tunnels_per_sec: 3
  max_channels_per_tunnel: 65535
  max_channel_creates_per_sec: 100
  
  # Compression
  compression: zstd
  compression_level: 3
  compression_min_size: 1024
```
