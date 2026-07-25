# Narad Communication Protocol Specification

## 1. Overview

The Narad Communication Protocol (NCP) is a binary, multiplexed, encrypted application-layer protocol that underpins all communication between Narad agents. It runs over TCP with mandatory mTLS 1.3, providing reliable, ordered delivery with built-in flow control, compression, and backpressure.

### Design Goals

- **Low overhead**: Minimal framing bytes; efficient binary encoding
- **Multiplexed**: Multiple logical streams over a single TCP connection
- **Secure by default**: Encryption, authentication, and integrity at the transport layer
- **Flow-controlled**: Credit-based flow control prevents overwhelming slow consumers
- **Extensible**: Versioned protocol with negotiation handshake

---

## 2. Protocol Stack

```mermaid
graph TB
    subgraph "Narad Protocol Stack"
        L4["Layer 4: Application<br/>Message Routing & Dispatch"]
        L3["Layer 3: Session<br/>Multiplexing, Flow Control, Fragmentation"]
        L2["Layer 2: Transport<br/>Message Framing, Compression, Keep-Alive"]
        L1["Layer 1: Encryption<br/>TLS 1.3 + mTLS"]
    end

    L4 --> L3 --> L2 --> L1
    TCP["TCP (Socket)"] --> L1
```

### 2.1 Layer 1: Encryption

- **TLS 1.3** with mandatory mutual authentication
- Cipher suites: `TLS_AES_256_GCM_SHA384`, `TLS_CHACHA20_POLY1305_SHA256`
- Certificate validation with OCSP stapling
- Session resumption via TLS 1.3 PSK (0-RTT where appropriate)

### 2.2 Layer 2: Transport

- Message framing with length-prefix protocol
- Optional per-frame compression (gzip, lz4, zstd)
- Idle keep-alive with PING/PONG frames
- Maximum frame size: 16 MB (configurable)

### 2.3 Layer 3: Session

- Multiplexing of logical channels over a single TCP connection
- Each channel has independent flow control
- Channel-level fragmentation for messages exceeding max frame size
- Channel lifecycle management (open, active, draining, closed)

### 2.4 Layer 4: Application

- Message type routing within channels
- Dispatch to local services
- Request/response correlation
- Service-level routing decisions

---

## 3. Message Framing

Every message on the wire is wrapped in a **common frame**:

```
  0                   1                   2                   3
  0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |     Magic (0x4E41)              |    Version    |    Flags      |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                          Message ID (64-bit)                    |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                    Correlation ID (64-bit)                      |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |    Message Type (8-bit)       |  Channel ID (24-bit)           |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                            Timestamp (64-bit)                    |
 |                         (Unix nanoseconds)                      |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |       TTL (32-bit)            |   Priority (8-bit)              |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 | Compression   |  Encryption   |          Reserved               |
 |   (4-bit)     |   (4-bit)     |         (16-bit)                |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                        Body Length (32-bit)                     |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                                                               |
 |                    Body (variable length)                      |
 |                          (0..16 MB)                            |
 |                                                               |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                        CRC32 Checksum (32-bit)                  |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

### 3.1 Header Field Definitions

| Field | Size | Description |
|---|---|---|
| **Magic** | 16 bits | Protocol identifier: `0x4E41` ('NA' in ASCII) |
| **Version** | 8 bits | Protocol version (current: `0x01`) |
| **Flags** | 8 bits | Bit flags (see below) |
| **Message ID** | 64 bits | Unique monotonic message identifier |
| **Correlation ID** | 64 bits | Links request to response; `0` if not applicable |
| **Message Type** | 8 bits | Enumerated message type |
| **Channel ID** | 24 bits | Logical channel identifier (0 = control channel) |
| **Timestamp** | 64 bits | Unix timestamp in nanoseconds (UTC) |
| **TTL** | 32 bits | Time-to-live in milliseconds; `0` = infinite |
| **Priority** | 8 bits | 0 (lowest) to 255 (highest) |
| **Compression** | 4 bits | Compression algorithm used on body |
| **Encryption** | 4 bits | Additional encryption flags (0 = only TLS) |
| **Reserved** | 16 bits | Reserved for future use; must be `0x0000` |
| **Body Length** | 32 bits | Length of body in bytes (max 16,777,215) |
| **Body** | variable | Payload (serialized with Protobuf) |
| **CRC32** | 32 bits | CRC32 checksum of header + body (CRC over preamble) |

**Total header size: 56 bytes** (excluding body and CRC32)

### 3.2 Flag Bit Definitions

| Bit | Name | Description |
|---|---|---|
| 0 | `SYN` | Request to open a new channel |
| 1 | `FIN` | Request to close a channel gracefully |
| 2 | `RST` | Force close channel (error) |
| 3 | `ACK` | Acknowledgment (for flow control) |
| 4 | `COMPRESSED` | Body is compressed |
| 5 | `FRAGMENTED` | Message is part of a larger fragmented message |
| 6 | `LAST_FRAGMENT` | This fragment completes the message |
| 7 | `PRIORITY` | Message priority overrides channel priority |

---

## 4. Message Types

### 4.1 Type Enumeration

| Type ID | Name | Description | Typical Channel |
|---|---|---|---|
| `0x00` | `HEARTBEAT` | Keep-alive / health check | 0 (Control) |
| `0x01` | `HEARTBEAT_ACK` | Heartbeat acknowledgement | 0 (Control) |
| `0x10` | `DATA` | Application data payload | 1..N |
| `0x11` | `DATA_ACK` | Data delivery acknowledgement | 1..N |
| `0x20` | `CONTROL` | Control command | 0 (Control) |
| `0x21` | `CONTROL_RESPONSE` | Response to control command | 0 (Control) |
| `0x30` | `AUTH` | Authentication message | 0 (Control) |
| `0x31` | `AUTH_CHALLENGE` | Authentication challenge | 0 (Control) |
| `0x32` | `AUTH_RESPONSE` | Authentication response | 0 (Control) |
| `0x40` | `DISCOVERY` | Service discovery query | 0 (Control) |
| `0x41` | `DISCOVERY_RESPONSE` | Service discovery result | 0 (Control) |
| `0x50` | `ROUTE_UPDATE` | Routing table update | 0 (Control) |
| `0x51` | `ROUTE_ACK` | Route update acknowledgment | 0 (Control) |
| `0x60` | `HEALTH_REPORT` | Detailed health status | 0 (Control) |
| `0x70` | `ALERT` | Critical alert notification | 0 (Control) |
| `0x71` | `ALERT_ACK` | Alert acknowledgment | 0 (Control) |
| `0xF0` | `PING` | Protocol-level ping | 0 (Control) |
| `0xF1` | `PONG` | Protocol-level pong | 0 (Control) |
| `0xFE` | `ERROR` | Protocol error | Any |
| `0xFF` | `GOODBYE` | Graceful connection shutdown | 0 (Control) |

### 4.2 HEARTBEAT Message (`0x00`)

```
Body (Protobuf):
  - agent_id: string
  - sequence: uint64 (monotonically increasing)
  - timestamp_sent: int64 (unix nanos)
  - cpu_usage: float
  - memory_usage: float
  - active_connections: uint32
  - active_channels: uint32
  - bytes_sent: uint64
  - bytes_received: uint64
  - latency_p50: float (ms)
  - latency_p99: float (ms)
  - tunnel_states: repeated TunnelMetric
```

### 4.3 DATA Message (`0x10`)

```
Body (Protobuf):
  - source_service: string (e.g., "billing-api")
  - dest_service: string (e.g., "payment-gateway")
  - content_type: string (e.g., "application/json")
  - metadata: map<string, string>
  - payload: bytes (the actual application data)
  - trace_context: TraceContext (OpenTelemetry)
```

### 4.4 AUTH Message (`0x30`)

```
Body (Protobuf):
  - auth_method: enum { MTLS, JWT, OAUTH2, API_KEY, CERT }
  - credentials: bytes (encoded credentials)
  - node_identity: NodeIdentity
  - requested_permissions: repeated string
```

### 4.5 DISCOVERY Message (`0x40`)

```
Body (Protobuf):
  - query_id: uint64
  - service_name: string
  - version_constraint: string (e.g., ">=1.0.0")
  - required_tags: repeated string
  - max_results: uint32
```

### 4.6 ROUTE_UPDATE Message (`0x50`)

```
Body (Protobuf):
  - update_id: uint64
  - sequence_number: uint64 (for ordering)
  - routes: repeated RouteEntry {
      service_name: string
      target_agent_ids: repeated string
      route_type: enum { DIRECT, LOAD_BALANCED, FAILOVER }
      lb_algorithm: enum { ROUND_ROBIN, LEAST_CONN, WEIGHTED, LATENCY }
      health_endpoint: string
      metadata: map<string, string>
  }
  - removed_routes: repeated string
```

### 4.7 ALERT Message (`0x70`)

```
Body (Protobuf):
  - alert_id: string
  - severity: enum { INFO, WARNING, CRITICAL, EMERGENCY }
  - alert_type: enum { NODE_DOWN, HIGH_LATENCY, CERT_EXPIRY, TUNNEL_FAILURE, DOS_ATTACK }
  - source_agent: string
  - message: string
  - details: google.protobuf.Struct
  - timestamp: int64
```

---

## 5. Message ID Generation

Message IDs are **monotonically increasing 64-bit integers** generated independently by each agent per channel.

### 5.1 Generation Algorithm

```
message_id = (timestamp_micros << 20) | (agent_id_hash & 0xFFFF) << 4 | counter & 0xF
```

| Component | Bits | Description |
|---|---|---|
| `timestamp_micros` | 44 bits | Microsecond timestamp since epoch |
| `agent_id_hash` | 16 bits | Last 16 bits of SHA-256 of agent UUID |
| `counter` | 4 bits | Rolling counter to disambiguate same-microsecond messages |

### 5.2 Properties

- **Globally unique**: Timestamp + agent hash guarantees uniqueness across agents
- **Roughly ordered**: Timestamp prefix ensures rough chronological ordering
- **K-ordered**: Messages from the same agent are strictly ordered

---

## 6. Version Negotiation

### 6.1 Handshake

On initial connection, the client sends its supported protocol versions, and the server selects the highest mutually supported version.

```
Client → Server:
  Frame {
    magic: 0x4E41
    version: 0x00  // Special: "I'm negotiating"
    message_type: 0x00  // HEARTBEAT-like, but indicating negotiation
    flags: SYN
    body: {
      supported_versions: [0x01, 0x02]
      min_version: 0x01
      agent_id: "node-uuid"
      capabilities: ["compression.zstd", "fragmentation", "priority"]
    }
  }

Server → Client:
  Frame {
    magic: 0x4E41
    version: 0x01  // Selected version
    message_type: 0x00
    flags: ACK
    body: {
      selected_version: 0x01
      server_agent_id: "server-uuid"
      negotiated_capabilities: ["compression.zstd", "fragmentation", "priority"]
    }
  }
```

### 6.2 Version Compatibility Matrix

| Client Version | Server 1.x | Server 2.0 | Compatibility |
|---|---|---|---|
| 1.0 | Yes | Yes (negotiated to 1.x) | Backward compatible |
| 1.x | Yes | Yes (negotiated to 1.x) | Forward compatible |
| 2.0 | No | Yes | Major version boundary |

---

## 7. Compression

### 7.1 Supported Algorithms

| Algorithm | Code | Compression Ratio | Speed | Best For |
|---|---|---|---|---|
| **None** | `0x0` | 1:1 | Instant | Small messages, high speed |
| **gzip** | `0x1` | ~5:1 (text) | Medium | JSON, XML payloads |
| **lz4** | `0x2` | ~2.5:1 | Very Fast | Low latency requirement |
| **zstd** | `0x3` | ~6:1 | Fast | Best overall balance |

### 7.2 Compression Negotiation

During version negotiation, agents advertise supported compression algorithms. Per-message compression is indicated in the frame header's Compression field.

### 7.3 Compression Policy

```
IF body_length < 1024 bytes:
    Compression = None (avoid overhead)
ELSE IF content_type starts with "application/json":
    Compression = zstd
ELSE IF content_type starts with "application/octet-stream":
    Compression = lz4  (assume already compressed)
ELSE:
    Compression = zstd
```

---

## 8. Flow Control and Backpressure

### 8.1 Credit-Based Flow Control

Narad uses a **credit-based flow control** mechanism inspired by HTTP/2. Each channel has an independent credit window.

```
Channel credit model:
  - Initial credits per channel: 16 (configurable, default 16 messages or 64 KB)
  - Each DATA message consumes 1 credit
  - Receiver sends DATA_ACK to replenish credits
  - Sender must not send if credits == 0
```

### 8.2 Flow Control Frames

```
DATA_ACK (0x11):
  Body {
    channel_id: uint24
    credits_granted: uint32
    cumulative_bytes_processed: uint64
    current_window: uint32  (receiver's buffer available in bytes)
  }
```

### 8.3 Backpressure Propagation

```mermaid
sequenceDiagram
    participant SVC_A as Service A
    participant AGENT_A as Agent A
    participant AGENT_B as Agent B
    participant SVC_B as Service B

    Note over SVC_B: Slow consumer: buffer full

    AGENT_B->>AGENT_A: DATA_ACK<br/>credits_granted=0, current_window=0
    AGENT_A->>AGENT_A: Pause sending on this channel
    Note over AGENT_A: Buffer fills: threshold reached
    AGENT_A-->>SVC_A: TCP Receive Window = 0<br/>(OS-level backpressure)
    Note over SVC_A: Producer pauses

    Note over SVC_B: Buffer emptied
    AGENT_B->>AGENT_A: DATA_ACK<br/>credits_granted=8, current_window=65536
    AGENT_A->>AGENT_A: Resume sending
    AGENT_A-->>SVC_A: TCP Receive Window = 65536
    Note over SVC_A: Producer resumes
```

### 8.4 Backpressure Thresholds

| Parameter | Default | Description |
|---|---|---|
| `channel_buffer_size` | 256 KB | Per-channel send buffer |
| `channel_high_watermark` | 80% (205 KB) | Pause sending at this level |
| `channel_low_watermark` | 40% (102 KB) | Resume sending at this level |
| `global_buffer_size` | 64 MB | Total agent send buffer |
| `global_high_watermark` | 75% | Start rejecting new channels |
| `max_pending_acks_time` | 5 seconds | Timeout waiting for credit replenishment |

---

## 9. Error Codes

### 9.1 Error Frame Format

```
ERROR (0xFE):
  Body {
    error_code: uint32
    source_message_id: uint64  (ID of the message that caused the error)
    channel_id: uint24
    message: string  (human-readable description)
    details: google.protobuf.Struct  (machine-parseable details)
  }
```

### 9.2 Error Code Table

| Code | Name | Category | Description | Action |
|---|---|---|---|---|
| `0x0001` | `PROTOCOL_ERROR` | Protocol | Malformed frame or header | Close session |
| `0x0002` | `VERSION_MISMATCH` | Protocol | Unsupported protocol version | Downgrade or close |
| `0x0003` | `MESSAGE_TOO_LARGE` | Protocol | Body exceeds max size (16 MB) | Drop message |
| `0x0004` | `CRC_MISMATCH` | Integrity | Checksum verification failed | Retry (max 3) |
| `0x0005` | `COMPRESSION_ERROR` | Processing | Failed to decompress body | Drop message |
| `0x0010` | `AUTH_FAILED` | Security | Authentication rejected | Re-authenticate |
| `0x0011` | `AUTH_EXPIRED` | Security | Credentials expired | Re-authenticate |
| `0x0012` | `PERMISSION_DENIED` | Security | Insufficient permissions | Log + reject |
| `0x0013` | `CERT_INVALID` | Security | Certificate validation failed | Re-authenticate |
| `0x0020` | `CHANNEL_NOT_FOUND` | Session | Referenced channel does not exist | Drop + log |
| `0x0021` | `CHANNEL_CLOSED` | Session | Channel already closed | Drop + log |
| `0x0022` | `CHANNEL_LIMIT_EXCEEDED` | Session | Max channels per session reached | Reject new channel |
| `0x0023` | `FLOW_CONTROL_VIOLATION` | Session | Sending without credits | Reset channel |
| `0x0030` | `SERVICE_NOT_FOUND` | Routing | Destination service unknown | Return error to caller |
| `0x0031` | `SERVICE_UNAVAILABLE` | Routing | Service known but no healthy instances | Return error; retry |
| `0x0032` | `ROUTE_STALE` | Routing | Route information is outdated | Refresh routes |
| `0x0040` | `TIMEOUT` | General | Operation exceeded TTL | Drop; notify caller |
| `0x0041` | `OVERLOADED` | General | Agent is overloaded | Backpressure; throttle |
| `0x0042` | `INTERNAL_ERROR` | General | Unexpected internal error | Log; retry or fail |
| `0x0050` | `TUNNEL_DOWN` | Network | Tunnel to destination is down | Queue; notify health monitor |
| `0x0051` | `TUNNEL_DEGRADED` | Network | Tunnel experiencing high latency | Prefer alternate route |
| `0x0052` | `NETWORK_UNREACHABLE` | Network | Destination network unreachable | Fail; mark route unhealthy |
| `0x00FF` | `SHUTTING_DOWN` | Lifecycle | Agent is shutting down | Gracefully close |

---

## 10. Session Lifecycle

```mermaid
stateDiagram-v2
    [*] --> HANDSHAKING: TCP connect + TLS
    HANDSHAKING --> AUTHENTICATING: TLS established
    AUTHENTICATING --> NEGOTIATING: Auth success
    NEGOTIATING --> ACTIVE: Version/caps agreed
    ACTIVE --> ACTIVE: Data exchange
    ACTIVE --> DRAINING: GOAWAY received
    DRAINING --> CLOSING: All channels drained
    ACTIVE --> CLOSING: Error / timeout
    CLOSING --> CLOSED: TCP close
    HANDSHAKING --> CLOSING: TLS handshake failure
    AUTHENTICATING --> CLOSING: Auth rejected
    NEGOTIATING --> CLOSING: No common version
    CLOSED --> [*]
```

### 10.1 Session States

| State | Description | Accepts New Data? |
|---|---|---|
| `HANDSHAKING` | TCP connected; TLS handshake in progress | No |
| `AUTHENTICATING` | TLS established; exchanging auth credentials | No |
| `NEGOTIATING` | Auth OK; negotiating protocol version & capabilities | No |
| `ACTIVE` | Fully operational | Yes |
| `DRAINING` | Graceful shutdown initiated; no new channels | Existing only |
| `CLOSING` | Closing channels and TCP connection | No |
| `CLOSED` | Terminal state | No |

---

## 11. Timeouts and Retries

| Operation | Default Timeout | Max Retries | Backoff Strategy |
|---|---|---|---|
| TLS Handshake | 10 seconds | 3 | Exponential (1s, 2s, 4s) |
| Auth Negotiation | 5 seconds | 3 | Exponential (500ms, 1s, 2s) |
| Version Negotiation | 3 seconds | 2 | Immediate |
| DATA message | 30 seconds | 2 | Exponential (100ms, 1s) |
| Heartbeat | 1 second | N/A (repeated) | N/A |
| Channel creation | 10 seconds | 3 | Exponential (1s, 2s, 4s) |
| Tunnel establishment | 15 seconds | 5 | Exponential + jitter |

---

## 12. Wire Format Example

### Example: HEARTBEAT message on Channel 0

```
Hex dump of a heartbeat frame:
4E 41          - Magic (0x4E41)
01             - Version (0x01)
00             - Flags (none)
00 00 00 00 00 00 0C D8  - Message ID (3288)
00 00 00 00 00 00 00 00  - Correlation ID (0)
00             - Message Type (0x00 = HEARTBEAT)
00 00 00       - Channel ID (0)
00 00 01 96 84 3B 6A 2D  - Timestamp (1752760123456789000 ns)
00 00 00 00    - TTL (0 = infinite)
40             - Priority (64 = normal)
00             - Compression=None, Encryption=None
00 00          - Reserved
00 00 00 52    - Body Length (82 bytes)
[... 82 bytes Protobuf body ...]
XX XX XX XX    - CRC32
```

### Example: Compressed DATA message

```
4E 41          - Magic
01             - Version
90             - Flags: COMPRESSED | FRAGMENTED
...
02             - Message Type (0x10 = DATA, but actually ID collision?)
            => Corrected: 10 (DATA)
...
30             - Compression=lz4, Encryption=None
...
```

---

## 13. Message Validation Rules

### 13.1 Header Validation

1. **Magic**: Must equal `0x4E41`; otherwise drop and emit `PROTOCOL_ERROR`
2. **Version**: Must be a known version; otherwise `VERSION_MISMATCH`
3. **Message Type**: Must be a valid type from the enumeration
4. **Channel ID**: Must reference an existing open channel (except for control channel 0 during setup)
5. **Body Length**: Must not exceed configured max (default 16,777,215)
6. **CRC32**: Computed CRC must match the transmitted CRC; retry on mismatch

### 13.2 Semantic Validation

1. **Message type vs Channel**: Control messages must use Channel 0
2. **SYN flag**: Only valid on Channel 0 during channel creation
3. **FIN flag**: Only valid on open channels
4. **FRAGMENTED + LAST_FRAGMENT**: Fragmentation flags must be consistent
5. **Timestamp**: Must be within 5 minutes of current time (clock skew tolerance)
6. **TTL**: If TTL > 0 and message age > TTL, drop with `TIMEOUT`

---

## 14. Graceful Shutdown

```
Initiating Agent:
  1. Stop accepting new local connections
  2. Send FIN on all channels
  3. Wait for FIN-ACK on all channels (timeout: 5 seconds)
  4. Send GOAWAY frame with last_message_id
  5. Wait for remote GOAWAY (timeout: 3 seconds)
  6. Close TCP connection

Receiving Agent:
  1. On FIN: flush remaining data, send FIN-ACK
  2. On GOAWAY: stop sending, flush, close
```
