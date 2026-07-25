# Narad Enterprise — Installation Knowledge Base

## Hardware Requirements

| Component | Minimum | Recommended | Production |
|-----------|---------|-------------|------------|
| CPU | 2 cores | 4 cores | 8+ cores |
| RAM | 4 GB | 8 GB | 16+ GB |
| Disk | 20 GB SSD | 50 GB SSD | 100+ GB NVMe |
| Network | 100 Mbps | 1 Gbps | 10 Gbps |

## Supported Operating Systems

| OS | Version | Architecture |
|----|---------|-------------|
| Windows | 10, 11, Server 2019, Server 2022 | x64 |
| Linux | Ubuntu 22.04+, RHEL 9+, Debian 12+ | x64, ARM64 |
| Docker | Engine 24+, Compose 2.20+ | x64, ARM64 |
| Kubernetes | 1.28+ | x64 |

## Software Prerequisites

| Software | Version | Purpose |
|----------|---------|---------|
| .NET Runtime | 8.0+ | Windows Service Host |
| VC++ Redist | 14.40+ | Native components |
| PowerShell | 7.0+ | Administration scripts |
| PostgreSQL | 15+ | Primary database |
| Redis | 7+ | Cache & pub/sub |
| NATS | 2+ | Message bus |

## Port Matrix

| Port | Service | Protocol | Required |
|------|---------|----------|----------|
| 8080 | NCC API | HTTP/HTTPS | Yes |
| 5173 | Dashboard | HTTP | Dev only |
| 5432/2022 | PostgreSQL | TCP | Yes |
| 6379 | Redis | TCP | Yes |
| 4222 | NATS | TCP | Yes |
| 8222 | NATS Monitoring | HTTP | No |
| 8443 | gRPC Agent | mTLS | Yes |
| 9090 | Prometheus | HTTP | No |

## Installation Modes

| Mode | Components | Use Case |
|------|-----------|----------|
| Full | NCC + Agent + Dashboard | All-in-one deployment |
| Control Center | NCC + Dashboard | Central management |
| Agent Only | Narad Agent | Remote servers |
| HA Node | NCC (additional) | High availability |
| Development | All + debug tools | Local development |

## Silent Installation

```powershell
# Windows
NaradInstaller.exe /silent /config=install-config.json

# Linux
./narad-install.sh --silent --config install-config.yaml
```

## Environment Variables (Dev Mode)

```env
NARAD_SERVER_PORT=8080
NARAD_DB_HOST=localhost
NARAD_DB_PORT=2022
NARAD_DB_NAME=narad
NARAD_DB_USER=narad
NARAD_DB_PASSWORD=narad
NARAD_DB_SSLMODE=disable
NARAD_REDIS_HOST=localhost
NARAD_REDIS_PORT=6379
NARAD_NATS_URL=nats://localhost:4222
NARAD_LOG_LEVEL=debug
NARAD_LOG_FORMAT=text
NARAD_JWT_SECRET=dev-secret-change-in-production
NARAD_DEEPSEEK_KEY=
NARAD_OPENAI_KEY=
NARAD_CLAUDE_KEY=
```

## Post-Installation Validation

After installation, verify:
1. NCC API: `curl http://localhost:8080/api/v1/health`
2. Server Registry: `curl http://localhost:8080/api/v1/servers`
3. Agent Registration: Check gRPC on port 8443
4. Metrics: `curl http://localhost:8080/metrics`
5. Dashboard: Open `http://localhost:5173`

## Upgrade Guide

1. Backup database: `pg_dump narad > narad-backup.sql`
2. Stop services: `docker compose down`
3. Pull new images: `docker compose pull`
4. Run migration: Automatic on NCC start
5. Verify health: Check `/api/v1/health`

## Troubleshooting

### ERR-AGENT-001: Agent Offline
- Check: `systemctl status narad-agent`
- Verify firewall: port 8443 open
- Check agent logs: `/var/log/narad/agent.log`

### ERR-DB-001: Database Connection
- Check PostgreSQL running: `pg_isready`
- Verify credentials in `.env`
- Check port accessible: `telnet localhost 2022`

### ERR-TUN-001: Tunnel Failed
- Verify agent registered
- Check mTLS certificates
- Review tunnel logs

## Deployment Checklist

- [ ] Hardware meets requirements
- [ ] OS updated and patched
- [ ] Firewall rules configured
- [ ] Database provisioned
- [ ] Certificates issued
- [ ] NCC installed and healthy
- [ ] Agent installed and registered
- [ ] Dashboard accessible
- [ ] Backups configured
- [ ] Monitoring enabled
- [ ] AI provider configured
- [ ] Documentation reviewed
- [ ] Run diagnostics: `/diagnostics`
