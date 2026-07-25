# Persona 3: Software Architect

---

## Profile

| Field | Detail |
|---|---|
| **Name** | Arjun Mehta |
| **Role** | Principal Software Architect |
| **Organization** | AlgoIQ — Architecture Team |
| **Experience** | 15+ years in software architecture and distributed systems |
| **Technical Proficiency** | Expert |
| **Reports To** | CTO |

---

## Background

Arjun is the chief architect responsible for the technical strategy of the AlgoIQ ecosystem. He designed many of the 23 products and 10 engines that form the platform. He spends his days making architecture decisions, reviewing designs, and ensuring that new services integrate cleanly with existing ones. His biggest challenge is maintaining a clear mental model of the entire system as it grows — he's the person everyone comes to with "how does X connect to Y?" questions.

---

## Goals

- Maintain an up-to-date architectural view of the entire system topology
- Enforce architectural standards (encryption, authentication, API design) across all services
- Make informed architecture decisions based on actual system data, not assumptions
- Reduce architectural drift — ensure what's documented matches what's deployed
- Enable architecture reviews that are data-driven, not opinion-driven

---

## Frustrations & Pain Points

- **No system-wide topology view:** He maintains an architecture diagram in draw.io that's always 6 months out of date
- **Architecture drift:** Services get deployed with undocumented connections; he discovers them during incident reviews
- **Manual dependency tracking:** For every architecture decision, he has to manually survey teams to understand what depends on what
- **Poor documentation:** API specs exist in some repos, Confluence pages in others, and for legacy services — nowhere
- **Impact analysis:** When considering a change to a core service, he spends days figuring out what will be affected
- **Technology sprawl:** Different teams choose different technologies without central visibility; no technology radar

---

## Behavioral Traits

- **Analytical:** Makes decisions based on data, evidence, and trade-off analysis
- **Long-term thinker:** Designs for 3-year horizons, not just the current sprint
- **Documentation-driven:** Believes every architecture decision should be recorded as an ADR
- **Guardian of standards:** Enforces consistency but open to pragmatic exceptions
- **Visual thinker:** Prefers diagrams, graphs, and maps over text-heavy documents

---

## Feature Wishlist (Prioritized)

1. **Topology Explorer** — Interactive, auto-updating graph of all services, APIs, and connections
2. **API Registry** — Central catalog with schema versions and breaking change detection
3. **Service Dependency Graph** — Auto-constructed and maintained dependency graph
4. **Architecture Decision Records** — Built-in ADR support with status tracking
5. **Technology Radar** — Visibility into technologies used across all services
6. **Impact Analysis** — Query what services depend on a given service or API
7. **Documentation Module** — Versioned, per-service documentation linked to the topology

---

## Journey Map Touchpoints

| Stage | Action | Pain Point | Narad Solution |
|---|---|---|---|
| **Design new service** | Understand existing topology and dependencies | Outdated diagrams | Auto-updating topology explorer |
| **Make architecture decision** | Assess impact of a change | Manual survey of teams | Dependency graph with impact analysis |
| **Review a design** | Check compliance with standards | No central standards enforcement | Architecture compliance dashboard |
| **Audit the system** | Verify what's deployed matches what's documented | Drift between docs and reality | Drift detection via agent discovery |
| **Onboard new architect** | Explain the system topology | Tribal knowledge; outdated docs | Topology explorer as a living architecture map |

---

*Persona Status: Draft | Validated With: SME Proxy Interview | Last Updated: 2026-07-18*
