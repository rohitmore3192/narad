# Narad Knowledge Base - Master Index

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 18-Jul-2026  
> **Owner:** Engineering / Architecture  
> **Audience:** All

---

## Purpose

This document is the **master table of contents** for the Narad Knowledge Base. It provides a complete, searchable listing of every folder and every document with descriptions, status, version tracking, and cross-references.

---

## 00 - Project

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 00.01 | `KBIndex.md` | Master index of all KB documents (this file) | Approved | 1.0.0 | 18-Jul-2026 | All folders |
| 00.02 | `ProjectCharter.md` | Project charter, mission, and governance | Approved | 1.0.0 | 17-Jul-2026 | `01_ProductVision/` |
| 00.03 | `TeamStructure.md` | Team organization, roles, contact information | Approved | 1.0.0 | 17-Jul-2026 | `16_DeveloperGuide/` |
| 00.04 | `Glossary.md` | Domain glossary — 65+ terms with definitions and cross-references | Approved | 1.0.0 | 18-Jul-2026 | All folders |
| 00.05 | `EditorialWorkflow.md` | Editorial workflow, content lifecycle, SLA, roles, and governance | Approved | 1.0.0 | 18-Jul-2026 | `00_Project/Templates/` |
| 00.06 | `Templates/` | Documentation templates (PRD, ADR, Sprint Retro, Meeting Notes, Risk Register) | Approved | 1.0.0 | 18-Jul-2026 | `00_Project/EditorialWorkflow.md` |

---

## 01 - Product Vision

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 01.01 | `Vision.md` | Product vision, mission, and core principles | Approved | 1.0.0 | 18-Jul-2026 | `01_ProductVision/`, `PRD_Narad_v1.0.md` |
| 01.02 | `Roadmap.md` | Phased product and technology roadmap (Q3 2026 – Q4 2027) | Approved | 1.0.0 | 18-Jul-2026 | `22_SprintPlanning/30SprintMasterPlan.md` |
| 01.03 | `Scope.md` | Product scope — in scope, out of scope, future scope | Approved | 1.0.0 | 18-Jul-2026 | `PRD_Narad_v1.0.md` |
| 01.04 | `Goals.md` | Strategic goals and measurable KPIs | Approved | 1.0.0 | 18-Jul-2026 | `PRD_Narad_v1.0.md` |
| 01.05 | `ProductPositioning.md` | Competitive analysis, differentiation, and go-to-market strategy | Approved | 1.0.0 | 18-Jul-2026 | `PRD_Narad_v1.0.md` |
| 01.06 | `FeatureList.md` | Complete feature list with MoSCoW prioritization (179 features) | Approved | 1.0.0 | 18-Jul-2026 | `PRD_Narad_v1.0.md`, `22_SprintPlanning/` |

---

## 02 - BRS (Business Requirement Specifications)

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 02.01 | `PRD_Narad_v1.0.md` | Product Requirements Document for Narad platform — full functional and non-functional requirements | Review | 1.0.0 | 18-Jul-2026 | `01_ProductVision/`, `03_SRS/`, `22_SprintPlanning/` |
| 02.02 | `BRS_ODIN.md` | Business requirements for ODIN Trading Platform | Draft | - | - | `03_SRS/SRS_ODIN.md`, `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 02.03 | `BRS_TalkDelta.md` | Business requirements for TalkDelta analytics | Draft | - | - | `03_SRS/SRS_TalkDelta.md` |
| 02.04 | `BRS_TalkOffice.md` | Business requirements for TalkOffice operations | Draft | - | - | `03_SRS/SRS_TalkOffice.md` |
| 02.05 | `BRS_AIALGO.md` | Business requirements for AI ALGO | Draft | - | - | `03_SRS/SRS_AIALGO.md` |
| 02.06 | `BRS_StrategyFactory.md` | Business requirements for Strategy Factory | Draft | - | - | `03_SRS/SRS_StrategyFactory.md` |
| 02.07 | `BRS_Governance.md` | Business requirements for governance systems | Draft | - | - | `21_AlgoIQ_Ecosystem/BusinessWorkflow.md` |

---

## 03 - SRS (Software Requirement Specifications)

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 03.01 | `OrgEnvSiteManagement.md` | Organization, Environment & Site Management — entity model, data model, APIs, isolation | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/`, `06_Database/` |
| 03.02 | `ServerRegistry.md` | Server Registry — lifecycle, registration flows, agent gRPC API, design spec | Review | 1.0.0 | 18-Jul-2026 | `06_Database/DBDictionary.md`, `07_APIs/APICatalog.md` |
| 03.03 | `SoftwareRegistry.md` | Software Registry — types, agent discovery, health checks, design spec | Review | 1.0.0 | 18-Jul-2026 | `06_Database/DBDictionary.md` |
| 03.04 | `ServiceRegistry.md` | Service Registry — types, instances, capabilities, dependency model, design spec | Review | 1.0.0 | 18-Jul-2026 | `06_Database/`, `07_APIs/APICatalog.md` |
| 03.05 | `SRS_ODIN.md` | Software requirements for ODIN Trading Platform | Draft | - | - | `02_BRS/BRS_ODIN.md` |
| 03.06 | `SRS_Engines.md` | Combined SRS for all 10 engines | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |

---

## 04 - HLD (High-Level Design)

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 04.01 | `HLD_Narad_v1.0.md` | High-Level Design — system architecture, NCC/Agent design, deployment models, security, comms | Review | 1.0.0 | 18-Jul-2026 | `09_Architecture/`, `22_SprintPlanning/Sprint_03` |
| 04.02 | `HLD_Outline.md` | Initial HLD skeleton (superseded by HLD_Narad_v1.0.md) | Archived | — | 17-Jul-2026 | — |

---

## 05 - LLD (Low-Level Design)

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 05.01 | `LLD_Ganesh.md` | Detailed design for Ganesh analytics engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.02 | `LLD_Lakshmi.md` | Detailed design for Lakshmi data engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.03 | `LLD_Surya.md` | Detailed design for Surya execution engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.04 | `LLD_Vega.md` | Detailed design for Vega risk engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.05 | `LLD_Kavach.md` | Detailed design for Kavach security engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.06 | `LLD_Suchak.md` | Detailed design for Suchak notification engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.07 | `LLD_Garuda.md` | Detailed design for Garuda gateway engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.08 | `LLD_Rakshak.md` | Detailed design for Rakshak guard engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.09 | `LLD_Manthan.md` | Detailed design for Manthan ML/AI engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 05.10 | `LLD_Chitragupta.md` | Detailed design for Chitragupta audit engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |

---

## 06 - Database

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 06.01 | `DBDictionary.md` | Complete table dictionary — 12+ tables with columns, types, constraints, indexes, sample rows | Approved | 1.0.0 | 18-Jul-2026 | `06_Database/ERDiagram.md` |
| 06.02 | `ERDiagram.md` | Master Entity Relationship Diagram — Mermaid diagrams with all entities and relationships | Approved | 1.0.0 | 18-Jul-2026 | `06_Database/DBDictionary.md` |
| 06.03 | `MigrationGuide.md` | Database migration guide — golang-migrate, naming, CI/CD, rollback, best practices | Approved | 1.0.0 | 18-Jul-2026 | `16_DeveloperGuide/` |
| 06.04 | `ConfigurationModel.md` | Configuration model — NCC and Agent config schemas, hierarchy, env vars, feature flags, Vault | Review | 1.0.0 | 18-Jul-2026 | `09_Architecture/` |
| 06.05 | `MetadataModel.md` | Metadata model & versioning — entity metadata fields, versioning strategy, change tracking, search | Review | 1.0.0 | 18-Jul-2026 | `06_Database/ConfigurationModel.md` |

---

## 07 - APIs

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 07.01 | `APIStandards.md` | REST/gRPC/WebSocket design standards — URL structure, methods, errors, pagination, auth | Approved | 1.0.0 | 18-Jul-2026 | `07_APIs/` |
| 07.02 | `APICatalog.md` | Complete API catalog — 102 endpoints across 14 domains with auth, rate limits, patterns | Review | 1.0.0 | 18-Jul-2026 | `07_APIs/APIStandards.md` |
| 07.03 | `WebSocketStandards.md` | WebSocket API standards — endpoints, message format, channels, reconnection, rate limiting | Review | 1.0.0 | 18-Jul-2026 | `07_APIs/APIStandards.md` |
| 07.04 | `SDKSpecifications.md` | SDK specifications — Go, Python, Node.js, Java, C++, .NET APIs with usage examples | Review | 1.0.0 | 18-Jul-2026 | `07_APIs/APICatalog.md` |

---

## 08 - UI/UX

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 08.01 | `DesignSystem.md` | Complete design system — tokens, components, icons, accessibility, theming | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/LayoutGuidelines.md`, `18_UserGuide/` |
| 08.02 | `LayoutGuidelines.md` | Application shell layout — sidebar, header, content area, responsive breakpoints, loading/error states | Review | 1.0.0 | 18-Jul-2026 | `08_UI_UX/DesignSystem.md` |
| 08.03 | `Dashboard.md` | Dashboard UI specification — widget grid, real-time data, role-based views | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/DesignSystem.md` |
| 08.04 | `ServerExplorer.md` | Server Explorer UI — master-detail layout, server list, detail tabs, registration wizard | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/UserFlows.md` |
| 08.05 | `ConnectionManager.md` | Connection Manager UI — connection table, topology map, connection wizard | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/UserFlows.md` |
| 08.06 | `APIRegistry.md` | API Registry UI — catalog, detail panel, OpenAPI import, monitoring | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/UserFlows.md` |
| 08.07 | `DocumentationModule.md` | Documentation Module UI — tree browser, markdown renderer, search, versioning | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/UserFlows.md` |
| 08.08 | `Settings.md` | Settings UI — two-panel layout, all setting groups, form patterns | Approved | 1.0.0 | 18-Jul-2026 | `08_UI_UX/UserFlows.md` |
| 08.09 | `UserFlows.md` | Complete user flows — setup wizard, server onboarding, connections, incident response, RBAC | Approved | 1.0.0 | 18-Jul-2026 | All `08_UI_UX/` docs |
| 08.10 | `Personas/` | User persona documents (5 personas: Platform Engineer, SRE, Architect, Developer, Security Engineer) | Approved | 1.0.0 | 18-Jul-2026 | `01_ProductVision/`, `02_BRS/PRD_Narad_v1.0.md` |

---

## 09 - Architecture

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 09.01 | `ADRs.md` | Architecture Decision Records — 12 decisions covering tech stack, security, deployment | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/`, `05_LLD/` |
| 09.02 | `SystemArchitecture.md` | System architecture — C4 diagrams, component interactions, data flow | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/HLD_Narad_v1.0.md` |
| 09.03 | `TopologyExplorer.md` | Topology Explorer design — data model, visualization, interactions, real-time updates | Review | 1.0.0 | 18-Jul-2026 | `08_UI_UX/Dashboard.md` |
| 09.04 | `CommunicationProtocol.md` | Agent-NCC, Agent-Agent, and external communication protocol design | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |
| 09.05 | `HeartbeatProtocol.md` | Heartbeat protocol — 250ms bidirectional gRPC streaming specification | Review | 1.0.0 | 18-Jul-2026 | `09_Architecture/CommunicationProtocol.md` |
| 09.06 | `MessageFormat.md` | Message format and serialization — protobuf schemas, binary framing | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |
| 09.07 | `TunnelProtocol.md` | Tunnel protocol — mTLS, multiplexing, framing, compression, flow control | Review | 1.0.0 | 18-Jul-2026 | `09_Architecture/Encryption.md` |
| 09.08 | `Encryption.md` | Encryption architecture — TLS 1.3, certificate management, Vault integration | Review | 1.0.0 | 18-Jul-2026 | `10_Security/` |
| 09.09 | `Deployment.md` | Deployment architecture — Docker, Kubernetes, environments, CI/CD | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/HLD_Narad_v1.0.md` |
| 09.10 | `RoutingEngine.md` | Routing engine design — load balancing, failover, geographic routing | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |
| 09.11 | `Monitoring.md` | Monitoring architecture — Prometheus metrics, health checks, dashboards | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |
| 09.12 | `Authentication.md` | Authentication architecture — JWT, mTLS, OIDC, RBAC | Review | 1.0.0 | 18-Jul-2026 | `10_Security/` |
| 09.13 | `Backup.md` | Backup and disaster recovery architecture | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |
| 09.14 | `Docker.md` | Docker configuration and containerization strategy | Review | 1.0.0 | 18-Jul-2026 | `09_Architecture/Deployment.md` |
| 09.15 | `CodingStandards.md` | Architecture-level coding standards and patterns | Review | 1.0.0 | 18-Jul-2026 | `23_DevelopmentRules/` |
| 09.16 | `UniversalIntegrationFramework.md` | Universal integration framework — connector pattern, plugin architecture | Review | 1.0.0 | 18-Jul-2026 | `04_HLD/` |

---

## 10 - Security

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 10.01 | `SecurityPolicy.md` | Information security policy framework | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| 10.02 | `ThreatModel.md` | Threat modeling for all systems (STRIDE) | Draft | - | - | `09_Architecture/` |
| 10.03 | `PentestReports.md` | Penetration test findings and remediation | Draft | - | - | `20_AuditReports/` |
| 10.04 | `DataClassification.md` | Data classification and handling policy | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| 10.05 | `BCP_DR.md` | Business continuity and disaster recovery plans | Draft | - | - | `12_Runbooks/`, `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |

---

## 11 - Test Cases

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 11.01 | `TestStrategy.md` | Overall test strategy and methodology | Draft | - | - | `03_SRS/` |
| 11.02 | `TC_Engines.md` | Test cases for all 10 engines | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 11.03 | `TC_ODIN.md` | Test cases for ODIN Trading Platform | Draft | - | - | `03_SRS/SRS_ODIN.md` |
| 11.04 | `TC_TalkDelta.md` | Test cases for TalkDelta | Draft | - | - | `03_SRS/SRS_TalkDelta.md` |
| 11.05 | `TC_StrategyFactory.md` | Test cases for Strategy Factory | Draft | - | - | `03_SRS/SRS_StrategyFactory.md` |
| 11.06 | `PerformanceTests.md` | Performance and load test plans | Draft | - | - | `04_HLD/` |
| 11.07 | `AutomationFramework.md` | Test automation framework documentation | Draft | - | - | `16_DeveloperGuide/` |

---

## 12 - Runbooks

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 12.01 | `RB_Ganesh.md` | Operational runbook for Ganesh engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.02 | `RB_Lakshmi.md` | Operational runbook for Lakshmi engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.03 | `RB_Surya.md` | Operational runbook for Surya engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.04 | `RB_Vega.md` | Operational runbook for Vega engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.05 | `RB_Suchak.md` | Operational runbook for Suchak engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.06 | `RB_Garuda.md` | Operational runbook for Garuda engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.07 | `RB_Kavach.md` | Operational runbook for Kavach engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.08 | `RB_Rakshak.md` | Operational runbook for Rakshak engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.09 | `RB_Manthan.md` | Operational runbook for Manthan engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.10 | `RB_Chitragupta.md` | Operational runbook for Chitragupta engine | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 12.11 | `RB_Infrastructure.md` | Infrastructure operational runbooks | Draft | - | - | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |
| 12.12 | `RB_IncidentResponse.md` | Incident response playbooks | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |

---

## 13 - Help

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 13.01 | `GettingStarted.md` | Getting started guide — key concepts, login, adding servers, common tasks | Approved | 1.0.0 | 18-Jul-2026 | `18_UserGuide/` |
| 13.02 | `QuickReference.md` | Quick reference cards for common tasks and commands | Approved | 1.0.0 | 18-Jul-2026 | `13_Help/GettingStarted.md` |
| 13.03 | `Glossary.md` | Quick glossary reference (linked to full glossary) | Approved | 1.0.0 | 18-Jul-2026 | `00_Project/Glossary.md` |
| 13.04 | `KBPlatformSpec.md` | KB Platform specification — portal, search framework, versioning, navigation, help center | Review | 1.0.0 | 18-Jul-2026 | `08_UI_UX/DocumentationModule.md` |

---

## 14 - FAQ

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 14.01 | `FAQ_General.md` | General FAQs about the ecosystem | Draft | - | - | `README.md` |
| 14.02 | `FAQ_Trading.md` | Trading-related FAQs | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 14.03 | `FAQ_Technical.md` | Technical/dev FAQs | Draft | - | - | `16_DeveloperGuide/` |
| 14.04 | `FAQ_Security.md` | Security and compliance FAQs | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| 14.05 | `FAQ_Strategy.md` | Strategy development FAQs | Draft | - | - | `21_AlgoIQ_Ecosystem/StrategyLibrary.md` |

---

## 15 - Troubleshooting

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 15.01 | `TS_ODIN.md` | Troubleshooting guide for ODIN | Draft | - | - | `12_Runbooks/`, `18_UserGuide/` |
| 15.02 | `TS_Engines.md` | Troubleshooting guide for all engines | Draft | - | - | `12_Runbooks/` |
| 15.03 | `TS_Connectivity.md` | Exchange and network connectivity issues | Draft | - | - | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |
| 15.04 | `TS_DataIssues.md` | Data feed and quality issues | Draft | - | - | `06_Database/` |
| 15.05 | `KnownIssues.md` | Known issues and workarounds | Draft | - | - | `19_ReleaseNotes/` |

---

## 16 - Developer Guide

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 16.01 | `DeveloperGuide.md` | Developer onboarding, environment setup, and workflow guide | Draft | - | - | `23_DevelopmentRules/` |
| 16.02 | `DeveloperGlossary.md` | Complete technology glossary — 150+ entries covering all languages, frameworks, tools, databases, libraries, and concepts | Approved | 1.0.0 | 18-Jul-2026 | All folders |

---

## 17 - Admin Guide

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 17.01 | `Admin_Infrastructure.md` | Infrastructure management guide | Draft | - | - | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |
| 17.02 | `Admin_UserManagement.md` | User and access management | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| 17.03 | `Admin_Deployment.md` | Deployment procedures and rollbacks | Draft | - | - | `12_Runbooks/` |
| 17.04 | `Admin_Monitoring.md` | Monitoring and alerting setup | Draft | - | - | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |
| 17.05 | `Admin_Backup.md` | Backup and restore procedures | Draft | - | - | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |

---

## 18 - User Guide

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 18.01 | `UG_ODIN.md` | User guide for ODIN Trading Platform | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.02 | `UG_TalkDelta.md` | User guide for TalkDelta | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.03 | `UG_TalkOptions.md` | User guide for TalkOptions | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.04 | `UG_StrategyFactory.md` | User guide for Strategy Factory | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.05 | `UG_KuberAlpha.md` | User guide for Kuber Alpha | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.06 | `UG_AALAP.md` | User guide for AALAP Trading Calls | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 18.07 | `UG_SimuTrade.md` | User guide for SimuTrade | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |

---

## 19 - Release Notes

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 19.01 | `RN_ODIN.md` | Release notes for ODIN Trading Platform | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 19.02 | `RN_Engines.md` | Release notes for all engines | Draft | - | - | `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| 19.03 | `RN_TalkDelta.md` | Release notes for TalkDelta | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 19.04 | `RN_AiAlgo.md` | Release notes for AI ALGO | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 19.05 | `RN_StrategyFactory.md` | Release notes for Strategy Factory | Draft | - | - | `21_AlgoIQ_Ecosystem/ProductCatalog.md` |
| 19.06 | `Changelog.md` | Centralized changelog across all products | Draft | - | - | All |

---

## 20 - Audit Reports

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 20.01 | `Audit_System.md` | Annual system audit reports | Draft | - | - | `10_Security/` |
| 20.02 | `Audit_Compliance.md` | SEBI compliance audit reports | Draft | - | - | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| 20.03 | `Audit_Pentest.md` | Penetration test reports (external) | Draft | - | - | `10_Security/PentestReports.md` |
| 20.04 | `Audit_ISO.md` | ISO 27001 audit reports | Draft | - | - | `10_Security/` |
| 20.05 | `RegulatoryFilings.md` | Regulatory filings with SEBI, exchanges | Draft | - | - | `21_AlgoIQ_Ecosystem/BusinessWorkflow.md` |

---

## 21 - AlgoIQ Ecosystem

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 21.01 | `ProductCatalog.md` | Complete product catalog (23 products) | Approved | 1.0.0 | 17-Jul-2026 | All ecosystem docs |
| 21.02 | `EngineCatalog.md` | Complete engine catalog (10 engines) | Approved | 1.0.0 | 17-Jul-2026 | `05_LLD/`, `12_Runbooks/` |
| 21.03 | `InfrastructureArchitecture.md` | Infrastructure architecture | Approved | 1.0.0 | 17-Jul-2026 | `04_HLD/`, `09_Architecture/` |
| 21.04 | `SecurityArchitecture.md` | Security architecture | Approved | 1.0.0 | 17-Jul-2026 | `10_Security/`, `20_AuditReports/` |
| 21.05 | `BusinessWorkflow.md` | 12-step business workflow | Approved | 1.0.0 | 17-Jul-2026 | `02_BRS/` |
| 21.06 | `StrategyLibrary.md` | Strategy library and catalog | Approved | 1.0.0 | 17-Jul-2026 | `21.05` |

---

## 22 - Sprint Planning

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 22.01 | `30SprintMasterPlan.md` | 30-sprint enterprise development plan with phase breakdown | Approved | 2.0.0 | 18-Jul-2026 | `01_ProductVision/Roadmap.md` |
| 22.02 | `SprintPlan.md` | Alternative sprint plan (20-sprint version) | Draft | - | - | `30SprintMasterPlan.md` |
| 22.03 | `Sprint_01/Sprint_01_ProductVision_KB_Foundation.md` | Sprint 1 detailed plan, tasks, exit criteria | Approved | 2.0.0 | 18-Jul-2026 | `01_ProductVision/`, `00_Project/` |
| 22.04 | `Sprint_Backlog.md` | Current sprint backlog and status | Draft | - | - | `30SprintMasterPlan.md` |
| 22.05 | `Sprint_Retrospectives.md` | Sprint retrospective notes | Draft | - | - | `00_Project/` |
| 22.06 | `Velocity_Tracking.md` | Team velocity and capacity planning | Draft | - | - | `00_Project/` |

---

## 23 - Development Rules

| # | Document | Description | Status | Version | Last Updated | Cross-References |
|---|----------|-------------|--------|---------|-------------|-----------------|
| 23.01 | `CodeConventions.md` | Coding conventions and style guides | Draft | - | - | `16_DeveloperGuide/` |
| 23.02 | `GitStrategy.md` | Git branching and commit conventions | Draft | - | - | `16_DeveloperGuide/Dev_GitWorkflow.md` |
| 23.03 | `CodeReview.md` | Code review guidelines and checklist | Draft | - | - | `16_DeveloperGuide/` |
| 23.04 | `CICD_Pipeline.md` | CI/CD pipeline rules and configuration | Draft | - | - | `16_DeveloperGuide/Dev_Deployment.md` |
| 23.05 | `NamingConventions.md` | Naming conventions for all artifacts | Draft | - | - | `16_DeveloperGuide/` |
| 23.06 | `ErrorHandling.md` | Error handling standards and patterns | Draft | - | - | `16_DeveloperGuide/` |

---

## Document Status Summary

| Status | Count | Description |
|--------|-------|-------------|
| Approved | 30 | KBIndex, 16 ecosystem+sprint docs, 5 templates, 8 UI/UX docs |
| Draft | ~75 | All other documents awaiting content population |
| Review | 5 | PRD_Narad_v1.0, LayoutGuidelines, HLD_Narad_v1.0, ADRs, TopologyExplorer |
| Published | 0 | - |
| Archived | 0 | - |

---

## Version Tracking

| Document Group | Current Version | Last Major Update |
|---------------|----------------|-------------------|
| Ecosystem Documents (21/) | 1.0.0 | 17-Jul-2026 |
| KB Index (00/) | 1.0.0 | 18-Jul-2026 |
| Product Vision (01/) | 1.0.0 | 18-Jul-2026 |
| PRD & BRS (02/) | 1.0.0 | 18-Jul-2026 |
| HLD (04/) | 1.0.0 | 18-Jul-2026 |
| Database (06/) | 1.0.0 | 18-Jul-2026 |
| Architecture (09/) | 1.0.0 | 18-Jul-2026 |
| Sprint Planning (22/) | 2.0.0 | 18-Jul-2026 |
| Personas & UI/UX (08/) | 1.0.0 | 18-Jul-2026 |
| README | 1.0.0 | 17-Jul-2026 |
| All other documents | - | Pending population |

---

## Cross-Reference Heat Map

| Source Folder | Most Referenced Folders |
|--------------|------------------------|
| `00_Project/` | `01_ProductVision/`, `21_AlgoIQ_Ecosystem/` |
| `02_BRS/` | `03_SRS/`, `21_AlgoIQ_Ecosystem/` |
| `03_SRS/` | `02_BRS/`, `07_APIs/`, `11_TestCases/` |
| `04_HLD/` | `05_LLD/`, `09_Architecture/`, `21_AlgoIQ_Ecosystem/` |
| `05_LLD/` | `04_HLD/`, `21_AlgoIQ_Ecosystem/EngineCatalog.md` |
| `06_Database/` | `04_HLD/`, `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` |
| `07_APIs/` | `03_SRS/`, `05_LLD/`, `16_DeveloperGuide/` |
| `09_Architecture/` | `04_HLD/`, `05_LLD/`, `21_AlgoIQ_Ecosystem/` |
| `10_Security/` | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md`, `20_AuditReports/` |
| `11_TestCases/` | `03_SRS/`, `12_Runbooks/` |
| `12_Runbooks/` | `21_AlgoIQ_Ecosystem/EngineCatalog.md`, `17_AdminGuide/` |
| `16_DeveloperGuide/` | `23_DevelopmentRules/`, `07_APIs/` |
| `21_AlgoIQ_Ecosystem/` | `04_HLD/`, `05_LLD/`, `09_Architecture/`, `10_Security/` |

---

> **Maintained by:** Engineering & Architecture Teams  
> **Last Updated:** 18-Jul-2026
