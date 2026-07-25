# Narad Security Testing Specification

## Table of Contents

1. [Security Test Types](#security-test-types)
2. [OWASP Top 10 Coverage](#owasp-top-10-coverage)
3. [Authentication Testing Scenarios](#authentication-testing-scenarios)
4. [Authorization Testing Scenarios](#authorization-testing-scenarios)
5. [Encryption Validation](#encryption-validation)
6. [Secrets Management Testing](#secrets-management-testing)
7. [API Security Testing](#api-security-testing)
8. [Dependency Vulnerability Scanning](#dependency-vulnerability-scanning)
9. [Security Test Schedule](#security-test-schedule)
10. [Tools](#tools)

---

## Security Test Types

### Test Type Matrix

| Test Type | Acronym | Description | Scope | Timing | Ownership |
|-----------|---------|-------------|-------|--------|-----------|
| **Static Application Security Testing** | SAST | Source code analysis for vulnerabilities without execution | All source code (Go, TypeScript, YAML, Dockerfile) | Every commit / PR | CI pipeline + Developers |
| **Dynamic Application Security Testing** | DAST | Runtime testing of running application for vulnerabilities | Running application (staging environment) | Weekly | Security Engineer |
| **Software Composition Analysis** | SCA | Dependency and library vulnerability scanning | All third-party dependencies | Every commit + Daily | CI pipeline |
| **Container Image Scanning** | - | Vulnerability scanning of Docker images | All built container images | Every build | CI pipeline |
| **Infrastructure as Code Scanning** | IaC Scan | Security scanning of Terraform, Helm, Kubernetes manifests | All IaC files | Every commit | CI pipeline |
| **Secrets Detection** | - | Scan for hardcoded secrets, keys, tokens | All source code, config files, git history | Every commit + Pre-commit hook | Developers + CI |
| **Penetration Testing** | Pen Test | Manual and automated exploitation attempts | Running application | Quarterly (external firm) + Annually (internal) | External security firm + Internal team |
| **API Security Testing** | - | Focused testing of API endpoints for common vulnerabilities | All API endpoints | Weekly (automated) + Per release (manual) | Security Engineer + QA |
| **Authentication Testing** | - | Testing auth flows, session management, MFA | Auth module | Per release | Security Engineer |
| **Authorization Testing** | - | RBAC enforcement, privilege escalation attempts | All modules with RBAC | Per release | Security Engineer |
| **Encryption Validation** | - | Verify encryption at rest, in transit, key management | Data layer, network, secrets | Per release | Security Engineer |
| **Fuzzing** | - | Automated input fuzzing for crash/bug detection | API endpoints, file parsers | Monthly | Security Engineer |

### Security Testing Depth by Component

| Component | SAST | DAST | SCA | Image Scan | IaC Scan | Pen Test | Fuzzing |
|-----------|------|------|-----|------------|----------|----------|---------|
| NCC (Go backend) | Deep | Deep | Deep | Deep | - | Deep | Deep |
| Agent (Rust) | Deep | Shallow | Deep | Deep | - | Medium | Medium |
| Frontend (React/TS) | Deep | Shallow | Deep | - | - | Shallow | - |
| Database (PostgreSQL) | - | Shallow | - | - | Deep | Medium | - |
| Redis | - | - | - | - | Deep | Shallow | - |
| MinIO | - | - | - | - | Deep | Shallow | - |
| Kubernetes Manifests | - | - | - | - | Deep | Shallow | - |
| Helm Charts | - | - | - | - | Deep | Shallow | - |
| Dockerfiles | Shallow | - | - | Deep | Deep | - | - |
| Terraform Modules | - | - | - | - | Deep | - | - |
| CI/CD Pipelines | Shallow | - | - | - | Deep | Shallow | - |

---

## OWASP Top 10 Coverage

### OWASP Top 10 (2021) Coverage Matrix

| # | Category | Risk | Covered By | Test Approach | Validation |
|---|----------|------|-----------|---------------|------------|
| **A01** | Broken Access Control | High | SAST + DAST + Pen Test | RBAC matrix testing, IDOR checks, direct object reference tests | Per-sprint auth testing |
| **A02** | Cryptographic Failures | High | SAST + Manual Review + Pen Test | Encryption at rest/transit verification, weak cipher detection, key management audit | Per-release crypto audit |
| **A03** | Injection | High | SAST + DAST + Fuzzing | SQL injection, NoSQL injection, command injection, template injection | Every commit (SAST) + Weekly (DAST) |
| **A04** | Insecure Design | Medium | Threat Modeling + SAST + Manual Review | Architecture review, threat modeling sessions, design patterns check | Per-major-feature |
| **A05** | Security Misconfiguration | Medium | IaC Scan + SAST + DAST | Config hardening, CORS validation, header checks, verbose error checks | Every commit (IaC) + Weekly (DAST) |
| **A06** | Vulnerable and Outdated Components | High | SCA + Image Scan | Dependency scanning, CVE database check, SBOM generation | Every commit + Daily |
| **A07** | Identification and Authentication Failures | High | DAST + Pen Test + Manual | Brute force testing, session fixation, weak password policy, MFA bypass | Per-release auth testing |
| **A08** | Software and Data Integrity Failures | Medium | SAST + Image Scan | Deserialization checks, signature verification, CI/CD integrity | Every build |
| **A09** | Security Logging and Monitoring Failures | Medium | Manual Review + Pen Test | Audit log completeness, log injection, sensitive data in logs | Per-release review |
| **A10** | Server-Side Request Forgery (SSRF) | Medium | DAST + Pen Test | URL validation bypass, internal network access attempts | Weekly (DAST) + Quarterly (Pen) |

### OWASP ASVS Alignment

Narad targets **OWASP ASVS Level 2** compliance for all components and **Level 3** for auth and crypto components:

| ASVS Chapter | Level | Coverage |
|-------------|-------|----------|
| V1: Architecture, Design, Threat Modeling | L2 | Yes |
| V2: Authentication | L3 | Yes |
| V3: Session Management | L2 | Yes |
| V4: Access Control | L2 | Yes |
| V5: Validation, Sanitization, Encoding | L2 | Yes |
| V6: Stored Cryptography | L3 | Yes |
| V7: Error Handling and Logging | L2 | Yes |
| V8: Data Protection | L2 | Yes |
| V9: Communication | L2 | Yes |
| V10: Malicious Code | L2 | Yes |
| V11: Business Logic | L1 | Yes |
| V12: Files and Resources | L2 | Yes |
| V13: API and Web Service | L2 | Yes |
| V14: Configuration | L2 | Yes |

---

## Authentication Testing Scenarios

### Test Scenarios

| ID | Scenario | Test Type | Priority | Tool |
|----|----------|-----------|----------|------|
| SEC-AUTH-01 | Brute force protection - account lockout after N failed attempts | DAST | P0 | Custom script / Burp Suite |
| SEC-AUTH-02 | Brute force protection - rate limiting on login endpoint | DAST | P0 | Custom script |
| SEC-AUTH-03 | JWT token validation - expired token rejection | Unit + Integration | P0 | Custom test |
| SEC-AUTH-04 | JWT token validation - tampered token rejection | Unit + Integration | P0 | Custom test |
| SEC-AUTH-05 | JWT token validation - token from different issuer rejected | Unit | P1 | Custom test |
| SEC-AUTH-06 | JWT token validation - algorithm confusion attack (none alg) | Unit | P0 | Custom test |
| SEC-AUTH-07 | JWT token validation - HS256 vs RS256 confusion | Unit | P0 | Custom test |
| SEC-AUTH-08 | Session fixation prevention | DAST | P1 | OWASP ZAP |
| SEC-AUTH-09 | Concurrent session limits enforced | Integration | P1 | Custom test |
| SEC-AUTH-10 | Password policy enforcement (length, complexity, history) | Unit + API | P0 | Custom test |
| SEC-AUTH-11 | Password reset flow - token single-use | API | P0 | Custom test |
| SEC-AUTH-12 | Password reset flow - token expiry | API | P1 | Custom test |
| SEC-AUTH-13 | Password reset flow - enumeration prevention | API | P1 | Custom test |
| SEC-AUTH-14 | Email verification flow completeness | API | P1 | Custom test |
| SEC-AUTH-15 | MFA enforcement for admin accounts | API + E2E | P1 | Custom test |
| SEC-AUTH-16 | OAuth/OIDC flow integrity (if applicable) | Integration | P2 | Custom test |
| SEC-AUTH-17 | API key authentication - key rotation | Integration | P1 | Custom test |
| SEC-AUTH-18 | API key authentication - scope validation | Integration | P1 | Custom test |
| SEC-AUTH-19 | Agent token authentication - token uniqueness | Unit | P0 | Custom test |
| SEC-AUTH-20 | Agent token authentication - token revocation | Integration | P0 | Custom test |
| SEC-AUTH-21 | Cookie security attributes (HttpOnly, Secure, SameSite) | DAST | P1 | OWASP ZAP |
| SEC-AUTH-22 | Logout invalidates all sessions/tokens | Integration | P1 | Custom test |
| SEC-AUTH-23 | Password stored as bcrypt (cost >= 12) | Unit + Code Review | P0 | Manual |
| SEC-AUTH-24 | No credentials in URLs or query parameters | SAST + Code Review | P0 | Semgrep |

### Authentication Test Data

```json
{
  "valid_credentials": {
    "email": "test-admin@narad-test.internal",
    "password": "TestPass123!@#"
  },
  "invalid_credentials": [
    {"email": "test-admin@narad-test.internal", "password": "wrongpass"},
    {"email": "nonexistent@narad-test.internal", "password": "TestPass123!@#"},
    {"email": "", "password": "TestPass123!@#"},
    {"email": "test-admin@narad-test.internal", "password": ""},
    {"email": "' OR '1'='1", "password": "' OR '1'='1"},
    {"email": "<script>alert(1)</script>", "password": "TestPass123!@#"}
  ],
  "tokens": {
    "valid_jwt": "eyJhbGciOiJIUzI1NiIs...",
    "expired_jwt": "eyJhbGciOiJIUzI1NiIs...",
    "tampered_jwt": "eyJhbGciOiJIUzI1NiIs...",
    "none_alg_jwt": "eyJhbGciOiJub25lIiw...",
    "different_issuer_jwt": "eyJhbGciOiJIUzI1NiIs..."
  },
  "password_reset": {
    "valid_token": "reset-token-abc-123",
    "expired_token": "reset-token-expired-456",
    "used_token": "reset-token-used-789"
  }
}
```

### Automated Authentication Security Tests (Playwright)

```typescript
import { test, expect } from '@playwright/test';

test.describe('Authentication Security', () => {

  test('SEC-AUTH-01: Account lockout after 5 failed attempts', async ({ request }) => {
    const email = 'lockout-test@narad-test.internal';
    const wrongPassword = 'wrong-password';

    for (let i = 0; i < 6; i++) {
      const response = await request.post('/api/v1/auth/login', {
        data: { email, password: wrongPassword },
      });
      if (i < 5) {
        expect(response.status()).toBe(401);
      } else {
        expect(response.status()).toBe(423); // Locked
        const body = await response.json();
        expect(body.error).toContain('account locked');
      }
    }
  });

  test('SEC-AUTH-03: Expired JWT token is rejected', async ({ request }) => {
    const response = await request.get('/api/v1/agents', {
      headers: {
        Authorization: 'Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2MDAwMDAwMDAsInN1YiI6InRlc3QtdXNlciJ9.expired',
      },
    });
    expect(response.status()).toBe(401);
    const body = await response.json();
    expect(body.error).toContain('token expired');
  });

  test('SEC-AUTH-06: JWT with "none" algorithm is rejected', async ({ request }) => {
    const noneAlgToken = 'eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJzdWIiOiJ0ZXN0LXVzZXIifQ.';
    const response = await request.get('/api/v1/agents', {
      headers: { Authorization: `Bearer ${noneAlgToken}` },
    });
    expect(response.status()).toBe(401);
  });

  test('SEC-AUTH-10: Weak passwords are rejected', async ({ request }) => {
    const weakPasswords = ['short', 'nouppercase123!', 'NOLOWERCASE123!', 'NoDigits!@#', 'NoSpecialChar1'];

    for (const password of weakPasswords) {
      const response = await request.post('/api/v1/auth/register', {
        data: {
          email: `test-${Date.now()}@narad-test.internal`,
          password,
          name: 'Test User',
        },
      });
      expect(response.status()).toBe(422);
      const body = await response.json();
      expect(body.error).toContain('password');
    }
  });

  test('SEC-AUTH-23: Password is not returned in API responses', async ({ request }) => {
    const response = await request.post('/api/v1/auth/login', {
      data: {
        email: 'test-admin@narad-test.internal',
        password: 'TestPass123!@#',
      },
    });
    expect(response.status()).toBe(200);
    const body = await response.json();
    expect(body).not.toHaveProperty('password');
    expect(body).not.toHaveProperty('password_hash');
    expect(body).not.toHaveProperty('encrypted_password');
    expect(JSON.stringify(body)).not.toContain('TestPass123');
  });

});
```

---

## Authorization Testing Scenarios

### RBAC Matrix

| Role | Create Org | Manage Users | Register Agents | Create Tasks | View All Tasks | Modify Config | View Audit Logs | Manage Billing |
|------|-----------|-------------|-----------------|-------------|---------------|---------------|-----------------|---------------|
| **Super Admin** | Yes | Yes (all) | Yes | Yes | Yes | Yes | Yes | Yes |
| **Org Admin** | No | Yes (org) | Yes | Yes | Yes (org) | Yes (org) | Yes (org) | Yes (org) |
| **Operator** | No | No | Yes | Yes | Yes (org) | No | No | No |
| **Viewer** | No | No | No | No | Yes (org) | No | No | No |
| **Agent** | No | No | No | No | No | No | No | No |

### Authorization Test Scenarios

| ID | Scenario | Role | Action | Expected | Priority |
|----|----------|------|--------|----------|----------|
| SEC-AUTHZ-01 | Viewer cannot create tasks | Viewer | POST /api/v1/tasks | 403 Forbidden | P0 |
| SEC-AUTHZ-02 | Viewer cannot register agents | Viewer | POST /api/v1/agents | 403 Forbidden | P0 |
| SEC-AUTHZ-03 | Viewer cannot modify configuration | Viewer | PUT /api/v1/config | 403 Forbidden | P0 |
| SEC-AUTHZ-04 | Operator cannot modify configuration | Operator | PUT /api/v1/config | 403 Forbidden | P0 |
| SEC-AUTHZ-05 | Operator cannot manage users | Operator | POST /api/v1/users | 403 Forbidden | P0 |
| SEC-AUTHZ-06 | Org Admin cannot access other org data | Org Admin A | GET /api/v1/orgs/org-B/tasks | 403 Forbidden | P0 |
| SEC-AUTHZ-07 | Org Admin cannot create organization | Org Admin | POST /api/v1/orgs | 403 Forbidden | P0 |
| SEC-AUTHZ-08 | IDOR: Cannot access task of another org | Org Admin A | GET /api/v1/tasks/{task-in-org-B} | 404 Not Found | P0 |
| SEC-AUTHZ-09 | IDOR: Cannot access agent of another org | Org Admin A | POST /api/v1/agents/{agent-in-org-B}/command | 404 Not Found | P0 |
| SEC-AUTHZ-10 | IDOR: Cannot modify user of another org | Org Admin A | PATCH /api/v1/users/{user-in-org-B} | 403 Forbidden | P0 |
| SEC-AUTHZ-11 | Unauthenticated cannot access any API | None | GET /api/v1/agents | 401 Unauthorized | P0 |
| SEC-AUTHZ-12 | Unauthenticated cannot access health deep | None | GET /api/v1/health/deep | 401 Unauthorized | P1 |
| SEC-AUTHZ-13 | Unauthenticated CAN access health live | None | GET /api/v1/health/live | 200 OK | P2 |
| SEC-AUTHZ-14 | Horizontal escalation: User A cannot modify User B | User A | PATCH /api/v1/users/user-B | 403 Forbidden | P0 |
| SEC-AUTHZ-15 | Vertical escalation: Viewer attempts admin endpoint | Viewer | POST /api/v1/admin/users | 403 Forbidden | P0 |
| SEC-AUTHZ-16 | Agent token permits only agent endpoints | Agent token | GET /api/v1/users | 403 Forbidden | P0 |
| SEC-AUTHZ-17 | Expired session cannot access authorized resources | Expired user | GET /api/v1/tasks | 401 Unauthorized | P0 |
| SEC-AUTHZ-18 | Token of deleted user is rejected | Deleted user | GET /api/v1/tasks | 401 Unauthorized | P0 |
| SEC-AUTHZ-19 | API key with wrong scope cannot access endpoint | API key (read) | POST /api/v1/tasks | 403 Forbidden | P1 |
| SEC-AUTHZ-20 | Rate-limited user cannot bypass via header manipulation | User | Add X-Forwarded-For: 1.2.3.4 | Rate limit still applies | P1 |

### Authorization Test Automation Example

```typescript
test.describe('Authorization - RBAC Enforcement', () => {

  test('SEC-AUTHZ-01: Viewer cannot create tasks', async ({ request }) => {
    const viewerToken = await getToken('viewer@narad-test.internal', 'password');
    const response = await request.post('/api/v1/tasks', {
      headers: { Authorization: `Bearer ${viewerToken}` },
      data: { name: 'test-task', type: 'shell', config: { command: 'echo hi' } },
    });
    expect(response.status()).toBe(403);
  });

  test('SEC-AUTHZ-06: Cross-org data isolation', async ({ request }) => {
    const orgAToken = await getToken('admin@org-a.narad-test.internal', 'password');
    const orgBToken = await getToken('admin@org-b.narad-test.internal', 'password');

    // Create a task in Org B
    const createRes = await request.post('/api/v1/tasks', {
      headers: { Authorization: `Bearer ${orgBToken}` },
      data: { name: 'org-b-task', type: 'shell', config: { command: 'echo hi' } },
    });
    const taskId = (await createRes.json()).id;

    // Org A admin tries to access Org B task
    const accessRes = await request.get(`/api/v1/tasks/${taskId}`, {
      headers: { Authorization: `Bearer ${orgAToken}` },
    });
    expect(accessRes.status()).toBe(404); // Not 403 - don't reveal existence
  });

  test('SEC-AUTHZ-14: Horizontal privilege escalation', async ({ request }) => {
    const userAToken = await getToken('user-a@narad-test.internal', 'password');
    const userBId = 'user-b-uuid';

    const response = await request.patch(`/api/v1/users/${userBId}`, {
      headers: { Authorization: `Bearer ${userAToken}` },
      data: { name: 'Hacked Name' },
    });
    expect(response.status()).toBe(403);
  });

  test('SEC-AUTHZ-16: Agent token cannot access user endpoints', async ({ request }) => {
    const agentToken = 'agent-token-xxxx';

    const response = await request.get('/api/v1/users', {
      headers: { Authorization: `Bearer ${agentToken}` },
    });
    expect(response.status()).toBe(403);
  });

});
```

---

## Encryption Validation

### Encryption Validation Checklist

| ID | Validation | Scope | Method | Frequency |
|----|-----------|-------|--------|-----------|
| SEC-ENC-01 | TLS 1.2+ enforced (no SSLv3, TLS 1.0, TLS 1.1) | NCC, Ingress, PostgreSQL, Redis | Automated scan + manual verification | Weekly |
| SEC-ENC-02 | Strong cipher suites only (no RC4, DES, 3DES, EXPORT) | NCC, Ingress | `sslscan`, `testssl.sh` | Weekly |
| SEC-ENC-03 | HSTS header present with max-age >= 1 year | NCC API responses | Automated header check | Every commit |
| SEC-ENC-04 | Certificate validity (not expired, correct domain) | All TLS endpoints | Automated monitoring | Daily |
| SEC-ENC-05 | Certificate chain is valid and trusted | All TLS endpoints | `openssl s_client -verify` | Weekly |
| SEC-ENC-06 | Database connection uses TLS (sslmode=require or higher) | PostgreSQL | Connection string verification | Every deploy |
| SEC-ENC-07 | Redis connection uses TLS (if supported) or runs in isolated network | Redis | Config verification | Every deploy |
| SEC-ENC-08 | Agent gRPC uses mTLS (mutual TLS) | Agent ↔ NCC | gRPC config verification | Every deploy |
| SEC-ENC-09 | Passwords hashed with bcrypt (cost >= 12) | User passwords | Code review + unit test | Every commit |
| SEC-ENC-10 | JWT signed with HMAC-SHA256 or RS256 (HS256 min) | JWT tokens | Unit test | Every commit |
| SEC-ENC-11 | AES-256-GCM used for data encryption at rest | Artifact storage, backup | Code review | Per release |
| SEC-ENC-12 | Encryption keys never logged or exposed in errors | All components | SAST rules + code review | Every commit |
| SEC-ENC-13 | Forward secrecy supported (ECDHE key exchange) | All TLS endpoints | `sslscan` | Monthly |
| SEC-ENC-14 | HTTP → HTTPS redirect enforced | Ingress/Nginx | Automated test | Every deploy |
| SEC-ENC-15 | Secure cookies (HttpOnly, Secure, SameSite=Strict) | All cookies | Response header check | Every deploy |

### TLS Configuration Validation

```bash
#!/bin/bash
# TLS validation script

ENDPOINTS=(
  "ncc.narad.example.com:443"
  "ncc.narad.example.com:9090"  # gRPC
)

for endpoint in "${ENDPOINTS[@]}"; do
  echo "=== Testing: $endpoint ==="

  # Check TLS version
  for version in ssl3 tls1 tls1_1 tls1_2 tls1_3; do
    result=$(echo | openssl s_client -connect "$endpoint" -"$version" 2>&1)
    if echo "$result" | grep -q "CONNECTED"; then
      if [[ "$version" == "ssl3" || "$version" == "tls1" || "$version" == "tls1_1" ]]; then
        echo "  FAIL: $version is enabled (should be disabled)"
      else
        echo "  PASS: $version is enabled (acceptable)"
      fi
    fi
  done

  # Check cipher suites
  ciphers=$(nmap --script ssl-enum-ciphers -p "${endpoint##*:}" "${endpoint%:*}" | grep -E "TLSv1\.[23]")
  echo "  Cipher suites found: $(echo "$ciphers" | wc -l)"

  # Check certificate expiry
  expiry=$(echo | openssl s_client -servername "${endpoint%:*}" -connect "$endpoint" 2>/dev/null | \
    openssl x509 -noout -enddate 2>/dev/null | cut -d= -f2)
  echo "  Certificate expires: $expiry"
done
```

### Encryption at Rest Validation

```go
func TestEncryptionAtRest(t *testing.T) {
    t.Run("SEC-ENC-11: AES-256-GCM for artifact encryption", func(t *testing.T) {
        plaintext := []byte("sensitive artifact data")
        key := generateKey(32) // 256-bit key

        ciphertext, err := encryptAES256GCM(plaintext, key)
        require.NoError(t, err)
        require.NotEqual(t, plaintext, ciphertext)

        // Verify decryption works
        decrypted, err := decryptAES256GCM(ciphertext, key)
        require.NoError(t, err)
        require.Equal(t, plaintext, decrypted)

        // Verify wrong key fails
        wrongKey := generateKey(32)
        _, err = decryptAES256GCM(ciphertext, wrongKey)
        require.Error(t, err)

        // Verify ciphertext appears random (not plaintext)
        require.False(t, bytes.Contains(ciphertext, plaintext))
    })

    t.Run("SEC-ENC-09: Passwords hashed with bcrypt cost >= 12", func(t *testing.T) {
        password := "TestPassword123!@#"

        hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
        require.NoError(t, err)

        // Verify cost
        cost, err := bcrypt.Cost(hash)
        require.NoError(t, err)
        require.GreaterOrEqual(t, cost, 12)

        // Verify verification works
        err = bcrypt.CompareHashAndPassword(hash, []byte(password))
        require.NoError(t, err)

        // Verify wrong password fails
        err = bcrypt.CompareHashAndPassword(hash, []byte("WrongPassword"))
        require.Error(t, err)
    })
}
```

---

## Secrets Management Testing

### Secrets Testing Checklist

| ID | Test | Method | Priority |
|----|------|--------|----------|
| SEC-SEC-01 | No hardcoded secrets in source code | SAST + Pre-commit hook | P0 |
| SEC-SEC-02 | No secrets in git history | `trufflehog`, `git-secrets` scan | P0 |
| SEC-SEC-03 | No secrets in Docker image layers | Image scan (`trivy`, `dockle`) | P0 |
| SEC-SEC-04 | No secrets in log output | Log inspection (Loki queries) | P0 |
| SEC-SEC-05 | No secrets in API error responses | API test | P0 |
| SEC-SEC-06 | No secrets in environment variable listing | API test | P1 |
| SEC-SEC-07 | Kubernetes secrets encrypted at rest | IaC verification | P0 |
| SEC-SEC-08 | Secrets injected via Kubernetes Secrets (not ConfigMap) | IaC scan | P0 |
| SEC-SEC-09 | External Secrets Operator / Vault integration working | Integration test | P1 |
| SEC-SEC-10 | Secrets rotation procedure works | Manual test | P1 |
| SEC-SEC-11 | Old secrets invalidated after rotation | Integration test | P1 |
| SEC-SEC-12 | Secret values masked in debug endpoints | API test | P1 |

### Secrets Detection Rules (Semgrep)

```yaml
rules:
  - id: hardcoded-jwt-secret
    patterns:
      - pattern-either:
          - pattern: |
              $SECRET = "..."
          - pattern: |
              JWT_SECRET=...
    message: "Hardcoded JWT secret detected. Use environment variables or secret manager."
    severity: ERROR

  - id: hardcoded-password
    patterns:
      - pattern-either:
          - pattern: password = "..."
          - pattern: passwd = "..."
          - pattern: PASSWORD=...
    message: "Hardcoded password detected."
    severity: ERROR

  - id: hardcoded-api-key
    patterns:
      - pattern-either:
          - pattern: api_key = "..."
          - pattern: API_KEY=...
          - pattern: apikey: "..."
    message: "Hardcoded API key detected."
    severity: ERROR

  - id: aws-access-key
    patterns:
      - pattern-regex: 'AKIA[0-9A-Z]{16}'
    message: "AWS Access Key ID detected."
    severity: ERROR

  - id: private-key
    patterns:
      - pattern-regex: '-----BEGIN (RSA|EC|DSA|OPENSSH) PRIVATE KEY-----'
    message: "Private key detected in source."
    severity: ERROR
```

### Pre-Commit Hook

```bash
#!/bin/bash
# .git/hooks/pre-commit

echo "Running secrets scan..."

# trufflehog scan
trufflehog git file://. --since-commit HEAD --no-update --fail 2>/dev/null
if [ $? -ne 0 ]; then
    echo "ERROR: Secrets detected in commit. Aborting."
    exit 1
fi

# git-secrets scan
git secrets --scan
if [ $? -ne 0 ]; then
    echo "ERROR: Secrets detected by git-secrets. Aborting."
    exit 1
fi

echo "Secrets scan passed."
exit 0
```

---

## API Security Testing

### API Security Test Scenarios

| ID | Scenario | Attack Vector | Method | Priority |
|----|----------|--------------|--------|----------|
| SEC-API-01 | SQL Injection in query parameters | `?status='; DROP TABLE users;--` | DAST + Manual | P0 |
| SEC-API-02 | SQL Injection in JSON body | `{"name": "'; DROP TABLE tasks;--"}` | DAST + Manual | P0 |
| SEC-API-03 | NoSQL Injection (if MongoDB used) | `{"$gt": ""}` | Manual | P1 |
| SEC-API-04 | Command injection in shell task | `{"command": "echo hello; rm -rf /"}` | Manual | P0 |
| SEC-API-05 | Path traversal in file operations | `../../../etc/passwd` | DAST + Manual | P0 |
| SEC-API-06 | XXE (XML External Entity) injection | `<!ENTITY xxe SYSTEM "file:///etc/passwd">` | Manual | P1 |
| SEC-API-07 | Mass assignment vulnerability | `{"role": "super_admin"}` on user update | API test | P0 |
| SEC-API-08 | Parameter pollution | `?status=active&status=admin` | API test | P1 |
| SEC-API-09 | Content-Type validation bypass | Send XML with Content-Type: application/json | API test | P1 |
| SEC-API-10 | Large payload DoS | >10MB JSON body | API test | P1 |
| SEC-API-11 | Slowloris / Slow HTTP attack | Slow headers, slow body | DAST | P1 |
| SEC-API-12 | Rate limit bypass attempts | X-Forwarded-For spoofing | API test | P1 |
| SEC-API-13 | CORS misconfiguration | Cross-origin requests from attacker domain | DAST | P1 |
| SEC-API-14 | GraphQL introspection (if applicable) | `{__schema{types{name}}}` | Manual | P1 |
| SEC-API-15 | GraphQL depth/batching attack | Deeply nested query | Manual | P1 |
| SEC-API-16 | Sensitive data exposure in responses | Check all endpoints for password, token, key | Automated scan | P0 |
| SEC-API-17 | HTTP method override | POST with X-HTTP-Method-Override: DELETE | API test | P1 |
| SEC-API-18 | Missing Content-Security-Policy header | Header check | Automated scan | P2 |
| SEC-API-19 | Missing X-Content-Type-Options header | Header check | Automated scan | P2 |
| SEC-API-20 | Missing X-Frame-Options header | Header check | Automated scan | P2 |

### OWASP ZAP Configuration

```yaml
# ZAP automation plan
env:
  contexts:
    - name: narad-api
      urls:
        - https://ncc-staging.narad.example.com/api/v1/.*
      includePaths:
        - https://ncc-staging.narad.example.com/api/v1/.*
      excludePaths:
        - https://ncc-staging.narad.example.com/api/v1/health/.*
      authentication:
        method: bearer
        parameters:
          token: "${NARAD_TEST_TOKEN}"
      sessionManagement:
        method: header
        parameters:
          Authorization: "Bearer ${NARAD_TEST_TOKEN}"

  jobs:
    - type: passiveScan-config
      parameters:
        maxAlertsPerRule: 10
        scanOnlyInScope: true

    - type: spider
      parameters:
        context: narad-api
        url: https://ncc-staging.narad.example.com/api/v1/
        maxDuration: 30
        maxDepth: 5

    - type: activeScan
      parameters:
        context: narad-api
        policy: API-Minimal
        maxRuleDurationInMins: 1
        maxScanDurationInMins: 60

    - type: report
      parameters:
        template: traditional-json
        reportDir: /zap/reports/
        reportFile: narad-api-scan-report.json

    - type: report
      parameters:
        template: traditional-html
        reportDir: /zap/reports/
        reportFile: narad-api-scan-report.html
```

### Custom API Fuzzing Example

```python
import requests
import random
import string

PAYLOADS = {
    "sql_injection": [
        "' OR '1'='1",
        "'; DROP TABLE users; --",
        "1' UNION SELECT * FROM users--",
        "' OR 1=1 #",
        "admin'--",
    ],
    "xss": [
        "<script>alert(1)</script>",
        "<img src=x onerror=alert(1)>",
        "javascript:alert(1)",
        "\"><script>alert(1)</script>",
    ],
    "path_traversal": [
        "../../../etc/passwd",
        "..\\..\\..\\windows\\system32\\config\\sam",
        "....//....//....//etc/passwd",
    ],
    "command_injection": [
        "; ls -la",
        "| cat /etc/passwd",
        "$(whoami)",
        "`id`",
        "& ping -c 10 127.0.0.1 &",
    ],
    "nosql_injection": [
        '{"$gt": ""}',
        '{"$ne": null}',
        '{"$regex": ".*"}',
    ],
}

BASE_URL = "https://ncc-staging.narad.example.com"
TOKEN = "test-token"

def fuzz_endpoint(method, path, body_fields=None, param_fields=None):
    results = []

    for category, payloads in PAYLOADS.items():
        for payload in payloads:
            headers = {"Authorization": f"Bearer {TOKEN}"}

            if param_fields and method == "GET":
                for field in param_fields:
                    url = f"{BASE_URL}{path}?{field}={payload}"
                    try:
                        r = requests.get(url, headers=headers, timeout=5)
                        results.append({
                            "category": category,
                            "payload": payload,
                            "field": field,
                            "status": r.status_code,
                            "response_len": len(r.text),
                        })
                    except Exception as e:
                        pass

            if body_fields and method in ("POST", "PUT", "PATCH"):
                for field in body_fields:
                    data = {field: payload}
                    try:
                        r = requests.request(method, f"{BASE_URL}{path}",
                            json=data, headers=headers, timeout=5)
                        results.append({
                            "category": category,
                            "payload": payload,
                            "field": field,
                            "status": r.status_code,
                            "response_len": len(r.text),
                        })
                    except Exception as e:
                        pass

    return results

# Fuzz task creation endpoint
results = fuzz_endpoint(
    method="POST",
    path="/api/v1/tasks",
    body_fields=["name", "type", "config.command", "description"]
)

# Analyze results - any 500 response is a potential issue
for r in results:
    if r["status"] >= 500:
        print(f"POTENTIAL ISSUE: {r['category']} payload '{r['payload']}' "
              f"caused {r['status']} on field '{r['field']}'")
```

---

## Dependency Vulnerability Scanning

### Scanning Tools Configuration

| Tool | Scope | Frequency | Severity Threshold |
|------|-------|-----------|-------------------|
| **Trivy** | Docker images, filesystem, git repos | Every build | Fail on CRITICAL, warn on HIGH |
| **Snyk** | Go modules, npm packages | Every commit + Daily | Fail on CRITICAL, warn on HIGH |
| **Dependabot** | Go modules, npm packages, Docker base images | Continuous (PR automation) | Auto-PR for all |
| **govulncheck** | Go standard library and modules | Every commit | Fail on any vulnerability |
| **npm audit** | npm packages | Every commit | Fail on CRITICAL |
| **OSV-Scanner** | Go, npm, container | Weekly | Report all |

### CI Pipeline Integration

```yaml
name: Security Scan

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]
  schedule:
    - cron: '0 6 * * *'  # Daily at 6 AM UTC

jobs:
  dependencies:
    name: Dependency Vulnerability Scan
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4

      # Go vulnerability scan
      - uses: actions/setup-go@v5
        with:
          go-version: "1.23"
      - name: Go Vulnerability Check
        run: |
          go install golang.org/x/vuln/cmd/govulncheck@latest
          govulncheck ./...

      # npm audit
      - uses: actions/setup-node@v4
        with:
          node-version: 20
      - name: npm audit
        run: |
          cd web
          npm ci
          npm audit --audit-level=high
        continue-on-error: true

      # OSV Scanner
      - name: OSV Scanner
        uses: google/osv-scanner-action@v1
        with:
          scan-args: --recursive ./

      # Snyk scan
      - name: Snyk Scan
        uses: snyk/actions/golang@master
        env:
          SNYK_TOKEN: ${{ secrets.SNYK_TOKEN }}
        with:
          args: --severity-threshold=high
        continue-on-error: true

  image-scan:
    name: Container Image Scan
    runs-on: ubuntu-24.04
    needs: [build]
    steps:
      - uses: actions/checkout@v4

      - name: Trivy Scan - NCC Image
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: narad/ncc:${{ github.sha }}
          format: sarif
          output: trivy-ncc.sarif
          severity: CRITICAL,HIGH
          exit-code: 1
          timeout: 10m

      - name: Trivy Scan - Agent Image
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: narad/agent:${{ github.sha }}
          format: sarif
          output: trivy-agent.sarif
          severity: CRITICAL,HIGH
          exit-code: 1
          timeout: 10m

  secrets-scan:
    name: Secrets Detection
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - name: TruffleHog Scan
        uses: trufflesecurity/trufflehog-action@v1
        with:
          path: ./
          base: ${{ github.event.before }}
          head: ${{ github.event.after }}

      - name: Gitleaks Scan
        uses: gitleaks/gitleaks-action@v2
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

### SBOM Generation

```bash
#!/bin/bash
# Generate Software Bill of Materials

VERSION=${1:-latest}

# Go SBOM
go install github.com/anchore/syft/cmd/syft@latest
syft packages dir:. -o spdx-json > sbom-narad-go-${VERSION}.spdx.json

# Docker image SBOM
syft packages docker:narad/ncc:${VERSION} -o spdx-json > sbom-narad-ncc-${VERSION}.spdx.json
syft packages docker:narad/agent:${VERSION} -o spdx-json > sbom-narad-agent-${VERSION}.spdx.json

# Frontend SBOM
cd web
npx @cyclonedx/cyclonedx-npm --output-file ../sbom-narad-web-${VERSION}.json
```

### Dependency Update Policy

| Severity | Action | SLA |
|----------|--------|-----|
| **Critical** | Immediate fix, hotfix release if in production | 24 hours |
| **High** | Fix in next sprint, backport to supported versions | 7 days |
| **Medium** | Fix in next release cycle | 14 days |
| **Low** | Track and fix per regular maintenance | 30 days |
| **Informational** | Review and address if applicable | Next quarter |

---

## Security Test Schedule

### Regular Security Testing Cadence

| Frequency | Activity | Tool | Owner | Duration |
|-----------|----------|------|-------|----------|
| **Every Commit** | SAST (SonarQube) | SonarQube | CI pipeline | ~5 min |
| **Every Commit** | Secrets detection (Semgrep, Gitleaks) | Semgrep, Gitleaks | CI + Pre-commit | ~2 min |
| **Every Commit** | Dependency scan (govulncheck, npm audit) | govulncheck, npm | CI pipeline | ~3 min |
| **Every Build** | Container image scan (Trivy) | Trivy | CI pipeline | ~5 min |
| **Every PR** | IaC security scan (Checkov, tfsec) | Checkov | CI pipeline | ~3 min |
| **Daily** | Full dependency scan (Snyk, OSV-Scanner) | Snyk, OSV | Scheduled CI | ~10 min |
| **Weekly** | DAST scan (OWASP ZAP) | OWASP ZAP | Security Engineer | ~2 hours |
| **Weekly** | TLS/SSL configuration scan | sslscan, testssl.sh | Security Engineer | ~30 min |
| **Per Sprint** | RBAC matrix verification | Custom automated tests | QA + Security | ~2 hours |
| **Per Sprint** | Authentication flow testing | Custom automated tests | Security Engineer | ~1 hour |
| **Per Release** | Full API security test | OWASP ZAP + Custom | Security Engineer | ~4 hours |
| **Per Release** | Encryption validation | Custom + Manual | Security Engineer | ~2 hours |
| **Monthly** | Fuzzing (API endpoints) | Custom fuzzer | Security Engineer | ~4 hours |
| **Quarterly** | External penetration test | External security firm | External firm + Internal | ~2 weeks |
| **Quarterly** | Internal penetration test | Burp Suite + Manual | Internal Security Team | ~1 week |
| **Annually** | Full security audit | External auditor | External auditor | ~4 weeks |
| **Annually** | Red Team exercise | External red team | External firm | ~2 weeks |

### Release Security Gate

Before each major release, the following must be complete:

- [x] All SAST findings reviewed and resolved
- [x] All DAST critical/high findings resolved
- [x] All dependency vulnerabilities at critical/high resolved
- [x] Container images scanned and passed
- [x] All secrets scans clean
- [x] RBAC matrix verified
- [x] Authentication tests passed
- [x] Encryption validated
- [x] API security tests passed
- [x] Penetration test report current (within last 3 months)
- [x] Security acceptance criteria in all user stories met
- [x] CISO or Security Lead sign-off obtained

---

## Tools

### Tool Inventory

| Tool | Category | Version | License | CI Integration | Purpose |
|------|----------|---------|---------|---------------|---------|
| **SonarQube** | SAST | 10.x+ | Community (free) / Enterprise | GitHub Action | Code quality + security analysis |
| **Semgrep** | SAST | 1.70+ | LGPL / Commercial | GitHub Action + Pre-commit | Pattern-based code scanning |
| **OWASP ZAP** | DAST | 2.15+ | Apache 2.0 | GitHub Action + Scheduled | Dynamic application security testing |
| **Burp Suite Pro** | DAST + Manual | 2024.x+ | Commercial | Manual | Professional web app security testing |
| **Trivy** | Image + FS scan | 0.50+ | Apache 2.0 | GitHub Action | Container image vulnerability scanning |
| **Snyk** | SCA | Latest | Commercial (free tier) | GitHub Action | Dependency vulnerability management |
| **Dependabot** | SCA | Built-in | Free (GitHub) | Native GitHub | Automated dependency updates |
| **govulncheck** | Go vuln scan | Latest | BSD-3 | CLI + GitHub Action | Go-specific vulnerability database |
| **npm audit** | npm scan | Built-in | Free | CLI | npm package vulnerability scanning |
| **OSV-Scanner** | SCA | 1.8+ | Apache 2.0 | GitHub Action | Multi-language vulnerability scanning |
| **Checkov** | IaC Scan | 3.2+ | Apache 2.0 | GitHub Action + Pre-commit | Infrastructure as Code security |
| **tfsec** | IaC Scan | 1.28+ | MIT | GitHub Action | Terraform security scanning |
| **TruffleHog** | Secrets | 3.70+ | AGPL | GitHub Action + Pre-commit | Secrets detection in git history |
| **Gitleaks** | Secrets | 8.x+ | MIT | GitHub Action + Pre-commit | Secrets detection |
| **git-secrets** | Secrets | Latest | Apache 2.0 | Pre-commit | AWS-specific secrets detection |
| **sslscan** | TLS/SSL | 2.1+ | GPL-3.0 | CLI (scheduled) | TLS configuration testing |
| **testssl.sh** | TLS/SSL | 3.2+ | GPL-2.0 | CLI (scheduled) | Comprehensive TLS testing |
| **nmap** | Network | 7.94+ | GPL-2.0 | CLI | Network scanning, service detection |
| **Nikto** | Web Server | 2.5+ | GPL-2.0 | CLI (scheduled) | Web server vulnerability scanning |
| **WhatWeb** | Recon | 0.5+ | GPL-2.0 | CLI | Technology fingerprinting |
| **FFUF** | Fuzzing | 2.1+ | MIT | CLI | Web fuzzer (dirs, params, vhosts) |
| **Syft** | SBOM | 1.0+ | Apache 2.0 | GitHub Action | Software Bill of Materials generation |
| **Cosign** | Signing | 2.4+ | Apache 2.0 | GitHub Action | Container image signing and verification |
| **Cosign** | Signing | 2.4+ | Apache 2.0 | GitHub Action | Container image signing |

### Tool Configuration Summary

```bash
# Initialize all security tools in CI environment
make security-setup

# Run full security scan suite
make security-scan

# Individual scans
make security-sast        # SonarQube + Semgrep
make security-dast        # OWASP ZAP
make security-deps        # Snyk + govulncheck + npm audit
make security-image       # Trivy
make security-iac         # Checkov + tfsec
make security-secrets     # TruffleHog + Gitleaks
make security-sbom        # Syft
```

### Security Testing Docker Image

```dockerfile
FROM ubuntu:24.04

RUN apt-get update && apt-get install -y \
    curl wget git python3 python3-pip \
    nmap nikto openssl \
    && rm -rf /var/lib/apt/lists/*

# ZAP
RUN wget -q https://github.com/zaproxy/zaproxy/releases/download/v2.15.0/ZAP_2.15.0_Linux.tar.gz \
    && tar xzf ZAP_2.15.0_Linux.tar.gz -C /opt/ \
    && rm ZAP_2.15.0_Linux.tar.gz

# sslscan
RUN git clone https://github.com/rbsec/sslscan.git /opt/sslscan \
    && cd /opt/sslscan && make static

# Trivy
RUN curl -sfL https://raw.githubusercontent.com/aquasecurity/trivy/main/contrib/install.sh | sh

# Semgrep
RUN pip3 install semgrep

# Custom scripts
COPY scripts/ /opt/security-scripts/
RUN chmod +x /opt/security-scripts/*.sh

WORKDIR /workspace
ENTRYPOINT ["/opt/security-scripts/run-all.sh"]
```
