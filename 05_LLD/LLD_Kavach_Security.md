# Kavach Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P0

## Overview
Kavach is the Security Engine handling authentication (SSO, MFA, JWT), authorization (RBAC), and token management.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9094)
- **Integration:** Azure AD, Okta (SSO), Vault (secrets)

## Auth Flow
```
User → Login → Kavach Validate → JWT (RS256, 15min)
     → Refresh → New JWT + Refresh Token Rotation
     → Logout → Token Invalidation
```

## RBAC
13 ecosystem roles with 120+ granular permissions across all engines.

## API Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| `Authenticate` | gRPC unary | Validate credentials, issue tokens |
| `RefreshToken` | gRPC unary | Rotate refresh tokens |
| `ValidateToken` | gRPC unary | Verify JWT signature + expiry |
| `CheckPermission` | gRPC unary | RBAC permission check |
| `MFAEnroll` | gRPC unary | Setup MFA (TOTP) |
| `MFAVerify` | gRPC unary | Verify MFA code |
| `Health` | gRPC unary | Engine health |

## Token Management
- Access Token: JWT RS256, 15 min TTL
- Refresh Token: 32-byte random, 7-day TTL
- Token rotation: Family-based invalidation on refresh
- API Keys: `nar_sk_live_` / `nar_sk_test_` prefixed, SHA-256 hashed

## MFA
- TOTP (RFC 6238) with 30-second window
- 8 backup codes (SHA-256 hashed)
- QR code generation for authenticator apps
