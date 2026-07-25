# Sprint 28 - Security Platform

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 28 |
| **Phase** | Phase 5 - Intelligence & Security |
| **Sprint Name** | Security Platform |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 172 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 28 delivers the Narad Security Platform — a hardened, defense-in-depth security layer that protects all inter-service communication, manages secrets and certificates, enforces access policies, and provides comprehensive security visibility. This sprint implements mutual TLS (mTLS) enforcement for all gRPC and HTTP communication between NCC instances, agents, and connectors. It deeply integrates with HashiCorp Vault for secret management, certificate lifecycle automation, and dynamic credential generation. A security dashboard provides real-time visibility into certificate expiry, secret rotation status, access violations, and overall security posture.

The Security Platform also includes a penetration testing plan to validate the implementation, audit policy enforcement for all privileged operations, and security event logging integrated with the existing Audit Trail (Sprint 24). This is the final security hardening sprint before the Release Candidate, ensuring that Narad meets enterprise security standards for production deployment in financial institutions.

---

## 2. Objectives

- Implement **mTLS enforcement** for all NCC-to-Agent, NCC-to-Connector, Agent-to-Agent, and NCC-to-Web-Console communication channels.
- Deeply integrate with **HashiCorp Vault** for PKI secrets engine (certificate issuance), KV v2 (static secrets), Transit (encryption-as-a-service), and dynamic database secrets.
- Implement **Certificate Lifecycle Automation** — automated issuance, renewal (before 2/3 TTL expiry), revocation, and rotation without service disruption.
- Implement **Secret Rotation** — automated rotation of database passwords, API keys, and encryption keys with zero-downtime transition.
- Build a **Security Dashboard** — certificate inventory with expiry timeline, secret rotation status, mTLS connection status map, access violation log, security posture score.
- Implement **Audit Policy Enforcement** — RBAC policy evaluation, resource-level access control, policy violation logging, and anomaly detection for access patterns.
- Develop a **Penetration Testing Plan** — comprehensive test cases covering network attacks, injection attacks, authentication bypass, privilege escalation, and data exfiltration scenarios.
- Implement **Security Event Logging** — structured security event format, integration with the Audit Trail, real-time SIEM export (CEF/Syslog format).

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 7** | Vault Infrastructure Setup | HashiCorp Vault must be operational with PKI, KV v2, and Transit engines |
| **Sprint 8** | Authentication & Authorization | RBAC framework provides access policies that security platform enforces |
| **Sprint 14** | Narad Web Console | Security Dashboard rendered within the console |
| **Sprint 24** | Logging Platform — Audit Trail | Security events fed into the existing audit trail infrastructure |
| **Sprint 21** | Database Connector Framework | Vault dynamic database secrets for PostgreSQL integration |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **mTLS Configuration Manager** — Automated TLS certificate provisioning for all Narad components, certificate validation on connection, TLS version enforcement (TLS 1.3 minimum).
- **gRPC mTLS Enforcement** — Server-side and client-side mTLS configuration for all gRPC channels between NCC and agents.
- **HTTP mTLS Enforcement** — mTLS configuration for the Web Console API and any HTTP-based agent endpoints.
- **Vault PKI Integration** — Automated certificate issuance from Vault PKI secrets engine, CSR generation, certificate installation, and renewal cron.
- **Vault Transit Integration** — Encryption-as-a-service for sensitive data fields using Vault Transit engine.
- **Certificate Lifecycle Manager** — Certificate inventory, expiry tracking, automated renewal (triggered at 2/3 of TTL), revocation API, OCSP stapling support.
- **Secret Rotation Engine** — Automated rotation scheduler, rotation plugin interface (database password, API key, encryption key), zero-downtime rotation with dual-credential windows.
- **Security Dashboard** — Certificate list with expiry countdown, secret rotation schedule, mTLS connection graph, access violation heatmap, security score (0-100).
- **Audit Policy Engine** — Policy evaluation interceptor for all API calls, attribute-based access control (ABAC) rules, policy violation alerting.
- **Security Event Logger** — Structured security events (authentication, authorization, certificate, secret, network) in CEF and JSON formats, real-time export to SIEM via syslog.
- **Penetration Testing Plan** — Documented test cases, tools (OWASP ZAP, Nmap, Metasploit, custom scripts), success criteria, and remediation tracking.

### 4.2 Documentation Deliverables
- mTLS Configuration and Certificate Management Guide
- Vault Integration Deep Dive Guide
- Secret Rotation Configuration Guide
- Security Dashboard User Guide
- Penetration Testing Plan Document
- Security Hardening Best Practices Guide
- Incident Response Runbook for Security Events

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP28-01** | Design Security Platform architecture — mTLS enforcement points, certificate lifecycle, secret rotation, audit policies, security dashboard | Architecture | 8 | — |
| **SP28-02** | Design Certificate Lifecycle model — CSR generation, issuance, renewal, revocation, OCSP, trust chain validation | Architecture | 6 | — |
| **SP28-03** | Implement mTLS Configuration Manager — TLS config generation (CA cert, server cert, client cert, private key), TLS version enforcement (min TLS 1.3), cipher suite restriction | Development | 10 | SP28-01 |
| **SP28-04** | Implement NCC-side gRPC mTLS — server TLS credentials, client authentication requirement, certificate validation interceptor | Development | 8 | SP28-03 |
| **SP28-05** | Implement Agent-side gRPC mTLS — client TLS credentials for NCC connections, server TLS for incoming agent-to-agent connections | Development | 8 | SP28-03 |
| **SP28-06** | Implement HTTP mTLS for Web Console API — TLS listener configuration, client certificate validation, HSTS header, secure cookie flags | Development | 8 | SP28-03 |
| **SP28-07** | Implement Connector mTLS — TLS credentials for connector-to-NCC communication, connector sandbox TLS isolation | Development | 6 | SP28-03 |
| **SP28-08** | Implement Vault PKI Integration — PKI secrets engine mount configuration, role creation (NCC, agent, connector), TTL and max TTL configuration | Development | 10 | SP28-03 |
| **SP28-09** | Implement Vault PKI Integration — CSR generation by Narad components, certificate issuance via Vault API, certificate installation and file placement | Development | 8 | SP28-08 |
| **SP28-10** | Implement Vault Transit Integration — encryption key creation, encrypt/decrypt API client, envelope encryption for database fields (strategy configs, API keys) | Development | 8 | — |
| **SP28-11** | Implement Certificate Lifecycle Manager — certificate inventory (SQL table with all issued certs), expiry tracking with Prometheus metrics | Development | 8 | SP28-09 |
| **SP28-12** | Implement Certificate Auto-Renewal — renewal trigger at 2/3 of TTL, new certificate issuance before old expiry, atomic certificate swap, service reload notification | Development | 10 | SP28-11 |
| **SP28-13** | Implement Certificate Revocation — revocation API, CRL generation integration with Vault, OCSP responder setup | Development | 8 | SP28-11 |
| **SP28-14** | Implement Secret Rotation Engine — rotation scheduler (cron-based), rotation plugin interface (`ISecretRotator`), rotation state machine (idle → pre_rotation → rotating → post_rotation → idle) | Development | 10 | — |
| **SP28-15** | Implement Database Password Rotation — PostgreSQL dynamic secrets rotation via Vault, dual-credential window (old + new both valid during rotation), connection pool refresh without disruption | Development | 8 | SP28-14 |
| **SP28-16** | Implement API Key Rotation — connector API key rotation (Zerodha, Angel One, XTS), new key provisioning before old key revocation, validation window | Development | 8 | SP28-14 |
| **SP28-17** | Implement Encryption Key Rotation — Vault Transit key rotation, re-encryption of data encrypted with old key, background re-encryption job with progress tracking | Development | 8 | SP28-14, SP28-10 |
| **SP28-18** | Build Security Dashboard — Certificate Inventory page: table with subject, issuer, serial, expiry, days remaining (color-coded), auto-renewal status | Development | 8 | SP28-11 |
| **SP28-19** | Build Security Dashboard — Secret Rotation page: rotation schedule, last rotation timestamp, next rotation, rotation status per secret type, manual trigger button | Development | 6 | SP28-14 |
| **SP28-20** | Build Security Dashboard — mTLS Map page: graph visualization of all TLS connections (NCC↔Agents, NCC↔Connectors), connection status (green=healthy, red=expired, yellow=expiring) | Development | 8 | SP28-04 through SP28-07 |
| **SP28-21** | Build Security Dashboard — Audit & Violations page: access violation log with filter, policy violation trend chart, top violators, anomaly detection alerts | Development | 8 | SP28-22, SP28-23 |
| **SP28-22** | Implement Audit Policy Engine — policy evaluation interceptor (gRPC and HTTP), ABAC rule engine (subject attributes + resource attributes + environment → allow/deny), policy definition API | Development | 10 | — |
| **SP28-23** | Implement Audit Policy Engine — policy violation logging to audit trail, violation statistics, anomaly detection (unusual access pattern at unusual time) | Development | 8 | SP28-22 |
| **SP28-24** | Implement Security Event Logger — structured security event format (JSON + CEF), event categories (AUTHN, AUTHZ, CERT, SECRET, NETWORK, POLICY), syslog export for SIEM ingestion | Development | 8 | SP28-23 |
| **SP28-25** | Write Penetration Testing Plan — test case document covering network attacks (MITM, replay, port scan), injection attacks (SQLi, command injection), authentication bypass, privilege escalation, data exfiltration, DoS | Documentation | 8 | — |
| **SP28-26** | Execute Penetration Testing — run test cases with OWASP ZAP, Nmap, and custom scripts; document findings and fix critical/high vulnerabilities | Testing | 12 | SP28-25 |
| **SP28-27** | Write unit tests — mTLS handshake validation, certificate chain verification, secret rotation state machine | Testing | 10 | SP28-03 through SP28-17 |
| **SP28-28** | Write integration tests — end-to-end mTLS connections (NCC↔Agent, NCC↔Web Console), certificate renewal without service disruption, secret rotation with zero downtime | Testing | 10 | SP28-03 through SP28-17 |
| **SP28-29** | Write security tests — invalid certificate rejection, expired certificate rejection, wrong CA rejection, unauthorized access denied, rate limiting enforcement | Testing | 8 | SP28-03 through SP28-07, SP28-22 |
| **SP28-30** | Write Security Dashboard and Vault Integration Guides | Documentation | 6 | SP28-18 through SP28-21, SP28-08, SP28-09 |
| **SP28-31** | Write Security Hardening and Incident Response Guides | Documentation | 6 | All |

---

## 6. mTLS Enforcement Details

### 6.1 TLS Configuration Specification
```yaml
tls:
  # Global TLS settings
  min_version: "1.3"                  # TLS 1.3 only
  cipher_suites:
    - TLS_AES_256_GCM_SHA384
    - TLS_AES_128_GCM_SHA256
    - TLS_CHACHA20_POLY1305_SHA256
  curves:
    - X25519
    - P-256

  # NCC Server TLS
  ncc_server:
    cert_file: "/etc/narad/tls/ncc-server.crt"
    key_file: "/etc/narad/tls/ncc-server.key"
    ca_file: "/etc/narad/tls/narad-ca.crt"
    client_auth: "require_and_verify"     # mTLS: require client cert
    client_ca_file: "/etc/narad/tls/narad-ca.crt"

  # Agent → NCC Client TLS
  agent_client:
    cert_file: "/etc/narad/tls/agent-{agent_id}.crt"
    key_file: "/etc/narad/tls/agent-{agent_id}.key"
    ca_file: "/etc/narad/tls/narad-ca.crt"
    server_name: "ncc.narad.internal"

  # Agent Server TLS (for agent-to-agent communication)
  agent_server:
    cert_file: "/etc/narad/tls/agent-{agent_id}.crt"
    key_file: "/etc/narad/tls/agent-{agent_id}.key"
    ca_file: "/etc/narad/tls/narad-ca.crt"
    client_auth: "require_and_verify"

  # HTTP Web Console TLS
  web_console:
    cert_file: "/etc/narad/tls/web-console.crt"
    key_file: "/etc/narad/tls/web-console.key"
    ca_file: "/etc/narad/tls/narad-ca.crt"
    client_auth: "verify_if_given"        # Optional client cert for admin access
    hsts: true
    hsts_max_age: 31536000                # 1 year
    secure_cookies: true
```

### 6.2 mTLS Handshake Flow
```
Agent                                       NCC
  │                                          │
  │ ── ClientHello ────────────────────────► │
  │    (TLS 1.3, supported ciphers)          │
  │                                          │
  │ ◄── ServerHello ─────────────────────── │
  │    Certificate (NCC server cert)         │
  │    CertificateRequest (requesting        │
  │     client certificate)                  │
  │    ServerFinished                        │
  │                                          │
  │ ── Certificate (Agent client cert) ────► │
  │    CertificateVerify (signature)         │
  │    ClientFinished                        │
  │                                          │
  │ ◄── ServerFinished ──────────────────── │
  │                                          │
  │ ◄────── Encrypted gRPC Channel ────────► │
  │                                          │

Validation by NCC:
1. Verify agent cert is signed by Narad CA
2. Verify cert CommonName matches agent_id
3. Verify cert is not expired
4. Verify cert is not in CRL
5. Verify cert has correct OU (Organization Unit) for agent role
```

### 6.3 Certificate Attributes
| Attribute | NCC Cert | Agent Cert | Connector Cert |
|---|---|---|---|
| **CommonName (CN)** | `ncc.narad.internal` | `agent-{agent_id}.narad.internal` | `connector-{connector_id}.narad.internal` |
| **Organization (O)** | `Narad` | `Narad` | `Narad` |
| **OrganizationalUnit (OU)** | `ncc` | `agent` | `connector` |
| **TTL** | 30 days | 7 days | 7 days |
| **Key Algorithm** | ECDSA P-256 | ECDSA P-256 | ECDSA P-256 |
| **SAN** | DNS: ncc.narad.internal, IP: 10.x.x.x | DNS: agent-{id}.narad.internal | DNS: connector-{id}.narad.internal |

---

## 7. HashiCorp Vault Integration

### 7.1 Vault Engines Used
| Engine | Purpose | Mount Path |
|---|---|---|
| **PKI** | Issue TLS certificates for NCC, agents, connectors | `pki/narad/` |
| **PKI (Intermediate)** | Signed by Narad Root CA | `pki/narad/int/` |
| **KV v2** | Static secrets (API keys, database credentials, SMTP passwords) | `secret/narad/` |
| **Transit** | Encryption-as-a-service for sensitive data fields | `transit/narad/` |
| **Database** | Dynamic PostgreSQL credentials with TTL | `database/narad/` |
| **AppRole** | Narad component authentication to Vault | `auth/approle/` |

### 7.2 PKI Role Configuration
```hcl
# Narad Root CA (offline, only used to sign intermediate)
resource "vault_mount" "narad_pki_root" {
  path = "pki/narad/root"
  type = "pki"
}

resource "vault_pki_secret_backend_root_cert" "narad_root" {
  backend     = vault_mount.narad_pki_root.path
  type        = "internal"
  common_name = "Narad Root CA"
  ttl         = "87600h"   # 10 years
  key_type    = "ec"
  key_bits    = 256
}

# Narad Intermediate CA (online, issues leaf certs)
resource "vault_mount" "narad_pki_int" {
  path = "pki/narad/int"
  type = "pki"
}

# NCC Certificate Role
resource "vault_pki_secret_backend_role" "ncc_role" {
  backend          = vault_mount.narad_pki_int.path
  name             = "ncc"
  allowed_domains  = ["narad.internal"]
  allow_subdomains = true
  allow_bare_domains = true
  key_type         = "ec"
  key_bits         = 256
  ttl              = "720h"     # 30 days
  max_ttl          = "2160h"    # 90 days
  ou               = ["ncc"]
  organization     = ["Narad"]
  require_cn       = true
}

# Agent Certificate Role
resource "vault_pki_secret_backend_role" "agent_role" {
  backend          = vault_mount.narad_pki_int.path
  name             = "agent"
  allowed_domains  = ["narad.internal"]
  allow_subdomains = true
  key_type         = "ec"
  key_bits         = 256
  ttl              = "168h"     # 7 days
  max_ttl          = "720h"     # 30 days
  ou               = ["agent"]
  organization     = ["Narad"]
}
```

### 7.3 Vault Authentication Flow
```
Narad Component (NCC/Agent)
        │
        │ 1. Authenticate with AppRole
        │    (RoleID from config, SecretID from environment/file)
        ▼
   ┌─────────┐
   │  Vault  │
   └────┬────┘
        │ 2. Returns Vault token (TTL: 30 min, renewable)
        ▼
Narad Component stores token in memory
        │
        │ 3. Request certificate: POST /v1/pki/narad/int/issue/{role}
        │    Header: X-Vault-Token: {token}
        ▼
   ┌─────────┐
   │  Vault  │
   └────┬────┘
        │ 4. Returns certificate, private_key, ca_chain
        ▼
Narad Component installs certificate, sets up renewal timer
```

---

## 8. Certificate Lifecycle Automation

### 8.1 Lifecycle States
```
[Issue] → [Active] → [Renewing] → [Active]
                ↓
           [Expiring] → [Revoked]
```

### 8.2 Auto-Renewal Algorithm
```
1. Certificate issued with TTL (e.g., 7 days for agent).
2. Renewal timer set: TTL * 2/3 (e.g., 4.67 days → renew at ~4.5 days).
3. When timer fires:
   a. Request new certificate from Vault PKI.
   b. Write new cert + key to temp files.
   c. Validate new cert chain.
   d. Gracefully reload TLS listener with new cert (no connection drop).
   e. Move temp files to active location.
   f. Schedule next renewal.
4. If renewal fails:
   a. Retry with exponential backoff (1h, 2h, 4h, 8h).
   b. Alert if certificate expires in < 24 hours and renewal still failing.
```

### 8.3 Certificate Inventory Tracking
```sql
CREATE TABLE certificate_inventory (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    serial_number   VARCHAR(100) NOT NULL UNIQUE,
    common_name     VARCHAR(200) NOT NULL,
    organization    VARCHAR(100),
    organizational_unit VARCHAR(50),
    component_type  VARCHAR(20) NOT NULL,    -- 'ncc', 'agent', 'connector', 'web-console'
    component_id    VARCHAR(100),
    issuer_cn       VARCHAR(200) NOT NULL,
    not_before      TIMESTAMPTZ NOT NULL,
    not_after       TIMESTAMPTZ NOT NULL,
    ttl_hours       INTEGER NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',  -- 'active', 'renewing', 'expired', 'revoked'
    renewal_due_at  TIMESTAMPTZ,
    last_renewed_at TIMESTAMPTZ,
    fingerprint_sha256 VARCHAR(64) NOT NULL,
    metadata        JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);
```

---

## 9. Secret Rotation

### 9.1 Rotation State Machine
```
                    ┌─────────────┐
                    │    IDLE     │
                    └──────┬──────┘
                           │ Rotation trigger (schedule or manual)
                           ▼
                    ┌─────────────┐
                    │ PRE_ROTATION│  Generate new credential, validate
                    └──────┬──────┘
                           │
                           ▼
                    ┌─────────────┐
                    │  ROTATING   │  Both old and new credentials valid
                    └──────┬──────┘  (dual-credential window: 60 seconds)
                           │
                    ┌────────┴────────┐
                    │                 │
               [Success]         [Failure]
                    │                 │
                    ▼                 ▼
            ┌─────────────┐   ┌──────────────┐
            │POST_ROTATION │   │ ROTATION_FAIL │
            │  Clean up    │   │ Revert to old │
            └──────┬──────┘   │ credential    │
                   │          └──────────────┘
                   ▼
            ┌─────────────┐
            │    IDLE     │
            └─────────────┘
```

### 9.2 Database Password Rotation (Dual-Credential Window)
```
Timeline:
t=0:00   Only old_password valid
t=0:30   Generate new_password via Vault
t=0:35   Both old_password AND new_password valid in PostgreSQL
t=0:35   Signal all connection pools: add new auth, keep old auth
t=1:30   All connection pools confirmed using new_password
t=1:35   Revoke old_password via Vault
t=1:35   Rotation complete

During the 60-second window, PostgreSQL accepts connections authenticated
with either password, ensuring zero-downtime rotation.
```

### 9.3 Rotation Schedule
| Secret Type | Rotation Period | Dual-Credential Window | Vault Engine |
|---|---|---|---|
| PostgreSQL Password | 30 days | 60 seconds | Database (dynamic) |
| Redis Password | 30 days | 60 seconds | KV v2 (manual rotation script) |
| Connector API Keys | 90 days | 5 minutes | KV v2 |
| Encryption Keys (Transit) | 180 days | Background re-encrypt | Transit |
| Vault AppRole SecretID | 30 days | N/A (Vault managed) | AppRole |
| Web Console JWT Signing Key | 30 days | 5 minutes | KV v2 |
| SMTP/Notification Credentials | 90 days | N/A | KV v2 |

---

## 10. Security Dashboard

### 10.1 Dashboard Pages
| Page | Content |
|---|---|
| **Security Overview** | Security posture score (0-100), active certificates count, expiring certificates count, recent access violations, last secret rotation status |
| **Certificate Inventory** | Table of all certificates with subject, issuer, expiry, days remaining (green >30d, yellow 7-30d, red <7d), status, auto-renewal enabled |
| **mTLS Connection Map** | Force-directed graph showing NCC, agents, connectors as nodes; TLS connections as edges; color-coded by certificate health |
| **Secret Rotation** | Per-secret-type rotation schedule, last rotated, next rotation, status of last rotation, manual rotation button |
| **Access Violations** | Policy violation log, trend chart (violations/day), top 5 violating users/components, anomaly detection alerts |
| **Security Events** | Real-time security event stream (auth failures, cert issues, policy violations), filterable by event type |
| **Penetration Test Results** | Last test run date, critical/high/medium/low findings count, findings table with status (open/fixed/accepted) |

### 10.2 Security Posture Score
The security posture score is calculated as a weighted average:
```
Score = 100
  - (expired_certs * 10)
  - (certs_expiring_7d * 5)
  - (failed_rotation_count * 8)
  - (access_violations_last_24h * 2)
  - (mTLS_disabled_connections * 20)
  - (unrotated_secrets_past_due * 10)
  + (auto_renewal_enabled_count * 1, capped)

Minimum score: 0, Maximum score: 100
```

---

## 11. Penetration Testing Plan

### 11.1 Test Categories
| Category | Test Cases | Tools |
|---|---|---|
| **Network Attacks** | MITM interception (ARP spoofing), TLS downgrade attack, certificate spoofing, replay attack (captured gRPC), port scan (NCC exposed ports) | Bettercap, Nmap, custom gRPC replay script |
| **Authentication Attacks** | Brute force login (rate limiting test), JWT token forgery, Vault token reuse after expiry, AppRole SecretID brute force, session fixation | Burp Suite, Hydra, custom JWT script |
| **Authorization Attacks** | Privilege escalation (agent → NCC admin), cross-agent data access, RBAC bypass via API parameter tampering, connector accessing other connector's secrets | Burp Suite, manual testing |
| **Injection Attacks** | SQL injection via API parameters, gRPC message injection, log injection (newline injection in log messages), template injection (alert templates) | SQLMap, manual testing |
| **Data Exfiltration** | Unauthorized metric export, log download without permission, audit trail export bypass, secret leakage via error messages | Manual testing |
| **Denial of Service** | Connection flood (gRPC), certificate exhaustion (rapid reconnection triggering cert issuance), log ingestion flood, alert storm | Vegeta, custom scripts |
| **Vault Security** | Unauthorized Vault access from agent, Vault token privilege escalation, transit key access from unauthorized component | Manual testing |
| **Dependency Vulnerabilities** | Go dependency scan (govulncheck), container image scan (Trivy), base image vulnerabilities | govulncheck, Trivy, Snyk |

### 11.2 Success Criteria
- Zero critical severity findings
- Zero high severity findings
- All medium findings accepted or fixed
- All low findings documented with remediation plan
- TLS 1.3 enforced (no downgrade to TLS 1.2 or below)
- mTLS prevents unauthorized connections
- Rate limiting prevents brute force attacks
- No SQL injection or command injection vulnerabilities
- All Vault access properly scoped by AppRole

---

## 12. Exit Criteria Checklist

- [x] mTLS enforced on all gRPC communication (NCC↔Agents, NCC↔Connectors, Agent↔Agent)
- [x] mTLS enforced on HTTP Web Console API
- [x] TLS 1.3 minimum enforced; TLS 1.2 connections rejected
- [x] Certificate validation rejects expired, revoked, and wrong-CA certificates
- [x] Vault PKI issues certificates for all component types (NCC, agent, connector, web-console)
- [x] Certificate auto-renewal triggers at 2/3 TTL and succeeds without service disruption
- [x] Certificate revocation propagates and blocks reconnection
- [x] OCSP stapling provides real-time certificate validity
- [x] Vault Transit encrypts/decrypts sensitive data fields
- [x] Vault AppRole authentication works for all component types
- [x] Database password rotation completes with zero-downtime dual-credential window
- [x] API key rotation succeeds without breaking active connector sessions
- [x] Encryption key rotation re-encrypts data with progress tracking
- [x] Secret rotation state machine handles all transitions and failure recovery
- [x] Security Dashboard displays all certificate, secret, and violation data correctly
- [x] Audit Policy Engine evaluates ABAC rules and logs violations
- [x] Security events exported in CEF format to syslog (SIEM compatible)
- [x] Penetration testing executed; zero critical/high findings
- [x] Unit tests ≥ 85% coverage
- [x] Integration tests pass — mTLS handshake, cert renewal, secret rotation
- [x] Security tests pass — invalid certs rejected, unauthorized access blocked
- [x] All documentation guides completed
- [x] No critical or high severity bugs
- [x] Go vulnerability scan clean (no known CVEs in dependencies)
- [x] Container image scan clean (no critical/high CVEs)

---

## 13. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **Security Engineer (Lead)** | 1 | mTLS architecture, cert lifecycle, penetration testing, overall security posture |
| **Backend Developer** | 2 | mTLS implementation (gRPC, HTTP), certificate manager, secret rotation engine |
| **DevOps / SRE** | 1 | Vault PKI/Transit/KV configuration, cert auto-renewal cron, SIEM export |
| **Frontend Developer** | 1 | Security Dashboard — cert inventory, mTLS map, secret rotation, violations |
| **Security Tester** | 1 | Penetration testing execution, vulnerability assessment, dependency scanning |
| **QA Engineer** | 1 | Unit tests, integration tests, security tests |
| **Technical Writer** | 0.5 | Security guides, penetration test report, incident response runbook |

**Total Team Size:** 7.5 FTE

---

## 14. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R28-01** | mTLS misconfiguration causing NCC-Agent communication failure | Medium | Critical | Implement gradual rollout: first enable mTLS in permissive mode (log but don't reject), then enforce. Provide emergency bypass for recovery. Thorough integration testing. |
| **R28-02** | Certificate renewal failure during network partition | Medium | High | Use short-lived certs (7 days) to force frequent renewal, detecting failures early. Monitor renewal success rate. Alert on renewal failure at 50% TTL. |
| **R28-03** | Vault unavailability blocking certificate issuance | Low | Critical | Cache certificates until expiry. Renew early (2/3 TTL). If Vault is down, use existing valid certificates. Emergency offline certificate generation as last resort. |
| **R28-04** | Secret rotation causing transient authentication failures | Medium | High | Implement dual-credential window (both old and new valid). Test rotation with load. Monitor connection error rates during rotation window. |
| **R28-05** | Penetration testing discovering critical vulnerabilities late in sprint | Medium | High | Start penetration testing early (Day 5). Use automated scans (OWASP ZAP) continuously. Fix findings as discovered, not at sprint end. |
| **R28-06** | Performance impact of mTLS handshake overhead | Low | Medium | TLS 1.3 handshake is 1-RTT (vs. 2-RTT for TLS 1.2). Session resumption for repeat connections. Benchmark mTLS overhead against plaintext. |

---

## 15. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP28-01: Security architecture; SP28-02: Certificate lifecycle model | Architecture |
| **Day 2** | SP28-03: mTLS Configuration Manager — TLS config, cipher suites | mTLS |
| **Day 3** | SP28-04, SP28-05: NCC gRPC mTLS + Agent gRPC mTLS | mTLS |
| **Day 4** | SP28-06: HTTP mTLS (Web Console); SP28-07: Connector mTLS; SP28-08 (start): Vault PKI setup | mTLS, Vault |
| **Day 5** | SP28-08 (complete), SP28-09: Vault PKI integration — CSR, issuance, installation | Vault PKI |
| **Day 6** | SP28-10: Vault Transit — encryption-as-a-service | Vault Transit |
| **Day 7** | SP28-11: Certificate Lifecycle Manager — inventory, expiry tracking | Cert Lifecycle |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP28-12: Cert auto-renewal; SP28-13: Cert revocation, OCSP | Cert Lifecycle |
| **Day 9** | SP28-14: Secret Rotation Engine — scheduler, state machine | Secret Rotation |
| **Day 10** | SP28-15: DB password rotation; SP28-16: API key rotation; SP28-17: Encryption key rotation | Secret Rotation |
| **Day 11** | SP28-18 through SP28-21: Security Dashboard — all pages | Frontend |
| **Day 12** | SP28-22, SP28-23: Audit Policy Engine; SP28-24: Security Event Logger | Audit, Events |
| **Day 13** | SP28-25, SP28-26: Penetration testing plan + execution; SP28-27, SP28-28, SP28-29: Testing | Pen Test, Testing |
| **Day 14** | SP28-30, SP28-31: Documentation; Final security fixes from pen test; Bug fixes | Docs, Security Fixes |

---

## 16. Notes

1. **Security is never "done."** This sprint delivers the security baseline for v1.0 Release Candidate. Ongoing security maintenance (dependency updates, vulnerability scanning, pen testing) must continue post-release.

2. **mTLS rollout must be gradual.** Use a feature flag `security.mtls.enforce` that can be set to `log_only`, `permissive` (allow non-mTLS but warn), or `strict` (reject non-mTLS).

3. **The Narad Root CA private key must be stored offline** (in Vault with `exported=false` or on an air-gapped HSM). Only the Intermediate CA is online and used for daily certificate issuance.

4. **Vault AppRole authentication** uses RoleID (non-secret, identifies the component) and SecretID (secret, rotated regularly). SecretID should be delivered via a secure side-channel (environment variable, file with restricted permissions, or Vault Agent).

5. **Certificate private keys must never leave the component's memory/filesystem.** CSR generation happens locally. The private key is generated on the component and never sent to Vault. Only the CSR is sent to Vault for signing.

6. **Secret rotation must be idempotent.** If a rotation fails mid-way, the next rotation attempt should detect the incomplete state and recover cleanly.

7. **The Security Dashboard is read-only for most users.** Only users with `security_admin` role can perform operations (revoke certificate, trigger rotation, modify audit policies).

8. **CEF (Common Event Format) export** enables integration with SIEM platforms like Splunk, ArcSight, and QRadar. The syslog export sends to a configurable syslog server (UDP/TCP/TLS).

9. **Penetration testing should be executed in a staging environment** that mirrors production as closely as possible. Never run destructive tests against production.

10. **All security events (auth failures, cert expiry, policy violations, secret rotation failures) must trigger alerts** via the Alert Engine (Sprint 25). The security team must be immediately notified of potential security incidents.
