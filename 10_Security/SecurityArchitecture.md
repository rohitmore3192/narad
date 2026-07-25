# Narad Security Architecture

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Confidential
**Owner:** Security Team

---

## Table of Contents

1. [Overview](#1-overview)
2. [Zero Trust Architecture](#2-zero-trust-architecture)
3. [Authentication Framework](#3-authentication-framework)
4. [Authorization Model](#4-authorization-model)
5. [Network Security](#5-network-security)
6. [Encryption Standards](#6-encryption-standards)
7. [Certificate Management](#7-certificate-management)
8. [Secrets Management](#8-secrets-management)
9. [Audit Logging](#9-audit-logging)
10. [Security Monitoring](#10-security-monitoring)
11. [Incident Response](#11-incident-response)
12. [Compliance Mappings](#12-compliance-mappings)
13. [Security Hardening Guide](#13-security-hardening-guide)
14. [Threat Model](#14-threat-model)

---

## 1. Overview

### 1.1 Purpose

This document defines the comprehensive security architecture for Narad, a distributed service mesh and agent management platform. It establishes the security controls, protocols, and procedures that protect the confidentiality, integrity, and availability of all system components and data.

### 1.2 Scope

The security architecture covers:

- All Narad components: NCC (Narad Control Center), SSOC (Secure Service Operations Center), Agents, Tunnels, Service Registry
- All Algo IQ ecosystem components: TalkDelta, Ganesh, Surya, and related services
- Communication channels between all components
- Data at rest and data in transit
- Identity and access management
- Compliance and audit requirements

### 1.3 Security Principles

| Principle | Description |
|-----------|-------------|
| **Defense in Depth** | Multiple layers of security controls; no single point of failure |
| **Least Privilege** | Every entity gets the minimum access needed for its function |
| **Zero Trust** | Never trust, always verify—every request is authenticated and authorized |
| **Secure by Default** | All components start in a secure state; explicit action required to open access |
| **Auditability** | Every action is logged with immutable, tamper-proof records |
| **Fail Secure** | System failures default to a secure state, not an open state |
| **Separation of Duties** | Critical operations require multiple independent approvals |

---

## 2. Zero Trust Architecture

### 2.1 Core Principles

The Narad Zero Trust Architecture (ZTA) implements the following core tenets:

1. **Verify Explicitly** – Every access request is authenticated and authorized based on all available data points (identity, device health, location, service context)
2. **Least Privilege Access** – Just-in-Time (JIT) and Just-Enough-Access (JEA) principles limit lateral movement
3. **Assume Breach** – Micro-segmentation, end-to-end encryption, and continuous monitoring minimize blast radius

### 2.2 Architectural Components

```
┌─────────────────────────────────────────────────────────────────────┐
│                      ZERO TRUST CONTROL PLANE                       │
│                                                                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────────────┐  │
│  │  Policy  │  │  Policy  │  │  Trust   │  │  Continuous        │  │
│  │  Engine  │  │Administr││  │  Engine  │  │  Diagnostics       │  │
│  │  (OPA)   │  │ ator (UI)│  │ (SPIRE)  │  │  & Monitoring      │  │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────────┬───────────┘  │
│       │             │             │                  │              │
└───────┼─────────────┼─────────────┼──────────────────┼──────────────┘
        │             │             │                  │
        ▼             ▼             ▼                  ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         DATA PLANE                                   │
│                                                                      │
│  ┌─────────┐     ┌─────────┐     ┌─────────┐     ┌──────────────┐  │
│  │ Agent   │◄───►│ Tunnel  │◄───►│ Service │◄───►│  External    │  │
│  │ Runtime │     │ Gateway │     │  Mesh   │     │  Consumers   │  │
│  └─────────┘     └─────────┘     └─────────┘     └──────────────┘  │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

### 2.3 Policy Enforcement Points (PEP)

| PEP Location | Responsibility | Technology |
|-------------|----------------|------------|
| API Gateway | Authenticate & authorize every API request | Kong / Envoy + OPA |
| Tunnel Gateway | Validate agent certificates, enforce mTLS | SPIRE + Envoy |
| Service Mesh Sidecar | Authorize service-to-service calls | Envoy + OPA |
| Database Proxy | Enforce data access policies | PgBouncer + custom proxy |
| Agent Runtime | Validate incoming connections from NCC | Embedded OPA agent |

### 2.4 Policy Decision Points (PDP)

- **OPA (Open Policy Agent):** Rego-based policy evaluation for all authorization decisions
- **SPIRE:** SPIFFE-compliant identity issuance and attestation
- **Custom PDP Service:** Handles complex multi-factor authorization decisions requiring business context

### 2.5 Continuous Verification

| Verification Type | Frequency | Mechanism |
|------------------|-----------|-----------|
| Certificate Health | Every 15 seconds | SPIRE agent health check |
| Agent Heartbeat | Every 30 seconds | Bidirectional gRPC health probe |
| Device Posture | On connection, then every 5 min | TPM attestation, OS patch level |
| Behavioral Anomaly | Continuous streaming | ML-based anomaly detection |
| Policy Compliance | Every 5 minutes | OPA policy evaluation sweep |
| Vulnerability Scan | Daily | Trivy / Grype container scanning |

---

## 3. Authentication Framework

### 3.1 Authentication Methods

#### 3.1.1 mTLS (Mutual TLS)

mTLS is the primary authentication mechanism for all inter-service communication within Narad.

| Parameter | Requirement |
|-----------|-------------|
| TLS Version | 1.3 minimum |
| Certificate Type | X.509 SVID (SPIFFE Verifiable Identity Document) |
| Key Type | ECDSA P-256 minimum |
| Certificate Rotation | Automatic, every 1 hour |
| Trust Bundle | SPIRE-managed, rotated every 5 minutes |
| Private Key Storage | In-memory only; never written to disk |
| Cipher Suites | TLS_AES_256_GCM_SHA384, TLS_CHACHA20_POLY1305_SHA256 |

**mTLS Handshake Flow:**

```
Agent (Client)                          NCC Server
    │                                       │
    ├──► ClientHello ──────────────────────►│
    │    (TLS 1.3, supported ciphers)       │
    │                                       │
    │◄── ServerHello ───────────────────────┤
    │    (selected cipher, server cert)     │
    │                                       │
    │◄── CertificateRequest ────────────────┤
    │    (requesting client certificate)    │
    │                                       │
    ├──► ClientCertificate ────────────────►│
    │    (SPIFFE ID: spiffe://narad.io/agent/ag-001)  │
    │                                       │
    ├──► CertificateVerify ────────────────►│
    │    (proof of private key possession)  │
    │                                       │
    │◄──► Encrypted Session ────────────────│
    │    (mutually authenticated)           │
```

#### 3.1.2 JWT (JSON Web Tokens)

Used for API authentication from browsers and external clients.

| Claim | Description | Required |
|-------|-------------|----------|
| `iss` | Issuer – NCC Auth Service URL | Yes |
| `sub` | Subject – User ID or Service Account ID | Yes |
| `aud` | Audience – Target service name | Yes |
| `exp` | Expiry – Max 15 minutes | Yes |
| `iat` | Issued at timestamp | Yes |
| `jti` | Unique token ID (anti-replay) | Yes |
| `scope` | Space-separated permission scopes | Yes |
| `roles` | Array of assigned roles | Yes |
| `env` | Environment context (prod/staging/dev) | Optional |

**JWT Validation Rules:**

1. Signature verification using RS256 (RSA 2048-bit) or ES256
2. `iss` must match expected issuer URL
3. `aud` must contain the target service name
4. `exp` must be in the future (clock skew tolerance: 30 seconds)
5. `jti` must not have been used before (check Redis cache of recent JTIs for 16 minutes)
6. `sub` must map to an active, non-suspended user/service account

**Token Refresh Flow:**

```
Client              API Gateway           Auth Service
  │                      │                     │
  ├──► Request + JWT ───►│                     │
  │                      ├──► Validate JWT ───►│
  │                      │◄── Valid/Invalid ───┤
  │                      │                     │
  │  [If expired: 401]   │                     │
  │◄── 401 Unauthorized──┤                     │
  │                      │                     │
  ├──► POST /auth/refresh│                     │
  │   (refresh_token)    ├─────────────────────►
  │                      │◄── New JWT ─────────┤
  │◄── 200 + New JWT ────┤                     │
```

#### 3.1.3 OAuth2 / OIDC

Used for browser-based SSO and third-party integrations.

| Flow | Use Case |
|------|----------|
| Authorization Code + PKCE | Web application (SPA and server-rendered) |
| Client Credentials | Service-to-service, M2M |
| Device Authorization | CLI tools, headless devices |
| Token Exchange | Delegated access across services |

**Supported Identity Providers:**

- Azure AD / Entra ID (primary enterprise IdP)
- Okta
- Auth0
- Keycloak (self-hosted fallback)

**OIDC Claims Configured:**

```json
{
  "id_token_signing_alg": "RS256",
  "access_token_format": "JWT",
  "scopes_supported": ["openid", "profile", "email", "roles", "narad:access"],
  "claims_supported": ["sub", "email", "name", "preferred_username", "roles", "groups"]
}
```

#### 3.1.4 API Keys

Used for headless integrations, webhooks, and CI/CD pipelines.

| Attribute | Value |
|-----------|-------|
| Format | `nar_k_` prefix + 32 bytes base64url |
| Entropy | 256 bits |
| Hashing | SHA-256 (only hash stored) |
| Expiry | Configurable (default 90 days, max 365 days) |
| Rotation | Manual or automated via API |
| IP Restriction | Optional per-key CIDR whitelist |
| Rate Limit | Per-key configurable (default 1000 req/min) |

**API Key Management:**

```
Create Key → Show Once (full key) → Hash & Store → Metadata in DB
                  │
                  ▼
          Client stores securely
                  │
                  ▼
    Every Request: Extract key → Hash → Lookup → Validate scopes/IP/expiry
```

#### 3.1.5 Certificate-Based Agent Authentication

Agents authenticate using SPIRE-issued X.509 SVIDs.

**Agent Registration Process:**

1. Operator generates a one-time bootstrap token via NCC UI/API
2. Token is transmitted securely to the agent (manual or via secure bootstrap channel)
3. Agent presents bootstrap token to SPIRE Agent node attestor
4. SPIRE verifies node attestation (AWS Instance Identity Document, GCP identity, or join token)
5. Upon successful attestation, SPIRE Server issues SVID (X.509 cert + private key)
6. Agent uses SVID for all subsequent communication

**SPIFFE ID Format:**

```
spiffe://narad.io/{entity-type}/{entity-id}

Examples:
  spiffe://narad.io/agent/ag-prod-west-001
  spiffe://narad.io/service/talkdelta-api
  spiffe://narad.io/server/ncc-primary
  spiffe://narad.io/ssoc/ssoc-mumbai-01
```

---

## 4. Authorization Model

### 4.1 RBAC Overview

Narad implements a hierarchical Role-Based Access Control system. For complete details, see [RBACModel.md](RBACModel.md).

### 4.2 Core Roles

| Role | Description | Scope |
|------|-------------|-------|
| **Admin** | Full system access, user management, global config | Global |
| **Operator** | Infrastructure operations, agent management, monitoring | Environment |
| **Developer** | Service development, deployment, debugging | Project/Service |
| **Viewer** | Read-only access to dashboards, logs, metrics | Environment |
| **Auditor** | Read-only access to all audit logs and security events | Global |
| **Agent** | System role for agent runtime identity | Self + Assigned services |

### 4.3 Permission Enforcement Flow

```
Request → API Gateway
              │
              ▼
         Extract Token/JWT
              │
              ▼
         Identify Principal
              │
              ▼
    ┌──► OPA Policy Evaluation ◄── Policy Bundle (OPA)
    │        │
    │        ▼
    │   Resource + Action
    │        │
    │        ▼
    │   Check Role Bindings ──► DB (role_bindings table)
    │        │
    │        ▼
    │   Evaluate Scope (env, dept)
    │        │
    │        ▼
    └── Decision: Allow / Deny
```

### 4.4 Special Authorization Rules

**Four-Eyes Principle:** The following actions require approval from a second Admin:
- Deletion of production services
- Modification of RBAC policies
- Certificate revocation
- Secrets rotation (master keys)

**Break-Glass Access:** Emergency access procedure:
1. Admin initiates break-glass via `/api/v1/emergency/break-glass`
2. System generates a temporary super-admin token (valid 15 minutes)
3. All actions during break-glass are logged at CRITICAL severity
4. Mandatory post-incident review within 24 hours
5. Token is automatically invalidated after expiration

---

## 5. Network Security

### 5.1 Network Segmentation

```
┌───────────────────────────────────────────────────────────────┐
│                        INTERNET                                │
│                          │                                     │
│                    ┌─────┴─────┐                               │
│                    │   WAF /   │                               │
│                    │    CDN    │                               │
│                    └─────┬─────┘                               │
│                          │                                     │
│  ┌───────────────────────┴────────────────────────────┐       │
│  │                  DMZ NETWORK (10.0.1.0/24)           │       │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐  │       │
│  │  │ External │  │  API     │  │  Webhook         │  │       │
│  │  │ LB       │  │ Gateway  │  │  Receiver        │  │       │
│  │  └────┬─────┘  └────┬─────┘  └────────┬─────────┘  │       │
│  └───────┼─────────────┼─────────────────┼─────────────┘       │
│          │             │                 │                      │
│  ┌───────┴─────────────┴─────────────────┴─────────────┐       │
│  │              APPLICATION NETWORK (10.0.2.0/24)        │       │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐  │       │
│  │  │   NCC    │  │   SSOC   │  │  Service Mesh    │  │       │
│  │  │  Server  │  │  Server  │  │  Control Plane   │  │       │
│  │  └────┬─────┘  └────┬─────┘  └────────┬─────────┘  │       │
│  └───────┼─────────────┼─────────────────┼─────────────┘       │
│          │             │                  │                      │
│  ┌───────┴─────────────┴──────────────────┴─────────────┐       │
│  │               DATA NETWORK (10.0.3.0/24)               │       │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐  │       │
│  │  │PostgreSQL│  │  Redis   │  │  Object Storage  │  │       │
│  │  │ Cluster  │  │ Cluster  │  │  (MinIO/S3)      │  │       │
│  │  └──────────┘  └──────────┘  └──────────────────┘  │       │
│  └──────────────────────────────────────────────────────┘       │
│                                                                  │
│  ┌──────────────────────────────────────────────────────┐       │
│  │            MANAGEMENT NETWORK (10.0.99.0/24)           │       │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐  │       │
│  │  │ Bastion  │  │Monitoring│  │  Log Aggregation │  │       │
│  │  │ Host     │  │ (Grafana)│  │  (Loki/ELK)      │  │       │
│  │  └──────────┘  └──────────┘  └──────────────────┘  │       │
│  └──────────────────────────────────────────────────────┘       │
└──────────────────────────────────────────────────────────────────┘
```

### 5.2 Firewall Rules

#### Ingress Rules (DMZ Network)

| Rule # | Source | Destination | Port | Protocol | Purpose |
|--------|--------|-------------|------|----------|---------|
| 1 | 0.0.0.0/0 | WAF/LB | 443 | TCP | HTTPS ingress |
| 2 | 0.0.0.0/0 | WAF/LB | 80 | TCP | HTTP → HTTPS redirect |
| 3 | Authorized CIDRs | Bastion | 22 | TCP | SSH management |
| 4 | Authorized CIDRs | API Gateway | 8443 | TCP | Admin API (mTLS) |

#### Inter-Network Rules

| Rule # | Source Network | Destination Network | Port | Protocol | Purpose |
|--------|---------------|-------------------|------|----------|---------|
| 5 | DMZ | Application | 443, 8443 | TCP | API traffic |
| 6 | DMZ | Application | 9090 | TCP | gRPC tunnels |
| 7 | Application | Data | 5432 | TCP | PostgreSQL |
| 8 | Application | Data | 6379 | TCP | Redis |
| 9 | Application | Data | 9000 | TCP | MinIO S3 |
| 10 | Application | Application | 8443 | TCP | Inter-service mTLS |
| 11 | Application | Management | 3100 | TCP | Loki log push |
| 12 | Application | Management | 9091 | TCP | Prometheus metrics |
| 13 | Management | Application | 443, 9090 | TCP | Monitoring & management |

#### Egress Rules (Outbound)

| Rule # | Source | Destination | Port | Protocol | Purpose |
|--------|--------|-------------|------|----------|---------|
| 14 | Application | Vault Cluster | 8200 | TCP | Secrets retrieval |
| 15 | Application | SPIRE Server | 8081 | TCP | Certificate issuance |
| 16 | Application | External SMTP | 587 | TCP | Email alerts |
| 17 | Application | OIDC Provider | 443 | TCP | OAuth2 token validation |
| 18 | Application | External APM | 443 | TCP | APM data export |

### 5.3 IP Whitelisting

| Service | Whitelist Scope | Management |
|---------|----------------|------------|
| Admin API | Specific admin workstation CIDRs | Updated via IaC |
| Database | Application subnet only | Static, never changes |
| Bastion Host | Corporate VPN exit IPs | Synced from IdP |
| Webhook Sources | Partner IP ranges | Managed via Admin API |
| CI/CD Systems | CI/CD runner CIDRs | Updated via IaC |

### 5.4 DDoS Protection

- **Layer 3/4:** Cloud provider DDoS protection (AWS Shield / GCP Cloud Armor)
- **Layer 7:** WAF with rate limiting, bot detection
- **Rate Limiting:**
  - API Gateway: 100 req/s per IP (burst: 200)
  - Authentication endpoints: 5 req/s per IP
  - Tunnel connections: 10 new connections/s per IP
  - Agent registration: 1 per minute per IP

### 5.5 Network Policies (Kubernetes)

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: ncc-server-policy
  namespace: narad-prod
spec:
  podSelector:
    matchLabels:
      app: ncc-server
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: narad-dmz
    ports:
    - port: 8443
      protocol: TCP
    - port: 9090
      protocol: TCP
  - from:
    - podSelector:
        matchLabels:
          app: ssoc-server
    ports:
    - port: 8443
      protocol: TCP
  egress:
  - to:
    - podSelector:
        matchLabels:
          app: postgres
    ports:
    - port: 5432
      protocol: TCP
  - to:
    - namespaceSelector:
        matchLabels:
          name: vault
    ports:
    - port: 8200
      protocol: TCP
```

---

## 6. Encryption Standards

### 6.1 Encryption at Rest

| Data Store | Encryption Mechanism | Key Management |
|------------|---------------------|----------------|
| PostgreSQL | AES-256-GCM (Tablespace encryption) | Vault Transit + File system LUKS |
| Redis | TLS for data-in-flight; AOF file encryption | Vault + LUKS |
| Object Storage (MinIO/S3) | SSE-S3 (AES-256); optional SSE-C | AWS KMS / Vault |
| Agent Configs | AES-256-GCM (per-agent key) | Vault KV v2 |
| Secrets (at rest in Vault) | AES-256-GCM with HMAC-SHA256 | Vault auto-unseal (HSM/KMS) |
| Backups | AES-256-GCM (encrypted before storage) | Vault Transit |
| Logs | AES-256-GCM (Loki/ELK storage encryption) | Vault + KMS |

### 6.2 Encryption in Transit

| Communication Path | Protocol | Minimum Version | Cipher Suites |
|-------------------|----------|-----------------|---------------|
| Client → API Gateway | TLS | 1.3 | Per Mozilla Modern |
| API Gateway → Services | mTLS | 1.3 | Per Mozilla Modern |
| Service → Service (mesh) | mTLS | 1.3 | Per Mozilla Modern |
| Agent → Tunnel | mTLS | 1.3 | Per Mozilla Modern |
| Agent → NCC | mTLS | 1.3 | Per Mozilla Modern |
| Service → Database | mTLS | 1.3 | Per Mozilla Modern |
| Service → Redis | TLS | 1.3 | Per Mozilla Modern |
| Service → Vault | TLS | 1.3 | Per Mozilla Modern |
| Service → Kafka | mTLS | 1.3 | Per Mozilla Modern |

### 6.3 TLS Configuration Standard

```nginx
# Mozilla Modern Compatibility (NCC Server TLS Configuration)
ssl_protocols TLSv1.3;
ssl_ciphers TLS_AES_256_GCM_SHA384:TLS_CHACHA20_POLY1305_SHA256:TLS_AES_128_GCM_SHA256;
ssl_prefer_server_ciphers off;
ssl_ecdh_curve X25519:secp384r1:secp256r1;
ssl_session_tickets off;
ssl_stapling on;
ssl_stapling_verify on;

# OCSP Must-Staple
ssl_trusted_certificate /etc/ssl/certs/ca-bundle.pem;

# Certificate transparency
ssl_ct on;
ssl_ct_static_scts /etc/ssl/scts/;
```

### 6.4 Key Lengths and Algorithms

| Algorithm | Key Size | Usage | Status |
|-----------|----------|-------|--------|
| ECDSA | P-256 | Agent/Service certificates | Recommended |
| ECDSA | P-384 | Server certificates | Recommended |
| RSA | 2048-bit | Legacy/JWT signing (RS256) | Acceptable, migrating to ES256 |
| RSA | 4096-bit | Root CA certificates | Required for root CAs |
| Ed25519 | 256-bit | API keys, internal signing | Recommended |
| AES-256-GCM | 256-bit | Symmetric encryption at rest | Required |
| SHA-2 | 256/384-bit | Certificate signatures, HMAC | Required |
| SHA-3 | 512-bit | Future use, high-security contexts | Available |

### 6.5 Prohibited Algorithms

The following algorithms and protocols are explicitly **prohibited**:

- TLS 1.2 and below
- SSLv3 and below
- RC4, 3DES, DES
- MD5, SHA-1
- RSA with key size < 2048 bits
- DSA keys
- Anonymous Diffie-Hellman
- NULL cipher suites
- EXPORT cipher suites
- CBC-mode ciphers in TLS

---

## 7. Certificate Management

### 7.1 Certificate Hierarchy

```
                    ┌──────────────────────┐
                    │   Narad Root CA       │
                    │   (Offline, RSA 4096)  │
                    │   Validity: 10 years   │
                    └───────────┬────────────┘
                                │
                    ┌───────────┴────────────┐
                    │   Narad Intermediate CA │
                    │   (Online, ECDSA P-384) │
                    │   Validity: 5 years     │
                    └───────────┬────────────┘
                                │
             ┌──────────────────┼──────────────────┐
             │                  │                  │
    ┌────────┴────────┐ ┌──────┴───────┐ ┌────────┴────────┐
    │  Server CA      │ │  Agent CA    │ │  Client CA      │
    │  (ECC P-384)    │ │  (ECC P-256) │ │  (ECC P-256)    │
    │  Val: 1 year    │ │  Val: 7 days │ │  Val: 30 days   │
    └────────┬────────┘ └──────┬───────┘ └────────┬────────┘
             │                  │                  │
    ┌────────┴────────┐ ┌──────┴───────┐ ┌────────┴────────┐
    │  Server Certs   │ │ Agent Certs  │ │  User/Client    │
    │  (ncc.narad.io) │ │ (SVIDs)      │ │  Certificates   │
    └─────────────────┘ └──────────────┘ └─────────────────┘
```

### 7.2 Certificate Lifecycle

For complete certificate management procedures, see [CertificateManagement.md](CertificateManagement.md).

### 7.3 SPIRE Integration

SPIRE manages the agent and service certificate lifecycle automatically:

- **SVID TTL:** 1 hour (default), configurable per workload
- **Rotation Window:** Certificates rotated when TTL < 50% remaining
- **Trust Bundle:** Updated every 5 minutes
- **Federation:** SPIRE federation configured for cross-cluster identity

---

## 8. Secrets Management

### 8.1 HashiCorp Vault Architecture

```
┌──────────────────────────────────────────────────┐
│              VAULT CLUSTER (HA)                   │
│                                                   │
│  ┌──────────────┐  ┌──────────────┐               │
│  │ Vault Node 1 │  │ Vault Node 2 │               │
│  │  (Active)    │  │  (Standby)   │               │
│  └──────┬───────┘  └──────┬───────┘               │
│         │                 │                        │
│         └────────┬────────┘                        │
│                  │                                 │
│         ┌────────┴────────┐                        │
│         │  Integrated     │                        │
│         │  Storage (Raft) │                        │
│         └────────┬────────┘                        │
│                  │                                 │
│         ┌────────┴────────┐                        │
│         │  Auto-Unseal    │                        │
│         │  (HSM / KMS)    │                        │
│         └─────────────────┘                        │
└──────────────────────────────────────────────────┘
```

### 8.2 Secrets Engines

| Engine | Purpose | Mount Path |
|--------|---------|------------|
| KV v2 | Static secrets (API keys, configs) | `secret/` |
| PKI | Certificate issuance and management | `pki/` |
| Transit | Encryption-as-a-Service | `transit/` |
| Database | Dynamic database credentials | `database/` |
| AWS/GCP | Cloud provider credential rotation | `cloud/` |
| Kubernetes | K8s service account token generation | `kubernetes/` |

### 8.3 Secret Access Policies

```hcl
# Vault Policy: ncc-server
path "secret/data/narad/prod/ncc/*" {
  capabilities = ["read", "list"]
}

path "secret/data/narad/prod/ncc/database" {
  capabilities = ["read"]
}

path "database/creds/ncc-readonly" {
  capabilities = ["read"]
}

path "transit/encrypt/narad-data-key" {
  capabilities = ["update"]
}

path "transit/decrypt/narad-data-key" {
  capabilities = ["update"]
}
```

### 8.4 Dynamic Secrets

**Database Credentials:**

```yaml
# Vault Database Configuration
vault write database/config/postgres-narad \
  plugin_name=postgresql-database-plugin \
  allowed_roles="ncc-readonly,ncc-readwrite" \
  connection_url="postgresql://{{username}}:{{password}}@postgres.narad.svc:5432/narad" \
  username="vault-admin" \
  password="<admin-password>"

vault write database/roles/ncc-readonly \
  db_name=postgres-narad \
  creation_statements="CREATE USER \"{{name}}\" WITH PASSWORD '{{password}}' VALID UNTIL '{{expiration}}';
                       GRANT SELECT ON ALL TABLES IN SCHEMA public TO \"{{name}}\";" \
  default_ttl="1h" \
  max_ttl="24h"
```

**Rotation Policy:**

| Secret Type | TTL | Max TTL | Auto-Rotation |
|------------|-----|---------|---------------|
| DB Credentials | 1 hour | 24 hours | Yes (Vault) |
| Cloud IAM Keys | 7 days | 30 days | Yes (Vault) |
| API Keys | 90 days | 365 days | Manual + notification |
| Encryption Keys | 30 days | 90 days | Yes (Vault Transit) |
| Agent Bootstrap Tokens | 1 hour | 4 hours | N/A (one-time use) |

### 8.5 Secret Injection

Secrets are injected into workloads via:

1. **Vault Agent Sidecar:** Injects secrets into a shared memory volume
2. **Vault CSI Provider:** Mounts secrets as Kubernetes secrets
3. **Envconsul / Consul Template:** Renders secrets into configuration files
4. **SDK Integration:** Direct Vault API calls for applications with Vault SDK

**Prohibition:** Secrets must **never** be stored in:
- Environment variables (plaintext)
- Git repositories
- Container images
- CI/CD pipeline definitions
- Configuration files in plaintext

---

## 9. Audit Logging

### 9.1 Audit Events

All security-relevant events are logged with the following structure:

```json
{
  "event_id": "aud-9f8e7d6c-5b4a-3c2d-1e0f-abcdef123456",
  "timestamp": "2026-07-17T10:30:45.123Z",
  "event_type": "authentication.success",
  "severity": "INFO",
  "principal": {
    "id": "user-12345",
    "type": "human",
    "email": "operator@narad.io",
    "roles": ["Operator"]
  },
  "action": "login",
  "resource": {
    "type": "ncc",
    "id": "ncc-primary",
    "environment": "production"
  },
  "request": {
    "method": "POST",
    "path": "/api/v1/auth/login",
    "source_ip": "10.0.0.50",
    "user_agent": "NaradCLI/2.1.0"
  },
  "result": "success",
  "metadata": {
    "mfa_used": true,
    "session_id": "sess-abc123",
    "auth_method": "oidc"
  },
  "trace_id": "trace-78910"
}
```

### 9.2 Audit Event Categories

| Category | Events | Retention |
|----------|--------|-----------|
| **Authentication** | Login, logout, MFA, token refresh, failed attempts | 7 years |
| **Authorization** | Permission checks, role changes, policy changes | 7 years |
| **Resource Management** | CRUD on agents, tunnels, services, configs | 7 years |
| **Secrets** | Secret access, rotation, creation, deletion | 7 years |
| **Certificates** | Issue, renew, revoke, CSR | 7 years |
| **Network** | Connection events, tunnel status, firewall changes | 3 years |
| **Administrative** | User management, break-glass, system config | 7 years |
| **Data Access** | Database queries (sensitive tables), data exports | 7 years |

### 9.3 Log Integrity

- **Append-Only Storage:** Logs written to immutable storage (S3 Object Lock / WORM)
- **HMAC Chaining:** Each log entry includes HMAC of previous entry
- **Periodic Merkle Tree Proof:** Every hour, a Merkle tree root is published to a public blockchain or external witness
- **Tamper Detection:** Automated verification of log chain integrity every 15 minutes

### 9.4 Audit Log Pipeline

```
Application → Structured Log → Log Shipper (Fluentd)
                                       │
                                       ▼
                               Kafka (Audit Topic)
                                       │
                          ┌────────────┼────────────┐
                          │            │            │
                          ▼            ▼            ▼
                      Loki/ELK    Cold Storage   SIEM (Splunk)
                    (Hot queries)  (S3 Glacier)  (Alerting)
```

---

## 10. Security Monitoring

### 10.1 Monitoring Architecture

```
┌──────────────────────────────────────────────────────────┐
│                   SECURITY MONITORING                     │
│                                                           │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐               │
│  │ Metrics  │  │   Logs   │  │  Traces  │               │
│  │(Prometheu│  │  (Loki)  │  │ (Jaeger) │               │
│  │    s)    │  │          │  │         │               │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘               │
│       └──────────────┼─────────────┘                      │
│                      │                                    │
│              ┌───────┴────────┐                           │
│              │    Grafana     │                           │
│              │  Dashboards    │                           │
│              └───────┬────────┘                           │
│                      │                                    │
│              ┌───────┴────────┐                           │
│              │ Alert Manager  │                           │
│              │   (PagerDuty,  │                           │
│              │    Slack,      │                           │
│              │    Email)      │                           │
│              └────────────────┘                           │
└──────────────────────────────────────────────────────────┘
```

### 10.2 Security Metrics

| Metric Category | Specific Metrics | Alert Threshold |
|----------------|------------------|-----------------|
| **Authentication** | Failed login rate, MFA bypass attempts, token replay | >10 failed/min per IP |
| **Authorization** | Denied access rate, privilege escalation attempts | >50 denies/min per user |
| **Certificate** | Expiring certs, invalid certs presented, unknown CA | Cert < 7 days to expiry |
| **Network** | SYN flood, connection spikes, unusual ports | >10K new conn/min |
| **API** | 4xx/5xx rate, abnormal request patterns, rate limit hits | 5xx rate > 5% |
| **Data** | Unusual query patterns, large data exports, bulk reads | Query > 10K rows |
| **Agent** | Agent disconnects, heartbeat failures, agent impersonation | >10% agents disconnected |

### 10.3 SIEM Integration

- **Platform:** Splunk / Elastic Security
- **Log Sources:** All application logs, infrastructure logs, cloud audit logs
- **Correlation Rules:**
  1. Multiple failed logins → successful login within 5 minutes (brute force)
  2. New API key created → used from new IP within 1 hour
  3. Break-glass token usage → any subsequent action
  4. RBAC modification → followed by sensitive data access within 10 minutes
  5. Agent certificate issued for new agent → tunnel to production service within 30 minutes

### 10.4 Threat Detection Rules

| Rule ID | Name | Description | Severity |
|---------|------|-------------|----------|
| THR-001 | Credential Stuffing | High rate of failed logins from same IP | HIGH |
| THR-002 | Privilege Escalation | User performing action outside assigned role | CRITICAL |
| THR-003 | Anomalous Agent | Agent connecting from new geo-location | MEDIUM |
| THR-004 | Data Exfiltration | Unusual data volume leaving the system | CRITICAL |
| THR-005 | Certificate Misuse | Certificate being used from unexpected service | HIGH |
| THR-006 | API Abuse | Rapid API calls to sensitive endpoints | HIGH |
| THR-007 | Configuration Tampering | Unauthorized config changes | CRITICAL |
| THR-008 | Secret Leak | Secret found in logs or error messages | CRITICAL |

---

## 11. Incident Response

### 11.1 Incident Severity Levels

| Severity | Definition | Response Time | Notification |
|----------|-----------|---------------|--------------|
| **SEV1 - Critical** | System down, data breach, active attack | 15 minutes | CTO, Security Lead, On-Call (all) |
| **SEV2 - High** | Major feature broken, potential breach | 30 minutes | Security Lead, On-Call |
| **SEV3 - Medium** | Degraded performance, minor security alert | 2 hours | On-Call Team |
| **SEV4 - Low** | Cosmetic issue, informational alert | Next business day | Queue for review |

### 11.2 Incident Response Lifecycle

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│Detection │───►│  Triage  │───►│Containmen│───►│Eradicatio│───►│Recovery  │
│          │    │          │    │    t     │    │    n     │    │          │
└──────────┘    └──────────┘    └──────────┘    └──────────┘    └──────────┘
                                                                      │
                                                                      ▼
                                                               ┌──────────┐
                                                               │  Post-   │
                                                               │ Incident │
                                                               │  Review  │
                                                               └──────────┘
```

### 11.3 Key Response Procedures

#### SEV1 - Data Breach

1. **Declare incident** – On-call engineer declares SEV1 via PagerDuty
2. **Assemble response team** – Security Lead + relevant SMEs in war room (15 min)
3. **Contain the breach** – Isolate affected components, revoke compromised credentials
4. **Preserve evidence** – Snapshot affected systems, capture logs, network captures
5. **Assess scope** – Determine data accessed, systems affected, attack vector
6. **Notify stakeholders** – Legal, Compliance, Executive team (per data breach policy)
7. **Eradicate** – Patch vulnerability, rebuild affected systems
8. **Recover** – Restore from clean backups, rotate all secrets
9. **Post-incident review** – Within 48 hours; publish post-mortem

#### SEV1 - Active Attack

1. **Declare incident** – On-call engineer declares SEV1
2. **Activate DDoS mitigation** – Enable scrubbing center (if DDoS)
3. **Block attacker IPs** – Update WAF/firewall rules
4. **Isolate affected segment** – Quarantine compromised network segment
5. **Revoke compromised credentials** – Rotate all potentially affected secrets
6. **Engage cloud provider** – Contact AWS/GCP support for assistance
7. **Forensic capture** – Full network and system state capture
8. **Recovery and hardening** – Rebuild, patch, harden, redeploy
9. **Post-incident review**

### 11.4 Communication Templates

**Internal SEV1 Notification:**
```
SEV1 INCIDENT: [Brief Description]
Time Detected: [UTC Timestamp]
Impact: [What is affected]
Incident Commander: [Name]
War Room: [Meeting Link / Phone Bridge]
Status Page: [Link]
All engineering team members: Please acknowledge receipt.
```

**Customer-Facing Status Update:**
```
We are investigating [issue description]. 
Impact: [Services/users affected]
Next update: [Time, usually +30 minutes]
```

### 11.5 Incident Response Team

| Role | Responsibility | Primary | Secondary |
|------|---------------|---------|-----------|
| Incident Commander | Overall coordination | Security Lead | DevOps Lead |
| Technical Lead | Root cause analysis | Senior Engineer | Senior Engineer |
| Communications Lead | Stakeholder updates | Product Manager | Engineering Manager |
| Legal/Compliance | Regulatory reporting | CLO | Compliance Officer |

### 11.6 Post-Incident Review Template

```markdown
## Post-Incident Review: INC-[YYYY]-[NNN]

**Date:** [Date]
**Severity:** [SEV1/SEV2/SEV3/SEV4]
**Duration:** [Start] – [End] (Total: X hours Y minutes)

### Timeline (UTC)
| Time | Event |
|------|-------|
| HH:MM | Incident detected |
| HH:MM | SEV declared |
| HH:MM | War room assembled |
| HH:MM | Root cause identified |
| HH:MM | Fix implemented |
| HH:MM | Service restored |
| HH:MM | Post-incident declared |

### Root Cause
[Detailed description of root cause]

### Impact
- [Users/services affected]
- [Data exposed, if any]
- [Financial impact, if any]

### What Went Well
- [Items that worked well]

### What Went Wrong
- [Items that need improvement]

### Action Items
| # | Action | Owner | Due Date |
|---|--------|-------|----------|
| 1 | [Action] | [Name] | [Date] |
```

---

## 12. Compliance Mappings

### 12.1 SOC 2 Control Mapping

| SOC 2 Trust Service Criteria | Narad Control | Reference |
|------------------------------|---------------|-----------|
| **CC1.1** – COSO Principle 1 | Board-approved security charter; security team charter | §1 |
| **CC3.1** – COSO Principle 7 | Risk assessment process; threat model review quarterly | §14 |
| **CC5.1** – COSO Principle 10 | Vulnerability scanning; penetration testing schedule | §10.4 |
| **CC5.2** – COSO Principle 11 | Access control policies; RBAC implementation | §4 |
| **CC6.1** – Logical & Physical Access | mTLS, JWT, API Keys; multi-factor auth | §3 |
| **CC6.2** – User Access Provisioning | Role assignment workflow; access review quarterly | §4 |
| **CC6.3** – Access Removal | Deprovisioning within 24 hours of termination | §4 |
| **CC6.6** – External Communication | WAF, DDoS protection, external API auth | §5 |
| **CC6.7** – Data Transmission | TLS 1.3 everywhere; mTLS internally | §6 |
| **CC7.1** – Monitoring Activities | Security monitoring stack; SIEM integration | §10 |
| **CC7.2** – Anomaly Detection | ML-based anomaly detection; correlation rules | §10.3 |
| **CC7.3** – Incident Response | Documented IR plan; quarterly drills | §11 |
| **CC8.1** – Change Management | CI/CD pipeline with security gates; peer review | SDLC docs |
| **A1.1** – Availability – Capacity | Auto-scaling; load testing; capacity planning | HLD |
| **C1.1** – Confidentiality | Encryption at rest and in transit; data classification | §6 |

### 12.2 ISO 27001 Control Mapping

| ISO 27001 Annex A Control | Narad Implementation |
|---------------------------|---------------------|
| **A.5.1** – Policies for InfoSec | Security architecture document (this document) |
| **A.6.1** – Organization of InfoSec | Security team charter; roles and responsibilities |
| **A.6.2** – Mobile & Teleworking | VPN requirement; endpoint compliance checks |
| **A.8.1** – Asset Management | CMDB integration; asset inventory automated |
| **A.8.2** – Information Classification | Data classification labels (Public, Internal, Confidential, Restricted) |
| **A.8.3** – Media Handling | Secure deletion; encrypted backups; retention policies |
| **A.9.1** – Access Control Requirements | RBAC; zero trust; just-in-time access |
| **A.9.2** – User Access Management | Role assignment workflow; access certification |
| **A.9.3** – User Responsibilities | Acceptable use policy; security awareness training |
| **A.9.4** – System & Application Access | MFA; secure logon procedures; session timeout |
| **A.10** – Cryptography | TLS 1.3; AES-256; key management via Vault |
| **A.11** – Physical Security | Cloud provider physical security; office access controls |
| **A.12.1** – Operational Procedures | Runbooks; change management; capacity management |
| **A.12.2** – Malware Protection | Container scanning; endpoint detection; WAF |
| **A.12.3** – Backup | Encrypted daily backups; cross-region replication |
| **A.12.4** – Logging & Monitoring | Centralized logging; real-time alerting |
| **A.12.5** – Software Control | SBOM; dependency scanning; secure SDLC |
| **A.12.6** – Vulnerability Management | Weekly scanning; critical patch within 24h |
| **A.12.7** – Audit Considerations | Audit log integrity; non-repudiation |
| **A.13** – Communications Security | Network segmentation; mTLS; firewall rules |
| **A.14** – System Acquisition | Security requirements in procurement; third-party risk |
| **A.15** – Supplier Relationships | Vendor security assessment; SLA monitoring |
| **A.16** – Incident Management | Incident response plan; post-incident review |
| **A.17** – Business Continuity | DR plan; RPO 15 min, RTO 4 hours |
| **A.18** – Compliance | Regulatory mapping; periodic compliance audit |

### 12.3 SEBI Compliance (Algo Trading)

For Algo IQ-specific compliance mapping, see [ComplianceDocumentation.md](../21_AlgoIQ_Ecosystem/ComplianceDocumentation.md).

---

## 13. Security Hardening Guide

### 13.1 Operating System Hardening

| Control | Requirement | Verification |
|---------|-------------|--------------|
| Minimal Packages | Base image only; no dev tools | `dpkg -l` / `rpm -qa` |
| Non-Root User | All processes run as non-root (UID >= 1000) | `ps aux` |
| Read-Only Root FS | Container root filesystem read-only | `mount \| grep ' / '` |
| No Privilege Escalation | `no_new_privs` flag set; drop ALL capabilities | `cat /proc/1/status \| grep NoNewPrivs` |
| Seccomp Profile | Custom seccomp profile; block dangerous syscalls | `cat /proc/1/status \| grep Seccomp` |
| AppArmor/SELinux | Mandatory access control profile applied | `aa-status` / `getenforce` |
| Kernel Hardening | `kernel.kptr_restrict=2`, `kernel.dmesg_restrict=1` | `sysctl -a` |
| Core Dumps | Disabled (`* hard core 0`) | `ulimit -c` |

### 13.2 Container Hardening

```dockerfile
# Example hardened Dockerfile for NCC Server
FROM alpine:3.19

# Create non-root user
RUN addgroup -g 1000 narad && \
    adduser -u 1000 -G narad -s /sbin/nologin -D narad

# Copy binary with minimal permissions
COPY --chown=narad:narad ncc-server /app/ncc-server
RUN chmod 500 /app/ncc-server

# Switch to non-root
USER narad:narad

# Drop all capabilities
# Configured via K8s securityContext, not Dockerfile

EXPOSE 8443 9090

ENTRYPOINT ["/app/ncc-server"]
```

**Kubernetes Security Context:**

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 1000
  runAsGroup: 1000
  fsGroup: 1000
  readOnlyRootFilesystem: true
  allowPrivilegeEscalation: false
  capabilities:
    drop:
    - ALL
  seccompProfile:
    type: RuntimeDefault
```

### 13.3 Application Hardening

| Control | Implementation |
|---------|---------------|
| HTTP Security Headers | Strict-Transport-Security, Content-Security-Policy, X-Content-Type-Options, X-Frame-Options, Referrer-Policy |
| Input Validation | All inputs validated server-side; reject unexpected fields |
| Output Encoding | Context-aware output encoding to prevent XSS |
| SQL Injection | Parameterized queries only; ORM with prepared statements |
| CSRF Protection | Double-submit cookie pattern; SameSite=Strict cookies |
| Rate Limiting | Per-endpoint, per-user, per-IP rate limiting |
| Dependency Scanning | OWASP Dependency-Check; Snyk; GitHub Dependabot |
| Error Handling | Generic error messages to clients; detailed errors logged server-side |
| Session Management | Secure, HttpOnly, SameSite=Strict cookies; 15-minute idle timeout |

### 13.4 API Security Hardening

```yaml
# API Gateway Configuration
security:
  cors:
    allowed_origins: ["https://narad.io", "https://admin.narad.io"]
    allowed_methods: ["GET", "POST", "PUT", "DELETE"]
    allowed_headers: ["Authorization", "Content-Type", "X-Request-ID"]
    max_age: 3600

  rate_limiting:
    default:
      requests_per_second: 100
      burst: 200
    auth:
      requests_per_second: 5
      burst: 10
    admin:
      requests_per_second: 20
      burst: 40

  headers:
    strict_transport_security: "max-age=31536000; includeSubDomains; preload"
    content_security_policy: "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'"
    x_content_type_options: "nosniff"
    x_frame_options: "DENY"
    referrer_policy: "strict-origin-when-cross-origin"
    permissions_policy: "camera=(), microphone=(), geolocation=()"

  request_validation:
    max_body_size: 10485760  # 10 MB
    allowed_content_types: ["application/json", "application/protobuf"]
    validate_schema: true
    strip_unknown_fields: true

  authentication:
    jwt:
      issuer: "https://auth.narad.io"
      algorithms: ["ES256", "RS256"]
      audience: "narad-api"
      clock_skew_seconds: 30
    api_key:
      header_name: "X-API-Key"
      hash_algorithm: "sha256"
    mtls:
      verify_client_cert: true
      trusted_ca_file: "/etc/ssl/certs/narad-ca.pem"
```

### 13.5 Database Hardening

```sql
-- PostgreSQL Hardening Configuration
-- Connection and Authentication
ALTER SYSTEM SET listen_addresses = '10.0.3.0/24';  -- Only internal network
ALTER SYSTEM SET port = 5432;
ALTER SYSTEM SET max_connections = 200;
ALTER SYSTEM SET ssl = on;
ALTER SYSTEM SET ssl_ciphers = 'HIGH:!aNULL:!eNULL:!MD5';
ALTER SYSTEM SET ssl_min_protocol_version = 'TLSv1.3';
ALTER SYSTEM SET password_encryption = 'scram-sha-256';

-- Authentication Rules
-- pg_hba.conf:
-- hostssl narad_prod narad_app 10.0.2.0/24 scram-sha-256
-- hostssl narad_prod narad_admin 10.0.99.0/24 scram-sha-256 clientcert=verify-full

-- Audit Logging
ALTER SYSTEM SET log_connections = on;
ALTER SYSTEM SET log_disconnections = on;
ALTER SYSTEM SET log_statement = 'ddl';
ALTER SYSTEM SET log_duration = on;
ALTER SYSTEM SET log_line_prefix = '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h ';
ALTER SYSTEM SET pgaudit.log = 'write,ddl,role,function';
ALTER SYSTEM SET pgaudit.log_catalog = on;
ALTER SYSTEM SET pgaudit.log_level = 'log';

-- Security Best Practices
ALTER SYSTEM SET data_checksums = on;
ALTER SYSTEM SET row_security = on;
ALTER SYSTEM SET tcp_keepalives_idle = 60;
ALTER SYSTEM SET tcp_keepalives_interval = 10;
ALTER SYSTEM SET tcp_keepalives_count = 5;
ALTER SYSTEM SET statement_timeout = 30000;  -- 30 seconds
ALTER SYSTEM SET idle_in_transaction_session_timeout = 60000;  -- 60 seconds
```

### 13.6 Redis Hardening

```bash
# Redis Security Configuration
# /etc/redis/redis.conf

# Network
bind 10.0.3.0/24
port 6379
# Renamed for security - disable dangerous commands
rename-command FLUSHDB ""
rename-command FLUSHALL ""
rename-command DEBUG ""
rename-command CONFIG "CONFIG_narad_internal"
rename-command SHUTDOWN "SHUTDOWN_narad_internal"

# Auth
requirepass ${REDIS_PASSWORD}  # From Vault
# or
aclfile /etc/redis/users.acl

# TLS
tls-port 6380
tls-cert-file /etc/redis/tls/redis.crt
tls-key-file /etc/redis/tls/redis.key
tls-ca-cert-file /etc/redis/tls/ca.crt
tls-auth-clients yes
tls-protocols "TLSv1.3"
tls-ciphers "TLS_AES_256_GCM_SHA384:TLS_CHACHA20_POLY1305_SHA256"
```

---

## 14. Threat Model

### 14.1 Threat Modeling Methodology

Narad uses the **STRIDE** methodology for threat modeling:
- **S**poofing – Impersonating a user, service, or agent
- **T**ampering – Modifying data in transit or at rest
- **R**epudiation – Performing actions without traceability
- **I**nformation Disclosure – Leaking sensitive data
- **D**enial of Service – Disrupting service availability
- **E**levation of Privilege – Gaining unauthorized access

### 14.2 Top Threats and Mitigations

| # | Threat | STRIDE | Severity | Likelihood | Risk | Mitigation |
|---|--------|--------|----------|------------|------|------------|
| 1 | **Agent Impersonation** – Attacker registers a rogue agent to intercept traffic | Spoofing | Critical | Low | Medium | SPIRE node attestation; bootstrap token single-use; agent fingerprint validation; behavioral monitoring |
| 2 | **Credential Theft** – Stolen JWT/API key used for unauthorized access | Spoofing | Critical | Medium | High | Short-lived tokens (15min JWT); MFA required; IP binding; rate limiting; anomaly detection |
| 3 | **Man-in-the-Middle** – Interception of service-to-service communication | Tampering + Info Disclosure | Critical | Low | Medium | mTLS everywhere; certificate pinning; SPIRE SVID rotation every 1 hour |
| 4 | **Privilege Escalation** – User exploits flaw to gain Admin access | Elevation | Critical | Low | Low | OPA policy enforcement; regular pen-testing; code review; RBAC separation |
| 5 | **Data Exfiltration** – Malicious insider or compromised component exfiltrates data | Info Disclosure | High | Low | Medium | Data loss prevention (DLP); audit logging; data access monitoring; encryption at rest |
| 6 | **DoS Attack** – Overwhelming the system with requests | DoS | High | Medium | Medium | Rate limiting; WAF; auto-scaling; DDoS mitigation; resource quotas |
| 7 | **Supply Chain Attack** – Compromised dependency introduces backdoor | Tampering | High | Medium | Medium | SBOM; dependency scanning; signed artifacts; provenance verification; reproducible builds |
| 8 | **Certificate Compromise** – CA or signing key is compromised | Spoofing | Critical | Very Low | Low | Offline root CA; HSM for CA keys; short-lived leaf certs; rapid revocation |
| 9 | **Insider Threat** – Authorized user abuses access for malicious purpose | Multiple | High | Low | Medium | Least privilege; 4-eyes principle; audit logging; behavioral analytics; access review |
| 10 | **Configuration Drift** – Security controls weaken over time due to manual changes | Multiple | Medium | Medium | Medium | IaC (Terraform); GitOps; policy-as-code (OPA); automated compliance checks |
| 11 | **Vault Compromise** – Attacker gains access to Vault and all secrets | Info Disclosure | Critical | Very Low | Low | Auto-unseal with HSM; audit logging; network isolation; break-glass access revocation |
| 12 | **API Injection** – SQL/NoSQL/command injection via API | Tampering | High | Medium | Medium | Input validation; parameterized queries; WAF rules; regular SAST/DAST scanning |
| 13 | **Sidecar Escape** – Compromised service mesh sidecar accesses other pods | Elevation | Medium | Low | Low | Network policies; seccomp profiles; non-root containers; minimal sidecar permissions |
| 14 | **Log Tampering** – Attacker modifies or deletes audit logs | Repudiation | High | Low | Low | Immutable log storage; HMAC chaining; Merkle proofs; write-once storage |
| 15 | **Token Replay** – Attacker captures and replays valid authentication tokens | Spoofing | Medium | Medium | Medium | JWT jti tracking; short TTL; mTLS binding; replay detection cache |

### 14.3 Attack Surface Analysis

| Attack Surface | Entry Points | Protections |
|---------------|--------------|-------------|
| **Public API** | HTTPS endpoints on api.narad.io | WAF, rate limiting, input validation, DDoS protection |
| **Admin API** | HTTPS + mTLS on admin.narad.io | IP whitelist, mTLS, MFA, JIT access |
| **Agent Endpoints** | gRPC tunnels from agents to NCC | mTLS, SPIRE attestation, bootstrap token |
| **Tunnel Gateway** | gRPC/mTLS from external networks | mTLS, rate limiting, DDoS, behavioral monitoring |
| **SSOC Portal** | HTTPS on ssoc.narad.io | OIDC/OAuth2, MFA, session management |
| **Webhook Receiver** | HTTPS on webhooks.narad.io | API key auth, IP whitelist, signature verification |
| **Database** | Internal network only | Network isolation, mTLS, dynamic credentials |
| **Vault** | Internal network only | Network isolation, mTLS, HSM auto-unseal |
| **Bastion Host** | SSH on management network | SSH key-only, IP whitelist, session recording |
| **Kubernetes API** | Internal network only | RBAC, OIDC, admission controllers |

### 14.4 Threat Model Review Cadence

| Activity | Frequency | Owner |
|----------|-----------|-------|
| Full threat model review | Quarterly | Security Lead |
| Attack surface update | Per major release | Security Engineer |
| Threat intelligence integration | Monthly | SOC Team |
| Penetration testing | Biannually (external firm) | Security Lead |
| Vulnerability assessment | Weekly automated | DevSecOps |
| Red team exercise | Annually | External firm |

---

## Appendix A: Security Configuration Checklist

### Pre-Deployment Security Checklist

- [ ] All secrets stored in Vault; none in config files
- [ ] TLS 1.3 configured on all endpoints
- [ ] mTLS enforced for all internal service communication
- [ ] SPIRE federation configured (multi-cluster)
- [ ] OPA policies deployed and tested
- [ ] RBAC roles and bindings configured
- [ ] WAF rules deployed and tested
- [ ] Network policies applied (Kubernetes)
- [ ] Firewall rules verified against architecture
- [ ] Audit logging enabled and shipping to SIEM
- [ ] Monitoring dashboards and alerts configured
- [ ] Incident response runbook accessible
- [ ] Database encryption enabled
- [ ] Backup encryption verified
- [ ] Hardened container images built
- [ ] Seccomp/SELinux profiles applied
- [ ] Non-root execution verified
- [ ] Read-only root filesystem verified
- [ ] Rate limiting configured on all gateways
- [ ] API key rotation policy established

### Ongoing Security Checklist

- [ ] Certificate expiry monitoring active
- [ ] Vulnerability scanning automated (daily)
- [ ] Dependency updates reviewed (weekly)
- [ ] Access certification review (quarterly)
- [ ] Security patches applied (per SLA)
- [ ] Backup integrity verified (daily)
- [ ] DR test completed (quarterly)
- [ ] Incident response drill (quarterly)
- [ ] Threat model updated (quarterly)
- [ ] Compliance audit preparation (continuous)

---

## Appendix B: References

| Document | Location |
|----------|----------|
| RBAC Model Detail | [RBACModel.md](RBACModel.md) |
| Certificate Management | [CertificateManagement.md](CertificateManagement.md) |
| Incident Response Runbook | [IncidentResponse.md](../12_Runbooks/IncidentResponse.md) |
| Compliance Documentation | [ComplianceDocumentation.md](../21_AlgoIQ_Ecosystem/ComplianceDocumentation.md) |
| API Security Specification | [APISecurity.md](../07_APIs/APISecurity.md) |
| SDLC Security Guidelines | [SecureSDLC.md](../23_DevelopmentRules/SecureSDLC.md) |

---

**Document Maintainer:** Security Architecture Team
**Review Cycle:** Quarterly
**Next Review:** October 2026
