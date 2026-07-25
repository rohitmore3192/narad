# Sprint 13: Connection Registry

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 13 |
| **Phase** | Phase 3 - Service & Connection Management |
| **Name** | Connection Registry |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~88 hours |
| **Start Date** | Week 5, Day 1 |
| **End Date** | Week 6, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Connection Entity Model** - Design and implement the connection data model representing logical communication links between Narad-managed software and service entities across the mesh.
2. **Connection Wizard** - Build a multi-step connection creation wizard guiding users through source selection, destination selection, protocol configuration, authentication setup, and validation.
3. **Protocol Configuration Engine** - Implement protocol-specific configuration generators for TCP, HTTP/HTTPS, gRPC, WebSocket, UDP, Named Pipes, Shared Memory, and FIX protocol connections.
4. **Connection Templates** - Develop reusable connection templates (pre-configured protocol stacks, auth profiles, timeout/retry defaults) for common connection patterns.
5. **Connection Validation** - Build automated connection testing framework that validates reachability, authentication, and protocol handshake before registration.
6. **Connection Topology View** - Deliver an interactive topology visualization showing all connections as edges between service/software nodes in the Narad mesh.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Software Registry (Software Entities) | Sprint 11 | In Progress | Critical - Source/destination entities |
| Service Registry (Service Entities) | Sprint 12 | In Progress | Critical - Service endpoints as targets |
| Node Agent Framework | Sprint 10 | Complete | High - Connection probes from agents |
| Agent Communication Protocol | Sprint 10 | Complete | Medium - Connection test transport |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Wizard component, topology view |

---

## Tasks

### Week 1 - Data Model, Wizard & Protocol Config

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **CNR-001** | Design Connection Registry data model - Connection entity, Protocol enum, AuthProfile, ConnectionState, LinkType | Architecture | 6h | Backend Lead | Sprint 11, Sprint 12 |
| **CNR-002** | Implement Connection Registry CRUD API with validation rules, state machine transitions, and bulk endpoints | Development | 8h | Backend-1 | CNR-001 |
| **CNR-003** | Build multi-step Connection Wizard backend - stateful wizard session, step validation, preview generation | Development | 8h | Backend-2 | CNR-002 |
| **CNR-004** | Implement Protocol Configuration Engine - pluggable protocol config generators for TCP, HTTP, HTTPS, gRPC, WebSocket, UDP | Development | 10h | Backend-1 | CNR-002 |
| **CNR-005** | Add advanced protocol support - Named Pipes (Windows), Shared Memory (Windows/Linux), FIX protocol (4.2, 4.4, 5.0), raw binary | Development | 6h | Backend-1 | CNR-004 |
| **CNR-006** | Build Connection Wizard UI - Step 1: Source selection, Step 2: Destination selection, Step 3: Protocol config, Step 4: Auth, Step 5: Review & Create | Development | 10h | Frontend-1, Frontend-2 | CNR-003 |
| **CNR-007** | Implement protocol-specific configuration forms - dynamic form fields based on selected protocol type, validation rules per protocol | Development | 6h | Frontend-1 | CNR-004 |
| **CNR-008** | Build connection list view with filtering, sorting, status indicators, and quick actions (test, edit, delete, clone) | Development | 6h | Frontend-2 | CNR-002 |

**Week 1 Total: 60 hours**

### Week 2 - Templates, Validation & Topology

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **CNR-009** | Design Connection Template schema - template metadata, default config, parameterized fields, supported protocol list | Architecture | 4h | Backend Lead | CNR-004 |
| **CNR-010** | Implement Connection Template engine - CRUD for templates, parameter substitution, template instantiation to connection | Development | 8h | Backend-2 | CNR-009 |
| **CNR-011** | Pre-build standard connection templates library - Default REST Client, gRPC Service Client, Database Connection, Redis Cache, FIX Session, WebSocket Client | Development | 6h | Backend-2 | CNR-010 |
| **CNR-012** | Implement Connection Validation Engine - multi-level validation (DNS resolution, TCP connect, TLS handshake, protocol-level probe, auth test) | Development | 10h | Backend-1 | CNR-004 |
| **CNR-013** | Build validation result UI - step-by-step validation results with pass/fail/warning, error details, retry button | Development | 6h | Frontend-1 | CNR-012 |
| **CNR-014** | Develop Connection Topology data engine - build graph from connections + services + software entities | Development | 6h | Backend-1 | CNR-002, Sprint 12 (SVR-015) |
| **CNR-015** | Build Connection Topology visualization - interactive graph with connection edges, protocol labels, health overlays, traffic volume indicators | Development | 10h | Frontend-2 | CNR-014 |
| **CNR-016** | Implement connection import/export - YAML/JSON format, connection bundle export for migration, validation on import | Development | 6h | Backend-2 | CNR-010 |
| **CNR-017** | Create Connection Registry integration tests - wizard flow, protocol config variations, template instantiation, validation accuracy | Testing | 10h | QA-1 | CNR-015, CNR-016 |

**Week 2 Total: 66 hours**
**Sprint Total: ~126 hours**

---

## Deliverables

### Backend Deliverables
1. **Connection Registry REST API** - Full CRUD with state machine transitions, validation endpoints, bulk operations at `/api/v1/connections`
2. **Connection Wizard Engine** - Stateful multi-step wizard backend with session management
3. **Protocol Configuration Engine** - Pluggable generators supporting 9+ protocols
4. **Connection Template Engine** - Template CRUD, parameter substitution, instantiation
5. **Standard Template Library** - 6+ pre-built connection templates for common patterns
6. **Connection Validation Engine** - Multi-level validation pipeline (DNS, TCP, TLS, protocol, auth)
7. **Connection Topology Engine** - Graph builder merging connections, services, and software entities
8. **Connection Import/Export Service** - YAML/JSON serialization with validation
9. **Database Migrations** - Connection tables, templates, validation results, topology snapshot

### Frontend Deliverables
1. **Connection Wizard** - 5-step guided creation flow:
   - Step 1: Source selector (search/browse software & service entities)
   - Step 2: Destination selector (search/browse filtered by protocol compatibility)
   - Step 3: Protocol configuration (dynamic form per protocol type)
   - Step 4: Authentication setup (certificate, API key, basic auth, OAuth2, mTLS)
   - Step 5: Review summary and create
2. **Protocol Configuration Forms** - Dynamic forms with:
   - TCP: Host, port, TLS toggle, keep-alive settings
   - HTTP/HTTPS: Base URL, headers, proxy, certificate pinning
   - gRPC: Service reflection URL, deadline, max message size
   - WebSocket: URL, sub-protocols, ping interval, reconnect strategy
   - FIX: SenderCompID, TargetCompID, BeginString, HeartBtInt
3. **Connection List View** - Sortable grid with status badges, protocol icons, health indicators
4. **Template Management UI** - Template library browser, template editor with parameter editor
5. **Validation Results Panel** - Step-by-step validation output with pass/fail/warning status
6. **Connection Topology Visualization** - Interactive graph with edge styles per protocol, health overlays

### Documentation
1. Connection Registry API Specification (OpenAPI 3.0)
2. Connection Wizard User Guide
3. Protocol Configuration Reference (all 9+ protocols)
4. Connection Template Authoring Guide

---

## Exit Criteria Checklist

- [ ] **CNR-C1**: Connection Wizard successfully creates connections between any combination of source/destination entity types
- [ ] **CNR-C2**: Protocol Configuration Engine generates correct config for all 9+ supported protocols
- [ ] **CNR-C3**: Connection Template Engine correctly handles parameter substitution and instantiation
- [ ] **CNR-C4**: Connection Validation Engine passes through all 5 validation levels successfully
- [ ] **CNR-C5**: Validation correctly identifies unreachable hosts, wrong ports, failed TLS handshakes, and auth errors
- [ ] **CNR-C6**: Connection Topology View renders all connection edges correctly between service/software nodes
- [ ] **CNR-C7**: Import/Export produces valid, round-trippable YAML/JSON connection bundles
- [ ] **CNR-C8**: Wizard UI completes flow in <60 seconds for a typical connection (no unnecessary delays)
- [ ] **CNR-C9**: Integration tests pass with >90% code coverage on validation engine and protocol config engine
- [ ] **CNR-C10**: All API endpoints documented and validated with OpenAPI linter
- [ ] **CNR-C11**: No P0/P1 bugs at sprint close
- [ ] **CNR-C12**: Connection Wizard meets WCAG 2.1 AA for keyboard navigation through all steps

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Frontend Developer** | 2 | Frontend-1 (Wizard, Forms), Frontend-2 (List, Topology) | UI components, wizard, topology visualization |
| **Backend Developer** | 2 | Backend-1 (API, Protocol Engine, Validation), Backend-2 (Wizard Engine, Templates, Import/Export) | Backend services, engines, templates |
| **QA Engineer** | 1 | QA-1 | Integration tests, wizard flow testing, protocol validation |
| **Total** | **5** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-031** | **Protocol configuration complexity** - Each protocol has unique config fields; UI form generation must be flexible enough | High | High | Use schema-driven form generation; protocol config defined as JSON Schema; UI renders dynamically; add new protocols without code changes |
| **RSK-032** | **Connection validation false positives/negatives** - Firewall rules, transient network issues may cause inaccurate validation results | High | Medium | Implement retry with exponential backoff; report confidence level; distinguish "definitely failed" vs "possibly failed"; agent-based probing from nearest node |
| **RSK-033** | **Wizard session state loss** - Long-running wizard sessions may timeout or lose state | Medium | Medium | Auto-save wizard state to local storage; resume capability; draft connections saved; session heartbeat |
| **RSK-034** | **Cross-sprint entity resolution** - Software (Sprint 11) and Service (Sprint 12) entity APIs may have interface drift | Medium | High | Define integration contract in Sprint 11/12; versioned API endpoints; adapter layer in Connection Registry |
| **RSK-035** | **Topology view performance** - Combined software + service + connection graph may have 1000+ nodes/edges | Medium | Medium | Progressive rendering; visibility culling; level-of-detail based on zoom; WebGL for large graphs (>500 nodes) |
| **RSK-036** | **Template versioning conflicts** - Templates updated while connections reference older versions | Low | Medium | Immutable template versions; connection tracks template ID + version; upgrade prompt on template change |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Data Model | Sprint planning; Sprint 11/12 integration review; CNR-001 data model design; connection state machine workshop | Connection entity ERD; state machine diagram approved |
| **Day 2** | Tue | Core API & Wizard Backend | CNR-002 CRUD API; CNR-003 Wizard engine session management; Frontend team prototypes wizard step components | API skeleton running; Wizard engine state machine coded |
| **Day 3** | Wed | Protocol Config Engine | CNR-004 Protocol config generators (TCP, HTTP, gRPC, WebSocket, UDP); CNR-007 dynamic protocol forms UI | 5 base protocol configs generated; Dynamic form renders protocol fields |
| **Day 4** | Thu | Advanced Protocols & Wizard UI | CNR-005 Named Pipes, Shared Memory, FIX, raw binary; CNR-006 Wizard UI Steps 1-3; CNR-008 Connection list view | 9 protocols supported; Wizard Steps 1-3 functional |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; wizard Steps 4-5 completion; end-to-end wizard flow test; bug fixing | Mid-sprint demo: complete wizard flow creating connections |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Connection Templates | CNR-009 Template schema design; CNR-010 Template engine; CNR-011 Standard template library | Template engine functional; 6 standard templates created |
| **Day 7** | Tue | Connection Validation | CNR-012 Validation engine (5-level pipeline); CNR-013 Validation results UI; test against staged test endpoints | Validation engine passes all 5 levels against test endpoints |
| **Day 8** | Wed | Topology Engine & Visualization | CNR-014 Topology data engine; CNR-015 Topology visualization begins; integration with Sprint 12 dependency graph | Topology data computed; Graph rendering 100+ nodes/edges |
| **Day 9** | Thu | Import/Export & Polish | CNR-016 Import/export service; CNR-015 Topology visualization complete; end-to-end testing; bug fixing | Topology fully functional; Import/export round-trip validated |
| **Day 10** | Fri | Sprint Review & Retrospective | CNR-017 Integration tests; final demo preparation; retro; backlog grooming for Sprint 14 | Sprint demo; test report; retro notes; Sprint 14 readiness |

---

## Notes

1. **Connection vs Tunnel Distinction**: A Connection represents a logical communication link definition (metadata, config, auth). The actual transport is implemented in Sprint 14 (Tunnel Engine). Connections registered here will be used as configuration inputs for tunnel establishment.

2. **Connection State Machine**:
   ```
   Draft -> Configured -> Validating -> Validated (or Failed)
   Validated -> Active (tunnel established by Sprint 14)
   Active -> Inactive (tunnel disconnect) -> Active (reconnect)
   Any -> Archived (soft delete)
   Any -> Error (permanent failure)
   ```

3. **Protocol Configuration Schema**: Each protocol config is defined as a JSON Schema document. The protocol engine reads the schema and generates a typed configuration object. Example for HTTPS:
   ```json
   {
     "protocol": "https",
     "host": "api.example.com",
     "port": 443,
     "tls": { "enabled": true, "minVersion": "TLS1.2", "certificatePinning": false },
     "basePath": "/v1",
     "headers": { "Content-Type": "application/json" },
     "timeout": { "connect": 5000, "read": 30000 },
     "retry": { "maxAttempts": 3, "backoff": "exponential" }
   }
   ```

4. **Connection Validation Pipeline**: Each level is executed sequentially; failure at any level short-circuits (configurable):
   1. **DNS Resolution** - Resolve hostname to IP(s); detect IPv4/IPv6
   2. **TCP Connectivity** - SYN to port; measure RTT
   3. **TLS Handshake** - If TLS enabled; verify certificate chain; check expiry
   4. **Protocol-Level Probe** - Protocol-specific health check (HTTP GET /health, gRPC HealthCheck, WebSocket ping)
   5. **Authentication Test** - Verify credentials; test auth endpoint; check token validity

5. **FIX Protocol Specifics**:
   - Support FIX versions 4.0, 4.1, 4.2, 4.3, 4.4, 5.0, 5.0 SP1, 5.0 SP2
   - Session-level config: SenderCompID, TargetCompID, HeartBtInt, ResetSeqNumFlag
   - Transport: TCP with optional SSL
   - Validation: Logon message exchange, sequence number negotiation

6. **Named Pipes & Shared Memory**: These IPC mechanisms are critical for EXE connectors (Sprint 19). Named Pipes configuration includes pipe name, security descriptor, and message mode. Shared Memory config includes segment name, size, and synchronization primitive (mutex/semaphore).

7. **Template Parameterization**: Templates use `${parameterName}` syntax for substitution. Required parameters are validated at instantiation time. Optional parameters use default values from the template definition.

8. **Connection Security Classification**: Each connection must be tagged with a sensitivity level:
   - **Public** - No auth, external network
   - **Internal** - Basic auth, internal network
   - **Confidential** - mTLS, internal network, encrypted payload
   - **Restricted** - mTLS + additional encryption, air-gapped or dedicated network

9. **Pre-Sprint 14 Preparation**: Sprint 14 (Tunnel Engine) will consume Connection Registry entries to establish Narad-to-Narad tunnels. The Connection entity must expose a `tunnelConfig` sub-object containing all parameters needed for tunnel establishment: remote node ID, encryption preferences, compression settings, multiplexing config.

10. **Integration Test Scenarios**:
    | Scenario | Source | Destination | Protocol | Validation |
    |----------|--------|-------------|----------|------------|
    | REST API connection | Narad Node A | Sprint 12 REST API Service | HTTPS | Full 5-level pass |
    | Database connection | Narad Node B | Sprint 12 PostgreSQL Service | TCP+TLS | DNS+TCP+TLS pass; Protocol DB-specific |
    | FIX session | OMS Engine | Exchange Gateway | FIX 4.4 | FIX logon exchange |
    | Named Pipe IPC | Windows App A | Windows Service B | Named Pipe | Pipe availability |
    | Cross-mesh tunnel | Narad Node A | Narad Node C | Narad Tunnel (Sprint 14 placeholder) | Pending tunnel |

11. **Definition of Done**:
    - Code reviewed by at least one peer
    - Unit tests passing (Jest + xUnit)
    - Integration tests passing for all protocol types
    - API documented with OpenAPI and verified
    - Connection wizard completes in <60 seconds for standard connections
    - All UI components pass axe-core accessibility scan
    - Connection templates produce valid, instantiable connections
    - Topology view renders without console errors for 200+ node graphs

---

## Technical Details

### Connection Wizard State Machine

```
WizardSession States:

  INITIALIZED -> SOURCE_SELECTED -> DESTINATION_SELECTED -> 
  PROTOCOL_CONFIGURED -> AUTH_CONFIGURED -> REVIEWED -> CREATED
  
  Any state -> ERROR (validation failure, timeout)
  Any state -> CANCELLED (user abort)
  REVIEWED -> PROTOCOL_CONFIGURED (back navigation)

WizardSession Data Model:
  {
    session_id: UUID,
    state: "source_selected",
    created_at: timestamp,
    expires_at: timestamp (20 minute TTL),
    data: {
      source: {
        entity_type: "software"|"service",
        entity_id: UUID,
        entity_name: string
      },
      destination: {
        entity_type: "software"|"service",
        entity_id: UUID,
        entity_name: string,
        compatible_protocols: [string]  // Populated based on source
      },
      protocol_config: {},  // Protocol-specific config object
      auth_config: {
        type: "none"|"basic"|"bearer"|"api_key"|"oauth2"|"mtls"|"certificate"|"kerberos",
        config: {}
      },
      preview: {
        connection_name: string,
        tags: [string],
        security_classification: "public"|"internal"|"confidential"|"restricted",
        notes: string
      }
    }
  }
```

### Protocol Configuration Details Per Protocol

```
TCP Raw:
  {
    host: string (required),
    port: integer (required, 1-65535),
    ip_version: "auto"|"ipv4"|"ipv6" (default: "auto"),
    keep_alive: boolean (default: true),
    keep_alive_interval_ms: integer (default: 30000),
    tcp_no_delay: boolean (default: true),  // Nagle's algorithm off
    receive_buffer_size_bytes: integer (default: 65536),
    send_buffer_size_bytes: integer (default: 65536),
    connection_timeout_ms: integer (default: 10000)
  }

HTTP/HTTPS:
  {
    url: string (required, starts with http:// or https://),
    method: "GET"|"POST"|"PUT"|"DELETE"|"PATCH"|"HEAD"|"OPTIONS" (default: "GET"),
    base_path: string (default: "/"),
    headers: { key: value } (default: {"Content-Type": "application/json"}),
    query_params: { key: value } (default: {}),
    tls: {
      enabled: boolean (default: true for https, false for http),
      verify_server_certificate: boolean (default: true),
      ca_certificate_path: string (optional),
      client_certificate_path: string (optional),
      client_key_path: string (optional),
      min_tls_version: "1.2"|"1.3" (default: "1.2"),
      sni_hostname: string (optional, defaults to URL host)
    },
    proxy: {
      enabled: boolean (default: false),
      url: string,
      auth: { username: string, password: string (encrypted) }
    },
    timeout: {
      connect_ms: integer (default: 5000),
      read_ms: integer (default: 30000),
      write_ms: integer (default: 30000)
    },
    retry: {
      enabled: boolean (default: true),
      max_attempts: integer (default: 3),
      backoff: "fixed"|"linear"|"exponential" (default: "exponential"),
      initial_backoff_ms: integer (default: 100),
      max_backoff_ms: integer (default: 5000),
      retry_on_status_codes: [integer] (default: [429, 502, 503, 504])
    },
    follow_redirects: boolean (default: true),
    max_redirects: integer (default: 5)
  }

gRPC:
  {
    host: string (required),
    port: integer (default: 50051),
    tls: { (same as HTTP TLS config) },
    service_name: string (optional, for health checking),
    reflection_enabled: boolean (default: true),
    deadline_ms: integer (default: 30000),
    max_message_size_bytes: integer (default: 4194304),  // 4MB
    compression: "none"|"gzip"|"deflate" (default: "none"),
    interceptors: {
      auth: boolean (default: false),
      logging: boolean (default: false),
      metrics: boolean (default: false)
    }
  }

WebSocket:
  {
    url: string (required, starts with ws:// or wss://),
    sub_protocols: [string] (default: []),
    headers: { key: value } (default: {}),
    tls: { (same as HTTP TLS config) },
    ping_interval_ms: integer (default: 30000),
    pong_timeout_ms: integer (default: 10000),
    reconnect: {
      enabled: boolean (default: true),
      max_attempts: integer (default: 10),
      backoff: "exponential" (default),
      initial_backoff_ms: integer (default: 500),
      max_backoff_ms: integer (default: 30000)
    },
    max_payload_size_bytes: integer (default: 1048576)  // 1MB
  }

FIX Protocol:
  {
    version: "FIX.4.0"|"FIX.4.1"|"FIX.4.2"|"FIX.4.3"|"FIX.4.4"|"FIX.5.0"|
             "FIX.5.0.SP1"|"FIX.5.0.SP2" (required),
    sender_comp_id: string (required, alphanumeric, max 32),
    target_comp_id: string (required, alphanumeric, max 32),
    host: string (required),
    port: integer (required),
    heartbeat_interval_seconds: integer (default: 30),
    ssl_enabled: boolean (default: false),
    ssl_config: { (same as HTTP TLS config) },
    reset_sequence_number: boolean (default: false),
    seq_num_in: integer (optional, for sequence recovery),
    seq_num_out: integer (optional, for sequence recovery),
    username: string (optional),
    password: string (optional, encrypted),
    custom_fields: { tag_number: value } (default: {})
  }

Named Pipe (Windows):
  {
    pipe_name: string (required, full path: \\.\pipe\{name}),
    message_mode: boolean (default: true),    // PIPE_TYPE_MESSAGE vs PIPE_TYPE_BYTE
    max_instances: integer (default: 4),
    timeout_ms: integer (default: 5000),
    buffer_size: integer (default: 65536),
    security_descriptor: string (optional, SDDL format),
    impersonation_level: "anonymous"|"identification"|"impersonation"|"delegation"
                        (default: "impersonation")
  }

Shared Memory:
  {
    segment_name: string (required, format: narad_shm_{name}),
    segment_size_bytes: integer (default: 1048576),  // 1MB
    direction: "bidirectional"|"unidirectional" (default: "bidirectional"),
    synchronization: {
      data_ready_event: string (default: "narad_shm_data_ready_{name}"),
      ack_ready_event: string (default: "narad_shm_ack_ready_{name}"),
      mutex_name: string (optional, for multi-producer)
    },
    ring_buffer_slots: integer (default: 16),
    slot_size_bytes: integer (default: 4096)
  }
```

### Connection Validation Engine Implementation

```
Validation Pipeline:

class ConnectionValidator:
  
  def validate(self, connection: Connection) -> ValidationResult:
    result = ValidationResult(connection_id=connection.id)
    
    try:
      # Level 1: DNS Resolution
      dns_result = self._validate_dns(connection)
      result.add_step("dns_resolution", dns_result)
      if not dns_result.passed and self.config.fail_fast:
        return result.finalize()
      
      # Level 2: TCP Connectivity
      tcp_result = self._validate_tcp(connection, dns_result.ip_addresses)
      result.add_step("tcp_connectivity", tcp_result)
      if not tcp_result.passed and self.config.fail_fast:
        return result.finalize()
      
      # Level 3: TLS Handshake (if applicable)
      if connection.config.tls_enabled:
        tls_result = self._validate_tls(connection, dns_result.ip_addresses)
        result.add_step("tls_handshake", tls_result)
        if not tls_result.passed and self.config.fail_fast:
          return result.finalize()
      
      # Level 4: Protocol-Level Probe
      protocol_result = self._validate_protocol(connection)
      result.add_step(f"protocol_{connection.protocol}", protocol_result)
      
      # Level 5: Authentication Test
      if connection.auth.type != "none":
        auth_result = self._validate_auth(connection)
        result.add_step("authentication", auth_result)
      
    except ValidationTimeoutError:
      result.status = "timeout"
    except Exception as e:
      result.status = "error"
      result.error = str(e)
    
    return result.finalize()

  def _validate_protocol(self, connection: Connection):
    protocol_validators = {
      "http": HTTPProtocolValidator(),
      "grpc": GRPCProtocolValidator(),
      "graphql": GraphQLProtocolValidator(),
      "websocket": WebSocketProtocolValidator(),
      "fix": FIXProtocolValidator(),
      "named_pipe": NamedPipeProtocolValidator(),
      "shared_memory": SharedMemoryProtocolValidator(),
      "tcp": RawTCPValidator(),
      "udp": UDPValidator()
    }
    validator = protocol_validators.get(connection.protocol)
    if not validator:
      return ValidationStepResult(status="warn", 
                                   message=f"No validator for protocol: {connection.protocol}")
    return validator.validate(connection)

class FIXProtocolValidator:
  def validate(self, connection):
    # 1. TCP connect to FIX endpoint
    sock = tcp_connect(connection.host, connection.port)
    
    # 2. Send Logon message
    logon = FIXMessage(
      msg_type="A",  # Logon
      fields={
        8: connection.config.version,
        49: connection.config.sender_comp_id,
        56: connection.config.target_comp_id,
        98: 0,  # EncryptMethod: None
        108: connection.config.heartbeat_interval_seconds,
        141: "Y"  # ResetSeqNumFlag
      }
    )
    sock.send(logon.encode())
    
    # 3. Wait for Logon response (timeout: 5s)
    response = sock.recv(timeout=5000)
    response_msg = FIXMessage.decode(response)
    
    # 4. Verify response
    if response_msg.msg_type == "A":
      # Extract sequence numbers, confirm connection
      return ValidationStepResult(
        status="pass",
        message="FIX Logon successful",
        details={
          "sender_seq_num": response_msg.fields.get(34),
          "target_seq_num": response_msg.fields.get(34),
          "heartbeat_interval": response_msg.fields.get(108)
        }
      )
    else:
      return ValidationStepResult(
        status="fail",
        message=f"FIX Logon rejected: {response_msg.fields.get(58, 'Unknown reason')}"
      )
```

### Connection Topology Visualization Details

```
Topology Rendering:

Node Types (inherited from Software & Service Registry):
  - Software Entity nodes: Rectangles with type-colored borders
  - Service Entity nodes: Rounded rectangles with type-color fill
  - Narad Node: Hexagon shape (special)

Edge Types (Connections):
  - TCP:           Blue solid line
  - HTTP/HTTPS:    Green solid line
  - gRPC:          Purple solid line
  - WebSocket:     Orange solid line
  - FIX:           Red solid line
  - Named Pipe:    Gray dashed line
  - Shared Memory: Gray dotted line
  - UDP:           Light blue dotted line

Edge Decorations:
  - Arrow at target end (direction indicator)
  - Midpoint label: Protocol abbreviation
  - Line thickness: Proportional to throughput (for active connections)
  - Health overlay: Green pulse (healthy), Yellow blink (degraded), Red X (down)

Interactive Features:
  - Hover: Show connection details tooltip (protocol, status, throughput, latency)
  - Click: Select connection, show detail panel
  - Double-click node: Focus view on node (1-hop neighborhood)
  - Drag nodes: Reposition (force simulation re-runs)
  - Mouse wheel: Zoom in/out (scale 0.1x to 5x)
  - Pinch-to-zoom: Touch devices
  - Marquee select: Drag to select multiple nodes
  - Context menu: Right-click for quick actions (edit, delete, test, clone)

Layout: Force-directed with directional bias
  - forceLink.distance(150) for non-clustered, 80 for same-cluster
  - forceManyBody.strength(-400) 
  - Cluster separation: forceX/forceY per entity type
```

### Connection Template Standard Library

```
Pre-Built Templates:

1. "Default REST API Client"
   Protocol: HTTPS
   Config: port=443, tls=enabled, timeout=30s, retry=3, headers=JSON
   Auth: none (configurable to Bearer)
   Use case: Generic REST API connection

2. "gRPC Service Client"
   Protocol: gRPC
   Config: port=50051, tls=enabled, deadline=30s, compression=gzip
   Auth: mTLS
   Use case: Microservice gRPC communication

3. "PostgreSQL Database Connection"
   Protocol: TCP
   Config: port=5432, tls=enabled (verify-full), keep_alive=true
   Auth: password (scram-sha-256)
   Use case: Direct database access (discouraged; prefer API gateway)

4. "Redis Cache Connection"
   Protocol: TCP
   Config: port=6379, tls=enabled, keep_alive=true, tcp_no_delay=true
   Auth: password
   Use case: Redis cache/cluster connection

5. "FIX Session (Initiator)"
   Protocol: FIX
   Config: FIX.4.4, heartbeat=30s, reset_seq_num=no
   Auth: none (FIX session-level auth via SenderCompID/TargetCompID)
   Use case: FIX order routing to broker/exchange

6. "WebSocket Client"
   Protocol: WebSocket
   Config: tls=enabled, ping=30s, reconnect=enabled, sub_protocols=[]
   Auth: Bearer token (sent as header)
   Use case: Real-time data streaming

7. "Named Pipe IPC"
   Protocol: Named Pipe
   Config: message_mode=true, max_instances=1, impersonation_level=impersonation
   Auth: none
   Use case: Windows EXE to Narad agent communication

8. "Shared Memory IPC"
   Protocol: Shared Memory
   Config: direction=bidirectional, slots=16, slot_size=4KB
   Auth: none
   Use case: Low-latency EXE to Narad agent communication
```
