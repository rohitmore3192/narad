# Narad Encryption Specification

## 1. Overview

Narad implements a comprehensive, defense-in-depth encryption strategy covering data at rest, data in transit, and secrets management. All communication channels are encrypted by default with no plaintext fallback option. Cryptographic operations leverage hardware acceleration (AES-NI, Intel SHA extensions) where available.

### Encryption Domains

| Domain | Technology | Key Management |
|---|---|---|
| **In Transit (Agent-Agent)** | TLS 1.3 + mTLS | Vault PKI (auto-rotate) |
| **In Transit (Agent-NCC)** | TLS 1.3 + mTLS + gRPC | Vault PKI |
| **In Transit (NCC Internal)** | TLS 1.3 between NCC nodes | Vault PKI |
| **At Rest (Config Store)** | AES-256-GCM | Vault Transit Engine |
| **At Rest (Agent Local)** | AES-256-GCM | Per-agent derived key |
| **At Rest (Secrets)** | Vault-native encryption | Vault Barrier |
| **At Rest (Metrics/Logs)** | AES-256-GCM (optional) | Configurable |

---

## 2. Encryption in Transit

### 2.1 TLS 1.3 Configuration (Mandatory Minimum)

```yaml
tls:
  min_version: "1.3"
  max_version: "1.3"
  
  # Cipher suites (TLS 1.3; order is preference)
  cipher_suites:
    - TLS_AES_256_GCM_SHA384
    - TLS_CHACHA20_POLY1305_SHA256
    - TLS_AES_128_GCM_SHA256
  
  # Key exchange groups
  supported_groups:
    - X25519          # ECDH over Curve25519 (preferred: PFS, fast)
    - secp256r1       # NIST P-256 (fallback)
    - secp384r1       # NIST P-384 (high security)
  
  # Signature algorithms (for certificates)
  signature_algorithms:
    - ecdsa_secp256r1_sha256
    - ecdsa_secp384r1_sha384
    - rsa_pss_rsae_sha256
    - rsa_pkcs1_sha256
  
  # Session management
  session_resumption: true       # TLS 1.3 PSK-based
  session_ticket_lifetime: 3600  # 1 hour
  session_ticket_rotation: 600   # Rotate every 10 min
  
  # Anti-Downgrade
  require_tls13: true
  reject_early_data: false       # Accept 0-RTT if configured
```

### 2.2 Cryptographic Properties

| Property | Implementation |
|---|---|
| **Confidentiality** | AES-256-GCM or ChaCha20-Poly1305 (AEAD) |
| **Integrity** | AEAD authentication tag (128-bit) |
| **Authentication** | mTLS with X.509 certificates |
| **Perfect Forward Secrecy** | ECDHE key exchange (X25519 or NIST curves) |
| **Replay Protection** | TLS 1.3 built-in (server nonce) |
| **Downgrade Protection** | TLS 1.3 `downgrade_sentinel` in ServerHello.random |

### 2.3 mTLS Certificate Management

```mermaid
sequenceDiagram
    participant AGENT as Agent
    participant TLS as TLS Layer
    participant CERT_STORE as Certificate Store
    participant VAULT as Vault PKI

    Note over AGENT: Outgoing connection to peer

    AGENT->>TLS: Connect to peer:9443
    TLS->>CERT_STORE: Load client certificate + key
    CERT_STORE->>CERT_STORE: Check cert not expiring (<4 hours)
    
    alt Certificate near expiry
        CERT_STORE-->>AGENT: Trigger async renewal
        AGENT->>VAULT: Renew certificate request
        VAULT->>AGENT: New certificate
    end

    TLS->>TLS: Initiate TLS 1.3 handshake:
    TLS->>TLS:   ClientHello (supported_versions: [1.3])
    TLS->>TLS:   ServerHello + Certificate* + CertificateVerify* + Finished
    TLS->>TLS:   Client Certificate* + CertificateVerify* + Finished
    
    TLS->>TLS: Validate peer certificate:
    TLS->>TLS:   1. Chain to Root CA (trust store)
    TLS->>TLS:   2. Check expiry
    TLS->>TLS:   3. Check revocation (OCSP stapled)
    TLS->>TLS:   4. Verify SPIFFE ID in SAN
    
    TLS-->>AGENT: Connection established (PFS achieved)
```

### 2.4 Certificate Validation Deep Dive

```
// Pseudocode for certificate validation
function validate_peer_certificate(peer_cert, ocsp_response):
    // 1. Complete chain to trusted root
    cert_chain = build_chain(peer_cert, intermediate_certs, root_ca)
    if cert_chain is None:
        return Error("Untrusted certificate chain")
    
    // 2. Expiry check
    now = current_utc_time()
    if now < peer_cert.not_before or now > peer_cert.not_after:
        return Error("Certificate expired or not yet valid")
    
    // 3. Revocation via OCSP stapling
    if ocsp_response is Not None:
        ocsp_status = verify_ocsp(peer_cert, issuer_cert, ocsp_response)
        if ocsp_status == REVOKED:
            return Error("Certificate revoked")
    else:
        // Fallback: check CRL
        crl_status = check_crl(peer_cert)
        if crl_status == REVOKED:
            return Error("Certificate in CRL")
    
    // 4. SPIFFE ID validation
    spiffe_id = extract_san_uri(peer_cert)
    if spiffe_id is None:
        return Error("Missing SPIFFE ID in certificate")
    
    expected_prefix = "spiffe://narad.internal/"
    if not spiffe_id.starts_with(expected_prefix):
        return Error("Invalid trust domain")
    
    // 5. Certificate fingerprint in agent registry
    fingerprint = sha256(peer_cert.der)
    agent_info = agent_registry.lookup(spiffe_id)
    if agent_info is None:
        return Error("Unknown agent")
    
    if agent_info.certificate_fingerprint != fingerprint:
        return Error("Certificate fingerprint mismatch")
    
    // 6. Extended validation for control plane connections
    if dest_is_ncc and peer_cert.ou != "control-plane":
        return Error("Not a control plane certificate")
    
    return Success(spiffe_id, agent_info.roles)
```

---

## 3. Key Rotation Policy

### 3.1 Rotation Schedule

| Key Type | Rotation Interval | Grace Period | Max Age |
|---|---|---|---|
| Agent mTLS Certificate | 24 hours | 1 hour (overlap) | 48 hours |
| NCC Certificate | 7 days | 1 day (overlap) | 14 days |
| JWT Signing Key | 7 days | 1 day (overlap) | 14 days |
| Session Encryption Key (per tunnel) | 1 hour | 5 minutes | 2 hours |
| API Key | 90 days | 7 days | 180 days |
| Root CA | 5 years | 6 months | 10 years |
| Intermediate CA | 1 year | 1 month | 2 years |

### 3.2 Certificate Rotation Process

```mermaid
sequenceDiagram
    participant AGENT as Agent
    participant PEER as Peer Agent
    participant NCC as Control Center

    Note over AGENT: Certificate expires in 4h; rotation triggered

    AGENT->>AGENT: Generate new ECDSA P-256 key pair
    AGENT->>AGENT: Create PKCS#10 CSR with same SPIFFE ID
    AGENT->>NCC: RenewCertificate(csr, current_cert_serial)

    NCC->>NCC: Validate current cert still valid
    NCC->>NCC: Sign CSR (via Vault)
    NCC->>AGENT: { new_certificate, new_serial }

    AGENT->>AGENT: Store new cert + key alongside old

    Note over AGENT: Grace period: old key valid for 1 more hour

    AGENT->>PEER: New TLS connections use NEW cert
    Note over PEER: Old sessions continue with OLD cert (via session tickets)

    Note over AGENT: After grace period (1h)
    AGENT->>AGENT: Remove old key from memory
    AGENT->>NCC: RevokeCertificate(old_serial)
    NCC->>NCC: Mark old cert REVOKED in Vault CRL
```

### 3.3 Zero-Downtime Rotation Properties

```
Requirements for zero-downtime rotation:
  1. New cert issued 4 hours before old cert expires
  2. Both certs valid simultaneously for 1-hour grace period
  3. Agent accepts connections authenticated with EITHER cert during grace period
  4. Existing TLS sessions continue via session tickets (no re-handshake)
  5. New connections use new cert immediately
  6. After grace period, old cert is revoked
```

---

## 4. Supported Cipher Suites

### 4.1 TLS 1.3 Cipher Suites

| Cipher Suite | ID | Algorithm | Key Size | MAC | Use Case |
|---|---|---|---|---|---|
| `TLS_AES_256_GCM_SHA384` | `0x1302` | AES-256-GCM | 256-bit | 128-bit auth tag | Primary; hardware-accelerated |
| `TLS_CHACHA20_POLY1305_SHA256` | `0x1303` | ChaCha20-Poly1305 | 256-bit | 128-bit auth tag | Mobile/IoT; no AES-NI |
| `TLS_AES_128_GCM_SHA256` | `0x1301` | AES-128-GCM | 128-bit | 128-bit auth tag | Performance-sensitive |

### 4.2 Application-Level Encryption (NCP Channel Encryption)

When end-to-end encryption is needed beyond TLS (e.g., multi-hop):

| Algorithm | Mode | Key Size | Nonce Size | RFC |
|---|---|---|---|---|
| AES-256-GCM | AEAD (encrypt-then-MAC) | 256 bits | 96 bits (12 bytes) | NIST SP 800-38D |
| ChaCha20-Poly1305 | AEAD | 256 bits | 96 bits | RFC 8439 |
| AES-256-CBC + HMAC-SHA256 | Encrypt-then-MAC | 256 + 256 bits | 128 bits | NIST SP 800-38A |

### 4.3 Hash Functions

| Function | Output Size | Use Case |
|---|---|---|
| SHA-256 | 256 bits | Certificate fingerprints, message integrity |
| SHA-384 | 384 bits | TLS PRF, higher security operations |
| SHA-512 | 512 bits | Key derivation (HKDF) |
| BLAKE3 | 256 bits | High-performance hashing for integrity checks |

---

## 5. Perfect Forward Secrecy

### 5.1 PFS Guarantees

Narad provides **Perfect Forward Secrecy** at two levels:

| Level | Mechanism | Compromise Impact |
|---|---|---|
| **Transport (TLS)** | ECDHE key exchange (X25519) per session | Past sessions remain secure even if long-term cert key is compromised |
| **Session (Tunnel)** | Per-session key via HKDF from TLS exporter; rotated every 1 hour | Past session data remains secure even if current session key is compromised |

### 5.2 Key Derivation for PFS

```
// After TLS 1.3 handshake completes:
tls_exporter_material = TLS-Exporter(
    label="narad-tunnel-v1",
    context=handshake_transcript_hash,
    length=64  // 512 bits
)

// HKDF-based key derivation with dual ratchet:
initial_key_material = HKDF-Extract(
    salt=zeros(32),           // Initial salt
    ikm=tls_exporter_material // Input key material
)

// Derive keys:
session_enc_key = HKDF-Expand(
    prk=initial_key_material,
    info="narad-session-encryption",
    length=32  // 256 bits for AES-256
)

session_mac_key = HKDF-Expand(
    prk=initial_key_material,
    info="narad-session-mac",
    length=32
)

// Per-message ratchet (Signal Protocol-inspired):
// After each message, ratchet forward:
chain_key[n+1] = HMAC-SHA256(chain_key[n], "narad-ratchet-advance")
message_key[n] = HMAC-SHA256(chain_key[n], "narad-message-key")
// message_key[n] is used exactly once, then discarded
```

### 5.3 Forward Secrecy Chain

```mermaid
flowchart LR
    TLS_SECRET["TLS 1.3 Exporter Secret"] --> HKDF1["HKDF-Extract"]
    HKDF1 --> ROOT_KEY["Root Key"]
    ROOT_KEY --> SESSION_KEYS["Session Encryption + MAC Keys"]
    SESSION_KEYS --> MSG_KEY_1["Message Key 1"]
    MSG_KEY_1 --> MSG_KEY_2["Message Key 2 (ratchet)"]
    MSG_KEY_2 --> MSG_KEY_3["Message Key 3 (ratchet)"]
    
    NOTE1["Each message key used once then destroyed"]
    NOTE2["Compromise of Key N does not reveal Key N-1"]
```

---

## 6. Secrets Management (Vault Integration)

### 6.1 Vault Architecture within Narad

```mermaid
graph TB
    subgraph "HashiCorp Vault Cluster"
        VAULT_ACTIVE["Vault Active Node"]
        VAULT_STANDBY1["Vault Standby Node 1"]
        VAULT_STANDBY2["Vault Standby Node 2"]
        SEAL["Vault Barrier Seal<br/>(Auto-Unseal via Cloud KMS)"]
    end

    subgraph "Narad Control Center"
        VAULT_CLIENT["Vault Client<br/>(Go Vault SDK)"]
        CACHE["Encrypted Token Cache"]
    end

    subgraph "Narad Agent"
        AGENT_CLIENT["Agent Vault Proxy<br/>(via NCC)"]
        AGENT_CACHE["Local Cert/Secret Cache"]
    end

    VAULT_CLIENT -->|"mTLS"| VAULT_ACTIVE
    AGENT_CLIENT -->|"NCC-forwarded"| VAULT_CLIENT
    AGENT_CLIENT --> AGENT_CACHE
```

### 6.2 Supported Vault Engines

| Engine | Mount Path | Purpose |
|---|---|---|
| **PKI** | `narad-pki/` | mTLS certificate issuance and management |
| **Transit** | `narad-transit/` | Encryption-as-a-service for config data at rest |
| **KV v2** | `narad-secrets/` | Static secrets: API keys, bootstrap tokens |
| **Database** | `narad-db/` | Dynamic database credentials |
| **AppRole** | `narad-auth/` | Agent authentication to Vault (via NCC) |

### 6.3 Vault Transit Engine (Encryption at Rest)

```
NCC encrypts sensitive configuration before storing in PostgreSQL:

// Encrypt with Vault Transit Engine
POST /v1/narad-transit/encrypt/narad-config-key
{
  "plaintext": "<base64-encoded config data>",
  "context": "<base64-encoded namespace+service>"
}
Response:
{
  "ciphertext": "vault:v1:<base64-ciphertext-with-key-version>"
}

// Decrypt with Vault Transit Engine
POST /v1/narad-transit/decrypt/narad-config-key
{
  "ciphertext": "vault:v1:<base64-ciphertext>",
  "context": "<base64-encoded namespace+service>"
}
Response:
{
  "plaintext": "<base64-encoded original config data>"
}
```

### 6.4 Encrypted Config Storage Format

```
PostgreSQL table: narad_configs

| Column          | Type      | Description                              |
|-----------------|-----------|------------------------------------------|
| id              | UUID      | Primary key                              |
| namespace       | TEXT      | Logical namespace                        |
| config_key      | TEXT      | Configuration key name                   |
| encrypted_value | BYTEA     | Vault Transit-encrypted config value     |
| version         | INT       | Config version                           |
| created_at      | TIMESTAMP | Creation time                            |
| updated_at      | TIMESTAMP | Last update time                         |
| created_by      | TEXT      | Agent/service that created this config   |

Index: (namespace, config_key) UNIQUE
```

---

## 7. Data Encryption for Stored Configurations

### 7.1 Encryption Layers for Agent-Local Data

```
Agent Local Storage:
  /var/lib/narad/
    agent.key           ← AES-256-GCM encrypted with key from Vault
    agent.cert          ← plaintext (public)
    routing_cache.dat   ← AES-256-GCM encrypted
    session_cache.dat   ← AES-256-GCM encrypted
    metrics.db          ← AES-256-GCM encrypted (optional)
```

### 7.2 Agent Local Key Derivation

```
// Agent derives a local storage key at startup:
host_identifier = SHA256(hostname + machine_id + boot_id)
bootstrap_secret = read_from_file("/etc/narad/bootstrap.key")

// HKDF to derive storage master key
storage_master_key = HKDF(
    salt=host_identifier,
    ikm=bootstrap_secret,
    info="narad-agent-storage-v1",
    length=32  // AES-256
)

// Derive per-file keys:
file_key = HMAC-SHA256(storage_master_key, filename)
nonce = random(12)  // 96-bit nonce for AES-256-GCM
(ciphertext, auth_tag) = AES-256-GCM-Encrypt(file_key, nonce, plaintext, aad=filename)

// Store as: nonce (12 bytes) || ciphertext || auth_tag (16 bytes)
```

### 7.3 Secure Memory Handling

```
Secure memory practices:
  - Cryptographic keys stored in mlock'd memory (not swapped to disk)
  - Key material zeroized after use (explicit memset to zero)
  - Sensitive data never logged (redacted in log messages)
  - Core dumps disabled for agent process
  - Go: use memguard or similar library for key material
  - Rust: use zeroize crate; keys held in secrecy types
```

---

## 8. Cryptographic Module Boundaries

### 8.1 Module Architecture

```mermaid
graph TB
    subgraph "Application Layer"
        AUTH["Authentication"]
        CONFIG["Config Manager"]
        ROUTER["Router"]
    end

    subgraph "Crypto Boundary"
        CRYPTO_SVC["Crypto Service<br/>(Single Entry Point)"]
        
        subgraph "Submodules"
            ENCRYPT["Encryption Module<br/>(AES-GCM, ChaCha20)"]
            SIGN["Signature Module<br/>(ECDSA, Ed25519, RSA)"]
            HASH["Hash Module<br/>(SHA-256/384/512, BLAKE3)"]
            HKDF_MOD["Key Derivation<br/>(HKDF, PBKDF2)"]
            TLS_WRAP["TLS Wrapper<br/>(rustls / Go crypto/tls)"]
            RNG["Secure RNG<br/>(OS CSPRNG)"]
        end
    end

    subgraph "External"
        VAULT_API["Vault API Client"]
        HSM["HSM (Optional)<br/>(PKCS#11)"]
    end

    AUTH --> CRYPTO_SVC
    CONFIG --> CRYPTO_SVC
    ROUTER --> CRYPTO_SVC

    CRYPTO_SVC --> ENCRYPT
    CRYPTO_SVC --> SIGN
    CRYPTO_SVC --> HASH
    CRYPTO_SVC --> HKDF_MOD
    CRYPTO_SVC --> TLS_WRAP
    CRYPTO_SVC --> RNG

    CRYPTO_SVC --> VAULT_API
    CRYPTO_SVC -.->|"Optional Hardware"| HSM
```

### 8.2 Crypto Service Interface

```go
// Go interface for Crypto Service (single entry point)
type CryptoService interface {
    // Encryption
    Encrypt(ctx context.Context, plaintext []byte, keyID string, aad []byte) (*EncryptedData, error)
    Decrypt(ctx context.Context, encrypted *EncryptedData) ([]byte, error)
    
    // Signing
    Sign(ctx context.Context, data []byte, keyID string) (*Signature, error)
    Verify(ctx context.Context, data []byte, sig *Signature, keyID string) (bool, error)
    
    // Key derivation
    DeriveKey(ctx context.Context, ikm []byte, info string, length int) ([]byte, error)
    
    // Hashing
    Hash(ctx context.Context, data []byte, algorithm HashAlgorithm) ([]byte, error)
    HMAC(ctx context.Context, data []byte, key []byte, algorithm HashAlgorithm) ([]byte, error)
    
    // Random
    RandomBytes(ctx context.Context, length int) ([]byte, error)
    
    // TLS
    GetTLSConfig(ctx context.Context, role TLSRole) (*tls.Config, error)
    
    // Key management
    RotateKey(ctx context.Context, keyID string) error
    GetKeyInfo(ctx context.Context, keyID string) (*KeyInfo, error)
}
```

### 8.3 Crypto Boundary Rules

```
Rules enforced at the Crypto Service boundary:

1. All cryptographic operations MUST go through the CryptoService interface
2. No direct access to cryptographic libraries outside this module
3. Key material never leaves the Crypto Service module
4. Key references (keyID) are used throughout the application, never raw keys
5. All encryption uses authenticated encryption (AEAD)
6. All randomness comes from the OS CSPRNG (/dev/urandom or getrandom())
7. Crypto Service is the ONLY place where cryptographic algorithms are configured
8. Algorithm selection is determined by security policy, not callers
```

---

## 9. TLS Session Security

### 9.1 Session Resumption (0-RTT)

```yaml
tls_0rtt:
  enabled: true
  max_early_data_size: 16384      # 16 KB max for 0-RTT data
  anti_replay:
    method: "single-use-ticket"
    max_ticket_age: 300           # 5 minutes
  applications:
    - heartbeat                    # Safe: idempotent
    - metrics_push                 # Safe: idempotent, timestamped
    - route_poll                   # Safe: idempotent poll
  excluded:
    - config_write                 # Unsafe: must not be replayed
    - auth_refresh                 # Unsafe: token refresh
```

### 9.2 Anti-Replay for 0-RTT

```
Server-side 0-RTT replay protection:
  1. Each PSK ticket contains a unique nonce
  2. Server maintains a bloom filter of recently seen nonces
  3. Bloom filter: 1M entries, 0.1% false positive rate
  4. Filter rotated every 5 minutes (new filter, old one expires after 15 min)
  5. If nonce already in filter → reject 0-RTT, require full handshake
  6. If nonce not in filter → accept 0-RTT, add nonce to filter
```

---

## 10. Security Incident Response

### 10.1 Key Compromise Procedures

| Incident | Immediate Action | Recovery |
|---|---|---|
| Agent private key compromised | Revoke cert via Vault CRL; force agent re-bootstrap | Reissue with new key pair; rotate all tunnel session keys |
| NCC signing key compromised | Revoke all JWTs; rotate signing key; all agents re-auth | New signing key; agents refresh tokens |
| Root CA compromised | Emergency CA rotation; reissue ALL certificates | Full PKI rebuild |
| Vault unseal key exposed | Rekey Vault; rotate all secrets | New unseal keys; audit all access |

### 10.2 Emergency Certificate Revocation

```
// Fast-path revocation (bypasses normal workflow)
POST /api/v1/security/emergency-revoke
{
  "reason": "key_compromise",
  "scope": "agent",           // agent | service | datacenter | global
  "target": "agent-uuid-abc", // specific agent or "*" for all
  "operator_approval": ["admin1", "admin2"]  // Requires 2-of-N admin approval
}

Response:
{
  "status": "revoked",
  "affected_certificates": 3,
  "affected_sessions": 127,
  "notification_sent_to": ["agent-uuid-abc"]
}
```

---

## 11. Compliance Standards

| Standard | Narad Alignment |
|---|---|
| **FIPS 140-2** | Algorithm selection supports FIPS mode (GCM only, no ChaCha20) |
| **NIST SP 800-52r2** | TLS guidelines followed; TLS 1.3 with approved cipher suites |
| **SOC 2** | All crypto operations auditable; access logged |
| **GDPR** | Data encryption at rest and in transit; key management documented |
| **PCI DSS** | Strong cryptography (AES-256, TLS 1.3); key rotation |
| **HIPAA** | End-to-end encryption for PHI in transit |

---

## 12. Performance Characteristics

| Operation | Throughput (AES-NI) | Throughput (Software) | Unit |
|---|---|---|---|
| AES-256-GCM Encrypt | 3.5 GB/s | 800 MB/s | Per core |
| ChaCha20-Poly1305 Encrypt | 1.2 GB/s | 1.2 GB/s | Per core |
| TLS 1.3 Handshake (ECDHE) | ~2,000/s | ~500/s | Per core |
| ECDSA P-256 Sign | ~40,000/s | ~10,000/s | Per core |
| ECDSA P-256 Verify | ~20,000/s | ~5,000/s | Per core |
| SHA-256 | 400 MB/s | 200 MB/s | Per core |
| BLAKE3 | 3 GB/s | 1.5 GB/s | Per core |

### 12.1 Optimization Recommendations

```
For maximum performance:
  - Use TLS_AES_256_GCM_SHA384 when AES-NI is available (hardware accelerated)
  - Fall back to TLS_CHACHA20_POLY1305_SHA256 on ARM/Mobile (no AES-NI)
  - Enable session resumption to reduce handshake overhead (~70% reduction)
  - Use BLAKE3 for integrity checks (3x faster than SHA-256)
  - Batch encryption operations where possible
  - Use zero-copy buffer management in the data path
```
