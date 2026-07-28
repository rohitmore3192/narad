# Narad — Enterprise Infrastructure Operating System

## What is Narad?
Narad is an open-source Infrastructure Operating System (IOS) that manages servers, applications, processes, tunnels, and deployments from a single dashboard. It replaces a dozen tools (PM2 dashboard, IIS Manager, Docker CLI, WireGuard configs, Prometheus, Grafana) with one unified platform.

## Tech Stack
- **Backend:** Go (NCC — Narad Control Center), 160+ REST API endpoints, gRPC agent server
- **Agent:** Rust (lightweight, < 50MB RAM, runs on every managed server)
- **Frontend:** React 18 + TypeScript + Vite + Tailwind CSS + Framer Motion
- **Database:** PostgreSQL 16 (primary), Redis 7 (cache), NATS (event bus)
- **Deployment:** Docker Compose, native binaries (Go .exe for Windows)

## Architecture (5 Planes)
1. **User Experience** — 37-page React dashboard (Servers, PM2, AI Copilot, Marketplace, Blueprints, Knowledge Graph)
2. **Control Plane** — NCC (scheduler, desired state engine, event bus, registry, AI gateway)
3. **Execution Plane** — Agent (PM2 executor, IIS manager, Docker controller, WireGuard tunnel manager, local proxy)
4. **Infrastructure Plane** — Servers, network, storage, cloud resources
5. **AI Plane** — 20 specialized agents, RAG pipeline, multi-LLM router, predictive analytics

## Key Features
- **Plugin Ecosystem (21 plugins):** 8 runtime (Node, .NET, Python, Java, Go, PHP, Container, Windows Services), 5 database (PostgreSQL, MySQL, Redis, SQL Server, MongoDB), 2 messaging (Kafka, RabbitMQ), 4 tunnel (WireGuard, Cloudflare, SSH, FRP)
- **NIR (Infrastructure Registry):** Polymorphic entity store, 12-state machine, versioned snapshots
- **RAL (Runtime Abstraction Layer):** Unified contract — every entity exposes Start/Stop/Restart/Deploy/Backup
- **AI Copilot:** 20 agents, natural language queries, RCA, predictions, 34 MCP tools
- **Automation Engine:** 7 built-in rules (CPU spike, memory leak, disk full, tunnel down, SSL expiry, PM2 crash)
- **Blueprint Engine:** Multi-step workflow execution (3 built-in templates)
- **Knowledge Graph:** Full dependency graph, impact analysis, BFS path finding
- **Guardian Security:** SHA256 manifests, 10 secret patterns, 12 malware patterns, quarantine system
- **Marketplace:** 17 one-click installable services (Redis, PostgreSQL, Prometheus, Grafana, etc.)
- **WireGuard Orchestrator:** Subnet (100.64.0.0/10) allocation, key exchange, peer config distribution
- **MCP Server:** 34 tools for AI coding assistants (Claude Code, OpenCode, Cursor, etc.)
- **Multi-Tenancy:** Free/Pro/Enterprise plans, usage tracking, quota enforcement

## Current State (July 2026)
- 48 database tables, idempotent migrations
- 160+ REST API endpoints (v1 + v2)
- 104 Go source files across 25 packages
- 37 React pages with dark mode
- Go build: ✅ clean | TypeScript: ✅ clean
- Rust agent: ⚠️ needs compilation fixes (tonic TLS imports, cargo build errors)
- All code pushed to GitHub: github.com/rohitmore3192/narad
- Website: narad.pages.dev
- Default port: 9099 (NCC dashboard + API)
- Login: admin / admin / 1234

## Running Locally
```bash
# Windows (one command)
irm https://narad.pages.dev/install.ps1 | iex

# Linux
curl -sSL https://narad.pages.dev/install.sh | bash
```
Opens http://localhost:9099

## What's Working
- NCC backend compiles and runs (all APIs functional)
- Dashboard builds and serves (all 37 pages, login works)
- PostgreSQL + Redis integration
- Marketplace catalog (17 items)
- Automation rules, Blueprint engine, Knowledge Graph
- MCP server (narad-mcp binary)
- WireGuard orchestrator
- Agent download endpoint

## What Needs Work
- Rust agent compilation (11 errors — tonic TLS imports, mutable borrow issues)
- Agent setup mode (--setup flag) — designed but needs Rust fixes to compile
- Agent auto-registration — works when agent runs, but needs config file manually
- Windows Service install — agent runs as console app, not service
- Test coverage (55% — needs more unit + integration tests)
- Rust cross-compilation for Linux agents
- Production hardening (CI/CD, security audit, load testing)
