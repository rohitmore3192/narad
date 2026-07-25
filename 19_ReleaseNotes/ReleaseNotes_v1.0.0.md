# Narad Release Notes — v1.0.0

> **Status:** Published | **Date:** July 2026 | **Type:** Major Release

## Overview
Narad v1.0.0 is the first production release of the Universal Enterprise Connectivity Platform. This release delivers the complete Phase 1 scope: server registry, software registry, connection management, encrypted tunnels, AI-powered operations, and a comprehensive dashboard.

## New Features

### Core Platform
- **NCC Control Center:** Go-based REST + gRPC server with 147 API endpoints
- **Narad Agent:** Rust-based lightweight agent (< 30 MB binary)
- **Dashboard:** React 18 + TypeScript with 30 routes, dark theme, Framer Motion animations

### Registries
- Server Registry: CRUD, health tracking, hardware inventory, agent registration
- Software Registry: CRUD, version history, dependencies, health checks
- API Registry: CRUD, OpenAPI import/export, versioning
- Service Registry: CRUD, instance tracking, capability search

### Connectivity
- Connection Manager: 12 protocols, templates, test/enable/disable
- Tunnel Engine: mTLS 1.3 encrypted Agent↔Agent tunnels
- Service Discovery: Auto-resolution, capability-based discovery
- Routing Engine: Round-robin, weighted, least-connections, consistent hashing
- Bridge SDK: Client registration with API key management

### AI Operations
- Multi-LLM Router: DeepSeek, OpenAI, Claude, Local fallback
- 13 AI Agents: Sentinel, Tunnel Master, Service Guardian, RCA Investigator, Self-Healing, etc.
- Digital Twin: Infrastructure snapshot + simulation
- AI Governance: Advisory/Approval/Autonomous modes
- Performance Scoring: Per-server + global AI health scores

### Operations
- BOD/EOD Automation: 12 scheduled tasks with retry + escalation
- Alert Engine: 8 notification channels (Email, Slack, Teams, SMS, PagerDuty, etc.)
- RCA Engine: Incident management, timeline, root cause reports
- Audit Logging: Immutable hash-chained audit trail

### Security
- JWT Authentication with refresh token rotation
- MFA via TOTP with backup codes
- 6-role RBAC with 36 granular permissions
- CSRF protection, rate limiting, input sanitization
- Security headers (CSP, HSTS, X-Frame-Options)

### Installation
- 14-step Enterprise SetupWizard with live validation
- System Diagnostics page with health scoring
- Silent installation via JSON config
- Backup & Restore API

## Known Issues
- Docker deployment requires WSL2 on Windows
- Dashboard bundle > 500 KB (code splitting planned for v1.1)
- Light mode not fully implemented
- gRPC heartbeat uses unary fallback (true bidirectional streaming in v1.1)

## Upgrade Notes
1. Backup database before upgrading
2. Schema migration runs automatically on NCC start
3. Agent v1.0 required for new features
4. Existing .env compatible with v1.0.0

## Deprecations
- `main.tsx` standalone app (replaced by App.tsx React Router)
- `comp/` directory (consolidated into components/)
- Go agent stubs (replaced by Rust agent)
