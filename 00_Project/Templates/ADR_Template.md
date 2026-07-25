# Architecture Decision Record (ADR) Template

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Architecture Decision Record (ADR) |
| **ADR ID** | ADR-[YYYY]-[NNN] |
| **Status** | Proposed / Accepted / Deprecated / Superseded |
| **Supersedes** | [ADR-YYYY-NNN, or None] |
| **Superseded By** | [ADR-YYYY-NNN, or None] |
| **Author** | [Name, Role] |
| **Date** | [YYYY-MM-DD] |
| **Deciders** | [Name], [Name], [Name] |
| **Classification** | Internal - Confidential |

---

## How to Use This Template

1. Create one ADR per significant architectural decision.
2. A decision is "significant" if it affects: system architecture, technology choice, integration pattern, data model, or non-functional characteristics.
3. All ADRs are immutable once accepted. To change a decision, create a new ADR that supersedes the old one.
4. Store ADRs in `09_Architecture/` with filename: `ADR-YYYY-NNN_Title.md`.
5. Link ADRs to relevant HLD, LLD, and Sprint documents.

---

## 1. Title

> **Format:** "Use [X] for [Y]" or "Adopt [pattern/approach] for [context]"
>
> *Example: "Use PostgreSQL as the primary operational data store for the Narad Control Center"*

---

## 2. Context

> **Describe the situation prompting this decision.** Include:
> - What problem are we solving?
> - What constraints (business, technical, timeline) are we operating under?
> - What is the scope of the decision?
> - Who are the stakeholders affected?
> - What alternatives were considered (at a high level)?

[Write 2-4 paragraphs of context here]

---

## 3. Decision

> **State the decision clearly and concisely.** Include:
> - What exactly are we doing?
> - How will it be implemented (at a high level)?
> - What is the immediate scope of this decision?

[Write 1-2 paragraphs describing the decision]

---

## 4. Alternatives Considered

### Alternative 1: [Name]

| Aspect | Detail |
|---|---|
| **Description** | [Brief description of this approach] |
| **Pros** | - [Pro 1]<br>- [Pro 2]<br>- [Pro 3] |
| **Cons** | - [Con 1]<br>- [Con 2]<br>- [Con 3] |
| **Why Rejected** | [Reason this alternative was not chosen] |

### Alternative 2: [Name]

| Aspect | Detail |
|---|---|
| **Description** | [Brief description] |
| **Pros** | - [Pro 1]<br>- [Pro 2] |
| **Cons** | - [Con 1]<br>- [Con 2] |
| **Why Rejected** | [Reason] |

### Alternative 3: [Selected Option — Repeat for clarity]

| Aspect | Detail |
|---|---|
| **Description** | [Brief description of the chosen approach] |
| **Pros** | - [Pro 1]<br>- [Pro 2] |
| **Cons** | - [Con 1]<br>- [Con 2] |
| **Why Selected** | [Key reasons this was the best choice given the context] |

---

## 5. Consequences

> **What becomes easier or harder because of this decision?**

### 5.1 Positive Consequences

- [Positive outcome 1]
- [Positive outcome 2]
- [Positive outcome 3]

### 5.2 Negative Consequences / Trade-offs

- [Trade-off / risk 1]
- [Trade-off / risk 2]
- [Trade-off / risk 3]

### 5.3 Neutral Consequences

- [Operational / process impact 1]
- [Team impact 1]

---

## 6. Implementation Plan

| Step | Action | Owner | Timeline |
|---|---|---|---|
| 1 | [First implementation step] | [Name/Role] | [Date / Sprint] |
| 2 | [Second step] | [Name/Role] | [Date / Sprint] |
| 3 | [Validation step] | [Name/Role] | [Date / Sprint] |
| | | | |

---

## 7. Validation / Success Criteria

> **How will we know this decision was correct?**

| Criteria | Measurement | Target |
|---|---|---|
| [Success metric 1] | [How to measure] | [Target value] |
| [Success metric 2] | [How to measure] | [Target value] |
| | | |

---

## 8. References

| Document | Location | Relevance |
|---|---|---|
| HLD - System Architecture | `04_HLD/HLD_SystemArchitecture.md` | [Why relevant] |
| Technology Radar | `09_Architecture/TechnologyRadar.md` | [Why relevant] |
| | | |

---

## 9. Notes

- [Additional notes, meeting minutes references, discussion summaries]
- [Any dissenting opinions and how they were resolved]

---

*Template Version: 1.0.0 | Last Updated: 2026-07-18*
