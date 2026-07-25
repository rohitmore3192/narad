# Narad Standard Message Format

## 1. Overview

All communication in the Narad system uses a standardized message format built on Protocol Buffers (protobuf) for structured data and a compact binary envelope for wire transport. This document defines the canonical message structure used across all Narad components — Agent-to-Agent, Agent-to-Control Center, and internal NCC component communication.

### Design Goals

| Goal | Approach |
|---|---|
| **Efficiency** | Compact binary encoding; varint fields; optional field elision |
| **Extensibility** | Protobuf's forward/backward compatibility via field numbering |
| **Self-describing** | Envelope carries metadata (type, version, compression) before payload |
| **Streamable** | Length-prefixed frames support streaming without buffering entire message |
| **Debuggable** | Well-defined wire format; tools for inspection and validation |

---

## 2. Message Envelope

### 2.1 Common Envelope Structure (Protobuf)

Every Narad message is wrapped in a `NaradEnvelope`:

```protobuf
syntax = "proto3";

package narad.protocol;

import "google/protobuf/timestamp.proto";
import "google/protobuf/any.proto";

message NaradEnvelope {
  // === Header (56 bytes fixed + variable fields) ===
  
  // Protocol identification
  uint32 magic = 1;              // Protocol magic number: 0x4E415241 ('NARA' in ASCII, big-endian)
  
  // Versioning
  uint32 version = 2;            // Protocol version (major << 16 | minor): 0x00010000 = v1.0
  uint32 min_compatible_version = 3; // Minimum version this message can be processed with
  
  // Message identification
  fixed64 message_id = 4;        // Globally unique message identifier
  fixed64 correlation_id = 5;    // Links request to response (0 if none)
  fixed64 in_reply_to = 6;       // Explicit reply-to ID (for streaming responses)
  
  // Message type
  MessageType message_type = 7;  // Enumerated message category
  
  // Addressing
  string source_service = 8;     // Originating service name (e.g., "billing-api")
  string dest_service = 9;       // Target service name (e.g., "payment-gateway")
  string source_agent_id = 10;   // Originating agent UUID
  string dest_agent_id = 11;     // Target agent UUID (empty for NCC-bound)
  
  // Routing
  uint32 priority = 12;          // Priority (0=highest, 255=lowest)
  uint32 ttl_ms = 13;            // Time-to-live in milliseconds (0 = infinite)
  uint32 hop_count = 14;         // Incremented each hop; max 16
  
  // Compression
  CompressionAlgorithm compression = 15; // Compression applied to body
  uint32 compressed_body_length = 16;    // Length after compression (0 = uncompressed)
  
  // Security
  EncryptionScheme encryption = 17;      // Additional encryption on body (beyond TLS)
  bytes encryption_iv = 18;             // Initialization vector if encrypted
  bytes signature = 19;                 // Digital signature over header + body
  
  // Timestamps
  google.protobuf.Timestamp sent_at = 20;    // When message was sent (source clock)
  google.protobuf.Timestamp expires_at = 21; // When message expires (TTL-based)
  
  // Tracing
  TraceContext trace_context = 22;  // OpenTelemetry trace context
  
  // Body
  uint32 body_length = 30;       // Uncompressed body length in bytes
  bytes body = 31;               // Serialized protobuf message or raw bytes
  
  // Metadata
  map<string, string> metadata = 40; // Arbitrary key-value pairs
}

enum MessageType {
  MESSAGE_TYPE_UNSPECIFIED = 0;
  
  // Lifecycle
  HEARTBEAT = 1;
  HEARTBEAT_ACK = 2;
  
  // Data
  DATA = 10;
  DATA_STREAM_OPEN = 11;
  DATA_STREAM_CHUNK = 12;
  DATA_STREAM_CLOSE = 13;
  DATA_ACK = 14;
  
  // Control
  CONTROL_COMMAND = 20;
  CONTROL_RESPONSE = 21;
  CONTROL_EVENT = 22;
  
  // Auth
  AUTH_REQUEST = 30;
  AUTH_CHALLENGE = 31;
  AUTH_RESPONSE = 32;
  AUTH_TOKEN = 33;
  
  // Discovery
  DISCOVERY_QUERY = 40;
  DISCOVERY_RESPONSE = 41;
  DISCOVERY_ANNOUNCE = 42;
  
  // Routing
  ROUTE_UPDATE = 50;
  ROUTE_ACK = 51;
  ROUTE_QUERY = 52;
  
  // Health
  HEALTH_REPORT = 60;
  HEALTH_QUERY = 61;
  
  // Alerts
  ALERT = 70;
  ALERT_ACK = 71;
  
  // Protocol
  PING = 240;
  PONG = 241;
  GOAWAY = 242;
  ERROR = 254;
}

enum CompressionAlgorithm {
  COMPRESSION_NONE = 0;
  COMPRESSION_GZIP = 1;
  COMPRESSION_LZ4 = 2;
  COMPRESSION_ZSTD = 3;
  COMPRESSION_SNAPPY = 4;
}

enum EncryptionScheme {
  ENCRYPTION_NONE = 0;              // Only TLS (transport layer encryption)
  ENCRYPTION_AES_256_GCM = 1;      // AES-256-GCM application-layer encryption
  ENCRYPTION_CHACHA20_POLY1305 = 2; // ChaCha20-Poly1305
  ENCRYPTION_END_TO_END = 3;        // End-to-end (intermediate hops cannot decrypt)
}

message TraceContext {
  string trace_id = 1;     // 32 hex chars
  string span_id = 2;      // 16 hex chars
  string parent_span_id = 3; // 16 hex chars (empty if root span)
  bool sampled = 4;        // Whether this trace is being sampled
  map<string, string> baggage = 5; // W3C Baggage items
}
```

### 2.2 Header Field Reference

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `magic` | uint32 | Yes | `0x4E415241` | Magic number for protocol identification |
| `version` | uint32 | Yes | `0x00010000` | Protocol version (major << 16 | minor) |
| `min_compatible_version` | uint32 | No | `version` | Minimum version that can process this |
| `message_id` | fixed64 | Yes | — | Globally unique ID (see generation algorithm) |
| `correlation_id` | fixed64 | No | `0` | Links response to request |
| `in_reply_to` | fixed64 | No | `0` | Streaming replies reference original message_id |
| `message_type` | enum | Yes | — | Category of this message |
| `source_service` | string | No | `""` | Originating service name |
| `dest_service` | string | No | `""` | Destination service name |
| `source_agent_id` | string | No | `""` | Originating agent UUID |
| `dest_agent_id` | string | No | `""` | Destination agent UUID |
| `priority` | uint32 | No | `64` | 0 (highest) to 255 (lowest) |
| `ttl_ms` | uint32 | No | `30000` | Message TTL in ms (0 = infinite) |
| `hop_count` | uint32 | No | `0` | Each forwarding hop increments; max 16 |
| `compression` | enum | No | `COMPRESSION_NONE` | Compression on body |
| `compressed_body_length` | uint32 | No | `0` | Body size after compression |
| `encryption` | enum | No | `ENCRYPTION_NONE` | Additional encryption |
| `encryption_iv` | bytes | No | empty | IV for body encryption |
| `signature` | bytes | No | empty | Ed25519/ECDSA signature |
| `sent_at` | Timestamp | Yes | — | Source timestamp |
| `expires_at` | Timestamp | No | — | Computed from `sent_at + ttl_ms` |
| `trace_context` | TraceContext | No | — | OpenTelemetry trace propagation |
| `body_length` | uint32 | Yes | — | Uncompressed body size in bytes |
| `body` | bytes | Yes | — | Protobuf-encoded payload |
| `metadata` | map | No | empty | Arbitrary key-value metadata |

---

## 3. Binary Wire Format

### 3.1 Length-Delimited Framing

On the wire, each Narad message is prefixed with a 4-byte big-endian length:

```
+-------------------+-------------------------------------------+
|  Frame Length     |  Serialized NaradEnvelope (protobuf)      |
|  (uint32 BE, 4B)  |  (variable length, 0..16MB)              |
+-------------------+-------------------------------------------+

Frame encoding:
  [0..3]   uint32  frame_length  (total bytes of protobuf-encoded NaradEnvelope)
  [4..N]   bytes   protobuf      (length = frame_length)
```

### 3.2 Complete Wire Layout

```
  0                   1                   2                   3
  0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                        Frame Length (32-bit BE)                 |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 |                                                               |
 |            Protobuf-Encoded NaradEnvelope                       |
 |            (variable length, max 16 MB)                        |
 |                                                               |
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

### 3.3 Protobuf Wire Encoding Primer

NaradEnvelope uses Protocol Buffers wire format encoding:

| Wire Type | Used For | Encoding |
|---|---|---|
| 0 (Varint) | int32, int64, uint32, uint64, bool, enum | Variable-length integer |
| 1 (64-bit) | fixed64, sfixed64, double | Little-endian 8 bytes |
| 2 (Length-delimited) | string, bytes, embedded messages, packed repeated | Length prefix + data |
| 5 (32-bit) | fixed32, sfixed32, float | Little-endian 4 bytes |

**Field encoding format:** `(field_number << 3) | wire_type` = tag byte, followed by value.

```
Example: field magic=1 (uint32), value=0x4E415241:
  Tag byte: (1 << 3) | 0 = 0x08
  Value: varint(0x4E415241) = 0x8A 0x82 0x95 0x4E 0x02
  → Bytes on wire: 08 8A 82 95 4E 02
```

### 3.4 Envelope Size Estimates

| Component | ~Size (bytes) | Notes |
|---|---|---|
| Fixed header fields (magic, version, IDs) | 40 | Varint-encoded |
| Variable fields (strings, enums) | 20-80 | Depends on string length |
| Trace context | 40-120 | Depends on baggage |
| Metadata (typical) | 30-100 | Depends on entry count |
| Body length prefix | 5 | Varint |
| **Total envelope overhead** | **~60-200 bytes** | Before body |

---

## 4. Body Formats Per Message Type

### 4.1 HEARTBEAT / HEARTBEAT_ACK

```protobuf
message HeartbeatBody {
  string agent_id = 1;
  uint64 sequence = 2;
  int64 timestamp_sent_ns = 3;
  bool is_reconnect = 4;
  AgentStatus status = 5;
  
  // Resource metrics
  float cpu_usage_percent = 10;
  float memory_usage_percent = 11;
  uint64 memory_used_bytes = 12;
  uint64 memory_total_bytes = 13;
  float disk_usage_percent = 14;
  uint32 open_fds = 15;
  float load_1m = 16;
  float load_5m = 17;
  
  // Network metrics
  uint64 bytes_sent_total = 20;
  uint64 bytes_received_total = 21;
  uint32 active_tunnels = 22;
  uint32 active_channels = 23;
  uint32 messages_processed = 24;
  uint32 messages_failed = 25;
  float p50_latency_ms = 26;
  float p95_latency_ms = 27;
  float p99_latency_ms = 28;
  
  // Tunnel health summary
  repeated TunnelHealthBrief tunnel_summaries = 30;
  
  // Service health summary
  repeated ServiceHealthBrief service_summaries = 31;
  
  // Adaptive heartbeat
  float network_rtt_ms = 40;
  float network_jitter_ms = 41;
  float packet_loss_percent = 42;
  uint32 suggested_interval_ms = 43;
  
  // Uptime
  uint64 uptime_seconds = 50;
  int64 clock_offset_ns = 51;
}

message HeartbeatAckBody {
  uint64 heartbeat_sequence = 1;
  int64 timestamp_received_ns = 2;
  repeated AgentCommand commands = 3;
  HeartbeatConfig heartbeat_config = 4;
  int64 ncc_clock_ns = 5;
  bool full_sync_requested = 6;
}

enum AgentStatus {
  AGENT_STATUS_HEALTHY = 0;
  AGENT_STATUS_DEGRADED = 1;
  AGENT_STATUS_BUSY = 2;
  AGENT_STATUS_STARTING = 3;
  AGENT_STATUS_DRAINING = 4;
  AGENT_STATUS_UNKNOWN = 5;
}
```

### 4.2 DATA / DATA_STREAM_CHUNK

```protobuf
message DataBody {
  string content_type = 1;          // MIME type (e.g., "application/json")
  uint32 content_length = 2;        // Original payload length
  bytes payload = 3;                // Actual data
  map<string, string> headers = 4;  // Application-level headers
  TraceContext trace_context = 5;   // Per-request trace
  
  // Streaming support
  bool is_stream = 10;
  string stream_id = 11;
  uint32 chunk_index = 12;
  bool is_last_chunk = 13;
  uint32 total_chunks = 14;
}

message DataAckBody {
  uint64 acknowledged_message_id = 1;
  DataAckStatus status = 2;
  uint32 credits_granted = 3;
  uint32 current_window_bytes = 4;
}

enum DataAckStatus {
  DATA_ACK_SUCCESS = 0;
  DATA_ACK_PARTIAL = 1;
  DATA_ACK_FAILED = 2;
  DATA_ACK_DUPLICATE = 3;
}
```

### 4.3 CONTROL_COMMAND / CONTROL_RESPONSE

```protobuf
message ControlCommandBody {
  string command = 1;               // Command name (e.g., "restart", "drain")
  google.protobuf.Any params = 2;   // Command-specific parameters
  string command_id = 3;            // Unique ID for tracking
  int64 deadline_ns = 4;           // Latest execution time
  bool requires_ack = 5;           // Whether ACK is required
}

message ControlResponseBody {
  string command_id = 1;
  ControlStatus status = 2;
  string message = 3;
  google.protobuf.Any result = 4;
}

enum ControlStatus {
  CONTROL_SUCCESS = 0;
  CONTROL_FAILED = 1;
  CONTROL_PENDING = 2;
  CONTROL_TIMED_OUT = 3;
  CONTROL_REJECTED = 4;
  CONTROL_UNKNOWN_COMMAND = 5;
}
```

### 4.4 AUTH_REQUEST / AUTH_RESPONSE

```protobuf
message AuthRequestBody {
  AuthMethod method = 1;
  oneof credential {
    bytes mTLS_cert_fingerprint = 2;  // SHA-256 of client cert
    string jwt_token = 3;             // JWT bearer token
    string api_key = 4;               // API key
    string oauth_access_token = 5;    // OAuth2 access token
  }
  string agent_id = 10;
  repeated string requested_permissions = 11;
  map<string, string> node_info = 12; // hostname, ip, os, arch, etc.
}

message AuthResponseBody {
  AuthStatus status = 1;
  string token = 2;                   // Issued JWT token (if successful)
  int64 expires_at_ns = 3;
  repeated string granted_permissions = 4;
  repeated string assigned_roles = 5;
  string message = 6;                 // Error message if failed
}

enum AuthMethod {
  AUTH_METHOD_MTLS = 0;
  AUTH_METHOD_JWT = 1;
  AUTH_METHOD_OAUTH2 = 2;
  AUTH_METHOD_API_KEY = 3;
  AUTH_METHOD_BOOTSTRAP_TOKEN = 4;
}

enum AuthStatus {
  AUTH_SUCCESS = 0;
  AUTH_FAILED = 1;
  AUTH_EXPIRED = 2;
  AUTH_REVOKED = 3;
  AUTH_CHALLENGE_REQUIRED = 4;
  AUTH_RATE_LIMITED = 5;
}
```

### 4.5 DISCOVERY_QUERY / DISCOVERY_RESPONSE

```protobuf
message DiscoveryQueryBody {
  string service_name = 1;
  string version_constraint = 2;    // Semantic version (e.g., ">=1.0,<2.0")
  repeated string required_tags = 3;
  uint32 max_results = 4;
  string query_id = 5;
}

message DiscoveryResponseBody {
  string query_id = 1;
  repeated ServiceInstance instances = 2;
}

message ServiceInstance {
  string service_name = 1;
  string service_version = 2;
  string agent_id = 3;
  string datacenter = 4;
  string address = 5;               // IP:Port
  uint32 weight = 6;
  float avg_latency_ms = 7;
  map<string, string> tags = 8;
  ServiceHealthStatus health = 9;
}

enum ServiceHealthStatus {
  SERVICE_HEALTHY = 0;
  SERVICE_DEGRADED = 1;
  SERVICE_UNHEALTHY = 2;
  SERVICE_UNKNOWN = 3;
}
```

### 4.6 ROUTE_UPDATE / ROUTE_ACK

```protobuf
message RouteUpdateBody {
  uint64 update_id = 1;
  uint64 sequence_number = 2;
  bool is_full_sync = 3;
  
  repeated RouteEntry routes_added = 10;
  repeated RouteEntry routes_updated = 11;
  repeated string routes_removed = 12;   // Service names to remove
  
  uint64 routing_table_version = 20;
}

message RouteEntry {
  string service_name = 1;
  string service_version = 2;
  RouteType route_type = 3;
  repeated RouteTarget targets = 4;
  LoadBalancingAlgorithm lb_algorithm = 5;
  uint32 priority = 6;
  uint32 ttl_seconds = 7;
  RouteHealthCheck health_check = 8;
  map<string, string> metadata = 9;
}

message RouteAckBody {
  uint64 acknowledged_update_id = 1;
  uint64 current_table_version = 2;
  RouteAckStatus status = 3;
  string error_message = 4;
}

enum RouteAckStatus {
  ROUTE_ACK_APPLIED = 0;
  ROUTE_ACK_PARTIAL = 1;
  ROUTE_ACK_REJECTED = 2;
  ROUTE_ACK_STALE = 3;
}
```

### 4.7 ERROR

```protobuf
message ErrorBody {
  ErrorCode error_code = 1;
  string message = 2;                   // Human-readable description
  fixed64 source_message_id = 3;        // ID of message that caused error
  string source_service = 4;
  google.protobuf.Struct details = 5;   // Machine-parseable details
  repeated string retry_hints = 6;      // Suggestions for recovery
}

enum ErrorCode {
  ERROR_UNSPECIFIED = 0;
  
  // Protocol errors
  PROTOCOL_ERROR = 1000;
  VERSION_MISMATCH = 1001;
  MESSAGE_TOO_LARGE = 1002;
  INVALID_MESSAGE = 1003;
  
  // Security errors
  AUTH_FAILED = 2000;
  AUTH_EXPIRED = 2001;
  PERMISSION_DENIED = 2002;
  CERT_INVALID = 2003;
  
  // Routing errors
  SERVICE_NOT_FOUND = 3000;
  SERVICE_UNAVAILABLE = 3001;
  ROUTE_STALE = 3002;
  TOO_MANY_HOPS = 3003;
  
  // Resource errors
  OVERLOADED = 4000;
  RATE_LIMITED = 4001;
  CHANNEL_LIMIT_EXCEEDED = 4002;
  
  // Network errors
  TUNNEL_DOWN = 5000;
  NETWORK_UNREACHABLE = 5001;
  CONNECTION_REFUSED = 5002;
  
  // General errors
  TIMEOUT = 9000;
  INTERNAL_ERROR = 9001;
  NOT_IMPLEMENTED = 9002;
}
```

---

## 5. Serialization

### 5.1 Protocol Buffers (Recommended)

All Narad messages use **Protocol Buffers 3** (proto3) for serialization:

```go
// Go: Marshall a NaradEnvelope
import "google.golang.org/protobuf/proto"

envelope := &NaradEnvelope{
    Magic:       0x4E415241,
    Version:     0x00010000,
    MessageId:   generateMessageId(),
    MessageType: MessageType_DATA,
    Body:        serializedBody,
    Compression: CompressionAlgorithm_COMPRESSION_ZSTD,
}

// Serialize
wireBytes, err := proto.Marshal(envelope)

// Deserialize
var decoded NaradEnvelope
err = proto.Unmarshal(wireBytes, &decoded)
```

### 5.2 Alternative Serialization Support

For specialized use cases, Narad supports alternative serialization:

| Format | Use Case | Wire Type Indicator |
|---|---|---|
| **Protobuf v3** | Default (all messages) | Standard |
| **FlatBuffers** | High-performance, zero-copy deserialization | `magic = 0x4E415242` ('NARB') |
| **MessagePack** | Compact JSON-compatible format | `magic = 0x4E41524D` ('NARM') |
| **Cap'n Proto** | Extreme performance, shared memory | `magic = 0x4E415243` ('NARC') |

The `magic` field in the envelope determines the serialization format used for the entire message.

---

## 6. Message Size Limits

### 6.1 Size Constraints

| Limit | Value | Enforcement |
|---|---|---|
| **Minimum message size** | 20 bytes | Envelope header minimum |
| **Maximum message size** | 16,777,215 bytes (16 MB) | Reject at protocol layer |
| **Maximum body size** | 16,776,960 bytes (~16 MB) | Reject at protocol layer |
| **Default max body size** | 4,194,304 bytes (4 MB) | Configurable per agent |
| **Maximum metadata size** | 65,535 bytes (64 KB) | Truncate with warning |
| **Header field string max** | 256 chars | Truncate or reject |
| **Maximum chunk size** | 1,048,576 bytes (1 MB) | For streamed DATA messages |

### 6.2 Size Tuning Guidelines

```
For optimal performance:
  - Keep messages under 64 KB for sub-millisecond processing
  - Messages 64 KB - 1 MB: acceptable for bulk data
  - Messages 1 MB - 16 MB: use streaming (DATA_STREAM_CHUNK)
  - Health/report messages: < 8 KB
  - Control messages: < 4 KB
  - Route updates: typically < 100 KB for large deployments
```

---

## 7. Chunking for Large Messages

### 7.1 Chunking Strategy

Messages larger than `chunk_threshold` (default: 1 MB) are automatically split into chunks:

```mermaid
sequenceDiagram
    participant SENDER as Sender Agent
    participant RECV as Receiver Agent

    Note over SENDER: Large payload: 5 MB

    SENDER->>RECV: DATA_STREAM_OPEN {
        stream_id: "str-abc-001",
        content_type: "application/json",
        total_length: 5242880,
        total_chunks: 5,
        chunk_size: 1048576
    }

    RECV->>SENDER: CONTROL_RESPONSE {
        status: CONTROL_SUCCESS,
        result: { stream_accepted: true }
    }

    loop 5 chunks
        SENDER->>RECV: DATA_STREAM_CHUNK {
            stream_id: "str-abc-001",
            chunk_index: N,
            is_last_chunk: (N == 4),
            payload: <1 MB chunk>
        }
        RECV->>SENDER: DATA_ACK {
            acknowledged_message_id: ...,
            status: DATA_ACK_SUCCESS
        }
    end

    Note over RECV: All chunks received
    RECV->>RECV: Reassemble payload
    RECV->>SENDER: DATA_STREAM_CLOSE {
        stream_id: "str-abc-001",
        status: SUCCESS
    }
```

### 7.2 Chunk Parameters

| Parameter | Default | Description |
|---|---|---|
| `chunk_threshold` | 1,048,576 (1 MB) | Messages larger than this are chunked |
| `chunk_size` | 1,048,576 (1 MB) | Size of each chunk |
| `max_chunks` | 256 | Maximum number of chunks per stream |
| `chunk_timeout` | 60 seconds | Time to complete all chunks |
| `chunk_retries` | 3 | Retries per individual chunk |

### 7.3 Chunk Reassembly

```
Chunk reassembly algorithm:
  - Receiver maintains a map: stream_id → ChunkAssemblyState
  - ChunkAssemblyState:
      total_chunks: uint32
      received_bitmap: bitset
      chunks: map[uint32][]byte
      started_at: time
      last_chunk_at: time
  - On receiving chunk: set bit in bitmap, store chunk data
  - When bitmap is full: concatenate chunks, verify total_length, dispatch
  - Timeout: if started_at + chunk_timeout passes without all chunks, clean up and send ERROR
```

---

## 8. Message Validation Rules

### 8.1 Required Validations

Every message must pass these validations before processing:

```
1.  magic == 0x4E415241 (or valid alternative magic)
2.  version.major is supported by this node
3.  version >= min_compatible_version (sender guarantee)
4.  message_id != 0
5.  message_type is a valid enum value
6.  sent_at is within acceptable clock skew (5 minutes)
7.  if ttl_ms > 0: now() <= sent_at + ttl_ms (not expired)
8.  hop_count <= 16 (prevent routing loops)
9.  body_length matches actual body length
10. if compression != NONE: body decompresses successfully
11. if encryption != NONE: body decrypts successfully (signature verifies)
12. if dest_service is set: service exists and is routable
13. body deserializes as expected protobuf type for message_type
```

### 8.2 Validation Order

```mermaid
flowchart TD
    RECEIVE[Receive frame] --> CHECK_LEN{Frame length<br/>in bounds?}
    CHECK_LEN -->|No| REJECT1[Reject: MESSAGE_TOO_LARGE]
    CHECK_LEN -->|Yes| PARSE_PROTO[Parse NaradEnvelope<br/>from protobuf]
    
    PARSE_PROTO --> PARSE_OK{Parse<br/>success?}
    PARSE_OK -->|No| MALFORMED[Reject: PROTOCOL_ERROR]
    PARSE_OK -->|Yes| CHECK_MAGIC{Magic<br/>valid?}
    
    CHECK_MAGIC -->|No| REJECT2[Reject: PROTOCOL_ERROR]
    CHECK_MAGIC -->|Yes| CHECK_VERSION{Version<br/>compatible?}
    
    CHECK_VERSION -->|No| REJECT3[Reject: VERSION_MISMATCH]
    CHECK_VERSION -->|Yes| CHECK_TTL{TTL<br/>expired?}
    
    CHECK_TTL -->|Expired| DROP_TTL[Drop: TIMEOUT]
    CHECK_TTL -->|OK| CHECK_COMP{Compressed?}
    
    CHECK_COMP -->|Yes| DECOMPRESS[Decompress body]
    CHECK_COMP -->|No| CHECK_BODY{Body valid?}
    
    DECOMPRESS --> DECOMP_OK{Success?}
    DECOMP_OK -->|No| REJECT4[Reject: COMPRESSION_ERROR]
    DECOMP_OK -->|Yes| CHECK_BODY
    
    CHECK_BODY --> DISPATCH[Route to handler<br/>based on message_type]
```

### 8.3 Semantic Validations

After structural validation, semantic validation is performed:

```
Semantic checks (per message type):
  HEARTBEAT: agent_id must match source_agent_id
  DATA: dest_service must be resolvable to at least one target
  AUTH_REQUEST: must include valid credential format
  ROUTE_UPDATE: sequence_number must be > last seen for this source
  CONTROL_COMMAND: command must be in the allowed list for this agent's role
  DISCOVERY_QUERY: max_results in [1, 100]
```

---

## 9. Message ID Generation Algorithm

```go
// Go implementation
import (
    "crypto/sha256"
    "encoding/binary"
    "sync/atomic"
    "time"
)

var (
    agentHash    uint64
    localCounter uint64
)

func init() {
    // Compute agent hash once at startup
    h := sha256.Sum256([]byte(agentID))
    agentHash = binary.BigEndian.Uint64(h[24:32])
}

func GenerateMessageID() uint64 {
    // 44 bits timestamp (microseconds), 16 bits agent hash, 4 bits counter
    now := uint64(time.Now().UnixMicro()) & 0xFFFFFFFFFFF  // 44 bits
    counter := atomic.AddUint64(&localCounter, 1) & 0xF      // 4 bits
    
    return (now << 20) | ((agentHash & 0xFFFF) << 4) | counter
}
```

**Properties:**
- 44 bits of microsecond timestamp (~17.5 years before wrap)
- 16 bits of agent identity hash (65,535 unique agents)
- 4 bits of sub-microsecond counter (16 messages per microsecond)
- Globally unique with high probability

---

## 10. Message Processing Pipeline

```mermaid
flowchart LR
    SOCKET[TCP Socket<br/>Incoming bytes] --> FRAMER[Frame Parser<br/>Extract length-prefixed frames]
    FRAMER --> DECODER[Protobuf Decoder<br/>NaradEnvelope]
    DECODER --> VALIDATOR[Message Validator<br/>Structural checks]
    VALIDATOR --> DECOMPRESS[Decompressor<br/>If compressed]
    DECOMPRESS --> DECRYPT[Decryptor<br/>If encrypted]
    DECRYPT --> ROUTER[Message Router<br/>By message_type]
    ROUTER --> HANDLER[Type-Specific Handler]
    HANDLER --> RESPONDER[Response Generator<br/>If needed]
    RESPONDER --> ENCODER[Protobuf Encoder]
    ENCODER --> SENDER[Frame Writer<br/>Length prefix + data]
    SENDER --> SOCKET_OUT[TCP Socket<br/>Outgoing bytes]
```

### 10.1 Processing Budget

| Stage | Budget (p99) | Budget (p999) | Action on Exceed |
|---|---|---|---|
| Frame parsing | 100µs | 500µs | Log warning |
| Protobuf decode | 500µs | 2ms | Log warning |
| Validation | 200µs | 1ms | Log warning |
| Decompression | 5ms | 20ms | Log warning |
| Routing + Handler | 1ms | 5ms | Log warning; circuit-break |
| **Total message processing** | **10ms** | **30ms** | Reject with OVERLOADED |

---

## 11. Configuration Reference

```yaml
message_format:
  # Protocol
  protocol_version: "1.0"
  magic: 0x4E415241
  
  # Serialization
  serializer: protobuf      # protobuf | flatbuffers | msgpack
  protobuf_max_recursion: 100
  
  # Size limits
  max_message_size: 16777215      # 16 MB hard limit
  default_max_body_size: 4194304  # 4 MB default
  max_metadata_size: 65536        # 64 KB
  max_string_field_length: 256
  max_header_fields: 50
  
  # Chunking
  chunking_enabled: true
  chunk_threshold: 1048576         # 1 MB
  chunk_size: 1048576              # 1 MB
  max_chunks: 256
  chunk_timeout_ms: 60000          # 60 seconds
  chunk_retries: 3
  
  # Compression
  default_compression: zstd
  compression_min_size: 1024       # Only compress bodies > 1 KB
  zstd_level: 3
  
  # Validation
  max_clock_skew_ms: 300000        # 5 minutes
  max_hop_count: 16
  
  # Message ID
  message_id_algorithm: timestamp_agent_counter
  
  # Metadata
  max_metadata_entries: 100
  max_metadata_key_length: 128
  max_metadata_value_length: 1024
  
  # Tracing
  trace_context_inject: true       # Always inject trace context
  trace_context_extract: true      # Always extract trace context

  # Performance
  preallocate_envelope_buffer: true
  envelope_buffer_size: 65536      # Pre-allocate 64 KB for serialization
  zero_copy_enabled: true          # Use zero-copy where possible
```
