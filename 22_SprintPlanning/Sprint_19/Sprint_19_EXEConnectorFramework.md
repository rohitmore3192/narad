# Sprint 19: EXE Connector Framework

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 19 |
| **Phase** | Phase 5 - SDKs & Integration |
| **Name** | EXE Connector Framework |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~88 hours |
| **Start Date** | Week 17, Day 1 |
| **End Date** | Week 18, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **EXE Connector Framework Core** - Design and build a universal connector framework for integrating Windows EXE applications with the Narad mesh, providing IPC transport adapters, process lifecycle management, and message serialization.
2. **Named Pipe Adapter** - Implement a high-performance Windows Named Pipe adapter enabling fast, secure, bidirectional communication between Narad agents and Windows EXE applications.
3. **Shared Memory Adapter** - Build a Shared Memory adapter for ultra-low-latency inter-process communication with Windows applications requiring sub-millisecond message delivery.
4. **Process Monitoring** - Develop a comprehensive process monitoring system that tracks EXE application health, resource usage, crash detection, and automatic restart policies.
5. **TalkDelta Connector** - Build a specific connector adapter for the TalkDelta trading application with its proprietary communication protocol.
6. **Vega Connector** - Implement a connector adapter for the Vega analytics platform with data streaming and command execution capabilities.
7. **TalkOffice Connector** - Develop a connector adapter for the TalkOffice back-office application with document and workflow integration.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Software Registry (EXE Registration) | Sprint 11 | In Progress | Critical - EXE discovery and metadata |
| Narad Bridge SDK (C++, .NET) | Sprint 18 | In Progress | Critical - SDK libraries for connector implementation |
| Node Agent Framework | Sprint 10 | Complete | Critical - Connectors run as agent modules |
| Tunnel Engine | Sprint 14 | In Progress | High - Remote EXE communication |
| Service Discovery | Sprint 16 | In Progress | Medium - EXE service registration |
| Connection Registry | Sprint 13 | In Progress | Medium - IPC connection definitions |
| Certificate Authority (PKI) | Sprint 8 | Complete | Medium - Secure IPC |

---

## Tasks

### Week 1 - Core Framework & IPC Adapters

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **EXC-001** | Design EXE Connector Framework architecture - plugin model, IPC abstraction layer, process lifecycle management, message protocol, adapter interface | Architecture | 6h | Backend Lead | Sprint 11 (SWR), Sprint 18 (SDK) |
| **EXC-002** | Implement EXE Connector Framework core - connector registry, adapter lifecycle (load, init, start, stop, unload), configuration model, error handling | Development | 8h | Backend-1 | EXC-001 |
| **EXC-003** | Build IPC Abstraction Layer - common IPC interface (connect, disconnect, send, receive, flush), transport negotiation, framing protocol | Development | 8h | Backend-2 | EXC-001 |
| **EXC-004** | Implement Named Pipe Adapter - Windows Named Pipe server creation, async I/O with overlapped operations, security descriptor (ACL), multi-client support, message framing | Development | 10h | Backend-1 (Windows specialist) | EXC-003 |
| **EXC-005** | Build Named Pipe client library for EXE integration - lightweight DLL/.lib for EXE to connect to Narad pipe, send/receive messages, reconnect logic | Development | 6h | Backend-1 | EXC-004 |
| **EXC-006** | Implement Shared Memory Adapter - memory-mapped file creation, ring buffer for message passing, synchronization via named events/mutexes, lock-free single-producer-single-consumer queue | Development | 10h | Backend-2 (Windows specialist) | EXC-003 |
| **EXC-007** | Build Shared Memory client library for EXE integration - DLL for EXE to map shared memory segment, read/write via ring buffer, signal events | Development | 6h | Backend-2 | EXC-006 |
| **EXC-008** | Develop Process Monitoring system - process start/stop detection, crash detection (exit code, hung process), CPU/memory/handle monitoring, health scoring, automatic restart with backoff | Development | 8h | Backend-1 | Sprint 15 (HBE) |

**Week 1 Total: 62 hours**

### Week 2 - Application-Specific Connectors

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **EXC-009** | Research TalkDelta communication protocol - reverse-engineer IPC mechanism, message format, handshake sequence, command set, error codes | Architecture | 6h | Backend Lead + Backend-1 | |
| **EXC-010** | Implement TalkDelta Connector Adapter - protocol-specific message serialization/deserialization, command translation layer (TalkDelta -> Narad), market data streaming, order injection | Development | 10h | Backend-1 | EXC-009, EXC-002 |
| **EXC-011** | Build TalkDelta configuration UI - connection settings (pipe name, instance), command mapping table, data format configuration, test connection button | Development | 6h | Frontend-1 | EXC-010 |
| **EXC-012** | Research Vega analytics platform protocol - data query format, result streaming, computation job submission, status polling | Architecture | 4h | Backend Lead + Backend-2 | |
| **EXC-013** | Implement Vega Connector Adapter - Vega-specific protocol handler, query translation (Narad -> Vega), result streaming adapter, job lifecycle management | Development | 10h | Backend-2 | EXC-012, EXC-002 |
| **EXC-014** | Build Vega configuration UI - query template editor, data format configurator, job monitoring panel, result viewer | Development | 6h | Frontend-1 | EXC-013 |
| **EXC-015** | Research TalkOffice back-office protocol - document API, workflow triggers, notification mechanism, data access patterns | Architecture | 4h | Backend Lead + Backend-1 | |
| **EXC-016** | Implement TalkOffice Connector Adapter - document exchange protocol, workflow action triggers, notification relay, data synchronization | Development | 10h | Backend-1 | EXC-015, EXC-002 |
| **EXC-017** | Build TalkOffice configuration UI - workflow mapping table, document type registry, sync schedule configurator, notification template editor | Development | 6h | Frontend-2 | EXC-016 |
| **EXC-018** | Develop EXE Connector integration tests - IPC adapter performance, process monitoring accuracy, TalkDelta/Vega/TalkOffice protocol conformance, end-to-end message flow | Testing | 10h | QA-1 | EXC-011, EXC-014, EXC-017 |

**Week 2 Total: 72 hours**
**Sprint Total: ~134 hours**

---

## Technical Deep-Dive: Named Pipe Adapter

### Architecture

```
+------------------+          Named Pipe           +------------------+
|  Windows EXE App |  <=========================>  |  Narad Node Agent |
|  (Client Side)   |   \\.\pipe\narad_{exe_name}   |  (Server Side)   |
+------------------+                                +------------------+
        |                                                    |
  narad_pipe_client.dll                            Named Pipe Adapter Module
        |                                                    |
  +-----------+                                     +--------------+
  | App Logic |                                     | Narad Bridge |
  +-----------+                                     | SDK (.NET)  |
                                                    +--------------+
                                                           |
                                                    Narad Mesh
```

### Pipe Configuration

```
Named Pipe Server Configuration:
  pipe_name: \\.\pipe\narad_talkdelta
  max_instances: 4             // Up to 4 concurrent client connections
  default_timeout_ms: 5000     // Connect timeout
  buffer_size: 65536           // 64KB input/output buffer
  security_descriptor: "D:(A;;GA;;;SY)(A;;GA;;;BA)"  // SYSTEM + Administrators full access
  message_mode: true           // Message-type pipe (preserves message boundaries)
  overlapped_io: true          // Async I/O via overlapped operations
```

### Message Framing Protocol

```
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Magic Number (16): 0x4E52             |  // "NR"
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Version (8): 0x01                     |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Message Type (8)                      |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Flags (16)                            |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Message ID (32)                       |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Payload Length (32)                   |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Payload Checksum (32): CRC32          |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Payload (variable, 0-4GB)             |
|           (Protobuf-encoded Narad message)      |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+

Message Types:
  0x01 - HANDSHAKE_REQUEST
  0x02 - HANDSHAKE_RESPONSE
  0x03 - DATA_MESSAGE
  0x04 - HEARTBEAT
  0x05 - HEARTBEAT_ACK
  0x06 - DISCONNECT
  0x07 - ERROR

Flags:
  Bit 0: Compressed (LZ4)
  Bit 1: Encrypted (AES-128-GCM)
  Bit 2: Priority Message (expedite)
  Bit 3-15: Reserved
```

### Handshake Sequence (Named Pipe)

```
EXE Application (Client)               Narad Agent (Server)
       |                                        |
       |  [Create pipe instance]                |
       |---- ConnectNamedPipe ----------------->|
       |                                        |
       |---- HANDSHAKE_REQUEST --------------->|
       |     {                                   |
       |       "exe_name": "TalkDelta.exe",       |
       |       "exe_version": "5.2.1.0",         |
       |       "protocol_version": 1,            |
       |       "supported_features": [            |
       |         "compression",                   |
       |         "encryption",                    |
       |         "streaming"                      |
       |       ],                                 |
       |       "instance_id": "uuid-v4",          |
       |       "process_id": 12345               |
       |     }                                   |
       |                                        |
       |<--- HANDSHAKE_RESPONSE ----------------|
       |     {                                   |
       |       "accepted": true,                 |
       |       "session_id": "uuid-v4",          |
       |       "negotiated_features": [           |
       |         "compression",                   |
       |         "encryption",                    |
       |         "streaming"                      |
       |       ],                                 |
       |       "agent_version": "1.0.0",         |
       |       "keepalive_interval_ms": 5000     |
       |     }                                   |
       |                                        |
       |==== Connection Established ============|
       |                                        |
       |<--- DATA_MESSAGE (bidirectional) ----->|
       |                                        |
       |<--- HEARTBEAT (every 5s) ------------>|
```

---

## Technical Deep-Dive: Shared Memory Adapter

### Architecture

```
+---------------------------+
|  Shared Memory Segment    |
|  (narad_shm_{app_name})   |
|                           |
|  +---------------------+  |
|  | Control Block       |  |
|  | - Magic Number      |  |
|  | - Version           |  |
|  | - Ring Buffer State  |  |
|  | - Read Index        |  |
|  | - Write Index       |  |
|  | - Message Count     |  |
|  +---------------------+  |
|  | EXE -> Narad Buffer  |  |  (Producer: EXE, Consumer: Narad)
|  | [64KB Ring Buffer]   |  |
|  +---------------------+  |
|  | Narad -> EXE Buffer  |  |  (Producer: Narad, Consumer: EXE)
|  | [64KB Ring Buffer]   |  |
|  +---------------------+  |
+---------------------------+

Synchronization:
  - narad_shm_data_ready_{name}  : Auto-reset Event (EXE signals Narad)
  - narad_shm_ack_ready_{name}   : Auto-reset Event (Narad signals EXE)
  - narad_shm_mutex_{name}       : Named Mutex (optional, for multi-producer)
```

### Ring Buffer Slot Format

```
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Status (8): 0=Empty, 1=Ready, 2=Done  |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Reserved (8)                          |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Message Length (16)                   |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+
|           Message Data (variable, max 4080B)    |
|           (Slot size: 4096 bytes total)          |
+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+--+

Ring Buffer: 16 slots x 4096 bytes = 64KB per direction
Total Shared Memory: 2 x 64KB + 64B control block ≈ 128KB
```

### Producer-Consumer Algorithm (Lock-Free SPSC)

```
Producer (Write):
  1. Check (write_index + 1) % num_slots != read_index (buffer not full)
  2. Write message to slots[write_index]
  3. Set status to Ready
  4. write_index = (write_index + 1) % num_slots
  5. Signal narad_shm_data_ready event

Consumer (Read):
  1. Wait for narad_shm_data_ready event (with timeout)
  2. Check slots[read_index].status == Ready
  3. Read message from slots[read_index]
  4. Set status to Empty
  5. read_index = (read_index + 1) % num_slots
  6. Signal narad_shm_ack_ready event (optional)
```

---

## Process Monitoring Implementation

### Monitored Metrics

| Metric | Collection Method | Interval | Thresholds |
|--------|-------------------|----------|------------|
| **Process Alive** | OpenProcess + WaitForSingleObject(0) | 1s | N/A (binary) |
| **CPU Usage** | GetProcessTimes, calculate delta | 5s | Warn > 80%, Crit > 95% |
| **Memory (Working Set)** | GetProcessMemoryInfo | 10s | Warn > 2GB, Crit > 3GB |
| **Handle Count** | GetProcessHandleCount | 30s | Warn > 5000, Crit > 10000 |
| **Thread Count** | Toolhelp32Snapshot | 30s | Warn > 200, Crit > 500 |
| **I/O Operations** | GetProcessIoCounters | 60s | Informational only |
| **Exit Code** | GetExitCodeProcess (on exit) | Event | Non-zero -> CRITICAL |

### Restart Policy Configuration

```
RestartPolicy:
  enabled: true
  max_restarts: 5           // Max restarts in window
  restart_window_seconds: 300  // 5-minute rolling window
  backoff: exponential      // exponential | linear | fixed
  initial_delay_ms: 1000    // 1 second before first restart
  max_delay_ms: 60000       // 60 second maximum delay
  backoff_multiplier: 2.0   // Double delay each restart
  health_check_delay_ms: 5000  // Wait 5s after start before health check
  restart_on:
    - crash                  // Non-zero exit code
    - hung_process           // No response for 60s
    - memory_exceeded        // Memory > 3GB
    - cpu_exceeded           // CPU > 95% for 120s
```

---

## Application-Specific Connector Details

### TalkDelta Connector

```
Communication Protocol: Proprietary binary protocol over Named Pipe
Pipe Name: \\.\pipe\TalkDeltaIPC
Message Format: Fixed-length header (32 bytes) + variable payload

Command Mapping:
  TalkDelta Command              Narad Equivalent
  -----------------              --------------------
  TD_MARKET_DATA_SUBSCRIBE   -> service_discovery.subscribe("market-data.TalkDelta")
  TD_ORDER_SEND              -> route.request("oms-engine", order_payload)
  TD_POSITION_QUERY          -> route.request("position-service", query)
  TD_RISK_CHECK              -> route.request("risk-engine", risk_params)

Data Translation:
  TalkDelta uses fixed-width decimal (Q32.32 format) for prices/quantities
  Narad uses Protobuf double for prices, int64 for quantities (in smallest units)
  Connector handles conversion transparently
```

### Vega Connector

```
Communication Protocol: JSON-RPC 2.0 over Shared Memory
Shared Memory Segment: narad_shm_vega
Message Format: JSON-RPC 2.0 with Base64-encoded binary payloads

Vega Operations:
  VEGA_COMPUTE_SUBMIT       -> tunnel.stream("vega-compute", job_payload)
  VEGA_RESULT_STREAM        -> stream callback to Vega for results
  VEGA_DATA_QUERY           -> route.request("data-service", query)
  VEGA_MODEL_LOAD           -> route.request("model-registry", model_request)

Data Translation:
  Vega uses Apache Arrow for tabular data
  Connector converts Arrow RecordBatch -> Protobuf repeated messages
  Supports columnar projection to minimize data transfer
```

### TalkOffice Connector

```
Communication Protocol: HTTP REST API over Named Pipe
Pipe Name: \\.\pipe\TalkOfficeAPI
Message Format: HTTP/1.1-like over pipe (method, path, headers, body)

TalkOffice Integration Points:
  DOCUMENT_GENERATE         -> route.request("document-service", template+data)
  WORKFLOW_TRIGGER          -> route.request("workflow-engine", trigger_event)
  NOTIFICATION_SEND         -> route.request("notification-service", notification)
  DATA_SYNC                 -> tunnel.stream("office-sync", sync_batch)

Data Translation:
  TalkOffice uses XML for document templates
  Connector handles XML <-> JSON transformation
  Binary attachments (PDF, DOCX) passed as bytes with content-type headers
```

---

## Deliverables

### Backend Deliverables
1. **EXE Connector Framework Core** - Plugin-based connector registry with adapter lifecycle management
2. **IPC Abstraction Layer** - Common IPC interface with transport negotiation
3. **Named Pipe Adapter** - Full Windows Named Pipe server + client DLL
4. **Shared Memory Adapter** - Lock-free SPSC ring buffer + client DLL
5. **Process Monitoring System** - Health monitoring, crash detection, auto-restart with backoff
6. **TalkDelta Connector Adapter** - Protocol handler, command mapping, data translation
7. **Vega Connector Adapter** - JSON-RPC handler, Arrow-to-Protobuf conversion, job management
8. **TalkOffice Connector Adapter** - REST-over-pipe handler, XML/JSON translation, workflow triggers
9. **EXE Integration Client Libraries** - narad_pipe_client.dll, narad_shm_client.dll for EXE developers
10. **Connector Configuration Schema** - JSON Schema for each connector type

### Frontend Deliverables
1. **Connector Management Dashboard** - Registry of active connectors with status, health, throughput
2. **TalkDelta Configuration Panel** - Pipe settings, command mapping table, data format config
3. **Vega Configuration Panel** - Query template editor, job monitor, result viewer
4. **TalkOffice Configuration Panel** - Workflow mapping, document type registry, sync scheduler
5. **IPC Monitor** - Real-time Named Pipe and Shared Memory throughput, latency, error graphs
6. **Process Monitor Dashboard** - EXE health grid, resource usage charts, restart history timeline

### Documentation
1. EXE Connector Framework Developer Guide
2. Named Pipe Adapter Integration Guide (for EXE developers)
3. Shared Memory Adapter Integration Guide (for EXE developers)
4. TalkDelta/Vega/TalkOffice Connector Configuration Guides

---

## Exit Criteria Checklist

- [ ] **EXC-C1**: EXE Connector Framework loads, initializes, starts, stops, and unloads connector modules without leaks
- [ ] **EXC-C2**: Named Pipe adapter achieves >100 MB/s throughput with <1ms latency on localhost
- [ ] **EXC-C3**: Named Pipe adapter handles 4 concurrent client connections correctly
- [ ] **EXC-C4**: Shared Memory adapter achieves >500 MB/s throughput with <100us latency
- [ ] **EXC-C5**: Shared Memory ring buffer correctly handles full/empty edge cases without data loss
- [ ] **EXC-C6**: Process Monitoring detects process crash within 1 second and triggers restart
- [ ] **EXC-C7**: Auto-restart respects exponential backoff and max restart limits
- [ ] **EXC-C8**: TalkDelta connector correctly translates all 4 command types (MDS, Order, Position, Risk)
- [ ] **EXC-C9**: Vega connector correctly handles compute submission, result streaming, and job lifecycle
- [ ] **EXC-C10**: TalkOffice connector correctly triggers workflows, syncs documents, and sends notifications
- [ ] **EXC-C11**: All data translations are lossless (round-trip verification for all types)
- [ ] **EXC-C12**: Integration tests pass with >85% code coverage on all connector types
- [ ] **EXC-C13**: IPC adapters handle abrupt client disconnection without resource leaks or crashes
- [ ] **EXC-C14**: Client DLLs (pipe + shm) compile and link correctly with MSVC 2022+ and MinGW

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer (Windows)** | 2 | Backend-1 (Named Pipe, TalkDelta, TalkOffice, Process Monitor), Backend-2 (Shared Memory, Vega, IPC Layer) | IPC adapters, application connectors |
| **Backend Lead** | 1 (shared) | Backend Lead | Architecture, protocol research for all 3 apps |
| **Frontend Developer** | 1 | Frontend-1 | Configuration UIs, monitoring dashboards |
| **QA Engineer** | 1 | QA-1 | Integration tests, IPC performance benchmarks |
| **Total** | **4** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-091** | **Named Pipe security vulnerabilities** - Incorrect ACL configuration could allow unauthorized access | Medium | Critical | Use well-known SIDs (SYSTEM, Administrators) in ACL; validate caller process identity via GetNamedPipeClientProcessId; impersonate client for access checks; security audit by InfoSec team |
| **RSK-092** | **Shared Memory corruption** - Concurrent access bugs could cause data corruption in ring buffer | Medium | Critical | Extensive unit testing under high concurrency; stress test with 1M+ messages; formal verification of SPSC algorithm; AppVerifier + Application Verifier in CI |
| **RSK-093** | **TalkDelta protocol reverse-engineering gaps** - Undocumented protocol features may cause integration issues | High | High | Run protocol analyzer (API Monitor, WinDbg) against actual TalkDelta instance; iterative testing with real TalkDelta deployment; graceful handling of unknown message types; log unknown messages for later analysis |
| **RSK-094** | **Vega Arrow serialization overhead** - Large result sets may cause latency spikes during Arrow-to-Protobuf conversion | Medium | Medium | Implement zero-copy where possible; batch conversion; configurable chunk size for streaming; performance benchmark with 1M+ row datasets |
| **RSK-095** | **EXE application version compatibility** - Connectors may break when target EXEs are updated | Medium | Medium | Version detection during handshake; protocol version negotiation; feature capability discovery; graceful degradation for unknown features; automated compatibility test suite |
| **RSK-096** | **Windows-specific development constraints** - Team predominantly Linux-based; Windows IPC APIs require specific expertise | Medium | Medium | Pair Windows-experienced developers with others; comprehensive Windows IPC reference docs; use WinDbg for debugging; Docker Windows containers for CI testing |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning; EXC-001 Architecture design; IPC abstraction layer design; review target EXE application documentation; set up Windows development VMs | Architecture document; IPC abstraction interface spec |
| **Day 2** | Tue | Core Framework & IPC Layer | EXC-002 Connector Framework core (registry, lifecycle, config); EXC-003 IPC Abstraction Layer (interface, framing protocol); client DLL project scaffolding | Framework loading/unloading adapter modules; IPC interface defined |
| **Day 3** | Wed | Named Pipe Adapter | EXC-004 Named Pipe server implementation (async I/O, ACL, multi-client); begin EXC-005 Pipe client DLL; test with simple EXE stub | Pipe server accepting connections; messages flowing |
| **Day 4** | Thu | Shared Memory Adapter | EXC-006 Shared Memory adapter (ring buffer, events, lock-free SPSC); EXC-007 SHM client DLL; EXC-008 Process Monitoring system | Ring buffer functional; SHM client sending messages; Process monitor detecting crashes |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; IPC performance benchmarks; process monitoring integration with IPC; client DLL delivery; bug fixing | Mid-sprint demo: EXE stub app communicating via both Pipe and SHM; process monitor restarting crashed stub |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | TalkDelta Protocol Research & Connector | EXC-009 TalkDelta protocol research; EXC-010 TalkDelta Connector Adapter (protocol handler, command mapping, data translation); EXC-011 TalkDelta config UI | TalkDelta adapter functional with simulated TalkDelta endpoint |
| **Day 7** | Tue | Vega Protocol Research & Connector | EXC-012 Vega protocol research; EXC-013 Vega Connector Adapter (JSON-RPC, Arrow conversion, job management); EXC-014 Vega config UI | Vega adapter functional with simulated Vega endpoint |
| **Day 8** | Wed | TalkOffice Protocol Research & Connector | EXC-015 TalkOffice protocol research; EXC-016 TalkOffice Connector Adapter (REST-over-pipe, XML/JSON, workflow); EXC-017 TalkOffice config UI | TalkOffice adapter functional with simulated TalkOffice endpoint |
| **Day 9** | Thu | Integration & Performance Testing | EXC-018 Integration tests; IPC performance benchmarks; end-to-end test with all 3 connectors; data translation lossless verification; bug fixing | Integration tests passing; Performance within targets |
| **Day 10** | Fri | Sprint Review & Retrospective | Final test results; sprint demo (all 3 connectors); retro; backlog grooming for Sprint 20 | Sprint demo video; Test report; Performance benchmark report; Retro notes; Sprint 20 readiness |

---

## Notes

1. **Windows API Dependencies**: All IPC adapters use native Windows API (Win32). No third-party IPC libraries are allowed for Named Pipes and Shared Memory to ensure maximum performance and compatibility. The following Win32 APIs are core:
   - `CreateNamedPipe`, `ConnectNamedPipe`, `ReadFile`, `WriteFile` (overlapped)
   - `CreateFileMapping`, `MapViewOfFile`, `OpenFileMapping`
   - `CreateEvent`, `SetEvent`, `WaitForSingleObject`
   - `OpenProcess`, `GetExitCodeProcess`, `GetProcessTimes`

2. **Security Descriptor for Named Pipes**: The security descriptor must restrict access to SYSTEM and Administrators. For services running under specific accounts, the ACL should include that service account SID. The SDDL string format is used for readability:
   ```
   D:(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;S-1-5-...)
   GA = Generic All, GR = Generic Read, GW = Generic Write
   SY = SYSTEM, BA = Built-in Administrators
   ```

3. **Shared Memory Lifecycle**: Shared memory segments are created by the Narad agent (first process to connect). If the agent restarts, it re-creates the segment. EXE clients detect segment invalidity via magic number check and re-connect. Segment names include the process ID for uniqueness when multiple instances of the same EXE run concurrently.

4. **Message Size Limits**: 
   - Named Pipe: Max 64KB per message (configurable up to 1MB)
   - Shared Memory: Max 4080 bytes per slot (4KB slot - 16B header)
   - Larger messages: Chunked across multiple slots/frames with continuation flag

5. **Client DLL Distribution**: The client DLLs (`narad_pipe_client.dll`, `narad_shm_client.dll`) are distributed with the Narad agent installer. EXE developers copy these DLLs into their application directory and link against the provided import libraries. Headers are C-compatible (extern "C") for broad language support.

6. **TalkDelta Integration Notes**:
   - TalkDelta uses a proprietary binary protocol; integration is done via protocol emulation
   - Market data subscription requires symbol universe configuration
   - Order injection requires order ID generation and FIX tag mapping
   - Position queries return in TalkDelta's fixed-width decimal format
   - Risk checks are synchronous (blocking) and must complete within 100ms

7. **Vega Integration Notes**:
   - Vega provides a JSON-RPC 2.0 API; connector acts as a bridge
   - Compute jobs can be long-running (minutes to hours); connector manages lifecycle
   - Result streaming uses chunked transfer for large datasets
   - Connector supports model metadata queries for model registry integration
   - Vega's Arrow format is mapped to Narad's Protobuf schemas with type mapping

8. **TalkOffice Integration Notes**:
   - TalkOffice's REST API is accessible only via its Named Pipe interface (not TCP)
   - Document generation uses template IDs; connector maintains template registry
   - Workflow triggers include: document_approved, document_rejected, review_requested
   - Data sync is bidirectional: TalkOffice -> Narad (document updates) and Narad -> TalkOffice (external data)
   - Notification delivery uses TalkOffice's internal notification system

9. **Pre-Sprint 20 Preparation**: Sprint 20 (Engine Connector Framework) follows a similar pattern but for Linux service-based engines (systemd). Lessons learned from EXE connector IPC patterns (message framing, health monitoring, data translation) should be documented and shared.

10. **Performance Targets**:
    | Metric | Named Pipe | Shared Memory | Target |
    |--------|-----------|---------------|--------|
    | Throughput (64B msg) | 50,000 msg/s | 500,000 msg/s | Minimum |
    | Throughput (4KB msg) | 25,000 msg/s | 100,000 msg/s | Minimum |
    | Latency (P50) | <500us | <50us | Maximum |
    | Latency (P99) | <2ms | <200us | Maximum |
    | CPU overhead | <5% | <2% | Maximum |

11. **Definition of Done**:
    - IPC adapters pass stress tests (1 million messages, zero corruption)
    - Client DLLs compile and link with MSVC 2022, MSVC 2025, MinGW-w64
    - Process monitor correctly identifies and restarts crashed EXEs within 1s
    - All 3 application connectors pass integration tests against simulated endpoints
    - Data translation verified lossless (round-trip test for all data types)
    - Security review completed for IPC ACLs and process identity verification
    - Performance benchmarks meet all targets
    - Documentation complete for all 3 connector types
