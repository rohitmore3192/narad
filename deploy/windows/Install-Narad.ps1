# Narad Enterprise Installation Script — Windows
# Run as Administrator
param(
    [switch]$Silent,
    [string]$ConfigFile = "",
    [ValidateSet("Standalone","AgentOnly","ControlCenter","Full","HA","Dev","Production")]
    [string]$Mode = "Full",
    [string]$InstallPath = "C:\Program Files\Narad",
    [string]$DBHost = "localhost",
    [int]$DBPort = 5432,
    [string]$DBName = "narad",
    [string]$DBUser = "narad",
    [string]$DBPassword = "",
    [string]$OrgName = "Default",
    [string]$EnvName = "Production",
    [string]$SiteName = "Primary",
    [int]$APIPort = 8080,
    [int]$AgentPort = 8443
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$LogFile = Join-Path $env:TEMP "narad-install-$(Get-Date -Format 'yyyyMMdd-HHmmss').log"
$Version = "1.0.0-rc1"

function Write-Log { param($Msg, $Level="INFO"); $line = "$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss') [$Level] $Msg"; Write-Host $line; Add-Content $LogFile $line }
function Test-Step { param($Name, [ScriptBlock]$Check); Write-Log "Checking: $Name"; try { & $Check; Write-Log "  PASS: $Name" -Level "PASS"; return $true } catch { Write-Log "  FAIL: $Name — $_" -Level "FAIL"; return $false } }

Write-Log "=============================================="
Write-Log "Narad Enterprise Installer v$Version"
Write-Log "Mode: $Mode | Path: $InstallPath"
Write-Log "=============================================="

# ─── Phase 1: System Compatibility ──────────────
Write-Log "`n=== Phase 1: System Compatibility Check ==="
$checks = @()

$checks += Test-Step "Windows Version (10+/Server 2016+)" { $v = [Environment]::OSVersion.Version; if ($v.Major -lt 10) { throw "Windows 10+ required" } }
$checks += Test-Step "64-bit Architecture" { if (-not [Environment]::Is64BitOperatingSystem) { throw "64-bit OS required" } }
$checks += Test-Step "RAM >= 4GB" { $ram = (Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB; if ($ram -lt 4) { throw "Need 4GB+, have ${ram}GB" } }
$checks += Test-Step "Disk Space >= 2GB" { $free = (Get-PSDrive C).Free / 1GB; if ($free -lt 2) { throw "Need 2GB+, have ${free}GB" } }
$checks += Test-Step "Administrator Privileges" { if (-not ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw "Run as Administrator" } }
$checks += Test-Step "PowerShell 5.1+" { if ($PSVersionTable.PSVersion.Major -lt 5) { throw "PowerShell 5.1+ required" } }

if ($checks -contains $false) {
    Write-Log "FATAL: System compatibility check failed. Fix issues above and retry."
    if (-not $Silent) { Read-Host "Press Enter to exit" }
    exit 1
}

# ─── Phase 2: Dependency Check ──────────────────
Write-Log "`n=== Phase 2: Dependencies ==="
$deps = @()
$deps += Test-Step ".NET Runtime 8.0" { $d = Get-ChildItem "HKLM:\SOFTWARE\dotnet\Setup\InstalledVersions\x64\sharedhost" -ErrorAction Stop; if ($d.GetValue("Version") -notlike "8.*") { throw ".NET 8 required" } }
$deps += Test-Step "PostgreSQL Connectivity" { if ($DBPassword) { $env:PGPASSWORD=$DBPassword; $null = & psql -h $DBHost -p $DBPort -U $DBUser -d postgres -c "SELECT 1" 2>&1 } }
$deps += Test-Step "Port $APIPort Available" { $l = (Get-NetTCPConnection -LocalPort $APIPort -ErrorAction SilentlyContinue).Count; if ($l -gt 0) { throw "Port $APIPort in use" } }
$deps += Test-Step "Internet Connectivity" { $null = Invoke-WebRequest -Uri "https://google.com" -TimeoutSec 5 -UseBasicParsing }

# ─── Phase 3: Installation ──────────────────────
Write-Log "`n=== Phase 3: Installation ==="
New-Item -ItemType Directory -Force -Path $InstallPath | Out-Null

Write-Log "Installing Narad Services..."
Copy-Item "$ScriptDir\narad-*" -Destination $InstallPath -Recurse -Force

# Install Windows Services
if ($Mode -in @("Full","ControlCenter","HA","Production")) {
    Write-Log "Creating Narad NCC Windows Service..."
    New-Service -Name "NaradNCC" -BinaryPathName "$InstallPath\ncc.exe" -DisplayName "Narad Control Center" -StartupType Automatic -Description "Narad Enterprise Connectivity Control Center"
}
if ($Mode -in @("Full","AgentOnly","Standalone","Dev")) {
    Write-Log "Creating Narad Agent Windows Service..."
    New-Service -Name "NaradAgent" -BinaryPathName "$InstallPath\narad-agent.exe" -DisplayName "Narad Agent" -StartupType Automatic -Description "Narad Enterprise Connectivity Agent"
}

# Configure firewall
Write-Log "Configuring Windows Firewall..."
New-NetFirewallRule -DisplayName "Narad NCC HTTP" -Direction Inbound -Protocol TCP -LocalPort $APIPort -Action Allow -Profile Any 2>$null
New-NetFirewallRule -DisplayName "Narad Agent gRPC" -Direction Inbound -Protocol TCP -LocalPort $AgentPort -Action Allow -Profile Any 2>$null

# ─── Phase 4: Configuration ─────────────────────
Write-Log "`n=== Phase 4: Configuration ==="
$config = @{
    server = @{ port = $APIPort }
    database = @{ host = $DBHost; port = $DBPort; name = $DBName; user = $DBUser; password = $DBPassword }
    agent = @{ organization = $OrgName; environment = $EnvName; site = $SiteName }
}
$config | ConvertTo-Json -Depth 5 | Set-Content "$InstallPath\narad.json"

# ─── Phase 5: Service Start ─────────────────────
Write-Log "`n=== Phase 5: Starting Services ==="
Start-Service "NaradNCC" -ErrorAction SilentlyContinue
Start-Service "NaradAgent" -ErrorAction SilentlyContinue
Start-Sleep -Seconds 5

# ─── Phase 6: Health Validation ─────────────────
Write-Log "`n=== Phase 6: Post-Installation Validation ==="
$health = @()
$health += Test-Step "NCC API Health" { $r = Invoke-RestMethod -Uri "http://localhost:$APIPort/api/v1/health" -TimeoutSec 10; if ($r.status -ne "healthy") { throw "NCC not healthy" } }
$health += Test-Step "Agent Service Running" { $s = Get-Service "NaradAgent" -ErrorAction Stop; if ($s.Status -ne "Running") { throw "Agent not running" } }
$health += Test-Step "Database Connected" { if ($DBPassword) { $env:PGPASSWORD=$DBPassword; $null = & psql -h $DBHost -U $DBUser -d $DBName -c "SELECT 1" 2>&1 } }

# ─── Phase 7: Report ────────────────────────────
$passed = ($checks + $deps + $health | Where-Object { $_ -eq $true }).Count
$total = ($checks + $deps + $health).Count
$score = [math]::Round(($passed / $total) * 100)

Write-Log "`n=============================================="
Write-Log "INSTALLATION COMPLETE"
Write-Log "Health Score: $score% ($passed/$total checks passed)"
Write-Log "Dashboard: http://localhost:$APIPort"
Write-Log "Log File: $LogFile"
Write-Log "=============================================="

# Save report
@{
    version = $Version; mode = $Mode; installPath = $InstallPath
    score = $score; passed = $passed; total = $total
    timestamp = (Get-Date -Format 'yyyy-MM-dd HH:mm:ss')
    checks = $checks; deps = $deps; health = $health
} | ConvertTo-Json -Depth 3 | Set-Content "$InstallPath\install-report.json"

if (-not $Silent) {
    Write-Host "`nPress Enter to exit..."
    Read-Host
}
exit 0
