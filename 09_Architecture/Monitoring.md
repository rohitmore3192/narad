# Narad Monitoring Architecture

## Table of Contents

1. [Monitoring Stack](#monitoring-stack)
2. [Metrics to Collect](#metrics-to-collect)
3. [Prometheus Scrape Configuration](#prometheus-scrape-configuration)
4. [Grafana Dashboard Descriptions](#grafana-dashboard-descriptions)
5. [Alert Rules](#alert-rules)
6. [Log Aggregation with Loki](#log-aggregation-with-loki)
7. [Distributed Tracing](#distributed-tracing)
8. [Synthetic Monitoring](#synthetic-monitoring)
9. [SLI/SLO Definitions](#sli-slo-definitions)
10. [Monitoring Dashboards List](#monitoring-dashboards-list)

---

## Monitoring Stack

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                        DATA SOURCES                                   │
│                                                                       │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────────┐    │
│  │NCC Pods  │  │PostgreSQL│  │  Redis   │  │   Agent Nodes    │    │
│  │(3 pods)  │  │  (1-3)   │  │  (1-3)   │  │   (100+ nodes)   │    │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────────┬─────────┘    │
│       │              │              │                  │              │
│       │  /metrics    │  exporter   │  exporter        │  /metrics    │
│       ▼              ▼              ▼                  ▼              │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                     SCRAPE LAYER                              │    │
│  │  ┌──────────────────────────────────────────────────────┐   │    │
│  │  │               Prometheus (HA Pair)                     │   │    │
│  │  │  - Scrapes /metrics every 15s                          │   │    │
│  │  │  - Remote write to Thanos/Mimir for long-term storage  │   │    │
│  │  │  - Alert evaluation every 30s                          │   │    │
│  │  └──────────────┬───────────────────────────────────────┘   │    │
│  └─────────────────┼───────────────────────────────────────────┘    │
│                    │                                                  │
│                    ▼                                                  │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                   VISUALIZATION & ALERTING                    │    │
│  │                                                                │    │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────────────┐   │    │
│  │  │ Grafana  │  │AlertManager│  │   PagerDuty / Slack     │   │    │
│  │  │ (Dash)   │  │ (Routing) │  │   (Notifications)       │   │    │
│  │  └──────────┘  └──────────┘  └──────────────────────────┘   │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                                                                       │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                      LOGS & TRACES                            │    │
│  │                                                                │    │
│  │  ┌──────────┐  ┌──────────────────────┐  ┌──────────────┐   │    │
│  │  │  Loki    │  │  OpenTelemetry       │  │   Jaeger     │   │    │
│  │  │ (Logs)   │  │  Collector           │  │  (Traces)    │   │    │
│  │  └──────────┘  └──────────────────────┘  └──────────────┘   │    │
│  └─────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────┘
```

### Component Versions

| Component | Version | Purpose | HA Mode |
|-----------|---------|---------|---------|
| Prometheus | 2.52+ | Metrics collection, alert evaluation | HA pair with Thanos |
| Thanos | 0.36+ | Long-term metrics storage, global query view | Dedicated Thanos cluster |
| Grafana | 11.0+ | Visualization, dashboarding, alerting UI | HA (2 replicas + shared DB) |
| AlertManager | 0.27+ | Alert deduplication, grouping, routing | HA cluster (3 replicas) |
| Loki | 3.1+ | Log aggregation, indexing, querying | Microservices mode (HA) |
| OpenTelemetry Collector | 0.100+ | Telemetry collection, processing, export | Deployment per cluster |
| Jaeger | 1.55+ | Distributed tracing storage and UI | HA (Cassandra backend) |
| Promtail | 3.1+ | Log tailing agent per node | DaemonSet |
| Node Exporter | 1.8+ | Host-level metrics | DaemonSet |
| kube-state-metrics | 2.12+ | Kubernetes object metrics | Deployment |
| PostgreSQL Exporter | 0.15+ | PostgreSQL metrics | Sidecar to PostgreSQL |
| Redis Exporter | 1.60+ | Redis metrics | Sidecar to Redis |

---

## Metrics to Collect

### System Metrics

| Category | Metric | Source | Description |
|----------|--------|--------|-------------|
| **CPU** | `node_cpu_seconds_total` | Node Exporter | CPU time by mode (user, system, iowait, idle) |
| **CPU** | `container_cpu_usage_seconds_total` | cAdvisor | Container CPU usage |
| **CPU** | `process_cpu_seconds_total` | Application | Process-level CPU |
| **Memory** | `node_memory_MemAvailable_bytes` | Node Exporter | Available system memory |
| **Memory** | `container_memory_working_set_bytes` | cAdvisor | Container memory usage |
| **Memory** | `go_memstats_alloc_bytes` | Go runtime | Go heap allocation |
| **Disk** | `node_filesystem_avail_bytes` | Node Exporter | Available filesystem space |
| **Disk** | `node_disk_io_time_seconds_total` | Node Exporter | Disk I/O utilization |
| **Disk** | `node_disk_read_bytes_total` / `_write` | Node Exporter | Disk throughput |
| **Network** | `node_network_receive_bytes_total` | Node Exporter | Network bytes received |
| **Network** | `node_network_transmit_bytes_total` | Node Exporter | Network bytes transmitted |
| **Network** | `node_network_tcp_connections` | Node Exporter | TCP connection count |

### Application Metrics (NCC)

| Category | Metric Name | Type | Labels | Description |
|----------|-------------|------|--------|-------------|
| **HTTP** | `narad_http_requests_total` | Counter | method, path, status | Total HTTP requests |
| **HTTP** | `narad_http_request_duration_seconds` | Histogram | method, path, status | Request latency distribution |
| **HTTP** | `narad_http_requests_in_flight` | Gauge | - | Concurrent in-flight requests |
| **HTTP** | `narad_http_response_size_bytes` | Histogram | method, path | Response size distribution |
| **gRPC** | `narad_grpc_requests_total` | Counter | service, method, status | Total gRPC calls |
| **gRPC** | `narad_grpc_request_duration_seconds` | Histogram | service, method | gRPC call latency |
| **gRPC** | `narad_grpc_streams_active` | Gauge | service | Active gRPC streams |
| **Agent** | `narad_agents_connected` | Gauge | - | Currently connected agents |
| **Agent** | `narad_agents_total` | Gauge | status | Agent count by status |
| **Agent** | `narad_agent_heartbeat_latency_seconds` | Histogram | agent_id | Agent heartbeat round-trip time |
| **Agent** | `narad_agent_reconnects_total` | Counter | agent_id | Agent reconnection count |
| **Task** | `narad_tasks_total` | Counter | status, type | Task count by status |
| **Task** | `narad_task_duration_seconds` | Histogram | type | Task execution duration |
| **Task** | `narad_tasks_pending` | Gauge | - | Tasks waiting for execution |
| **Task** | `narad_tasks_running` | Gauge | - | Currently executing tasks |
| **Task** | `narad_task_retries_total` | Counter | task_id | Task retry count |
| **Database** | `narad_db_queries_total` | Counter | operation, table | Database query count |
| **Database** | `narad_db_query_duration_seconds` | Histogram | operation, table | Query execution time |
| **Database** | `narad_db_connections_open` | Gauge | state | Open DB connections |
| **Database** | `narad_db_connections_wait_count` | Counter | - | Connections that waited |
| **Redis** | `narad_redis_commands_total` | Counter | command | Redis command count |
| **Redis** | `narad_redis_command_duration_seconds` | Histogram | command | Redis command latency |
| **Redis** | `narad_redis_pool_hits_total` | Counter | - | Connection pool hits |
| **Redis** | `narad_redis_pool_misses_total` | Counter | - | Connection pool misses |
| **Auth** | `narad_auth_requests_total` | Counter | result | Authentication attempts |
| **Auth** | `narad_auth_token_refreshes_total` | Counter | - | JWT refresh attempts |

### Business Metrics

| Metric Name | Type | Description |
|-------------|------|-------------|
| `narad_business_users_active` | Gauge | Active users in last 24h |
| `narad_business_organizations_total` | Gauge | Total organizations |
| `narad_business_tasks_completed_daily` | Counter | Tasks completed per day |
| `narad_business_agents_online_daily` | Gauge | Unique agents online today |
| `narad_business_failures_daily` | Counter | Task failures per day |
| `narad_business_license_utilization` | Gauge | License seat utilization percentage |

### Database Metrics (PostgreSQL Exporter)

| Metric | Alert Threshold |
|--------|----------------|
| `pg_stat_database_numbackends` | > 80% of max_connections |
| `pg_stat_database_xact_commit` | Monitoring trend |
| `pg_stat_database_blks_hit / (blks_hit + blks_read)` | < 95% cache hit ratio |
| `pg_stat_replication_lag_bytes` | > 5 MB |
| `pg_locks_count` | > 1000 |
| `pg_database_size_bytes` | > 80% of disk |
| `pg_stat_activity_max_tx_duration_seconds` | > 3600 (1 hour) |

### Redis Metrics (Redis Exporter)

| Metric | Alert Threshold |
|--------|----------------|
| `redis_connected_clients` | > 10000 |
| `redis_used_memory_bytes / redis_maxmemory_bytes` | > 80% |
| `redis_memory_fragmentation_ratio` | > 1.5 |
| `redis_keyspace_hits / (hits + misses)` | < 90% |
| `redis_rejected_connections_total` | > 0 |
| `redis_instantaneous_ops_per_sec` | Monitoring trend |
| `redis_evicted_keys_total` | > 0 (indicates OOM) |

---

## Prometheus Scrape Configuration

### Global Configuration

```yaml
global:
  scrape_interval: 15s
  scrape_timeout: 10s
  evaluation_interval: 30s
  external_labels:
    cluster: narad-production
    region: us-east-1
    environment: production

rule_files:
  - /etc/prometheus/rules/narad-alerts.yml
  - /etc/prometheus/rules/narad-slos.yml
  - /etc/prometheus/rules/kubernetes-alerts.yml
```

### Scrape Jobs

```yaml
scrape_configs:
  # NCC Application Metrics
  - job_name: narad-ncc
    metrics_path: /metrics
    scheme: http
    kubernetes_sd_configs:
      - role: pod
        namespaces:
          names: [narad]
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_app]
        regex: narad
        action: keep
      - source_labels: [__meta_kubernetes_pod_label_component]
        regex: ncc
        action: keep
      - source_labels: [__meta_kubernetes_pod_name]
        target_label: pod
      - source_labels: [__meta_kubernetes_pod_ip]
        target_label: __address__
        replacement: ${1}:9091
    metric_relabel_configs:
      - source_labels: [__name__]
        regex: narad_.*
        action: keep

  # Agent Node Metrics
  - job_name: narad-agents
    metrics_path: /metrics
    scheme: http
    kubernetes_sd_configs:
      - role: pod
        namespaces:
          names: [narad]
    relabel_configs:
      - source_labels: [__meta_kubernetes_pod_label_component]
        regex: agent
        action: keep
      - source_labels: [__meta_kubernetes_pod_name]
        target_label: agent

  # PostgreSQL Exporter
  - job_name: postgres
    static_configs:
      - targets:
          - postgres-exporter.narad.svc.cluster.local:9187
    relabel_configs:
      - target_label: service
        replacement: postgresql

  # Redis Exporter
  - job_name: redis
    static_configs:
      - targets:
          - redis-exporter.narad.svc.cluster.local:9121
    relabel_configs:
      - target_label: service
        replacement: redis

  # Node Exporter (Kubernetes Nodes)
  - job_name: node-exporter
    scheme: http
    kubernetes_sd_configs:
      - role: node
    relabel_configs:
      - action: labelmap
        regex: __meta_kubernetes_node_label_(.+)
      - target_label: __address__
        replacement: kubernetes.default.svc:443
      - source_labels: [__meta_kubernetes_node_name]
        regex: (.+)
        target_label: __metrics_path__
        replacement: /api/v1/nodes/${1}/proxy/metrics

  # kube-state-metrics
  - job_name: kube-state-metrics
    static_configs:
      - targets:
          - kube-state-metrics.kube-system.svc.cluster.local:8080

  # Kubernetes API Server
  - job_name: kubernetes-apiservers
    scheme: https
    tls_config:
      ca_file: /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
      insecure_skip_verify: false
    bearer_token_file: /var/run/secrets/kubernetes.io/serviceaccount/token
    kubernetes_sd_configs:
      - role: endpoints
        namespaces:
          names: [default]
    relabel_configs:
      - source_labels: [__meta_kubernetes_service_name]
        regex: kubernetes
        action: keep

  # cAdvisor (Container Metrics)
  - job_name: cadvisor
    scheme: https
    tls_config:
      ca_file: /var/run/secrets/kubernetes.io/serviceaccount/ca.crt
      insecure_skip_verify: true
    bearer_token_file: /var/run/secrets/kubernetes.io/serviceaccount/token
    kubernetes_sd_configs:
      - role: node
    relabel_configs:
      - target_label: __address__
        replacement: kubernetes.default.svc:443
      - source_labels: [__meta_kubernetes_node_name]
        regex: (.+)
        target_label: __metrics_path__
        replacement: /api/v1/nodes/${1}/proxy/metrics/cadvisor
```

### Remote Write (Long-Term Storage)

```yaml
remote_write:
  - url: "http://thanos-receive.narad-monitoring.svc:19291/api/v1/receive"
    write_relabel_configs:
      - source_labels: [__name__]
        regex: narad_.*
        action: keep
    queue_config:
      max_samples_per_send: 5000
      capacity: 25000
      max_shards: 200
      min_shards: 1
      batch_send_deadline: 5s
```

---

## Grafana Dashboard Descriptions

### Dashboard: Narad NCC Overview

**UID:** `narad-ncc-overview`
**Purpose:** High-level operational view of the Narad Control Center.

| Panel | Type | Query | Description |
|-------|------|-------|-------------|
| NCC Pod Status | Stat | `kube_pod_status_ready{namespace="narad", pod=~"narad-ncc.*"}` | Number of ready NCC pods |
| API Request Rate | Graph | `rate(narad_http_requests_total[5m])` | HTTP requests per second |
| API Latency (p50/p95/p99) | Graph | `histogram_quantile(0.95, rate(narad_http_request_duration_seconds_bucket[5m]))` | API latency percentiles |
| API Error Rate | Graph | `rate(narad_http_requests_total{status=~"5.."}[5m]) / rate(narad_http_requests_total[5m])` | 5xx error percentage |
| Active Agents | Stat | `narad_agents_connected` | Currently connected agents |
| Agent Connection Trend | Graph | `narad_agents_connected` | Agent count over time |
| Tasks Per Minute | Graph | `rate(narad_tasks_total[5m])` | Task throughput |
| Pending Tasks | Stat | `narad_tasks_pending` | Tasks in queue |
| CPU Usage (per pod) | Graph | `rate(container_cpu_usage_seconds_total{pod=~"narad-ncc.*"}[5m])` | CPU per NCC pod |
| Memory Usage (per pod) | Graph | `container_memory_working_set_bytes{pod=~"narad-ncc.*"}` | Memory per NCC pod |
| DB Connection Pool | Graph | `narad_db_connections_open` | Open database connections |
| Redis Command Rate | Graph | `rate(narad_redis_commands_total[5m])` | Redis operations per second |

### Dashboard: Narad Agent Fleet

**UID:** `narad-agent-fleet`
**Purpose:** Monitor all connected agents and their health.

| Panel | Type | Description |
|-------|------|-------------|
| Agent Count by Status | Pie Chart | Online / Offline / Error / Idle breakdown |
| Agent Connection Map | Geomap | Geographic distribution of agents |
| Agent Heartbeat Latency Heatmap | Heatmap | Latency distribution across agents |
| Agent Reconnect Rate | Graph | Reconnections per minute |
| Top 10 Agents by Tasks Executed | Table | Most active agents |
| Agent Version Distribution | Bar Gauge | Agent versions deployed |
| Agent Disk Usage | Graph | Disk usage percentage per agent |
| Agent Memory Usage | Graph | Memory usage per agent |
| Agents with Longest Uptime | Table | Top uptime leaders |
| Recently Disconnected Agents | Table | Agents that disconnected in last hour |

### Dashboard: Narad Task Execution

**UID:** `narad-task-execution`
**Purpose:** Monitor task execution pipeline.

| Panel | Type | Description |
|-------|------|-------------|
| Task Completion Rate | Graph | Tasks completed per minute |
| Task Failure Rate | Graph | Tasks failed per minute |
| Task Execution Duration (p50/p95/p99) | Graph | Time to complete tasks |
| Tasks by Status | Stat | Running, Pending, Completed, Failed counts |
| Tasks by Type | Bar Chart | Distribution by task type |
| Task Queue Depth | Graph | Pending tasks over time |
| Task Retry Rate | Graph | Retries per minute |
| Top 10 Failing Tasks | Table | Tasks with highest failure counts |
| Task Duration by Type | Heatmap | Execution time distribution per type |
| SLI: Task Success Rate (24h) | Gauge | Percent successful tasks |

### Dashboard: Narad Database Performance

**UID:** `narad-database-performance`
**Purpose:** PostgreSQL performance monitoring.

| Panel | Type | Description |
|-------|------|-------------|
| Connections Active | Graph | Active database connections |
| Cache Hit Ratio | Gauge | Block cache hit ratio (target > 95%) |
| Transaction Rate | Graph | Commits + rollbacks per second |
| Replication Lag | Graph | WAL lag in bytes |
| Slow Queries (Top 10) | Table | Queries with highest mean execution time |
| Locks Count | Graph | Active locks over time |
| Database Size | Graph | Total database size over time |
| Dead Tuples | Graph | Dead tuple count per table |
| Index Usage | Table | Index scan vs sequential scan ratio |
| Vacuum Activity | Graph | Auto-vacuum worker count |

### Dashboard: Narad API Performance (RED Method)

**UID:** `narad-api-red`
**Purpose:** RED (Rate, Errors, Duration) monitoring for API endpoints.

| Panel | Type | Description |
|-------|------|-------------|
| Rate by Endpoint | Graph | Requests per second per endpoint |
| Errors by Endpoint | Graph | Error count per endpoint |
| Duration by Endpoint (Heatmap) | Heatmap | Latency distribution per endpoint |
| Slowest Endpoints (p95) | Table | Endpoints ranked by p95 latency |
| Endpoint Status Codes | Pie Chart | Distribution of HTTP status codes |
| Request Size Distribution | Histogram | Request body size distribution |

### Dashboard: Narad SLO Compliance

**UID:** `narad-slo-compliance`
**Purpose:** Track SLO compliance across all services.

| Panel | Type | Description |
|-------|------|-------------|
| Availability SLO (30d) | Gauge | Current availability vs target (99.9%) |
| Latency SLO (30d) | Gauge | p95 latency vs target |
| Error Budget Remaining | Gauge | Remaining error budget for the month |
| Error Budget Burn Rate | Graph | How fast error budget is being consumed |
| SLO by Endpoint | Table | Per-endpoint SLO compliance |
| Multi-window Burn Rate Alerts | Table | Active burn rate alert statuses |

---

## Alert Rules

### Critical Alerts (Sev1 - Immediate PagerDuty)

```yaml
groups:
  - name: narad-critical
    rules:
      - alert: NaradNCCDown
        expr: up{job="narad-ncc"} == 0
        for: 1m
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "NCC pod {{ $labels.pod }} is down"
          description: "NCC pod has been down for more than 1 minute."
          runbook_url: "https://wiki.internal.narad.io/runbooks/ncc-down"

      - alert: NaradDatabaseDown
        expr: pg_up == 0
        for: 1m
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "PostgreSQL is unreachable"
          runbook_url: "https://wiki.internal.narad.io/runbooks/database-down"

      - alert: NaradRedisDown
        expr: redis_up == 0
        for: 1m
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "Redis is unreachable"

      - alert: NaradAPIDown
        expr: avg_over_time(probe_success{job="narad-synthetic"}[5m]) < 0.5
        for: 2m
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "NCC API is responding with less than 50% success rate from synthetic probes"
```

### Warning Alerts (Sev2 - Slack + Email)

```yaml
  - name: narad-warning
    rules:
      - alert: NaradHighErrorRate
        expr: |
          sum(rate(narad_http_requests_total{status=~"5.."}[5m]))
          /
          sum(rate(narad_http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: warning
          slack: "#narad-alerts"
        annotations:
          summary: "High API error rate: {{ $value | humanizePercentage }}"
          description: "5xx error rate is above 5% threshold."

      - alert: NaradHighLatency
        expr: |
          histogram_quantile(0.95,
            rate(narad_http_request_duration_seconds_bucket[5m])
          ) > 1.0
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "API p95 latency > 1 second: {{ $value }}s"

      - alert: NaradAgentDisconnectSpike
        expr: |
          rate(narad_agent_reconnects_total[5m]) > 10
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Agent disconnection spike: {{ $value }} reconnects/min"

      - alert: NaradTaskFailureRateHigh
        expr: |
          rate(narad_tasks_total{status="failed"}[15m])
          /
          rate(narad_tasks_total[15m]) > 0.10
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Task failure rate above 10%: {{ $value | humanizePercentage }}"

      - alert: NaradTaskQueueBuilding
        expr: narad_tasks_pending > 500
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Task queue depth > 500: {{ $value }} tasks pending"

      - alert: NaradHighCPUUsage
        expr: |
          rate(container_cpu_usage_seconds_total{pod=~"narad-ncc.*"}[5m])
          / container_spec_cpu_quota{pod=~"narad-ncc.*"} * 100000 > 80
        for: 15m
        labels:
          severity: warning
        annotations:
          summary: "NCC CPU > 80% for 15 min on {{ $labels.pod }}"

      - alert: NaradHighMemoryUsage
        expr: |
          container_memory_working_set_bytes{pod=~"narad-ncc.*"}
          / container_spec_memory_limit_bytes{pod=~"narad-ncc.*"} > 0.85
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "NCC memory > 85% on {{ $labels.pod }}"

      - alert: NaradDBConnectionPoolNearLimit
        expr: |
          narad_db_connections_open
          / on() group_left() narad_db_max_connections > 0.80
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Database connection pool > 80% utilized"

      - alert: NaradRedisHighMemory
        expr: |
          redis_used_memory_bytes / redis_maxmemory_bytes > 0.80
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "Redis memory > 80% of max"

      - alert: NaradReplicationLag
        expr: pg_stat_replication_lag_bytes > 5242880
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "PostgreSQL replication lag > 5MB"
```

### SLO Burn Rate Alerts

```yaml
  - name: narad-slo-burn
    rules:
      - alert: NaradErrorBudgetBurnFast
        expr: |
          (
            sum(rate(narad_http_requests_total{status=~"5.."}[1h]))
            /
            sum(rate(narad_http_requests_total[1h]))
          ) > 0.02 * 14.4
        for: 1h
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "Error budget burning at 2% rate for 1 hour"
          description: >
            Fast burn: alert if error budget is on track to be exhausted
            in 2 hours (14.4x rate for 1h window).

      - alert: NaradErrorBudgetBurnSlow
        expr: |
          (
            sum(rate(narad_http_requests_total{status=~"5.."}[6h]))
            /
            sum(rate(narad_http_requests_total[6h]))
          ) > 0.02 * 1.0
        for: 3h
        labels:
          severity: warning
        annotations:
          summary: "Error budget burning at sustained rate over 6h"
          description: >
            Slow burn: alert if error budget consumption at
            baseline rate would exhaust budget within 30 days.
```

### Disk and Storage Alerts

```yaml
  - name: narad-storage
    rules:
      - alert: NaradDiskSpaceLow
        expr: |
          node_filesystem_avail_bytes{mountpoint="/"}
          / node_filesystem_size_bytes{mountpoint="/"} < 0.15
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Disk space < 15% on {{ $labels.instance }}"

      - alert: NaradDiskSpaceCritical
        expr: |
          node_filesystem_avail_bytes{mountpoint="/"}
          / node_filesystem_size_bytes{mountpoint="/"} < 0.05
        for: 1m
        labels:
          severity: critical
          pagerduty: "true"
        annotations:
          summary: "Disk space < 5% on {{ $labels.instance }}"

      - alert: NaradVolumeNearCapacity
        expr: |
          node_filesystem_avail_bytes{fstype=~"ext4|xfs"}
          / node_filesystem_size_bytes{fstype=~"ext4|xfs"} < 0.20
        for: 10m
        labels:
          severity: info
        annotations:
          summary: "Volume on {{ $labels.instance }} nearing capacity"
```

### AlertManager Configuration

```yaml
route:
  receiver: default
  group_by: [alertname, severity]
  group_wait: 10s
  group_interval: 5m
  repeat_interval: 4h
  routes:
    - match:
        severity: critical
      receiver: pagerduty-critical
      continue: true
    - match:
        severity: warning
      receiver: slack-warnings
    - match_re:
        alertname: NaradErrorBudgetBurn.*
      receiver: slack-sre

receivers:
  - name: default
    slack_configs:
      - channel: "#narad-alerts"
        title: "{{ .GroupLabels.alertname }}"
        text: "{{ .CommonAnnotations.description }}"

  - name: pagerduty-critical
    pagerduty_configs:
      - routing_key: "{{ .PD_ROUTING_KEY }}"
        severity: critical
        class: "narad-incident"

  - name: slack-warnings
    slack_configs:
      - channel: "#narad-alerts"
        title: "[WARNING] {{ .GroupLabels.alertname }}"

  - name: slack-sre
    slack_configs:
      - channel: "#narad-sre"

inhibit_rules:
  - source_match:
      severity: critical
    target_match:
      severity: warning
    equal: [alertname]
```

---

## Log Aggregation with Loki

### Log Pipeline

```
Application Logs (JSON)
  │
  ▼
┌──────────┐    ┌───────────────┐    ┌──────────┐    ┌──────────┐
│ Promtail │───▶│ Loki Distributor│───▶│Loki Ingester│──▶│ S3/MinIO │
│ (DaemonSet)   │ (Gateway)      │    │ (Worker)    │   │(Long-term)│
└──────────┘    └───────────────┘    └──────────┘    └──────────┘
```

### Promtail Configuration

```yaml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /var/lib/promtail/positions.yaml

clients:
  - url: http://loki-distributor.narad-monitoring.svc:3100/loki/api/v1/push
    batchsize: 409600
    batchwait: 5s
    external_labels:
      cluster: narad-production
      environment: production

scrape_configs:
  # NCC Application Logs
  - job_name: narad-ncc-logs
    kubernetes_sd_configs:
      - role: pod
    pipeline_stages:
      - match:
          selector: '{app="narad", component="ncc"}'
          stages:
            - json:
                expressions:
                  level: level
                  msg: msg
                  ts: ts
                  caller: caller
                  request_id: request_id
                  user_id: user_id
                  duration_ms: duration_ms
                  method: method
                  path: path
                  status: status
            - labels:
                level:
                method:
                path:
                status:
            - timestamp:
                source: ts
                format: RFC3339

  # Agent Logs
  - job_name: narad-agent-logs
    kubernetes_sd_configs:
      - role: pod
    pipeline_stages:
      - match:
          selector: '{component="agent"}'
          stages:
            - json:
                expressions:
                  level: level
                  agent_id: agent_id
                  msg: msg

  # PostgreSQL Logs
  - job_name: postgres-logs
    kubernetes_sd_configs:
      - role: pod
    pipeline_stages:
      - match:
          selector: '{app="narad", component="postgres"}'
          stages:
            - regex:
                expression: '^(?P<ts>\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}.\d{3} \w+),(?P<user>.*?),(?P<db>.*?),.*?,(?P<level>.*?),(?P<msg>.*)$'
            - labels:
                level:
                user:
                db:

  # Nginx Access Logs
  - job_name: nginx-logs
    kubernetes_sd_configs:
      - role: pod
    pipeline_stages:
      - match:
          selector: '{component="nginx"}'
          stages:
            - regex:
                expression: '^(?P<remote_addr>\S+) - (?P<remote_user>\S+) \[(?P<ts>.*?)\] "(?P<method>\S+) (?P<path>\S+) \S+" (?P<status>\d+) (?P<body_bytes>\d+) "(?P<referer>.*?)" "(?P<user_agent>.*?)" (?P<duration>\S+)$'
            - labels:
                status:
                method:
                path:
```

### Loki Configuration

```yaml
auth_enabled: false

server:
  http_listen_port: 3100
  grpc_listen_port: 9095

distributor:
  ring:
    kvstore:
      store: memberlist

ingester:
  lifecycler:
    ring:
      kvstore:
        store: memberlist
      replication_factor: 3
  chunk_idle_period: 30m
  chunk_target_size: 1536000
  max_chunk_age: 1h
  chunk_retain_period: 1m

schema_config:
  configs:
    - from: 2024-01-01
      store: tsdb
      object_store: aws
      schema: v13
      index:
        prefix: narad_loki_index_
        period: 24h

storage_config:
  tsdb_shipper:
    active_index_directory: /loki/index
    cache_location: /loki/cache
  aws:
    s3: s3://us-east-1/narad-loki-logs
    s3forcepathstyle: false
    region: us-east-1

compactor:
  working_directory: /loki/compactor
  shared_store: aws
  retention_enabled: true
  retention_delete_delay: 2h
  delete_request_store: aws

limits_config:
  retention_period: 30d
  max_entries_limit_per_query: 5000
  max_query_series: 500
  max_query_length: 721h
  split_queries_by_interval: 30m
  ingestion_rate_mb: 32
  ingestion_burst_size_mb: 64

ruler:
  storage:
    type: local
    local:
      directory: /loki/rules
  rule_path: /loki/rules-temp
  alertmanager_url: http://alertmanager.narad-monitoring.svc:9093
  ring:
    kvstore:
      store: memberlist
  enable_api: true
```

### Loki LogQL Examples

```logql
-- All error logs from NCC in last hour
{app="narad", component="ncc", level="error"}

-- Slow API requests (> 1 second)
{method="POST", path="/api/v1/tasks"} | json | duration_ms > 1000

-- Count errors by endpoint (last 1 hour)
sum by (path) (rate({component="ncc", level="error"}[1h]))

-- Find logs for a specific request ID
{component="ncc"} |= "req-abc-123-xyz"

-- Agent disconnection logs
{component="agent"} |= "disconnect"

-- Database slow queries
{component="postgres"} |~ "duration: [0-9]{4,}ms"
```

---

## Distributed Tracing

### Architecture

```
┌────────┐    ┌──────────────────┐    ┌──────────────┐    ┌─────────┐
│  NCC   │───▶│ OpenTelemetry    │───▶│   Jaeger     │───▶│ Grafana │
│ (OTEL  │    │ Collector        │    │  (Storage)   │    │ (View)  │
│  SDK)  │    │ (Gateway/Agent)  │    └──────────────┘    └─────────┘
└────────┘    └──────────────────┘
     │                │
     │                ▼
     │         ┌──────────────┐
     └────────▶│  Sampling    │
               │  (10% head)  │
               └──────────────┘
```

### OpenTelemetry Collector Configuration

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
    timeout: 1s
    send_batch_size: 1024

  memory_limiter:
    check_interval: 1s
    limit_mib: 512

  tail_sampling:
    decision_wait: 10s
    policies:
      - name: error-policy
        type: status_code
        status_code:
          status_codes: [ERROR]
      - name: latency-policy
        type: latency
        latency:
          threshold_ms: 1000
      - name: probabilistic
        type: probabilistic
        probabilistic:
          sampling_percentage: 10

exporters:
  jaeger:
    endpoint: jaeger-collector.narad-monitoring.svc:14250
    tls:
      insecure: true

  logging:
    loglevel: debug

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [memory_limiter, batch, tail_sampling]
      exporters: [jaeger, logging]
```

### Instrumentation (Go - NCC)

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/sdk/trace"
    "go.opentelemetry.io/otel/sdk/resource"
    semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func initTracer() (*trace.TracerProvider, error) {
    ctx := context.Background()

    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint("otel-collector:4317"),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, err
    }

    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),
        trace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName("narad-ncc"),
            semconv.ServiceVersion("1.0.0"),
            attribute.String("environment", "production"),
        )),
        trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(0.10))),
    )

    otel.SetTracerProvider(tp)
    return tp, nil
}
```

### Span Attributes Convention

| Span Attribute | Type | Example | Required |
|---------------|------|---------|----------|
| `http.method` | string | `GET`, `POST` | Yes |
| `http.url` | string | `/api/v1/tasks` | Yes |
| `http.status_code` | int | `200`, `500` | Yes |
| `http.route` | string | `/api/v1/tasks/:id` | Yes |
| `user.id` | string | `usr-12345` | Conditional |
| `agent.id` | string | `agt-67890` | Conditional |
| `task.id` | string | `tsk-abc123` | Conditional |
| `db.operation` | string | `SELECT`, `INSERT` | Conditional |
| `db.table` | string | `tasks`, `agents` | Conditional |
| `error.message` | string | Error description | On error |
| `error.type` | string | `NotFoundError` | On error |

---

## Synthetic Monitoring

### Synthetic Health Check Configuration

```yaml
# blackbox-exporter configuration
modules:
  http_ncc_health:
    prober: http
    timeout: 10s
    http:
      method: GET
      valid_http_versions: ["HTTP/1.1", "HTTP/2"]
      valid_status_codes: [200]
      fail_if_not_ssl: true
      tls_config:
        insecure_skip_verify: false
      headers:
        Accept: "application/json"

  http_ncc_api:
    prober: http
    timeout: 15s
    http:
      method: POST
      valid_status_codes: [200, 201, 401]
      fail_if_not_ssl: true
      headers:
        Content-Type: "application/json"
        Authorization: "Bearer ${NARAD_API_TOKEN}"
      body: '{"name":"synthetic-test","type":"health-check"}'

  grpc_ncc_agent:
    prober: grpc
    timeout: 10s
    grpc:
      service: narad.v1.ConnectService
      tls: true
```

### Prometheus Synthetic Scrape Configuration

```yaml
scrape_configs:
  - job_name: narad-synthetic
    metrics_path: /probe
    params:
      module: [http_ncc_health]
    static_configs:
      - targets:
          - https://ncc.narad.example.com/api/v1/health/deep
          - https://ncc.narad.example.com/api/v1/health/ready
          - https://ncc.narad.example.com/api/v1/health/live
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        replacement: blackbox-exporter.narad-monitoring.svc:9115

  - job_name: narad-synthetic-api
    metrics_path: /probe
    params:
      module: [http_ncc_api]
    static_configs:
      - targets:
          - https://ncc.narad.example.com/api/v1/tasks
          - https://ncc.narad.example.com/api/v1/agents
    relabel_configs:
      - source_labels: [__address__]
        target_label: __param_target
      - source_labels: [__param_target]
        target_label: instance
      - target_label: __address__
        replacement: blackbox-exporter.narad-monitoring.svc:9115
```

### Synthetic Monitoring Locations

| Location | Provider | Node Count | Purpose |
|----------|----------|-----------|---------|
| us-east-1 | AWS | 2 | Primary region probes |
| eu-west-1 | AWS | 2 | DR region probes |
| ap-southeast-1 | AWS | 1 | APAC coverage |
| us-west-2 | AWS | 1 | West coast US coverage |

---

## SLI/SLO Definitions

### Availability SLOs

| Service | SLI | SLO (Monthly) | Measurement Window |
|---------|-----|---------------|-------------------|
| NCC API (overall) | `good_requests / total_requests` | 99.9% | 30-day rolling |
| NCC API (tasks endpoint) | `good_requests / total_requests` | 99.95% | 30-day rolling |
| NCC API (agents endpoint) | `good_requests / total_requests` | 99.9% | 30-day rolling |
| Agent gRPC Service | `good_connections / total_connection_attempts` | 99.9% | 30-day rolling |
| PostgreSQL | `up == 1` | 99.95% | 30-day rolling |
| Redis | `up == 1` | 99.95% | 30-day rolling |

### Latency SLOs

| Service | SLI | SLO | Measurement Window |
|---------|-----|-----|-------------------|
| NCC API Read (GET) | p95 latency | < 200ms | 30-day rolling |
| NCC API Write (POST/PUT/PATCH) | p95 latency | < 500ms | 30-day rolling |
| NCC API Delete | p95 latency | < 300ms | 30-day rolling |
| Agent Heartbeat | p95 latency | < 5 seconds | 30-day rolling |
| Task Execution Start | p95 time-to-start | < 60 seconds | 30-day rolling |
| Database Queries | p95 query time | < 50ms | 30-day rolling |

### Error Budget

```
Error Budget = 1 - SLO (as fraction)

For 99.9% availability (30-day month = 43,200 minutes):
  Error Budget = 0.001 * 43,200 = 43.2 minutes of downtime per month

Error budget burn rate thresholds:
  Fast burn: > 2% of budget consumed in 1 hour  → Critical alert
  Slow burn: > 5% of budget consumed in 6 hours → Warning alert
  Steady burn: > 10% consumed in 3 days         → Info notification
```

### Prometheus SLO Recording Rules

```yaml
groups:
  - name: narad-slo-rules
    interval: 30s
    rules:
      # Availability SLI
      - record: sli:availability:requests_total:rate5m
        expr: sum(rate(narad_http_requests_total[5m]))

      - record: sli:availability:good_requests_total:rate5m
        expr: sum(rate(narad_http_requests_total{status!~"5.."}[5m]))

      # 30-day availability SLO
      - record: slo:availability:ratio30d
        expr: |
          sum_over_time(sli:availability:good_requests_total:rate5m[30d])
          /
          sum_over_time(sli:availability:requests_total:rate5m[30d])

      # Error budget
      - record: slo:error_budget:remaining
        expr: 1 - (1 - slo:availability:ratio30d) / (1 - 0.999)

      # Latency SLI
      - record: sli:latency:p95:rate5m
        expr: |
          histogram_quantile(0.95,
            sum(rate(narad_http_request_duration_seconds_bucket[5m])) by (le)
          )
```

---

## Monitoring Dashboards List

| # | Dashboard Name | UID | Folder | Audience | Refresh | Description |
|---|---------------|-----|--------|----------|---------|-------------|
| 1 | **Narad NCC Overview** | `narad-ncc-overview` | Narad | SRE, DevOps | 30s | High-level health, performance, and agent connectivity |
| 2 | **Narad Agent Fleet** | `narad-agent-fleet` | Narad | SRE, Support | 1m | All agent status, geography, versions, health |
| 3 | **Narad Task Execution** | `narad-task-execution` | Narad | SRE, QA | 30s | Task pipeline throughput, failures, SLIs |
| 4 | **Narad Database Performance** | `narad-database` | Infrastructure | DBA, SRE | 30s | PostgreSQL detailed metrics |
| 5 | **Narad Redis Performance** | `narad-redis` | Infrastructure | SRE | 30s | Redis memory, hit rate, commands |
| 6 | **Narad API Performance** | `narad-api-red` | Narad | SRE, Backend | 30s | RED method (Rate, Errors, Duration) |
| 7 | **Narad SLO Compliance** | `narad-slo-compliance` | Narad | SRE, Management | 5m | SLO tracking and error budgets |
| 8 | **NCC Kubernetes Resources** | `narad-k8s` | Infrastructure | DevOps, SRE | 30s | Pod resource usage, HPA, deployments |
| 9 | **Narad Logs Overview** | `narad-logs` | Narad | SRE, DevOps | 5m | Log volume, error rate, log patterns (Loki) |
| 10 | **Narad Traces Overview** | `narad-traces` | Narad | SRE, Backend | 5m | Trace volume, error traces, latency traces (Jaeger) |
| 11 | **Narad Synthetic Monitoring** | `narad-synthetic` | Narad | SRE | 1m | Probe success rates, latency from each location |
| 12 | **Narad Alert History** | `narad-alerts` | Narad | SRE, Management | 5m | Firing alert history, MTTR, alert frequency |
| 13 | **Narad Business Metrics** | `narad-business` | Narad | PM, Management | 1h | Active users, task volumes, license usage |
| 14 | **Narad DR Status** | `narad-dr-status` | Narad | SRE, DevOps | 30s | DR readiness, replication lag, sync status |
| 15 | **Narad Deployment Monitoring** | `narad-deployment` | Narad | DevOps | 30s | Deployment status, rollout progress, rollback readiness |

### Grafana Folder Structure

```
Narad/
├── Operations/
│   ├── NCC Overview
│   ├── Agent Fleet
│   ├── Task Execution
│   ├── API Performance
│   └── SLO Compliance
├── Infrastructure/
│   ├── Database Performance
│   ├── Redis Performance
│   ├── Kubernetes Resources
│   └── Node Metrics
├── Observability/
│   ├── Logs Overview
│   ├── Traces Overview
│   └── Synthetic Monitoring
├── Business/
│   └── Business Metrics
└── DR/
    ├── DR Status
    └── Alert History
```

### Dashboard Provisioning

```yaml
apiVersion: 1

providers:
  - name: narad-dashboards
    orgId: 1
    folder: Narad
    type: file
    disableDeletion: true
    updateIntervalSeconds: 30
    allowUiUpdates: false
    options:
      path: /etc/grafana/provisioning/dashboards
      foldersFromFilesStructure: true
```

### Data Sources Configuration

```yaml
apiVersion: 1

datasources:
  - name: Prometheus
    type: prometheus
    access: proxy
    url: http://prometheus.narad-monitoring.svc:9090
    isDefault: true
    editable: false
    jsonData:
      timeInterval: "15s"
      queryTimeout: "60s"

  - name: Loki
    type: loki
    access: proxy
    url: http://loki-gateway.narad-monitoring.svc:3100
    editable: false
    jsonData:
      maxLines: 5000
      derivedFields:
        - matcherRegex: "trace_id=(\\w+)"
          name: trace_id
          url: "/explore?orgId=1&left=%7B%22datasource%22:%22Jaeger%22,%22queries%22:%5B%7B%22refId%22:%22A%22,%22query%22:%22${__value.raw}%22%7D%5D%7D"

  - name: Jaeger
    type: jaeger
    access: proxy
    url: http://jaeger-query.narad-monitoring.svc:16686
    editable: false
