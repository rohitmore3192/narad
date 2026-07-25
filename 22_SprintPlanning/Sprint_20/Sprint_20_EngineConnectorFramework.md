# Sprint 20: Engine Connector Framework

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 20 |
| **Phase** | Phase 5 - SDKs & Integration |
| **Name** | Engine Connector Framework |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~94 hours |
| **Start Date** | Week 19, Day 1 |
| **End Date** | Week 20, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Engine Connector Framework Core** - Design and build a universal connector framework for integrating Linux-based service engines (Ganesh, Lakshmi, Surya, Chitragupta, OMS, RMS) with the Narad mesh, providing systemd integration, service lifecycle management, and health monitoring.
2. **systemd Service Management** - Implement comprehensive systemd integration enabling Narad to start, stop, restart, enable, disable, and monitor engine services through systemd's D-Bus API.
3. **Ganesh Engine Connector** - Build a connector for the Ganesh market data engine with feed handler management, symbol universe sync, and tick data streaming.
4. **Lakshmi Engine Connector** - Implement a connector for the Lakshmi order management engine with order routing, execution reporting, and position tracking.
5. **Surya Engine Connector** - Develop a connector for the Surya risk management engine with risk limit enforcement, VaR computation, and exposure monitoring.
6. **Chitragupta Engine Connector** - Build a connector for the Chitragupta clearing and settlement engine with trade capture, settlement instruction, and reconciliation.
7. **OMS & RMS Generic Connectors** - Implement generic OMS and RMS connectors using standard protocols (FIX, REST) for third-party order and risk management systems.
8. **Dependency Mapping** - Develop an automatic engine dependency mapping system that discovers and visualizes runtime dependencies between engines.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Service Registry (Engine Registration) | Sprint 12 | In Progress | Critical - Engine service definitions |
| Narad Bridge SDK (Java, Python) | Sprint 18 | In Progress | Critical - SDKs for connector implementation |
| Node Agent Framework (Linux) | Sprint 10 | Complete | Critical - Connectors run on Linux agents |
| Software Registry (Linux Services) | Sprint 11 | In Progress | High - Linux service discovery |
| Tunnel Engine | Sprint 14 | In Progress | High - Inter-engine communication |
| Heartbeat & Health Engine | Sprint 15 | In Progress | High - Engine health monitoring |
| Service Discovery | Sprint 16 | In Progress | Medium - Engine service registration |
| Connection Registry | Sprint 13 | In Progress | Medium - Engine connection definitions |

---

## Tasks

### Week 1 - Core Framework, systemd & First 3 Engines

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **ENC-001** | Design Engine Connector Framework architecture - plugin model, systemd integration layer, engine adapter interface, health check templates, configuration model | Architecture | 6h | Backend Lead | Sprint 12 (SVR), Sprint 18 (SDK) |
| **ENC-002** | Implement Engine Connector Framework core - connector registry, adapter lifecycle (load, init, start, stop, unload), configuration model, error handling, logging | Development | 8h | Backend-1 | ENC-001 |
| **ENC-003** | Build systemd Service Management module - D-Bus integration, unit operations (start, stop, restart, enable, disable), property queries (ActiveState, SubState, MainPID), journal integration (log streaming) | Development | 8h | Backend-2 | ENC-001 |
| **ENC-004** | Implement systemd unit file generator - generate systemd service unit files from engine configuration templates, validate syntax, install to /etc/systemd/system, daemon-reload | Development | 6h | Backend-2 | ENC-003 |
| **ENC-005** | Research Ganesh market data engine protocol - feed handler API, symbol universe management, tick data format, subscription model, replay capability | Architecture | 4h | Backend Lead + Backend-1 | |
| **ENC-006** | Implement Ganesh Engine Connector - feed handler lifecycle, symbol universe sync (Ganesh <-> Narad), tick data streaming via tunnel, historical data replay, market data quality metrics | Development | 10h | Backend-1 | ENC-005, ENC-002 |
| **ENC-007** | Build Ganesh configuration UI - feed handler list, symbol universe browser, tick data preview, market data quality dashboard | Development | 6h | Frontend-1 | ENC-006 |
| **ENC-008** | Research Lakshmi order management engine protocol - order entry API, execution report format, position query, order state machine | Architecture | 4h | Backend Lead + Backend-2 | |
| **ENC-009** | Implement Lakshmi Engine Connector - order routing (Narad -> Lakshmi), execution reporting (Lakshmi -> Narad), position tracking, order state synchronization, FIX message translation | Development | 10h | Backend-2 | ENC-008, ENC-002 |
| **ENC-010** | Build Lakshmi configuration UI - order book viewer, execution report grid, position summary, FIX session configurator | Development | 6h | Frontend-1 | ENC-009 |

**Week 1 Total: 68 hours**

### Week 2 - Remaining 3 Engines, Dependency Mapping & OMS/RMS

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **ENC-011** | Research Surya risk management engine protocol - risk limit API, VaR computation parameters, exposure query format, stress test triggers | Architecture | 4h | Backend Lead + Backend-1 | |
| **ENC-012** | Implement Surya Engine Connector - risk limit enforcement (pre-trade check), VaR computation trigger and result streaming, exposure monitoring (real-time P&L), stress test job management | Development | 10h | Backend-1 | ENC-011, ENC-002 |
| **ENC-013** | Build Surya configuration UI - risk limit editor, VaR parameters configurator, exposure dashboard (charts), stress test scheduler | Development | 6h | Frontend-2 | ENC-012 |
| **ENC-014** | Research Chitragupta clearing and settlement engine protocol - trade capture API, settlement instruction format, reconciliation report, corporate action processing | Architecture | 4h | Backend Lead + Backend-2 | |
| **ENC-015** | Implement Chitragupta Engine Connector - trade capture (Narad -> Chitragupta), settlement instruction relay, reconciliation report streaming, corporate action notification relay | Development | 10h | Backend-2 | ENC-014, ENC-002 |
| **ENC-016** | Build Chitragupta configuration UI - trade blotter, settlement status grid, reconciliation report viewer, corporate action alert panel | Development | 6h | Frontend-2 | ENC-015 |
| **ENC-017** | Implement generic OMS Connector - FIX 4.4/5.0 session management, standard order types (Market, Limit, Stop, Stop-Limit), execution report handling, order cancel/replace | Development | 8h | Backend-1 | ENC-002 |
| **ENC-018** | Implement generic RMS Connector - REST API risk check, WebSocket exposure streaming, configurable risk rules engine, limit breach alerting | Development | 8h | Backend-2 | ENC-002 |
| **ENC-019** | Build engine health check templates - engine-specific health check configs (port open, process alive, API responsive, throughput threshold, queue depth) for all 6 engines | Development | 6h | Backend-1 | ENC-006, ENC-009, ENC-012, ENC-015 |
| **ENC-020** | Implement Dependency Mapping Engine - runtime dependency discovery (port scanning, process inspection, config file parsing), dependency graph builder, circular dependency detection | Development | 8h | Backend-2 | Sprint 12 (SVR-015) |
| **ENC-021** | Develop Engine Connector integration tests - systemd integration, all 6 engine connectors, end-to-end message flow, failover scenarios, dependency mapping accuracy | Testing | 10h | QA-1 | ENC-019, ENC-020 |

**Week 2 Total: 80 hours**
**Sprint Total: ~148 hours**

---

## Technical Deep-Dive: systemd Integration

### D-Bus API Integration

```
systemd Manager Interface (org.freedesktop.systemd1.Manager):
  - StartUnit(name, mode) -> Job
  - StopUnit(name, mode) -> Job
  - RestartUnit(name, mode) -> Job
  - ReloadUnit(name, mode) -> Job
  - EnableUnitFiles(files, runtime, force) -> (carries_install_info, changes)
  - DisableUnitFiles(files, runtime) -> changes
  - GetUnit(name) -> Unit object path
  - ListUnits() -> array of (name, description, load_state, active_state, sub_state, ...)
  - GetUnitFileState(name) -> state
  - Subscribe() -> (enables property change signals)

systemd Unit Interface (org.freedesktop.systemd1.Unit):
  Properties:
    - Id: string (unit name)
    - Description: string
    - LoadState: string (loaded, not-found, error, masked)
    - ActiveState: string (active, inactive, activating, deactivating, failed)
    - SubState: string (running, dead, auto-restart, exited, ...)
    - MainPID: uint32
    - ActiveEnterTimestamp: uint64
    - InactiveEnterTimestamp: uint64

systemd Service Interface (org.freedesktop.systemd1.Service):
  Properties:
    - ExecMainPID: uint32
    - ExecMainStartTimestamp: uint64
    - ExecMainExitTimestamp: uint64
    - ExecMainCode: int32
    - ExecMainStatus: int32
    - MemoryCurrent: uint64
    - CPUUsageNSec: uint64
    - TasksCurrent: uint64
    - NRestarts: uint32
    - RestartUSec: uint64
```

### Auto-Generated Unit File Template

```
[Unit]
Description=Narad Managed: {{engine_name}} - {{engine_description}}
Documentation=https://narad.io/docs/engines/{{engine_name}}
After=network-online.target narad-agent.service
Wants=network-online.target narad-agent.service
BindsTo=narad-agent.service

[Service]
Type={{service_type}}        # simple | notify | forking
User={{service_user}}
Group={{service_group}}
WorkingDirectory={{working_directory}}
ExecStart={{exec_start_command}}
ExecStop={{exec_stop_command}}
ExecReload={{exec_reload_command}}
Restart={{restart_policy}}   # on-failure | always | no
RestartSec={{restart_sec}}
TimeoutStartSec={{timeout_start}}
TimeoutStopSec={{timeout_stop}}
LimitNOFILE={{limit_nofile}}
LimitNPROC={{limit_nproc}}
Environment={{environment_vars}}
EnvironmentFile={{env_file_path}}
StandardOutput=journal
StandardError=journal
SyslogIdentifier={{syslog_identifier}}

# Narad-specific metadata
[Unit]
X-Narad-Engine-Type={{engine_type}}
X-Narad-Engine-Version={{engine_version}}
X-Narad-Managed=true
```

### Service Lifecycle Management

```
Service State Machine (systemd + Narad):

  Narad Action         systemd Equivalent         systemd State
  -----------          -------------------         -------------
  engine.install()     Create unit file           (file exists)
                       systemctl daemon-reload    (loaded)
                       systemctl enable           (enabled)
                       
  engine.start()       systemctl start            active (running)
                       Wait for ActiveState=active
                       + health check pass
                       
  engine.stop()        systemctl stop             inactive (dead)
                       Wait for ActiveState=inactive
                       
  engine.restart()     systemctl restart          active (running)
                       Wait for state transitions
                       
  engine.uninstall()   systemctl stop             inactive (dead)
                       systemctl disable          (disabled)
                       Remove unit file           (deleted)
                       systemctl daemon-reload

Journal Integration:
  journal.watch(unit_name) -> Stream<LogEntry>
  Uses: sd_journal_open(), sd_journal_add_match("_SYSTEMD_UNIT=unit_name")
  Log entries forwarded to Narad logging pipeline
  Support for structured logging (JSON fields in MESSAGE)
```

---

## Engine-Specific Adapter Configurations

### Ganesh (Market Data Engine)

```
Adapter Configuration:
  engine_type: market_data
  feed_handlers:
    - name: "NSE_Equity"
      protocol: "tcp"
      endpoint: "10.0.1.100:9100"
      symbols: "symbols/nse_equity.csv"
      tick_format: "ganesh_binary_v2"
    - name: "BSE_Equity"
      protocol: "multicast"
      endpoint: "239.0.1.1:9100"
      symbols: "symbols/bse_equity.csv"
      tick_format: "ganesh_binary_v2"
  symbol_universe_path: "/data/ganesh/symbols/"
  tick_store_path: "/data/ganesh/ticks/"
  replay_enabled: true
  replay_cache_days: 7

Health Check Config:
  - tcp_connect: { host: "localhost", port: 9101 }  // Admin API
  - http_endpoint: { url: "http://localhost:9101/api/health" }
  - process_alive: { process_name: "ganesh-engine" }
  - custom_script: { command: "/opt/narad/checks/check_ganesh_feed.sh" }
  - resource_threshold: { memory_percent: { warn: 70, crit: 85 } }

Narad Integration:
  - Service Registration: "ganesh-market-data.production.trading"
  - Tick Streaming: Narad tunnel stream (Priority: Real-time)
  - Symbol Sync: REST endpoint via Narad routing
  - Replay Requests: Narad route request
```

### Lakshmi (Order Management Engine)

```
Adapter Configuration:
  engine_type: order_management
  fix_sessions:
    - name: "NSE_FIX"
      sender_comp_id: "LAKSHMI_NSE"
      target_comp_id: "NSE"
      host: "10.0.2.100"
      port: 9880
      fix_version: "FIX.4.4"
      heartbeat_interval: 30
  order_types_supported:
    - MARKET, LIMIT, STOP, STOP_LIMIT, IOC, FOK
  position_tracking: true
  position_sync_interval_ms: 5000
  order_state_store: "redis://localhost:6379/0"

Health Check Config:
  - tcp_connect: { host: "localhost", port: 9881 }  // FIX engine port
  - http_endpoint: { url: "http://localhost:9080/api/health" }
  - process_alive: { process_name: "lakshmi-engine" }
  - custom_script: { command: "/opt/narad/checks/check_lakshmi_orders.sh" }
  - resource_threshold: { fd_count: { warn: 5000, crit: 8000 } }

Narad Integration:
  - Service Registration: "lakshmi-oms.production.trading"
  - Order Entry: Narad route (latency critical, Priority: Real-time)
  - Execution Reports: Narad tunnel stream
  - Position Updates: Narad health metrics (pushed every 5s)
```

### Surya (Risk Management Engine)

```
Adapter Configuration:
  engine_type: risk_management
  risk_limits:
    - type: "position_limit"
      scope: "trader"
      default_limit: 1000000
    - type: "var_limit"
      scope: "desk"
      confidence_level: 0.99
      time_horizon_days: 1
      default_limit: 5000000
    - type: "exposure_limit"
      scope: "firm"
      default_limit: 100000000
  var_computation:
    method: "historical_simulation"  // historical_simulation | monte_carlo | parametric
    lookback_days: 252
    schedule: "0 18 * * 1-5"        // 6 PM weekdays
  stress_test_scenarios_path: "/data/surya/scenarios/"
  pre_trade_check_enabled: true
  pre_trade_timeout_ms: 50

Health Check Config:
  - tcp_connect: { host: "localhost", port: 9201 }
  - http_endpoint: { url: "http://localhost:9200/api/health" }
  - process_alive: { process_name: "surya-engine" }
  - custom_script: { command: "/opt/narad/checks/check_surya_limits.sh" }
  - resource_threshold: { cpu_percent: { warn: 80, crit: 95 } }

Narad Integration:
  - Service Registration: "surya-rms.production.risk"
  - Pre-Trade Checks: Narad route (synchronous, Priority: Real-time)
  - VaR Results: Narad tunnel stream
  - Exposure Data: Narad health metrics (pushed every 10s)
  - Limit Breaches: Narad alerting (Critical priority)
```

### Chitragupta (Clearing & Settlement Engine)

```
Adapter Configuration:
  engine_type: clearing_settlement
  clearing_house: "NCL"           // National Clearing Limited
  settlement_cycle: "T+1"
  trade_capture:
    source: "lakshmi-oms"         // Narad service name
    batch_interval_seconds: 300   // 5-minute batches
  reconciliation:
    schedule: "0 */2 * * *"       // Every 2 hours
    tolerance_percentage: 0.01    // 0.01% value tolerance
  corporate_actions:
    watch_list: ["DIVIDEND", "BONUS", "SPLIT", "RIGHTS"]
    notification_advance_hours: 24

Health Check Config:
  - tcp_connect: { host: "localhost", port: 9301 }
  - http_endpoint: { url: "http://localhost:9300/api/health" }
  - process_alive: { process_name: "chitragupta-engine" }
  - custom_script: { command: "/opt/narad/checks/check_chitragupta_recon.sh" }
  - resource_threshold: { disk_percent: { path: "/data/chitragupta", warn: 80, crit: 90 } }

Narad Integration:
  - Service Registration: "chitragupta-clearing.production.settlement"
  - Trade Capture: Narad route (batch)
  - Settlement Status: Narad tunnel stream
  - Reconciliation Reports: Narad route (file transfer)
  - Corporate Actions: Narad notification service
```

### Generic OMS Connector

```
Adapter Configuration:
  engine_type: order_management_generic
  protocol: "fix"                // fix | rest | custom
  fix_config:
    version: "FIX.4.4"
    sender_comp_id: "NARAD_OMS"
    target_comp_id: "{{target_comp_id}}"
    host: "{{host}}"
    port: "{{port}}"
    heartbeat_interval: 30
    reset_seq_num: false
  order_types:
    - MARKET, LIMIT, STOP, STOP_LIMIT
  time_in_force:
    - DAY, IOC, FOK, GTC
  order_mapping:                // Field mapping for non-standard implementations
    cl_ord_id: 11
    symbol: 55
    side: 54
    order_qty: 38
    price: 44
    ord_type: 40
    time_in_force: 59

Health Check Config:
  - tcp_connect: { host: "{{host}}", port: "{{port}}" }
  - fix_logon_heartbeat: { sender: "{{sender_comp_id}}", target: "{{target_comp_id}}" }

Narad Integration:
  - Service Registration: "{{service_name}}.{{namespace}}.trading"
  - Order Routing: Narad route with FIX protocol translation
  - Execution Reports: FIX -> Narad message translation
```

### Generic RMS Connector

```
Adapter Configuration:
  engine_type: risk_management_generic
  protocol: "rest"               // rest | websocket | fix
  rest_config:
    base_url: "{{base_url}}"
    auth_type: "bearer"          // bearer | basic | api_key | oauth2
    risk_check_endpoint: "/api/v1/risk/check"
    exposure_endpoint: "/api/v1/risk/exposure"
    limits_endpoint: "/api/v1/risk/limits"
  websocket_config:
    url: "{{ws_url}}"
    exposure_stream: "/streams/exposure"
  risk_rules:
    - name: "position_limit"
      source_field: "position_value"
      operator: "gt"
      threshold_field: "max_position"
      action: "BLOCK_ORDER"
    - name: "var_breach"
      source_field: "current_var"
      operator: "gt"
      threshold_field: "var_limit"
      action: "ALERT_AND_BLOCK"

Health Check Config:
  - http_endpoint: { url: "{{base_url}}/health" }
  - websocket_ping: { url: "{{ws_url}}" }

Narad Integration:
  - Service Registration: "{{service_name}}.{{namespace}}.risk"
  - Pre-Trade Risk Check: Narad route (synchronous)
  - Exposure Updates: Narad health metrics
  - Limit Breach Alerts: Narad alerting
```

---

## Dependency Mapping Implementation

### Discovery Methods

```
Dependency Discovery Algorithm:

1. Process Tree Analysis:
   - Traverse /proc filesystem for engine processes
   - Identify parent-child relationships
   - Detect shared process groups (PGID)

2. Network Connection Analysis:
   - Parse /proc/net/tcp, /proc/net/tcp6, /proc/net/udp, /proc/net/udp6
   - Match listening ports to registered engine endpoints
   - Detect active connections between engines

3. Configuration File Parsing:
   - Read engine config files for explicit dependency declarations
   - Parse YAML/JSON/INI configs for endpoint references
   - Cross-reference discovered endpoints with Service Registry

4. Shared Resource Detection:
   - Shared filesystem paths (/data/shared/*)
   - Shared IPC (POSIX message queues, Unix domain sockets)
   - Shared Redis keyspaces, database tables

5. Log Analysis:
   - Parse journal for connection attempts between engines
   - Detect error patterns indicating dependency failures
   - Correlate engine restarts with upstream engine failures

Dependency Graph Construction:
  Node: Engine service (from Service Registry)
  Edge: Runtime dependency (direction, type, strength)
  
  Edge Types:
    - NETWORK: TCP/UDP connection between engines
    - IPC: Shared memory, message queue, Unix socket
    - DATA: Shared data store access
    - API: REST/gRPC/FIX API call
    - FILE: Shared file dependency
  
  Edge Strength:
    - STRONG: Engine fails without dependency (critical path)
    - WEAK: Engine degrades without dependency (optional)
    - OBSERVED: Dependency detected but impact unknown
```

### Circular Dependency Detection

```
Algorithm: Tarjan's SCC (Strongly Connected Components)
  Input: Dependency graph as adjacency list
  Output: List of strongly connected components (cycles)
  
  If any SCC size > 1, a circular dependency exists.
  Report circular dependency with involved engines and path.
  
  Resolution Suggestions:
    - Break cycle at weakest edge (lowest throughput)
    - Introduce intermediary service (message queue, event bus)
    - Merge engines if circular dependency is intentional (tight coupling)
```

---

## Deliverables

### Backend Deliverables
1. **Engine Connector Framework Core** - Plugin registry, adapter lifecycle, configuration model
2. **systemd Service Management Module** - D-Bus integration, unit file generator, journal integration
3. **Ganesh Market Data Connector** - Feed handler management, symbol sync, tick streaming, replay
4. **Lakshmi OMS Connector** - Order routing, execution reporting, position tracking, FIX translation
5. **Surya RMS Connector** - Risk limit enforcement, VaR computation, exposure monitoring, stress tests
6. **Chitragupta Clearing Connector** - Trade capture, settlement relay, reconciliation, corporate actions
7. **Generic OMS Connector** - Standard FIX protocol support, configurable field mapping
8. **Generic RMS Connector** - REST/WebSocket risk check integration, configurable risk rules
9. **Engine Health Check Templates** - Engine-specific health check configurations for all 6 engines
10. **Dependency Mapping Engine** - Runtime dependency discovery, graph builder, circular detection

### Frontend Deliverables
1. **Engine Connector Dashboard** - Registry of active engine connectors with status, health, throughput
2. **Ganesh Configuration Panel** - Feed handler management, symbol browser, tick preview, quality dashboard
3. **Lakshmi Configuration Panel** - Order book viewer, execution report grid, position summary
4. **Surya Configuration Panel** - Risk limit editor, VaR configurator, exposure dashboard, stress test scheduler
5. **Chitragupta Configuration Panel** - Trade blotter, settlement status grid, reconciliation viewer
6. **Generic OMS/RMS Configurators** - Protocol-agnostic UI for generic connector setup
7. **Dependency Map Visualization** - Interactive dependency graph showing all engine relationships
8. **systemd Service Manager UI** - Service list, start/stop/restart buttons, journal viewer, unit editor

### Documentation
1. Engine Connector Framework Developer Guide
2. systemd Integration Reference
3. Engine-Specific Connector Configuration Guides (Ganesh, Lakshmi, Surya, Chitragupta)
4. Generic OMS/RMS Connector Configuration Guide
5. Dependency Mapping Interpretation Guide

---

## Exit Criteria Checklist

- [ ] **ENC-C1**: Engine Connector Framework correctly loads and manages all 6 engine-specific adapters + 2 generic adapters
- [ ] **ENC-C2**: systemd module correctly performs start, stop, restart, enable, disable operations on all engine services
- [ ] **ENC-C3**: systemd journal integration streams logs in real-time with <1 second delay
- [ ] **ENC-C4**: Ganesh connector correctly manages feed handlers, syncs symbol universe, streams tick data
- [ ] **ENC-C5**: Lakshmi connector correctly routes orders to Lakshmi and relays execution reports back
- [ ] **ENC-C6**: Lakshmi FIX message translation is lossless (round-trip verified)
- [ ] **ENC-C7**: Surya connector enforces risk limits correctly (blocks orders exceeding limits)
- [ ] **ENC-C8**: Surya VaR computation triggers and results stream correctly
- [ ] **ENC-C9**: Chitragupta connector correctly captures trades, relays settlement status, streams reconciliation reports
- [ ] **ENC-C10**: Generic OMS connector interoperates with at least 3 different FIX counterparties
- [ ] **ENC-C11**: Generic RMS connector correctly evaluates risk rules and triggers alerts on breaches
- [ ] **ENC-C12**: Dependency mapping correctly identifies >95% of runtime dependencies in test environment
- [ ] **ENC-C13**: Circular dependency detection correctly identifies and reports all cycles in dependency graph
- [ ] **ENC-C14**: Engine health checks correctly monitor all 6 engine types and trigger alerts on failure
- [ ] **ENC-C15**: All integration tests pass with >85% code coverage
- [ ] **ENC-C16**: All UI configuration panels load and function correctly with live engine data

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Backend Developer** | 2 | Backend-1 (Ganesh, Surya, Generic OMS, Health Templates), Backend-2 (Core Framework, systemd, Lakshmi, Chitragupta, Generic RMS, Dependency Mapping) | Framework, adapters, systemd integration |
| **Backend Lead** | 1 (shared) | Backend Lead | Architecture, engine protocol research |
| **Frontend Developer** | 2 | Frontend-1 (Ganesh, Lakshmi, Surya UIs), Frontend-2 (Chitragupta, Generic UIs, Dependency Map, systemd UI) | Configuration panels, dashboards |
| **QA Engineer** | 1 | QA-1 | Integration tests, engine protocol verification, dependency accuracy |
| **Total** | **5** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-101** | **systemd version incompatibilities** - D-Bus API behavior varies across systemd versions (219-255) | High | High | Maintain compatibility matrix; feature detection via D-Bus introspection; fallback to `systemctl` CLI commands when D-Bus unavailable; CI testing across Ubuntu 20.04/22.04/24.04, RHEL 8/9 |
| **RSK-102** | **Engine protocol documentation gaps** - Ganesh, Lakshmi, Surya, Chitragupta are proprietary engines with limited public documentation | High | High | On-site protocol analysis with engine teams; build protocol emulators for testing; iterative integration with real engine instances; graceful handling of unknown message types |
| **RSK-103** | **Performance impact of pre-trade risk checks** - Surya risk checks are synchronous and latency-sensitive | Medium | Critical | Implement local risk cache with configurable staleness; async risk check with pre-authorization for low-risk orders; risk check timeout with configurable default action (block/pass); benchmark and optimize check path to <1ms |
| **RSK-104** | **Market data volume handling** - Ganesh tick data can reach 100,000+ messages/second during peak | Medium | High | Efficient tick encoding (binary protocol, delta encoding); configurable tick filtering at source; batching with configurable max latency; backpressure when consumers are slow |
| **RSK-105** | **Dependency mapping false positives** - Port scanning may incorrectly attribute connections | Medium | Medium | Use process-level connection verification (netstat -p equivalent); combine multiple discovery methods for confidence scoring; user override capability; manual dependency editor |
| **RSK-106** | **Generic connector abstraction leaks** - Too-generic interfaces may not handle edge cases well | Medium | Medium | Test generic connectors against at least 3 real OMS/RMS implementations; extension points for custom logic; clear documentation of what the generic connector can and cannot do; migration path from generic to specific connector |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning; ENC-001 Architecture design; systemd integration strategy; engine protocol review for Ganesh/Lakshmi/Surya/Chitragupta; set up Linux development environment | Architecture document; systemd integration spec; Engine protocol research notes |
| **Day 2** | Tue | Core Framework & systemd | ENC-002 Connector Framework core; ENC-003 systemd Service Management (D-Bus, unit operations); ENC-004 Unit file generator | Framework loading adapters; systemd start/stop working via D-Bus |
| **Day 3** | Wed | Ganesh & Lakshmi Research | ENC-005 Ganesh protocol research; ENC-006 Ganesh Connector (feed handler, symbol sync, tick streaming); ENC-008 Lakshmi protocol research | Ganesh adapter connecting to simulated feed; Lakshmi protocol documented |
| **Day 4** | Thu | Ganesh & Lakshmi Implementation | ENC-006 Ganesh Connector complete; ENC-007 Ganesh config UI; ENC-009 Lakshmi Connector (order routing, execution reports, FIX translation); ENC-010 Lakshmi config UI | Ganesh ticking data streaming; Lakshmi adapter routing test orders |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; Ganesh+Lakshmi end-to-end test (market data -> order -> execution); systemd lifecycle integration; bug fixing | Mid-sprint demo: Ganesh feeds data, Lakshmi routes order, systemd manages both services |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Surya & Chitragupta Research + Surya | ENC-011 Surya protocol research; ENC-012 Surya Connector (risk limits, VaR, exposure); ENC-013 Surya config UI; ENC-014 Chitragupta protocol research | Surya adapter enforcing risk limits; Chitragupta protocol documented |
| **Day 7** | Tue | Chitragupta & Generic Connectors | ENC-015 Chitragupta Connector; ENC-016 Chitragupta config UI; ENC-017 Generic OMS Connector; ENC-018 Generic RMS Connector | Chitragupta adapter capturing trades; Generic OMS/RMS adapters functional |
| **Day 8** | Wed | Health Templates & Dependency Mapping | ENC-019 Engine health check templates (all 6 engines); ENC-020 Dependency Mapping Engine (discovery, graph, cycles); integration testing begins | Health checks monitoring all 6 engines; Dependency graph rendering |
| **Day 9** | Thu | Integration & End-to-End Testing | ENC-021 Integration tests with all 8 connectors (6 specific + 2 generic); end-to-end scenario: Market Data -> Order -> Risk Check -> Execution -> Clearing; bug fixing | Full chain working: Ganesh -> Lakshmi -> Surya -> Chitragupta, all through Narad mesh |
| **Day 10** | Fri | Sprint Review & Retrospective | Final integration tests; sprint demo (full engine ecosystem); performance benchmarks; retro; sprint end ceremony | Sprint demo; Test report; Performance report; Retro notes; Phase 5 completion |

---

## Notes

1. **systemd Compatibility**: The D-Bus API for systemd has evolved across versions. The connector must detect the systemd version at runtime and adapt its D-Bus method calls accordingly. A fallback to `systemctl` CLI is required for systems where D-Bus is unavailable (e.g., Docker containers without systemd as PID 1).

2. **Engine Protocol Isolation**: Each engine adapter runs in an isolated process/thread to prevent engine failures from cascading. Adapters communicate with the Narad agent via the Narad Bridge SDK (Java or Python, depending on the engine's native language ecosystem).

3. **FIX Protocol Compliance**: The Lakshmi connector and Generic OMS connector must maintain strict FIX protocol compliance. Session-level message sequencing, heartbeat, test request, resend request, and sequence reset must be correctly implemented. The QuickFIX/J library is used for Java-based adapters; a custom lightweight FIX engine is used for Python adapters.

4. **Risk Check Latency Budget**: Pre-trade risk checks (Surya) are on the critical path for order execution. The total latency budget for a risk check is:
   - Narad routing: <1ms (in-memory if same node)
   - Risk rule evaluation: <0.5ms
   - Cache lookup: <0.1ms
   - Total: <1.6ms for cached checks, <50ms for uncached (fresh computation)
   - Exceeding 50ms triggers a configurable action: PASS with warning, BLOCK, or PROCEED_WITH_CAUTION

5. **Tick Data Compression**: For Ganesh market data, tick data is compressed using delta encoding + LZ4 before transmission over Narad tunnels. This typically achieves 5:1 to 10:1 compression ratio for tick data. The compression is transparent to consumers.

6. **Settlement Reconciliation**: Chitragupta's reconciliation process compares Narad's record of trades (from Lakshmi execution reports) with Chitragupta's internal trade ledger. Discrepancies are reported with severity levels:
   - INFO: Rounding difference (<0.01% value)
   - WARN: Small mismatch (0.01% - 0.1% value)
   - ERROR: Significant mismatch (>0.1% value or missing trade)

7. **Dependency Mapping Scheduler**: The dependency mapping engine runs on a configurable schedule (default: every 15 minutes) and on significant events (engine start, engine stop, Narad agent restart). Results are persisted and trended to detect dependency changes over time.

8. **Engine Health Scoring**: Each engine's health score is a composite of:
   - systemd ActiveState (40%): active=100, activating=50, anything else=0
   - Health check results (40%): Average of all configured checks
   - Resource health (20%): Based on CPU, memory, FD thresholds
   - Dependency health override: If any STRONG dependency is unhealthy, engine health capped at 50

9. **Generic Connector Extensibility**: The generic OMS and RMS connectors are designed as starting points for integrating third-party systems. They support:
   - Custom message translators (plug in your own serialization/deserialization)
   - Custom field mappers (map non-standard FIX fields or REST JSON fields)
   - Extension hooks (pre-send, post-receive, pre-route, post-route)
   - The philosophy is "80% out of the box, 20% customizable"

10. **Pre-Sprint 21+ Preparation**: This sprint completes Phase 5 (SDKs & Integration). The next phases would focus on:
    - Phase 6: Monitoring & Observability (Metrics, Tracing, Logging aggregation)
    - Phase 7: Security & Compliance (Audit, RBAC, Encryption at rest)
    - Phase 8: Production Operations (Deployment automation, Backup/Restore, DR)

11. **Performance Targets**:
    | Operation | Measurement | Target |
    |-----------|-------------|--------|
    | systemd service start | Time to ActiveState=active | <10s |
    | Ganesh tick latency | Market event to Narad delivery | <5ms |
    | Lakshmi order routing | Order accept to FIX send | <1ms |
    | Surya pre-trade check | Request to response (cached) | <1ms |
    | Chitragupta trade capture | Trade to settlement record | <5min batch |
    | Dependency map refresh | Full scan of 50 engines | <30s |

12. **Definition of Done**:
    - All 8 engine adapters pass integration tests against emulated engines
    - systemd integration tested on Ubuntu 22.04, 24.04, RHEL 8, RHEL 9
    - FIX protocol compliance verified with FIX conformance test suite
    - Dependency mapping accuracy >95% in test environment
    - Health check templates verified for all 6 engine types
    - Frontend configuration panels load and function with live data
    - End-to-end chain (Market Data -> Order -> Risk -> Execution -> Clearing) verified
    - Documentation complete for all engine types
    - Performance benchmarks meet all targets
