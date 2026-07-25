# Sprint 12: Service Registry

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 12 |
| **Phase** | Phase 3 - Service & Connection Management |
| **Name** | Service Registry |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~92 hours |
| **Start Date** | Week 3, Day 1 |
| **End Date** | Week 4, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Engine Service Registration** - Build a registry for software engines (market data, order management, risk management, matching engines) with engine-type taxonomy and version tracking.
2. **API Service Registration** - Implement registration and cataloguing of REST, gRPC, GraphQL, WebSocket, and custom protocol APIs exposed across the Narad mesh.
3. **Database Service Registration** - Build database instance registry supporting SQL Server, PostgreSQL, MySQL, MongoDB, Redis, and Elasticsearch with connection metadata.
4. **AI Service Registration** - Develop AI/ML service catalogue including model inference endpoints, training pipelines, vector databases, and LLM gateway services.
5. **Third-Party Service Registration** - Implement registration for external vendor services (Bloomberg, Reuters, FIX engines, payment gateways) with licensing and SLA tracking.
6. **Service Dependency Graph** - Deliver an interactive dependency graph visualization showing service-to-service, service-to-database, and service-to-infrastructure relationships.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Software Registry (Entities & API) | Sprint 11 | In Progress | Critical - Extends software entity model |
| Service Type Taxonomy | Sprint 11 | In Progress | High - Type discriminator field |
| Node Agent Framework | Sprint 10 | Complete | High - Service discovery on agents |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Dependency graph library |
| Database Schema v2.4 | Sprint 8 | Complete | Medium - Service entity tables |

---

## Tasks

### Week 1 - Core Service Types & API

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SVR-001** | Design Service Registry data model extending Software Registry with service-type hierarchy, endpoints, protocols, health config | Architecture | 6h | Backend Lead | Sprint 11 (SWR-001) |
| **SVR-002** | Implement Service Registry CRUD API with type-discriminated endpoints (`/api/v1/services/engines`, `/api/v1/services/apis`, etc.) | Development | 8h | Backend-1 | SVR-001 |
| **SVR-003** | Build Engine Service registration module - taxonomy (Market Data, OMS, RMS, Matching, Clearing, Settlement) with version and vendor tracking | Development | 8h | Backend-2 | SVR-002 |
| **SVR-004** | Implement engine metadata extraction - process args, config files, log paths, listen ports, PID file | Development | 6h | Backend-2 | SVR-003 |
| **SVR-005** | Develop API Service registration module - protocol detection (REST/OpenAPI, gRPC/protobuf, GraphQL/introspection, WebSocket, raw TCP) | Development | 8h | Backend-1 | SVR-002 |
| **SVR-006** | Implement API spec auto-discovery - OpenAPI spec URL detection, gRPC reflection, GraphQL introspection query, WebSocket handshake analysis | Development | 10h | Backend-1 | SVR-005 |
| **SVR-007** | Build Service Registry Dashboard UI - type-filtered list views, service detail panels, quick-action toolbar | Development | 8h | Frontend-1 | SVR-002 |
| **SVR-008** | Develop service endpoint configuration form - protocol selector, URL builder, auth config, timeout/retry settings per endpoint | Development | 6h | Frontend-2 | SVR-005 |

**Week 1 Total: 60 hours**

### Week 2 - Databases, AI, Third-Party & Graph

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SVR-009** | Implement Database Service registration module - support SQL Server, PostgreSQL, MySQL/MariaDB, MongoDB, Redis, Elasticsearch, Cassandra | Development | 8h | Backend-2 | SVR-002 |
| **SVR-010** | Build database connection metadata extractor - host, port, database name, user, SSL config, connection pool settings | Development | 6h | Backend-2 | SVR-009 |
| **SVR-011** | Implement AI Service registration module - model serving (Triton, TorchServe, BentoML), LLM gateways, vector DBs (Pinecone, Weaviate, Milvus), feature stores | Development | 8h | Backend-1 | SVR-002 |
| **SVR-012** | Build AI service metadata - model name/version, framework, GPU allocation, endpoint type, token limits, embedding dimensions | Development | 4h | Backend-1 | SVR-011 |
| **SVR-013** | Implement Third-Party Service registration - vendor taxonomy, license tracking, SLA metadata, contact information, escalation path | Development | 6h | Backend-2 | SVR-002 |
| **SVR-014** | Build database & AI service UI panels - connection string builder helper, AI model card view, vendor service grid | Development | 8h | Frontend-1 | SVR-009, SVR-011, SVR-013 |
| **SVR-015** | Develop Service Dependency Graph engine - traverse registered services and compute dependency matrix from Sprint 11 relationships | Development | 8h | Backend-1 | Sprint 11 (SWR-001), SVR-002 |
| **SVR-016** | Build interactive Dependency Graph visualization - D3.js force-directed layout, node type icons, edge label rendering, zoom/pan/filter | Development | 10h | Frontend-1, Frontend-2 | SVR-015 |
| **SVR-017** | Implement Service Registry bulk import/export - CSV/JSON import templates, validation, error reporting | Development | 6h | Backend-2 | SVR-002 |
| **SVR-018** | Create Service Registry integration tests - end-to-end for all 5 service types, dependency graph accuracy | Testing | 10h | QA-1 | SVR-016, SVR-017 |

**Week 2 Total: 74 hours**
**Sprint Total: ~134 hours**

---

## Deliverables

### Backend Deliverables
1. **Service Registry REST API** - Type-discriminated endpoints for Engines, APIs, Databases, AI Services, Third-Party Services
2. **Engine Service Registration Module** - Taxonomy-based engine cataloguer with version/process tracking
3. **API Service Registration Module** - Multi-protocol API catalogue with spec auto-discovery (OpenAPI, gRPC, GraphQL, WebSocket)
4. **Database Service Registration Module** - Multi-database instance catalogue (7+ database types)
5. **AI Service Registration Module** - AI/ML service catalogue with model and infrastructure metadata
6. **Third-Party Service Registration Module** - Vendor service registry with SLA tracking
7. **Service Dependency Engine** - Dependency matrix computation and relationship graph builder
8. **Bulk Import/Export Service** - CSV/JSON template-based import with validation
9. **Database Migrations** - Service registry tables, service relationship junction tables

### Frontend Deliverables
1. **Service Registry Dashboard** - Unified view with type tabs (Engines, APIs, Databases, AI, Third-Party)
2. **Service Detail Panel** - Comprehensive view per service type with endpoint list, metadata, configuration, tags
3. **Endpoint Configuration Form** - Protocol-specific endpoint builder with auth, timeout, and retry settings
4. **Database Service Panel** - Connection string builder, database-type-specific metadata display, SSL config
5. **AI Service Card View** - Model cards with framework, GPU, and version information
6. **Third-Party Service Grid** - Vendor list with SLA status indicators, license expiry tracking, escalation contacts
7. **Service Dependency Graph** - Interactive D3.js force-directed graph showing all service relationships across the mesh

### Documentation
1. Service Registry API Specification (OpenAPI 3.0) including all service-type schemas
2. Service Type Taxonomy Reference Guide
3. API Spec Auto-Discovery Configuration Guide
4. Dependency Graph Interpretation Guide

---

## Exit Criteria Checklist

- [ ] **SVR-C1**: Engine services registered from all configured nodes with correct taxonomy classification
- [ ] **SVR-C2**: API auto-discovery successfully detects OpenAPI specs, gRPC reflection, and GraphQL introspection
- [ ] **SVR-C3**: Database services registered for all 7+ supported database types with correct connection metadata
- [ ] **SVR-C4**: AI services registered with complete model and infrastructure metadata
- [ ] **SVR-C5**: Third-party services registered with vendor, license, and SLA metadata
- [ ] **SVR-C6**: Service Dependency Graph renders all service-to-service relationships correctly
- [ ] **SVR-C7**: Dependency graph supports >500 nodes with <2-second initial render time
- [ ] **SVR-C8**: Bulk import processes 1000+ service records with validation and error reporting
- [ ] **SVR-C9**: Integration tests pass with >85% code coverage on service registration modules
- [ ] **SVR-C10**: API documentation validated with OpenAPI linter and published to developer portal
- [ ] **SVR-C11**: No P0/P1 bugs in the sprint backlog at sprint close
- [ ] **SVR-C12**: All UI components meet WCAG 2.1 AA accessibility standards

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Frontend Developer** | 2 | Frontend-1 (Dashboard, Forms), Frontend-2 (Graph, Panels) | UI components, dependency graph, forms |
| **Backend Developer** | 2 | Backend-1 (API, AI, Graph), Backend-2 (Engines, DB, Third-Party) | Service modules, API, dependency engine |
| **QA Engineer** | 1 | QA-1 | Integration tests, service type validation |
| **Total** | **5** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-021** | **API spec auto-discovery failures** - Services may not expose standard discovery endpoints (OpenAPI at non-standard paths, gRPC reflection disabled) | High | Medium | Implement manual spec URL input fallback; support file upload for spec documents; configurable discovery paths |
| **RSK-022** | **Database credential security** - Storing connection metadata including partially sensitive info | Medium | High | Encrypt credential fields at rest; use Narad Vault integration; never log connection strings; UI masking for passwords |
| **RSK-023** | **Third-party data freshness** - Vendor service information may become stale quickly | Medium | Medium | Configurable refresh intervals; manual refresh triggers; last-verified timestamp display with staleness warnings |
| **RSK-024** | **Dependency graph complexity** - Large meshes (>500 services) may produce unreadable graphs | Medium | High | Implement graph clustering; namespace/group filters; zoom-to-fit; minimap navigation; node search highlight |
| **RSK-025** | **Service type misclassification** - Auto-detection may incorrectly classify service types | Medium | Medium | User override capability; confidence score display; manual type reassignment with audit log |
| **RSK-026** | **Cross-sprint integration lag** - Sprint 11 Software Registry may deliver late, blocking extension | Medium | High | Define clear interface contract early; use mock services; decouple via adapter pattern |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Model Design | Sprint planning; review Sprint 11 deliverables; SVR-001 data model design; service type taxonomy workshop | Service Registry ERD approved; taxonomy document finalized |
| **Day 2** | Tue | Core API & Engine Registration | SVR-002 CRUD API with type discriminators; SVR-003 Engine taxonomy module begins; Frontend reviews dependency graph library options (D3.js, vis.js, cytoscape.js) | API skeleton running; Engine registration prototype |
| **Day 3** | Wed | Engine Metadata & API Discovery | SVR-004 Engine metadata extraction; SVR-005 API registration module; SVR-007 Dashboard UI skeleton | Engine metadata complete; API types listed in UI |
| **Day 4** | Thu | API Auto-Discovery & UI Forms | SVR-006 API spec discovery (OpenAPI, gRPC, GraphQL); SVR-008 Endpoint configuration form; test against mock services | Spec discovery working; Endpoint form renders with protocol tabs |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; integration of SVR-002..008; validate against Sprint 11 software entities; bug fixing | Mid-sprint demo; engine + API registration functional |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Database & AI Services | SVR-009 Database registration module; SVR-011 AI service registration; SVR-012 AI metadata | 5+ database types registerable; AI model cards in backend |
| **Day 7** | Tue | Third-Party Services & Bulk Import | SVR-010 DB metadata extractor; SVR-013 Third-party registration; SVR-017 Bulk import/export | Third-party vendor grid data; Import template validated |
| **Day 8** | Wed | Dependency Graph | SVR-015 Dependency graph engine; SVR-016 Graph visualization begins; SVR-014 DB/AI/Third-Party UI panels | Graph data engine complete; Graph rendering initial nodes |
| **Day 9** | Thu | Graph Polish & Integration | SVR-016 Graph visualization complete (zoom, filter, cluster); end-to-end integration testing; bug fixing | Interactive dependency graph fully functional |
| **Day 10** | Fri | Sprint Review & Retrospective | SVR-018 Integration tests complete; final demo preparation; retro; backlog grooming for Sprint 13 | Sprint demo; test report; retro notes; Sprint 13 readiness |

---

## Notes

1. **Service Type Taxonomy Hierarchy**: The service type taxonomy follows a 3-level hierarchy:
   ```
   ServiceCategory (Engine, API, Database, AI, ThirdParty)
     -> ServiceType (e.g., OMS, REST API, PostgreSQL, LLM Gateway)
       -> ServiceSubType (e.g., FIX OMS, REST v2, PostgreSQL 15, GPT-4 Gateway)
   ```
   This taxonomy must be extensible via configuration without code changes.

2. **Engine-Specific Metadata**: Each engine type requires specific metadata fields:
   - Market Data Engines: Feed handlers, symbol universe, tick frequency
   - OMS: Order types supported, FIX version, exchange gateways
   - RMS: Risk model version, VaR calculation method, position update frequency
   - Matching Engines: Matching algorithm, latency SLA, order book depth

3. **API Protocol Detection Strategy**: The auto-discovery sequence is:
   1. Attempt GET `<base_url>/openapi.json` (or `/swagger/v1/swagger.json`)
   2. Attempt gRPC reflection on default port
   3. Attempt GraphQL introspection query to `<base_url>/graphql`
   4. Attempt WebSocket upgrade handshake
   5. Fall back to raw TCP endpoint registration

4. **Database Service Discovery**: For each registered database type, the module must capture:
   - Connection string template (with placeholder credentials)
   - Default port
   - SSL/TLS requirement flag
   - Supported authentication methods
   - Version detection query (e.g., `SELECT version()`)
   - Health check query template (e.g., `SELECT 1`)

5. **AI Service Metadata Standards**: Follow the MLflow Model Registry conventions for model metadata. GPU allocation should report in terms of VRAM (GB) and CUDA compute capability. Token limits should use the OpenAI token counting convention.

6. **Third-Party SLA Tracking**: Each vendor service should include:
   - SLA tier (Platinum/Gold/Silver/Bronze)
   - Response time commitment
   - Support hours (24x7, Business Hours, etc.)
   - Escalation contact hierarchy
   - License key expiry date with 30/60/90-day warning thresholds

7. **Dependency Graph Performance**: The graph visualization must use WebGL rendering (via D3.js with canvas fallback) for graphs exceeding 200 nodes. For graphs over 1000 nodes, automatic clustering by service type must be applied.

8. **Integration Test Data Seeding**: Test data must include at minimum:
   - 5 Engine services (1 of each primary type)
   - 15 API services (3 REST, 3 gRPC, 3 GraphQL, 3 WebSocket, 3 TCP)
   - 7 Database services (1 of each supported type)
   - 5 AI services (various model types)
   - 10 Third-party services (various vendors)
   - 50+ total service relationships in dependency graph

9. **Pre-Sprint 13 Preparation**: Sprint 13 (Connection Registry) will consume service endpoints from this sprint. Ensure the API returns a standard endpoint object per service containing protocol, host, port, path, and authentication type.

10. **Definition of Done**:
    - Code peer-reviewed with at least 1 approval
    - Unit tests passing (Jest + xUnit)
    - Integration tests passing in CI
    - API documented in OpenAPI spec
    - UI components storybook documented with interaction tests
    - Dependency graph performance benchmark within budget
    - Accessibility audit (axe-core) with 0 critical violations

---

## Technical Details

### API Auto-Discovery Sequence (Detailed)

```
FUNCTION discover_api_type(base_url, timeout_ms = 5000):
  results = {}

  // Phase 1: OpenAPI/Swagger Detection
  openapi_paths = [
    "/openapi.json", "/swagger.json", "/swagger/v1/swagger.json",
    "/api-docs", "/v2/api-docs", "/v3/api-docs",
    "/api/openapi.json", "/docs/openapi.json"
  ]
  FOR path IN openapi_paths:
    response = HTTP_GET(base_url + path, timeout=timeout_ms)
    IF response.status == 200:
      content_type = response.headers["Content-Type"]
      IF "json" IN content_type:
        body = PARSE_JSON(response.body)
        IF body HAS "openapi" OR body HAS "swagger":
          results["rest_openapi"] = {
            spec_url: base_url + path,
            version: body["openapi"] OR body["swagger"],
            title: body["info"]["title"],
            endpoints_count: COUNT(body["paths"]),
            spec: body  // full spec stored
          }
          BREAK

  // Phase 2: gRPC Reflection
  IF NOT results["rest_openapi"]:
    // Attempt gRPC reflection on default port + common ports
    grpc_ports = [extract_port(base_url), 50051, 9090, 8080]
    FOR port IN grpc_ports:
      reflection_result = GRPC_SERVER_REFLECTION(host, port)
      IF reflection_result.success:
        results["grpc"] = {
          endpoint: host + ":" + port,
          services: reflection_result.services,
          methods: PER_SERVICE_METHOD_LIST(reflection_result),
          reflection_version: reflection_result.version
        }
        BREAK

  // Phase 3: GraphQL Introspection
  IF NOT results["rest_openapi"] AND NOT results["grpc"]:
    graphql_paths = ["/graphql", "/gql", "/api/graphql", "/query"]
    introspection_query = "{ __schema { queryType { name } mutationType { name } } }"
    FOR path IN graphql_paths:
      response = HTTP_POST(base_url + path,
        body: JSON({query: introspection_query}),
        headers: {"Content-Type": "application/json"})
      IF response.status == 200 AND response.body HAS "__schema":
        full_introspection = HTTP_POST(base_url + path,
          body: JSON({query: FULL_INTROSPECTION_QUERY}))
        results["graphql"] = {
          endpoint: base_url + path,
          schema: full_introspection.body,
          has_subscriptions: CHECK_FOR_SUBSCRIPTIONS(full_introspection),
          types_count: COUNT(full_introspection.body.data.__schema.types)
        }
        BREAK

  // Phase 4: WebSocket Detection
  IF NOT results HAS "graphql":
    ws_result = ATTEMPT_WEBSOCKET_UPGRADE(base_url)
    IF ws_result.success:
      results["websocket"] = {
        endpoint: ws_result.url,
        subprotocols: ws_result.negotiated_protocols,
        supports_compression: ws_result.extensions HAS "permessage-deflate"
      }

  // Phase 5: Raw TCP (fallback)
  IF results IS EMPTY:
    tcp_result = TCP_CONNECT(host, port, timeout=timeout_ms)
    IF tcp_result.success:
      // Attempt banner grab
      banner = TCP_READ_BANNER(host, port, timeout=2000)
      results["tcp"] = {
        host: host, port: port,
        banner: banner OR "no banner",
        protocol_hint: GUESS_PROTOCOL_FROM_BANNER(banner)
      }

  RETURN results
```

### Engine Service Type Taxonomy (Full)

```
EngineServiceTaxonomy:
  MARKET_DATA:
    - FEED_HANDLER:          Market data feed ingestion (Reuters, Bloomberg, direct exchange)
    - TICK_STORE:            Tick database / historical market data
    - MARKET_DATA_GATEWAY:   Normalization and distribution of market data
    - REFERENCE_DATA:        Instrument master, corporate actions, static data
  
  ORDER_MANAGEMENT:
    - OMS_CORE:              Order lifecycle management, order state machine
    - FIX_GATEWAY:           FIX protocol communication to brokers/exchanges
    - ALGO_ENGINE:           Algorithmic trading execution (TWAP, VWAP, Iceberg)
    - SMART_ORDER_ROUTER:    Multi-venue order routing with best execution
  
  RISK_MANAGEMENT:
    - PRE_TRADE_RISK:        Pre-trade risk checks (position limits, exposure limits)
    - POST_TRADE_RISK:       Intraday risk monitoring, P&L calculation
    - VAR_ENGINE:            Value-at-Risk computation engine
    - STRESS_TEST:           Scenario-based stress testing engine
    - COLLATERAL_MGMT:       Margin and collateral management
  
  MATCHING:
    - MATCHING_ENGINE:      Order matching and trade generation
    - AUCTION_ENGINE:        Call auction / opening/closing auction
    - CROSSING_ENGINE:       Internal crossing network
  
  CLEARING_SETTLEMENT:
    - CLEARING_GATEWAY:      CCP (Central Counterparty) interface
    - SETTLEMENT_ENGINE:     Settlement instruction generation and tracking
    - RECONCILIATION:        Trade and position reconciliation
    - CORPORATE_ACTIONS:     Corporate action processing engine
```

### Database Service Connection Metadata Per DB Type

```
DatabaseMetadata:
  PostgreSQL:
    version_query: "SELECT version();"
    health_query: "SELECT 1;"
    default_port: 5432
    ssl_supported: true
    auth_methods: ["password", "md5", "scram-sha-256", "cert", "gssapi"]
    extensions_query: "SELECT * FROM pg_extension;"
  
  MySQL/MariaDB:
    version_query: "SELECT VERSION();"
    health_query: "SELECT 1;"
    default_port: 3306
    ssl_supported: true
    auth_methods: ["mysql_native_password", "caching_sha2_password"]
    engine_query: "SELECT ENGINE, COUNT(*) FROM information_schema.TABLES GROUP BY ENGINE;"
  
  SQL Server:
    version_query: "SELECT @@VERSION;"
    health_query: "SELECT 1;"
    default_port: 1433
    ssl_supported: true (forced in newer versions)
    auth_methods: ["sql_server", "windows_authentication", "azure_ad"]
    compatibility_query: "SELECT compatibility_level FROM sys.databases WHERE name=DB_NAME();"
  
  MongoDB:
    version_query: "db.version();"
    health_query: "db.adminCommand('ping');"
    default_port: 27017
    ssl_supported: true
    auth_methods: ["SCRAM-SHA-1", "SCRAM-SHA-256", "x.509"]
    replica_query: "rs.status();"
  
  Redis:
    version_query: "INFO server"
    health_query: "PING"
    default_port: 6379
    ssl_supported: true (Redis 6+)
    auth_methods: ["password", "ACL"]
    config_query: "CONFIG GET *"
  
  Elasticsearch:
    version_query: "GET /"
    health_query: "GET /_cluster/health"
    default_port: 9200
    ssl_supported: true
    auth_methods: ["basic", "api_key", "bearer"]
    
  Cassandra:
    version_query: "SELECT release_version FROM system.local;"
    health_query: "SELECT now() FROM system.local;"
    default_port: 9042
    ssl_supported: true
    auth_methods: ["password", "LDAP"]
```

### AI Service Metadata Schema

```json
{
  "ai_service_metadata": {
    "model_info": {
      "model_name": "gpt-4-turbo",
      "model_version": "2024-04-09",
      "model_family": "GPT",
      "framework": "custom",
      "task_type": "text-generation",
      "modalities": ["text"],
      "context_window_tokens": 128000,
      "max_output_tokens": 4096
    },
    "deployment": {
      "serving_framework": "Triton Inference Server",
      "serving_version": "2.40.0",
      "replicas": 3,
      "gpu_allocation": {
        "gpu_count": 2,
        "gpu_type": "NVIDIA A100",
        "vram_gb": 80,
        "compute_capability": "8.0"
      }
    },
    "endpoints": [
      {
        "type": "gRPC",
        "address": "ai-inference.production:8001",
        "health_path": "/v2/health/ready"
      },
      {
        "type": "HTTP",
        "address": "https://ai-inference.production:8000/v2",
        "health_path": "/v2/health/live"
      }
    ],
    "performance": {
      "avg_latency_ms": 150,
      "p99_latency_ms": 500,
      "throughput_tokens_per_sec": 2500,
      "batch_size_max": 32
    },
    "vector_db": {
      "type": "Pinecone",
      "index_name": "narad-embeddings",
      "dimensions": 1536,
      "metric": "cosine",
      "namespace": "production"
    }
  }
}
```

### Dependency Graph Rendering Strategy

```
Rendering Engine: D3.js v7 with WebGL acceleration (three.js fallback)

Node Types & Icons:
  Engine:      gear-icon (#e74c3c)
  API:         plug-icon (#3498db)
  Database:    database-icon (#2ecc71)
  AI Service:  brain-icon (#9b59b6)
  Third-Party: building-icon (#f39c12)

Edge Types & Styles:
  DEPENDS_ON:     solid line, arrow at target
  PUBLISHES_TO:   dashed line, arrow at target
  CONSUMES_FROM:  dotted line, arrow at source
  PEER_TO:        solid line, no arrow

Layout Algorithm:
  1. Initial: d3.forceSimulation
     - forceLink (distance based on edge weight)
     - forceManyBody (repulsion -500 to -1000)
     - forceCenter (view center)
     - forceCollide (node radius + 20px padding)
  
  2. Clustering (graphs >200 nodes):
     - Group by service_type using d3.forceX/Y cluster positioning
     - Convex hull backgrounds per cluster with type label
  
  3. Filtering:
     - Node type toggles (show/hide by category)
     - Search highlight (dim non-matching nodes to 0.1 opacity)
     - Focus mode (double-click node to show only its 1-hop neighborhood)

Performance Thresholds:
  - ≤100 nodes: D3 SVG rendering, <500ms initial render
  - 101-500 nodes: D3 Canvas rendering, <2s initial render
  - 501-2000 nodes: D3 Canvas with clustering, <5s initial render
  - 2000+: Progressive loading, virtualized rendering, <10s interactive
```
