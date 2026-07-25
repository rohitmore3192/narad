# AlgoIQ Ecosystem - Security Architecture

> **Version:** 1.0.0  
> **Status:** Approved  
> **Last Updated:** 17-Jul-2026  
> **Owner:** Security Engineering  
> **Audience:** Security Team, Engineering, Compliance, Auditors

## Table of Contents

1. [Security Principles](#security-principles)
2. [RBAC Model](#rbac-model)
3. [Authentication Flow](#authentication-flow)
4. [Network Security](#network-security)
5. [Data Encryption](#data-encryption)
6. [Secrets Management](#secrets-management)
7. [Certificate Management](#certificate-management)
8. [Audit and Compliance](#audit-and-compliance)
9. [Incident Response](#incident-response)
10. [Security Monitoring](#security-monitoring)
11. [Vulnerability Management](#vulnerability-management)
12. [Third-Party Risk](#third-party-risk)

---

## Security Principles

| Principle | Implementation |
|-----------|---------------|
| Defense in Depth | Multiple independent security layers with no single point of failure |
| Zero Trust | No implicit trust; every request authenticated and authorized |
| Least Privilege | Minimum permissions required for each role, service, and user |
| Secure by Default | All systems start in deny-all mode; access explicitly granted |
| Fail Secure | System failures default to secure state (e.g., fail-closed for risk) |
| Auditability | Every action logged with immutable audit trail |
| Shift Left | Security testing integrated into CI/CD (SAST, DAST, container scanning) |
| Continuous Monitoring | 24x7 SOC monitoring with automated threat detection |

---

## RBAC Model

### Role Hierarchy

| Role | Sub-Roles | Description |
|------|-----------|-------------|
| SuperAdmin | - | Full system access (1-2 people) |
| Admin | User Manager, System Configurator, Audit Viewer | Platform administration |
| RiskManager | Risk Limits Admin, Kill-Switch Operator | Risk oversight and emergency controls |
| Compliance | Audit Investigator, Regulatory Reporter | Regulatory compliance and audit |
| StrategyHead | Strategy Approver, Allocation Manager | Strategy governance and approval |
| QuantDeveloper | Strategy Creator, Backtest Runner, Model Deployer | Strategy and model development |
| Trader | Order Placer, Position Viewer, Analytics User | Trading operations |
| Dealer | Order Executor, Market Viewer | Order execution |
| RMS | Risk Monitor, Position Manager | Risk management system operations |
| BackOffice | Reconciliation Operator, Report Generator | Back-office operations |
| Client | Portfolio Viewer, Report Viewer, Call Recipient | End-client access |
| Viewer | - | Read-only access (all scoped) |
| Auditor | Full Audit Access, Report Access | Independent audit review |

### Permission Structure

```json
{
  "permission_id": "order.place.equity",
  "resource": "order",
  "action": "place",
  "scope": "equity",
  "constraints": {
    "max_order_value": 100000,
    "max_daily_turnover": 5000000,
    "allowed_segments": ["NSE_EQ", "BSE_EQ"],
    "requires_approval_above": 5000000
  }
}
```

### Resource Permissions Matrix

| Resource | SuperAdmin | Admin | Trader | Dealer | RMS | Viewer | Client |
|----------|------------|-------|--------|--------|-----|--------|--------|
| Order (Place) | Full | Read | Own | All | Read | Read | None |
| Order (Modify) | Full | Read | Own | All | Read | Read | None |
| Order (Cancel) | Full | Full | Own | All | Full | Read | None |
| Position (View) | Full | Full | Own | All | All | All | Own |
| Risk Limits (Edit) | Full | None | None | None | Full | None | None |
| Kill-Switch | Full | None | None | None | Full | None | None |
| Strategy (Create) | Full | Read | None | None | None | Read | None |
| Strategy (Approve) | Full | None | None | None | None | None | None |
| Portfolio (View) | Full | Full | Own | Read | All | All | Own |
| Audit Logs | Full | Full | None | None | Read | None | None |
| User Management | Full | Full | None | None | None | None | None |
| System Config | Full | Full | None | None | None | None | None |

### Service-to-Service Authorization

| Mechanism | Scope | Implementation |
|-----------|-------|---------------|
| mTLS | All inter-service | Istio / Cert-Manager |
| JWT (Service Account) | gRPC calls | Kavach-issued service tokens |
| NetworkPolicy | Pod-level | Kubernetes NetworkPolicy (Calico) |
| IAM Roles (IRSA) | AWS API calls | IAM Roles for Service Accounts |

### RBAC Auditing

| Event | Logged Information | Retention |
|-------|-------------------|-----------|
| Role assignment | User, role, grantor, timestamp | Permanent |
| Role revocation | User, role, revoker, timestamp | Permanent |
| Permission denied | User, resource, action, timestamp | 5 years |
| Privilege escalation attempt | Full context | Permanent |
| Role modification | Old value, New value, changer, timestamp | Permanent |

---

## Authentication Flow

### SSO Integration Flow

```
Step 1: User requests /login from browser
Step 2: Garuda redirects to Azure AD (IdP) with OIDC params
Step 3: User authenticates at Azure AD with credentials + MFA
Step 4: Azure AD redirects back with authorization code
Step 5: Garuda exchanges auth code for ID token + access token
Step 6: Kavach validates ID token signature and claims
Step 7: Kavach maps Azure AD groups to internal roles
Step 8: Kavach issues JWT (access token) + opaque refresh token
Step 9: JWT stored in secure HTTP-only cookie
Step 10: All subsequent API calls validated by Kavach via gRPC
```

### Authentication Methods

| Method | Use Case | MFA Required | Session Duration |
|--------|----------|--------------|------------------|
| SSO (Azure AD / Okta) | Employee login | Yes (TOTP + Push) | 12 hours |
| Username + Password | Legacy / Backup systems | Yes (TOTP) | 8 hours |
| API Key + Secret | External API clients | HMAC signature | Per-request |
| JWT (Service Account) | Service-to-service | mTLS | 1 hour (auto-renew) |
| Biometric | Mobile app | Device biometric | 30 days |
| Hardware Token (YubiKey) | Break-glass / SuperAdmin | Token + PIN | 1 hour |

### Token Specification

| Attribute | Access Token | Refresh Token |
|-----------|-------------|---------------|
| Format | JWT (RS256) | Opaque (UUIDv7) |
| Lifetime | 15 minutes | 7 days |
| Rotation | Per request | On use (rotation enabled) |
| Storage | Authorization header / Cookie | Secure HTTP-only Cookie |
| Claims | sub, roles, perms, exp, iat, jti, iss | - |

### Session Management

| Attribute | Value |
|-----------|-------|
| Max concurrent sessions per user | 5 |
| Idle timeout | 30 minutes |
| Absolute timeout | 12 hours |
| Session binding | IP + User-Agent (configurable) |
| Force logout capability | Admin / Risk Manager |
| Session inventory API | Self-service for users |
| Token blacklisting | Redis-based, immediate on logout |

### Login Security Controls

| Control | Implementation |
|---------|---------------|
| Brute-force protection | Exponential backoff: 5 failures = 5min lock, 10 = 30min, 15 = 2hr |
| Credential stuffing detection | Device fingerprinting + velocity checks |
| Geo-anomaly detection | Impossible travel detection (alerts on sudden location change) |
| Concurrent session alerts | Notify user on new device login |
| MFA enrollment | Mandatory for all employees; optional for clients |

---

## Network Security

### Defense-in-Depth Layers

| Layer | Technology | Purpose |
|-------|-----------|---------|
| 1 - DDoS Protection | AWS Shield Advanced + AWS WAF | Volumetric and application-layer DDoS |
| 2 - Perimeter Firewall | Security Groups (stateful, deny-by-default) | Instance-level network access control |
| 3 - Web Application Firewall | AWS WAF - OWASP Top 10 rules + custom | Application attack prevention |
| 4 - Network Access Control | NACLs (stateless, subnet-level) | Subnet-level traffic filtering |
| 5 - Service Mesh | Istio mTLS + AuthorizationPolicy | Service-to-service encryption and auth |
| 6 - Pod Network Policy | Calico NetworkPolicy | Pod-level isolation |
| 7 - Application Firewall | Rakshak Guard Engine | Domain-specific protection |

### VPN Architecture

| VPN | Technology | Users | Access Level |
|-----|-----------|-------|-------------|
| Employee VPN | WireGuard | All employees | Application Zone (limited) |
| Admin VPN | WireGuard + MFA | SRE, DevOps | App Zone + Data Zone (read) |
| Emergency VPN | WireGuard + Hardware Token | SRE Lead, CTO | All zones (break-glass) |
| Site-to-Site (AWS-DC) | IPSec | System | Application Zone |
| Site-to-Site (AWS-GCP) | IPSec | System | DR replication |

### WAF Rule Set

| Rule | Priority | Action | Description |
|------|----------|--------|-------------|
| SQL Injection | 1 | Block | Detect SQL injection patterns |
| Cross-Site Scripting (XSS) | 2 | Block | Detect XSS payloads |
| Path Traversal | 3 | Block | Prevent directory traversal |
| Rate Limiting (per IP) | 4 | Block (429) | 1000 req/min/IP burstable to 2000 |
| IP Reputation (AWS managed) | 5 | Block | AWS threat intelligence feeds |
| Geo Restriction | 6 | Block | India + allow-listed countries only |
| Bot Control | 7 | Challenge | AWS Bot Control managed rule |
| Size Restriction | 8 | Block | Max 10MB request body |
| Custom - Trading API patterns | 9 | Count/Alert | Monitor for unusual trading API usage |

### Network Traffic Encryption Matrix

| Segment | Encryption | Protocol | Cipher |
|---------|------------|----------|--------|
| Client to CloudFront | TLS 1.3 | HTTPS | AES-256-GCM |
| CloudFront to ALB | TLS 1.3 | HTTPS | AES-256-GCM |
| ALB to EKS | TLS 1.3 (mTLS) | HTTPS | AES-256-GCM |
| Inter-service (EKS) | mTLS | gRPC (HTTP/2) | AES-256-GCM |
| EKS to PostgreSQL | TLS 1.3 | PostgreSQL wire | Per PG config |
| EKS to Redis | TLS 1.3 | Redis wire | AES-256-GCM |
| EKS to Kafka | TLS 1.3 | Kafka wire | AES-256-GCM |
| EKS to Elasticsearch | TLS 1.3 | HTTPS | AES-256-GCM |
| AWS to DC (Direct Connect) | IPSec + AES-256 | VPN | AES-256 |
| Exchange connectivity | TLS 1.2+ | FIXS | ECDHE-RSA-AES256-GCM |

### Network Segmentation

```
ZONE 0: Public Edge
  - CloudFront, WAF, Public ALB, DNS
  - Accessible from: Internet

ZONE 1: DMZ / API Gateway  
  - Garuda API Gateway, WebSocket Gateways
  - Accessible from: Zone 0
  - mTLS required for internal communication

ZONE 2: Application Services
  - All engines, trading applications, business logic
  - Accessible from: Zone 1 (gRPC), VPN
  - Istio mTLS enforced
  - No direct internet access

ZONE 3: Data Persistence
  - PostgreSQL, Redis, Kafka, Elasticsearch, S3
  - Accessible from: Zone 2 (specific ports), Zone 4 (Vault)
  - IAM + Security Group enforced
  - Encryption at rest mandatory

ZONE 4: Secure / Secrets
  - HashiCorp Vault, AWS KMS, HSM
  - Accessible from: Zone 2, Zone 3 (specific services)
  - MFA required for human access
  - All access fully audited
```

---

## Data Encryption

### Encryption at Rest

| Data Store | Encryption Method | Key Management | Key Rotation |
|------------|------------------|----------------|-------------|
| RDS PostgreSQL | AES-256 | AWS KMS (CMK) | Annual |
| ElastiCache Redis | AES-256 (disk) + TLS (wire) | AWS KMS | Annual |
| MSK Kafka | AES-256 (EBS) + TLS (wire) | AWS KMS | Annual |
| OpenSearch | AES-256 | AWS KMS | Annual |
| S3 (all buckets) | SSE-KMS (AES-256) | AWS KMS (per-bucket CMK) | Annual |
| EBS Volumes | AES-256 | AWS KMS (default EBS key) | Managed |
| EKS etcd Secrets | AES-256 (envelope encryption) | AWS KMS | Managed |
| Vault Storage | AES-256-GCM | Auto-unseal via AWS KMS | Managed |

### Encryption in Transit

| Communication Path | Min TLS Version | Cipher Suite |
|--------------------|----------------|--------------|
| Public-facing services | TLS 1.3 | TLS_AES_256_GCM_SHA384 |
| Internal services (mTLS) | TLS 1.3 | TLS_AES_256_GCM_SHA384 |
| Database connections | TLS 1.3 | Per database configuration |
| Legacy exchange connectivity | TLS 1.2 | ECDHE-RSA-AES256-GCM-SHA384 |

### Data Classification

| Classification | Examples | Encryption | Access Control | Retention |
|---------------|----------|------------|---------------|-----------|
| P0 - Critical | Trading keys, client funds, auth secrets | AES-256 at rest + transit | Break-glass only | 10 years |
| P1 - Confidential | Client PII, positions, P&L, strategies | AES-256 at rest + transit | Role-based, audited | 10 years |
| P2 - Internal | Trade data, analytics, reports | AES-256 at rest + transit | Role-based | 5 years |
| P3 - Public | Marketing, documentation | None required | Open | N/A |

### Key Management Hierarchy

```
AWS KMS (Root of Trust)
  |
  +-- CMK: RDS PostgreSQL (per-instance)
  +-- CMK: ElastiCache Redis (per-cluster)
  +-- CMK: S3 Data Lake (per-bucket)
  +-- CMK: S3 Audit Archive (WORM-enabled)
  +-- CMK: Secrets Manager
  +-- CMK: Vault Auto-Unseal
  +-- CMK: Parameter Store

HashiCorp Vault (Internal Secrets Management)
  |
  +-- PKI Engine --> Service Certificates (mTLS, 30-day TTL)
  +-- Transit Engine --> Application-level encryption keys
  +-- KV v2 Engine --> Static secrets, configuration values
  +-- Database Engine --> Dynamic database credentials (1-hour TTL)
  +-- AWS Engine --> Dynamic IAM credentials for services
  +-- JWT Engine --> Service account token issuance
```

### Cryptographic Standards

| Operation | Algorithm |
|-----------|----------|
| Symmetric encryption (data) | AES-256-GCM |
| Asymmetric signing (tokens) | RSA-2048, RS256 |
| Hashing (passwords) | bcrypt (cost=12), Argon2id |
| Hashing (integrity) | SHA-256, SHA-384 |
| Key exchange | ECDHE with P-256 |
| Random generation | /dev/urandom, AWS KMS random |

---

## Secrets Management

### HashiCorp Vault - HA Deployment

| Attribute | Configuration |
|-----------|--------------|
| Nodes | 3 (multi-AZ: a, b, c) |
| Storage Backend | Integrated Raft (EBS gp3, 100GB) |
| Auto-Unseal | AWS KMS (CMK) |
| TLS | mTLS via internal PKI |
| Audit | File audit + syslog forwarding to Chitragupta |
| Backup | Hourly Raft snapshots to S3 (90-day retention) |

### Secrets Types and Lifecycle

| Secret Type | Storage Engine | Rotation Period | Access Pattern |
|-------------|---------------|----------------|---------------|
| Database Credentials | Database Engine | Dynamic (TTL: 1hr) | Vault Agent Sidecar |
| API Keys (External Vendors) | KV v2 | 90 days (manual) | Vault API / CLI |
| TLS Certificates | PKI Engine | 30 days (auto-renew) | Cert-Manager integration |
| Service Account Tokens | JWT Engine | 1 hour (auto) | Vault Agent injection |
| SSH Keys | SSH Engine | 90 days | Signed SSH certificates |
| Encryption Keys (App) | Transit Engine | 12 months (manual) | Vault API |
| Application Configuration | KV v2 | On change | Vault Agent / CSI Driver |
| AWS IAM Credentials | AWS Engine | Dynamic (TTL: 1hr) | Vault Agent |

### Dynamic Database Credentials Flow

```
1. Application pod starts with Vault Agent sidecar
2. Sidecar authenticates to Vault using K8s Service Account JWT
3. Vault verifies K8s auth and maps to database role
4. Vault creates temporary PostgreSQL user:
   - Username: v-token-{role}-{random_suffix}
   - Password: 32-character random string
   - TTL: 1 hour, Max TTL: 24 hours
5. Sidecar writes credentials to shared volume
6. Application reads credentials and connects to database
7. Sidecar renews lease before 85% TTL expiry
8. On pod termination, sidecar revokes credentials
```

### Secret Rotation Schedule

| Secret Type | Rotation Period | Method | Automation |
|------------|----------------|--------|-----------|
| DB Passwords | Hourly (dynamic) | Vault DB Engine | Fully automated |
| TLS Certificates | 30 days | Vault PKI + Cert-Manager | Fully automated |
| Internal API Keys | 30 days | Manual rotation via Vault | Semi-automated script |
| External API Keys | 90 days | Coordinated vendor rotation | Manual with checklist |
| Encryption Keys | 12 months | Manual key ceremony | Manual (security team) |
| Vault Unseal Keys | 6 months / compromise | Shamir secret sharing ceremony | Manual (2-of-3 officers) |
| AWS IAM Access Keys | 30 days | Vault AWS Engine | Fully automated |
| User Passwords | 90 days | SSO policy enforcement | Policy-driven |

---

## Certificate Management

### Certificate Hierarchy

```
PUBLIC TRUST CHAIN (External-facing)
  |
  +-- AWS Certificate Manager (ACM)
  |     +-- *.algoiq.com (TLS, auto-renewed)
  |     +-- api.algoiq.com (TLS, auto-renewed)
  |     +-- ws.algoiq.com (TLS, auto-renewed)
  |     +-- fix.algoiq.com (TLS, auto-renewed)
  |
  +-- Extended Validation (EV)
        +-- algoiq.com (EV TLS, 1-year, manual)

INTERNAL PKI (Vault - Service Mesh)
  |
  +-- Root CA: AlgoIQ Root CA
  |     (Offline, HSM-protected, air-gapped, 10-year validity)
  |
  +-- Intermediate CA: AlgoIQ Services
        (Online in Vault, 5-year validity)
        |
        +-- *.algoiq.internal (wildcard for internal services)
        +-- *.svc.cluster.local (Istio Citadel managed)
        +-- spiffe://algoiq.internal/ns/*/sa/* (SPIFFE IDs)
```

### Certificate Lifecycle Management

```
1. ISSUANCE
   - Request submitted via Cert-Manager CRD
   - Vault PKI validates and signs
   - Certificate issued with 30-day validity

2. DISTRIBUTION
   - Stored as Kubernetes Secret
   - Mounted to pods via CSI Driver or volume mount
   - Istio sidecar picks up for mTLS

3. RENEWAL (at 20 days - 2/3 of lifetime)
   - Cert-Manager initiates renewal
   - New certificate issued by Vault PKI
   - Old certificate remains valid during transition
   - Graceful replacement in all pods

4. REVOCATION
   - Triggered manually or on compromise detection
   - Added to CRL (Certificate Revocation List)
   - All services reject revoked certificates within 5 minutes

5. EXPIRATION
   - Monitoring alerts at: 15 days (P2), 7 days (P1), 3 days (P0)
   - If un-renewed, service mesh rejects expired certs
```

### Certificate Monitoring

| Check | Frequency | Alert Severity | Automated Response |
|-------|-----------|---------------|-------------------|
| Certificate expiry < 15 days | Daily | P2 | Ticket created |
| Certificate expiry < 7 days | Daily | P1 | Auto-scale incident |
| Certificate expiry < 3 days | Hourly | P0 | Page on-call SRE |
| Renewal failure | On event | P1 | Retry with backoff, then page |
| Revocation detected | Hourly CRL check | P1 | Alert security team |
| Unauthorized issuance | On event (audit) | P0 | Page CISO immediately |
| Root CA expiry | Monthly | P2 | Reminder for ceremony |

---

## Audit and Compliance

### Compliance Framework Mapping

| Regulation | Applicability | Key Controls |
|------------|--------------|-------------|
| SEBI (Algo Trading Framework) | Mandatory | Strategy approval workflow, pre-trade risk checks, order-to-trade audit trail, annual system audit |
| SEBI (Cybersecurity and Cyber Resilience) | Mandatory | Security operations center, incident reporting (6 hours), VAPT (half-yearly), CISO appointment |
| Exchange Regulations (NSE/BSE/MCX) | Mandatory | Order audit trail, RMS connectivity, trade confirmation, member compliance reports |
| ISO 27001:2022 | Voluntary | ISMS framework, risk assessment methodology, continuous improvement |
| SOC 2 Type II | Voluntary | Security, Availability, Confidentiality trust services criteria |
| GDPR | For EU/UK clients | Data protection by design, right to erasure, data portability, DPA agreements |
| IT Act 2000 / SPDI Rules | Mandatory | Reasonable security practices, data breach notification, consent framework |

### SEBI Mandatory Audit Logs

| Log Category | Mandatory Fields | Retention | Storage |
|--------------|-----------------|-----------|---------|
| Order Log | Order ID, timestamp (microsecond), client code, symbol, quantity, price, order type, channel, algo ID, user ID | 10 years | Immutable (WORM) |
| Trade Log | Trade ID, exchange trade number, timestamp, client, symbol, quantity, price, buy/sell, exchange | 10 years | Immutable (WORM) |
| Risk Override Log | Override ID, what was overridden, original limit, new limit, who authorized, reason, timestamp | 10 years | Immutable (WORM) |
| Strategy Change Log | Strategy ID, version, change description, who changed, who approved, timestamp | 10 years | Immutable (WORM) |
| Access Log | User ID, action, resource, source IP, timestamp, success/failure, session ID | 5 years | Searchable (ES) |
| Admin Action Log | Admin ID, action, parameters (old/new), affected resource, timestamp | 10 years | Immutable (WORM) |
| System Health Log | Component, metric, value, threshold, timestamp | 1 year | Searchable (ES) |

### Audit Trail Immutability

The Chitragupta audit engine ensures immutability through:

1. Append-only storage: All audit tables are INSERT-only (no UPDATE/DELETE)
2. Hash chaining: Each record contains SHA-256(record_data + previous_record_hash)
3. Periodic sealing: Daily hash published to a separate tamper-evident log
4. WORM archival: Audit data archived to S3 Object Lock (Compliance mode, 10-year retention)
5. Integrity verification: Automated daily job verifies the complete hash chain
6. Tamper detection: Any hash mismatch generates P0 alert

### Automated Compliance Reports

| Report | Frequency | Recipients | Content Summary |
|--------|-----------|------------|----------------|
| Daily Order Audit Report | Daily EOD | RMS, Compliance Officer | All orders with pre-trade risk check results, rejections, overrides |
| Algo Order Summary | Weekly | Exchange, SEBI | Summary of algo orders by strategy, segment, client; override events |
| Risk Violation Log | Weekly | Risk Committee, CISO | All risk limit violations, kill-switch activations, threshold breaches |
| Privileged Access Review | Monthly | CISO, Compliance | All SuperAdmin/Admin actions, role changes, permission grants/revocations |
| Security Incident Summary | Monthly | CISO, CTO, Board | All security incidents, responses, resolutions, trends |
| Complete Audit Trail Extract | Quarterly | Internal/External Auditors | Full audit trail for specified period, tamper-evident packaged |
| Annual Compliance Attestation | Annual | Board, Regulators | Compliance status across all regulations, gap analysis, remediation |

---

## Incident Response

### Severity Classification

| Severity | Definition | Examples | Detection-to-Response | Time-to-Resolution |
|----------|------------|----------|----------------------|-------------------|
| P0 - Critical | Active security breach, data exfiltration, trading system compromise | Unauthorized order execution, database breach, ransomware, API key leak | 15 minutes | 4 hours |
| P1 - High | Potential breach, critical vulnerability exploitable, service degradation | RCE vulnerability, privilege escalation, data leak, DDoS active | 30 minutes | 24 hours |
| P2 - Medium | Suspicious activity, non-critical vulnerability, policy violation | Failed login spike, expired certificate, missing security patch | 2 hours | 72 hours |
| P3 - Low | Minor issue, informational, cosmetic, process improvement | Missing non-critical patch, minor information disclosure, documentation gap | 8 hours | 30 days |

### Incident Response Team (IRT)

| Role | Primary | Secondary | Responsibility |
|------|---------|-----------|---------------|
| Incident Commander | SRE Lead | Engineering Lead | Overall coordination and decision-making |
| Security Lead | CISO | Senior Security Engineer | Security assessment and containment strategy |
| Communications Lead | CTO | Head of PR | Internal and external communications |
| Technical Lead | Affected team lead | Solution Architect | Technical investigation and remediation |
| Legal/Compliance | Compliance Officer | Legal Counsel | Regulatory obligations, breach notification |

### Incident Response Lifecycle

```
PHASE 1: DETECTION (T+0)
  - Alert received from monitoring / manual report / external notification
  - Initial assessment and acknowledgment within 5 minutes
  - Log evidence preservation begins

PHASE 2: TRIAGE (T+0 to T+15min)
  - Severity classification using defined criteria
  - If P0/P1: IRT assembled via PagerDuty
  - Communication channels established (dedicated Slack channel + bridge)
  - Affected systems and scope identified

PHASE 3: CONTAINMENT (T+15min to T+1hr)
  - Immediate containment actions based on incident type:
    * Trading breach -> Activate kill-switch (Level 2+)
    * Data breach -> Isolate affected systems, rotate credentials
    * DDoS -> Enable Shield Advanced mitigation
    * Malware -> Quarantine affected hosts
  - Evidence collection for forensic analysis
  - Decision point: Continue operations or full trading halt

PHASE 4: ERADICATION (T+1hr to T+4hr)
  - Root cause analysis (RCA) begins
  - Vulnerable systems patched or decommissioned
  - Compromised credentials fully rotated
  - Malware removed, systems rebuilt from known-good images
  - Security controls verified and hardened

PHASE 5: RECOVERY (T+4hr to T+24hr)
  - Systems restored to operational state
  - Validation testing: functional, security, performance
  - Gradual traffic ramp-up (canary deployment)
  - Enhanced monitoring during recovery period (2x normal sampling)
  - Kill-switch deactivation only after full validation

PHASE 6: POST-MORTEM (Within 5 business days)
  - Blameless post-mortem document
  - Root cause confirmed with evidence
  - Timeline reconstruction
  - What went well / What went wrong
  - Action items with owners and deadlines
  - Preventive controls implementation tracking
```

### Immediate Action Playbooks

| Scenario | Immediate Actions (First 15 min) |
|----------|--------------------------------|
| Unauthorized Trading | 1. Activate Level-2 kill-switch 2. Stop all new orders 3. Square all open positions 4. Notify exchange 5. Preserve all logs |
| Data Breach | 1. Isolate affected database/instance 2. Rotate all credentials 3. Block egress from affected zone 4. Begin forensic imaging 5. Notify CISO |
| Service Compromise | 1. Isolate compromised pods 2. Rotate service credentials 3. Block pod network access 4. Take forensic snapshot 5. Deploy replacements from clean images |
| DDoS Attack | 1. Enable AWS Shield Advanced mitigation 2. Enable WAF rate limiting (aggressive) 3. Geo-block non-Indian traffic 4. Scale up edge capacity 5. Monitor |
| Ransomware | 1. Immediately isolate affected systems 2. Activate DR site if production affected 3. Do NOT pay ransom 4. Begin restoration from clean backups 5. Notify law enforcement |
| API Key Leak | 1. Immediately revoke leaked key 2. Audit all usage with leaked key 3. Issue new key 4. Notify affected clients 5. Review key management procedures |

---

## Security Monitoring

### SIEM Rules (Critical Alerts)

| Rule ID | Rule Description | Severity | Data Source |
|---------|-----------------|----------|-------------|
| SEC-001 | Multiple failed login attempts (>5 in 5 min) | P2 -> P1 (if >10) | Kavach auth logs |
| SEC-002 | Login from new geographic location | P2 | Kavach + IP geolocation |
| SEC-003 | Privilege escalation detected | P0 | Kavach RBAC audit |
| SEC-004 | API key used from blocked IP | P1 | Garuda gateway logs |
| SEC-005 | Unusual order pattern (value/volume/velocity) | P1 | Surya + Rakshak |
| SEC-006 | Kill-switch activation (any level) | P0 | Rakshak guard events |
| SEC-007 | Risk limit override without approval | P0 | Vega risk audit |
| SEC-008 | Database connection from unauthorized source | P1 | PostgreSQL audit logs |
| SEC-009 | Secret access outside normal pattern | P1 | Vault audit logs |
| SEC-010 | Certificate about to expire (<7 days) | P1 | Cert-Manager metrics |
| SEC-011 | TLS version downgrade detected | P1 | Istio telemetry |
| SEC-012 | Container running as root | P1 | Falco / OPA |
| SEC-013 | Unauthorized K8s API access | P1 | K8s audit logs |
| SEC-014 | AWS root account activity | P0 | CloudTrail |
| SEC-015 | S3 bucket made public | P0 | CloudTrail / Config |
| SEC-016 | GuardDuty finding (High/Critical) | P0 | GuardDuty |
| SEC-017 | WAF block rate spike (>10% of traffic) | P1 | WAF logs |
| SEC-018 | DDoS detected (Shield Advanced) | P1 | Shield metrics |

### Dashboard Requirements

| Dashboard | Audience | Refresh | Key Metrics |
|-----------|----------|---------|------------|
| Security Overview | CISO, Security Team | 1 min | Active threats, open incidents, blocked attempts, auth failures |
| Trading Security | RMS, Risk Team | 10 sec | Risk violations, kill-switch status, order anomalies, rejected orders |
| Auth and Access | Security, Admin | 5 min | Login success/failure, MFA usage, privilege escalations, role changes |
| Network Security | SRE, Network | 1 min | WAF blocks, DDoS metrics, connection rates, unusual traffic |
| Data Access Audit | Compliance | Daily | Sensitive data access patterns, unauthorized attempts |
| Vulnerability Dashboard | Security, Engineering | Daily | Open vulnerabilities by severity, patch compliance, aging |

---

## Vulnerability Management

### Vulnerability Scanning Schedule

| Asset Type | Scan Type | Frequency | Tool | Owner |
|-----------|-----------|-----------|------|-------|
| Container Images | SAST + Dependency + Malware | Every build (CI/CD) | Trivy + Grype + Snyk | Dev team |
| Container Images (Registry) | Continuous scanning | On push + daily | Trivy + ECR scanning | DevOps |
| Application Code | SAST | Every PR + scheduled weekly | SonarQube + Semgrep | Dev team |
| Running Applications | DAST | Weekly (staging) | OWASP ZAP + Burp Suite | Security team |
| Kubernetes Cluster | Configuration | Continuous | OPA + Kyverno + kube-bench | SRE |
| Infrastructure (IaC) | Misconfiguration | Every PR (terraform plan) | tfsec + Checkov + terrascan | DevOps |
| AWS Account | Configuration + Compliance | Continuous | AWS Config + Security Hub + Prowler | SRE |
| Network | Port scanning | Weekly (non-prod), Monthly (prod) | Nmap + Nessus | Security team |
| Dependencies | SCA | Daily | Snyk + OWASP Dependency-Check | Dev team |
| Secret Detection | Secret scanning | Every commit + historical | GitLeaks + truffleHog | Dev team |

### Vulnerability Severity and SLAs

| Severity | CVSS Score | Examples | Remediation SLA | Exception Process |
|----------|-----------|----------|----------------|-----------------|
| Critical | 9.0 - 10.0 | RCE, auth bypass, data exfiltration | 24 hours | CISO approval only |
| High | 7.0 - 8.9 | Privilege escalation, SQL injection, SSRF | 7 days | Security Lead approval |
| Medium | 4.0 - 6.9 | XSS, CSRF, information disclosure | 30 days | Team Lead approval |
| Low | 0.1 - 3.9 | Minor information leak, missing headers | 90 days | Automated tracking |

### Penetration Testing Schedule

| Test Type | Scope | Frequency | Tester |
|-----------|-------|-----------|--------|
| External Network Penetration | Public-facing infrastructure | Half-yearly | CERT-In empanelled agency |
| Web Application Penetration | All web applications | Half-yearly | CERT-In empanelled agency |
| Mobile Application Penetration | iOS + Android apps | Annual | CERT-In empanelled agency |
| API Penetration Testing | All REST/gRPC/FIX APIs | Half-yearly | CERT-In empanelled agency |
| Internal Network Penetration | Internal infrastructure | Annual | CERT-In empanelled agency |
| Red Team Exercise | Full ecosystem (TTP-based) | Annual | External red team |
| Social Engineering | Employees (phishing, vishing) | Quarterly | Internal security team |

---

## Third-Party Risk

### Vendor Risk Assessment Framework

| Assessment Area | Criteria |
|-----------------|----------|
| Security Certifications | ISO 27001, SOC 2, PCI DSS (as applicable) |
| Data Handling | Where is data stored? Who has access? Encryption standards? |
| Incident History | Past breaches, response quality, transparency |
| Access Model | Least privilege? SSO/MFA support? API key rotation? |
| Business Continuity | Their DR plan, RTO/RPO, SLA commitments |
| Compliance | GDPR, IT Act, SEBI, applicable regulations |
| Sub-processors | Who do they share data with? Equivalent controls? |
| Exit Strategy | Data export, deletion certification, transition support |

### Vendor Risk Tiers

| Tier | Risk Level | Assessment | Review Frequency | Approval |
|------|-----------|------------|-----------------|----------|
| Tier 1 - Critical | Access to P0 data or trading systems | Full assessment + penetration test | Annual | CISO + CTO |
| Tier 2 - High | Access to P1 data or supporting systems | Full assessment | Annual | CISO |
| Tier 3 - Medium | Access to P2 data | Questionnaire + review | 2 years | Security Lead |
| Tier 4 - Low | Access to P3 data only | Questionnaire | 3 years | Team Lead |

### Critical Third-Party Dependencies

| Vendor | Service | Data Accessed | Risk Tier | Contingency |
|--------|---------|-------------|-----------|------------|
| AWS | Cloud infrastructure | All data (encrypted) | Tier 1 | Multi-cloud DR (GCP) |
| Azure AD | Identity provider | User identities, groups | Tier 1 | Emergency local auth |
| Twilio | SMS gateway | Phone numbers, message content | Tier 2 | Secondary SMS provider |
| SendGrid | Email delivery | Email addresses, content | Tier 2 | Secondary email provider |
| Cloudflare | CDN / DDoS | No sensitive data | Tier 2 | Direct AWS CloudFront |

---

> **Next:** See [BusinessWorkflow.md](BusinessWorkflow.md) for the 12-step business process.
