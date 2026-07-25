# Organization, Environment & Site Management — Design Specification

## Document Information

| Field | Value |
|---|---|
| Document Type | Module Design |
| Version | v1.0.0 |
| Status | Review |
| Sprint | 09 |
| Owner | Architect |
| Last Updated | 2026-07-18 |

---

## 1. Overview

This module provides hierarchical management of organizations, environments, and sites within the Narad platform. It enables multi-tenancy, environment isolation, and physical/logical site grouping of infrastructure.

## 2. Entity Model

```
Organization (top-level tenant)
  └── Environment (dev, staging, uat, prod)
       └── Site (data center, region, physical location)
            └── Server (registered servers assigned to site)
```

| Entity | Description | Example |
|---|---|---|
| **Organization** | Top-level tenant/company | "AlgoIQ" |
| **Environment** | Deployment tier within an org | "Production", "Staging", "Development" |
| **Site** | Physical or logical location | "aws-us-east-1", "on-prem-dc4" |

## 3. Data Model

```sql
CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    logo_url TEXT,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE environments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations(id),
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) CHECK (type IN ('development','staging','uat','production','dr','sandbox')),
    color VARCHAR(7),       -- Hex color for UI
    description TEXT,
    is_default BOOLEAN DEFAULT false,
    sort_order INT DEFAULT 0,
    UNIQUE(organization_id, name),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE sites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    environment_id UUID REFERENCES environments(id),
    name VARCHAR(255) NOT NULL,
    location VARCHAR(255),   -- aws:us-east-1a, on-prem:dc4
    provider VARCHAR(50),    -- aws, azure, gcp, on-prem
    region VARCHAR(100),
    coordinates POINT,       -- lat/lng for geo map
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE site_server_assignments (
    site_id UUID REFERENCES sites(id),
    server_id UUID REFERENCES servers(id),
    assigned_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (site_id, server_id)
);
```

## 4. API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/v1/organizations` | List organizations |
| `POST` | `/api/v1/organizations` | Create organization |
| `GET` | `/api/v1/organizations/{id}` | Get organization details |
| `PUT` | `/api/v1/organizations/{id}` | Update organization |
| `GET` | `/api/v1/organizations/{id}/environments` | List environments |
| `POST` | `/api/v1/organizations/{id}/environments` | Create environment |
| `GET` | `/api/v1/environments/{id}/sites` | List sites in environment |
| `POST` | `/api/v1/environments/{id}/sites` | Create site |
| `POST` | `/api/v1/sites/{id}/servers` | Assign server to site |
| `DELETE` | `/api/v1/sites/{id}/servers/{serverId}` | Remove server from site |

## 5. Environment Isolation

| Feature | Implementation |
|---|---|
| Data isolation | `environment_id` column on all entities; queries always scoped |
| Configuration | Per-environment config overrides via config hierarchy |
| RBAC | Roles scoped to specific environments |
| Dashboard | Environment selector; data filtered by selection |

---

*Document Status: Review*
