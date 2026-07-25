# Sprint 23 - Monitoring Engine

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 23 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | Monitoring Engine |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 172 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 23 delivers the Narad Monitoring Engine — a comprehensive observability layer spanning the entire Narad ecosystem. This sprint implements metric collection for CPU, RAM, Disk I/O, Disk Space, Network Throughput, Network Latency, and Bandwidth Utilization across all NCC instances, agents, and managed endpoints. The monitoring engine integrates natively with Prometheus for metric storage and Grafana for visualization, while also providing a built-in real-time dashboard within the Narad Web Console.

The architecture follows a pull-based model: Prometheus scrapes metrics from NCC and agent `/metrics` endpoints, with push-gateway support for short-lived agent tasks. Custom Narad-specific metrics (strategy P&L, trade count, alert count, connector health, log ingestion rate) are defined alongside standard system metrics. Threshold-based alerting is configured via Prometheus alert rules with Alertmanager integration for routing.

This sprint lays the foundation for the Alert Engine (Sprint 25) and RCA Engine (Sprint 26), which depend on the metric data collected here.

---

## 2. Objectives

- Design and implement the **Metrics Collection Architecture** with pull (Prometheus scrape) and push (Pushgateway) patterns.
- Implement **system metric collectors** — CPU usage (user, system, iowait), RAM usage (total, used, available, swap), Disk I/O (read/write ops, throughput, queue depth), Disk Space (total, used, available per mount), Network Throughput (bytes in/out, packets in/out), Network Latency (ICMP RTT to configurable targets, TCP handshake time), Bandwidth Utilization (utilization % of known link capacity).
- Implement **Narad custom metrics** — strategy execution metrics (signal count, order count, P&L), agent health metrics (uptime, last heartbeat, task queue depth), connector metrics (message throughput, connection status), database metrics (pool stats, query latency, error rate), log ingestion rate, alert count and status.
- Integrate **Prometheus** — generate `prometheus.yml` configuration dynamically from NCC, expose `/metrics` endpoint on all Narad components with proper histogram and summary quantiles.
- Build **Grafana Dashboard Templates** — pre-built dashboards for System Overview, Agent Health, Strategy Performance, Database Health, Alert Overview, and NCC Cluster Status.
- Build **Real-Time Monitoring Dashboard** within Narad Web Console — live metrics with auto-refresh via WebSocket, metric selector, time range picker.
- Implement **Custom Metric Definition API** — allow users to define derived metrics (e.g., `strategy_pnl_pct = (current_value - initial_value) / initial_value * 100`).
- Implement **Threshold Alerting** — configurable thresholds per metric with severity levels (warning, critical), hysteresis to prevent flapping.
- Implement **Metric Retention and Downsampling** — raw data: 7 days, 1-minute resolution: 30 days, 1-hour resolution: 1 year.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 14** | Narad Web Console | Real-time dashboard integrated into existing console |
| **Sprint 15** | Agent Communication Bus | Agent metrics flow through the communication bus to NCC |
| **Sprint 21** | Database Connector Framework | Database metrics scraped by monitoring engine |
| **Sprint 19** | Agent Data Collection | Agent-side metric collectors use data collection framework |
| **Infrastructure** | Prometheus, Grafana | External dependencies deployed alongside Narad |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Metrics Collection Agent** (`ncc-metrics-collector`) — Runs on NCC, collects metrics from all registered agents and endpoints.
- **System Metric Collectors** — CPU, RAM, Disk I/O, Disk Space, Network Throughput, Network Latency, Bandwidth Utilization collectors for Linux, macOS, and Windows.
- **Custom Metrics Registry** — Registry for defining, updating, and querying Narad-specific metrics.
- **Prometheus Configuration Generator** — Dynamically generates and hot-reloads Prometheus configuration based on NCC's agent registry.
- **Prometheus `/metrics` Endpoint** — Exposed on all Narad components (NCC, agents, connectors) with proper metric types (Counter, Gauge, Histogram, Summary).
- **Grafana Dashboard Templates** (6 dashboards) — JSON-importable dashboard definitions.
- **Real-Time Monitoring Dashboard** — React component in Narad Web Console with WebSocket-driven live updates.
- **Custom Metric Definition API** — REST API for CRUD operations on derived metrics.
- **Threshold Alerting Engine** — Evaluation engine with hysteresis, severity levels, and Alertmanager rule generation.
- **Metric Retention Manager** — Automated downsampling and compaction of Prometheus TSDB data.
- **Monitoring Deployment Guide** — Prometheus + Grafana + Narad Metrics setup documentation.

### 4.2 Documentation Deliverables
- Metrics Collection Architecture Guide
- Prometheus Integration Setup Guide
- Grafana Dashboard Configuration Guide
- Custom Metric Definition API Reference
- Threshold Alerting Configuration Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP23-01** | Design Metrics Collection Architecture — data model (metric name, labels, type, value, timestamp), collection patterns (pull vs. push), aggregation tier (agent → NCC → Prometheus) | Architecture | 8 | — |
| **SP23-02** | Implement Metrics Registry — in-memory registry with Counter, Gauge, Histogram, Summary types; label management; registration and deregistration | Development | 10 | SP23-01 |
| **SP23-03** | Implement CPU metric collector — usage % (user, system, iowait, steal, idle), per-core breakdown, load average (1m, 5m, 15m) | Development | 8 | SP23-02 |
| **SP23-04** | Implement RAM metric collector — total, used, available, free, buffer/cache, swap total/used/free, memory pressure | Development | 6 | SP23-02 |
| **SP23-05** | Implement Disk I/O metric collector — read/write ops/sec, read/write bytes/sec, average queue depth, average wait time, iowait % | Development | 8 | SP23-02 |
| **SP23-06** | Implement Disk Space metric collector — total, used, available, usage % per mount point; inode usage | Development | 6 | SP23-02 |
| **SP23-07** | Implement Network Throughput collector — bytes in/out per second, packets in/out per second, error/drop counts per interface | Development | 8 | SP23-02 |
| **SP23-08** | Implement Network Latency collector — ICMP RTT to configurable targets (histogram), TCP connect time, DNS resolution time, HTTP request latency | Development | 8 | SP23-02 |
| **SP23-09** | Implement Bandwidth Utilization collector — utilization % against known link capacity, saturation detection | Development | 6 | SP23-02 |
| **SP23-10** | Implement Narad custom metrics — strategy_executions, strategy_pnl, agent_uptime_seconds, agent_heartbeat_timestamp, agent_task_queue_depth, connector_messages_processed, connector_connection_status | Development | 10 | SP23-02 |
| **SP23-11** | Expose Prometheus `/metrics` endpoint on NCC — HTTP handler with proper content-type, metric serialization in Prometheus exposition format | Development | 6 | SP23-02, SP23-10 |
| **SP23-12** | Expose Prometheus `/metrics` endpoint on Narad Agent — lightweight HTTP server on agent with system + custom metrics | Development | 8 | SP23-02, SP23-10 |
| **SP23-13** | Build Prometheus Configuration Generator — dynamic scrape target discovery from NCC agent registry, scrape interval config, relabeling rules | Development | 10 | SP23-11 |
| **SP23-14** | Implement Prometheus hot-reload — file-based configuration with SIGHUP or HTTP reload endpoint trigger on NCC agent changes | Development | 6 | SP23-13 |
| **SP23-15** | Build Grafana Dashboard: System Overview — CPU, RAM, Disk, Network panels with time series, gauges, and stat panels | Development | 8 | SP23-13 |
| **SP23-16** | Build Grafana Dashboard: Agent Health — agent uptime, heartbeat status, task queue, CPU/RAM per agent | Development | 6 | SP23-13 |
| **SP23-17** | Build Grafana Dashboard: Strategy Performance — P&L over time, execution count, win/loss ratio, drawdown | Development | 6 | SP23-13 |
| **SP23-18** | Build Grafana Dashboard: Database Health — connection pool, query latency, error rate, replication lag | Development | 6 | SP23-13 |
| **SP23-19** | Build Grafana Dashboard: Alert Overview — active alerts, alert history, alert frequency by severity | Development | 4 | SP23-13 |
| **SP23-20** | Build Grafana Dashboard: NCC Cluster Status — cluster member status, leader election events, sync status | Development | 6 | SP23-13 |
| **SP23-21** | Build Real-Time Monitoring Dashboard in Web Console — React component with metric selector, line/bar/gauge charts, WebSocket live updates | Development | 14 | SP23-11 |
| **SP23-22** | Implement Custom Metric Definition API — REST API for derived metrics: expression parsing, validation, evaluation engine | Development | 10 | SP23-02 |
| **SP23-23** | Implement Threshold Alerting Engine — metric threshold evaluation at scrape time, hysteresis (flap detection), severity mapping, Alertmanager rule generation | Development | 12 | SP23-02 |
| **SP23-24** | Implement Metric Retention Manager — Prometheus TSDB retention configuration, downsampling rules, compaction schedule | Development | 6 | SP23-13 |
| **SP23-25** | Write unit tests for all metric collectors (with mock system stats providers) | Testing | 10 | SP23-03 through SP23-10 |
| **SP23-26** | Write integration tests — Prometheus scrape verification, metric type validation, label consistency | Testing | 8 | SP23-11, SP23-12 |
| **SP23-27** | Write Grafana dashboard validation tests — JSON schema validation, panel query correctness | Testing | 6 | SP23-15 through SP23-20 |
| **SP23-28** | Performance tests — metric collection overhead on agent (<3% CPU, <50MB RAM), Prometheus scrape latency, dashboard render performance | Testing | 6 | SP23-03 through SP23-12 |
| **SP23-29** | Write Metrics Collection Architecture Guide | Documentation | 6 | SP23-01 |
| **SP23-30** | Write Prometheus + Grafana Integration and Dashboard Configuration Guides | Documentation | 6 | SP23-13 through SP23-20 |
| **SP23-31** | Write Custom Metric Definition and Threshold Alerting Guides | Documentation | 4 | SP23-22, SP23-23 |

---

## 6. Metric Collection Architecture

### 6.1 Data Flow
```
┌──────────┐    ┌──────────┐    ┌──────────┐
│ Agent 1  │    │ Agent 2  │    │ Agent N  │
│ /metrics │    │ /metrics │    │ /metrics │
└────┬─────┘    └────┬─────┘    └────┬─────┘
     │               │               │
     │  HTTP scrape (pull, 15s default interval)  │
     │               │               │
     ▼               ▼               ▼
┌──────────────────────────────────────────────┐
│              Prometheus Server               │
│  ┌────────────────────────────────────────┐ │
│  │         TSDB (Time Series DB)          │ │
│  │  Retention: 7d raw, 30d 1m, 365d 1h   │ │
│  └────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────┐ │
│  │        Alert Rule Evaluator            │ │
│  └────────────────────────────────────────┘ │
└──────────────────────┬───────────────────────┘
                       │
                       │ PromQL queries
                       ▼
         ┌─────────────────────────┐
         │      Grafana            │
         │  (Dashboard Renderer)   │
         └─────────────────────────┘
                       │
                       │ WebSocket (live metrics)
                       ▼
         ┌─────────────────────────┐
         │  Narad Web Console      │
         │  (Real-Time Dashboard)  │
         └─────────────────────────┘
```

### 6.2 Metric Naming Convention
All Narad metrics follow the convention:
```
narad_{component}_{metric_name}_{unit}
```

Examples:
- `narad_agent_cpu_usage_percent` (gauge, labels: agent_id, core)
- `narad_ncc_http_request_duration_seconds` (histogram, labels: endpoint, method, status_code)
- `narad_strategy_pnl_absolute` (gauge, labels: strategy_id, strategy_name)
- `narad_connector_messages_total` (counter, labels: connector_id, connector_type, direction)
- `narad_database_pool_active_connections` (gauge, labels: db_type, db_instance)
- `narad_log_ingestion_rate_bytes_per_second` (gauge, labels: source)

### 6.3 Label Taxonomy
| Label | Description | Example Values |
|---|---|---|
| `instance` | Host:port of the metrics source | `agent-01:9091` |
| `job` | Logical group of targets | `narad-agent`, `narad-ncc` |
| `agent_id` | Unique agent identifier | `ag-prod-mum-001` |
| `ncc_id` | NCC cluster member ID | `ncc-primary-01` |
| `strategy_id` | Strategy unique ID | `st-ema-cross-btc` |
| `connector_id` | Connector instance ID | `cn-kite-zerodha-01` |
| `db_type` | Database type | `postgresql`, `redis`, `mysql` |
| `severity` | Alert severity | `warning`, `critical` |

---

## 7. Prometheus Integration Details

### 7.1 Auto-Generated prometheus.yml Structure
```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s
  external_labels:
    cluster: narad-production
    environment: production

scrape_configs:
  - job_name: narad-ncc
    metrics_path: /metrics
    static_configs:
      - targets: ['ncc-primary:9090', 'ncc-secondary:9090']
        labels:
          component: ncc

  - job_name: narad-agents
    metrics_path: /metrics
    narad_sd_configs:            # Custom Narad Service Discovery
      - ncc_endpoint: https://ncc-primary:9090/api/v1/agents
        refresh_interval: 30s
    relabel_configs:
      - source_labels: [__meta_narad_agent_id]
        target_label: agent_id
      - source_labels: [__meta_narad_agent_status]
        target_label: agent_status

  - job_name: narad-connectors
    metrics_path: /metrics
    narad_sd_configs:
      - ncc_endpoint: https://ncc-primary:9090/api/v1/connectors
        refresh_interval: 60s

rule_files:
  - /etc/prometheus/rules/narad_alerts.yml

alerting:
  alertmanagers:
    - static_configs:
        - targets: ['alertmanager:9093']
```

### 7.2 Default Scrape Intervals
| Target | Interval | Timeout |
|---|---|---|
| NCC instances | 15 seconds | 10 seconds |
| Agents | 30 seconds | 15 seconds |
| Connectors | 30 seconds | 15 seconds |
| Database instances | 15 seconds | 10 seconds |
| Pushgateway | On push | N/A |

### 7.3 Pushgateway Usage
Short-lived agent tasks that complete before a scrape cycle use the Prometheus Pushgateway:
```
Agent Task → Collect Metrics → POST to Pushgateway → Prometheus scrapes Pushgateway
```

Pushgateway is configured at `http://pushgateway:9091` with job name `narad-agent-short-tasks`.

---

## 8. Grafana Dashboard Templates

### 8.1 System Overview Dashboard
| Panel | Chart Type | PromQL Query |
|---|---|---|
| CPU Usage % | Time series | `avg by(agent_id)(rate(narad_agent_cpu_usage_percent[5m]))` |
| RAM Usage | Gauge | `narad_agent_ram_used_bytes / narad_agent_ram_total_bytes * 100` |
| Disk Usage % | Gauge (per mount) | `(narad_agent_disk_used_bytes / narad_agent_disk_total_bytes) * 100` |
| Disk I/O Throughput | Time series (dual axis) | `rate(narad_agent_disk_read_bytes[5m])` + `rate(narad_agent_disk_write_bytes[5m])` |
| Network Throughput | Time series | `rate(narad_agent_network_bytes_total{direction="in"}[5m])` |
| Network Latency (p95) | Time series | `histogram_quantile(0.95, rate(narad_agent_network_latency_seconds_bucket[5m]))` |

### 8.2 Agent Health Dashboard
| Panel | Chart Type | PromQL Query |
|---|---|---|
| Agent Status | Stat | `narad_agent_up` (1=up, 0=down) |
| Uptime | Stat | `narad_agent_uptime_seconds / 3600` (hours) |
| Last Heartbeat Age | Stat | `time() - narad_agent_heartbeat_timestamp` |
| Task Queue Depth | Time series | `narad_agent_task_queue_depth` |
| Agent CPU % | Stat (per agent) | `narad_agent_cpu_usage_percent` |
| Agent Memory MB | Stat (per agent) | `narad_agent_ram_used_bytes / 1024 / 1024` |
| Deployed Strategies | Table | `count by(agent_id)(narad_strategy_executions_total)` |

### 8.3 Strategy Performance Dashboard
| Panel | Chart Type | PromQL Query |
|---|---|---|
| Cumulative P&L | Time series | `narad_strategy_pnl_absolute` |
| Win Rate % | Stat | `sum(rate(narad_strategy_trades_total{result="win"}[1d])) / sum(rate(narad_strategy_trades_total[1d])) * 100` |
| Trade Count | Bar chart | `increase(narad_strategy_trades_total[1d])` |
| Max Drawdown | Stat | `narad_strategy_max_drawdown_percent` |
| Sharpe Ratio | Stat | `narad_strategy_sharpe_ratio` |
| Signal Count | Time series | `rate(narad_strategy_signals_total[5m])` |

---

## 9. Real-Time Dashboard

### 9.1 Web Console Component Architecture
```
RealTimeDashboard
├── MetricSelector                // Search, browse, favorite metrics
├── TimeRangePicker               // Last 5m, 15m, 1h, 6h, 24h, Custom
├── DashboardGrid
│   ├── MetricCard                 // Single metric with gauge/sparkline
│   │   ├── GaugeChart
│   │   └── SparklineChart
│   ├── TimeSeriesPanel            // Full time series chart
│   │   └── TimeSeriesChart (uPlot/Canvas)
│   └── AlertPanel                 // Active alerts with severity badges
└── WebSocketConnection            // Manages live data stream
```

### 9.2 WebSocket Protocol
```
Client → Server: { "type": "subscribe", "metrics": ["narad_agent_cpu_usage_percent", "narad_agent_ram_used_bytes"], "interval_ms": 2000 }
Server → Client: { "type": "metric_update", "timestamp": "2026-07-18T10:30:00Z", "metrics": { "narad_agent_cpu_usage_percent": 45.2, "narad_agent_ram_used_bytes": 8589934592 } }
```

---

## 10. Custom Metrics

### 10.1 Custom Metric Definition API
```
POST /api/v1/metrics/custom
{
  "name": "strategy_pnl_percent",
  "expression": "(current_value - initial_value) / initial_value * 100",
  "source_metrics": ["strategy_current_value", "strategy_initial_value"],
  "labels": ["strategy_id"],
  "evaluation_interval_seconds": 60,
  "description": "Strategy P&L as percentage of initial capital"
}
```

### 10.2 Supported Expression Operators
- Arithmetic: `+`, `-`, `*`, `/`, `%`
- Comparison: `>`, `<`, `>=`, `<=`, `==`, `!=`
- Logical: `AND`, `OR`, `NOT`
- Functions: `abs()`, `rate()`, `delta()`, `avg()`, `moving_avg(n)`, `pct_change()`

---

## 11. Threshold Alerting

### 11.1 Threshold Configuration
```yaml
thresholds:
  - metric: narad_agent_cpu_usage_percent
    warning: 80        # >80% for 5m → warning
    critical: 95       # >95% for 2m → critical
    evaluation_window: 2m
    hysteresis: 5      # Alert clears when drops below threshold - hysteresis%

  - metric: narad_agent_ram_usage_percent
    warning: 85
    critical: 95
    evaluation_window: 2m

  - metric: narad_agent_disk_usage_percent
    warning: 80
    critical: 90
    evaluation_window: 5m

  - metric: narad_agent_network_latency_ms
    warning: 100       # p95 > 100ms
    critical: 500      # p95 > 500ms
    evaluation_window: 5m

  - metric: narad_strategy_drawdown_percent
    warning: 10
    critical: 20
    evaluation_window: 1m
```

### 11.2 Hysteresis Mechanism
To prevent alert flapping when a metric oscillates around a threshold:
- Alert triggers when value > threshold for `evaluation_window`.
- Alert clears when value < (threshold - hysteresis%) for `evaluation_window`.
- Example: CPU warning at 80%. Alert triggers at >80% for 2 min. Alert clears at <75% for 2 min.

---

## 12. Exit Criteria Checklist

- [x] Metrics Registry implemented with Counter, Gauge, Histogram, Summary types
- [x] All system metric collectors (CPU, RAM, Disk I/O, Disk Space, Network Throughput, Network Latency, Bandwidth) functional on Linux, macOS, and Windows
- [x] Narad custom metrics implemented and exposable via `/metrics` endpoint
- [x] Prometheus `/metrics` endpoint operational on NCC and all agents
- [x] Prometheus Configuration Generator creates valid scrape config with all registered agents
- [x] Prometheus hot-reload triggered on agent registration/deregistration
- [x] All 6 Grafana dashboards importable and displaying correct data
- [x] Real-Time Dashboard in Web Console functional with WebSocket live updates
- [x] Custom Metric Definition API supports CRUD with expression validation
- [x] Threshold Alerting Engine generates valid Alertmanager rules
- [x] Hysteresis prevents alert flapping (tested with oscillating metrics)
- [x] Metric Retention Manager configures correct Prometheus retention periods
- [x] Metric collection overhead <3% CPU and <50MB RAM on agent
- [x] Unit tests ≥ 85% coverage for metric collectors
- [x] Integration tests pass (Prometheus scrape, metric type validation)
- [x] Performance tests pass (overhead within limits)
- [x] All documentation guides completed
- [x] No critical or high severity bugs

---

## 13. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Backend Developer (Lead)** | 1 | Metrics Registry, Prometheus integration, configuration generator |
| **Backend Developer** | 2 | System metric collectors (Linux, macOS, Windows), custom metrics, threshold alerting |
| **Frontend Developer** | 1 | Real-Time Dashboard in Web Console, WebSocket integration, chart components |
| **DevOps / SRE** | 1 | Grafana dashboards, Prometheus deployment, metric retention, performance testing |
| **QA Engineer** | 1 | Unit tests, integration tests, dashboard validation, performance benchmarks |
| **Technical Writer** | 0.5 | Architecture guide, integration guide, dashboard configuration guide |

**Total Team Size:** 6.5 FTE

---

## 14. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R23-01** | High cardinality labels causing Prometheus performance degradation | Medium | High | Enforce label cardinality limits. Block labels from unbounded sources (e.g., user IDs, IPs). Use relabeling to drop high-cardinality labels. Monitor TSDB size growth. |
| **R23-02** | Metric collection overhead impacting agent performance | Medium | Medium | Use efficient system stat collection libraries (gopsutil). Sample at 15-30 second intervals. Offload aggregation to Prometheus. Benchmark on minimum-spec agents. |
| **R23-03** | Cross-platform metric collection differences (Linux vs. Windows vs. macOS) | Medium | Medium | Abstract OS-specific collectors behind a common interface. Implement fallback collectors where native metrics unavailable. Test on all 3 platforms in CI. |
| **R23-04** | Prometheus TSDB storage exhaustion | Medium | High | Implement strict retention policies. Configure TSDB size limits. Monitor storage usage and trigger alerts at 80% capacity. Implement downsampling pipeline. |
| **R23-05** | WebSocket connection drops for real-time dashboard | Low | Medium | Implement automatic reconnection with exponential backoff. Cache last known metric values for display during disconnection. Show connection status indicator. |
| **R23-06** | Metric naming collisions between Narad and third-party exporters | Low | Medium | All Narad metrics use `narad_` prefix. Namespace metrics by component. Document naming convention clearly. |

---

## 15. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP23-01: Architecture design, metric model, collection patterns | Architecture |
| **Day 2** | SP23-02: Metrics Registry — Counter, Gauge, Histogram, Summary | Registry |
| **Day 3** | SP23-03 (complete): CPU collector; SP23-04 (complete): RAM collector | System Metrics |
| **Day 4** | SP23-05 (complete): Disk I/O; SP23-06 (complete): Disk Space | System Metrics |
| **Day 5** | SP23-07 (complete): Network Throughput; SP23-08 (complete): Network Latency; SP23-09 (complete): Bandwidth | System Metrics |
| **Day 6** | SP23-10: Narad custom metrics implementation | Custom Metrics |
| **Day 7** | SP23-11, SP23-12: `/metrics` endpoints on NCC and Agent | Prometheus Endpoint |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP23-13, SP23-14: Prometheus config generator + hot-reload | Prometheus |
| **Day 9** | SP23-15, SP23-16, SP23-17: Grafana dashboards — System, Agent, Strategy | Grafana Dashboards |
| **Day 10** | SP23-18, SP23-19, SP23-20: Grafana dashboards — DB Health, Alerts, NCC Cluster | Grafana Dashboards |
| **Day 11** | SP23-21: Real-Time Dashboard in Web Console | Frontend Dashboard |
| **Day 12** | SP23-22: Custom Metric Definition API; SP23-23: Threshold Alerting Engine | Custom Metrics, Alerts |
| **Day 13** | SP23-24: Metric Retention; SP23-25 through SP23-28: Testing | Retention, Testing |
| **Day 14** | SP23-29, SP23-30, SP23-31: Documentation; Final testing and bug fixes | Docs, Polish |

---

## 16. Notes

1. **Prometheus is an external dependency.** Narad should generate Prometheus configuration but not manage the Prometheus process itself. Provide Docker Compose and Kubernetes manifests for reference deployment.

2. **Grafana dashboards are provisioned via files** (JSON in `/etc/grafana/provisioning/dashboards/`). The Narad deployment includes these files and a dashboard provisioning configuration.

3. **Windows metric collection uses WMI** (Windows Management Instrumentation) via the `wmi` Go package. Linux uses `/proc` and `/sys` filesystems. macOS uses `sysctl` and IOKit.

4. **Metric collection on the agent must be lightweight.** If an agent is resource-constrained (e.g., Raspberry Pi), the collection interval can be increased to 60 seconds or collection can be disabled entirely.

5. **Custom metrics defined via the API are evaluated server-side** by the NCC. The evaluation engine uses a safe expression evaluator with no external code execution risk.

6. **All Prometheus metric names, label names, and help strings must follow** the Prometheus best practices: snake_case, base units (seconds, bytes, ratios 0-1), and meaningful help text.

7. **The real-time dashboard uses WebSocket** for push updates, but the WebSocket is sourced from NCC's internal metrics registry (in-memory), not directly from Prometheus. This provides sub-second latency for the dashboard.

8. **Metric retention is managed by Prometheus flags** `--storage.tsdb.retention.time` and `--storage.tsdb.retention.size`. Narad configures these flags in the generated configuration and monitors TSDB size.

9. **Alertmanager is configured as a separate component** — its integration details are covered in Sprint 25 (Alert Engine).

10. **All metric labels must be sanitized** — no special characters except underscores and lowercase alphanumeric. Label values must be limited to 1024 characters.
