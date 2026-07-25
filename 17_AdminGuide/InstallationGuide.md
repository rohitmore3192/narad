# Narad Enterprise Installation Guide

## Document Information

| Field | Value |
|-------|-------|
| Version | 1.0.0-rc1 |
| Last Updated | 2026-07-18 |
| Audience | System Administrators, DevOps Engineers |

---

## 1. System Requirements

### Windows
- Windows 10/11 Pro/Enterprise or Windows Server 2016+
- 64-bit architecture
- 8GB RAM minimum (16GB recommended)
- 10GB free disk space
- Administrator privileges
- PowerShell 5.1+
- .NET Runtime 8.0

### Linux
- Ubuntu 20.04/22.04, RHEL 8/9, or Debian 11/12
- 64-bit (x86_64 or aarch64)
- 8GB RAM minimum (16GB recommended)
- 10GB free disk space
- Root/sudo access
- systemd

### Database
- PostgreSQL 14+ (primary)
- Redis 7+ (cache)
- NATS 2+ (message bus)

### Network Requirements

| Port | Protocol | Component |
|------|----------|-----------|
| 8080 | HTTP/HTTPS | NCC API + Dashboard |
| 8443 | gRPC (mTLS) | Agent Communication |
| 5432 | TCP | PostgreSQL |
| 6379 | TCP | Redis |
| 4222 | TCP | NATS |
| 10000-11000 | TCP (mTLS) | Agent-to-Agent Tunnels |

---

## 2. Installation Modes

| Mode | Description |
|------|-------------|
| **Full Installation** | NCC + Agent + Dashboard (all-in-one) |
| **Control Center Only** | NCC + Dashboard only |
| **Agent Only** | Narad Agent on managed server |
| **High Availability** | Multi-node NCC cluster |
| **Development** | All components with debug logging |

---

## 3. Windows Installation

```powershell
# Interactive
.\Install-Narad.ps1

# Silent (automated)
.\Install-Narad.ps1 -Silent -Mode Full -DBPassword "secret" -OrgName "MyOrg"

# Agent only
.\Install-Narad.ps1 -Mode AgentOnly -ConfigFile .\agent-config.json
```

### Steps
1. Run PowerShell as Administrator
2. Execute `Install-Narad.ps1`
3. Follow the guided setup wizard
4. Post-installation health check runs automatically
5. Open `http://localhost:8080` for dashboard

---

## 4. Linux Installation

```bash
# Full installation
sudo bash install-narad.sh full

# Agent only
sudo bash install-narad.sh agentonly

# With custom path
sudo bash install-narad.sh full /opt/custom-narad
```

### Environment Variables
```bash
export DB_HOST=db.example.com
export DB_PORT=5432
export DB_NAME=narad
export DB_USER=narad
export DB_PASSWORD=secret
export API_PORT=8080
sudo -E bash install-narad.sh full
```

---

## 5. Docker Deployment

```bash
docker compose up -d
```

Services: PostgreSQL, Redis, NATS, NCC, Dashboard, Prometheus, Grafana

---

## 6. Post-Installation Validation

After installation, verify:

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Dashboard
open http://localhost:8080

# Metrics
curl http://localhost:8080/metrics

# Agent status
curl http://localhost:8080/api/v1/agents
```

### Health Score
Installation produces a health score (0-100) based on:
- Services running
- Database connectivity
- API responsiveness
- Agent registration
- Certificate validity
- Monitoring enabled

---

## 7. Backup & Restore

```bash
# Backup
sudo bash deploy/linux/backup-narad.sh

# Restore
sudo bash deploy/linux/restore-narad.sh /opt/narad/backups/narad-backup-20260718.tar.gz
```

Backup includes: configuration, database dump, certificates, logs.

---

## 8. Troubleshooting

| Symptom | Check | Resolution |
|---------|-------|------------|
| NCC won't start | `systemctl status narad-ncc` | Check port 8080 availability |
| Agent offline | Agent logs at `/var/log/narad/agent.log` | Verify NCC URL and certificates |
| Database errors | `psql -U narad -d narad -c "SELECT 1"` | Check PostgreSQL is running |
| Dashboard blank | Browser console for JS errors | Clear cache, check API proxy |
| TLS handshake failed | Certificate expiry | Renew via Vault PKI or regenerate |

---

## 9. Upgrade Guide

1. Backup: `sudo bash deploy/linux/backup-narad.sh`
2. Stop services: `systemctl stop narad-ncc narad-agent`
3. Replace binaries in `/opt/narad/`
4. Database migration runs automatically on NCC start
5. Start services: `systemctl start narad-ncc narad-agent`
6. Verify: `curl http://localhost:8080/api/v1/health`

### Rollback
1. Stop services
2. Restore from backup: `sudo bash deploy/linux/restore-narad.sh <backup-file>`
3. Start services
