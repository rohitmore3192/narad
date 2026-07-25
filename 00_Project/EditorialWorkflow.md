# Editorial Workflow — Narad Knowledge Base

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Editorial Workflow & Governance |
| **Version** | v1.0.0 |
| **Status** | Approved |
| **Owner** | Product Manager |
| **Last Updated** | 2026-07-18 |
| **Classification** | Internal - Confidential |

---

## 1. Purpose

This document defines the editorial workflow, content lifecycle, roles, and SLA commitments for the Narad Knowledge Base. It ensures consistent quality, accountability, and traceability of all documentation.

---

## 2. Document Lifecycle

Every document in the Narad KB follows a defined lifecycle:

```
[Author]          [Reviewer]         [Approver]        [Audience]
   |                  |                  |                  |
   v                  v                  v                  v
  DRAFT ---------> REVIEW ---------> APPROVED --------> PUBLISHED
   ^                                                       |
   |                                                       |
   +------------------ UPDATE CYCLE -----------------------+
                                                           |
                                                       ARCHIVED
```

### 2.1 Status Definitions

| Status | Icon | Definition | Who Can Transition |
|---|---|---|---|
| **Draft** | `Draft` | Work in progress. Content may be incomplete or inaccurate. Not ready for review. | Author |
| **Review** | `Review` | Content is complete and submitted for peer/stakeholder review. May change based on feedback. | Author → Reviewer |
| **Approved** | `Approved` | Reviewed and approved. Content is authoritative but not yet released to the wider audience. | Reviewer → Approver |
| **Published** | `Published` | Released to the intended audience. This is the current reference version. | Approver |
| **Archived** | `Archived` | Retained for historical reference. Superseded by a newer version. | Author / Approver |

### 2.2 Status Transitions

| From | To | Trigger | Validation |
|---|---|---|---|
| — (New) | Draft | Author creates document | Metadata header complete |
| Draft | Review | Author submits for review | All sections populated; author self-review checklist passed |
| Review | Draft | Reviewer requests major changes | Reviewer documents required changes as comments |
| Review | Approved | Reviewer approves | All review comments resolved; checklist complete |
| Approved | Published | Approver releases document | Final formatting check; links validated |
| Published | Draft | Major update initiated | New version number assigned; previous version retained |
| Published | Archived | Document superseded or retired | Superseding document reference added; redirect configured |
| Any | Archived | Administrative action | Reason documented; stakeholders notified |

---

## 3. Roles & Responsibilities

### 3.1 Role Definitions

| Role | Who | Responsibilities |
|---|---|---|
| **Author** | Any team member | Creates and maintains content; responds to review feedback; keeps document current |
| **Reviewer** | Domain expert, Tech Lead, PM (as appropriate) | Reviews for technical accuracy, completeness, and clarity; approves or requests changes |
| **Approver** | Product Manager, Tech Lead, or Designated Owner | Final authority on content publication; ensures strategic alignment |
| **KB Admin** | Tech Lead or designated admin | Manages KB platform, permissions, templates, and taxonomy; resolves workflow issues |
| **Reader** | All team members | Consumes content; provides feedback via comments or issues |

### 3.2 Review Assignment Matrix

| Document Type | Primary Reviewer | Secondary Reviewer | Approver |
|---|---|---|---|
| Product documentation (Vision, PRD, BRS) | Product Manager | Business Stakeholder | Executive Sponsor |
| Architecture documents (HLD, LLD, ADR) | Tech Lead / Architect | Senior Engineer | Engineering Lead |
| API specifications | Tech Lead | Integration Engineer | Engineering Lead |
| Database schemas | Data Engineer | Tech Lead | Engineering Lead |
| Security documentation | Security Lead | Tech Lead | CISO / Security Lead |
| Test plans / Test cases | QA Lead | Tech Lead | Engineering Lead |
| UI/UX documentation | UX Lead | Product Manager | Product Manager |
| Sprint artifacts (planning, retro) | Scrum Master | Product Manager | Tech Lead |
| Guides (User, Admin, Developer) | Tech Writer / Author | Product Manager | Tech Lead |
| Release notes | Tech Lead | Product Manager | Engineering Lead |
| Runbooks / Troubleshooting | SRE Lead | Tech Lead | Engineering Lead |
| Audit reports | Compliance Officer | Security Lead | Executive Sponsor |

---

## 4. SLA (Service Level Agreements)

### 4.1 Content Creation SLA

| Content Type | Max Draft Time | Max Review Time | Time to Publish |
|---|---|---|---|
| Product Vision / PRD | 10 business days | 5 business days | 15 business days |
| Architecture Decision Record (ADR) | 5 business days | 3 business days | 8 business days |
| High-Level Design (HLD) | 15 business days | 5 business days | 20 business days |
| Low-Level Design (LLD) | 10 business days | 5 business days | 15 business days |
| API Specification | 5 business days | 3 business days | 8 business days |
| Sprint Artifacts (Plan, Retro) | 1 business day | 1 business day | 2 business days |
| Meeting Notes | 1 business day | N/A (auto-publish) | 1 business day |
| Feature Documentation | 3 business days | 2 business days | 5 business days |
| User / Admin / Developer Guide | 5 business days | 3 business days | 8 business days |
| Release Notes | 2 business days | 1 business day | 3 business days |
| Runbooks | 3 business days | 2 business days | 5 business days |
| Knowledge Base Articles | 3 business days | 2 business days | 5 business days |
| FAQ entries | 1 business day | 1 business day | 2 business days |

### 4.2 Review Response SLA

| Action | SLA | Escalation if Exceeded |
|---|---|---|
| Reviewer acknowledges submission | 1 business day | Notify Approver |
| Reviewer provides feedback | 3 business days (standard) / 5 business days (complex) | Escalate to KB Admin |
| Approver approves/rejects after review | 2 business days | Escalate to Executive Sponsor |
| Author addresses review feedback | 3 business days per review round | Notify Reviewer |

### 4.3 Content Freshness SLA

| Content Type | Review Cycle | Stale Threshold (no update) |
|---|---|---|
| Product Vision / PRD | Quarterly | 6 months |
| Architecture documents | Per-release or quarterly | 6 months |
| API specifications | Per-release | 3 months |
| Sprint artifacts | Per sprint | 1 sprint |
| Runbooks | Quarterly | 6 months |
| User/Admin/Developer Guides | Per-release | 6 months |
| FAQ | Monthly check | 3 months |
| Troubleshooting | As incidents occur | 6 months |
| Release notes | Per-release | Perpetual (archived after 2 years) |

---

## 5. Content Quality Standards

### 5.1 Required Metadata

Every document must include a metadata header:

```markdown
## Document Information

| Field | Value |
|---|---|
| **Document Type** | [Type] |
| **Version** | [X.Y.Z] |
| **Status** | Draft / Review / Approved / Published / Archived |
| **Author** | [Name, Role] |
| **Owner** | [Name, Role] |
| **Last Updated** | [YYYY-MM-DD] |
| **Audience** | [Developers / Operations / Security / All] |
| **Classification** | Internal - Confidential |
```

### 5.2 Writing Standards

| Rule | Description |
|---|---|
| Active voice | "The engine processes orders" not "Orders are processed by the engine" |
| Specific over vague | "50,000 requests/sec" not "high throughput" |
| Present tense | "The system writes to the database" not "The system will write" |
| Concise paragraphs | 3-5 sentences maximum per paragraph |
| ATX headers | `## Heading` not underlined style |
| Code blocks | Always specify language: ` ```go ` not ` ``` ` |
| Consistent naming | Capitalize product names: ODIN, TalkDelta, Surya, Ganesh |
| Links | Use relative paths for internal cross-references |
| No confidential data | No credentials, keys, PII, or customer data in KB |

### 5.3 Author Self-Review Checklist

Before submitting for review, the author must verify:

- [ ] Metadata header is complete and accurate
- [ ] Document status is set to `Review`
- [ ] All sections are populated (no blank sections or placeholder text)
- [ ] All links are valid and use relative paths
- [ ] No confidential information (credentials, keys, PII)
- [ ] Code blocks have language specified
- [ ] Images/diagrams are committed or linked correctly
- [ ] Cross-references to other documents are accurate
- [ ] Spelling and grammar check completed
- [ ] Document follows the relevant template (if applicable)
- [ ] Glossary terms are cross-referenced

### 5.4 Reviewer Checklist

- [ ] Technical accuracy verified
- [ ] Alignment with architecture decisions and constraints
- [ ] Completeness — no missing sections or unexplained omissions
- [ ] Clarity — understandable by the stated target audience
- [ ] Consistency with other KB documents (no contradictions)
- [ ] All author checklist items confirmed
- [ ] Feedback is specific, actionable, and constructive

---

## 6. Versioning Policy

### 6.1 Version Numbering

All documents use Semantic Versioning (SemVer): `MAJOR.MINOR.PATCH`

| Version Change | When to Increment |
|---|---|
| **MAJOR** (X.0.0) | Significant restructuring, scope change, or architecture overhaul |
| **MINOR** (0.X.0) | New sections added, substantial content updates, new features documented |
| **PATCH** (0.0.X) | Typos, formatting fixes, minor clarifications, link updates |

### 6.2 Version History

Every document must maintain a revision history table:

| Version | Date | Author | Changes |
|---|---|---|---|
| v1.0.0 | [YYYY-MM-DD] | [Name] | Initial draft |
| v1.1.0 | [YYYY-MM-DD] | [Name] | [Summary of changes] |

---

## 7. Change Control Process

### 7.1 Minor Changes (PATCH)

- Typos, formatting, broken link fixes
- No review required
- Author self-approves
- Document status remains unchanged

### 7.2 Standard Changes (MINOR)

- New sections, content additions, clarifications
- Peer review by a relevant domain expert
- Reviewer approves at their discretion
- Document status follows Draft → Review → Approved → Published

### 7.3 Major Changes (MAJOR)

- Architecture changes, scope changes, deprecations
- Full review cycle: Peer + Approver
- Stakeholder notification required
- Previous version archived
- Impact assessment on dependent documents required

### 7.4 Content Freeze

- During sprint execution, documents marked `Approved` or `Published` should not be change
- Exceptions require a Change Request filed with the KB Admin
- Change Requests are reviewed within 1 business day

---

## 8. Dispute Resolution

If the author and reviewer cannot agree on content:

1. **Discuss directly:** Schedule a 15-minute synchronous discussion.
2. **Escalate to Approver:** If unresolved, the Approver makes the final decision.
3. **Document the decision:** Add a note in the document explaining the resolution.
4. **Executive escalation:** For strategic disagreements, escalate to the Executive Sponsor.

---

## 9. KB Platform Governance

### 9.1 Folder Taxonomy

| Path | Owner | Write Access |
|---|---|---|
| `00_Project/` | Tech Lead | Tech Lead, PM |
| `01_ProductVision/` | Product Manager | PM, Tech Lead |
| `02_BRS/` | Product Manager | PM, Business Analyst |
| `03_SRS/` | Tech Lead | Tech Lead, Sr. Engineers |
| `04_HLD/` | Architect | Architect, Tech Lead |
| `05_LLD/` | Tech Lead | Tech Lead, Sr. Engineers |
| `06_Database/` | Data Engineer | Data Engineer, Tech Lead |
| `07_APIs/` | Tech Lead | Tech Lead, Integration Engineers |
| `08_UI_UX/` | UX Lead | UX Lead, Frontend Engineers |
| `09_Architecture/` | Architect | Architect, Tech Lead |
| `10_Security/` | Security Lead | Security Lead, Tech Lead |
| `11_TestCases/` | QA Lead | QA Lead, QA Engineers |
| `12_Runbooks/` | SRE Lead | SRE Lead, SRE Engineers |
| `13_Help/` | Tech Lead | All |
| `14_FAQ/` | Support Lead | Support Lead, PM |
| `15_Troubleshooting/` | SRE Lead | SRE Lead, Support |
| `16_DeveloperGuide/` | Tech Lead | Tech Lead, Sr. Engineers |
| `17_AdminGuide/` | SRE Lead | SRE Lead, Tech Lead |
| `18_UserGuide/` | Product Manager | PM, Tech Writers |
| `19_ReleaseNotes/` | Tech Lead | Tech Lead, PM |
| `20_AuditReports/` | Compliance Officer | Compliance Officer, Security Lead |
| `21_AlgoIQ_Ecosystem/` | Architect | Architect, Tech Lead, PM |
| `22_SprintPlanning/` | Scrum Master | Scrum Master, PM, Tech Lead |
| `23_DevelopmentRules/` | Tech Lead | Tech Lead, Sr. Engineers |

### 9.2 Template Locations

| Template | Location |
|---|---|
| PRD Template | `00_Project/Templates/PRD_Template.md` |
| ADR Template | `00_Project/Templates/ADR_Template.md` |
| Sprint Retro Template | `00_Project/Templates/SprintRetrospective_Template.md` |
| Meeting Notes Template | `00_Project/Templates/MeetingNotes_Template.md` |
| Risk Register Template | `00_Project/Templates/RiskRegister_Template.md` |
| Release Notes Template | `19_ReleaseNotes/ReleaseNotesTemplate.md` |
| Audit Report Template | `20_AuditReports/AuditReportTemplate.md` |

### 9.3 Backup & Retention

- KB content is version-controlled in Git
- Daily automated backups configured
- Backup retention: 30 daily, 12 monthly, 5 yearly
- Disaster recovery RPO: 24 hours, RTO: 4 hours

---

## 10. Communication

- Weekly KB update posted in team channel summarizing new and updated documents
- Monthly KB health report shared with leads (stale documents, review backlog, contributor stats)
- Quarterly KB review with all content owners to assess taxonomy, templates, and workflow

---

## 11. Compliance & Audit

- All document changes are tracked via Git history
- Approval signatures are recorded in document metadata
- Content classification is enforced per organization data handling policy
- Quarterly audit verifies: no stale documents, no broken links, no missing approvals

---

## 12. Training & Onboarding

- All new team members complete KB orientation within their first week
- Orientation covers: navigation, search, contribution process, templates, workflow
- Refresher training conducted quarterly
- KB Admin available for 1:1 assistance via Slack channel `#narad-kb-help`

---

## 13. Revision History

| Version | Date | Author | Changes |
|---|---|---|---|
| v1.0.0 | 2026-07-18 | Product Manager | Initial editorial workflow definition |

---

*Document Status: Approved*
*Next Review: 2026-10-18*
