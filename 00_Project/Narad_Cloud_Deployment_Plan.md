# Narad — Cloud Deployment & Public Platform Plan

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Cloud Architecture & Go-to-Market Plan |
| **Version** | v1.0.0 |
| **Status** | Implementation Ready |
| **Classification** | Internal — Confidential |

---

## 1. THE TWO DEPLOYMENT MODELS

```
═══════════════════════════════════════════════════════════════
MODEL A: NARAD CLOUD (SaaS)
───────────────────────────────────────────────────────────────
narad.io hosted on AWS/Cloudflare
  │
  ├── Public website (narad.io)
  │   • Landing page, features, pricing, docs
  │   • Sign up → get your own NCC instance
  │
  ├── NCC per tenant (narad.io/{tenant})
  │   • PostgreSQL + Redis + NATS per tenant
  │   • Dashboard at narad.io/dashboard
  │   • Agent connects to tenant.narad.io:8443
  │
  └── User's servers (anywhere)
      • One command: curl narad.io/install | bash
      • Agent connects outbound to NCC (no inbound ports)
      • WireGuard tunnels work across internet (NAT traversal)

═══════════════════════════════════════════════════════════════
MODEL B: SELF-HOSTED (Free, Open)
───────────────────────────────────────────────────────────────
User runs everything on their own server
  │
  ├── Download from narad.io/download
  │   • docker compose up (one command)
  │   • Or manual install (PostgreSQL + Redis + NATS + NCC)
  │
  ├── NCC on user's server at localhost:8080 or LAN IP
  │   • Dashboard at http://192.168.1.100:8080
  │   • Agent download FROM their own NCC instance
  │
  └── User's other servers
      • Same one-command install from THEIR NCC
      • curl http://192.168.1.100:8080/api/v1/agent/install.sh | bash
      • WireGuard tunnels within LAN + across internet
═══════════════════════════════════════════════════════════════
```

---

## 2. NARAD.IO — PUBLIC WEBSITE ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────┐
│                      narad.io (Public)                           │
│                                                                  │
│  /                → Landing page (hero, features, how it works) │
│  /features        → Full feature list with screenshots          │
│  /pricing         → Free (self-hosted) / Pro / Enterprise       │
│  /docs            → Documentation (hosted from 00_Project/)     │
│  /download        → Self-hosted download options               │
│  /blog            → Engineering blog                            │
│  /signup          → Create Narad Cloud account                  │
│  /login           → Sign in to Narad Cloud                      │
│                                                                  │
│  Built as: Next.js static site (SSG)                            │
│  Hosted: Cloudflare Pages / Vercel                              │
│  Domain: narad.io                                                │
│  Content: from existing 00_Project/ markdown files              │
└─────────────────────────────────────────────────────────────────┘

After signup/login → redirect to dashboard.narad.io (protected)
```

---

## 3. NARAD CLOUD — SAAS ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────┐
│                    NARAD CLOUD INFRASTRUCTURE                    │
│                                                                  │
│  Cloudflare                                                        │
│  ├── DNS: narad.io, *.narad.io                                   │
│  ├── Tunnel: dashboard → origin (no open ports on origin)       │
│  └── DDoS protection, CDN for static assets                     │
│                                                                  │
│  AWS / Hetzner / VPS                                              │
│  ├── Server 1: NCC (multi-tenant)                               │
│  │   • Each tenant = separate PostgreSQL schema + Redis DB      │
│  │   • JWT with tenant_id claim for isolation                   │
│  │   • Rate limiting per tenant                                 │
│  │   • Dashboard served as static files via NGINX               │
│  │                                                               │
│  ├── Server 2: PostgreSQL (primary + replica)                   │
│  ├── Server 3: NATS cluster (3 nodes)                           │
│  └── Server 4: Backup + Monitoring                              │
│                                                                  │
│  Tenancy:                                                         │
│  • Free tier: 3 servers, 10 users, 5GB storage                  │
│  • Pro: 50 servers, 50 users, 100GB — $199/mo                   │
│  • Enterprise: unlimited — custom pricing                       │
└─────────────────────────────────────────────────────────────────┘
```

---

## 4. ONE-COMMAND INSTALL FLOW

### User Experience

```
User visits narad.io → clicks "Get Started"

Option A: Narad Cloud (SaaS)
  $ curl -sSL https://narad.io/install | bash -s mycompany
  → Agent downloads, installs, connects to mycompany.narad.io
  → User opens dashboard at mycompany.narad.io
  → Done. 30 seconds.

Option B: Self-Hosted
  $ wget https://narad.io/self-hosted/docker-compose.yml
  $ docker compose up -d
  → NCC running at http://localhost:8080
  → Open dashboard, go to Install Agent page
  → Copy command, run on other servers
  → Done. 2 minutes.
```

### The install script (generic)

```bash
#!/bin/bash
# narad.io/install — the universal installer

TENANT="${1:-default}"
NCC_HOST="${2:-narad.io}"
NCC_PORT="${3:-8443}"

echo "=== Narad Agent Installer ==="
echo "Connecting to: ${TENANT}.${NCC_HOST}:${NCC_PORT}"

# Download agent
curl -sSL "https://${NCC_HOST}/api/v1/agent/download/linux/amd64" -o /usr/local/bin/narad-agent
chmod +x /usr/local/bin/narad-agent

# Auto-detect and install
/usr/local/bin/narad-agent --setup --ncc-url "${TENANT}.${NCC_HOST}:${NCC_PORT}"

echo ""
echo "✓ Done! Manage this server at: https://${TENANT}.${NCC_HOST}:8080/servers"
```

---

## 5. INTERNET TUNNELING — HOW IT WORKS

```
═══════════════════════════════════════════════════════════════
SCENARIO: MUMBAI OFFICE ↔ DELHI OFFICE ↔ CLOUD SERVER
═══════════════════════════════════════════════════════════════

Mumbai (192.168.1.x)              Delhi (10.0.0.x)            AWS (172.31.x.x)
┌─────────────────┐              ┌─────────────────┐         ┌─────────────────┐
│ Narad Agent     │──WireGuard──│ Narad Agent     │         │ NCC (Cloud)     │
│ 100.64.0.2      │   Tunnel    │ 100.64.0.3      │         │ 100.64.0.1      │
│                 │◄───────────►│                 │         │                 │
│ Talks to Delhi  │   Internet   │ Talks to Mumbai │         │ Orchestrates    │
│ via 100.64.0.3  │  (encrypted) │ via 100.64.0.2  │         │ all tunnels     │
└────────┬────────┘              └────────┬────────┘         └────────┬────────┘
         │                                │                          │
         │ All connected via WireGuard mesh                          │
         │ NCC mediates key exchange, allocates IPs                   │
         │ All traffic encrypted with ChaCha20-Poly1305              │
         │ NAT traversal: agents connect OUTBOUND to NCC             │
         │ No firewall rules needed on any server                    │
         │ Works across: LAN, WAN, 4G, behind NAT, behind CGNAT     │
         └──────────────────────────────────────────────────────────┘
```

### Cloudflare Tunnel option (alternative to WireGuard)

```
For servers behind strict NAT that can't use WireGuard:

Server behind NAT                Cloudflare Edge            NCC
┌──────────────┐                ┌──────────────┐         ┌──────────┐
│ Narad Agent  │──QUIC tunnel──│ Cloudflare    │──HTTPS──│ NCC      │
│ cloudflared  │   outbound    │ Edge          │         │          │
│              │               │               │         │          │
│ No ports     │               │ Public        │         │          │
│ No public IP │               │ endpoint      │         │          │
└──────────────┘               └──────────────┘         └──────────┘

Same result: agent connects outbound, tunnels established, zero firewall changes.
cloudflared tunnel is auto-installed by agent if WireGuard is unavailable.
```

---

## 6. MCP INTEGRATION FOR AI CODING ASSISTANTS

```
User runs Narad (cloud or self-hosted)
    │
    ▼
Gets MCP configuration from Dashboard → Settings → MCP
    │
    ▼
Copies into their AI assistant config:

  {
    "mcpServers": {
      "narad": {
        "command": "narad-mcp",
        "env": {
          "NARAD_NCC_URL": "https://mycompany.narad.io:8080",
          "NARAD_NCC_TOKEN": "nar_sk_live_xxxx"
        }
      }
    }
  }

    │
    ▼
AI assistant can now:
  • "Show me all servers" → calls list_servers
  • "Why is Server-4 slow?" → calls get_server_health + get_metrics
  • "Deploy v2.4.0 to web-prod-01" → calls deploy_application
  • "Create WireGuard tunnel to AIQ-18" → calls create_tunnel_link
  • "Show security risks" → calls get_ai_insights

Supported: OpenCode, Claude Code, Antigravity, Cursor, Windsurf,
           ZCode, Kimi Code, Codex, VS Code Copilot, Continue
```

---

## 7. IMPLEMENTATION PLAN

### Phase 1: Public Website (Week 1-2)

| Task | Details |
|---|---|
| Create Next.js project for narad.io | Landing page, features, pricing |
| Generate docs from `00_Project/` markdown | Use `next-mdx-remote` or Docusaurus |
| `/download` page | Docker compose file, manual install guide |
| `/install` endpoint | Universal bash/PowerShell script |
| Deploy to Cloudflare Pages | Free tier, global CDN |

### Phase 2: Narad Cloud SaaS (Week 3-4)

| Task | Details |
|---|---|
| Multi-tenant NCC | Tenant isolation via PostgreSQL schemas |
| Signup/Login with Stripe billing | Auth0 or custom JWT |
| Per-tenant NCC URL | `{tenant}.narad.io:8443` or path-based |
| Rate limiting per tenant | Token bucket, Redis-backed |
| Cloudflare Tunnel for dashboard | No open ports on origin |

### Phase 3: Self-Hosted Package (Week 5)

| Task | Details |
|---|---|
| Docker Compose one-liner | `docker compose up -d` starts everything |
| `.env` template | User fills in passwords, domains |
| Auto SSL via Caddy/Traefik | LetsEncrypt auto-renew |
| One-click agent download from local NCC | Same endpoint, different URL |

### Phase 4: Internet Tunneling (Week 6)

| Task | Details |
|---|---|
| WireGuard NAT traversal | STUN/TURN for peer discovery |
| Cloudflare Tunnel integration | Agent auto-installs cloudflared if needed |
| Public tunnel endpoints | NCC exposes public WireGuard endpoint |
| Bandwidth-adaptive compression | zstd for WAN links |

### Phase 5: Launch (Week 7-8)

| Task | Details |
|---|---|
| Production hardening | Rate limits, DDoS protection, backups |
| Monitoring | Prometheus + Grafana + Uptime Kuma |
| Documentation site | Full docs from existing KB |
| Launch blog post | Technical deep-dive |
| Hacker News / Reddit launch | Open source announcement |

---

## 8. PRICING MODEL

```
═══════════════════════════════════════════════════════════════
FREE (Self-Hosted)
───────────────────────────────────────────────────────────────
• Full Narad platform on your own server
• Unlimited servers, users, tunnels
• Community support (GitHub Discussions)
• No cloud features (no multi-tenancy, no managed DB)
• $0

PRO (Narad Cloud)
───────────────────────────────────────────────────────────────
• Hosted NCC + PostgreSQL + Redis + NATS
• Up to 50 servers, 50 users
• 100GB storage, 5TB transfer
• Email support, 99.9% SLA
• $199/month

ENTERPRISE (Narad Cloud)
───────────────────────────────────────────────────────────────
• Unlimited servers, users
• Dedicated NCC instance
• Custom storage, bandwidth
• SSO (Azure AD, Okta), audit logs
• Priority support, 99.99% SLA
• Custom pricing
═══════════════════════════════════════════════════════════════
```

---

## 9. USER JOURNEY (END TO END)

```
1. Developer finds narad.io via Google/HN/Reddit
   ↓
2. Reads landing page: "One command to connect all your servers"
   ↓
3. Chooses: Self-Hosted (free) or Narad Cloud (managed)
   ↓
4a. SELF-HOSTED:
    • Copies docker-compose.yml
    • docker compose up -d
    • Opens http://localhost:8080
    • Downloads agent from own NCC → installs on other servers
    • Configures MCP for AI assistant
    • Done. All servers connected, visible in dashboard.
   ↓
4b. NARAD CLOUD:
    • Signs up at narad.io/signup
    • Copies one-liner: curl narad.io/install | bash -s mycompany
    • Runs on each server
    • Opens mycompany.narad.io/dashboard
    • All servers appear within 30 seconds
    • Configures MCP for AI assistant
    • Done.
   ↓
5. Ongoing:
    • Manage PM2, IIS, Docker from dashboard
    • AI copilot diagnoses issues
    • Automation engine self-heals
    • WireGuard tunnels connect everything
    • Knowledge graph shows full topology
    • Blueprint engine deploys entire stacks
```

---

## 10. WHAT EXISTS vs WHAT'S NEEDED

| Component | Status | To Build |
|---|---|---|
| NCC Backend | ✅ Complete | Multi-tenant isolation |
| Agent | ✅ Complete | Internet NAT traversal |
| Dashboard | ✅ 36 pages | Public website (narad.io) |
| MCP Server | ✅ Complete | Token management UI |
| WireGuard Orchestrator | ✅ Complete | STUN/TURN for NAT |
| Agent Installer | ✅ Complete | Cloud install script |
| Docker Compose | ✅ Exists | Polish for self-hosted |
| Public Website | ⬜ | Next.js landing + docs |
| SaaS Billing | ⬜ | Stripe integration |
| Multi-tenant NCC | ⬜ | Schema isolation per tenant |
| Cloudflare Tunnel | ⬜ | Agent cloudflared integration |
| Documentation Site | ⬜ | MDX from existing KB |
| Blog | ⬜ | Engineering blog |

---

*Document Version: v1.0.0*
*Status: Architecture Plan — Ready for Phase 1*
*Target Launch: 8 weeks*
