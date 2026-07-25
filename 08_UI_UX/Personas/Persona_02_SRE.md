# Persona 2: SRE (Site Reliability Engineer)

---

## Profile

| Field | Detail |
|---|---|
| **Name** | Priya Sharma |
| **Role** | Senior SRE |
| **Organization** | AlgoIQ — SRE Team |
| **Experience** | 8 years in operations and reliability engineering |
| **Technical Proficiency** | Expert |
| **Reports To** | Head of SRE |

---

## Background

Priya is responsible for keeping AlgoIQ's trading platform running 24/7 with 99.99% uptime. She manages alerting pipelines, incident response, and post-incident reviews. She's on-call every third week and has developed what she calls "alert fatigue" — too many notifications, too little context. She dreams of a system that tells her not just *that* something is broken, but *why* and *what to do about it*.

---

## Goals

- Reduce Mean Time To Detection (MTTD) and Mean Time To Recovery (MTTR)
- Eliminate alert noise — only receive actionable alerts
- Get context-rich alerts that include affected services, dependencies, and probable root causes
- Automate incident documentation and post-mortems
- Maintain SLI/SLO compliance across all critical services

---

## Frustrations & Pain Points

- **Alert fatigue:** PagerDuty fires 50+ alerts per day; maybe 5 are actionable; the rest are noise
- **Contextless alerts:** "Service X is down" — no information about what depends on it, what caused it, or what to check first
- **Manual correlation:** When multiple alerts fire simultaneously, she manually pieces together the timeline and dependencies
- **Slow RCA:** Post-incident RCA takes hours of grep'ing logs, checking dashboards, and interviewing developers
- **No unified log view:** Logs are in Loki for some services, Elasticsearch for others, and local files for legacy systems
- **Undocumented services:** Many services lack runbooks; when they break, she has to reverse-engineer how they work

---

## Behavioral Traits

- **Systematic:** Follows runbooks and checklists; creates them where they don't exist
- **Calm under pressure:** Thrives during incidents but expects the tooling to support rapid triage
- **Documentation-oriented:** Believes every incident should produce a runbook improvement
- **Data-hungry:** Wants metrics, traces, and logs correlated in one place
- **Tired of toil:** Automates repetitive operational tasks aggressively

---

## Feature Wishlist (Prioritized)

1. **Health Monitoring** — Unified health dashboard with dependency-aware status
2. **Alert Engine** — Intelligent alerts with context, grouping, and silencing
3. **RCA Engine** — Automated timeline reconstruction and probable cause ranking
4. **Centralized Logging** — Single log viewer with full-text search and correlation IDs
5. **Runbook Integration** — Link runbooks directly to alerts and services
6. **SLI/SLO Tracking** — Built-in SLO tracking with burn rate alerts
7. **Topology Explorer** — Visual dependency graph for impact analysis during incidents

---

## Journey Map Touchpoints

| Stage | Action | Pain Point | Narad Solution |
|---|---|---|---|
| **Daily monitoring** | Check health dashboards | Multiple dashboards; no single view | Unified health dashboard |
| **Alert received** | Investigate alert context | No dependency info or affected services | Context-rich alerts with topology link |
| **Incident triage** | Find root cause | Manual correlation across tools | RCA Engine correlation and suggestions |
| **Incident resolution** | Fix and verify | Unknown impact on dependents | Dependency graph + health aggregation |
| **Post-incident** | Write RCA report | Time-consuming; manual data gathering | Auto-generated RCA reports |
| **Continuous improvement** | Update runbooks and alerts | No feedback loop from incidents | Runbook linking; alert tuning from history |

---

*Persona Status: Draft | Validated With: SME Proxy Interview | Last Updated: 2026-07-18*
