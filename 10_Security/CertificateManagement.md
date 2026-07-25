# Narad Certificate Management

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal - Confidential
**Owner:** Security Team

---

## Table of Contents

1. [Overview](#1-overview)
2. [Certificate Types](#2-certificate-types)
3. [Certificate Hierarchy](#3-certificate-hierarchy)
4. [Certificate Lifecycle](#4-certificate-lifecycle)
5. [Certificate Expiration Monitoring](#5-certificate-expiration-monitoring)
6. [Auto-Renewal Process](#6-auto-renewal-process)
7. [CA Hierarchy Management](#7-ca-hierarchy-management)
8. [Certificate Storage](#8-certificate-storage)
9. [Integration with cert-manager](#9-integration-with-cert-manager)
10. [Integration with HashiCorp Vault PKI](#10-integration-with-hashicorp-vault-pki)
11. [Manual Certificate Procedures](#11-manual-certificate-procedures)
12. [Certificate Rotation Policy](#12-certificate-rotation-policy)
13. [Emergency Certificate Revocation](#13-emergency-certificate-revocation)
14. [Troubleshooting](#14-troubleshooting)

---

## 1. Overview

### 1.1 Purpose

This document defines the complete certificate management framework for Narad, covering all certificate types, their lifecycle, automation mechanisms, and operational procedures. Certificates are the foundation of Narad's Zero Trust architecture, enabling mTLS for all inter-component communication.

### 1.2 Certificate Infrastructure Components

| Component | Technology | Purpose |
|-----------|-----------|---------|
| Root CA | Offline HSM-backed CA | Trust anchor; highest level of the hierarchy |
| Intermediate CA | HashiCorp Vault PKI / cert-manager | Issues leaf certificates for workloads |
| SPIRE Server | SPIRE | Issues SPIFFE SVIDs for agents and services |
| cert-manager | cert-manager (Kubernetes) | Automates Ingress/TLS certificates |
| Vault PKI | HashiCorp Vault | Issues X.509 certificates for non-SPIFFE workloads |

### 1.3 Terminology

| Term | Definition |
|------|-----------|
| **SVID** | SPIFFE Verifiable Identity Document - X.509 certificate with embedded SPIFFE ID |
| **SPIFFE ID** | Uniform Resource Identifier that identifies a workload (e.g., spiffe://narad.io/agent/ag-001) |
| **CRL** | Certificate Revocation List - enumerates revoked certificates |
| **OCSP** | Online Certificate Status Protocol - real-time certificate validation |
| **HSM** | Hardware Security Module - tamper-resistant hardware for key storage |
| **CSR** | Certificate Signing Request - request sent to CA for certificate issuance |
| **Trust Bundle** | Collection of trusted CA certificates used for chain validation |

---

## 2. Certificate Types

### 2.1 Agent Certificates (SPIFFE SVIDs)

| Attribute | Specification |
|-----------|--------------|
| **Type** | X.509 SVID (SPIFFE Verifiable Identity Document) |
| **Issuer** | SPIRE Server |
| **Subject Format** | CN={agent-id}, OU=agents, O=narad |
| **SPIFFE ID** | spiffe://narad.io/agent/{agent-id} |
| **Key Algorithm** | ECDSA P-256 |
| **Key Storage** | In-memory only (never written to disk) |
| **Validity Period** | 1 hour (default) |
| **Renewal** | Automatic, when TTL less than 30 minutes remaining |
| **Revocation** | Via SPIRE Server API or agent deregistration |
| **SANs** | spiffe://narad.io/agent/{agent-id}, DNS: {agent-id}.agents.narad.svc |
| **Usage** | mTLS for agent to NCC, agent to tunnel communication |

**SPIFFE ID Format Examples:**

- `spiffe://narad.io/agent/ag-prod-west-001`
- `spiffe://narad.io/agent/ag-staging-mumbai-005`
- `spiffe://narad.io/agent/ag-dev-sandbox`

**Agent Certificate Attributes:**

```json
{
  "certificate": {
    "version": 3,
    "serial_number": "a1b2c3d4e5f6789012345678",
    "subject": "CN=ag-prod-west-001, OU=agents, O=narad",
    "issuer": "CN=Narad SPIRE CA, O=narad",
    "not_before": "2026-07-17T10:00:00Z",
    "not_after": "2026-07-17T11:00:00Z",
    "key_usage": ["digital_signature", "key_encipherment"],
    "ext_key_usage": ["client_auth", "server_auth"],
    "spiffe_id": "spiffe://narad.io/agent/ag-prod-west-001",
    "dns_sans": ["ag-prod-west-001.agents.narad.svc"],
    "fingerprint_sha256": "AB:CD:EF:01:23:45:67:89..."
  }
}
```

### 2.2 Server Certificates

| Attribute | Specification |
|-----------|--------------|
| **Type** | X.509 Standard |
| **Issuer** | Vault PKI Intermediate CA |
| **Subject Format** | CN={server-hostname}, OU=servers, O=narad |
| **Key Algorithm** | ECDSA P-384 |
| **Key Storage** | Vault (private key) + filesystem (cert only) |
| **Validity Period** | 90 days |
| **Renewal** | Automatic via Vault PKI at 66% of lifetime |
| **Revocation** | Via Vault PKI CRL |
| **SANs** | DNS: {hostname}, *.{domain}; IP: {internal-ip} |
| **Usage** | TLS for NCC, SSOC, API Gateway external endpoints |

**Server Certificate Authorities:**

| Server | Common Name | SANs | Issuer |
|--------|------------|------|--------|
| NCC Primary | ncc-primary.narad.svc | ncc.narad.io, ncc-primary.internal | Vault Server Sub CA |
| NCC Secondary | ncc-secondary.narad.svc | ncc.narad.io, ncc-secondary.internal | Vault Server Sub CA |
| SSOC Primary | ssoc-primary.narad.svc | ssoc.narad.io, ssoc-primary.internal | Vault Server Sub CA |
| API Gateway | api-gateway.narad.svc | api.narad.io, admin.narad.io | Vault Server Sub CA |
| Tunnel Gateway | tunnel-gw.narad.svc | tunnel.narad.io, *.tunnel.narad.io | Vault Server Sub CA |

### 2.3 Client Certificates (User/M2M)

| Attribute | Specification |
|-----------|--------------|
| **Type** | X.509 Standard |
| **Issuer** | Vault PKI Client Intermediate CA |
| **Subject Format** | CN={user-id or service-account-id}, OU=clients, O=narad |
| **Key Algorithm** | ECDSA P-256 |
| **Key Storage** | User-managed (secure keychain/HSM recommended) |
| **Validity Period** | 30 days (machine), 7 days (human) |
| **Renewal** | Manual via CLI tool or API |
| **Revocation** | Via Vault PKI CRL |
| **Usage** | mTLS for admin CLI access, CI/CD pipelines |

**Client Certificate Use Cases:**

| Use Case | Principal | TTL | Issuance |
|----------|-----------|-----|----------|
| Admin CLI | Human operator (user-id) | 7 days | narad cert issue --type client --ttl 168h |
| CI/CD Pipeline | Service account (svc-cicd) | 30 days | narad cert issue --type client --ttl 720h --service-account svc-cicd |
| External API Consumer | Partner system | 30 days | narad cert issue --type client --ttl 720h --external |
| Monitoring Tool | Monitoring service account | 30 days | narad cert issue --type client --ttl 720h --service-account svc-monitoring |

### 2.4 CA Certificates

| Attribute | Specification |
|-----------|--------------|
| **Type** | X.509 CA |
| **Issuer** | Root CA (self-signed) |
| **Key Algorithm** | RSA 4096 (Root), ECDSA P-384 (Intermediate) |
| **Key Storage** | HSM (Root), Vault (Intermediate) |
| **Validity Period** | 10 years (Root), 5 years (Intermediate) |
| **Renewal** | Manual ceremony (Root), automated (Intermediate) |
| **Revocation** | Manual ceremony with executive approval |
| **Usage** | Signing leaf and subordinate CA certificates |

### 2.5 Ingress/TLS Certificates

| Attribute | Specification |
|-----------|--------------|
| **Type** | X.509 Standard |
| **Issuer** | Let's Encrypt (public) or Vault PKI (internal) |
| **Key Algorithm** | ECDSA P-384 |
| **Key Storage** | Kubernetes Secret (managed by cert-manager) |
| **Validity Period** | 90 days (Let's Encrypt) / 90 days (internal) |
| **Renewal** | Automatic via cert-manager at 33% of lifetime |
| **Revocation** | Via issuer API |
| **Usage** | TLS for public-facing ingress endpoints |

### 2.6 Certificate Summary Table

| Certificate Type | Issuer | Key Type | Validity | Renewal | Rotation Frequency |
|-----------------|--------|----------|----------|---------|-------------------|
| Agent SVID | SPIRE | ECDSA P-256 | 1 hour | Auto (30 min remaining) | Every hour |
| Server | Vault PKI | ECDSA P-384 | 90 days | Auto (day 60) | Every 90 days |
| Client (Machine) | Vault PKI | ECDSA P-256 | 30 days | Manual | Per use |
| Client (Human) | Vault PKI | ECDSA P-256 | 7 days | Manual | Per use |
| Root CA | Self | RSA 4096 | 10 years | Manual ceremony | Every 8 years |
| Intermediate CA | Root CA | ECDSA P-384 | 5 years | Manual ceremony | Every 4 years |
| Ingress/TLS | Let's Encrypt | ECDSA P-384 | 90 days | Auto (day 30) | Every 90 days |
| Service Mesh | SPIRE | ECDSA P-256 | 1 hour | Auto (30 min remaining) | Every hour |

---

## 3. Certificate Hierarchy

### 3.1 Full Hierarchy

**Level 0 - Offline Root CA:**
- Subject: CN=Narad Root CA, O=Narad, C=IN
- Key: RSA 4096
- Storage: FIPS 140-2 Level 3 HSM (air-gapped)
- Validity: 10 years
- CRL: Updated manually, distributed via secure channel

**Level 1 - Intermediate CAs (signed by Root):**
- Intermediate CA (Vault PKI Online): CN=Narad Int CA, Key: ECDSA P-384, Storage: Vault, Validity: 5 years
- SPIRE Trust Domain: spiffe://narad.io, Key: ECDSA P-384, Storage: Vault PKI, Validity: 5 years

**Level 2 - Sub CAs (signed by Intermediate):**
- Server Sub CA: Signs server certificates (NCC, SSOC, API Gateway)
- Agent Sub CA: Signs agent SVIDs
- Client Sub CA: Signs client/user certificates
- Ingress/TLS Sub CA: Signs ingress TLS certificates (cert-manager managed)

**Level 3 - Leaf Certificates:**
- NCC Server Cert, SSOC Server Cert, API Gateway Cert
- Agent SVIDs (per agent)
- Admin CLI Client Certs
- Ingress Certificates for narad.io domains

### 3.2 Trust Bundle Composition

The trust bundle distributed to all Narad components contains:

| Certificate | Included | Purpose |
|-------------|----------|---------|
| Root CA | Yes | Ultimate trust anchor |
| Intermediate CA (Vault) | Yes | Chain validation for non-SPIFFE certs |
| SPIRE Trust Domain CA | Yes | Chain validation for SPIFFE SVIDs |
| Old Root CA | Yes (during rotation) | Smooth CA rotation |
| Old Intermediate CA | Yes (during rotation) | Smooth intermediate rotation |

Trust bundle update frequency: Every 5 minutes (SPIRE-managed) or every hour (Vault-managed).

---

## 4. Certificate Lifecycle

### 4.1 Lifecycle State Machine

States: **ISSUED** (initial) -> **ACTIVE** (valid and in use) -> **RENEWING** (within renewal window) -> **NEW CERT** or **RENEWAL FAILED** -> **EXPIRED** or back to **ACTIVE**. Additional transitions: **ACTIVE** -> **REVOKED** (manual/emergency) -> **REMOVED** (cleaned from CRL after cert expires).

### 4.2 Agent SVID Lifecycle

| Phase | Duration | Action |
|-------|----------|--------|
| Registration | Approx 5 seconds | Agent presents bootstrap token, SPIRE validates, SVID issued |
| Active | 1 hour | SVID used for all mTLS connections |
| Renewal Window | At 30 min remaining | Agent SPIRE agent requests new SVID |
| Renewal | Approx 2 seconds | New SVID issued; old SVID kept for in-flight requests |
| Expiry | At 1 hour | SVID invalid; connections using it fail |
| Revocation | Immediate | CRL updated; agent forced to re-register |

### 4.3 Server Certificate Lifecycle

| Phase | Duration | Action |
|-------|----------|--------|
| Issuance | Approx 5 seconds | Vault PKI issues certificate |
| Active | 90 days | Certificate used by NCC/SSOC servers |
| Renewal Window | At 60 days (66% TTL) | Vault agent requests renewal |
| Renewal | Approx 2 seconds | New certificate issued; old one remains valid for overlap |
| Overlap | 1 hour | Both old and new certs trusted (smooth transition) |
| Expiry | At 90 days | Certificate invalid; no longer trusted |
| Revocation | Immediate | Added to Vault CRL; servers reload TLS config |

### 4.4 Lifecycle Automation Matrix

| Certificate Type | Issuance | Monitoring | Renewal | Revocation |
|-----------------|----------|------------|---------|------------|
| Agent SVID | SPIRE auto | SPIRE agent | SPIRE auto | SPIRE API |
| Server | Vault PKI API | Vault + Prometheus | Vault agent auto | Vault API |
| Client (Machine) | Vault CLI/API | Manual + alerting | Manual | Vault API |
| Client (Human) | narad CLI tool | n/a (short TTL) | narad CLI tool | Vault API |
| Root CA | Manual ceremony | Manual audit | Manual ceremony | Manual ceremony |
| Intermediate CA | Manual ceremony | Vault monitoring | Vault auto | Manual ceremony |
| Ingress | cert-manager auto | cert-manager + Prometheus | cert-manager auto | cert-manager |

---

## 5. Certificate Expiration Monitoring

### 5.1 Monitoring Architecture

The monitoring pipeline consists of:

1. **Data Sources:**
   - cert-exporter: Scrapes filesystem certificates and exposes metrics
   - Vault Metrics Endpoint: Exposes PKI certificate expiry data
   - SPIRE Metrics Endpoint: Exposes SVID expiry and rotation metrics
   - cert-manager Metrics: Exposes Ingress certificate status

2. **Collection:** Prometheus scrapes all endpoints every 30 seconds

3. **Visualization:** Grafana dashboards

4. **Alerting:** Alertmanager -> PagerDuty/Slack/Email

### 5.2 Alert Thresholds

| Alert Name | Condition | Severity | Notification Channel |
|-----------|-----------|----------|---------------------|
| CertExpiryWarning | Certificate expires in less than 30 days | WARNING | Slack #security-alerts |
| CertExpiryCritical | Certificate expires in less than 7 days | HIGH | PagerDuty + Slack |
| CertExpiryImminent | Certificate expires in less than 24 hours | CRITICAL | PagerDuty (auto-escalate) |
| CertExpired | Certificate has expired | CRITICAL | PagerDuty + Phone Call |
| AgentSVIDExpiryWarning | More than 5% of agent SVIDs expiring in less than 10 min | HIGH | PagerDuty + Slack |
| RenewalFailure | Certificate renewal has failed | HIGH | PagerDuty + Slack |
| CRLStale | CRL not updated in over 24 hours | WARNING | Slack #security-alerts |
| CAExpiryWarning | CA certificate expiring in less than 180 days | HIGH | PagerDuty + Slack |
| TrustBundleStale | Trust bundle not updated in more than 1 hour | WARNING | Slack #security-alerts |
| VaultPKIIssue | Vault PKI engine reporting errors | HIGH | PagerDuty + Slack |

### 5.3 Grafana Dashboard Panels

| Panel | Metric | Visualization |
|-------|--------|---------------|
| Certificate Expiry Timeline | `cert_exporter_not_after` | State Timeline |
| Days Until Expiry (Top 10) | `(cert_exporter_not_after - time()) / 86400` | Bar Gauge |
| Agent SVID Rotation Rate | `rate(spire_agent_svid_rotations_total[5m])` | Graph |
| Renewal Success Rate | `rate(vault_pki_issue_success[1h]) / rate(vault_pki_issue_total[1h])` | Stat (percentage) |
| Active Certificates by Type | `count by (type) (cert_exporter_not_after)` | Pie Chart |
| CRL Freshness | `time() - vault_pki_crl_last_update` | Stat (seconds) |
| Vault PKI Errors | `rate(vault_pki_errors_total[5m])` | Graph |
| cert-manager Order Status | `certmanager_certificate_ready_status` | Table |

### 5.4 Prometheus Alert Rules

```yaml
groups:
  - name: certificate_alerts
    interval: 30s
    rules:
      - alert: CertExpiryWarning
        expr: (cert_exporter_not_after - time()) / 86400 < 30
        for: 5m
        labels:
          severity: warning
          component: certificates
        annotations:
          summary: "Certificate {{ $labels.common_name }} expires in {{ $value | humanizeDuration }}"
          description: "Certificate {{ $labels.common_name }} ({{ $labels.serial }}) will expire in {{ printf \"%.1f\" $value }} days."
          runbook_url: "https://wiki.narad.io/runbooks/cert-expiry"

      - alert: CertExpiryCritical
        expr: (cert_exporter_not_after - time()) / 86400 < 7
        for: 1m
        labels:
          severity: critical
          component: certificates
        annotations:
          summary: "Certificate {{ $labels.common_name }} expires in {{ $value }} days"
          runbook_url: "https://wiki.narad.io/runbooks/cert-expiry"

      - alert: RenewalFailure
        expr: rate(vault_pki_issue_failures_total[15m]) > 0
        for: 5m
        labels:
          severity: high
        annotations:
          summary: "Vault PKI renewal failures detected"
          description: "{{ $value }} renewal failures in the last 15 minutes."
```

---

## 6. Auto-Renewal Process

### 6.1 Agent SVID Auto-Renewal (SPIRE)

| Step | Actor | Action | Timing |
|------|-------|--------|--------|
| 1 | SPIRE Agent | Detects SVID TTL less than 50% remaining | Continuous check (every 5s) |
| 2 | SPIRE Agent | Generates new key pair | Instant |
| 3 | SPIRE Agent | Sends SVID update request to SPIRE Server | Instant |
| 4 | SPIRE Server | Validates agent identity and node attestation | Approx 100ms |
| 5 | SPIRE Server | Issues new SVID | Approx 50ms |
| 6 | SPIRE Agent | Receives and activates new SVID | Approx 50ms |
| 7 | SPIRE Agent | Updates in-memory certificate store | Instant |
| 8 | SPIRE Agent | Signals workload API consumers (new SVID available) | Instant |
| 9 | Workload | Picks up new SVID for subsequent connections | Within 1s |

**SPIRE Agent Configuration:**

```hcl
agent {
  data_dir = "/run/spire"
  log_level = "INFO"
  server_address = "spire-server.narad.svc"
  server_port = 8081
  socket_path = "/run/spire/agent.sock"
  trust_bundle_path = "/run/spire/bundle.pem"
  trust_domain = "narad.io"

  # SVID renewal configuration
  svid_ttl = "1h"
  renewal_grace_period = "15m"  # Renew when TTL < 45 minutes remaining
}
```

### 6.2 Server Certificate Auto-Renewal (Vault PKI)

| Step | Actor | Action | Timing |
|------|-------|--------|--------|
| 1 | Vault Agent | Checks certificate TTL | Every 60 seconds |
| 2 | Vault Agent | Detects TTL less than 33% of lifetime remaining | - |
| 3 | Vault Agent | Authenticates to Vault (using Kubernetes auth) | Approx 200ms |
| 4 | Vault Agent | Requests new certificate from PKI endpoint | Approx 300ms |
| 5 | Vault | Validates request against role constraints | Approx 100ms |
| 6 | Vault PKI | Issues new certificate + key | Approx 50ms |
| 7 | Vault Agent | Writes new certificate and key to filesystem | Approx 100ms |
| 8 | Vault Agent | Executes post-renewal command (e.g., reload nginx) | Approx 5s |
| 9 | Application | Loads new certificate | Instant (via reload) |

**Vault Agent Configuration (NCC Server):**

```hcl
pid_file = "/run/vault-agent.pid"
exit_after_auth = false

auto_auth {
  method "kubernetes" {
    mount_path = "auth/kubernetes"
    config = {
      role = "ncc-server"
    }
  }
  sink "file" {
    config = {
      path = "/run/vault-agent/token"
    }
  }
}

template {
  source = "/etc/vault/templates/ncc-cert.tpl"
  destination = "/etc/narad/tls/ncc-server.crt"
  command = "systemctl reload ncc-server || true"
}

template {
  source = "/etc/vault/templates/ncc-key.tpl"
  destination = "/etc/narad/tls/ncc-server.key"
  command = "systemctl reload ncc-server || true"
  perms = "0600"
}
```

**Vault PKI Role Configuration:**

```bash
vault write pki/roles/ncc-server \
  allowed_domains="narad.svc,narad.io" \
  allow_subdomains=true \
  allow_bare_domains=true \
  max_ttl="2160h" \
  ttl="2160h" \
  key_type="ec" \
  key_bits="384" \
  allow_ip_sans=true \
  require_cn=true \
  generate_lease=true \
  no_store=false
```

### 6.3 Ingress Certificate Auto-Renewal (cert-manager)

| Step | Actor | Action | Timing |
|------|-------|--------|--------|
| 1 | cert-manager | Monitors Certificate resources | Continuous |
| 2 | cert-manager | Detects cert expiring in less than 33% of lifetime | - |
| 3 | cert-manager | Creates Order (ACME) or CSR (Vault) | Approx 1s |
| 4 | Issuer | Validates domain ownership (HTTP-01/DNS-01) | 10-60s |
| 5 | Issuer | Issues certificate | Approx 5s |
| 6 | cert-manager | Stores cert and key in Kubernetes Secret | Approx 1s |
| 7 | Ingress Controller | Detects secret update | Approx 5s |
| 8 | Ingress Controller | Reloads TLS configuration | Approx 2s |

**cert-manager Certificate Resource:**

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: ncc-narad-io
  namespace: narad-prod
spec:
  secretName: ncc-narad-io-tls
  duration: 2160h  # 90 days
  renewBefore: 720h  # 30 days before expiry
  subject:
    organizations:
      - Narad
  commonName: ncc.narad.io
  dnsNames:
    - ncc.narad.io
    - "*.ncc.narad.io"
  issuerRef:
    name: vault-issuer
    kind: ClusterIssuer
  privateKey:
    algorithm: ECDSA
    size: 384
    rotationPolicy: Always
  usages:
    - server auth
    - client auth
```

### 6.4 Renewal Failure Handling

| Failure Type | Retry Strategy | Escalation |
|-------------|---------------|------------|
| Vault unavailable | Retry every 30s for 5 minutes | Alert after 2 minutes |
| SPIRE Server unavailable | Agent retries every 10s indefinitely | Alert after 1 minute |
| ACME challenge failure | cert-manager retries every 5 minutes | Alert after 15 minutes |
| Certificate issuance rejected | Vault agent requests diagnostic, logs error | Alert immediately |
| Rate limit exceeded | Exponential backoff (30s, 1m, 2m, 4m, 8m) | Alert on 3rd failure |
| Filesystem write failure | Retry every 10s | Alert immediately |

---

## 7. CA Hierarchy Management

### 7.1 Root CA Ceremony

The Root CA is generated in an offline, air-gapped ceremony with multiple witnesses:

**Prerequisites:**

- FIPS 140-2 Level 3 HSM
- Secure, physically isolated room
- Minimum 3 participants (Security Lead, Admin, Witness)
- Video recording of entire ceremony
- Signed attestation forms from all participants

**Ceremony Steps:**

1. **Preparation (1 week before):**
   - Verify HSM firmware and integrity
   - Prepare air-gapped workstation
   - Generate ceremony checklist
   - Schedule participants

2. **Room Setup (1 hour before):**
   - Physical security sweep
   - No network connectivity verified
   - Recording equipment tested
   - HSM initialized

3. **Key Generation (during ceremony):**
   - Initialize HSM with M-of-N key shares (3 of 5)
   - Generate RSA 4096 key pair inside HSM
   - Create self-signed Root CA certificate
   - Export Root CA public certificate to USB (encrypted)
   - Seal key shares in tamper-evident envelopes
   - Distribute envelopes to key holders

4. **Verification:**
   - Verify certificate chain
   - Verify key usage and constraints
   - Sign audit log with Root CA
   - All participants sign attestation

5. **Storage:**
   - Root CA cert copied to offline secure storage
   - Root CA cert distributed to Vault and SPIRE
   - Key shares stored in separate physical safes
   - Ceremony recording archived

### 7.2 Intermediate CA Provisioning

**Provisioning in Vault:**

```bash
# Enable PKI engine
vault secrets enable -path=pki pki

# Generate Intermediate CA CSR
vault write -format=json pki/intermediate/generate/exported \
  common_name="Narad Intermediate CA" \
  organization="Narad" \
  country="IN" \
  key_type="ec" \
  key_bits="384" \
  ttl="43800h" | tee int-ca-csr.json

# Take CSR to offline Root CA for signing (ceremony)
# ... Root CA ceremony signs the CSR ...

# Import signed certificate
vault write pki/intermediate/set-signed \
  certificate=@narad-int-ca-signed.pem

# Configure CRL
vault write pki/config/urls \
  issuing_certificates="https://vault.narad.svc:8200/v1/pki/ca" \
  crl_distribution_points="https://vault.narad.svc:8200/v1/pki/crl"

# Set role for leaf certificates
vault write pki/roles/narad-server \
  allow_any_name=false \
  allowed_domains="narad.svc,narad.io" \
  max_ttl="2160h" \
  ttl="2160h" \
  key_type="ec" \
  key_bits="384"
```

### 7.3 CA Rotation Procedure

| Activity | Root CA Rotation | Intermediate CA Rotation |
|----------|-----------------|--------------------------|
| **Frequency** | Every 8 years (or on compromise) | Every 4 years (or on compromise) |
| **Lead Time** | 12 months planning | 6 months planning |
| **Overlap** | 2 years (old and new trusted) | 6 months (old and new in trust bundle) |
| **Ceremony** | Full offline ceremony | Online ceremony via Vault |
| **Approval** | CTO + Security Lead + CEO | Security Lead + Admin |
| **Impact** | All certs re-issued from new CA | All leaf certs re-issued from new intermediate |

### 7.4 CRL Management

| CRL | Update Frequency | Distribution Method | Size |
|-----|-----------------|---------------------|------|
| Root CA CRL | Manual (per ceremony) | Secure file transfer | Very small (only intermediates) |
| Intermediate CA CRL | Every 24 hours (auto) | Vault API + CDN | Small (only revoked server certs) |
| Agent CA CRL | Real-time (per revocation) | SPIRE bundle | Medium (revoked agent SVIDs) |

```bash
# Force CRL regeneration
vault write pki/config/crl expiry="72h"

# Manually rotate CRL
vault write pki/rotate-crl

# View CRL
vault read pki/crl

# CRL monitoring
curl -s https://vault.narad.svc:8200/v1/pki/crl | openssl crl -inform DER -text -noout
```

---

## 8. Certificate Storage

### 8.1 Storage Locations

| Certificate Type | Private Key Location | Certificate Location | Access Control |
|-----------------|---------------------|---------------------|----------------|
| Root CA | HSM (air-gapped) | Offline USB + Vault | Physical access only |
| Intermediate CA | Vault (encrypted) | Vault + bundled with apps | Vault policies |
| Agent SVID | In-memory (never disk) | In-memory | Process memory only |
| Server | /etc/narad/tls/*.key (0600) | /etc/narad/tls/*.crt (0644) | Root + app user |
| Client | User-secured (keychain/HSM) | User filesystem | User-managed |
| Ingress | Kubernetes Secret (etcd encrypted) | K8s Secret | K8s RBAC |

### 8.2 Kubernetes Secret Storage

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: ncc-server-tls
  namespace: narad-prod
  labels:
    app: ncc-server
    cert-type: server
    managed-by: vault-agent
  annotations:
    vault.hashicorp.com/agent-inject: "true"
    vault.hashicorp.com/role: "ncc-server"
type: kubernetes.io/tls
data:
  tls.crt: LS0tLS1CRUdJTi...  # Base64 encoded
  tls.key: LS0tLS1CRUdJTi...  # Base64 encoded
  ca.crt: LS0tLS1CRUdJTi...   # Base64 encoded
```

### 8.3 Certificate Backup Policy

| Certificate Type | Backup Method | Backup Frequency | Retention | Encryption |
|-----------------|---------------|------------------|-----------|------------|
| Root CA | HSM backup + physical copies | Per ceremony | 20 years | AES-256 (HSM) |
| Intermediate CA | Vault snapshot + offsite | Daily | 7 years | Vault encryption |
| Server | Not backed up (reissued on restore) | N/A | N/A | N/A |
| Agent SVID | Not backed up (ephemeral) | N/A | N/A | N/A |
| Client | User responsibility | N/A | N/A | User-managed |

---

## 9. Integration with cert-manager

### 9.1 Architecture

cert-manager is deployed as a Kubernetes-native certificate management controller:

```yaml
# cert-manager deployment overview
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: vault-issuer
spec:
  vault:
    path: pki/sign/narad-server
    server: https://vault.narad.svc:8200
    caBundle: <base64-encoded-ca-cert>
    auth:
      kubernetes:
        mountPath: /v1/auth/kubernetes
        role: cert-manager
        secretRef:
          name: cert-manager-vault-token
          key: token
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: security@narad.io
    privateKeySecretRef:
      name: letsencrypt-prod-account-key
    solvers:
      - http01:
          ingress:
            class: nginx
      - dns01:
          route53:
            region: ap-south-1
```

### 9.2 Certificate Resources Managed by cert-manager

| Certificate Name | Namespace | Issuer | Domains |
|-----------------|-----------|--------|---------|
| ncc-narad-io | narad-prod | letsencrypt-prod | ncc.narad.io, *.ncc.narad.io |
| ssoc-narad-io | narad-prod | letsencrypt-prod | ssoc.narad.io, *.ssoc.narad.io |
| api-narad-io | narad-prod | letsencrypt-prod | api.narad.io |
| admin-narad-io | narad-prod | letsencrypt-prod | admin.narad.io |
| docs-narad-io | narad-prod | letsencrypt-prod | docs.narad.io |
| internal-tls | narad-prod | vault-issuer | *.narad.svc, *.narad.internal |

### 9.3 cert-manager Monitoring

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: cert-manager
  namespace: cert-manager
spec:
  selector:
    matchLabels:
      app: cert-manager
  endpoints:
    - port: metrics
      interval: 30s
```

Key cert-manager metrics:
- `certmanager_certificate_ready_status` - 1 if ready, 0 if not
- `certmanager_certificate_expiration_timestamp_seconds` - Certificate expiry timestamp
- `certmanager_certificate_renewal_timestamp_seconds` - Next renewal attempt
- `certmanager_controller_sync_call_count` - Controller sync operations

---

## 10. Integration with HashiCorp Vault PKI

### 10.1 Vault PKI Configuration

```bash
# Enable PKI secrets engine
vault secrets enable -path=pki pki
vault secrets tune -max-lease-ttl=87600h pki  # 10 years max

# Generate Root CA (for initial setup only)
vault write pki/root/generate/internal \
  common_name="Narad Root CA" \
  organization="Narad" \
  country="IN" \
  key_type="rsa" \
  key_bits="4096" \
  ttl="87600h"  # 10 years

# Configure URLs
vault write pki/config/urls \
  issuing_certificates="https://vault.narad.svc:8200/v1/pki/ca" \
  crl_distribution_points="https://vault.narad.svc:8200/v1/pki/crl" \
  ocsp_servers="https://vault.narad.svc:8200/v1/pki/ocsp"

# Create roles
vault write pki/roles/server \
  allowed_domains="narad.svc,narad.io,narad.internal" \
  allow_subdomains=true \
  allow_bare_domains=true \
  allow_glob_domains=true \
  max_ttl="2160h" \
  ttl="2160h" \
  key_type="ec" \
  key_bits="384" \
  allow_ip_sans=true \
  require_cn=true \
  server_flag=true \
  client_flag=true \
  generate_lease=true

vault write pki/roles/client \
  allow_any_name=true \
  max_ttl="720h" \
  ttl="168h" \
  key_type="ec" \
  key_bits="256" \
  server_flag=false \
  client_flag=true \
  require_cn=true \
  generate_lease=false
```

### 10.2 Vault Authentication Methods for PKI

| Auth Method | Use Case | Description |
|------------|----------|-------------|
| Kubernetes | Workloads in K8s | Service account token exchange for Vault token |
| AppRole | Non-K8s workloads, CI/CD | Role ID + Secret ID authentication |
| JWT/OIDC | Human operators | OIDC token exchange |
| TLS Certificate | Internal services | Certificate-based authentication |
| Token | Bootstrap, emergencies | Long-lived token with strict policies |

### 10.3 Vault PKI API Examples

```bash
# Issue a server certificate
vault write pki/issue/server \
  common_name="ncc-primary.narad.svc" \
  alt_names="ncc.narad.io,ncc-primary.internal" \
  ip_sans="10.0.2.10" \
  ttl="2160h"

# Issue a client certificate
vault write pki/issue/client \
  common_name="darshan@narad.io" \
  ttl="168h"

# Revoke a certificate
vault write pki/revoke \
  serial_number="a1:b2:c3:d4:e5:f6"

# Read CRL
vault read pki/crl

# List all issued certificates
vault list pki/certs

# Get certificate details
vault read pki/cert/a1:b2:c3:d4:e5:f6

# Tidy expired certificates
vault write pki/tidy \
  tidy_cert_store=true \
  tidy_revoked_certs=true \
  safety_buffer="72h"
```

### 10.4 Vault Agent Template for Certificates

```go
{{- /* ncc-cert.tpl */ -}}
{{ with secret "pki/issue/server" "common_name=ncc-primary.narad.svc" "alt_names=ncc.narad.io" "ttl=2160h" }}
{{ .Data.certificate }}
{{ end }}
```

```go
{{- /* ncc-key.tpl */ -}}
{{ with secret "pki/issue/server" "common_name=ncc-primary.narad.svc" "alt_names=ncc.narad.io" "ttl=2160h" }}
{{ .Data.private_key }}
{{ end }}
```

---

## 11. Manual Certificate Procedures

### 11.1 Generating a Client Certificate for Admin CLI

```bash
# Using narad CLI
narad cert issue \
  --type client \
  --common-name "darshan@narad.io" \
  --ttl 168h \
  --output ~/.narad/certs/client.crt \
  --key-output ~/.narad/certs/client.key

# Verify the certificate
narad cert verify ~/.narad/certs/client.crt

# Test connection
narad status --cert ~/.narad/certs/client.crt --key ~/.narad/certs/client.key
```

### 11.2 Issuing a Server Certificate Manually

```bash
# Step 1: Authenticate to Vault
vault login -method=oidc role="admin"

# Step 2: Issue certificate
vault write -format=json pki/issue/server \
  common_name="ncc-new.narad.svc" \
  alt_names="ncc.narad.io" \
  ttl="2160h" | jq -r '.data' > ncc-new-cert.json

# Step 3: Extract certificate and key
jq -r '.certificate' ncc-new-cert.json > ncc-new.crt
jq -r '.private_key' ncc-new-cert.json > ncc-new.key
jq -r '.issuing_ca' ncc-new-cert.json >> ncc-new.crt
jq -r '.ca_chain[]' ncc-new-cert.json >> ncc-new-ca-chain.pem

# Step 4: Set proper permissions
chmod 644 ncc-new.crt
chmod 600 ncc-new.key

# Step 5: Deploy certificate
scp ncc-new.crt ncc-new:/etc/narad/tls/ncc-server.crt
scp ncc-new.key ncc-new:/etc/narad/tls/ncc-server.key

# Step 6: Reload NCC service
ssh ncc-new "systemctl reload ncc-server"

# Step 7: Verify
ssh ncc-new "openssl s_client -connect localhost:8443 -showcerts"
```

### 11.3 Manual Certificate Renewal

```bash
# Check current certificate status
openssl x509 -in /etc/narad/tls/ncc-server.crt -text -noout | grep -A2 "Validity"

# Renew via Vault
vault write pki/issue/server \
  common_name="ncc-primary.narad.svc" \
  alt_names="ncc.narad.io" \
  ttl="2160h" > renewed-cert.json

# Extract and deploy
jq -r '.data.certificate' renewed-cert.json | \
  sudo tee /etc/narad/tls/ncc-server.crt > /dev/null
jq -r '.data.private_key' renewed-cert.json | \
  sudo tee /etc/narad/tls/ncc-server.key > /dev/null

# Reload
sudo systemctl reload ncc-server
```

### 11.4 Manual Bootstrap Token Generation for Agents

```bash
# Generate bootstrap token via NCC API
curl -X POST https://ncc.narad.io/api/v1/agents/bootstrap-token \
  -H "Authorization: Bearer $NCC_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "ag-prod-west-005",
    "ttl": "1h",
    "labels": {
      "environment": "production",
      "region": "us-west",
      "department": "engineering"
    }
  }'

# Response:
# {
#   "token": "bt-abc123def456...",
#   "agent_id": "ag-prod-west-005",
#   "expires_at": "2026-07-17T12:00:00Z",
#   "spire_join_token": "true"
# }

# Apply bootstrap token on agent host
narad agent register \
  --bootstrap-token "bt-abc123def456..." \
  --agent-id "ag-prod-west-005" \
  --ncc-endpoint "ncc.narad.io:8443"
```

---

## 12. Certificate Rotation Policy

### 12.1 Rotation Matrix

| Certificate Type | Rotation Frequency | Rotation Method | Grace Period | Impact |
|-----------------|-------------------|----------------|--------------|--------|
| Agent SVID | Every hour | SPIRE automatic | 15 minutes overlap | New connections only |
| Server | Every 90 days | Vault automatic | 1 hour overlap | Zero-downtime (TLS session resumption) |
| Client (Machine) | Every 30 days | Manual | None (issue new, revoke old) | Brief API disruption if not updated |
| Client (Human) | Every 7 days | Manual | None | User must re-authenticate |
| Root CA | Every 8 years | Manual ceremony | 2 year overlap | All certificates re-issued |
| Intermediate CA | Every 4 years | Vault auto-rotate | 6 month overlap | Leaf certificates re-issued gradually |
| Ingress | Every 90 days | cert-manager auto | 30 day overlap | Zero-downtime |
| Encryption Keys | Every 30 days | Vault Transit rotate | 7 days | Data re-encrypted with new key |

### 12.2 Server Certificate Rotation Steps (Automated)

1. Vault agent detects TTL less than 60 days remaining (66% of 90-day lifetime)
2. Vault agent requests new certificate from Vault PKI
3. Vault agent writes new cert+key to filesystem with `.new` suffix
4. Vault agent runs `openssl verify` on new certificate
5. If valid, atomically moves new files to active location
6. Vault agent sends SIGHUP to NCC server process
7. NCC server reloads TLS configuration (graceful, existing connections unaffected)
8. Old certificate remains valid for its remaining lifetime (handles in-flight)
9. After 1 hour, old certificate is no longer presented for new connections
10. Audit log entry written: "Server certificate rotated for ncc-primary"

### 12.3 Agent SVID Rotation Steps (Automated)

1. SPIRE agent monitors SVID TTL continuously
2. At 30 minutes remaining (50% of 1-hour TTL), triggers renewal
3. SPIRE agent generates new key pair in memory
4. SPIRE agent sends SVID update CSR to SPIRE Server
5. SPIRE Server validates, signs, returns new SVID
6. SPIRE agent stores new SVID in memory
7. SPIRE agent signals all workload API consumers
8. New connections use new SVID
9. In-flight connections continue with old SVID (valid until expiry)
10. Old SVID naturally expires after 30 minutes

### 12.4 Forced Rotation Procedures

```bash
# Force immediate rotation of all agent SVIDs
narad cert rotate --type agent --all --force

# Force immediate rotation of server certificates
narad cert rotate --type server --server ncc-primary --force

# Force rotation of a specific agent's SVID
narad cert rotate --type agent --agent ag-prod-west-001 --force

# Force rotation of encryption keys
vault write transit/keys/narad-data-key/rotate

# Force rotation of all database credentials
vault write database/rotate-root/postgres-narad
```

---

## 13. Emergency Certificate Revocation

### 13.1 When to Revoke

| Scenario | Response Time | Severity |
|----------|--------------|----------|
| Private key compromise (confirmed) | Immediate | CRITICAL |
| Private key compromise (suspected) | Within 15 minutes | CRITICAL |
| Agent host compromise | Within 30 minutes | HIGH |
| Service account misuse | Within 1 hour | HIGH |
| Certificate mis-issuance | Within 1 hour | HIGH |
| Employee termination | Within 24 hours (scheduled) | MEDIUM |
| Certificate expiration without renewal | Automatic (time-based) | MEDIUM |

### 13.2 Emergency Revocation Procedure

**Step 1: Assess and Declare (T+0 minutes)**

```bash
# Verify the compromise
openssl x509 -in /path/to/compromised.crt -text -noout -fingerprint

# Declare incident severity
narad incident declare --type certificate-compromise --severity critical \
  --description "Private key for ncc-primary server certificate may be compromised"
```

**Step 2: Revoke Certificate (T+2 minutes)**

```bash
# Revoke via Vault PKI
vault write pki/revoke \
  serial_number="<serial-number-from-cert>" \
  || vault write pki/revoke \
      serial_number="00:<serial-without-colons>"

# For SPIRE SVIDs, revoke via SPIRE API
spire-server agent revoke \
  -spiffeID "spiffe://narad.io/agent/ag-prod-west-001" \
  -reason "key_compromise"

# For cert-manager certificates, delete the Certificate resource
kubectl delete certificate ncc-narad-io -n narad-prod
# Then recreate it to trigger re-issuance
kubectl apply -f certificate-ncc-tls.yaml
```

**Step 3: Rotate Affected Certificates (T+5 minutes)**

```bash
# Issue replacement server certificate
vault write pki/issue/server \
  common_name="ncc-primary.narad.svc" \
  alt_names="ncc.narad.io" \
  ttl="2160h"

# Deploy new certificate immediately
# ... (deploy steps from section 11.2)

# For agents: force re-registration
narad agent deregister ag-compromised-001 --force
# Agent will fail to connect and auto-re-register
```

**Step 4: Containment (T+10 minutes)**

```bash
# Block connections using the compromised certificate
# At load balancer/firewall level
iptables -I INPUT -p tcp --dport 8443 \
  -m string --string "<compromised-cert-fingerprint>" --algo bm -j REJECT

# Invalidate sessions that used the compromised cert
narad session invalidate --associated-cert <serial-number>

# Rotate any secrets the compromised component had access to
narad secret rotate --scope <affected-scope> --force
```

**Step 5: Investigation and Recovery (T+30 minutes)**

- Analyze audit logs for misuse of compromised certificate
- Identify all resources accessed with compromised identity
- Assess data exposure
- Engage security team for forensic investigation
- Implement additional hardening measures
- Create post-incident report

### 13.3 Bulk Revocation Procedure

```bash
# Revoke all certificates issued to a specific host
narad cert revoke --host ncc-primary --all --reason "host_compromise"

# Revoke all certificates for a specific user
narad cert revoke --user "darshan@narad.io" --all --reason "user_deactivated"

# Revoke all certificates in an environment
narad cert revoke --environment staging --all --reason "environment_compromise"

# Revoke all certificates signed by a specific intermediate CA
vault write pki/revoke-issuer \
  issuer_ref="narad-intermediate-ca-old" \
  reason="ca_compromise"
```

### 13.4 Post-Revocation Verification

```bash
# Verify certificate is in CRL
curl -s https://vault.narad.svc:8200/v1/pki/crl | \
  openssl crl -inform DER -text -noout | grep -A1 "<serial-number>"

# Verify OCSP status
openssl ocsp -issuer ca-chain.pem -cert target.crt \
  -url https://vault.narad.svc:8200/v1/pki/ocsp -text

# Verify SPIRE SVID is revoked
spire-server agent list | grep "ag-compromised-001"

# Check that revoked cert is rejected
openssl s_client -connect ncc.narad.io:8443 \
  -cert revoked.crt -key revoked.key 2>&1 | grep "alert"
# Expected: "alert certificate revoked" or "alert bad certificate"
```

---

## 14. Troubleshooting

### 14.1 Common Certificate Issues

| Symptom | Likely Cause | Diagnostic Command | Solution |
|---------|-------------|-------------------|----------|
| TLS handshake failure | Expired certificate | openssl s_client -connect host:port | Renew certificate |
| Certificate verification failed | Missing CA in trust store | openssl verify -CAfile ca.pem cert.pem | Update trust bundle |
| Agent won't register | Invalid bootstrap token | narad agent logs --tail 50 | Generate new bootstrap token |
| SPIRE agent failing | SPIRE Server unreachable | spire-agent healthcheck | Check network/SPIRE Server status |
| Vault PKI errors | Vault unsealed/available? | vault status | Unseal Vault or check availability |
| cert-manager stuck | DNS/HTTP challenge failing | kubectl describe certificaterequest | Check DNS records, ingress |
| CRL too large | Not tidying revoked certs | vault read pki/crl | Run `vault write pki/tidy` |
| Certificate not trusted | Wrong CA in trust bundle | Compare CA fingerprints | Update trust bundle with correct CA |

### 14.2 Diagnostic Commands Reference

```bash
# Check certificate details
openssl x509 -in cert.crt -text -noout

# Check certificate expiry
openssl x509 -in cert.crt -noout -enddate
openssl x509 -in cert.crt -noout -checkend 86400  # Check if valid for 24h

# Verify certificate chain
openssl verify -CAfile ca-bundle.pem cert.crt

# Test TLS connection
openssl s_client -connect ncc.narad.io:8443 -showcerts -servername ncc.narad.io

# Test mTLS connection
openssl s_client -connect ncc.narad.io:8443 \
  -cert client.crt -key client.key -CAfile ca-bundle.pem

# Check Vault PKI status
vault read pki/cert/ca_chain
vault list pki/certs

# Check SPIRE status
spire-server agent list
spire-server entry show

# Check cert-manager status
kubectl get certificates -A
kubectl get certificaterequests -A
kubectl get orders -A

# Check certificate in Kubernetes secret
kubectl get secret ncc-server-tls -n narad-prod -o jsonpath='{.data.tls\.crt}' | base64 -d | openssl x509 -text -noout
```

### 14.3 Quick Recovery Procedures

**Agent Certificate Recovery:**

```bash
# Agent lost its SVID
systemctl stop narad-agent
rm -rf /run/spire/agent/*
narad agent register --bootstrap-token <new-token> --force
systemctl start narad-agent
```

**Server Certificate Recovery:**

```bash
# Server certificate expired without replacement
vault write pki/issue/server common_name="ncc-primary.narad.svc" ttl="2160h" > recovery.json
jq -r '.data.certificate' recovery.json > /etc/narad/tls/ncc-server.crt
jq -r '.data.private_key' recovery.json > /etc/narad/tls/ncc-server.key
systemctl reload ncc-server
```

**Trust Bundle Recovery:**

```bash
# Force trust bundle update
spire-agent api fetch x509 -socketPath /run/spire/agent.sock
cp /run/spire/bundle.pem /etc/narad/tls/trust-bundle.pem
```

---

## Appendix A: Certificate Expiry Calendar

| Certificate | Issued | Expires | Renewal Due | Owner |
|------------|--------|---------|-------------|-------|
| Root CA | 2024-01-01 | 2034-01-01 | 2032-01-01 | Security Lead |
| Intermediate CA | 2024-01-15 | 2029-01-15 | 2028-01-15 | Security Lead |
| SPIRE Trust Domain CA | 2024-01-15 | 2029-01-15 | 2028-01-15 | Security Lead |
| ncc.narad.io | Auto-renewing | 90 days from issue | Day 60 | DevOps Team |
| ssoc.narad.io | Auto-renewing | 90 days from issue | Day 60 | DevOps Team |
| api.narad.io | Auto-renewing | 90 days from issue | Day 60 | DevOps Team |

## Appendix B: Certificate Compliance Checklist

- [ ] Root CA stored in HSM with M-of-N key shares
- [ ] Intermediate CA keys stored in Vault with appropriate policies
- [ ] All leaf certificates use ECDSA (no RSA except Root CA)
- [ ] Agent SVIDs never stored on disk
- [ ] All server certificates have SANs matching service identities
- [ ] CRL updated every 24 hours (intermediate CA)
- [ ] OCSP available for all publicly-facing certificates
- [ ] cert-manager configured for all Ingress endpoints
- [ ] Trust bundle distribution automated
- [ ] Certificate expiry monitoring alerts configured
- [ ] Certificate rotation procedures documented and tested
- [ ] Emergency revocation procedure practiced (tabletop exercise)
- [ ] Backup and recovery procedure for Root CA tested annually

---

**Document Maintainer:** Security Architecture Team
**Review Cycle:** Quarterly
**Next Review:** October 2026
