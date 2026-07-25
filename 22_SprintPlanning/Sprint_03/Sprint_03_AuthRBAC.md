# Sprint 3 — Auth + RBAC

> **Status:** Completed | **Sprint Goal:** Implement authentication, authorization, and user management

## Deliverables
- [x] User registration + login: `POST /auth/register`, `POST /auth/login`
- [x] JWT (HS256) with refresh token rotation
- [x] MFA via TOTP with backup codes
- [x] 6-role RBAC: super_admin, admin, operator, developer, viewer, auditor
- [x] Auth middleware with `RequireRole()` enforcement
- [x] Password policy: bcrypt cost 12, min 8 chars, uppercase + lowercase + digit
- [x] Account lockout: 5 failed attempts → 30 min lockout
- [x] CSRF protection + security headers middleware
- [x] Rate limiting: IP-based, 100 req/min default

## Sprint Retro
**Completed:** 100%  
**Velocity:** 10 points  
**Learnings:** TOTP implementation requires careful time-window handling. Refresh token rotation with family invalidation is critical for security.
