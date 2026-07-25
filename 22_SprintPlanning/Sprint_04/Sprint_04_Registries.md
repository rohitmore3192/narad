# Sprint 4 — Server, Software & Org Registries

> **Status:** Completed | **Sprint Goal:** Core registries — servers, software, organizations

## Deliverables
- [x] Server Registry: CRUD, health tracking, hardware inventory, agent registration
- [x] Software Registry: CRUD, versions, dependencies, health checks
- [x] Organization/Environment/Site hierarchy
- [x] Server↔Site assignment (M2M)
- [x] Agent registration via gRPC: RegisterAgent, Heartbeat
- [x] DB tables: servers, agents, software, software_versions, orgs, envs, sites
- [x] Server list with filtering, pagination, search
- [x] Agent heartbeat with 250ms interval

## Sprint Retro
**Completed:** 100%  
**Velocity:** 14 points  
**Learnings:** Polymorphic entity relationships (server/agent/service/external) need careful FK design. JSONB columns work well for hardware inventory.
