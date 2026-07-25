# Sprint 14: Tunnel Engine

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 14 |
| **Phase** | Phase 4 - Communication & Tunneling |
| **Name** | Tunnel Engine |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~96 hours (Critical Technical Sprint) |
| **Start Date** | Week 7, Day 1 |
| **End Date** | Week 8, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Narad-to-Narad Tunnel** - Build a secure, persistent, bidirectional tunnel between any two Narad nodes in the mesh, supporting arbitrary protocol passthrough.
2. **Persistent Connection Management** - Implement automatic reconnect with exponential backoff, connection health monitoring, and graceful degradation under network instability.
3. **Multiplexing Engine** - Develop a stream multiplexing layer over a single TCP/TLS connection, enabling concurrent logical streams with independent flow control.
4. **Encryption Layer** - Implement TLS 1.3 with mutual authentication (mTLS) as baseline, with optional application-level payload encryption for restricted-classification connections.
5. **Compression Engine** - Build configurable per-stream compression using LZ4 (speed-optimized) and Zstandard (ratio-optimized) with automatic algorithm negotiation.
6. **Tunnel State Machine** - Design and implement a robust state machine governing tunnel lifecycle: Init, Handshake, Established, Degraded, Reconnecting, Closing, Closed.
7. **Bandwidth & QoS Management** - Implement per-stream bandwidth throttling, priority queuing, and quality-of-service policies for mission-critical streams.
8. **Tunnel Monitoring Dashboard** - Deliver a real-time tunnel monitoring UI showing tunnel topology, health metrics, throughput graphs, and stream-level details.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Connection Registry | Sprint 13 | In Progress | Critical - Connection definitions drive tunnel setup |
| Node Agent Framework | Sprint 10 | Complete | Critical - Tunnel endpoints run on Narad agents |
| Agent Communication Protocol | Sprint 10 | Complete | High - Base messaging transport |
| Service Registry | Sprint 12 | In Progress | Medium - Service endpoints tunneled through |
| Certificate Authority (PKI) | Sprint 8 | Complete | High - mTLS certificates |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Monitoring dashboard widgets |

---

## Tasks

### Week 1 - Core Tunnel & Multiplexing

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **TUN-001** | Design Tunnel Engine architecture - component diagram, data flow, state machine, stream multiplexing protocol specification | Architecture | 8h | Backend Leads (all 3) | Sprint 13 (CNR-001) |
| **TUN-002** | Implement Tunnel State Machine - states (Init, Handshaking, Established, Degraded, Reconnecting, Draining, Closed), transitions, event handlers | Development | 8h | Backend-1 | TUN-001 |
| **TUN-003** | Build Narad Handshake Protocol - version negotiation, capability exchange, certificate verification, session key derivation | Development | 10h | Backend-2 | TUN-001, TUN-002 |
| **TUN-004** | Implement TLS 1.3 transport layer - mTLS setup, certificate validation chain, session resumption (0-RTT), cipher suite selection | Development | 8h | Backend-1 | TUN-003 |
| **TUN-005** | Build Stream Multiplexing Engine - frame format, stream ID allocation, flow control (credit-based), stream prioritization | Development | 12h | Backend-3 | TUN-001 |
| **TUN-006** | Implement stream lifecycle management - stream open/close handshake, half-close support, stream-level errors, reset handling | Development | 6h | Backend-3 | TUN-005 |
| **TUN-007** | Build Compression Engine - LZ4 and Zstandard codec integration, per-stream compression negotiation, compression level selection | Development | 6h | Backend-2 | TUN-001 |
| **TUN-008** | Implement application-level encryption layer - optional payload encryption for restricted tunnels, AES-256-GCM per-stream key derivation | Development | 6h | Backend-1 | TUN-004 |

**Week 1 Total: 64 hours**

### Week 2 - Persistence, QoS & Monitoring

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **TUN-009** | Build Persistent Connection Manager - automatic reconnect with exponential backoff (1s-60s, jitter), connection health signals, keepalive pings | Development | 8h | Backend-1 | TUN-002 |
| **TUN-010** | Implement connection health monitoring - RTT measurement, packet loss detection, throughput sampling, connection stability scoring | Development | 6h | Backend-1 | TUN-009 |
| **TUN-011** | Build Bandwidth & QoS Manager - per-stream bandwidth caps, priority queuing (Real-time, High, Normal, Low, Best-effort), traffic shaping | Development | 8h | Backend-3 | TUN-005 |
| **TUN-012** | Implement graceful degradation - automatic QoS downgrade on bandwidth drop, stream suspension/resume, critical stream preservation | Development | 6h | Backend-3 | TUN-011 |
| **TUN-013** | Build Tunnel Metrics Collection - throughput (tx/rx bytes/sec), latency (RTT ms), error rate, stream counts, compression ratio, encryption overhead | Development | 6h | Backend-2 | TUN-005 |
| **TUN-014** | Implement Tunnel API endpoints - tunnel CRUD, stream listing, metrics query, control commands (drain, reset, reconnect) | Development | 6h | Backend-2 | TUN-002, TUN-013 |
| **TUN-015** | Build Tunnel Monitoring Dashboard - tunnel topology view, real-time throughput charts, health indicators, stream detail panel, alert configuration | Development | 10h | Frontend-1 | TUN-014 |
| **TUN-016** | Develop tunnel stress testing framework - concurrent tunnel creation (100+), high-throughput data pumping, network impairment simulation | Testing | 8h | QA-1 | TUN-009, TUN-011 |
| **TUN-017** | Create Tunnel Engine integration tests - handshake protocol, multiplexing correctness, reconnection resilience, compression integrity, encryption verification | Testing | 10h | QA-1 | TUN-015 |

**Week 2 Total: 68 hours**
**Sprint Total: ~132 hours**

---

## Technical Deep-Dive: Handshake Protocol

### Protocol Layers

```
+---------------------------------------------------+
|              Application Data Streams              |
+---------------------------------------------------+
|            Stream Multiplexing (TUN-MUX)           |
|   Stream ID | Flags | Length | Payload | Padding   |
+---------------------------------------------------+
|        Optional App-Level Encryption (AES-256-GCM) |
+---------------------------------------------------+
|           Optional Compression (LZ4 / Zstd)        |
+---------------------------------------------------+
|                    TLS 1.3 (mTLS)                  |
+---------------------------------------------------+
|                      TCP Socket                    |
+---------------------------------------------------+
```

### Handshake Sequence

```
Client Node (Initiator)                   Server Node (Acceptor)
        |                                           |
        |---- TCP SYN ---------------------------->|
        |<--- TCP SYN-ACK -------------------------|
        |---- TCP ACK ---------------------------->|
        |                                           |
        |---- TLS ClientHello (SNI=narad-tunnel) ->|
        |    [supported_versions: TLS 1.3]          |
        |    [key_share: x25519]                    |
        |    [signature_algorithms: ed25519]        |
        |                                           |
        |<--- TLS ServerHello ---------------------|
        |    [selected_version: TLS 1.3]            |
        |    [key_share: x25519]                    |
        |    {Certificate: node-server-cert}         |
        |    {CertificateVerify}                    |
        |    {Finished}                             |
        |                                           |
        |---- TLS Client Auth -------------------->|
        |    {Certificate: node-client-cert}         |
        |    {CertificateVerify}                    |
        |    {Finished}                             |
        |                                           |
        |==== TLS 1.3 Tunnel Established ==========|
        |                                           |
        |---- NARAD_HELLO (Capability Negotiation) ->|
        |    Frame Format:                          |
        |    +--------+--------+--------+--------+  |
        |    | Version| CapLen | Capabilities...  |  |
        |    +--------+--------+--------+--------+  |
        |    Version: 0x01 (Protocol v1)            |
        |    CapLen: Variable (2 bytes)             |
        |    Capabilities: Bitmask                  |
        |      - Bit 0: Multiplexing (always 1)     |
        |      - Bit 1: LZ4 Compression             |
        |      - Bit 2: Zstd Compression            |
        |      - Bit 3: App-Level Encryption        |
        |      - Bit 4: Stream Prioritization       |
        |      - Bit 5: Half-Close Support          |
        |      - Bit 6: 0-RTT Session Resumption    |
        |      - Bit 7-15: Reserved                 |
        |                                           |
        |<--- NARAD_HELLO_ACK ----------------------|
        |    Frame Format:                          |
        |    +--------+--------+--------+--------+  |
        |    | Version| CapLen | Negotiated Caps   |  |
        |    +--------+--------+--------+--------+  |
        |    Negotiated Caps: Intersection of both  |
        |    nodes' capabilities                    |
        |                                           |
        |---- NARAD_SESSION_KEY (if AppEnc neg.) -->|
        |    [AES-256 key derived via HKDF from     |
        |     TLS exporter master secret]           |
        |    [64-bit nonce counter initialized]     |
        |                                           |
        |<--- NARAD_SESSION_KEY_ACK ----------------|
        |                                           |
        |==== Tunnel Fully Established ============|
        |                                           |
        |---- STREAM_OPEN (Stream ID allocation) -->|
        |---- STREAM_DATA (Multiplexed frames) ---->|
        |---- STREAM_CLOSE ------------------------>|
        |                                           |
```

### Frame Format (Post-Handshake)

All tunnel frames after handshake completion use the following binary format:

```
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|   Stream ID (31 bits)    |F|T|C|E|  Reserved (4) |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|              Payload Length (24 bits)            |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|                 Sequence Number (32 bits)        |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|                                                  |
|              Payload (0 - 16,777,215 bytes)      |
|                                                  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+

Flags:
  F (0x80000000) - FIN: Last frame for this stream
  T (0x40000000) - Control frame (not data)
  C (0x20000000) - Compressed payload
  E (0x10000000) - App-level encrypted payload
```

Control frames (T=1) use the payload area for control messages:
- `0x01` STREAM_OPEN - Open a new logical stream
- `0x02` STREAM_OPEN_ACK - Acknowledge stream open
- `0x03` STREAM_CLOSE - Close a stream gracefully
- `0x04` STREAM_RESET - Abort a stream with error
- `0x05` PING - Keepalive/health check
- `0x06` PONG - Ping response
- `0x07` GOAWAY - Graceful tunnel shutdown
- `0x08` WINDOW_UPDATE - Flow control credit update
- `0x09` SETTINGS - Dynamic parameter update

---

## State Machine Diagram Description

```
                                         +-----------+
                                         |    INIT   |
                                         +-----------+
                                               |
                                    createTunnel()
                                               |
                                               v
                                        +-----------+
                              +-------->| HANDSHAKE |<----+
                              |         +-----------+      |
                              |          |         |       |
                              |  success |         | error |
                              |          v         v       |
                              |  +-----------+ +---------+ |
                              |  |ESTABLISHED| |  ERROR  | |
                              |  +-----------+ +---------+ |
                              |    |     |      |          |
                              |    |     +------+          |
          +------------+      |    | health_degrade        |
          | RECONNECTING|<-+  |    v                      |
          +------------+   |  | +-----------+             |
              |     ^      |  | | DEGRADED  |             |
              |     |      |  | +-----------+             |
   reconnect |     |      |  |    |                       |
   success   |     +------+--+    | drain()               |
              |    reconnect      v                       |
              |    failed   +-----------+                 |
              +------------>| DRAINING  |                 |
                            +-----------+                 |
                                  |                       |
                           drain  |                       |
                           complete|                      |
                                  v                       |
                            +-----------+                 |
                            |  CLOSED   |<----------------+
                            +-----------+
```

**State Descriptions:**

| State | Description | Allowed Operations |
|-------|-------------|-------------------|
| **INIT** | Tunnel object created, not yet connecting | configure, start |
| **HANDSHAKE** | TCP+TLS+ Narad protocol handshake in progress | cancel (timeout) |
| **ESTABLISHED** | Tunnel operational, streams can be opened | openStream, sendData, closeStream, getMetrics |
| **DEGRADED** | Tunnel operational but experiencing issues (high latency, packet loss) | openStream (low pri only), sendData, getMetrics, heal |
| **RECONNECTING** | Connection lost, attempting reconnection | cancel reconnect, force close |
| **DRAINING** | Graceful shutdown in progress - no new streams, existing streams completing | waitForDrain, forceClose |
| **CLOSED** | Tunnel terminated | destroy, inspect (historical) |
| **ERROR** | Unrecoverable error | destroy, inspect (error details) |

---

## Multiplexing Deep-Dive

### Stream ID Allocation

Stream IDs are 31-bit unsigned integers:
- **Client-initiated streams**: Odd-numbered IDs (1, 3, 5, ...)
- **Server-initiated streams**: Even-numbered IDs (2, 4, 6, ...)
- **Stream 0**: Reserved for control frames

### Flow Control (Credit-Based)

```
Each stream maintains:
  - Receive Window: bytes the peer is allowed to send
  - Send Window: bytes this node is allowed to send
  - Initial Window: 65,535 bytes (configurable)

Window updates are sent via WINDOW_UPDATE control frames.
Credit is consumed by STREAM_DATA frames and replenished by WINDOW_UPDATE.

Connection-level flow control also applies:
  - Total connection receive window: 1,048,576 bytes
  - Prevents any single stream from starving others
```

### Stream Prioritization

| Priority | Weight | Description | Use Case |
|----------|--------|-------------|----------|
| **Real-time** (0) | 40% BW | Lowest latency, highest priority scheduling | Heartbeats, trade orders, market data ticks |
| **High** (1) | 30% BW | Guaranteed delivery, low latency | Control messages, state sync |
| **Normal** (2) | 20% BW | Standard delivery | Service-to-service RPC, database queries |
| **Low** (3) | 8% BW | Best-effort delivery | Log streaming, telemetry, batch data |
| **Best-effort** (4) | 2% BW | No guarantees, scavenger class | Background sync, analytics data |

The QoS scheduler uses Weighted Fair Queuing (WFQ) across priority levels and Round-Robin within each level. Real-time streams can preempt lower-priority frame transmission mid-stream.

---

## Deliverables

### Backend Deliverables
1. **Tunnel Engine Core Library** (`libnarad-tunnel`) - Shared C library with FFI bindings
2. **Narad Handshake Protocol Implementation** - Capability negotiation, session key derivation
3. **Stream Multiplexing Engine** - Full mux/demux with credit-based flow control
4. **TLS Transport Layer** - mTLS 1.3 with session resumption and 0-RTT support
5. **Compression Engine** - LZ4 and Zstandard codecs with auto-negotiation
6. **Application-Level Encryption** - AES-256-GCM per-stream encryption
7. **Persistent Connection Manager** - Auto-reconnect with exponential backoff + jitter
8. **Bandwidth & QoS Manager** - Per-stream throttling, WFQ scheduling
9. **Tunnel Metrics Collector** - Throughput, latency, error, compression ratio metrics
10. **Tunnel Management API** - REST/gRPC API for CRUD, control, metrics
11. **Tunnel Stress Test Harness** - Load generation, network impairment simulation

### Frontend Deliverables
1. **Tunnel Monitoring Dashboard** - Real-time tunnel topology with health overlays
2. **Tunnel Detail Panel** - Per-tunnel metrics, stream list, configuration inspector
3. **Throughput Charts** - Real-time line charts for tx/rx bytes/sec, latency, errors
4. **Stream Inspector** - Individual stream metrics, priority, state, flow control window
5. **Alert Configuration** - Threshold-based alerts for latency, error rate, disconnection

### Documentation
1. Narad Tunnel Protocol Specification (RFC-style document)
2. Tunnel Engine API Reference
3. Tunnel Deployment & Configuration Guide
4. Tunnel Performance Tuning Guide

---

## Exit Criteria Checklist

- [ ] **TUN-C1**: Narad Handshake Protocol completes successfully between two Narad nodes in <500ms (LAN) and <2s (WAN)
- [ ] **TUN-C2**: Stream Multiplexing correctly handles 100+ concurrent streams with no data corruption or ordering violations
- [ ] **TUN-C3**: TLS 1.3 mTLS correctly validates certificates from Narad PKI and rejects invalid certificates
- [ ] **TUN-C4**: Compression achieves >3:1 ratio for text data (JSON, XML) with <5% CPU overhead
- [ ] **TUN-C5**: Persistent Connection Manager reconnects within 30s after network interruption (average), with jittered exponential backoff
- [ ] **TUN-C6**: QoS manager correctly enforces bandwidth caps per stream and priority scheduling under load
- [ ] **TUN-C7**: Graceful degradation automatically downgrades non-critical streams when available bandwidth <50% of baseline
- [ ] **TUN-C8**: Tunnel throughput reaches >500 Mbps on localhost and >100 Mbps on 10G LAN
- [ ] **TUN-C9**: Zero data loss during controlled tunnel drain operations
- [ ] **TUN-C10**: Stress tests pass: 100 concurrent tunnels, 1000 streams, 1 Gbps aggregate throughput for 1 hour
- [ ] **TUN-C11**: All integration tests pass with >90% code coverage
- [ ] **TUN-C12**: Memory usage <200MB per tunnel (100 streams) under sustained load
- [ ] **TUN-C13**: Monitoring dashboard updates at 1-second intervals with <100ms rendering latency
- [ ] **TUN-C14**: Protocol specification document reviewed and approved by architecture team

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer** | 3 | Backend-1 (TLS, Encryption, Persistence), Backend-2 (Handshake, Compression, API/Metrics), Backend-3 (Multiplexing, Flow Control, QoS) | Core tunnel engine, protocol implementation |
| **Frontend Developer** | 1 | Frontend-1 | Monitoring dashboard, charts, tunnel UI |
| **QA Engineer** | 1 | QA-1 | Stress testing, integration tests, protocol conformance |
| **Total** | **5** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-041** | **Multiplexing implementation complexity** - Credit-based flow control with priority queuing is algorithmically complex | High | Critical | Allocate most senior developer; implement in phases (basic mux -> flow control -> QoS); extensive unit testing per phase; reference HTTP/2 and QUIC implementations |
| **RSK-042** | **Performance bottlenecks** - Encryption + compression + multiplexing overhead may degrade throughput | Medium | Critical | Early performance benchmarking; SIMD-accelerated encryption (AES-NI); zero-copy buffer management; lock-free data structures where possible; profile-guided optimization |
| **RSK-043** | **Connection stability across NAT/firewalls** - Long-lived tunnels may be terminated by intermediate network devices | High | High | TCP keepalive probes every 15s; application-level PING frames every 5s; support for WebSocket upgrade as firewall-friendly fallback transport; SOCKS5/HTTP CONNECT proxy support |
| **RSK-044** | **TLS session resumption failures** - 0-RTT may fail on server-side session ticket cache miss | Medium | Medium | Fall back to full handshake transparently; cache session tickets in shared store; monitor 0-RTT success rate |
| **RSK-045** | **Memory pressure under high concurrency** - 1000+ streams may exhaust memory | Medium | High | Per-stream memory budget (default 256KB); global memory high-water mark with backpressure; stream admission control; aggressive garbage collection triggers |
| **RSK-046** | **Cross-platform TLS library variance** - OpenSSL, SChannel, Secure Transport behavioral differences | Medium | Medium | Abstract TLS backend behind a trait/interface; CI testing on all platforms; TLS conformance test suite; prefer rustls/ring for consistent behavior |

---

## Timeline - Day-by-Day Plan

### Week 1 - Core Protocol & Multiplexing

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Architecture & Design Review | TUN-001 Architecture workshop; review HTTP/2 & QUIC RFCs; state machine whiteboard session; frame format design; capability negotiation design | Architecture document; Frame format spec; State machine diagram |
| **Day 2** | Tue | State Machine & TLS Transport | TUN-002 State machine implementation (all 8 states, transitions, events); TUN-004 TLS 1.3 transport layer begins; certificates from PKI integration | State machine passing unit tests; TLS ClientHello/ServerHello |
| **Day 3** | Wed | Handshake Protocol | TUN-003 Narad Handshake Protocol (HELLO/HELLO_ACK/SESSION_KEY); TUN-004 mTLS complete with certificate validation chain | Handshake protocol working between 2 dev nodes |
| **Day 4** | Thu | Multiplexing - Frame Layer | TUN-005 Stream Multiplexing frame encode/decode; stream ID allocator; frame dispatch to stream handlers; basic stream open/close | Frames correctly encoded/decoded; Stream 0 control channel working |
| **Day 5** | Fri | Multiplexing - Flow Control & Week 1 Review | TUN-006 Stream lifecycle (open, close, half-close, reset); credit-based flow control first pass; mid-sprint integration: handshake + mux in single tunnel | Mid-sprint demo: tunnel created, HELLO exchanged, multiple streams opened, data transferred |

### Week 2 - QoS, Persistence & Monitoring

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Compression & App Encryption | TUN-007 Compression Engine (LZ4 + Zstd); TUN-008 App-level encryption (AES-256-GCM); integrate both into frame pipeline | Payloads compressed/encrypted transparently; auto-negotiation working |
| **Day 7** | Tue | Persistence & Health | TUN-009 Persistent Connection Manager (reconnect, backoff, jitter); TUN-010 Health monitoring (RTT, loss, throughput); TUN-013 Metrics collection | Tunnel auto-reconnects after network kill; Health metrics streaming |
| **Day 8** | Wed | Bandwidth & QoS | TUN-011 Bandwidth & QoS Manager (throttling, WFQ, priority); TUN-012 Graceful degradation; performance benchmarking | QoS enforced under load test; Degradation tested with traffic shaping |
| **Day 9** | Thu | API, Dashboard & Stress Testing | TUN-014 Tunnel API endpoints; TUN-015 Monitoring Dashboard; TUN-016 Stress test framework; TUN-017 Integration tests begin | Dashboard rendering live tunnels; Stress tests running 100 tunnels |
| **Day 10** | Fri | Final Testing & Sprint Review | TUN-016, TUN-017 Complete all tests; bug triage; protocol spec finalization; sprint demo preparation; retrospective; Sprint 15 readiness | Sprint demo; Test report (100% pass); Protocol specification v1.0; Retro notes |

---

## Notes

1. **Wire Protocol Versioning**: The Narad Tunnel Protocol version is negotiated during HELLO. Backward compatibility must be maintained: new nodes must accept v1 HELLO and downgrade. Version 1 is the minimum for this sprint.

2. **Threading Model**: The tunnel engine uses an async I/O model (epoll/kqueue/IOCP) with a configurable thread pool for CPU-bound operations (compression, encryption). The frame dispatcher runs on a dedicated I/O thread per tunnel. Stream handlers run on a shared thread pool.

3. **Buffer Management**: Zero-copy buffer chains are used throughout the pipeline. Buffers are reference-counted with a custom allocator that pools fixed-size blocks (4KB, 16KB, 64KB) to reduce allocation pressure.

4. **Security Hardening**:
   - TLS 1.3 cipher suites: TLS_AES_256_GCM_SHA384, TLS_CHACHA20_POLY1305_SHA256
   - mTLS certificate pinning option for restricted tunnels
   - Session key rotation every 1 hour or 1 GB transferred (whichever first)
   - Perfect Forward Secrecy via ECDHE (x25519)
   - Certificate revocation checking via OCSP stapling

5. **NAT Traversal**: If direct TCP connection fails, the tunnel engine should attempt:
   1. TCP hole punching (if both nodes behind NAT with known external addresses)
   2. WebSocket upgrade over HTTPS (firewall-friendly)
   3. Relayed connection through a designated relay node in the mesh (fallback)

6. **Compression Heuristics**:
   - Content-Type hinting: text/* types get aggressive compression; application/octet-stream gets none
   - Minimum payload size for compression: 256 bytes (smaller payloads not worth compressing)
   - Adaptive compression: monitor compression ratio; if <1.05 for 100 consecutive frames, disable compression for that stream
   - Compression level: LZ4 fast (level 1) by default; Zstd level 3 for ratio-optimized streams

7. **Pre-Sprint 15 Preparation**: Sprint 15 (Heartbeat & Health Engine) will use the tunnel for heartbeat transmission. The tunnel engine must expose a low-latency stream creation path (<1ms to open a new stream on an established tunnel) for heartbeat use.

8. **Performance Benchmarks (Targets)**:
   | Metric | LAN (10G) | WAN (100M) | Localhost |
   |--------|-----------|------------|-----------|
   | Handshake latency | <100ms | <500ms | <50ms |
   | Stream open latency | <1ms | <5ms | <0.5ms |
   | Unencrypted throughput | 8 Gbps | 95 Mbps | 20 Gbps |
   | TLS throughput | 5 Gbps | 90 Mbps | 15 Gbps |
   | TLS+Comp. throughput | 6 Gbps | 92 Mbps | 18 Gbps |
   | Max concurrent streams | 10,000 | 1,000 | 50,000 |
   | Memory per stream (idle) | 64KB | 64KB | 64KB |

9. **Crash Recovery**: The tunnel engine must persist tunnel configuration to disk after each state transition. On restart, tunnels in ESTABLISHED state attempt immediate reconnection; tunnels in DRAINING resume draining; all other states restart from INIT.

10. **Definition of Done**:
    - Protocol specification document approved
    - State machine formally verified (TLA+ or exhaustive unit tests)
    - Fuzz testing passed for frame parser (libFuzzer, 1M+ iterations)
    - All performance benchmarks meet targets
    - Stress test passed: 100 tunnels x 100 streams, 1-hour sustained
    - Security review completed (threat model, static analysis)
    - Integration tests >90% coverage
    - API documented and versioned
