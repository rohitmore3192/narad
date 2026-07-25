# Narad FAQ — Security

> **Status:** Approved | **Version:** 1.0

### Is Narad SOC 2 compliant?
Security architecture follows SOC 2 principles. Full compliance audit is in progress. Contact security@algoiq.com for current status.

### How are secrets managed?
- JWT secrets: Environment variables (dev), Vault (production)
- API keys: Stored hashed (SHA-256) in database
- Certificates: Vault PKI with automatic rotation
- Database credentials: Dynamic credentials via Vault (1-hour TTL)

### What encryption standards are used?
- Transit: mTLS 1.3 with AES-256-GCM
- At rest: PostgreSQL TDE, encrypted backups
- Secrets: AES-256-GCM, Vault transit engine
- Certificates: RSA 2048-bit minimum

### Can I use SSO/OIDC?
OIDC integration is on the roadmap. Currently supports JWT-based authentication with MFA (TOTP).

### Does Narad log all actions?
Yes. Audit trail logs every API call, RBAC change, agent registration, tunnel creation, and configuration change. Audit logs are immutable (hash-chained) and archived to WORM storage.

### How does rate limiting work?
| Tier | Requests/Minute |
|------|----------------|
| Anonymous | 30 |
| Authenticated User | 300 |
| Agent | 1,000 |
| Admin | 1,000 |
| Internal Service | 5,000 |

### What security headers are set?
- X-Content-Type-Options: nosniff
- X-Frame-Options: DENY
- X-XSS-Protection: 1; mode=block
- Referrer-Policy: strict-origin-when-cross-origin
- Content-Security-Policy
- Strict-Transport-Security (production)

### How do I report a security vulnerability?
Email security@algoiq.com. Response within 24 hours for critical issues.

### Is CSRF protection enabled?
Yes. CSRF tokens (cryptographically random, SHA-256 hashed) are enforced on all mutating requests. Tokens expire after 24 hours.

### What input sanitization is applied?
- HTML escaping on all user inputs
- SQL injection protection via parameterized queries
- Body size limits (10 MB default)
- Script tag removal
- Input truncation at 10 KB
