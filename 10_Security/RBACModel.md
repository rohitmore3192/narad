# Narad Role-Based Access Control (RBAC) Model

**Document Version:** 1.0
**Last Updated:** 17-Jul-2026
**Classification:** Internal
**Owner:** Security Team

---

## Table of Contents

1. [Overview](#1-overview)
2. [Role Definitions](#2-role-definitions)
3. [Permission Matrix](#3-permission-matrix)
4. [Complete Permissions List](#4-complete-permissions-list)
5. [Role Assignment Workflow](#5-role-assignment-workflow)
6. [Default Role Assignments](#6-default-role-assignments)
7. [Role Hierarchy](#7-role-hierarchy)
8. [Scope Restrictions](#8-scope-restrictions)
9. [API-Level Permission Enforcement](#9-api-level-permission-enforcement)
10. [UI-Level Permission Enforcement](#10-ui-level-permission-enforcement)
11. [Audit Logging for Permission Changes](#11-audit-logging-for-permission-changes)

---

## 1. Overview

### 1.1 Purpose

This document defines the complete Role-Based Access Control (RBAC) model for Narad. It specifies every role, every granular permission, the mapping between them, and the enforcement mechanisms at all layers of the system.

### 1.2 Design Principles

| Principle | Description |
|-----------|-------------|
| **Least Privilege** | Every role receives the minimum permissions required to perform its function |
| **Separation of Duties** | Critical operations require multiple roles or approval chains |
| **Hierarchical Inheritance** | Senior roles inherit all permissions of junior roles where appropriate |
| **Scope-Bound Access** | Permissions are scoped to specific environments, departments, or projects |
| **Default Deny** | All access is denied unless explicitly granted by a policy |
| **Immutable Audit** | All RBAC changes are logged immutably |

### 1.3 RBAC Data Model

```sql
-- Conceptual RBAC Schema
-- Roles table: defines role types
-- Permissions table: defines granular permissions
-- Role_Permissions table: many-to-many mapping
-- Role_Bindings table: binds a user to a role in a scope
-- Scope table: defines environment/department/project boundaries
```

```
┌──────────┐     ┌──────────────────┐     ┌──────────────┐
│   User   │────►│  Role Binding    │────►│    Role      │
│          │     │ (user, role,     │     │ (name,       │
│          │     │  scope, expiry)  │     │  description)│
└──────────┘     └──────────────────┘     └──────┬───────┘
                                                 │
                                                 ▼
                        ┌──────────────────┐     ┌──────────────┐
                        │ Role Permission  │◄────│  Permission  │
                        │ (role, perm)     │     │ (resource,   │
                        │                  │     │  action)     │
                        └──────────────────┘     └──────────────┘
```

---

## 2. Role Definitions

### 2.1 Role: Admin

| Attribute | Value |
|-----------|-------|
| **Role ID** | `admin` |
| **Display Name** | Administrator |
| **Description** | Full system access including user management, global configuration, security policies, and billing |
| **Scope** | Global (all environments, all departments, all services) |
| **Max Users** | Minimum 2, recommended ≤ 5 |
| **Prerequisites** | Background check, security training, management approval |
| **Assignment Approval** | Requires approval from existing Admin + Security Lead |

**Typical Persona:** CTO, VP Engineering, Security Lead, DevOps Lead

**Core Responsibilities:**
- User and role management
- Global system configuration
- Security policy management
- Certificate authority management
- Billing and subscription management
- Break-glass emergency access initiation

### 2.2 Role: Operator

| Attribute | Value |
|-----------|-------|
| **Role ID** | `operator` |
| **Display Name** | Operator |
| **Description** | Infrastructure operations, agent lifecycle management, monitoring, incident management |
| **Scope** | Assigned environments (e.g., production, staging) |
| **Max Users** | No hard limit |
| **Prerequisites** | Technical onboarding, operations training |
| **Assignment Approval** | Requires Admin approval |

**Typical Persona:** SRE, DevOps Engineer, Infrastructure Engineer, NOC Engineer

**Core Responsibilities:**
- Agent registration and deregistration
- Tunnel management and monitoring
- Infrastructure health monitoring
- Incident response and management
- Certificate lifecycle operations
- Service deployment (non-production)

### 2.3 Role: Developer

| Attribute | Value |
|-----------|-------|
| **Role ID** | `developer` |
| **Display Name** | Developer |
| **Description** | Service development, debugging, deployment to non-production environments, log access |
| **Scope** | Assigned projects/services within assigned environments |
| **Max Users** | No hard limit |
| **Prerequisites** | Developer onboarding, security awareness training |
| **Assignment Approval** | Requires Admin or Operator approval |

**Typical Persona:** Software Engineer, Backend Developer, Frontend Developer

**Core Responsibilities:**
- Service code development
- Service deployment (non-production environments)
- Debug logs and metrics access (own services)
- Configuration management (own services)
- API testing and integration
- Feature flag management (non-production)

### 2.4 Role: Viewer

| Attribute | Value |
|-----------|-------|
| **Role ID** | `viewer` |
| **Display Name** | Viewer |
| **Description** | Read-only access to dashboards, logs, metrics, and system status |
| **Scope** | Assigned environments or global (configurable) |
| **Max Users** | Unlimited |
| **Prerequisites** | Basic platform orientation |
| **Assignment Approval** | Self-service or Admin approval (configurable) |

**Typical Persona:** Product Manager, QA Engineer, Business Analyst, Support Engineer, External Stakeholder

**Core Responsibilities:**
- View dashboards and reports
- View system health status
- View service catalogs
- Read-only API access
- Export reports

### 2.5 Role: Auditor

| Attribute | Value |
|-----------|-------|
| **Role ID** | `auditor` |
| **Display Name** | Auditor |
| **Description** | Read-only access to all audit logs, security events, and compliance reports; full read access to all system resources |
| **Scope** | Global, read-only |
| **Max Users** | No hard limit |
| **Prerequisites** | NDA, compliance training, security clearance |
| **Assignment Approval** | Requires Admin + Security Lead approval |

**Typical Persona:** Compliance Officer, Internal Auditor, External Auditor, Security Assessor

**Core Responsibilities:**
- Access and review all audit logs
- Generate compliance reports
- Review security configurations
- Verify access controls
- Conduct security assessments

### 2.6 Role: Agent (System Role)

| Attribute | Value |
|-----------|-------|
| **Role ID** | `agent` |
| **Display Name** | Agent (System) |
| **Description** | System role for agent runtime process identity; not assignable to human users |
| **Scope** | Self + assigned services for proxying |
| **Max Users** | N/A (system-assigned) |
| **Prerequisites** | SPIRE attestation, bootstrap token |
| **Assignment Approval** | Automatic upon agent registration |

**Typical Persona:** Narad Agent process running on customer or infrastructure host

**Core Permissions:**
- Register self with NCC
- Establish and maintain tunnels
- Proxy requests for assigned services
- Report health and metrics
- Receive configuration updates
- Renew certificates

### 2.7 Role Summary Table

| Role | Type | Scope Level | Human Assignable | Auto-Assigned | Approval Required |
|------|------|-------------|------------------|---------------|-------------------|
| Admin | Human | Global | Yes | No | Admin + Security Lead |
| Operator | Human | Environment | Yes | No | Admin |
| Developer | Human | Project/Service | Yes | No | Admin or Operator |
| Viewer | Human | Environment | Yes | No | Self-service or Admin |
| Auditor | Human | Global | Yes | No | Admin + Security Lead |
| Agent | System | Self + Assigned | No | Yes (via registration) | Automatic |

---

## 3. Permission Matrix

### 3.1 High-Level Permission Matrix

| Resource / Permission | Admin | Operator | Developer | Viewer | Auditor | Agent |
|----------------------|--------|----------|-----------|--------|---------|-------|
| **Server Management** | | | | | | |
| Server: Create/Register | C,R,U,D | C,R | - | R | R | R |
| Server: Configure | C,R,U,D | R,U | R | R | R | R |
| Server: Delete | C,R,U,D | - | - | - | R | - |
| Server: View | C,R,U,D | R,U,D | R | R | R | R |
| **Agent Management** | | | | | | |
| Agent: Register | C,R,U,D | C,R,U,D | R | R | R | C (self) |
| Agent: Configure | C,R,U,D | R,U | R | R | R | U (self) |
| Agent: Deregister | C,R,U,D | C,R,U,D | R | R | R | D (self) |
| Agent: View Details | C,R,U,D | C,R,U,D | R | R | R | R |
| **Tunnel Management** | | | | | | |
| Tunnel: Create | C,R,U,D | C,R,U,D | R | R | R | C |
| Tunnel: Configure | C,R,U,D | R,U | R | R | R | - |
| Tunnel: Delete | C,R,U,D | R,U,D | - | R | R | D |
| Tunnel: View | C,R,U,D | C,R,U,D | R | R | R | R |
| **Service Management** | | | | | | |
| Service: Create | C,R,U,D | C,R,U,D | C,R,U,D | R | R | - |
| Service: Configure | C,R,U,D | C,R,U,D | C,R,U,D | R | R | - |
| Service: Delete | C,R,U,D | C,R,U,D | R,U,D | - | R | - |
| Service: View | C,R,U,D | C,R,U,D | C,R,U,D | R | R | R |
| **Connection Management** | | | | | | |
| Connection: Create | C,R,U,D | C,R,U,D | C,R,U,D | R | R | C |
| Connection: Delete | C,R,U,D | C,R,U,D | C,R,U,D | - | R | D |
| Connection: View | C,R,U,D | C,R,U,D | C,R,U,D | R | R | R |
| **Configuration Management** | | | | | | |
| Config: View | C,R,U,D | C,R,U,D | C,R,U,D | R | R | R |
| Config: Edit (Global) | C,R,U,D | - | - | - | R | - |
| Config: Edit (Environment) | C,R,U,D | C,R,U,D | - | - | R | - |
| Config: Edit (Service) | C,R,U,D | C,R,U,D | C,R,U,D | - | R | - |
| **User & Role Management** | | | | | | |
| User: Create/Invite | C,R,U,D | - | - | - | R | - |
| User: Edit | C,R,U,D | - | - | - | R | - |
| User: Deactivate | C,R,U,D | - | - | - | R | - |
| User: View | C,R,U,D | C,R,U,D | R | R | R | - |
| Role: Assign | C,R,U,D | - | - | - | R | - |
| Role: View Bindings | C,R,U,D | C,R,U,D | R | R | R | - |
| **Audit & Logging** | | | | | | |
| Audit Log: View | C,R,U,D | C,R,U,D | R (own) | R (own) | C,R,U,D | R |
| Audit Log: Export | C,R,U,D | R,U,D | - | - | C,R,U,D | - |
| Audit Log: Configure | C,R,U,D | - | - | - | - | - |
| System Log: View | C,R,U,D | C,R,U,D | R (own) | R | C,R,U,D | R |
| **Security Management** | | | | | | |
| Certificate: Issue | C,R,U,D | C,R,U,D | - | - | R | - |
| Certificate: Revoke | C,R,U,D | C,R,U,D | - | - | R | - |
| Certificate: View | C,R,U,D | C,R,U,D | R | R | C,R,U,D | R |
| Secret: Create/Rotate | C,R,U,D | - | - | - | R | - |
| Secret: View Metadata | C,R,U,D | R | - | - | C,R,U,D | - |
| Policy: Create/Edit | C,R,U,D | - | - | - | R | - |
| Policy: View | C,R,U,D | C,R,U,D | R | R | C,R,U,D | - |
| **Billing & Subscription** | | | | | | |
| Billing: View | C,R,U,D | - | - | - | - | - |
| Billing: Manage | C,R,U,D | - | - | - | - | - |
| Subscription: View | C,R,U,D | R | - | - | - | - |
| Subscription: Manage | C,R,U,D | - | - | - | - | - |
| **Algo IQ Specific** | | | | | | |
| Strategy: Create/Edit | C,R,U,D | - | C,R,U,D | R | R | - |
| Strategy: Approve | C,R,U,D | C,R,U,D | - | - | R | - |
| Strategy: Execute | C,R,U,D | - | R,U,D | - | R | - |
| Risk: View Parameters | C,R,U,D | C,R,U,D | C,R,U,D | R | C,R,U,D | - |
| Risk: Configure | C,R,U,D | C,R,U,D | - | - | R | - |

**Key:**
- **C** = Create
- **R** = Read (View)
- **U** = Update (Edit)
- **D** = Delete
- **-** = No access

---

## 4. Complete Permissions List

### 4.1 Server Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `server.create` | Create Server | Server | Create | Register a new NCC/SSOC server instance |
| `server.read` | Read Server | Server | Read | View server details, status, configuration |
| `server.update` | Update Server | Server | Update | Modify server configuration and settings |
| `server.delete` | Delete Server | Server | Delete | Deregister and remove a server instance |
| `server.list` | List Servers | Server | List | List all registered server instances |
| `server.health` | View Server Health | Server | Read | View server health metrics and status |
| `server.restart` | Restart Server | Server | Execute | Restart a server instance remotely |
| `server.failover` | Trigger Failover | Server | Execute | Trigger manual failover of a server |

### 4.2 Agent Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `agent.create` | Register Agent | Agent | Create | Register a new agent with bootstrap token |
| `agent.read` | View Agent | Agent | Read | View agent details, status, configuration |
| `agent.update` | Update Agent Config | Agent | Update | Modify agent configuration |
| `agent.delete` | Deregister Agent | Agent | Delete | Remove agent registration from NCC |
| `agent.list` | List Agents | Agent | List | List all registered agents |
| `agent.health` | View Agent Health | Agent | Read | View agent health and heartbeat status |
| `agent.approve` | Approve Agent | Agent | Update | Approve a pending agent registration |
| `agent.reject` | Reject Agent | Agent | Update | Reject a pending agent registration |
| `agent.restart` | Restart Agent | Agent | Execute | Send restart command to agent |
| `agent.upgrade` | Upgrade Agent | Agent | Execute | Trigger agent binary/configuration upgrade |
| `agent.token.generate` | Generate Bootstrap Token | Agent | Create | Generate agent registration bootstrap token |
| `agent.token.revoke` | Revoke Bootstrap Token | Agent | Delete | Revoke an unused bootstrap token |
| `agent.label.manage` | Manage Agent Labels | Agent | Update | Add/remove labels (tags) on agents |

### 4.3 Tunnel Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `tunnel.create` | Create Tunnel | Tunnel | Create | Establish a new tunnel between agent and NCC |
| `tunnel.read` | View Tunnel | Tunnel | Read | View tunnel details, status, metrics |
| `tunnel.update` | Update Tunnel Config | Tunnel | Update | Modify tunnel configuration |
| `tunnel.delete` | Delete Tunnel | Tunnel | Delete | Terminate and remove a tunnel |
| `tunnel.list` | List Tunnels | Tunnel | List | List all active and inactive tunnels |
| `tunnel.health` | View Tunnel Health | Tunnel | Read | View tunnel health, latency, throughput |
| `tunnel.metrics` | View Tunnel Metrics | Tunnel | Read | View detailed tunnel performance metrics |
| `tunnel.reconnect` | Reconnect Tunnel | Tunnel | Execute | Force tunnel reconnection |
| `tunnel.route.manage` | Manage Tunnel Routes | Tunnel | Update | Add/remove routing rules for a tunnel |

### 4.4 Service Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `service.create` | Register Service | Service | Create | Register a new service in the service mesh |
| `service.read` | View Service | Service | Read | View service details, endpoints, health |
| `service.update` | Update Service | Service | Update | Modify service configuration and metadata |
| `service.delete` | Deregister Service | Service | Delete | Remove service from service mesh |
| `service.list` | List Services | Service | List | List all registered services |
| `service.health` | View Service Health | Service | Read | View service health check status |
| `service.version.manage` | Manage Service Versions | Service | Update | Manage service version tags and deployments |
| `service.endpoint.manage` | Manage Endpoints | Service | Update | Add/remove/modify service endpoints |
| `service.traffic.manage` | Manage Traffic Rules | Service | Update | Configure traffic routing and splitting rules |
| `service.deploy` | Deploy Service | Service | Execute | Deploy a new version of a service |
| `service.rollback` | Rollback Service | Service | Execute | Rollback service to previous version |
| `service.scale` | Scale Service | Service | Update | Adjust service replica count |
| `service.metrics` | View Service Metrics | Service | Read | View service performance metrics |

### 4.5 Connection Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `connection.create` | Create Connection | Connection | Create | Establish connection through a tunnel |
| `connection.read` | View Connection | Connection | Read | View connection details and status |
| `connection.delete` | Close Connection | Connection | Delete | Close an active connection |
| `connection.list` | List Connections | Connection | List | List all active connections |
| `connection.metrics` | View Connection Metrics | Connection | Read | View connection performance metrics |
| `connection.limit.manage` | Manage Connection Limits | Connection | Update | Set connection rate and count limits |

### 4.6 Configuration Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `config.global.read` | Read Global Config | Config | Read | Read global system configuration |
| `config.global.write` | Write Global Config | Config | Write | Modify global system configuration |
| `config.env.read` | Read Environment Config | Config | Read | Read environment-scoped configuration |
| `config.env.write` | Write Environment Config | Config | Write | Modify environment-scoped configuration |
| `config.service.read` | Read Service Config | Config | Read | Read service-scoped configuration |
| `config.service.write` | Write Service Config | Config | Write | Modify service-scoped configuration |
| `config.secret.read` | Read Secret Configs | Config | Read | Read configuration containing secrets |
| `config.history.read` | View Config History | Config | Read | View configuration change history |
| `config.diff` | Compare Config | Config | Read | Compare two configuration versions |
| `config.rollback` | Rollback Config | Config | Write | Rollback to previous configuration |

### 4.7 User & Role Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `user.create` | Create User | User | Create | Invite/register a new user |
| `user.read` | View User | User | Read | View user details and profile |
| `user.update` | Edit User | User | Update | Modify user account details |
| `user.delete` | Deactivate User | User | Delete | Deactivate/suspend user account |
| `user.list` | List Users | User | List | List all users |
| `user.mfa.reset` | Reset MFA | User | Update | Reset user MFA configuration |
| `user.password.reset` | Reset Password | User | Update | Trigger password reset for user |
| `role.create` | Create Role | Role | Create | Define a new custom role |
| `role.read` | View Role | Role | Read | View role definition and permissions |
| `role.update` | Edit Role | Role | Update | Modify role permissions |
| `role.delete` | Delete Role | Role | Delete | Remove a custom role |
| `role.list` | List Roles | Role | List | List all roles |
| `rolebinding.create` | Assign Role | RoleBinding | Create | Bind a user to a role in a scope |
| `rolebinding.read` | View Role Assignments | RoleBinding | Read | View role bindings |
| `rolebinding.update` | Modify Role Assignment | RoleBinding | Update | Modify role binding parameters |
| `rolebinding.delete` | Remove Role Assignment | RoleBinding | Delete | Unbind user from role |
| `rolebinding.list` | List Role Bindings | RoleBinding | List | List all role bindings |
| `team.create` | Create Team | Team | Create | Create a new team grouping |
| `team.read` | View Team | Team | Read | View team details and members |
| `team.update` | Edit Team | Team | Update | Modify team configuration |
| `team.delete` | Delete Team | Team | Delete | Remove a team |
| `team.member.add` | Add Team Member | Team | Update | Add user to a team |
| `team.member.remove` | Remove Team Member | Team | Update | Remove user from a team |

### 4.8 Audit & Logging Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `audit.read` | View Audit Logs | Audit | Read | View audit log entries |
| `audit.export` | Export Audit Logs | Audit | Read | Export audit logs to file |
| `audit.search` | Search Audit Logs | Audit | Read | Perform advanced audit log search |
| `audit.config` | Configure Audit | Audit | Update | Configure audit logging parameters |
| `audit.integrity.verify` | Verify Log Integrity | Audit | Read | Verify audit log chain integrity |
| `log.system.read` | View System Logs | Log | Read | View system and application logs |
| `log.access.read` | View Access Logs | Log | Read | View access logs (API gateway) |
| `log.error.read` | View Error Logs | Log | Read | View error and exception logs |
| `log.query` | Query Logs | Log | Read | Execute log queries (e.g., Loki LogQL) |

### 4.9 Security Management Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `certificate.issue` | Issue Certificate | Certificate | Create | Issue a new certificate |
| `certificate.read` | View Certificate | Certificate | Read | View certificate details and expiry |
| `certificate.revoke` | Revoke Certificate | Certificate | Delete | Revoke an active certificate |
| `certificate.list` | List Certificates | Certificate | List | List all issued certificates |
| `certificate.renew` | Renew Certificate | Certificate | Update | Trigger certificate renewal |
| `secret.create` | Create Secret | Secret | Create | Store a new secret |
| `secret.read` | Read Secret Value | Secret | Read | Access secret value (requires justification) |
| `secret.update` | Update Secret | Secret | Update | Modify/rotate a secret |
| `secret.delete` | Delete Secret | Secret | Delete | Remove a secret |
| `secret.list` | List Secrets | Secret | List | List secrets (metadata only) |
| `secret.metadata.read` | Read Secret Metadata | Secret | Read | Read secret metadata (without value) |
| `policy.create` | Create Policy | Policy | Create | Define a new OPA policy |
| `policy.read` | View Policy | Policy | Read | View policy definition |
| `policy.update` | Update Policy | Policy | Update | Modify a policy |
| `policy.delete` | Delete Policy | Policy | Delete | Remove a policy |
| `policy.list` | List Policies | Policy | List | List all policies |
| `policy.test` | Test Policy | Policy | Execute | Run policy in test/dry-run mode |

### 4.10 Monitoring & Alerting Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `metrics.read` | View Metrics | Metrics | Read | Access metrics and dashboards |
| `metrics.export` | Export Metrics | Metrics | Read | Export metrics data |
| `alert.read` | View Alerts | Alert | Read | View alert definitions and history |
| `alert.create` | Create Alert | Alert | Create | Define a new alert rule |
| `alert.update` | Update Alert | Alert | Update | Modify alert rule |
| `alert.delete` | Delete Alert | Alert | Delete | Remove alert rule |
| `alert.silence` | Silence Alert | Alert | Update | Temporarily silence an alert |
| `alert.acknowledge` | Acknowledge Alert | Alert | Update | Acknowledge a triggered alert |
| `dashboard.read` | View Dashboard | Dashboard | Read | Access monitoring dashboards |
| `dashboard.create` | Create Dashboard | Dashboard | Create | Create a new dashboard |
| `dashboard.update` | Update Dashboard | Dashboard | Update | Modify dashboard configuration |
| `dashboard.delete` | Delete Dashboard | Dashboard | Delete | Remove a dashboard |
| `dashboard.share` | Share Dashboard | Dashboard | Update | Share dashboard externally |

### 4.11 Billing & Subscription Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `billing.read` | View Billing | Billing | Read | View billing information |
| `billing.invoice.read` | View Invoice | Billing | Read | View and download invoices |
| `billing.payment.manage` | Manage Payment | Billing | Update | Manage payment methods |
| `subscription.read` | View Subscription | Subscription | Read | View subscription plan and usage |
| `subscription.manage` | Manage Subscription | Subscription | Update | Upgrade/downgrade/cancel subscription |
| `subscription.usage.read` | View Usage | Subscription | Read | View resource usage metrics |
| `subscription.quota.manage` | Manage Quotas | Subscription | Update | Adjust resource quotas |

### 4.12 Algo IQ Ecosystem Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `strategy.create` | Create Strategy | Strategy | Create | Create a new trading strategy |
| `strategy.read` | View Strategy | Strategy | Read | View strategy details and performance |
| `strategy.update` | Edit Strategy | Strategy | Update | Modify strategy parameters |
| `strategy.delete` | Delete Strategy | Strategy | Delete | Remove a strategy |
| `strategy.approve` | Approve Strategy | Strategy | Update | Approve strategy for deployment |
| `strategy.reject` | Reject Strategy | Strategy | Update | Reject a submitted strategy |
| `strategy.deploy` | Deploy Strategy | Strategy | Execute | Deploy strategy to trading environment |
| `strategy.stop` | Stop Strategy | Strategy | Execute | Stop a running strategy |
| `strategy.backtest` | Run Backtest | Strategy | Execute | Execute strategy backtest |
| `strategy.simulate` | Run Paper Trade | Strategy | Execute | Execute strategy in simulation mode |
| `order.read` | View Orders | Order | Read | View order details |
| `order.place` | Place Order | Order | Create | Submit a new order |
| `order.cancel` | Cancel Order | Order | Update | Cancel a pending order |
| `order.modify` | Modify Order | Order | Update | Modify an existing order |
| `position.read` | View Positions | Position | Read | View position details |
| `position.squareoff` | Square Off Position | Position | Execute | Force square-off of a position |
| `risk.read` | View Risk Parameters | Risk | Read | View risk management settings |
| `risk.configure` | Configure Risk | Risk | Update | Modify risk parameters and limits |
| `compliance.read` | View Compliance Reports | Compliance | Read | View compliance documentation |
| `compliance.generate` | Generate Compliance Report | Compliance | Execute | Generate compliance report |

### 4.13 System Permissions

| Permission ID | Permission Name | Resource | Action | Description |
|--------------|-----------------|----------|--------|-------------|
| `system.health` | View System Health | System | Read | View overall system health |
| `system.maintenance` | Enable Maintenance Mode | System | Update | Toggle system maintenance mode |
| `system.migration` | Run Database Migration | System | Execute | Execute database schema migrations |
| `system.backup` | Trigger Backup | System | Execute | Trigger system backup |
| `system.restore` | Trigger Restore | System | Execute | Trigger system restore from backup |
| `system.replicate` | Manage Replication | System | Update | Configure data replication |
| `system.emergency.access` | Break-Glass Access | System | Execute | Initiate emergency access procedure |
| `system.emergency.lockdown` | System Lockdown | System | Execute | Lock down entire system |

---

## 5. Role Assignment Workflow

### 5.1 Assignment Process Flow

```
┌──────────────────────────────────────────────────────────────────────┐
│                       ROLE ASSIGNMENT WORKFLOW                        │
│                                                                       │
│  Requester ──► Submit Role Assignment Request                        │
│                    │                                                  │
│                    ▼                                                  │
│              ┌─────────────┐                                         │
│              │  Validate    │  ─► Check: Requester has permission?   │
│              │  Request     │  ─► Check: Target role valid?           │
│              └──────┬──────┘  ─► Check: Scope valid?                  │
│                     │                                                 │
│              ┌──────┴──────┐                                         │
│              │  Approval    │  ─► Admin approval (always)             │
│              │  Required?   │  ─► Security Lead approval (critical)   │
│              └──────┬──────┘                                         │
│                     │                                                 │
│            ┌────────┴────────┐                                       │
│            │ Yes         No  │                                       │
│            ▼                 ▼                                        │
│    ┌──────────────┐   ┌──────────────┐                               │
│    │ Route for    │   │ Auto-Assign  │                               │
│    │ Approval     │   │ (Viewer role │                               │
│    │ (Admin/Sec)  │   │  only)       │                               │
│    └──────┬───────┘   └──────┬───────┘                               │
│           │                  │                                        │
│    ┌──────┴───────┐          │                                        │
│    │  Approved?   │          │                                        │
│    └──────┬───────┘          │                                        │
│      Yes  │  No              │                                        │
│           │                  │                                        │
│           ▼                  ▼                                        │
│    ┌──────────────┐   ┌──────────────┐                               │
│    │ Notify       │   │ Create Role  │                               │
│    │ Requester   │   │ Binding in   │                               │
│    │ (Rejected)  │   │ Database     │                               │
│    └──────────────┘   └──────┬───────┘                               │
│                              │                                        │
│                              ▼                                        │
│                       ┌──────────────┐                               │
│                       │ Log Audit    │                               │
│                       │ Event        │                               │
│                       └──────┬───────┘                               │
│                              │                                        │
│                              ▼                                        │
│                       ┌──────────────┐                               │
│                       │ Invalidate   │                               │
│                       │ User Token   │                               │
│                       │ Cache        │                               │
│                       └──────────────┘                               │
└──────────────────────────────────────────────────────────────────────┘
```

### 5.2 Self-Service Role Assignment

Viewer role can be self-assigned by any authenticated user:
1. User navigates to Settings → Access Management
2. Clicks "Request Viewer Access"
3. Selects target environment/scope
4. Provides justification (optional)
5. Role is granted immediately; audit event logged

### 5.3 Admin-Approved Role Assignment

All other roles require Admin approval:

```json
{
  "role_binding_request": {
    "target_user_id": "user-67890",
    "target_user_email": "developer@narad.io",
    "role": "developer",
    "scope": {
      "type": "project",
      "id": "proj-talkdelta",
      "environment": "staging"
    },
    "justification": "New developer joining TalkDelta team. Needs access to staging for deployment testing.",
    "expires_at": "2027-07-17T00:00:00Z",
    "requested_by": "user-manager-001"
  }
}
```

### 5.4 Role Binding Expiry

| Role | Default Expiry | Max Expiry | Renewal Required |
|------|---------------|------------|------------------|
| Admin | 180 days | 365 days | Yes (Security Lead approval) |
| Operator | 365 days | 730 days | Yes (Admin approval) |
| Developer | 365 days | 730 days | Yes (Admin or Operator approval) |
| Viewer | No expiry | N/A | No |
| Auditor | 90 days | 180 days | Yes (Admin + Security Lead) |
| Agent | No expiry (session-based) | N/A | Per-certificate (1 hour SVID) |

### 5.5 Deprovisioning Workflow

When a user leaves the organization or changes roles:

1. **Trigger:** HR system integration (SCIM) or manual Admin action
2. **Immediate Actions (T+0):**
   - All active sessions terminated (JWTs invalidated)
   - All role bindings deactivated (soft-deleted)
   - All API keys revoked
   - User marked as `suspended` in identity store
3. **Within 24 Hours (T+24h):**
   - Audit log review for all user activity (past 90 days)
   - Pending approvals reassigned
   - Owned resources transferred to new owner
4. **Within 7 Days (T+7d):**
   - User data export generated and provided to manager
   - Permanent deletion of user PII (per data retention policy)

---

## 6. Default Role Assignments

### 6.1 Bootstrap Admin

When Narad is first deployed, a bootstrap admin account is created:

```yaml
bootstrap_admin:
  username: "admin"
  email: "admin@narad.io"
  role: "admin"
  scope: "global"
  temporary_password: true
  must_change_password: true
  must_enroll_mfa: true
```

### 6.2 Default Service Accounts

| Service Account | Role | Scope | Purpose |
|----------------|------|-------|---------|
| `svc-ncc-server` | `agent` | Global | NCC server internal operations |
| `svc-ssoc-server` | `agent` | Global | SSOC server internal operations |
| `svc-api-gateway` | `agent` | Global | API Gateway proxy operations |
| `svc-monitoring` | `operator` | Global | Monitoring stack (Prometheus, Grafana) |
| `svc-ci-cd` | `developer` | All environments | CI/CD pipeline deployment |
| `svc-vault` | `agent` | Global | Vault integration and secret management |
| `svc-spire` | `agent` | Global | SPIRE certificate operations |
| `svc-kafka` | `agent` | Global | Kafka broker operations |
| `svc-talkdelta-engine` | `agent` | TalkDelta service scope | TalkDelta strategy engine |
| `svc-ganesh-engine` | `agent` | Ganesh service scope | Ganesh service operations |
| `svc-surya-engine` | `agent` | Surya service scope | Surya service operations |

### 6.3 Environment-Specific Defaults

| Environment | Default Viewer Group | Default Operator Group |
|-------------|---------------------|------------------------|
| Production | All employees (auto-assigned) | SRE Team |
| Staging | All engineers | DevOps Team + Developers |
| Development | All engineers | Developers (self-service) |
| Sandbox | Everyone | Everyone |

---

## 7. Role Hierarchy

### 7.1 Hierarchy Diagram

```
                         ┌─────────┐
                         │  Admin  │
                         │ (Global)│
                         └────┬────┘
                              │ inherits all permissions
          ┌───────────────────┼───────────────────┐
          │                   │                   │
          ▼                   ▼                   ▼
   ┌──────────────┐   ┌──────────────┐   ┌──────────────┐
   │   Operator   │   │   Auditor    │   │  (Custom     │
   │ (Environment)│   │  (Global RO) │   │   Roles)     │
   └──────┬───────┘   └──────────────┘   └──────────────┘
          │ inherits
          │ (except user mgmt, billing, security admin)
          │
          ▼
   ┌──────────────┐
   │  Developer   │
   │(Project/Service)│
   └──────┬───────┘
          │ inherits read permissions
          │
          ▼
   ┌──────────────┐
   │   Viewer     │
   │(Environment) │
   └──────────────┘
```

### 7.2 Inheritance Rules

| Parent Role | Child Role | Inherited Permissions |
|-------------|-----------|----------------------|
| Admin | Operator | All except: user.create/delete, role.create/delete, billing.*, system.emergency.*, policy.create/delete |
| Admin | Auditor | All read permissions only |
| Admin | Developer | All read permissions; service CRUD; connection CRUD |
| Operator | Developer | All read permissions; service CRUD; connection CRUD; agent read/health; tunnel read/health |
| Developer | Viewer | All read permissions only |

### 7.3 Blocked Inheritance

The following permissions are **never** inherited—they require explicit assignment to the specific role:

- `system.emergency.access`
- `system.emergency.lockdown`
- `certificate.revoke` (bulk)
- `secret.read` (master key)
- `user.delete`
- `billing.payment.manage`
- `policy.delete`
- `audit.config`

---

## 8. Scope Restrictions

### 8.1 Scope Types

| Scope Type | Description | Example |
|-----------|-------------|---------|
| **Global** | Access to all resources everywhere | `scope: "*"` |
| **Environment** | Limited to a specific environment | `scope: {type: "env", id: "production"}` |
| **Department** | Limited to a business department | `scope: {type: "dept", id: "engineering"}` |
| **Project** | Limited to a specific project/repo | `scope: {type: "project", id: "talkdelta"}` |
| **Service** | Limited to a specific service | `scope: {type: "service", id: "talkdelta-api"}` |
| **Agent** | Limited to a specific agent | `scope: {type: "agent", id: "ag-prod-001"}` |

### 8.2 Scope Evaluation Logic

```
Request: User "dev-alice" wants to READ service "talkdelta-api"

Evaluation steps:
1. Get all role bindings for user "dev-alice"
   → [{role: "developer", scope: {type: "project", id: "talkdelta"}}]
2. Get permissions for role "developer"
   → [service.read, service.list, service.health, ...]
3. Check if "service.read" is in permissions → YES
4. Check scope match:
   - Resource "talkdelta-api" belongs to project "talkdelta"
   - User's scope: project "talkdelta"
   - Match: YES
5. Result: ALLOW
```

```
Request: User "dev-alice" wants to READ service "ganesh-api"

Evaluation steps:
1. Get all role bindings for user "dev-alice"
   → [{role: "developer", scope: {type: "project", id: "talkdelta"}}]
2. Get permissions for role "developer"
   → [service.read, service.list, service.health, ...]
3. Check if "service.read" is in permissions → YES
4. Check scope match:
   - Resource "ganesh-api" belongs to project "ganesh"
   - User's scope: project "talkdelta"
   - Match: NO
5. Result: DENY
```

### 8.3 Multi-Scope Assignment

A user can have multiple role bindings across different scopes:

```json
{
  "user_id": "dev-bob",
  "bindings": [
    {
      "role": "developer",
      "scope": {"type": "project", "id": "talkdelta"},
      "environment": "staging"
    },
    {
      "role": "viewer",
      "scope": {"type": "environment", "id": "production"},
    },
    {
      "role": "developer",
      "scope": {"type": "project", "id": "ganesh"},
      "environment": "development"
    }
  ]
}
```

In this case, the user receives the **union** of all permissions across their bindings, each evaluated within its scope.

### 8.4 Scope Conflict Resolution

When multiple role bindings could apply, the system uses:

1. **Most specific scope wins** – Project scope is more specific than Environment scope
2. **Most permissive within scope** – If two bindings apply to the same scope, the union is used
3. **Explicit deny overrides allow** – If any policy has an explicit deny for the user/role, it takes precedence

---

## 9. API-Level Permission Enforcement

### 9.1 Enforcement Architecture

```
HTTP Request
    │
    ▼
┌──────────────┐
│ API Gateway  │ ← Extract JWT/API Key/Cert → Determine Principal
└──────┬───────┘
       │
       ▼
┌──────────────┐
│  Auth Proxy  │ ← Call OPA Sidecar with: principal, resource, action, scope
└──────┬───────┘
       │
       ▼
┌──────────────┐
│  OPA Engine  │ ← Evaluate Rego policies against RBAC data
└──────┬───────┘
       │
       ▼
   ┌──────┐
   │Allow?│
   └──┬───┘
      │
  ┌───┴───┐
  │       │
 Yes     No
  │       │
  ▼       ▼
Service  403 Forbidden
```

### 9.2 OPA Policy Example (Rego)

```rego
package narad.rbac

import future.keywords.if
import future.keywords.in

# Default deny
default allow := false

# Allow if the user has a role binding with the required permission
allow if {
    # Get the required permission from the request
    required_permission := input.action

    # Get all role bindings for the user
    some binding in data.role_bindings[input.principal.id]

    # Get the permissions for that role
    some permission in data.role_permissions[binding.role]

    # Check if the required permission matches
    permission == required_permission

    # Check scope match
    scope_match(binding.scope, input.resource.scope)

    # Check binding is not expired
    not binding.expired
}

# Scope matching logic
scope_match(binding_scope, resource_scope) if {
    # Global scope matches everything
    binding_scope.type == "global"
}

scope_match(binding_scope, resource_scope) if {
    binding_scope.type == "environment"
    binding_scope.id == resource_scope.environment
}

scope_match(binding_scope, resource_scope) if {
    binding_scope.type == "project"
    binding_scope.id == resource_scope.project
}

scope_match(binding_scope, resource_scope) if {
    binding_scope.type == "service"
    binding_scope.id == resource_scope.service
}

# Explicit deny for suspended users
deny[msg] {
    data.users[input.principal.id].status == "suspended"
    msg := "User account is suspended"
}

# Break-glass override
allow if {
    input.break_glass == true
    input.principal.roles[_] == "admin"
    time.now_ns() < input.break_glass_expiry
}
```

### 9.3 gRPC Interceptor (Go Example)

```go
func UnaryAuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
    // Extract SPIFFE ID from mTLS
    spiffeID, err := spiffe.PeerIDFromContext(ctx)
    if err != nil {
        return nil, status.Errorf(codes.Unauthenticated, "invalid SPIFFE ID: %v", err)
    }

    // Determine the required permission from the gRPC method
    requiredPermission := methodToPermission(info.FullMethod)

    // Evaluate against OPA
    decision, err := opaClient.Evaluate(ctx, OPAInput{
        Principal: Principal{
            ID:    spiffeID.String(),
            Type:  "agent",
        },
        Action:   requiredPermission,
        Resource: extractResource(req),
    })
    if err != nil {
        return nil, status.Errorf(codes.Internal, "authorization error: %v", err)
    }

    if !decision.Allowed {
        return nil, status.Errorf(codes.PermissionDenied, "access denied: %s", decision.DenyReason)
    }

    // Audit log
    auditLog(ctx, spiffeID.String(), requiredPermission, decision.Allowed)

    return handler(ctx, req)
}
```

### 9.4 Middleware for REST APIs

```go
func RBACMiddleware(requiredPermission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        principal := getPrincipalFromContext(c)

        decision, err := evaluateRBAC(RBACRequest{
            Principal:  principal,
            Permission: requiredPermission,
            Resource:   extractResourceFromRequest(c),
        })

        if err != nil || !decision.Allowed {
            c.JSON(403, APIError{
                Code:    "ACCESS_DENIED",
                Message: decision.DenyReason,
            })
            c.Abort()
            return
        }

        c.Next()
    }
}

// Route registration
router.GET("/api/v1/agents", RBACMiddleware("agent.list"), listAgentsHandler)
router.POST("/api/v1/agents", RBACMiddleware("agent.create"), createAgentHandler)
router.PUT("/api/v1/agents/:id", RBACMiddleware("agent.update"), updateAgentHandler)
router.DELETE("/api/v1/agents/:id", RBACMiddleware("agent.delete"), deleteAgentHandler)
```

---

## 10. UI-Level Permission Enforcement

### 10.1 Frontend Permission Model

The frontend loads the user's effective permissions on login and uses them to conditionally render UI elements.

```typescript
// Permission context
interface UserPermissions {
  permissions: Set<string>;  // e.g., {"agent.create", "agent.read", ...}
  scopes: ScopeBinding[];
  role: string;
}

// usePermission hook
function usePermission(permission: string, scope?: Scope): boolean {
  const { permissions, scopes } = useUserPermissions();

  if (!permissions.has(permission)) return false;
  if (scope && !scopeMatches(scopes, scope)) return false;
  return true;
}

// Usage in components
function AgentListPage() {
  const canCreateAgent = usePermission("agent.create");
  const canDeleteAgent = usePermission("agent.delete");

  return (
    <Page>
      <PageHeader title="Agents">
        {canCreateAgent && <Button onClick={handleCreate}>Register Agent</Button>}
      </PageHeader>
      <AgentTable
        onDelete={canDeleteAgent ? handleDelete : undefined}
      />
    </Page>
  );
}
```

### 10.2 Visibility Rules

| Condition | UI Behavior |
|-----------|-------------|
| No permission for action | Hide button/link completely |
| Permission exists but out of scope | Show button but disabled with tooltip |
| Permission exists + in scope | Show button as active |
| Resource is in a locked/read-only state | Show button disabled with "Locked" reason |
| User has break-glass active | Show banner: "Emergency access active. All actions logged." |

### 10.3 Route Protection

```typescript
// Protected route configuration
const routes: RouteConfig[] = [
  {
    path: "/admin/users",
    component: UserManagementPage,
    requiredPermission: "user.list",
    fallback: <AccessDeniedPage />,
  },
  {
    path: "/admin/billing",
    component: BillingPage,
    requiredPermission: "billing.read",
    requiredRoles: ["admin"],
    fallback: <NotFound />,  // Hide existence from non-admins
  },
  {
    path: "/agents",
    component: AgentPage,
    requiredPermission: "agent.list",
    scopeType: "environment",
    fallback: <AccessDeniedPage />,
  },
];
```

### 10.4 Navigation Menu Filtering

```typescript
const menuItems = [
  { label: "Dashboard", icon: "home", path: "/", permission: null },  // Always visible
  { label: "Agents", icon: "server", path: "/agents", permission: "agent.list" },
  { label: "Tunnels", icon: "link", path: "/tunnels", permission: "tunnel.list" },
  { label: "Services", icon: "cube", path: "/services", permission: "service.list" },
  { label: "Audit Logs", icon: "shield", path: "/audit", permission: "audit.read" },
  { label: "Settings", icon: "gear", path: "/settings", permission: null },
  { label: "Admin", icon: "crown", path: "/admin", permission: "user.list", roles: ["admin"] },
  { label: "Billing", icon: "credit-card", path: "/billing", permission: "billing.read", roles: ["admin"] },
];

// Filter menu based on permissions
const visibleItems = menuItems.filter(item => {
  if (!item.permission) return true;
  if (item.roles && !item.roles.includes(user.role)) return false;
  return userPermissions.has(item.permission);
});
```

---

## 11. Audit Logging for Permission Changes

### 11.1 Events Logged

Every RBAC change generates an audit event with the following information:

```json
{
  "event_id": "aud-rbac-2026-07-17-001",
  "timestamp": "2026-07-17T10:30:45.123Z",
  "event_type": "rbac.role_binding.created",
  "severity": "INFO",
  "actor": {
    "user_id": "user-admin-001",
    "email": "admin@narad.io",
    "role": "admin",
    "ip": "10.0.99.50"
  },
  "action": "create",
  "target": {
    "user_id": "user-67890",
    "email": "developer@narad.io"
  },
  "change": {
    "role": "developer",
    "scope": {
      "type": "project",
      "id": "talkdelta",
      "environment": "staging"
    },
    "expires_at": "2027-07-17T00:00:00Z"
  },
  "justification": "New developer joining TalkDelta team. Needs access to staging for deployment testing.",
  "approval": {
    "approved_by": "user-security-lead-001",
    "approval_id": "apr-2026-07-17-002",
    "approved_at": "2026-07-17T10:25:00Z"
  },
  "result": "success"
}
```

### 11.2 RBAC-Specific Audit Events

| Event Type | Trigger | Severity |
|-----------|---------|----------|
| `rbac.role.created` | New custom role created | WARNING |
| `rbac.role.updated` | Role permissions modified | WARNING |
| `rbac.role.deleted` | Custom role removed | WARNING |
| `rbac.role_binding.created` | User assigned to role | INFO |
| `rbac.role_binding.updated` | Role binding modified | INFO |
| `rbac.role_binding.deleted` | User removed from role | INFO |
| `rbac.role_binding.expired` | Role binding reached expiry | INFO |
| `rbac.permission.denied` | Access denied event | WARNING |
| `rbac.permission.denied.critical` | Access denied to sensitive resource | HIGH |
| `rbac.break_glass.activated` | Emergency access activated | CRITICAL |
| `rbac.break_glass.deactivated` | Emergency access ended | HIGH |
| `rbac.scope.created` | New scope created | INFO |
| `rbac.scope.modified` | Scope definition changed | WARNING |
| `rbac.policy.created` | New OPA policy created | WARNING |
| `rbac.policy.modified` | OPA policy modified | HIGH |
| `rbac.policy.deleted` | OPA policy deleted | CRITICAL |

### 11.3 Automated RBAC Audit Reports

The system generates the following automated reports:

| Report | Frequency | Recipients |
|--------|-----------|-----------|
| User Access Review | Quarterly | All managers |
| Privileged Access Report | Monthly | Security Lead |
| Inactive User Report | Monthly | Admin |
| Role Binding Expiry Report | Weekly | Admin, Security Lead |
| Failed Access Attempt Report | Weekly | Security Team |
| Policy Change Report | Real-time (per change) | Security Lead |
| Break-Glass Usage Report | Per incident | CTO, Security Lead |

### 11.4 RBAC Reconciliation

An automated reconciliation job runs every 24 hours:

1. **Source of Truth:** HR system (via SCIM)
2. **Compare:** Active employees vs. users with active role bindings
3. **Alert:** Users with active access but not in HR system (missed deprovisioning)
4. **Alert:** Users in HR but missing default role bindings
5. **Audit:** Discrepancy report generated and sent to Security Lead
6. **Auto-Remediate (optional):** Automatically deactivate orphaned accounts

### 11.5 RBAC Monitoring Alerts

| Alert Name | Condition | Severity | Action |
|-----------|-----------|----------|--------|
| AdminRoleAssigned | Admin role assigned to new user | WARNING | Notify Security Lead |
| AdminRoleRemoved | Last admin removed | CRITICAL | Prevent + notify |
| ExcessiveDenials | >50 permission denials/min from same user | WARNING | Investigate + notify |
| RoleEscalationAttempt | Permission denied for `role.*` operations | HIGH | Notify Security Lead |
| PolicyDeleted | Any OPA policy deleted | HIGH | Notify Security Lead |
| BreakGlassUsed | Break-glass access activated | CRITICAL | Notify CTO, Security Lead |
| ScopeViolation | Access attempted outside allowed scope | MEDIUM | Log + aggregate |
| OrphanedPermissions | Permissions for deregistered agents | LOW | Auto-cleanup after 30 days |

---

## Appendix A: Permission Inheritance Rules Reference

```
admin
├── operator
│   └── developer
│       └── viewer
└── auditor (read-only, all resources)

Inheritance:
  admin > operator > developer > viewer
  admin > auditor (separate path, read-only)

Non-inherited permissions:
  - system.emergency.*        (admin only)
  - billing.*                 (admin only)
  - policy.*                  (admin only)
  - role.* (create/delete)    (admin only)
  - user.* (create/delete)    (admin only)
  - secret.read (master key)  (admin only)
  - subscription.manage       (admin only)
  - certificate.revoke (bulk) (admin only)
```

---

## Appendix B: Custom Role Template

```yaml
custom_role:
  name: "Deployment Manager"
  id: "deployment-manager"
  description: "Can manage service deployments and rollbacks across all environments"
  inherits_from: "developer"
  additional_permissions:
    - "service.deploy"
    - "service.rollback"
    - "service.scale"
    - "config.env.read"
  restricted_permissions:  # Permissions removed from inherited set
    - "service.delete"
  scope: "environment"
  max_session_duration: "4h"
  approval_required: true
  approver_role: "operator"
```

---

**Document Maintainer:** Security Architecture Team
**Review Cycle:** Quarterly (or per major RBAC change)
**Next Review:** October 2026
