# Software Registry — Design Specification

## Document Information

| Field | Value |
|---|---|
| Document Type | Module Design |
| Version | v1.0.0 |
| Status | Review |
| Sprint | 11 |
| Owner | Backend Engineer |

---

## 1. Overview

The Software Registry catalogs all software applications, services, containers, and processes running on managed servers. It supports auto-discovery via agents, version tracking, dependency mapping, and health checks.

## 2. Data Model

See `06_Database/DBDictionary.md` Section 2 for complete table specification.

### Key Tables

| Table | Purpose |
|---|---|
| `software_entries` | Software name, version, vendor, install path, ports, commands |
| `software_versions` | Version history with release dates and changelogs |
| `software_dependencies` | Directed dependency graph (software depends on other software) |
| `software_health_checks` | Per-software health check configs |

## 3. Software Types

| Type | Examples | Discovery Method | Registry |
|---|---|---|---|
| **Windows EXE** | TalkDelta, Vega, TalkOffice | Process scan + install path | Named Pipes / TCP |
| **Windows Service** | SQL Server, IIS | Windows Service Manager | Service name |
| **Linux Service (systemd)** | nginx, postgresql, docker | systemd unit scan | Unit name |
| **Docker Container** | Any containerized app | Docker socket API | Container ID + image |
| **Kubernetes Workload** | Deployments, StatefulSets | K8s API | Namespace + name |

## 4. Agent-Side Discovery

```
Agent scan loop (every 5 min):
  1. List running processes → match against known patterns
  2. List systemd services → extract name, status, ports
  3. List Windows services → extract name, status
  4. Docker: list containers → extract image, ports, health
  5. Scan listening ports → protocol detection (HTTP/gRPC)
  6. Report discovered software to NCC via heartbeat channel
```

## 5. Health Checks

| Type | Method | Example |
|---|---|---|
| HTTP | GET health endpoint, check status code | `GET http://localhost:8080/health` |
| TCP | Connect to port, verify open | TCP connect to port 5432 |
| Process | Check if process is running | `pgrep nginx` |
| Script | Execute custom script, check exit code | `systemctl is-active postgresql` |

Configurable: interval, timeout, success threshold (consecutive successes to mark healthy), failure threshold.

## 6. API Endpoints

See `07_APIs/APICatalog.md` Section 5 for complete REST API specification (8 endpoints).

---

*Document Status: Review*
