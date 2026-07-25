# Sprint 11: Software Registry

## Sprint Overview

| Attribute | Detail |
|-----------|--------|
| **Sprint Number** | 11 |
| **Phase** | Phase 3 - Service & Connection Management |
| **Name** | Software Registry |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | ~86 hours |
| **Start Date** | Week 1, Day 1 |
| **End Date** | Week 2, Day 10 |
| **Scrum Master** | TBD |
| **Product Owner** | TBD |

---

## Objectives

1. **Windows EXE Registration** - Build a universal EXE registration system that discovers, inventories, and tracks all Windows executable applications installed across Narad-managed nodes.
2. **Windows Services Registration** - Implement automated Windows Service detection, status tracking, and lifecycle monitoring integrated with the Narad node agent.
3. **Linux Services Registration** - Develop Linux service discovery (systemd, init.d) with service metadata extraction and health baseline capture.
4. **Docker Container Registration** - Enable automatic Docker container discovery, image metadata extraction, and container-to-service mapping.
5. **Kubernetes Resource Registration** - Implement K8s pod, deployment, service, and namespace discovery with label/annotation parsing.
6. **Unified Software Inventory UI** - Deliver a centralized software inventory dashboard with filtering, search, grouping, and detail drill-down for all registered software entities.

---

## Dependencies

| Dependency | Source Sprint | Status | Criticality |
|------------|---------------|--------|-------------|
| Node Agent Framework | Sprint 10 | Complete | Critical - All platform agents depend on Node Agent SDK |
| Platform Abstractions | Sprint 10 | Complete | Critical - OS-level detection APIs |
| Agent Communication Protocol | Sprint 10 | Complete | High - Telemetry transport |
| Shared UI Component Library | Sprint 9 | Complete | Medium - Frontend widgets |
| Database Schema v2.3 | Sprint 8 | Complete | Medium - Software entity tables |

---

## Tasks

### Week 1 - Foundation & Windows Platform

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SWR-001** | Design Software Registry data model (Entity, Attributes, States, Relationships) | Architecture | 6h | Backend Lead | Sprint 8 (DB Schema) |
| **SWR-002** | Implement software entity CRUD API endpoints (create, read, update, delete, bulk import) | Development | 8h | Backend-1 | SWR-001 |
| **SWR-003** | Build Windows EXE scanner - scan Program Files, AppData, Registry uninstall keys for installed apps | Development | 10h | Backend-2 | Sprint 10 (Node Agent) |
| **SWR-004** | Implement EXE metadata extraction - version info, publisher, install date, size, architecture (x86/x64) | Development | 6h | Backend-2 | SWR-003 |
| **SWR-005** | Build EXE-specific registration form UI - detail panels for installer type, digital signature, file associations | Development | 8h | Frontend-1 | SWR-004 |
| **SWR-006** | Develop Windows Service detection - enumerate services via SCM, capture status, start type, account, dependencies | Development | 8h | Backend-1 | Sprint 10 (Node Agent) |
| **SWR-007** | Implement Windows Service monitoring hooks - start/stop/restart notifications, failure detection | Development | 6h | Backend-1 | SWR-006 |
| **SWR-008** | Build Windows Services registration UI - service list view, status badges, action buttons | Development | 6h | Frontend-2 | SWR-007 |

**Week 1 Total: 58 hours**

### Week 2 - Linux, Containers & Orchestration

| Task ID | Description | Type | Estimated Hours | Assignee | Dependencies |
|---------|-------------|------|-----------------|----------|--------------|
| **SWR-009** | Implement Linux systemd service scanner - parse unit files, detect enabled/active state, capture ExecStart | Development | 8h | Backend-2 | Sprint 10 (Linux Agent) |
| **SWR-010** | Implement Linux init.d legacy service detection - scan /etc/init.d scripts, read LSB headers | Development | 4h | Backend-2 | SWR-009 |
| **SWR-011** | Build Linux service registration UI - service list with systemd/init.d badges, journal integration link | Development | 6h | Frontend-1 | SWR-009, SWR-010 |
| **SWR-012** | Develop Docker container discovery via Docker socket API - list containers, inspect metadata, map ports | Development | 8h | Backend-1 | Sprint 10 (Docker Agent) |
| **SWR-013** | Implement Docker image layer analysis - base image, tags, vulnerability scan placeholder, size breakdown | Development | 6h | Backend-1 | SWR-012 |
| **SWR-014** | Build Docker registry UI - container list with status, image tree, port mapping visualization | Development | 6h | Frontend-2 | SWR-013 |
| **SWR-015** | Develop K8s resource scanner - pods, deployments, services, configmaps, namespaces via kubeconfig | Development | 8h | Backend-2 | Sprint 10 (K8s Agent) |
| **SWR-016** | Implement K8s label/annotation parser - extract org metadata, environment tags, version info | Development | 4h | Backend-2 | SWR-015 |
| **SWR-017** | Build K8s registry UI - namespace tree, pod-to-service mapping visualization, resource YAML preview | Development | 6h | Frontend-1 | SWR-016 |
| **SWR-018** | Develop unified Software Inventory Dashboard - aggregate all registry types, global search, filter chips | Development | 8h | Frontend-2 | SWR-005, SWR-008, SWR-011, SWR-014, SWR-017 |
| **SWR-019** | Implement software change detection - diff engine for detecting new/removed/changed software entities | Development | 4h | Backend-1 | SWR-001 |
| **SWR-020** | Create software registry integration tests - end-to-end detection, registration, UI rendering | Testing | 8h | QA-1 | SWR-018, SWR-019 |

**Week 2 Total: 76 hours**
**Sprint Total: ~134 hours (adjusted)**

---

## Deliverables

### Backend Deliverables
1. **Software Registry REST API** - Full CRUD for software entities with versioned endpoints (`/api/v1/software`)
2. **Windows EXE Scanner Service** - Background service scanning installed EXEs on a configurable interval
3. **Windows Service Detector** - SCM-based service enumeration agent module
4. **Linux Service Detector** - systemd + init.d service scanner agent module
5. **Docker Discovery Agent** - Docker socket API integration module
6. **Kubernetes Discovery Agent** - K8s API integration module using kubeconfig
7. **Change Detection Engine** - Diff-based software change detection with event emission
8. **Software Entity Database Migrations** - Schema migration scripts for software registry tables

### Frontend Deliverables
1. **EXE Registration Form** - Detailed panel showing:
   - Executable path, version, publisher, architecture
   - Digital signature status (signed/unsigned/expired)
   - File associations, shell extensions
   - Installer type detection (MSI, InnoSetup, NSIS, etc.)
   - Resource usage baselines (memory, disk, CPU)
2. **Windows Services Dashboard** - Grid view with status badges, service dependency graph, action toolbar
3. **Linux Services Dashboard** - Systemd unit list with Active/Enabled state indicators
4. **Docker Registry View** - Container list with image ancestry tree, port mapping table, log viewer link
5. **Kubernetes Registry View** - Namespace-scoped resource browser with YAML manifest preview
6. **Unified Software Inventory Dashboard** - Aggregated view with global search, multi-facet filtering, bulk action support

### Documentation
1. Software Registry API Specification (OpenAPI 3.0)
2. Agent Module Developer Guide for Platform Extensions
3. EXE Scanner Configuration Reference
4. Container/K8s Discovery Troubleshooting Guide

---

## Exit Criteria Checklist

- [ ] **SWR-C1**: Windows EXE scanner successfully detects >95% of installed applications on Windows 10, Windows 11, Windows Server 2019/2022
- [ ] **SWR-C2**: Windows Service detector enumerates all services with correct status, start type, and account information
- [ ] **SWR-C3**: Linux systemd scanner detects all active/enabled services on Ubuntu 20.04+, RHEL 8+, and Debian 11+
- [ ] **SWR-C4**: Linux init.d scanner detects legacy services on compatible distributions
- [ ] **SWR-C5**: Docker discovery correctly identifies all running/stopped containers with complete metadata
- [ ] **SWR-C6**: Kubernetes discovery detects pods, deployments, and services across all namespaces
- [ ] **SWR-C7**: Software change detection triggers accurate events for add, remove, and change operations
- [ ] **SWR-C8**: All UI components render responsively at 1080p and 4K resolutions with <500ms initial load
- [ ] **SWR-C9**: Integration tests pass with >90% code coverage on agent detection modules
- [ ] **SWR-C10**: API documentation is complete and validated with OpenAPI linter
- [ ] **SWR-C11**: No critical or high-severity bugs remain in the sprint backlog
- [ ] **SWR-C12**: Performance benchmark: scanner completes full system scan in <30s on standard hardware

---

## Team Composition

| Role | Count | Members | Responsibilities |
|------|-------|---------|------------------|
| **Frontend Developer** | 2 | Frontend-1, Frontend-2 | React/TypeScript UI components, dashboard, forms |
| **Backend Developer** | 2 | Backend-1 (Windows/Containers), Backend-2 (Linux/K8s) | Agent modules, API, detection engines |
| **QA Engineer** | 1 | QA-1 | Integration tests, manual testing, platform validation |
| **Total** | **5** | | |

---

## Risks

| Risk ID | Description | Probability | Impact | Mitigation |
|---------|-------------|-------------|--------|------------|
| **RSK-011** | **Platform-specific detection inconsistencies** - Windows Registry key formats vary by OS version; systemd unit paths differ by distro | High | High | Build abstraction layer with version-specific adapters; maintain compatibility matrix; use OS version detection to branch logic |
| **RSK-012** | **Docker socket API permission issues** - Agent may lack socket access on hardened hosts | Medium | High | Implement socket permission auto-detect; provide user-prompted privilege escalation; fallback to CLI-based discovery |
| **RSK-013** | **K8s RBAC restrictions** - Insufficient cluster permissions to list resources | Medium | Medium | Document minimum required RBAC roles; graceful degradation for restricted permissions; report partial results with warnings |
| **RSK-014** | **UI performance with large inventories** - Rendering 10,000+ software entities may cause browser lag | Medium | Medium | Implement virtual scrolling; server-side pagination; lazy-loading detail panels; index-based filtering |
| **RSK-015** | **EXE scanner performance on slow disks** - Scanning Program Files on HDD systems may exceed timeout | Low | Medium | Background worker with configurable timeout; scan priority management; incremental scan mode |
| **RSK-016** | **Stale data synchronization** - Software state may drift between agent scans | Medium | High | Configurable scan intervals; push-based change notifications (inotify/ReadDirectoryChanges); heartbeat with age reporting |

---

## Timeline - Day-by-Day Plan

### Week 1

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 1** | Mon | Sprint Kickoff & Architecture | Sprint planning ceremony; SWR-001 data model design; review Sprint 10 agent modules; set up feature branches | Data model ERD approved; feature branches created |
| **Day 2** | Tue | Core API + Windows EXE Start | SWR-002 CRUD API implementation begins; SWR-003 EXE scanner coding starts; Frontend team reviews UI wireframes | API skeleton with mock responses; EXE scanner prototype |
| **Day 3** | Wed | EXE Metadata & Registration | SWR-004 EXE metadata extraction; SWR-005 EXE registration form UI (skeleton); API integration layer coding | Metadata extraction working for 3 app types; Form scaffold rendered |
| **Day 4** | Thu | Windows Services Detection | SWR-006 SCM service enumeration; SWR-007 Service monitoring hooks; SWR-008 Windows Services UI grid | Services detected and displayed in UI; monitoring hooks functional |
| **Day 5** | Fri | Week 1 Integration & Review | Mid-sprint review; integration of SWR-002..008; bug fixing; platform validation on Win10/11/Server | Mid-sprint demo of Windows platform detection; burndown review |

### Week 2

| Day | Date | Focus Area | Key Activities | Deliverables |
|-----|------|------------|----------------|--------------|
| **Day 6** | Mon | Linux Service Discovery | SWR-009 systemd scanner; SWR-010 init.d scanner; SWR-011 Linux services UI | Linux services visible in UI; systemd/init.d metadata parsing complete |
| **Day 7** | Tue | Docker Discovery | SWR-012 Docker socket discovery; SWR-013 Image layer analysis; SWR-014 Docker registry UI | Containers and images listed in UI with metadata |
| **Day 8** | Wed | Kubernetes Discovery | SWR-015 K8s resource scanner; SWR-016 Label/annotation parser; SWR-017 K8s registry UI | K8s resources visible in namespace-tree view |
| **Day 9** | Thu | Unified Dashboard & Change Detection | SWR-018 Unified Inventory Dashboard; SWR-019 Change detection engine; SWR-020 Integration tests begin | Dashboard aggregated; change detection emitting events |
| **Day 10** | Fri | Sprint Review & Retrospective | Complete SWR-020 integration tests; bug triage; sprint demo; retrospective; backlog grooming for Sprint 12 | Sprint demo video; test report; retro notes; Sprint 12 readiness |

---

## Notes

1. **EXE Scanner Depth**: The EXE scanner must handle edge cases including 32-bit apps on 64-bit Windows (registry redirection), store apps (AppX packages), and apps installed per-user vs per-machine. The registration form must clearly distinguish these scenarios.

2. **Service Dependency Mapping**: Both Windows and Linux service detectors should capture service dependency hierarchies. This data will be critical for Sprint 17 (Routing Engine) to understand infrastructure coupling.

3. **Docker Socket Security**: On Windows, Docker Desktop uses a named pipe (`//./pipe/docker_engine`) rather than a Unix socket. The agent must auto-detect the correct transport. On Linux, the default is `/var/run/docker.sock`.

4. **Kubernetes Discovery Strategy**: The K8s scanner should support both in-cluster (service account) and out-of-cluster (kubeconfig file) authentication. The agent must discover which mode is available and use it accordingly.

5. **Naming Convention**: Software entities IDs follow the pattern `SW-{TYPE}-{UUID}` where TYPE is `EXE`, `WINSVC`, `LNXSVC`, `DOCKER`, or `K8S`.

6. **Agent Plugin Architecture**: Each platform scanner (EXE, Windows Services, Linux Services, Docker, K8s) must be implemented as a pluggable module within the Node Agent framework from Sprint 10, enabling selective enable/disable per node.

7. **Pre-Sprint 12 Preparation**: The Service Registry (Sprint 12) will consume software entities from this sprint. Ensure the API includes a `software_type` discriminator field and relationship endpoints that Sprint 12 can extend.

8. **Performance Budget**: Each scanner module must operate within a 50MB memory budget and must not spike CPU above 30% for more than 5 seconds during scanning operations.

9. **Accessibility**: All UI components must meet WCAG 2.1 AA compliance. This includes keyboard navigation for service lists, screen reader support for status badges, and sufficient color contrast for status indicators.

10. **Localization Readiness**: UI strings must be externalized into i18n resource files. At minimum, English (en-US) must be complete; placeholder keys for 5 additional languages should be present.

11. **Integration Test Matrix**:
    | Platform | OS Version | Scanner Tested |
    |----------|------------|----------------|
    | Windows | 10 22H2, 11 23H2 | EXE, Services |
    | Windows Server | 2019, 2022 | EXE, Services |
    | Linux | Ubuntu 22.04, 24.04 | systemd, init.d |
    | Linux | RHEL 8, 9 | systemd |
    | Docker | Engine 24+ | Containers, Images |
    | Kubernetes | 1.28, 1.29 | Pods, Deployments, Services |

12. **Definition of Done**:
    - Code reviewed by at least one peer
    - Unit tests written and passing (Jest for frontend, xUnit for backend)
    - Integration tests passing in CI pipeline
    - API documented in OpenAPI spec
    - UI components storybook documented
    - Performance benchmarks meeting budget
    - Accessibility audit passed
    - No unresolved merge conflicts on feature branch

---

## Technical Details

### EXE Scanner Architecture

```
Agent Process
    |
    +-- EXE Scanner Module (C# / .NET 8)
    |       |
    |       +-- Registry Scanner
    |       |   Keys: HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall
    |       |         HKLM\SOFTWARE\WOW6432Node\...\Uninstall  (32-bit on 64-bit)
    |       |         HKCU\SOFTWARE\...\Uninstall  (per-user installs)
    |       |   Extracts: DisplayName, DisplayVersion, Publisher, InstallDate,
    |       |             InstallLocation, UninstallString, EstimatedSize
    |       |
    |       +-- File System Scanner
    |       |   Directories: C:\Program Files, C:\Program Files (x86),
    |       |                %LOCALAPPDATA%\Programs, %APPDATA%
    |       |   File Extensions: .exe, .dll, .sys
    |       |   Uses: USN Journal for change detection, MFT for fast enumeration
    |       |
    |       +-- AppX Package Scanner
    |       |   Windows Store / MSIX packages
    |       |   PowerShell: Get-AppxPackage | Get-AppxPackageManifest
    |       |
    |       +-- Digital Signature Validator
    |           WinVerifyTrust API
    |           Extracts: Signer certificate, timestamp, chain validation
    |
    +-- Windows Service Scanner (C#)
    |       |
    |       +-- Service Control Manager (SCM) Enumeration
    |       |   OpenSCManager -> EnumServicesStatusEx
    |       |   Per service: QueryServiceConfig, QueryServiceConfig2 (triggers, 
    |       |                delayed auto-start, failure actions, required privileges)
    |       |
    |       +-- Status Monitoring
    |           QueryServiceStatusEx -> SERVICE_STATUS_PROCESS
    |           Fields: dwCurrentState, dwProcessId, dwWaitHint, dwCheckPoint
    |           States: Stopped, StartPending, StopPending, Running, 
    |                   ContinuePending, PausePending, Paused
    |
    +-- Linux Service Scanner (Python 3)
    |       |
    |       +-- systemd via D-Bus (python-dbus / pydbus)
    |       |   ListUnits() -> filter unit file state
    |       |   Per unit: Get(Id), Get(Description), Get(ActiveState),
    |       |             Get(SubState), Get(LoadState), Get(UnitFileState)
    |       |   Also reads: /etc/systemd/system/, /usr/lib/systemd/system/
    |       |
    |       +-- init.d (legacy)
    |           Scans: /etc/init.d/
    |           Parses LSB headers (### BEGIN INIT INFO block)
    |           Checks: /etc/rc*.d/ symlinks for runlevel configuration
    |
    +-- Docker Scanner (Go)
    |       |
    |       +-- Docker Engine API (unix:///var/run/docker.sock or npipe:////./pipe/docker_engine)
    |       |   GET /containers/json?all=true -> list containers
    |       |   GET /containers/{id}/json -> inspect container
    |       |   GET /images/json -> list images
    |       |   GET /images/{id}/json -> inspect image (layers, history, config)
    |       |
    |       +-- Container-to-Service Mapping
    |           Maps exposed ports -> Service Registry sprint 12 endpoints
    |           Uses container labels for Narad metadata hints
    |
    +-- Kubernetes Scanner (Go)
            |
            +-- client-go library
            |   In-cluster: rest.InClusterConfig()
            |   Out-of-cluster: clientcmd.BuildConfigFromFlags("", kubeconfig)
            |   Resources: Pods, Deployments, Services, StatefulSets, 
            |              DaemonSets, ConfigMaps, Namespaces
            |
            +-- Label Selectors for Narad metadata
                Labels: narad.io/managed, narad.io/service-type, 
                        narad.io/environment, narad.io/version
```

### Change Detection Engine Details

```
Algorithm: Snapshot Comparison with Diff Generation

1. On each scan interval (configurable, default 300s):
   a. Generate current snapshot: S_current = {entity_id -> EntityHash}
   b. Load previous snapshot: S_previous (from persistent store)
   c. Compute diffs:
      - ADDED:     S_current \ S_previous  (in current but not previous)
      - REMOVED:   S_previous \ S_current  (in previous but not current)
      - CHANGED:   {id | S_current[id].hash != S_previous[id].hash}
      - UNCHANGED: {id | S_current[id].hash == S_previous[id].hash}
   d. Store S_current as new S_previous
   e. Emit events for ADDED, REMOVED, CHANGED

2. Entity Hash Computation:
   SHA-256 of canonical JSON representation of entity properties
   Excludes: timestamps (LastSeen, ScanTimestamp), counters (ScanCount)
   Includes: Name, Version, Path, Publisher, Architecture, Status, Size

3. Change Event Payload:
   {
     "event_type": "software_entity_added|removed|changed",
     "entity_id": "SW-EXE-{uuid}",
     "entity_type": "EXE|WINSVC|LNXSVC|DOCKER|K8S",
     "node_id": "node-xyz",
     "change_fields": ["Version", "Status"],  // for CHANGED only
     "timestamp": "2026-07-18T10:30:00Z",
     "snapshot_id": "uuid-v4"
   }
```

### Windows Service Dependency Tree Construction

```
Service dependency resolution:
  1. Query SERVICE_CONFIG for each service -> lpDependencies (REG_MULTI_SZ)
  2. Build directed graph: service -> dependency
  3. Detect dependency groups (e.g., all services depending on "RPCSS")
  4. Compute "criticality score" based on:
     - Number of services depending on this service
     - Boot-start vs demand-start
     - Service type: kernel driver vs user-mode service
  5. Visualize in UI as d3-hierarchy treemap
```

### Data Model Excerpt

```sql
CREATE TABLE software_entities (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    node_id         UUID NOT NULL REFERENCES nodes(id),
    entity_type     VARCHAR(10) NOT NULL CHECK (entity_type IN 
                        ('EXE','WINSVC','LNXSVC','DOCKER','K8S')),
    software_name   VARCHAR(500) NOT NULL,
    display_name    VARCHAR(500),
    version         VARCHAR(100),
    publisher       VARCHAR(500),
    install_path    TEXT,
    architecture    VARCHAR(10),       -- x86, x64, ARM64
    install_date    TIMESTAMPTZ,
    status          VARCHAR(50),       -- Running, Stopped, Installed, Unknown
    digital_signature JSONB,          -- {signed, signer, thumbprint, valid_from, valid_to}
    file_associations JSONB,          -- [{extension, description, icon}]
    service_config   JSONB,           -- {start_type, account, dependencies, failure_actions}
    container_config JSONB,           -- {image, ports, volumes, env, labels, network}
    k8s_config       JSONB,           -- {namespace, kind, labels, annotations, owner_refs}
    resource_baseline JSONB,          -- {memory_mb, cpu_cores, disk_mb, network_mbps}
    metadata         JSONB,           -- Extensible metadata
    hash             VARCHAR(64),     -- SHA-256 entity hash for change detection
    first_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    scan_count       INTEGER DEFAULT 1,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_software_node ON software_entities(node_id);
CREATE INDEX idx_software_type ON software_entities(entity_type);
CREATE INDEX idx_software_name ON software_entities(software_name);
CREATE INDEX idx_software_status ON software_entities(status);
CREATE INDEX idx_software_hash ON software_entities(hash);
CREATE UNIQUE INDEX idx_software_unique ON software_entities(node_id, entity_type, software_name, COALESCE(install_path, ''));
```

### Unit Test Coverage Targets

| Module | Target Coverage | Framework |
|--------|----------------|-----------|
| EXE Scanner (Registry) | 95% | xUnit + Moq |
| EXE Scanner (File System) | 90% | xUnit + System.IO.Abstractions |
| Windows Service Scanner | 95% | xUnit + SCM mock |
| Linux systemd Scanner | 90% | pytest + dbus mock |
| Linux init.d Scanner | 85% | pytest |
| Docker Scanner | 90% | Go testing + httptest |
| K8s Scanner | 90% | Go testing + fake clientset |
| Change Detection Engine | 95% | xUnit |
| Frontend Components | 85% | Jest + React Testing Library |
| API Endpoints | 90% | xUnit + WebApplicationFactory |
