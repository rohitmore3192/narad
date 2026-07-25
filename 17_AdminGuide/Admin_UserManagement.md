# Narad Admin Guide — User Management

> **Status:** Approved | **Version:** 1.0 | **Audience:** System Administrators

## RBAC Model

Narad uses a 6-role RBAC system with 36 granular permissions.

| Role | Access Level | Typical User |
|------|-------------|--------------|
| super_admin | Full system access | Platform owner |
| admin | All operations except system config | Team leads |
| operator | Read + write operational data | SRE engineers |
| developer | Read + API/software write | Engineers |
| viewer | Read-only across all resources | Stakeholders |
| auditor | Read audit logs + servers + alerts | Compliance |

## Permission Matrix

| Permission | super_admin | admin | operator | developer | viewer | auditor |
|-----------|:-----------:|:-----:|:--------:|:---------:|:------:|:-------:|
| servers:read | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| servers:write | ✓ | ✓ | ✓ | - | - | - |
| servers:delete | ✓ | ✓ | - | - | - | - |
| software:read | ✓ | ✓ | ✓ | ✓ | ✓ | - |
| software:write | ✓ | ✓ | - | ✓ | - | - |
| apis:read | ✓ | ✓ | ✓ | ✓ | ✓ | - |
| apis:write | ✓ | ✓ | - | ✓ | - | - |
| apis:delete | ✓ | ✓ | - | - | - | - |
| connections:read | ✓ | ✓ | ✓ | ✓ | ✓ | - |
| connections:write | ✓ | ✓ | ✓ | - | - | - |
| connections:delete | ✓ | ✓ | - | - | - | - |
| services:read | ✓ | ✓ | ✓ | ✓ | ✓ | - |
| services:write | ✓ | ✓ | - | - | - | - |
| tunnels:read | ✓ | ✓ | ✓ | - | - | - |
| tunnels:write | ✓ | ✓ | - | - | - | - |
| tunnels:delete | ✓ | - | - | - | - | - |
| users:read | ✓ | ✓ | - | - | - | - |
| users:write | ✓ | ✓ | - | - | - | - |
| alerts:read | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| alerts:write | ✓ | ✓ | ✓ | - | - | - |
| settings:read | ✓ | ✓ | ✓ | - | - | - |
| settings:write | ✓ | ✓ | - | - | - | - |
| audit:read | ✓ | ✓ | - | - | - | ✓ |
| monitoring:read | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| logs:read | ✓ | ✓ | ✓ | ✓ | - | ✓ |
| logs:write | ✓ | ✓ | - | - | - | - |
| rca:read | ✓ | ✓ | ✓ | - | - | - |
| rca:write | ✓ | ✓ | - | - | - | - |
| ai:read | ✓ | ✓ | - | ✓ | - | - |
| security:read | ✓ | ✓ | - | - | - | - |
| security:write | ✓ | ✓ | - | - | - | - |
| ha:read | ✓ | ✓ | - | - | - | - |
| ha:write | ✓ | - | - | - | - | - |
| organizations:read | ✓ | ✓ | ✓ | ✓ | ✓ | - |
| organizations:write | ✓ | ✓ | - | - | - | - |

## Managing Users

### Via Dashboard
1. Navigate to **Users** page
2. Click **Add User**
3. Fill email, role, display name
4. User receives activation email

### Via API
```bash
# List users
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users

# Update role
curl -X PUT -H "Authorization: Bearer $TOKEN" \
  -d '{"role":"operator"}' \
  http://localhost:8080/api/v1/users/{id}/role

# Deactivate user
curl -X POST -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/users/{id}/deactivate
```

## MFA Configuration

1. User logs in → prompted for MFA setup
2. Scan QR code with authenticator app
3. Enter TOTP code to verify
4. Save 8 backup codes
5. MFA enforced on next login

## Account Lockout Policy

| Setting | Value |
|---------|-------|
| Max failed attempts | 5 |
| Lockout duration | 30 minutes |
| Password min length | 8 |
| Require uppercase | Yes |
| Require lowercase | Yes |
| Require digit | Yes |
| Bcrypt cost | 12 |

## Audit Logging

All user management actions are logged:
- Role changes
- User creation/deactivation
- Failed login attempts
- MFA enrollment/changes
- Permission modifications

View audit trail at: `GET /api/v1/audit`
