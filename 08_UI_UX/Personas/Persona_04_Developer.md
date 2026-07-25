# Persona 4: Developer

---

## Profile

| Field | Detail |
|---|---|
| **Name** | Sneha Patel |
| **Role** | Senior Software Developer |
| **Organization** | AlgoIQ — Product Engineering |
| **Experience** | 6 years in software development, 2 years at AlgoIQ |
| **Technical Proficiency** | Advanced (Go, Python, React, PostgreSQL) |
| **Reports To** | Engineering Manager |

---

## Background

Sneha builds and maintains microservices that power AlgoIQ's trading and analytics products. She's productive in Go and Python, comfortable with Docker and K8s, and ships code daily. Her biggest frustration is not writing code — it's figuring out how to connect to other services. Every integration requires finding the right person, getting the right URL, understanding the API (often from source code), and hardcoding connection strings. She wants to write `narad.connect("ganesh")` and be done.

---

## Goals

- Connect to any service by name — no IP addresses, ports, or connection strings
- Discover available APIs and their schemas without asking around
- Find up-to-date documentation for any service in the ecosystem
- Reduce boilerplate integration code in every new service
- Focus on building features, not plumbing

---

## Frustrations & Pain Points

- **Service discovery hell:** To connect to a service, she needs to find out: who owns it, what IP/port it's on, what protocol it speaks, what auth it requires, and what the API looks like — all through Slack and luck
- **Outdated API docs:** The OpenAPI spec in the repo is from 3 versions ago; the actual API behaves differently
- **Hardcoded connections:** Every service has hardcoded IPs and ports in config files; when infrastructure changes, everything breaks
- **No integration testing:** Can't test with real services in dev because nobody knows what's running where
- **Context switching:** She spends 30-40% of her time on integration plumbing instead of feature development
- **Undocumented behavior:** Edge cases, rate limits, and breaking changes are learned only through production incidents

---

## Behavioral Traits

- **Pragmatic:** Ships working code; optimizes later
- **Self-sufficient:** Prefers to find answers herself rather than interrupt others
- **Quality-focused:** Writes tests, documents her APIs, and expects others to do the same
- **Frustrated by friction:** Anything between her and working code is an obstacle to be removed
- **Early adopter:** Excited about tools that make her more productive

---

## Feature Wishlist (Prioritized)

1. **Service Discovery** — Resolve any service by name; SDK handles the rest
2. **API Registry** — Browse API catalog; see schemas, versions, and examples
3. **Narad Bridge SDK** — Simple client library: `narad.connect("service-name")`
4. **Documentation Module** — Per-service docs linked from the API catalog
5. **API Explorer** — Try-it-out console from the dashboard
6. **Local Dev Environment** — Docker Compose setup that mirrors production connectivity
7. **Breaking Change Notifications** — Know before an API change breaks her service

---

## Journey Map Touchpoints

| Stage | Action | Pain Point | Narad Solution |
|---|---|---|---|
| **Start new project** | Set up connections to other services | Manual research and hardcoding | Connect by name via SDK |
| **Integrate with an API** | Find API docs, test endpoints | Outdated docs; no test environment | API catalog with try-it-out |
| **Handle a breaking change** | Discover that an API changed | Learns from production error | Breaking change detection + notification |
| **Find a service owner** | Need help with an API | Asks around on Slack | API ownership shown in registry |
| **Deploy to production** | Update connection configs | Hardcoded IPs need manual update | Connection Manager handles routing |

---

*Persona Status: Draft | Validated With: SME Proxy Interview | Last Updated: 2026-07-18*
