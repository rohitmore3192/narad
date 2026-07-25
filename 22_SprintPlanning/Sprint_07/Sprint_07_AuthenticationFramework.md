# Sprint 07: Authentication Framework

---

## Overview

| Field | Value |
|-------|-------|
| **Sprint Number** | 07 / 30 |
| **Phase** | Phase 2 — Core Build |
| **Sprint Name** | Authentication Framework |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | **86 Hours** |
| **Start Date** | Week 13, Day 1 |
| **End Date** | Week 14, Day 10 |

## Objectives

1. Implement the complete Auth Service with JWT-based authentication, refresh token rotation, and session management.
2. Implement Multi-Factor Authentication (MFA) using TOTP (Time-based One-Time Password) with enrollment, verification, and recovery codes.
3. Build the authentication frontend: login, registration, MFA challenge, password reset, and session management pages.
4. Implement password policies (complexity requirements, history, expiry) and account lockout protection against brute-force attacks.
5. Integrate the Auth Service as the central authentication provider for all other services via JWT validation middleware.
6. Set up secure token storage, HTTP-only cookies, and CSRF protection for the web frontend.

## Dependencies

| Dependency | Source | Status |
|------------|--------|--------|
| Auth Service API specification (OpenAPI) | Sprint 05 | Must be complete |
| Auth Service LLD (class diagrams, sequence diagrams) | Sprint 03 | Must be complete |
| Auth Service database schema (users, sessions, MFA tokens) | Sprint 04 | Must be complete |
| Design System components (Figma library) | Sprint 02 | Must be complete |
| Auth Wireframes (Figma screens) | Sprint 02 | Must be complete |
| Design token specification (for token integration) | Sprint 02 | Must be complete |
| Configuration management (env vars for secrets) | Sprint 04 | Must be complete |

---

## Tasks

| ID | Task | Type | Estimated Hours | Owner |
|----|------|------|-----------------|-------|
| **SP07-T01** | Scaffold Auth Service NestJS project — module structure, TypeORM/Prisma integration, migration execution, stub dependencies (email, notification). Configure JWT module (@nestjs/jwt) with RS256 asymmetric key pair generation | Development | 6h | Sr. Backend Engineer |
| **SP07-T02** | Implement User Registration & Email Verification — `POST /auth/register`: validate input, check email uniqueness (per org), hash password (bcrypt, cost 12), create user with `is_email_verified=false`, generate verification token (signed, 24h expiry), send verification email (stub in dev), `POST /auth/verify-email`: validate token, set `is_email_verified=true` | Development | 8h | Backend Engineer |
| **SP07-T03** | Implement Login & Token Generation — `POST /auth/login`: find user by email+org, verify password, check account lockout, check email verified, generate access token (RS256, 15min expiry) and refresh token (opaque, 256-bit random, 7d expiry), store refresh token hash in DB, return tokens. Set HTTP-only cookie for refresh token on web | Development | 10h | Sr. Backend Engineer |
| **SP07-T04** | Implement Refresh Token Rotation — `POST /auth/refresh`: accept refresh token (cookie or body), validate against DB hash, check expiry, check revocation, issue new access+refresh token pair, invalidate old refresh token, detect refresh token reuse (mark all tokens in family as revoked → force re-login). Implement refresh token family concept | Development | 10h | Sr. Backend Engineer |
| **SP07-T05** | Implement MFA (TOTP) — `POST /auth/mfa/enroll`: generate TOTP secret (Base32), return QR code URI (`otpauth://totp/Narad:{email}?secret=...&issuer=Narad`), return backup codes (8 x 8-char, one-way hashed). `POST /auth/mfa/verify`: validate TOTP code (window size 1), enable MFA. `POST /auth/mfa/challenge`: during login, if MFA enabled, return `mfa_required` with session token. `POST /auth/mfa/login`: validate TOTP + session token, issue JWT. `POST /auth/mfa/disable`: require password + TOTP. `POST /auth/mfa/recovery`: accept recovery code, disable MFA | Development | 12h | Backend Engineer |
| **SP07-T06** | Implement Password Management — `POST /auth/password-reset/request`: accept email, generate reset token (JWT, 1h expiry), send email. `POST /auth/password-reset/confirm`: validate token + new password, update password hash, invalidate all sessions. `POST /auth/change-password`: require current password + new password, update hash, invalidate other sessions. Password validation: min 12 chars, 1 uppercase, 1 number, 1 symbol, no common passwords (zxcvbn), no reuse of last 5 passwords | Development | 8h | Backend Engineer |
| **SP07-T07** | Implement Session Management — `GET /auth/sessions`: list all active sessions for user (device, IP, location, last activity, created_at). `DELETE /auth/sessions/{id}`: revoke specific session. `DELETE /auth/sessions` (body: `{except_current: true}`): revoke all other sessions. Session metadata: user-agent, IP, geoip lookup (optional), device fingerprint hash | Development | 6h | Backend Engineer |
| **SP07-T08** | Implement Account Lockout & Brute-Force Protection — Track failed login attempts per user (reset on successful login). Configurable thresholds: 5 failed attempts in 15min → 30min lockout. 20 failed attempts in 24h → 24h lockout. IP-based rate limiting: 20 login attempts per IP per minute. Return generic error `Invalid email or password` to avoid user enumeration | Development | 6h | Sr. Backend Engineer |
| **SP07-T09** | Build Authentication Frontend — Pages: `/auth/login`, `/auth/register`, `/auth/verify-email`, `/auth/mfa`, `/auth/password-reset`, `/auth/password-reset-confirm`, `/auth/sessions` (session management). Components: LoginForm, RegisterForm, MfaChallenge, PasswordResetRequest, SessionList. Use Design System components. Client-side validation with Zod + React Hook Form. Accessibility: WCAG 2.1 AA (labels, focus management, error announcements) | Development | 12h | Frontend Engineer |
| **SP07-T10** | Implement JWT Validation Middleware — create `AuthGuard` for NestJS that: extracts JWT from Authorization header (Bearer) or cookie, verifies RS256 signature using public key, checks expiry, extracts claims (sub, org_id, role, permissions), attaches to request context. Create `@CurrentUser()` decorator. Create `@Public()` decorator for unauthenticated routes. Publish JWT public key via JWKS endpoint for service-to-service validation | Development | 6h | Backend Engineer |
| **SP07-T11** | Security Hardening — HTTP-only, Secure, SameSite=Strict cookies for refresh tokens. CSRF token (double-submit cookie pattern) for state-changing requests. Security headers: `Strict-Transport-Security`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Content-Security-Policy`. Rate limiting on auth endpoints (express-rate-limit / @nestjs/throttler). CORS configuration (allowlist origins). Helmet.js integration | Development | 6h | Sr. Backend Engineer |
| **SP07-T12** | Integration & Security Testing — Write integration tests for all auth endpoints: register → verify → login → MFA flow → refresh → logout → login again. Test lockout: 5 failed logins → locked → wait → successful login. Test password reset flow end-to-end. Test refresh token rotation: refresh → old token invalid. Security tests: SQL injection attempts, XSS in registration fields, token tampering, expired token handling, CSRF bypass attempts | Testing | 10h | QA Engineer + Backend Engineer |

> **Total: 86 Hours** across 12 tasks. Staffed by Sr. Backend Engineer, 2x Backend Engineer, Frontend Engineer, QA Engineer.

---

## Deliverables

### Primary Deliverables

- **Auth Service Backend (NestJS)**
  - Fully functional REST API implementing the OpenAPI spec from Sprint 05
  - Registration with email verification flow
  - Login with JWT access + refresh token issuance
  - Refresh token rotation with reuse detection
  - MFA enrollment, challenge, verification, recovery codes (TOTP)
  - Password reset and change with policy enforcement
  - Session management (list, revoke specific, revoke all others)
  - Account lockout with configurable thresholds
  - Brute-force protection (per-IP and per-account rate limiting)
  - JWT validation middleware (AuthGuard) for all protected routes
  - JWKS endpoint for public key distribution

- **Authentication Frontend (Next.js)**
  - `/auth/login` — Login form with email/password, "Forgot password?" link, "Register" link
  - `/auth/register` — Registration form with name, email, password (with strength meter), confirm password, accept terms
  - `/auth/verify-email` — Shows success/error based on verification token from email link
  - `/auth/mfa` — MFA challenge page: 6-digit TOTP input, "Use recovery code" fallback link
  - `/auth/mfa/enroll` — MFA setup wizard: show QR code, ask for verification code, show backup codes (with download/print)
  - `/auth/password-reset` — Request form: enter email → success message
  - `/auth/password-reset-confirm` — New password form (token from email link)
  - `/auth/sessions` — Session management page: list of active sessions with revoke button
  - Shared components: `PasswordStrengthMeter` (zxcvbn), `CountdownTimer` (for MFA code expiry), `SessionCard`

- **Security Implementation**
  - HTTP-only, Secure, SameSite=Strict cookies for refresh token
  - CSRF double-submit cookie pattern
  - Security headers (HSTS, CSP, X-Frame-Options, etc.)
  - Rate limiting on auth endpoints
  - CORS allowlist configuration
  - Helmet.js for Express security headers
  - Password hashing: bcrypt with cost factor 12
  - TOTP secrets encrypted at rest (AES-256-GCM)
  - Refresh token hashes stored (SHA-256), never plaintext

- **Integration & Security Tests**
  - Full auth flow end-to-end tests (register → login → MFA → refresh → logout)
  - Lockout behavior tests
  - Password reset flow tests
  - Refresh token rotation and reuse detection tests
  - Rate limiting tests
  - Security-focused tests (SQL injection, XSS, token tampering, CSRF)

### Secondary / Supporting Artifacts

- Auth Service README with setup instructions, key generation, environment variables
- Swagger UI auto-generated documentation for Auth Service
- JWT payload specification document (claims: sub, org_id, role, permissions, iat, exp, iss, jti)
- Postman collection for all auth endpoints
- Security review report
- Key rotation procedure document (for JWT signing keys)

---

## Exit Criteria (Checklist)

- [x] Authentication design documented → **`09_Architecture/Authentication.md` (660 lines), `10_Security/SecurityArchitecture.md` (1375 lines), `10_Security/CertificateManagement.md`**
- [ ] User registration flow implemented → **Pending implementation**
- [ ] Login returns valid JWT → **Pending implementation — JWT design in ADR-007**
- [ ] RBAC model defined → **`10_Security/RBACModel.md` (1255 lines) — complete role/permission matrix**
- [ ] MFA enrollment and verification → **Pending implementation**
- [ ] Password policies enforced → **Pending implementation**
- [ ] Account lockout → **Pending implementation**
- [ ] Rate limiting → **Pending implementation**
- [ ] Sprint retrospective completed; findings logged in KB → **To be completed at sprint closure**

---

## Team Composition

| Role | Name | Allocation | Responsibilities |
|------|------|------------|------------------|
| Sr. Backend Engineer | TBD | 100% (80h) | Login, JWT, refresh rotation, account lockout, rate limiting, security hardening |
| Backend Engineer (1) | TBD | 100% (80h) | Registration, MFA (TOTP), password management |
| Backend Engineer (2) | TBD | 75% (60h) | Session management, AuthGuard middleware, JWKS endpoint |
| Frontend Engineer | TBD | 100% (80h) | All auth frontend pages, components, forms, accessibility |
| QA Engineer | TBD | 60% (48h) | Integration tests, security tests, test automation |
| Security Engineer | TBD | 30% (24h) | Security review, penetration testing guidance, crypto review |
| UX Lead | TBD | 10% (8h) | Design review of auth frontend |

---

## Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---------|-----------------|-------------|--------|------------|
| R01 | JWT RS256 key pair generation and secure storage is not properly set up for production | Medium | Critical | Use `crypto.generateKeyPairSync('rsa', ...)` with 2048-bit keys; store private key in Vault; public key served via JWKS; automate key rotation procedure |
| R02 | Refresh token reuse detection logic has race conditions under concurrent requests | Low | High | Use database transactions with row-level locking (`SELECT ... FOR UPDATE`) on refresh token family; handle race condition with idempotent token family revocation |
| R03 | MFA TOTP implementation has time-drift issues causing false rejections | Medium | Medium | Use window size of 1 (accepts previous, current, and next interval); document time synchronization requirement; log time drift for monitoring |
| R04 | Password reset email delivery fails causing user lockout | Medium | High | Implement email delivery retry (3 attempts with backoff); provide admin-initiated password reset as fallback; add email delivery status monitoring |
| R05 | CSRF protection interferes with API-only clients (SDKs, mobile apps) | Medium | Medium | CSRF only enforced for cookie-based auth (web); API Key and Bearer token auth are exempt from CSRF checks; document this clearly |
| R06 | Brute-force lockout can be abused for denial-of-service (lock out legitimate users) | Low | Medium | Implement IP-based rate limiting as primary defense; account lockout is secondary; use CAPTCHA after 3 failed attempts (defer CAPTCHA to Sprint 16 if needed) |

---

## Timeline (2-Week Breakdown)

### Week 1: Core Authentication

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 1 | Sprint Planning + Scaffolding | Sprint planning; NestJS scaffolding; TypeORM setup; JWT module config; RS256 key pair generation; migration execution |
| Day 2 | Registration + Email Verification | User entity, registration endpoint, email verification flow, verification email (stub), input validation |
| Day 3 | Login + JWT Generation | Login endpoint, password verification, JWT access token, refresh token generation & storage, HTTP-only cookie |
| Day 4 | Refresh Token Rotation | Refresh endpoint, token rotation logic, reuse detection with family tracking, token revocation |
| Day 5 | MFA — Enrollment & Verification | TOTP secret generation, QR code URI, enrollment flow, backup codes, verification, enable/disable |

### Week 2: Security & Frontend

| Day | Focus Area | Key Activities |
|-----|------------|----------------|
| Day 6 | Password Management + Account Lockout | Password reset flow, change password, password history, lockout tracking, rate limiting |
| Day 7 | Session Management + AuthGuard | Session list/revoke, AuthGuard middleware, @CurrentUser/@Public decorators, JWKS endpoint |
| Day 8 | Security Hardening | Cookie attributes, CSRF tokens, security headers (Helmet), CORS, additional rate limits |
| Day 9 | Auth Frontend | Login, Register, MFA, Password Reset, Session Management pages; client-side validation; accessibility |
| Day 10 | Integration Testing + Review | Full end-to-end integration tests; security tests; code review; security review; sprint retrospective |

---

## Detailed Expansion: JWT Implementation Details

### Token Structure

**Access Token (JWT — RS256)**

```json
{
  "header": {
    "alg": "RS256",
    "typ": "JWT",
    "kid": "2026-03-key-1"
  },
  "payload": {
    "sub": "550e8400-e29b-41d4-a716-446655440000",
    "org_id": "660e8400-e29b-41d4-a716-446655440001",
    "email": "user@example.com",
    "role": "editor",
    "permissions": ["kb:read", "kb:write", "server:read"],
    "mfa_verified": true,
    "iat": 1712345678,
    "exp": 1712346578,
    "iss": "narad",
    "jti": "770e8400-e29b-41d4-a716-446655440002"
  }
}
```

- **sub**: User UUID
- **org_id**: Organization UUID (tenant context)
- **email**: User email
- **role**: RBAC role (admin / editor / viewer / agent)
- **permissions**: Fine-grained permission array (computed from role + custom overrides)
- **mfa_verified**: Whether MFA was completed during this session
- **iat**: Issued at (Unix timestamp)
- **exp**: Expiration (15 minutes from iat)
- **iss**: Issuer ("narad")
- **jti**: JWT ID (UUID, unique per token)
- **kid**: Key ID in header for key rotation support

**Refresh Token (Opaque)**

- 256-bit random bytes, Base64URL encoded
- SHA-256 hash stored in `refresh_tokens` table
- Actual token value returned to client (never stored plaintext server-side)
- Associated with a token family (for rotation tracking)

### Token Lifecycle

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│  Login   │ →  │  Issue   │ →  │  Use     │ →  │  Refresh │
│          │    │  Tokens  │    │  Access  │    │  Token   │
└──────────┘    └──────────┘    │  Token   │    └──────────┘
                                └──────────┘          │
                                                     │
                                              ┌──────┴──────┐
                                              │  Rotate     │
                                              │  Both       │
                                              │  Tokens     │
                                              └─────────────┘
```

### Refresh Token Rotation & Reuse Detection

```
Token Family: family_id = UUID

  family_id: "abc-123"
  ├── Token 1 (issued at login)       [status: revoked]
  ├── Token 2 (issued at refresh #1)  [status: revoked]
  └── Token 3 (issued at refresh #2)  [status: active]

Reuse Detection:
  If Token 1 is used after Token 2 was issued:
    → All tokens in family "abc-123" are marked as [status: revoked_reuse]
    → User forced to re-login
    → Security alert logged (possible token theft)
```

### JWKS Endpoint

```
GET /.well-known/jwks.json

{
  "keys": [
    {
      "kty": "RSA",
      "kid": "2026-03-key-1",
      "n": "...",
      "e": "AQAB",
      "alg": "RS256",
      "use": "sig"
    }
  ]
}
```

---

## Detailed Expansion: Security Considerations

### Password Policy

| Requirement | Value | Enforcement |
|-------------|-------|-------------|
| Minimum length | 12 characters | Client + server validation |
| Uppercase | At least 1 | Server validation |
| Number | At least 1 | Server validation |
| Symbol | At least 1 | Server validation |
| Common passwords | Reject top 100k (zxcvbn) | Server check (min score 3) |
| Password history | No reuse of last 5 | Hash comparison with password_history table |
| Maximum age | 90 days (configurable) | Cron job to flag expired passwords |
| Breached password check | Optional (Have I Been Pwned k-anonymity API) | Deferred to Sprint 16 |

### Account Lockout Configuration

```typescript
const lockoutConfig = {
  maxAttempts: 5,              // Max failed attempts
  windowMinutes: 15,           // Sliding window for counting attempts
  lockoutMinutes: 30,          // First lockout duration
  escalatingLockout: true,     // Subsequent lockouts are longer
  maxLockoutMinutes: 1440,     // Maximum lockout (24 hours)
  resetAfterSuccess: true,     // Reset counter on successful login
};
```

### Rate Limiting Configuration

```typescript
const rateLimitConfig = {
  // Per-IP limits
  login: { windowMs: 60000, max: 20 },       // 20 login attempts per minute per IP
  register: { windowMs: 3600000, max: 5 },    // 5 registrations per hour per IP
  passwordReset: { windowMs: 3600000, max: 3 }, // 3 reset requests per hour per IP
  mfaVerify: { windowMs: 60000, max: 10 },    // 10 MFA attempts per minute per IP

  // Per-account limits
  loginPerAccount: { windowMs: 900000, max: 5 }, // 5 failed logins per 15 min per account
};
```

### Cookie Configuration

```typescript
const cookieOptions = {
  httpOnly: true,           // Not accessible via JavaScript
  secure: true,             // HTTPS only (false in dev)
  sameSite: 'strict',       // No cross-site requests
  path: '/api/auth',        // Only sent to auth endpoints
  maxAge: 7 * 24 * 60 * 60 * 1000, // 7 days
  domain: process.env.COOKIE_DOMAIN,
};
```

---

## Notes

1. **Key Rotation**: JWT signing keys should be rotated every 90 days. The JWKS endpoint serves the current and previous key. The `kid` header in the JWT indicates which key was used. During rotation, both keys are valid for verification for a 24h overlap period.
2. **MFA Recovery Codes**: Generate 8 recovery codes, each 8 characters (alphanumeric, excluding ambiguous chars like 0/O, 1/I/l). Store as SHA-256 hashes. Each code is single-use. On use, the code hash is deleted. When 1 code remains, prompt user to regenerate.
3. **Email Templates**: Email sending is stubbed in Sprint 07. Actual email integration (Nodemailer + SendGrid/SES) will be completed in Sprint 14 (Notification Service). The Auth Service will emit events to RabbitMQ for the Notification Service to consume.
4. **Database Encryption**: TOTP secrets and backup code hashes are stored in the database. Consider column-level encryption (pgcrypto) or application-level encryption (AES-256-GCM with key from Vault) for production. In Sprint 07, use application-level encryption with a configurable key.
5. **Audit Logging**: All auth events (login, logout, MFA enrollment, password change, session revocation) must be logged to the audit log with user ID, IP, user agent, and timestamp. This audit data feeds into Sprint 08's compliance reporting.
6. **SSO/OIDC**: Social login and SAML/OIDC integration is out of scope for Sprint 07. It is planned for Sprint 20 as an enhancement.
7. **Auth Service as OAuth2 Provider**: For future SDK and API key-based access, the Auth Service will need to function as an OAuth2 Authorization Server. This is planned for Sprint 18.

---

*Document Version: 1.0 | Last Updated: Sprint 07 Planning | Author: Tech Lead*
