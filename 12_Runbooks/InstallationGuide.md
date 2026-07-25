# Narad Installation Guide

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Control Center Installation](#control-center-installation)
3. [Agent Installation — Linux](#agent-installation--linux)
4. [Agent Installation — Windows](#agent-installation--windows)
5. [Post-Installation Configuration](#post-installation-configuration)
6. [Verification Steps](#verification-steps)
7. [Troubleshooting Common Installation Issues](#troubleshooting-common-installation-issues)
8. [Silent / Unattended Installation for Mass Deployment](#silent--unattended-installation-for-mass-deployment)

---

## Prerequisites

### Control Center (NCC)

| Component | Minimum Requirement | Recommended |
|---|---|---|
| **OS** | Ubuntu 20.04 / RHEL 8 / Rocky Linux 8 / Windows Server 2019 | Ubuntu 22.04 LTS |
| **CPU** | 4 vCPUs | 8+ vCPUs |
| **RAM** | 8 GB | 16 GB |
| **Disk** | 50 GB SSD | 100+ GB SSD (NVMe preferred) |
| **Database** | PostgreSQL 14+ or MySQL 8.0+ | PostgreSQL 15 |
| **Redis** | 6.2+ | 7.0+ |
| **Network** | Static IP, outbound internet access for license validation | Static IP |
| **Certificates** | Valid TLS certificate (wildcard recommended) | CA-signed wildcard certificate |
| **Ports** | 443 (Web UI), 8443 (Agent gRPC), 5432 (PostgreSQL) | 443, 8443 |

### Agent

| Component | Linux | Windows |
|---|---|---|
| **OS** | Kernel 4.15+, glibc 2.27+ | Windows Server 2016+ / Windows 10+ |
| **CPU** | 1 vCPU | 1 vCPU |
| **RAM** | 256 MB | 512 MB |
| **Disk** | 200 MB | 300 MB |
| **Network** | Outbound to NCC on port 8443 | Outbound to NCC on port 8443 |
| **Firewall** | Egress rule for NCC:8443 | Egress rule for NCC:8443 |

### General Prerequisites

- `systemd` (Linux) or Windows Service Manager (Windows)
- `curl` or `wget` for downloading packages
- Root / Administrator access
- NTP time synchronization enabled (max 30-second drift)
- DNS resolution of NCC hostname from all agent hosts

---

## Control Center Installation

### Step 1 — Prepare the Database

```sql
-- PostgreSQL
CREATE ROLE narad WITH LOGIN PASSWORD 'StrongP@ssw0rd123';
CREATE DATABASE narad_ncc OWNER narad;
GRANT ALL PRIVILEGES ON DATABASE narad_ncc TO narad;

-- Create the schema
\c narad_ncc
CREATE SCHEMA IF NOT EXISTS ncc AUTHORIZATION narad;
```

For MySQL:

```sql
CREATE DATABASE narad_ncc CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'narad'@'localhost' IDENTIFIED BY 'StrongP@ssw0rd123';
GRANT ALL PRIVILEGES ON narad_ncc.* TO 'narad'@'localhost';
FLUSH PRIVILEGES;
```

### Step 2 — Install Redis

```bash
# Ubuntu
sudo apt update && sudo apt install redis-server -y
sudo systemctl enable redis-server
sudo systemctl start redis-server

# Verify
redis-cli ping
# Expected: PONG
```

### Step 3 — Download and Install NCC

```bash
# Add Narad repository
curl -fsSL https://repo.narad.io/gpg.key | sudo gpg --dearmor -o /usr/share/keyrings/narad-archive-keyring.gpg

echo "deb [signed-by=/usr/share/keyrings/narad-archive-keyring.gpg] https://repo.narad.io/ stable main" | \
  sudo tee /etc/apt/sources.list.d/narad.list

sudo apt update
sudo apt install narad-ncc -y
```

For RHEL/Rocky:

```bash
sudo rpm --import https://repo.narad.io/gpg.key
sudo tee /etc/yum.repos.d/narad.repo <<EOF
[narad]
name=Narad Repository
baseurl=https://repo.narad.io/rpm/\$basearch
enabled=1
gpgcheck=1
EOF

sudo dnf install narad-ncc -y
```

### Step 4 — Generate Default Configuration

```bash
sudo narad-ncc config init --output /etc/narad/ncc.yaml
```

Edit `/etc/narad/ncc.yaml`:

```yaml
server:
  host: 0.0.0.0
  port: 443
  agent_port: 8443
  tls_cert: /etc/narad/certs/fullchain.pem
  tls_key: /etc/narad/certs/privkey.pem

database:
  driver: postgres
  host: localhost
  port: 5432
  name: narad_ncc
  user: narad
  password: StrongP@ssw0rd123
  max_connections: 100
  ssl_mode: require

redis:
  host: localhost
  port: 6379
  db: 0
  password: ""

auth:
  jwt_secret: "<generate-with: openssl rand -base64 64>"
  session_timeout: 3600
  mfa_enabled: false

license:
  key: ""

logging:
  level: info
  output: /var/log/narad/ncc.log
  max_size_mb: 100
  max_backups: 10
  max_age_days: 30
```

### Step 5 — Place TLS Certificates

```bash
sudo mkdir -p /etc/narad/certs
sudo cp /path/to/fullchain.pem /etc/narad/certs/fullchain.pem
sudo cp /path/to/privkey.pem /etc/narad/certs/privkey.pem
sudo chmod 600 /etc/narad/certs/privkey.pem
sudo chown narad:narad /etc/narad/certs/*
```

### Step 6 — Initialize Database Schema

```bash
sudo narad-ncc migrate --direction up
# Expected output:
# Migration 001_create_users_table... OK
# Migration 002_create_agents_table... OK
# Migration 003_create_connections_table... OK
# ...
# All migrations completed successfully.
```

### Step 7 — Create Initial Admin User

```bash
sudo narad-ncc admin create \
  --username admin \
  --email admin@company.com \
  --password "ChangeMe123!" \
  --role superadmin
```

### Step 8 — Start the Service

```bash
sudo systemctl daemon-reload
sudo systemctl enable narad-ncc
sudo systemctl start narad-ncc
```

### Step 9 — Verify NCC is Running

```bash
sudo systemctl status narad-ncc
# Expected: active (running)

curl -k https://localhost/api/v1/health
# Expected: {"status":"healthy","version":"3.x.x","uptime":"..."}

sudo journalctl -u narad-ncc -f
# Monitor logs for errors
```

---

## Agent Installation — Linux

### Step 1 — Obtain Agent Token

1. Log in to the NCC Web UI at `https://<ncc-host>`
2. Navigate to **Agents** → **Generate Token**
3. Choose an agent group or create a new one
4. Copy the generated token — it is displayed only once

### Step 2 — Install via Package Manager

**Ubuntu / Debian:**

```bash
curl -fsSL https://repo.narad.io/gpg.key | sudo gpg --dearmor -o /usr/share/keyrings/narad-archive-keyring.gpg

echo "deb [signed-by=/usr/share/keyrings/narad-archive-keyring.gpg] https://repo.narad.io/ stable main" | \
  sudo tee /etc/apt/sources.list.d/narad.list

sudo apt update
sudo apt install narad-agent -y
```

**RHEL / Rocky / Alma:**

```bash
sudo rpm --import https://repo.narad.io/gpg.key
sudo tee /etc/yum.repos.d/narad.repo <<EOF
[narad]
name=Narad Repository
baseurl=https://repo.narad.io/rpm/\$basearch
enabled=1
gpgcheck=1
EOF

sudo dnf install narad-agent -y
```

### Step 3 — Configure the Agent

```bash
sudo narad-agent config init \
  --ncc-host ncc.company.com \
  --ncc-port 8443 \
  --token "<agent-token-from-step-1>" \
  --output /etc/narad/agent.yaml
```

Edit `/etc/narad/agent.yaml` for advanced settings:

```yaml
ncc:
  host: ncc.company.com
  port: 8443
  tls_skip_verify: false
  tls_ca_cert: /etc/narad/certs/ca.pem
  reconnect_interval: 5s
  heartbeat_interval: 30s

agent:
  id: ""                   # Auto-generated if empty
  name: ""                 # Auto-detected hostname if empty
  group: production
  tags:
    - linux
    - us-east-1
  data_dir: /var/lib/narad-agent

tunnels:
  max_concurrent: 50
  idle_timeout: 300s
  buffer_size: 65536

logging:
  level: info
  output: /var/log/narad/agent.log
  max_size_mb: 50
  max_backups: 5
```

### Step 4 — Start and Enable the Agent

```bash
sudo systemctl daemon-reload
sudo systemctl enable narad-agent
sudo systemctl start narad-agent
```

### Step 5 — Verify Agent Registration

```bash
sudo systemctl status narad-agent
# Expected: active (running)

sudo journalctl -u narad-agent -f
# Look for: "Agent registered successfully with NCC"
#           "WebSocket connection established"

# From NCC UI:
# Navigate to Agents → Agent List → Confirm the new agent appears as "Online"
```

---

## Agent Installation — Windows

### Step 1 — Obtain Agent Token

Same as Linux — follow the steps in the [Linux section](#step-1--obtain-agent-token) above.

### Step 2 — Download Installer

1. Navigate to `https://ncc.company.com/downloads`
2. Download `narad-agent-windows-amd64-3.x.x.msi`
3. Verify the SHA256 checksum:

```powershell
Get-FileHash -Path .\narad-agent-windows-amd64-3.x.x.msi -Algorithm SHA256
```

### Step 3 — Install via MSI (GUI)

1. Double-click the MSI file
2. **Welcome** → Next
3. **License Agreement** → Accept → Next
4. **NCC Address** → Enter `ncc.company.com:8443`
5. **Agent Token** → Paste the token
6. **Agent Group** → Select from dropdown or type
7. **Installation Path** → Default: `C:\Program Files\Narad\Agent`
8. **Install** → Wait for completion
9. **Finish**

### Step 4 — Verify Windows Service

```powershell
Get-Service -Name NaradAgent

# Expected:
# Status   Name               DisplayName
# ------   ----               -----------
# Running  NaradAgent         Narad Agent Service
```

### Step 5 — Check Logs

```powershell
Get-Content "C:\ProgramData\Narad\Agent\logs\agent.log" -Tail 30
```

---

## Post-Installation Configuration

### 1. License Activation

```bash
sudo narad-ncc license activate --key "XXXX-XXXX-XXXX-XXXX"
```

Verify:

```bash
sudo narad-ncc license status
# Expected output includes expiration date and agent limit
```

### 2. SMTP Configuration (Alerts)

Edit `/etc/narad/ncc.yaml`:

```yaml
smtp:
  host: smtp.company.com
  port: 587
  username: alerts@company.com
  password: "<smtp-password>"
  use_tls: true
  from_address: narad-ncc@company.com
```

Restart NCC:

```bash
sudo systemctl restart narad-ncc
```

### 3. LDAP / SAML Integration

```bash
sudo narad-ncc auth ldap configure \
  --server ldap.company.com:389 \
  --base-dn "dc=company,dc=com" \
  --bind-dn "cn=readonly,dc=company,dc=com" \
  --bind-password "<password>" \
  --user-filter "(uid={{username}})"
```

For SAML:

```yaml
auth:
  saml:
    enabled: true
    idp_metadata_url: https://idp.company.com/metadata
    sp_entity_id: narad-ncc
    sp_acs_url: https://ncc.company.com/api/v1/auth/saml/acs
    attribute_mapping:
      username: NameID
      email: email
      groups: groups
```

### 4. Agent Group Defaults

```yaml
agent_defaults:
  group: default
  auto_approve: false
  max_agent_count: 1000
  tags_template:
    - env:production
```

### 5. Backup Configuration

```bash
sudo narad-ncc config set backup.schedule "0 2 * * *"
sudo narad-ncc config set backup.retention_days 30
sudo narad-ncc config set backup.destination "s3://narad-backups/ncc/"
```

---

## Verification Steps

### NCC Verification Checklist

| Check | Command / Action | Expected Result |
|---|---|---|
| Service running | `systemctl status narad-ncc` | `active (running)` |
| Web UI accessible | Browse `https://ncc.company.com` | Login page loads |
| API health | `curl -k https://localhost/api/v1/health` | `{"status":"healthy"}` |
| Database connectivity | `narad-ncc db ping` | `Database connection OK` |
| Redis connectivity | `narad-ncc redis ping` | `Redis connection OK` |
| Logs error-free | `journalctl -u narad-ncc --since "5 min ago" \| grep -i error` | No output |
| License valid | `narad-ncc license status` | Valid, not expired |

### Agent Verification Checklist

| Check | Command / Action | Expected Result |
|---|---|---|
| Service running (Linux) | `systemctl status narad-agent` | `active (running)` |
| Service running (Windows) | `Get-Service NaradAgent` | `Running` |
| Registered in NCC | Agents page in Web UI | Agent shows "Online" |
| Heartbeat received | Agent detail page | Last heartbeat < 1 min ago |
| Tunnel capability | Create test connection from NCC | Tunnel establishes successfully |

### End-to-End Smoke Test

```bash
# From NCC server
narad-ncc test connection \
  --source-agent prod-web-01 \
  --target-agent prod-db-01 \
  --protocol tcp \
  --port 5432
# Expected: "Connection test succeeded. Tunnel established in 120ms."
```

---

## Troubleshooting Common Installation Issues

### NCC Fails to Start — Port Conflict

**Symptom:** `systemctl status narad-ncc` shows `failed`; logs contain `bind: address already in use`

**Solution:**

```bash
sudo ss -tlnp | grep -E '443|8443'
# Identify the process using the port
sudo systemctl stop <conflicting-service>
sudo systemctl restart narad-ncc
```

### Agent Won't Register — TLS Error

**Symptom:** Agent logs show `x509: certificate signed by unknown authority`

**Solution:**

```bash
# Option A: Import CA certificate
sudo cp company-ca.pem /etc/narad/certs/ca.pem
# Update agent.yaml:
#   tls_ca_cert: /etc/narad/certs/ca.pem

# Option B: (Dev only) Skip verification
#   tls_skip_verify: true

sudo systemctl restart narad-agent
```

### Agent Won't Register — Token Invalid

**Symptom:** Agent logs show `authentication failed: invalid token`

**Solution:**
1. Generate a new token from NCC UI
2. Update `/etc/narad/agent.yaml` with the new token
3. `sudo systemctl restart narad-agent`

### Database Migration Failure

**Symptom:** `narad-ncc migrate` fails with SQL error

**Solution:**

```bash
# Check database connectivity
narad-ncc db ping

# Check current migration status
narad-ncc migrate --status

# Force to a specific version if needed
narad-ncc migrate --direction up --version 15 --force

# If schema is corrupt, restore from backup then re-migrate
```

### Redis Connection Refused

**Symptom:** NCC logs show `Redis connection refused`

**Solution:**

```bash
sudo systemctl status redis-server
# If stopped:
sudo systemctl start redis-server

# Check Redis is listening
redis-cli ping

# Check firewall
sudo ufw allow 6379  # or appropriate firewall command
```

### Windows Agent — Service Won't Start

**Symptom:** `Get-Service NaradAgent` shows `Stopped`; won't start

**Solution:**

```powershell
# Check Windows Event Log
Get-EventLog -LogName Application -Source NaradAgent -Newest 20

# Verify the config file exists
Test-Path "C:\ProgramData\Narad\Agent\agent.yaml"

# Check if port 8443 is reachable
Test-NetConnection -ComputerName ncc.company.com -Port 8443

# Re-register service
& "C:\Program Files\Narad\Agent\narad-agent.exe" service uninstall
& "C:\Program Files\Narad\Agent\narad-agent.exe" service install --config "C:\ProgramData\Narad\Agent\agent.yaml"
Start-Service NaradAgent
```

### Disk Space Exhaustion

**Symptom:** Logs stop writing; system runs slow

**Solution:**

```bash
# Check log sizes
du -sh /var/log/narad/*

# Rotate manually
sudo logrotate -f /etc/logrotate.d/narad

# Purge old logs
find /var/log/narad/ -name "*.log.*" -mtime +30 -delete
```

---

## Silent / Unattended Installation for Mass Deployment

### Linux — Bash Script

Create `install-agent.sh`:

```bash
#!/bin/bash
set -euo pipefail

NCC_HOST="${1:-}"
AGENT_TOKEN="${2:-}"
AGENT_GROUP="${3:-production}"
AGENT_TAGS="${4:-}"

if [[ -z "$NCC_HOST" || -z "$AGENT_TOKEN" ]]; then
    echo "Usage: $0 <ncc-host> <agent-token> [group] [tags]"
    exit 1
fi

# Detect OS
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$ID
else
    echo "Unsupported OS"
    exit 1
fi

install_debian() {
    curl -fsSL https://repo.narad.io/gpg.key | sudo gpg --dearmor -o /usr/share/keyrings/narad-archive-keyring.gpg
    echo "deb [signed-by=/usr/share/keyrings/narad-archive-keyring.gpg] https://repo.narad.io/ stable main" | \
        sudo tee /etc/apt/sources.list.d/narad.list
    sudo apt update -qq
    sudo DEBIAN_FRONTEND=noninteractive apt install narad-agent -y -qq
}

install_rhel() {
    sudo rpm --import https://repo.narad.io/gpg.key
    sudo tee /etc/yum.repos.d/narad.repo <<REPO
[narad]
name=Narad Repository
baseurl=https://repo.narad.io/rpm/\$basearch
enabled=1
gpgcheck=1
REPO
    sudo dnf install narad-agent -y -q
}

case "$OS" in
    ubuntu|debian)  install_debian ;;
    rhel|centos|rocky|alma) install_rhel ;;
    *) echo "Unsupported OS: $OS"; exit 1 ;;
esac

# Configure
sudo narad-agent config init \
    --ncc-host "$NCC_HOST" \
    --ncc-port 8443 \
    --token "$AGENT_TOKEN" \
    --group "$AGENT_GROUP" \
    --tags "$AGENT_TAGS" \
    --output /etc/narad/agent.yaml

# Start
sudo systemctl enable narad-agent
sudo systemctl start narad-agent

echo "Narad Agent installation complete."
echo "Status: $(systemctl is-active narad-agent)"
```

Deploy via SSH:

```bash
for host in server-{01..50}.company.com; do
    scp install-agent.sh $host:/tmp/
    ssh $host "sudo bash /tmp/install-agent.sh ncc.company.com <token> production 'us-east-1,web'"
done
```

### Windows — PowerShell Script

Create `Install-NaradAgent.ps1`:

```powershell
[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)]
    [string]$NccHost,

    [Parameter(Mandatory=$true)]
    [string]$AgentToken,

    [string]$AgentGroup = "production",

    [string]$AgentTags = "",

    [string]$InstallerUrl = "https://ncc.company.com/downloads/narad-agent-windows-amd64-latest.msi"
)

$ErrorActionPreference = "Stop"

# Download installer
$installerPath = Join-Path $env:TEMP "narad-agent-installer.msi"
Invoke-WebRequest -Uri $InstallerUrl -OutFile $installerPath

# Silent install via msiexec
$msiArgs = @(
    "/i", "`"$installerPath`"",
    "/quiet",
    "/norestart",
    "/log", "`"$env:TEMP\narad-agent-install.log`"",
    "NCC_HOST=`"$NccHost`"",
    "NCC_PORT=8443",
    "AGENT_TOKEN=`"$AgentToken`"",
    "AGENT_GROUP=`"$AgentGroup`"",
    "AGENT_TAGS=`"$AgentTags`""
)

$process = Start-Process -FilePath "msiexec.exe" -ArgumentList $msiArgs -Wait -PassThru

if ($process.ExitCode -ne 0) {
    Write-Error "Installation failed with exit code $($process.ExitCode)"
    exit $process.ExitCode
}

# Verify
$svc = Get-Service -Name NaradAgent -ErrorAction SilentlyContinue
if ($svc -and $svc.Status -eq 'Running') {
    Write-Host "Narad Agent installed and running successfully."
} else {
    Write-Warning "Installation completed but service may not be running. Check logs."
    Get-Content "C:\ProgramData\Narad\Agent\logs\agent.log" -Tail 20
}

# Cleanup
Remove-Item $installerPath -Force
```

Deploy via Group Policy or SCCM with:

```powershell
powershell.exe -ExecutionPolicy Bypass -File "\\fileserver\deploy\Install-NaradAgent.ps1" `
    -NccHost "ncc.company.com" `
    -AgentToken "REDACTED" `
    -AgentGroup "production" `
    -AgentTags "us-east-1,windows"
```

### Using Configuration Management Tools

**Ansible example:**

```yaml
- name: Install Narad Agent
  hosts: all
  become: yes
  vars:
    ncc_host: ncc.company.com
    agent_token: "{{ vault_agent_token }}"
  tasks:
    - name: Add Narad GPG key
      apt_key:
        url: https://repo.narad.io/gpg.key
        state: present

    - name: Add Narad repository
      apt_repository:
        repo: "deb https://repo.narad.io/ stable main"
        state: present
        filename: narad

    - name: Install narad-agent
      apt:
        name: narad-agent
        state: latest
        update_cache: yes

    - name: Configure agent
      command: >
        narad-agent config init
        --ncc-host {{ ncc_host }}
        --ncc-port 8443
        --token {{ agent_token }}
        --group {{ agent_group | default('production') }}
        --output /etc/narad/agent.yaml
      args:
        creates: /etc/narad/agent.yaml

    - name: Start narad-agent
      systemd:
        name: narad-agent
        state: started
        enabled: yes
```

**Terraform (user-data for cloud-init):**

```yaml
#cloud-config
write_files:
  - path: /tmp/install-narad-agent.sh
    permissions: '0755'
    content: |
      #!/bin/bash
      curl -fsSL https://repo.narad.io/gpg.key | gpg --dearmor -o /usr/share/keyrings/narad-archive-keyring.gpg
      echo "deb [signed-by=/usr/share/keyrings/narad-archive-keyring.gpg] https://repo.narad.io/ stable main" > /etc/apt/sources.list.d/narad.list
      apt update && apt install narad-agent -y
      narad-agent config init --ncc-host ${ncc_host} --ncc-port 8443 --token ${agent_token} --output /etc/narad/agent.yaml
      systemctl enable --now narad-agent

runcmd:
  - /tmp/install-narad-agent.sh
```

---

## Post-Installation Security Hardening

```bash
# Restrict permissions on config files
sudo chmod 640 /etc/narad/agent.yaml /etc/narad/ncc.yaml
sudo chown root:narad /etc/narad/agent.yaml /etc/narad/ncc.yaml

# Enable firewall (UFW example)
sudo ufw allow 443/tcp
sudo ufw allow 8443/tcp
sudo ufw --force enable

# Enable SELinux contexts (RHEL)
sudo semanage port -a -t http_port_t -p tcp 8443
sudo restorecon -Rv /etc/narad/

# Audit logging
sudo auditctl -w /etc/narad/ -p wa -k narad_config
```

---

## Related Documentation

- [Upgrade Guide](UpgradeGuide.md)
- [Troubleshooting](Troubleshooting.md)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
- [Getting Started](../13_Help/GettingStarted.md)
