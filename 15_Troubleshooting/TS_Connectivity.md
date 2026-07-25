# Narad Troubleshooting — Agent Connectivity

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / Support

## ERR-AGENT-001: Agent Offline / Unreachable

**Severity:** High  
**Symptoms:** Server shows Offline in dashboard. No heartbeat > 10 seconds. Agent status: `unreachable`.

**Root Cause:**
1. Agent process stopped or crashed
2. Network firewall blocking port 8443
3. TLS certificate expired or invalid
4. NCC unreachable or down

**Verification:**
```bash
# Check agent process
ps aux | grep narad-agent   # Linux
Get-Process narad-agent      # Windows

# Check logs
tail -f /var/log/narad/agent.log
type C:\ProgramData\Narad\logs\agent.log

# Test connectivity
telnet ncc-host 8443
Test-NetConnection ncc-host -Port 8443
```

**Resolution:**
1. Restart agent: `systemctl restart narad-agent`
2. Verify firewall: `ufw allow 8443/tcp`
3. Renew certificate if expired
4. Check NCC health: `curl http://ncc:8080/api/v1/health`

**Prevention:**
- Configure agent as systemd service with auto-restart
- Set up monitoring alert for agent heartbeat gap > 10s
- Enable certificate auto-renewal via Vault PKI

## ERR-AGENT-002: Agent Registration Failed

**Symptoms:** Agent starts but shows "registration failed" in logs. Agent not appearing in NCC.

**Causes:** Invalid agent token, NCC URL misconfigured, network unreachable.

**Resolution:**
1. Verify NCC URL in agent config: `/etc/narad/agent.yaml`
2. Regenerate agent token from NCC Dashboard → Agents
3. Check DNS resolution: `nslookup ncc-host`
4. Re-register: `narad-agent --register --token <new-token>`

## ERR-AGENT-003: High Resource Usage

**Symptoms:** Agent consuming > 50 MB RAM or > 5% CPU.

**Resolution:**
1. Check agent version: `narad-agent --version`
2. Update to latest: target < 30 MB binary, < 50 MB RAM
3. Reduce heartbeat interval if needed (default 250ms)
4. Check for memory leak in metric collection
