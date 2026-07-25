# Risk Register Template

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Risk Register |
| **Project** | [Project Name] |
| **Version** | v[X.Y.Z] |
| **Status** | Draft / Review / Approved |
| **Owner** | [Name, Role] |
| **Last Reviewed** | [YYYY-MM-DD] |
| **Next Review Due** | [YYYY-MM-DD] |
| **Classification** | Internal - Confidential |

---

## How to Use This Template

1. This is a living document — update at least once per sprint.
2. Every risk must have a unique ID, a clear description, and a designated owner.
3. Reassess probability and impact at each review cycle.
4. Escalate risks with severity "Critical" or "High" to the project steering committee.
5. Store the active risk register in `00_Project/` or the relevant sprint folder.

---

## 1. Risk Matrix Definitions

### 1.1 Probability Scale

| Level | Description | Likelihood |
|---|---|---|
| **High** | Almost certain to occur | > 70% chance |
| **Medium** | Reasonably possible | 30% - 70% chance |
| **Low** | Unlikely but possible | < 30% chance |

### 1.2 Impact Scale

| Level | Description | Example |
|---|---|---|
| **High** | Severe impact on project timeline, budget, or quality | Sprint delay > 1 week; critical path blocked; security breach |
| **Medium** | Moderate impact; manageable with effort | Sprint delay < 1 week; feature reduced; non-critical defect |
| **Low** | Minor impact; easily absorbed | Minor delay; cosmetic issue; documentation gap |

### 1.3 Severity Matrix

|  | Low Impact | Medium Impact | High Impact |
|---|---|---|---|
| **High Probability** | Medium | High | **Critical** |
| **Medium Probability** | Low | Medium | **High** |
| **Low Probability** | Low | Low | Medium |

---

## 2. Risk Register

| ID | Risk Description | Category | Probability | Impact | Severity | Owner | Mitigation Strategy | Contingency Plan | Status | Raised Date | Last Reviewed |
|---|---|---|---|---|---|---|---|---|---|---|---|
| RSK-001 | [Description of the risk] | [Technical / Schedule / Resource / Security / Compliance / External] | High/Med/Low | High/Med/Low | Critical/High/Med/Low | [Name] | [Actions to reduce probability or impact] | [Actions if risk materializes] | Open / Mitigated / Closed / Accepted | [YYYY-MM-DD] | [YYYY-MM-DD] |
| RSK-002 | | | | | | | | | | | |
| | | | | | | | | | | | |

---

## 3. Risk Categories

| Category | Description | Examples |
|---|---|---|
| **Technical** | Technology, architecture, or implementation risks | Technology immaturity, integration complexity, performance bottlenecks |
| **Schedule** | Risks affecting timeline or delivery dates | Scope creep, underestimated effort, dependency delays |
| **Resource** | People, skills, or capacity risks | Team member unavailability, skill gaps, competing priorities |
| **Security** | Information security and privacy risks | Data breach, vulnerability disclosure, compliance violation |
| **Compliance** | Regulatory or legal risks | SEBI regulation changes, exchange rule updates, audit findings |
| **External** | Risks outside the team's direct control | Vendor dependency, third-party API changes, market conditions |
| **Operational** | Risks in day-to-day operations | Infrastructure failure, data loss, deployment failure |

---

## 4. Risk Trend (Current vs. Last Review)

| ID | Risk | Previous Severity | Current Severity | Trend | Comments |
|---|---|---|---|---|---|
| RSK-001 | [Risk description] | [Severity] | [Severity] | ↑ / ↓ / → | [Comment on the change] |
| RSK-002 | | | | | |
| | | | | | |

---

## 5. Top Risks (Prioritized)

> **Focus area for leadership review. Top 5 risks by severity.**

| Rank | ID | Risk | Severity | Why It Matters |
|---|---|---|---|---|
| 1 | RSK-[NN] | [Risk] | Critical | [Why this is the top concern] |
| 2 | RSK-[NN] | [Risk] | High | |
| 3 | RSK-[NN] | [Risk] | High | |
| 4 | RSK-[NN] | [Risk] | Medium | |
| 5 | RSK-[NN] | [Risk] | Medium | |

---

## 6. Mitigation Progress

| ID | Mitigation Action | Owner | Target Date | Progress | Status |
|---|---|---|---|---|---|
| MIT-001 | [Specific mitigation action] | [Name] | [YYYY-MM-DD] | [X%] — [Brief status] | On Track / Delayed / Blocked |
| MIT-002 | | | | | |
| | | | | | |

---

## 7. Recently Closed Risks

| ID | Risk | Closed Date | Resolution | Lessons Learned |
|---|---|---|---|---|
| RSK-[NN] | [Risk description] | [YYYY-MM-DD] | [How it was resolved or why it's no longer relevant] | [What we learned] |
| | | | | |

---

## 8. Review Schedule

| Review Type | Frequency | Attendees | Next Review |
|---|---|---|---|
| Sprint Review | Every sprint | Tech Lead, PM | [YYYY-MM-DD] |
| Monthly Steering Review | Monthly | All leads + Executive Sponsor | [YYYY-MM-DD] |
| Quarterly Deep-Dive | Quarterly | All leads, SME reviewers | [YYYY-MM-DD] |
| | | | |

---

## 9. References

| Document | Location | Relevance |
|---|---|---|
| Project Charter | `00_Project/ProjectCharter.md` | Project context and constraints |
| Sprint Plan | `22_SprintPlanning/SprintPlan.md` | Timeline dependencies |
| Architecture Decision Records | `09_Architecture/ADRs.md` | Technical decision context |
| | | |

---

## 10. Revision History

| Version | Date | Author | Changes |
|---|---|---|---|
| v1.0 | [YYYY-MM-DD] | [Name] | Initial risk register created |
| v1.1 | [YYYY-MM-DD] | [Name] | [Summary of changes] |
| | | | |

---

## 11. Approvals

| Role | Name | Date |
|---|---|---|
| Product Manager | [Name] | [YYYY-MM-DD] |
| Tech Lead | [Name] | [YYYY-MM-DD] |
| Executive Sponsor | [Name] | [YYYY-MM-DD] |

---

*Template Version: 1.0.0 | Last Updated: 2026-07-18*
