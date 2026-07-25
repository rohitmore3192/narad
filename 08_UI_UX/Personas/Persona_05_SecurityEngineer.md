# Persona 5: Security Engineer

---

## Profile

| Field | Detail |
|---|---|
| **Name** | Vikram Joshi |
| **Role** | Lead Security Engineer |
| **Organization** | AlgoIQ — Information Security Team |
| **Experience** | 10 years in cybersecurity and compliance |
| **Technical Proficiency** | Expert |
| **Reports To** | CISO |

---

## Background

Vikram is responsible for securing the entire AlgoIQ ecosystem — 23 products, 10 engines, databases, and all internal communication. He manages the PKI infrastructure, conducts security reviews, and ensures compliance with SEBI regulations, ISO 27001, and exchange security requirements. He currently has no single inventory of what services exist, what APIs they expose, and how they communicate. His security posture is based on policy documents, not runtime reality.

---

## Goals

- Achieve 100% encryption on all internal traffic (mTLS everywhere)
- Maintain a complete inventory of all services, APIs, and connections for security audits
- Automate certificate lifecycle management (issuance, rotation, revocation)
- Enforce authentication on every service-to-service connection
- Prove compliance during audits with automated evidence collection
- Detect unauthorized connections or configuration drift in real time

---

## Frustrations & Pain Points

- **No service inventory:** When auditors ask "how many services do you have?", there's no single answer
- **Encryption gaps:** He knows some internal traffic is unencrypted but can't prove which and how much
- **Certificate chaos:** Certificates are managed by individual teams with varying expiry, rotation, and standards
- **Manual audit evidence:** Every audit requires weeks of manual evidence collection from multiple teams
- **Shadow connections:** Teams set up direct connections between services without security review; he discovers them during incidents
- **Policy vs. reality gap:** Security policies say "all traffic must be encrypted" but there's no enforcement or verification

---

## Behavioral Traits

- **Methodical:** Follows frameworks (NIST, ISO 27001); expects the same from the platform
- **Evidence-driven:** "Trust but verify" — wants proof, not promises
- **Compliance-focused:** Aware of regulatory requirements (SEBI, exchange rules, data privacy)
- **Proactive:** Prefers preventing vulnerabilities over responding to breaches
- **Pragmatic about security:** Understands trade-offs between security and developer productivity

---

## Feature Wishlist (Prioritized)

1. **mTLS Enforcement** — Every service-to-service connection encrypted by default
2. **Certificate Management** — Automated issuance, rotation, and revocation via Vault
3. **Service Inventory** — Complete, auto-discovered catalog of all services, APIs, and connections
4. **Audit Trail** — Immutable record of all state-changing operations with cryptographic integrity
5. **Connection Policies** — Allow/deny rules for which services can connect to which
6. **Drift Detection** — Alert when actual connections don't match approved policies
7. **Compliance Dashboard** — Real-time view of encryption coverage, cert expiry, and policy violations
8. **RBAC Integration** — Centralized role-based access control for all services

---

## Journey Map Touchpoints

| Stage | Action | Pain Point | Narad Solution |
|---|---|---|---|
| **Security audit** | Produce evidence of encryption and access control | Weeks of manual collection | Audit trail + compliance dashboard |
| **Certificate management** | Issue, rotate, revoke certs | Manual per-team process | Automated via Vault integration |
| **Policy enforcement** | Ensure all connections are authorized | No enforcement mechanism | Connection policies + drift detection |
| **Incident investigation** | Trace what happened during a breach | Fragmented logs; no correlation | Centralized audit trail + correlation IDs |
| **New service review** | Verify security posture before go-live | No baseline; manual checklist | Automated security score per service |
| **Compliance reporting** | Generate reports for SEBI, ISO 27001 | Manual and error-prone | Auto-generated compliance reports |

---

*Persona Status: Draft | Validated With: SME Proxy Interview | Last Updated: 2026-07-18*
