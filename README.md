# Narad — Knowledge Base

> **"Narad"** — The divine communicator in Indian mythology who connects worlds with knowledge.  
> This Knowledge Base serves the same purpose: connecting teams, systems, and information across the AlgoIQ Ecosystem.

---

## Welcome

Welcome to the **Narad Knowledge Base (KB)** — the single source of truth for the AlgoIQ Ecosystem. This repository houses all technical, functional, operational, security, and governance documentation organized into **24 structured categories** for easy navigation.

---

## Knowledge Base Structure

| # | Folder | Description | Status |
|---|--------|-------------|--------|
| 00 | `00_Project/` | Project overview, KB index, roadmaps, and project management artifacts | Active |
| 01 | `01_ProductVision/` | Product vision, mission, strategy, and long-term roadmap documents | Active |
| 02 | `02_BRS/` | Business Requirement Specifications for all products and features | Active |
| 03 | `03_SRS/` | Software Requirement Specifications — detailed functional and non-functional requirements | Active |
| 04 | `04_HLD/` | High-Level Design documents — system architecture, component diagrams, technology choices | Active |
| 05 | `05_LLD/` | Low-Level Design documents — module-level design, class diagrams, sequence diagrams | Active |
| 06 | `06_Database/` | Database schemas, ER diagrams, migration scripts, data dictionary, data retention policies | Active |
| 07 | `07_APIs/` | API specifications, OpenAPI/Swagger docs, gRPC protobuf definitions, integration guides | Active |
| 08 | `08_UI_UX/` | UI/UX design documents, wireframes, mockups, design system, user research | Active |
| 09 | `09_Architecture/` | Architecture Decision Records (ADRs), C4 model diagrams, architecture reviews | Active |
| 10 | `10_Security/` | Security policies, threat models, penetration test reports, security architecture | Active |
| 11 | `11_TestCases/` | Test plans, test cases, test automation strategies, QA processes | Active |
| 12 | `12_Runbooks/` | Operational runbooks for all engines and services, incident response procedures | Active |
| 13 | `13_Help/` | Help guides, quick reference cards, cheat sheets, onboarding guides | Active |
| 14 | `14_FAQ/` | Frequently Asked Questions organized by topic and product | Active |
| 15 | `15_Troubleshooting/` | Troubleshooting guides, known issues, resolution procedures, diagnostic tools | Active |
| 16 | `16_DeveloperGuide/` | Developer onboarding, coding standards, local setup, contribution workflow, tooling | Active |
| 17 | `17_AdminGuide/` | System administration guides, configuration management, deployment procedures | Active |
| 18 | `18_UserGuide/` | End-user guides for all products, feature walkthroughs, best practices | Active |
| 19 | `19_ReleaseNotes/` | Release notes, changelogs, version history for all products and services | Active |
| 20 | `20_AuditReports/` | Audit reports, compliance certificates, regulatory filings, security assessments | Active |
| 21 | `21_AlgoIQ_Ecosystem/` | Comprehensive ecosystem documentation — products, engines, infrastructure, security, workflows | Active |
| 22 | `22_SprintPlanning/` | Sprint plans, retrospectives, velocity tracking, agile artifacts | Active |
| 23 | `23_DevelopmentRules/` | Coding standards, naming conventions, code review guidelines, Git workflow, CI/CD policies | Active |

---

## How to Navigate

### By Role

| Your Role | Start Here | Key Folders |
|-----------|-----------|-------------|
| **New Team Member** | `13_Help/`, `00_Project/` | Onboarding guide, KB overview |
| **Developer** | `16_DeveloperGuide/`, `23_DevelopmentRules/` | Dev setup, coding standards, APIs |
| **Quant / Trader** | `21_AlgoIQ_Ecosystem/` | Product catalog, strategy library, engines |
| **DevOps / SRE** | `21_AlgoIQ_Ecosystem/`, `12_Runbooks/` | Infrastructure, runbooks, monitoring |
| **QA Engineer** | `11_TestCases/`, `03_SRS/` | Test plans, requirements |
| **Product Manager** | `01_ProductVision/`, `02_BRS/` | Vision, requirements, roadmaps |
| **Architect** | `09_Architecture/`, `04_HLD/`, `05_LLD/` | ADRs, high-level design, low-level design |
| **Security Team** | `10_Security/`, `20_AuditReports/` | Security policies, audit reports |
| **Compliance / Audit** | `20_AuditReports/`, `21_AlgoIQ_Ecosystem/` | Compliance reports, governance docs |

### By Topic

| Topic | Primary Folders |
|-------|----------------|
| AlgoIQ Ecosystem overview | `21_AlgoIQ_Ecosystem/` |
| Trading systems | `21_AlgoIQ_Ecosystem/`, `07_APIs/`, `04_HLD/` |
| Infrastructure | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md`, `04_HLD/` |
| Security | `10_Security/`, `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` |
| Development | `16_DeveloperGuide/`, `23_DevelopmentRules/`, `07_APIs/` |
| Testing | `11_TestCases/`, `05_LLD/` |
| Operations | `12_Runbooks/`, `17_AdminGuide/` |
| Business Process | `21_AlgoIQ_Ecosystem/BusinessWorkflow.md`, `02_BRS/` |
| Strategy Development | `21_AlgoIQ_Ecosystem/StrategyLibrary.md`, `21_AlgoIQ_Ecosystem/BusinessWorkflow.md` |

### Search Tips

1. **Full-text search:** Use `grep -r "search term"` from the repository root
2. **Cross-references:** Documents frequently link to related content with standard Markdown links
3. **KB Index:** See `00_Project/KBIndex.md` for the master index of all documents
4. **Tags:** Most documents include metadata headers with version, status, owner, and audience
5. **Git history:** Use `git log` to track document changes over time

---

## Document Status Indicators

Every document in the Knowledge Base carries a status indicator in its header. Use these to understand the reliability and maturity of the content.

| Status | Badge | Meaning | When to Use |
|--------|-------|---------|------------|
| **Draft** | `Draft` | Work in progress, not yet reviewed. Content may be incomplete or inaccurate. | Authoring phase, early ideas |
| **Review** | `Review` | Content complete but undergoing peer review. May change based on feedback. | Ready for team review |
| **Approved** | `Approved` | Reviewed and approved by designated owner. Content is authoritative. | Post-review, pre-publication |
| **Published** | `Published` | Released to the intended audience. This is the current reference version. | Production documentation |
| **Archived** | `Archived` | Retained for historical reference. Superseded by newer versions. | Old versions, retired docs |

### How Status is Determined

```
Author creates document --> DRAFT
Author submits for review --> REVIEW
Reviewer approves --> APPROVED
Document released to audience --> PUBLISHED
Document superseded --> ARCHIVED
```

---

## Contribution Guidelines

### Who Can Contribute

All team members are encouraged to contribute to the Knowledge Base. Documentation is everyone's responsibility.

### How to Contribute

1. **Create a branch:** `feature/doc-{folder}-{description}`
2. **Use the template:** Each folder has a `_Template.md` where applicable
3. **Follow the style guide:**
   - Use ATX-style headers (`##` not underlined)
   - Use tables for structured data
   - Include metadata header (version, status, owner, audience)
   - Use relative links for cross-references
   - Keep paragraphs concise (3-5 sentences max)
4. **Self-review:** Run through the checklist before submitting
5. **Submit a pull request:** Assign to the appropriate reviewer

### Pull Request Checklist

- [ ] Document metadata header is complete
- [ ] Status is set to `Review`
- [ ] All links are valid
- [ ] No confidential information (credentials, keys, PII)
- [ ] Images/diagrams are committed or linked correctly
- [ ] Cross-references to other docs are updated if needed
- [ ] Related documents in other folders are not broken by this change

### Review Process

| Document Type | Reviewer | SLA |
|--------------|----------|-----|
| Product documentation | Product Manager | 3 business days |
| Technical documentation | Engineering Lead / Architect | 3 business days |
| Security documentation | CISO / Security Lead | 5 business days |
| Compliance documentation | Compliance Officer | 5 business days |
| General / Process documentation | Relevant team lead | 3 business days |

### Writing Style

- Write in clear, simple English
- Use active voice ("The engine processes orders" not "Orders are processed by the engine")
- Be specific: prefer numbers over adjectives ("50,000 requests/sec" not "high throughput")
- Use present tense for system behavior
- Code blocks should specify language for syntax highlighting
- Capitalize product names consistently (ODIN, TalkDelta, Surya, Vega, etc.)

---

## Quick Links

### Key Ecosystem Documents
| Document | Location | Description |
|----------|----------|-------------|
| Product Catalog | `21_AlgoIQ_Ecosystem/ProductCatalog.md` | Complete list of all 23 products |
| Engine Catalog | `21_AlgoIQ_Ecosystem/EngineCatalog.md` | Detailed specs for all 10 engines |
| Infrastructure Architecture | `21_AlgoIQ_Ecosystem/InfrastructureArchitecture.md` | Server, network, DB architecture |
| Security Architecture | `21_AlgoIQ_Ecosystem/SecurityArchitecture.md` | RBAC, auth, encryption, compliance |
| Business Workflow | `21_AlgoIQ_Ecosystem/BusinessWorkflow.md` | 12-step process from research to improvement |
| Strategy Library | `21_AlgoIQ_Ecosystem/StrategyLibrary.md` | Strategy categories, templates, lifecycle |
| KB Index | `00_Project/KBIndex.md` | Master index of all documents |

### Getting Started
| Document | Location | Description |
|----------|----------|-------------|
| KB Index | `00_Project/KBIndex.md` | Master table of contents |
| Developer Guide | `16_DeveloperGuide/` | Development environment setup |
| Architecture Overview | `09_Architecture/` | System architecture decisions |

---

## Last Updated Tracking

| Folder | Last Major Update | Owner |
|--------|------------------|-------|
| `00_Project/` | 18-Jul-2026 | Engineering Lead |
| `01_ProductVision/` | 18-Jul-2026 | Product Management |
| `02_BRS/` | 18-Jul-2026 | Product Management |
| `03_SRS/` | 18-Jul-2026 | Engineering |
| `04_HLD/` | 18-Jul-2026 | Architecture |
| `05_LLD/` | — | Engineering |
| `06_Database/` | 18-Jul-2026 | Data Engineering |
| `07_APIs/` | 18-Jul-2026 | Engineering |
| `08_UI_UX/` | 18-Jul-2026 | Design |
| `09_Architecture/` | 18-Jul-2026 | Architecture |
| `10_Security/` | 18-Jul-2026 | Security |
| `11_TestCases/` | — | QA |
| `12_Runbooks/` | — | SRE |
| `13_Help/` | 18-Jul-2026 | All teams |
| `14_FAQ/` | — | Support |
| `15_Troubleshooting/` | — | Support / SRE |
| `16_DeveloperGuide/` | — | Engineering |
| `17_AdminGuide/` | — | SRE |
| `18_UserGuide/` | — | Product / Support |
| `19_ReleaseNotes/` | — | Engineering |
| `20_AuditReports/` | — | Compliance |
| `21_AlgoIQ_Ecosystem/` | 17-Jul-2026 | Engineering / Architecture |
| `22_SprintPlanning/` | 18-Jul-2026 | Agile / PM |
| `23_DevelopmentRules/` | 17-Jul-2026 | Engineering |

---

## License and Confidentiality

This Knowledge Base contains proprietary and confidential information of AlgoIQ. Distribution outside authorized personnel is prohibited. All content is subject to the organization's data classification and handling policies.

---

> **Maintained by:** Engineering & Architecture Teams  
> **Questions or suggestions:** Open an issue in the repository or contact kb-admins@algoiq.com  
> **Last Updated:** 17-Jul-2026
