# Sprint 18: Narad Bridge SDK

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 18 |
| **Phase** | Phase 5 - SDKs & Integration |
| **Name** | Narad Bridge SDK |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~120 hours (6 languages) |
| **Start Date** | Week 15, Day 1 |
| **End Date** | Week 16, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Cross-Language SDK Suite** - Design and deliver Narad Bridge SDKs in 6 programming languages: C++, .NET (C#), Java, Python, Node.js (TypeScript), and Go, enabling developers to integrate applications with the Narad mesh.
2. **Unified API Surface** - Define and implement a consistent, idiomatic API surface across all 6 SDKs covering connection management, service discovery, routing, tunneling, and health monitoring.
3. **Native Performance** - Ensure each SDK leverages language-idiomatic patterns, native async I/O, and minimal overhead for high-performance use cases.
4. **Comprehensive Documentation** - Deliver API reference docs, getting-started guides, and code samples in all 6 languages.
5. **Integration Testing Framework** - Build a cross-SDK integration test harness that validates interoperability between different language SDKs.
6. **Package Distribution** - Publish SDKs to their respective package registries (NuGet, Maven Central, PyPI, npm, Go modules, Conan/vcpkg).

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Tunnel Engine | Sprint 14 | In Progress | Critical - SDKs consume tunnel for mesh communication |
| Service Discovery | Sprint 16 | In Progress | Critical - SDK clients use discovery for resolution |
| Routing Engine | Sprint 17 | In Progress | Critical - SDKs embed routing client |
| Node Agent Framework | Sprint 10 | Complete | High - SDKs integrate with agent |
| Service Registry | Sprint 12 | In Progress | Medium - SDK exposes service metadata |
| Connection Registry | Sprint 13 | In Progress | Medium - SDK connection management |

---

## Tasks

### Week 1 - Core SDK Architecture & First 3 Languages

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SDK-001** | Design Narad Bridge SDK unified API surface - connection lifecycle, service discovery, request routing, tunnel management, health monitoring, error model | Architecture | 8h | Polyglot-1 (Lead) | Sprint 14, 16, 17 |
| **SDK-002** | Implement shared core library in Rust (narad-bridge-core) - FFI-compatible C ABI, protocol buffers, wire protocol, connection state machine, crypto primitives | Development | 12h | Polyglot-2 | SDK-001 |
| **SDK-003** | Implement C++ SDK (narad-bridge-cpp) - async I/O (ASIO), RAII wrappers, template-based config builders, CMake build system, header-only options | Development | 12h | Polyglot-1 | SDK-002 |
| **SDK-004** | Implement .NET SDK (Narad.Bridge) - async/await, IAsyncDisposable, IOptions<T> configuration, dependency injection extensions, NuGet packaging | Development | 12h | Polyglot-2 | SDK-002 |
| **SDK-005** | Implement Java SDK (narad-bridge-java) - CompletableFuture, try-with-resources, Builder pattern config, SLF4J logging, Maven/Gradle publishing | Development | 12h | Polyglot-1 | SDK-002 |
| **SDK-006** | Create SDK documentation framework - API doc generation (Doxygen, DocFX, Javadoc, Sphinx, TypeDoc, godoc), getting-started guides, sample apps | Documentation | 6h | Frontend-1 | SDK-001 |

**Week 1 Total: 62 hours**

### Week 2 - Remaining 3 Languages & Integration

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SDK-007** | Implement Python SDK (narad-bridge-py) - asyncio, context managers, dataclass config, type hints, PyPI packaging with wheels | Development | 12h | Polyglot-1 | SDK-002 |
| **SDK-008** | Implement Node.js SDK (@narad/bridge) - EventEmitter, Promise-based, TypeScript definitions, streaming support, npm publishing | Development | 12h | Polyglot-2 | SDK-002 |
| **SDK-009** | Implement Go SDK (narad-bridge-go) - goroutines, context.Context, functional options pattern, Go modules, pkg.go.dev publishing | Development | 12h | Polyglot-1, Polyglot-2 | SDK-002 |
| **SDK-010** | Build cross-SDK integration test harness - scenario-based tests (C++ client -> Java service, .NET -> Python, Go -> Node.js) | Testing | 10h | QA-1 | SDK-003..SDK-009 |
| **SDK-011** | Create language-specific sample applications (one per language) showcasing: register service, discover peer, route request, establish tunnel | Development | 10h | Polyglot-1 (3 apps), Polyglot-2 (3 apps) | SDK-003..SDK-009 |
| **SDK-012** | Publish SDKs to package registries - NuGet, Maven Central, PyPI, npm, Go proxy, Conan/vcpkg, GitHub Releases | Development | 6h | Polyglot-2 | SDK-004, SDK-005, SDK-007, SDK-008, SDK-009 |
| **SDK-013** | Create SDK Developer Portal - landing page, language selector, quickstart wizard, API reference browser, changelog | Development | 8h | Frontend-1 | SDK-006 |
| **SDK-014** | Conduct SDK usability testing - 3 external developers per language (18 total) complete getting-started in <30 minutes, report issues | Testing | 8h | QA-1 | SDK-011 |

**Week 2 Total: 78 hours**
**Sprint Total: ~140 hours**

---

## SDK API Surface Design

### Common Core API (All Languages)

```
NaradBridge SDK - Unified API Surface
=====================================

1. Client Initialization
   - new NaradClient(config) / NaradClient.create(config)
   - Config: node_id, agent_endpoint, tls_config, default_timeout

2. Connection Management
   - client.connect() -> Connection
   - connection.disconnect()
   - connection.onStateChange(callback)
   - Connection states: Disconnected, Connecting, Connected, Reconnecting, Failed

3. Service Discovery
   - client.discovery.register(serviceInfo) -> Registration
   - client.discovery.deregister(serviceId)
   - client.discovery.resolve(serviceName, requirements?) -> List<Endpoint>
   - client.discovery.watch(serviceName, callback) -> WatchSubscription
   - client.discovery.list(filter?) -> List<ServiceInfo>

4. Request Routing
   - client.route.request(serviceName, payload, options?) -> Response
   - client.route.streamRequest(serviceName, payload) -> Stream<Response>
   - client.route.requestTo(endpoint, payload) -> Response
   - Options: timeout, retry_policy, lb_strategy, headers, tracing_context

5. Tunnel Management
   - client.tunnel.create(targetNodeId, config?) -> Tunnel
   - tunnel.openStream(priority?) -> Stream
   - stream.send(data)
   - stream.onData(callback)
   - stream.close()
   - tunnel.close()

6. Health Monitoring
   - client.health.subscribe(nodeId?) -> HealthSubscription
   - client.health.getStatus(nodeId) -> HealthStatus
   - client.health.onStatusChange(callback)

7. Error Model
   - NaradException (base)
   - ConnectionException
   - DiscoveryException
   - RoutingException
   - TunnelException
   - TimeoutException
   - AuthenticationException

8. Observability
   - client.metrics.getCounters() -> Map<String, Counter>
   - client.tracing.startSpan(name) -> Span
   - client.logging.setLevel(level)
```

### Language-Specific Considerations

#### C++ (C++17/20)
```
- Header-only mode for easy integration
- ASIO-based async I/O (standalone or Boost)
- RAII: ~NaradClient() auto-disconnects
- Template config builders:
    auto client = NaradClient::Builder()
        .withNodeId("node-001")
        .withAgentEndpoint("localhost:9000")
        .withTls(cert_path, key_path)
        .build();
- Callback-based or coroutine (C++20) API:
    co_await client->connect();
- CMake + vcpkg/Conan package
- Requires: OpenSSL 1.1+, Protobuf 3.21+, ASIO 1.24+
```

#### .NET (C# 10+, .NET 6/7/8)
```
- Microsoft.Extensions.DependencyInjection:
    services.AddNaradBridge(options => { ... });
- IAsyncDisposable for cleanup
- IOptions<T> pattern for configuration
- Channel<T> for streaming
- NuGet package: Narad.Bridge
- Targets: net6.0, net7.0, net8.0
- Native AOT compatible (net8.0+)
```

#### Java (Java 11+, LTS versions)
```
- Builder pattern with validation:
    NaradClient client = NaradClient.builder()
        .nodeId("node-001")
        .agentEndpoint("localhost:9000")
        .build();
- CompletableFuture for async:
    CompletableFuture<Connection> future = client.connect();
- try-with-resources (AutoCloseable)
- SLF4J for logging
- Maven Central: com.narad:bridge:1.0.0
- Fat JAR option for embedded deployments
- GraalVM native image compatible
```

#### Python (3.9+)
```
- asyncio-based:
    async with NaradClient(config) as client:
        await client.connect()
        services = await client.discovery.resolve("oms-engine")
- Type hints throughout (PEP 561)
- Dataclass configuration:
    @dataclass
    class NaradConfig:
        node_id: str
        agent_endpoint: str = "localhost:9000"
- PyPI: pip install narad-bridge
- Wheels for Linux (manylinux), macOS, Windows
- Async generators for streaming
```

#### Node.js (TypeScript 5+, Node 18+)
```
- TypeScript first:
    import { NaradClient, NaradConfig } from '@narad/bridge';
    const client = new NaradClient({ nodeId: 'node-001' });
- Promise-based + EventEmitter for streams
- npm: @narad/bridge
- ESM + CommonJS dual package
- Works with Express, Fastify, NestJS
```

#### Go (1.21+)
```
- Context-based:
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    conn, err := client.Connect(ctx)
- Functional options pattern:
    client := narad.NewClient(
        narad.WithNodeID("node-001"),
        narad.WithAgentEndpoint("localhost:9000"),
    )
- Error wrapping with %w
- go modules: go get narad.io/bridge
```

---

## Deliverables

### SDK Deliverables (6 Languages)

| Language | Package Name | Registry | Deliverables |
|----------|-------------|----------|-------------|
| **C++** | `narad-bridge-cpp` | vcpkg / Conan / GitHub | Header-only + compiled lib, CMake config, examples, API docs |
| **.NET** | `Narad.Bridge` | NuGet | NuGet package, XML docs, DI extensions, sample project |
| **Java** | `narad-bridge-java` | Maven Central | JAR (thin + fat), Javadoc, Spring Boot starter, sample project |
| **Python** | `narad-bridge` | PyPI | Wheel (3 platforms), Sphinx docs, type stubs, sample project |
| **Node.js** | `@narad/bridge` | npm | npm package, TypeDoc, TypeScript defs, sample project |
| **Go** | `narad-bridge-go` | Go module proxy | Go module, godoc, sample project |

### Core Library
1. **narad-bridge-core** - Rust library with C FFI, providing shared protocol, crypto, and connection state management

### Documentation
1. Narad Bridge SDK Developer Guide (6 language variants)
2. API Reference (6 language variants, auto-generated)
3. Getting Started Guides (~10 minute quickstart per language)
4. Migration Guide (from direct agent API to SDK)
5. SDK Developer Portal (interactive language selector + quickstart)

### Integration & Testing
1. Cross-SDK Integration Test Harness - Verifies all 36 language pairs interoperate correctly
2. Sample Applications - 6 apps (1 per language) demonstrating full SDK usage
3. SDK Conformance Test Suite - Ensures all SDKs behave identically for common operations

---

## Exit Criteria Checklist

- [ ] **SDK-C1**: All 6 SDKs implement the unified API surface with <5% deviation from spec
- [ ] **SDK-C2**: C++ SDK compiles on Linux (GCC 12+, Clang 16+), macOS (Clang), Windows (MSVC 2022+)
- [ ] **SDK-C3**: .NET SDK passes on .NET 6, 7, 8 on Windows, Linux, macOS
- [ ] **SDK-C4**: Java SDK passes on JDK 11, 17, 21 on all platforms
- [ ] **SDK-C5**: Python SDK passes on CPython 3.9, 3.10, 3.11, 3.12 on all platforms
- [ ] **SDK-C6**: Node.js SDK passes on Node 18 LTS, 20 LTS, 21 on all platforms
- [ ] **SDK-C7**: Go SDK passes on Go 1.21, 1.22 on all platforms
- [ ] **SDK-C8**: Cross-SDK integration tests pass for all 36 language pairs
- [ ] **SDK-C9**: All 6 getting-started guides enable a new developer to complete integration in <30 minutes
- [ ] **SDK-C10**: SDK packages published to all 6 registries with correct metadata and signatures
- [ ] **SDK-C11**: API documentation generated and published with <2% broken links
- [ ] **SDK-C12**: Conformance tests pass with identical results across all 6 SDKs
- [ ] **SDK-C13**: Sample applications run successfully against a live Narad mesh
- [ ] **SDK-C14**: SDK memory footprint <50MB idle, <100MB under load (all languages)

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Polyglot Developer 1 (Lead)** | 1 | Polyglot-1 | Architecture, C++ SDK, Java SDK, Python SDK, Go SDK |
| **Polyglot Developer 2** | 1 | Polyglot-2 | Rust core, .NET SDK, Node.js SDK, Go SDK, Packaging |
| **Frontend Developer** | 1 | Frontend-1 | SDK documentation framework, Developer Portal |
| **QA Engineer** | 1 | QA-1 | Cross-SDK integration tests, usability testing, conformance suite |
| **Total** | **4** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-081** | **Polyglot skill gaps** - Developers may lack depth in some target languages | High | High | Pair less-experienced devs with language experts; allocate simpler SDKs first; use Rust core to minimize per-language complex logic; extensive code review; automated style linting per language |
| **RSK-082** | **FFI complexity for Rust core** - C ABI between Rust and 6 languages increases bug surface | Medium | Critical | Extensive FFI testing; memory safety validation (Valgrind, ASan); clear ownership semantics (caller vs callee frees); limit FFI surface to ~20 functions; use cbindgen for header generation |
| **RSK-083** | **Package registry delays** - Maven Central, PyPI, NuGet approval processes may delay publishing | Medium | Medium | Start publishing process early in Sprint (Day 8); have GitHub Releases as fallback; document manual install paths; pre-register package names in all registries |
| **RSK-084** | **Async model incompatibilities** - Each language has different async paradigms complicating unified behavior | Medium | Medium | Define behavior contracts, not implementation; conformance tests ensure identical outcomes; document language-specific async patterns explicitly; provide sync wrappers where async is complex |
| **RSK-085** | **Platform-specific build issues** - C++ compilation, native dependencies vary by OS | Medium | High | CI/CD matrix across all target platforms; Docker-based build environments; pre-built binaries for common platforms; clear build-from-source instructions |
| **RSK-086** | **Documentation drift** - SDKs evolve faster than documentation | Medium | Medium | Auto-generate API docs from code comments; doc generation in CI pipeline; documentation tests verify code samples compile/run; versioned docs per SDK release |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & API Design | Sprint planning; SDK-001 Unified API surface design workshop; review Sprint 14/16/17 interfaces; language idiom research per target language; FFI boundary design | Unified API spec v1.0; FFI header definition; Language idiom notes |
| **Day 2** | Tue | Rust Core & C++ SDK Start | SDK-002 Rust core library (C ABI, protocol, connection FSM, crypto); SDK-003 C++ SDK begins (build system, client init); SDK-006 Doc framework setup | Rust core with C ABI compiled; C++ CMake project building |
| **Day 3** | Wed | C++ SDK & .NET SDK | SDK-003 C++ SDK (connection, discovery, routing, tunnel); SDK-004 .NET SDK (DI, async, config); Rust FFI integration testing | C++ client connects to agent; .NET client discovers services |
| **Day 4** | Thu | Java SDK & C++/.NET Polish | SDK-005 Java SDK (CompletableFuture, builder, SLF4J); polish C++ and .NET SDKs based on conformance test feedback; SDK-006 Getting-started drafts for C++, .NET, Java | Java client routing requests; 3 SDKs passing basic conformance |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; C++/.NET/Java cross-SDK integration test (C++ -> Java, .NET -> C++); bug fixing; doc reviews | Mid-sprint demo: 3 SDKs interoperating with each other |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Python & Node.js SDKs | SDK-007 Python SDK (asyncio, context managers, type hints); SDK-008 Node.js SDK (TS, EventEmitter, npm) | Python and Node.js clients functional; 5 SDKs passing basic conformance |
| **Day 7** | Tue | Go SDK & Sample Apps | SDK-009 Go SDK (goroutines, context, options); SDK-011 Sample applications (3 apps); Cross-SDK integration expansion | Go SDK functional; 6 SDKs all passing basic conformance; Sample apps running |
| **Day 8** | Wed | Cross-SDK Testing & Packaging | SDK-010 Cross-SDK integration tests (all 36 pairs); SDK-012 Package publishing begins; SDK-011 Remaining 3 sample apps | Integration test matrix running; Packages submitted to registries |
| **Day 9** | Thu | Portal & Usability Testing | SDK-013 Developer Portal; SDK-014 Usability testing (18 external devs); fix issues from usability feedback; final sample app polish | Portal live; Usability feedback collected and addressed |
| **Day 10** | Fri | Sprint Review & Retrospective | Final integration test results; confirmed package publications; sprint demo (all 6 SDKs); retro; backlog grooming for Sprint 19 | Sprint demo video (all 6 SDKs); Test report; Published packages; Retro notes; Sprint 19 readiness |

---

## Notes

1. **Rust Core Strategy**: The shared core in Rust provides the protocol implementation, connection management, and cryptography. Each language SDK wraps this core via C FFI (Foreign Function Interface). This minimizes code duplication and ensures behavioral consistency. The FFI surface is deliberately small (~20 functions) to limit complexity:

   ```
   // Core FFI Functions (narad-bridge-core)
   narad_client_create(config_json) -> *NaradClient
   narad_client_destroy(*NaradClient)
   narad_client_connect(*NaradClient, callback) -> NaradError
   narad_client_disconnect(*NaradClient) -> NaradError
   narad_discovery_register(*NaradClient, service_json, callback)
   narad_discovery_resolve(*NaradClient, name, filter_json, callback)
   narad_route_request(*NaradClient, service, payload, options_json, callback)
   narad_tunnel_create(*NaradClient, target_node, config_json, callback)
   narad_stream_open(*Tunnel, priority) -> *Stream
   narad_stream_send(*Stream, data, len)
   narad_stream_on_data(*Stream, callback)
   narad_health_subscribe(*NaradClient, node_id, callback)
   narad_metrics_get(*NaradClient) -> json_string
   narad_error_message(NaradError) -> *const char
   narad_free_string(*const char)
   ```

2. **Language Idiom Mapping**: Each SDK must feel native to its language ecosystem. Key mappings:

   | Concept | C++ | .NET | Java | Python | Node.js | Go |
   |---------|-----|------|------|--------|---------|-----|
   | Async | ASIO/Coroutines | async/await | CompletableFuture | asyncio | Promise | goroutine |
   | Resource Cleanup | RAII/Destructor | IDisposable/IAsyncDisposable | AutoCloseable | context manager | finally/dispose | defer |
   | Config | Builder Template | IOptions<T> | Builder Pattern | Dataclass | Options Object | Functional Options |
   | Logging | spdlog | ILogger<T> | SLF4J | logging | console/winston | slog |
   | Error | std::expected / exceptions | Exception | Exception | Exception | Error/Rejection | error return |
   | Streaming | ASIO Stream | IAsyncEnumerable / Channel | Reactive Streams | AsyncGenerator | ReadableStream | channel |

3. **Package Distribution Strategy**:
   - **GitHub Releases**: All SDKs published as GitHub Releases with source + binaries
   - **C++**: vcpkg port + Conan recipe + CMake FetchContent
   - **.NET**: NuGet.org (manual push + CI auto-publish)
   - **Java**: Maven Central via Sonatype OSSRH (GPG signed)
   - **Python**: PyPI via Twine (PEP 517 build)
   - **Node.js**: npm registry (semantic-release)
   - **Go**: Module proxy (git tag triggers proxy ingestion)

4. **Versioning Strategy**: All 6 SDKs share the same semantic version (e.g., 1.0.0). The Rust core version is independent (e.g., core 1.0.0 can power SDK 1.0.0 and 1.1.0). SDK changelogs are unified in a single CHANGELOG.md with per-language sections.

5. **Conformance Test Suite**: The conformance suite defines a set of behavior contracts that all SDKs must satisfy. Tests are written in a language-agnostic YAML format and executed by a test harness that drives each SDK:

   ```yaml
   - test: connect_and_discover
     steps:
       - action: create_client
         config: { node_id: "test-001" }
       - action: connect
       - action: register_service
         service: { name: "test-service.production.testing", endpoints: [...] }
       - action: resolve
         name: "test-service.production.testing"
         assert:
           endpoints_count: 1
       - action: disconnect
   ```

6. **CI/CD Pipeline**: Each SDK has its own CI pipeline (GitHub Actions) that:
   - Builds on all target platforms (Linux, macOS, Windows)
   - Runs unit tests
   - Runs conformance tests against a live Narad mesh (Docker Compose)
   - Generates API docs
   - Publishes to package registry (on tag push)
   - Notifies Slack on failure

7. **Pre-Sprint 19 Preparation**: Sprint 19 (EXE Connector Framework) will use the C++ and .NET SDKs to build Windows EXE adapters. Sprint 20 (Engine Connector Framework) will use the Java and Python SDKs for Linux engine adapters. Ensure the SDKs are stable and well-documented before Sprint 19 starts.

8. **Backward Compatibility**: The SDK API surface is versioned with a stability guarantee:
   - Major version (1.x): Breaking changes allowed
   - Minor version (x.1): Additive changes only
   - Patch version (x.x.1): Bug fixes only
   - Deprecated APIs are marked and removed in the next major version

9. **Security**: All SDKs must:
   - Validate TLS certificates by default (no insecure skip-verify option without explicit opt-in)
   - Never log credentials, tokens, or keys
   - Sanitize error messages before returning to caller (no internal paths, stack traces in production)
   - Support mTLS client certificate configuration
   - Memory-zero sensitive buffers after use (Rust core handles this)

10. **Definition of Done**:
    - SDK builds and passes tests on all target platforms
    - Conformance test suite passes with 100% success
    - API documentation auto-generated and published
    - Package published to respective registry
    - Getting-started guide validated by external developer in <30 minutes
    - Sample application runs end-to-end
    - Performance: SDK overhead <5% compared to direct agent API
    - Security review completed (no CVEs in dependencies)
