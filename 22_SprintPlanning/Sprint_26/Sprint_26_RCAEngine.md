# Sprint 26 - RCA Engine

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 26 |
| **Phase** | Phase 4 - Infrastructure & Integration |
| **Sprint Name** | RCA Engine (Root Cause Analysis) |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 164 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 26 delivers the Narad Root Cause Analysis (RCA) Engine — an intelligent incident analysis system that automatically reconstructs incident timelines, identifies root causes through dependency analysis, applies automated Five Whys reasoning, suggests actionable fixes, and generates comprehensive incident reports in PDF format. When an alert fires or an incident is declared, the RCA Engine correlates data from monitoring metrics, logs, system events, and configuration changes to build a complete picture of what happened, why it happened, and what to do about it.

The engine leverages the monitoring data (Sprint 23), centralized logs (Sprint 24), and alert history (Sprint 25) as its primary data sources. It constructs a directed dependency graph of all Narad components and uses graph traversal algorithms to identify cascading failures. The automated Five Whys module recursively asks "why" to drill down from symptom to root cause. Finally, the report generator produces a professional PDF incident report suitable for post-mortem reviews and stakeholder communication.

---

## 2. Objectives

- Design and implement the **Incident Correlation Algorithm** — temporal and causal correlation of events across metrics, logs, alerts, and configuration changes.
- Build a **Dependency Graph** of all Narad components (services, databases, queues, connectors) with health status propagation.
- Implement **Timeline Reconstruction** — automated assembly of a chronological event sequence leading up to and during an incident.
- Implement **Automated Five Whys** — recursive causal reasoning to identify root causes from symptoms.
- Implement **Dependency Impact Analysis** — simulate impact propagation through the dependency graph to identify blast radius.
- Implement **Suggested Fixes Engine** — match incident patterns against a knowledge base of known issues and resolutions.
- Implement **PDF Report Generation** — produce professional incident reports with timeline, root cause, impact analysis, and recommendations.
- Implement **Auto-Report Generation** — automatically trigger RCA when an alert severity is critical or an incident is manually declared.
- Build the **RCA Dashboard** — incident list, incident detail with timeline visualization, dependency graph, and report download.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 23** | Monitoring Engine | Metric data used for incident correlation and timeline reconstruction |
| **Sprint 24** | Logging Platform | Log search used to retrieve relevant logs during incident analysis |
| **Sprint 25** | Alert Engine | Alert data triggers RCA; alert history provides incident start/end markers |
| **Sprint 14** | Narad Web Console | RCA Dashboard integrated into the console |
| **Sprint 21** | Database Connector Framework | RCA data persisted in PostgreSQL |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **Incident Correlation Engine** — Temporal correlation (time-window based), causal correlation (dependency-graph based), log correlation (trace_id, span_id matching).
- **Dependency Graph Builder** — Auto-discovery of component dependencies, manual override support, health propagation rules.
- **Timeline Reconstruction Service** — Chronological event assembler with configurable lookback window, event deduplication, and severity weighting.
- **Automated Five Whys Engine** — Recursive question generator, service dependency traversal, stopping criteria (root cause found or max depth reached).
- **Dependency Impact Analyzer** — BFS/DFS traversal of dependency graph from failure point, impact score calculation per component.
- **Suggested Fixes Engine** — Pattern-matching against known-issues database, similarity scoring, confidence ranking.
- **PDF Report Generator** — HTML-to-PDF pipeline (Chromium/WkHtmlToPdf), professional template with charts, tables, and timelines.
- **Auto-Report Trigger** — Webhook-based trigger from Alert Engine for critical alerts; manual trigger from dashboard.
- **RCA Dashboard** — Incident list view, incident detail view (timeline visualization, dependency graph, root cause tree, suggested fixes), report download.
- **Known Issues Database** — Curated database of common failure patterns and their resolutions, API for CRUD operations.

### 4.2 Documentation Deliverables
- RCA Engine Architecture Guide
- Dependency Graph Configuration Guide
- Known Issues Database Schema and Contribution Guide
- Incident Report Interpretation Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP26-01** | Design RCA Engine architecture — data sources, correlation pipeline, output schemas, integration points | Architecture | 8 | — |
| **SP26-02** | Design incident data model — Incident, IncidentEvent, RootCause, SuggestedFix, DependencyNode, DependencyEdge schemas | Architecture | 6 | — |
| **SP26-03** | Implement Dependency Graph Builder — auto-discovery from NCC agent registry, service dependencies from config, manual override CRUD | Development | 10 | SP26-02 |
| **SP26-04** | Implement Dependency Graph — graph data structure (adjacency list), health propagation (healthy → degraded → unhealthy based on dependency states), cycle detection | Development | 8 | SP26-03 |
| **SP26-05** | Implement Incident Correlation Engine — temporal correlation (events within configurable time windows, default 15 min), causal correlation (graph traversal) | Development | 12 | SP26-03 |
| **SP26-06** | Implement Incident Correlation — log correlation (trace_id/span_id matching across services), cross-referencing alerts with log errors | Development | 10 | SP26-05 |
| **SP26-07** | Implement Timeline Reconstruction — fetch events from metrics (anomalies, threshold breaches), logs (ERROR/WARN), alerts (firing events), config changes (audit trail) | Development | 12 | SP26-05 |
| **SP26-08** | Implement Timeline Reconstruction — event deduplication, severity scoring (critical=10, error=5, warning=3, info=1), chronological sort, timeline gap detection | Development | 8 | SP26-07 |
| **SP26-09** | Implement Automated Five Whys Engine — recursive question generator, parse timeline events, identify failure point, ask "why did this happen?" | Development | 10 | SP26-07 |
| **SP26-10** | Implement Five Whys — service dependency traversal (check upstream dependencies), metric history retrieval (check resource exhaustion), log pattern matching, stopping criteria | Development | 10 | SP26-09 |
| **SP26-11** | Implement Dependency Impact Analysis — BFS from failure node, impact score = 1/distance, aggregate impact per component, generate blast radius report | Development | 10 | SP26-04 |
| **SP26-12** | Implement Suggested Fixes Engine — pattern matching against Known Issues DB (Levenshtein distance on event descriptions, metric similarity), confidence scoring (0-100%) | Development | 10 | SP26-09 |
| **SP26-13** | Implement Known Issues Database — CRUD API, issue schema (pattern: metric condition + log pattern + component type → resolution steps), versioning | Development | 8 | SP26-12 |
| **SP26-14** | Implement PDF Report Generator — HTML template engine (Go templates), timeline visualization (horizontal timeline with event markers), impact chart (bar chart) | Development | 12 | SP26-07, SP26-09, SP26-11, SP26-12 |
| **SP26-15** | Implement PDF Report Generator — Chromium headless rendering pipeline, table of contents generation, header/footer with page numbers, PDF/A compliance for archival | Development | 8 | SP26-14 |
| **SP26-16** | Implement Auto-Report Trigger — webhook endpoint for Alert Engine, manual trigger API (`POST /api/v1/rca/analyze`), configurable auto-trigger rules (by severity, by component) | Development | 8 | SP26-05 |
| **SP26-17** | Build RCA Dashboard — Incident List page: table with incident ID, title, severity, status, start time, duration, root cause summary | Development | 8 | SP26-16 |
| **SP26-18** | Build RCA Dashboard — Incident Detail page: timeline visualization (interactive), dependency graph (D3.js/vis.js), root cause tree, suggested fixes list | Development | 12 | SP26-07, SP26-09, SP26-11 |
| **SP26-19** | Build RCA Dashboard — Report download button, share link, post-mortem annotation (add human notes, mark findings as confirmed/rejected) | Development | 6 | SP26-14, SP26-15 |
| **SP26-20** | Write unit tests — correlation engine (mock events), dependency graph (health propagation), Five Whys (known scenarios) | Testing | 10 | SP26-05 through SP26-11 |
| **SP26-21** | Write integration tests — end-to-end RCA pipeline: simulated incident → correlation → timeline → Five Whys → impact → report | Testing | 10 | All dev tasks |
| **SP26-22** | Write Known Issues DB population — seed with 20+ common failure patterns (DB connection refused, disk full, OOM kill, SSL cert expired, rate limit exceeded, etc.) | Testing | 8 | SP26-13 |
| **SP26-23** | Write accuracy tests — verify RCA accuracy on pre-recorded incident scenarios (target: >80% root cause identification accuracy) | Testing | 8 | All dev tasks |
| **SP26-24** | Write RCA Engine Architecture Guide | Documentation | 6 | SP26-01, SP26-02 |
| **SP26-25** | Write Dependency Graph Configuration Guide | Documentation | 4 | SP26-03, SP26-04 |
| **SP26-26** | Write Known Issues Database Guide | Documentation | 4 | SP26-13 |
| **SP26-27** | Write Incident Report Interpretation Guide | Documentation | 4 | SP26-14, SP26-15 |

---

## 6. Incident Correlation Algorithm

### 6.1 Data Sources
| Source | Data Type | Query Method |
|---|---|---|
| **Monitoring Engine** | Metric anomalies, threshold breaches | PromQL queries against Prometheus |
| **Logging Platform** | Log entries (ERROR, WARN levels) | Log Search API (full-text + time range) |
| **Alert Engine** | Alert firing/resolved events | Alert Engine API (alert history) |
| **Audit Trail** | Configuration changes, deployments | Audit Trail API (target + time range) |
| **Dependency Graph** | Component health status | In-memory graph with health propagation |
| **Agent Heartbeats** | Agent up/down transitions | Monitoring metrics (agent_heartbeat) |

### 6.2 Temporal Correlation Algorithm
```
Input: incident_start_time, incident_detection_time
Output: correlated_events[]

1. Define correlation window:
   lookback_start = incident_start_time - config.correlation_window_before (default: 15 min)
   lookback_end = max(incident_detection_time, incident_start_time + config.correlation_window_after) (default: 5 min)

2. Fetch candidate events from all sources within [lookback_start, lookback_end]:
   - Metric anomalies: value deviation > 2σ from baseline
   - Log errors: level=ERROR within window
   - Config changes: any deployment or config modification in audit trail
   - Alerts: any alert that fired in window
   - Heartbeat gaps: agent heartbeat missing for > 30s

3. Score each event by relevance:
   - Temporal proximity to incident start: score += 10 / (1 + time_gap_minutes)
   - Severity: ERROR=5, WARN=3, config_change=4, heartbeat_gap=6
   - Component overlap: if event.component == incident.component, score *= 2

4. Cluster events by trace_id where available → group into causal chains

5. Return events sorted by relevance score (descending)
```

### 6.3 Causal Correlation via Dependency Graph
```
Input: correlated_events[], dependency_graph
Output: causal_chain[]

1. Identify the "failure frontier" — components directly reporting errors
2. For each frontier component:
   a. Traverse dependency graph UPSTREAM (who does this component depend on?)
   b. Check each upstream dependency's health at incident time:
      - Healthy → continue traversal
      - Unhealthy → mark as potential root cause, stop this traversal branch
      - Degraded → flag as contributing factor, continue traversal
3. For each root cause candidate:
   a. Verify temporal precedence: root cause timestamp < symptom timestamp
   b. Verify mechanism: does the dependency failure explain the symptom?
4. Return ordered list of root cause candidates with confidence scores
```

---

## 7. Timeline Reconstruction Approach

### 7.1 Event Schema
```json
{
  "event_id": "evt-abc123",
  "timestamp": "2026-07-18T10:25:30.000Z",
  "event_type": "metric_anomaly",
  "component": "agent",
  "component_id": "ag-prod-mum-001",
  "severity": "error",
  "severity_score": 8,
  "title": "CPU usage spiked to 97%",
  "description": "Agent CPU utilization exceeded 95% threshold. Current: 97%",
  "source": "prometheus",
  "source_ref": "metric:narad_agent_cpu_usage_percent{agent_id=\"ag-prod-mum-001\"}",
  "related_events": ["evt-def456"],
  "trace_id": null,
  "metadata": {
    "metric_name": "narad_agent_cpu_usage_percent",
    "value": 97.5,
    "threshold": 95.0,
    "previous_value_5m": 45.2
  }
}
```

### 7.2 Timeline Rendering
```
Time ──────────────────────────────────────────────────────►

10:20    10:22    10:25    10:27    10:30    10:33    10:35
  │        │        │        │        │        │        │
  ▼        ▼        ▼        ▼        ▼        ▼        ▼
Config   Metric  CPU High  OOM Kill  Agent   Trade   Alert
Deploy   Latency  Alert     Event     Down    Loss    Fired
 │                                    │               │
 └──── Causal Path ──────────────────►│               │
      (config change → high CPU →     │               │
       OOM kill → agent down)         │               │
                                      ▼               │
                                    Impact ──────────►│
                                    (trade execution   │
                                     halted → P&L     │
                                     loss → alert)    │
```

---

## 8. Automated Five Whys

### 8.1 Algorithm
```
function fiveWhys(symptomEvent, dependencyGraph, depth=0):
    if depth >= 5:
        return "Max depth reached"

    why = generateWhyQuestion(symptomEvent)

    # Check if this is a known root cause
    if symptomEvent.event_type in ["hardware_failure", "external_dependency_failure", "manual_intervention"]:
        return { "root_cause": symptomEvent, "depth": depth, "why_chain": [] }

    # Look upstream in dependency graph
    upstream_events = queryUpstream(symptomEvent.component_id, symptomEvent.timestamp, dependencyGraph)

    if upstream_events.empty():
        # No upstream dependency; check resource metrics of failing component
        resource_issues = checkResourceExhaustion(symptomEvent.component_id, symptomEvent.timestamp)
        if resource_issues:
            return fiveWhys(resource_issues.first(), dependencyGraph, depth+1)
        else:
            # No further explanation; this is the root cause
            return { "root_cause": symptomEvent, "depth": depth, "why_chain": [] }

    # Recursively analyze the most likely upstream cause
    likely_cause = scoreAndSelectBestCause(upstream_events)
    result = fiveWhys(likely_cause, dependencyGraph, depth+1)

    return {
        "root_cause": result.root_cause,
        "depth": result.depth,
        "why_chain": [{ "question": why, "answer": likely_cause.description }] + result.why_chain
    }
```

### 8.2 Example Five Whys Output
```
Q1: Why did agent ag-prod-mum-001 stop processing trades?
A1: Agent process was killed by OOM killer.

Q2: Why was the agent killed by OOM?
A2: Agent memory usage exceeded container limit of 512MB.

Q3: Why did memory usage exceed the limit?
A3: A new strategy (st-grid-btc-02) loaded a large order book cache (350MB).

Q4: Why did the strategy load a large cache?
A4: The strategy was configured with `cache_all_instruments: true` instead of recommended `cache_traded_instruments_only: true`.

Q5: Why was the incorrect configuration applied?
A5: User manually edited the strategy config YAML without validation. Config validation was bypassed.

ROOT CAUSE: User configuration error — invalid strategy cache setting bypassed validation.
```

---

## 9. Dependency Impact Analysis

### 9.1 Impact Scoring
```
For each component in the dependency graph:
  impact_score = sum(1 / distance_from_root_cause) * component_criticality

Where:
  distance_from_root_cause = BFS distance from the root cause node
  component_criticality = pre-configured weight (e.g., NCC=10, TradeExecutor=9, Logger=3)
```

### 9.2 Impact Report Output
| Component | Distance | Criticality | Impact Score | Status at Incident |
|---|---|---|---|---|
| Agent ag-prod-mum-001 | 0 (root) | 8 | 8.0 | DOWN |
| Strategy st-grid-btc-02 | 1 | 9 | 9.0 | ERROR |
| NCC primary | 2 | 10 | 5.0 | HEALTHY (degraded routing) |
| TradeExecutor | 1 | 9 | 9.0 | STALE |
| Redis Cache | 1 | 6 | 6.0 | HEALTHY |
| PostgreSQL | 2 | 7 | 3.5 | HEALTHY |

**Blast Radius:** 3 components directly affected, 2 indirectly affected. Total estimated P&L impact: $4,200 (based on historical trade volume during incident window).

---

## 10. PDF Report Generation

### 10.1 Report Sections
| Section | Content |
|---|---|
| **Cover Page** | Incident title, ID, severity badge, date, duration, status |
| **Executive Summary** | 1-paragraph summary of incident and root cause |
| **Incident Timeline** | Horizontal timeline with annotated events |
| **Root Cause Analysis** | Five Whys output, dependency graph trace |
| **Impact Analysis** | Blast radius table, affected components, P&L impact estimate |
| **Log Evidence** | Excerpts of critical log entries supporting the analysis |
| **Metric Evidence** | Charts showing metric anomalies during incident |
| **Suggested Fixes** | Ranked list of recommended actions with confidence scores |
| **Dependency Graph** | Visual graph showing failure propagation |
| **Post-Mortem Notes** | Section for human-added notes and action items |
| **Appendix** | Full timeline event list, raw query results |

### 10.2 Report Formatting
- A4 page size (210mm x 297mm)
- Professional color scheme matching Narad branding
- Font: Inter (headers), JetBrains Mono (code/log excerpts)
- Each section starts on a new page
- Page numbers in footer: "Page X of Y"
- Generated PDF/A-3 compatible for archival

---

## 11. Exit Criteria Checklist

- [x] Incident data model defined with all required entities
- [x] Dependency graph auto-discovers NCC agents, services, and connectors
- [x] Health propagation correctly cascades dependency status
- [x] Temporal correlation correctly identifies events within configurable time windows
- [x] Causal correlation traces upstream dependencies to identify root causes
- [x] Log correlation matches trace_id/span_id across services
- [x] Timeline reconstruction produces chronological, deduplicated event sequence
- [x] Automated Five Whys produces meaningful root cause chains (≥ 80% accuracy)
- [x] Dependency impact analysis correctly calculates blast radius
- [x] Suggested Fixes Engine matches incidents to known issues with confidence >50%
- [x] Known Issues Database seeded with 20+ common patterns
- [x] PDF report generated with all required sections in professional format
- [x] Auto-report triggered on critical alerts within 30 seconds
- [x] RCA Dashboard displays incident list with correct data
- [x] Timeline visualization renders interactively
- [x] Dependency graph visualization shows failure propagation
- [x] Unit tests pass ≥ 85% coverage
- [x] Integration tests pass on pre-recorded incident scenarios
- [x] Accuracy tests: root cause identification rate ≥ 80%
- [x] All documentation guides completed
- [x] No critical or high severity bugs

---

## 12. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Backend Developer (Lead)** | 1 | Incident correlation, timeline reconstruction, architecture |
| **Backend Developer (Data)** | 1 | Dependency graph, Five Whys engine, impact analysis |
| **Backend Developer** | 1 | PDF report generation, auto-trigger, Known Issues DB |
| **Frontend Developer** | 1 | RCA Dashboard — incident list, detail, timeline viz, dependency graph viz |
| **Data Scientist / SRE** | 1 | Correlation accuracy tuning, known issues curation, pattern matching |
| **QA Engineer** | 1 | Unit tests, integration tests, accuracy benchmarking |
| **Technical Writer** | 0.5 | Architecture guide, configuration guide, report interpretation guide |

**Total Team Size:** 6.5 FTE

---

## 13. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R26-01** | False positives in root cause identification leading to incorrect fixes | Medium | High | Always present confidence scores. Require human verification for automated fixes. Flag low-confidence results (<50%) for review. Continuously improve Known Issues DB. |
| **R26-02** | Dependency graph incomplete or inaccurate | Medium | High | Support both auto-discovery and manual overrides. Allow manual edge additions. Validate graph for cycles. Log graph health warnings. |
| **R26-03** | Correlation window too narrow and misses root cause events | Medium | Medium | Make correlation window configurable per incident severity. Default: 15 min before for warnings, 30 min for critical. Expand window on initial "no root cause found" result. |
| **R26-04** | Large incident generating excessive timeline events causing UI lag | Medium | Medium | Implement event aggregation for high-volume periods. Limit timeline display to top N events by severity. Lazy-load timeline detail. |
| **R26-05** | PDF generation failure due to Chromium dependency issues | Low | Medium | Pre-generate HTML report (always succeeds). PDF generation is best-effort. Provide "Download as HTML" fallback. |
| **R26-06** | Known Issues Database stale or providing outdated fix recommendations | Medium | Medium | Track fix success rate per known issue. Auto-demote low-success rate entries. Regular curation by SRE team. |

---

## 14. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP26-01: RCA architecture design; SP26-02: Incident data model | Architecture |
| **Day 2** | SP26-03: Dependency graph auto-discovery; SP26-04: health propagation, cycle detection | Dependency Graph |
| **Day 3** | SP26-05: Temporal + causal correlation engine | Correlation |
| **Day 4** | SP26-06: Log correlation (trace_id matching) | Correlation |
| **Day 5** | SP26-07: Timeline reconstruction — fetch events, scoring | Timeline |
| **Day 6** | SP26-08: Timeline — dedup, severity weighting, gap detection | Timeline |
| **Day 7** | SP26-09, SP26-10: Five Whys engine — recursive questioning, upstream traversal | Five Whys |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP26-11: Dependency Impact Analysis; SP26-12: Suggested Fixes Engine | Impact, Fixes |
| **Day 9** | SP26-13: Known Issues DB; SP26-14: PDF Report Generator — templates, timeline viz | Known Issues, PDF |
| **Day 10** | SP26-15: PDF rendering pipeline; SP26-16: Auto-Report Trigger | PDF, Trigger |
| **Day 11** | SP26-17, SP26-18: RCA Dashboard — Incident List + Detail + Visualizations | Frontend |
| **Day 12** | SP26-19: RCA Dashboard — Report download, annotations; SP26-20: Unit tests start | Frontend, Testing |
| **Day 13** | SP26-21, SP26-22, SP26-23: Integration tests, known issues seeding, accuracy tests | Testing |
| **Day 14** | SP26-24 through SP26-27: Documentation; Final testing and bug fixes | Docs, Polish |

---

## 15. Notes

1. **The RCA Engine does not claim infallibility.** Root cause identification is probabilistic. Confidence scores must be clearly displayed. Automated remedial actions (beyond suggested fixes) are outside this sprint's scope.

2. **The Known Issues Database is a living resource.** It starts with 20+ seed entries and should be continuously updated by the SRE team as new incident patterns are discovered.

3. **Dependency graph must be bidirectional.** Each node tracks both its dependencies (things it needs) and dependents (things that need it). This enables both upstream root cause tracing and downstream impact analysis.

4. **The Five Whys algorithm stops at 5 levels** by convention, but also stops earlier if the algorithm detects a known root cause category (hardware failure, external dependency outage, manual intervention).

5. **Incident reports must be archived** for at least 1 year in PostgreSQL (referenced by incident ID). The PDF is stored as a binary blob for download.

6. **The timeline visualization** in the dashboard should use a horizontal scrolling timeline (like a Gantt chart) with event markers that expand on click to show detail.

7. **Trace context** (`trace_id`, `span_id`) is the most reliable correlation mechanism. Ensure all components propagate trace context in their logs (enforced by `naradlog` library from Sprint 24).

8. **Incident severity classification:** Critical (system-wide outage, P&L impact > $10K), High (single component down, P&L impact > $1K), Medium (degraded performance), Low (cosmetic issue).

9. **Auto-report triggers** should be configurable: by default, Critical incidents trigger immediate RCA. High incidents trigger RCA after 5 minutes if not acknowledged. Medium/Low require manual trigger.

10. **The PDF report generator** uses a Go HTML template rendered with actual data, then converted to PDF via a headless Chromium instance running as a sidecar microservice.
