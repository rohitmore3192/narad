# Persona 1: Platform Engineer

---

## Profile

| Field | Detail |
|---|---|
| **Name** | Rajesh Kumar |
| **Role** | Senior Platform Engineer |
| **Organization** | AlgoIQ — Platform Engineering Team |
| **Experience** | 12+ years in infrastructure and platform engineering |
| **Technical Proficiency** | Expert |
| **Reports To** | VP of Engineering |

---

## Background

Rajesh has spent the last decade building and maintaining internal developer platforms. He joined AlgoIQ 3 years ago with a mandate to reduce the operational burden on development teams. He's deeply familiar with Kubernetes, service mesh technologies (Istio, Linkerd), and CI/CD pipelines. He's tired of stitching together 5-7 different tools to provide a cohesive platform experience and is looking for a unified solution.

---

## Goals

- Provide a self-service platform where developers can connect services without opening tickets
- Eliminate the "integration tax" — the time spent writing custom connection code for every new service
- Maintain a single source of truth for all infrastructure — servers, services, APIs, connections
- Reduce mean time to onboard a new service from days to minutes
- Ensure the platform is secure by default — no unencrypted internal traffic

---

## Frustrations & Pain Points

- **Tool sprawl:** Currently uses Istio for mesh, Consul for discovery, Prometheus + Grafana for monitoring, Confluence for docs, and PagerDuty for alerts — none of them integrated
- **Blind spots:** No unified view of what is connected to what; topology changes go unnoticed until something breaks
- **Manual RCA:** When an incident happens, he spends hours tracing dependencies manually across multiple dashboards and logs
- **Documentation drift:** Service docs are scattered across Confluence, READMEs, and tribal knowledge; always outdated
- **Onboarding friction:** Every new service requires manual configuration across at least 4 different systems

---

## Behavioral Traits

- **Proactive:** Prefers preventing problems over firefighting
- **Automation-first:** Anything done twice must be automated
- **Data-driven:** Wants metrics, dashboards, and reports — not anecdotes
- **Security-conscious:** Considers unencrypted internal traffic unacceptable
- **Collaborative:** Works closely with SRE, DevOps, and development teams

---

## Feature Wishlist (Prioritized)

1. **Server & Software Registry** — Central inventory of everything that exists
2. **Connection Manager** — Define connections once, reuse everywhere
3. **Centralized Health Dashboard** — One view for all service health
4. **Topology Explorer** — Visual graph of all dependencies and connections
5. **API Registry** — Catalog of all APIs with auto-discovery
6. **RCA Engine** — Automated root cause analysis for incidents
7. **Self-Healing** — Automatic reconnection and failover

---

## Journey Map Touchpoints

| Stage | Action | Pain Point | Narad Solution |
|---|---|---|---|
| **Onboard new service** | Register server, software, APIs | 4+ systems to update | Single registration flow |
| **Connect services** | Define connection, protocol, auth | Manual config per connection | Connection wizard + templates |
| **Monitor health** | Check dashboards, grep logs | 3+ dashboards; no correlation | Single health dashboard |
| **Respond to incident** | Find root cause, fix, document | Hours of manual tracing | RCA Engine + AI Assistant |
| **Audit/Compliance** | Prove encryption and access control | Scattered evidence | Centralized audit trail |

---

*Persona Status: Draft | Validated With: SME Proxy Interview | Last Updated: 2026-07-18*
