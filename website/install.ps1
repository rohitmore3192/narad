# Narad Engine — One-Click Windows Install
# Run as Administrator in PowerShell

Write-Host "╔══════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║     Narad Engine — One-Click Install     ║" -ForegroundColor Cyan
Write-Host "║     Enterprise Infrastructure OS          ║" -ForegroundColor Cyan
Write-Host "╚══════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# ─── Check Docker ──────────────────────────────
$docker = Get-Command docker -ErrorAction SilentlyContinue
if (-not $docker) {
    Write-Host "Docker not found. Installing Docker Desktop..." -ForegroundColor Yellow
    Write-Host "Downloading from: https://desktop.docker.com/win/main/amd64/Docker%%20Desktop%%20Installer.exe"
    $installer = "$env:TEMP\DockerInstaller.exe"
    Invoke-WebRequest -Uri "https://desktop.docker.com/win/main/amd64/Docker%20Desktop%20Installer.exe" -OutFile $installer
    Start-Process -FilePath $installer -ArgumentList "install --quiet" -Wait
    Write-Host "Docker installed. Please restart your computer and run this script again." -ForegroundColor Yellow
    exit 0
}
Write-Host "✓ Docker found" -ForegroundColor Green

# ─── Check Git ──────────────────────────────────
$git = Get-Command git -ErrorAction SilentlyContinue
if (-not $git) {
    Write-Host "Installing Git..." -ForegroundColor Yellow
    winget install --id Git.Git -e --source winget --accept-source-agreements
}
Write-Host "✓ Git found" -ForegroundColor Green

# ─── Clone Narad ───────────────────────────────
$NARAD_DIR = "$env:USERPROFILE\narad"
if (Test-Path $NARAD_DIR) {
    Write-Host "Narad directory exists. Updating..." -ForegroundColor Yellow
    Set-Location $NARAD_DIR
    git pull origin main 2>$null
} else {
    Write-Host "Downloading Narad..." -ForegroundColor Yellow
    git clone https://github.com/rohitmore3192/narad.git $NARAD_DIR
    Set-Location $NARAD_DIR
}
Write-Host "✓ Narad downloaded" -ForegroundColor Green

# ─── Configure ──────────────────────────────────
if (-not (Test-Path .env)) {
    $jwtSecret = -join ((48..57) + (65..90) + (97..122) | Get-Random -Count 64 | ForEach-Object {[char]$_})
@"
NARAD_SERVER_port: 9099
NARAD_DB_HOST=postgres
NARAD_DB_NAME=narad
NARAD_DB_USER=narad
NARAD_DB_PASSWORD=narad
NARAD_REDIS_HOST=redis
NARAD_NATS_URL=nats://nats:4222
NARAD_LOG_LEVEL=info
NARAD_LOG_FORMAT=json
NARAD_JWT_SECRET=$jwtSecret
NARAD_ENV=production
"@ | Out-File -FilePath .env -Encoding UTF8
    Write-Host "✓ Configuration created" -ForegroundColor Green
}

# ─── Start ──────────────────────────────────────
Write-Host ""
Write-Host "Starting Narad Engine..." -ForegroundColor Cyan
docker compose up -d

Write-Host ""
Write-Host "Waiting for services to be ready..." -ForegroundColor Yellow
Start-Sleep -Seconds 8

# ─── Verify ─────────────────────────────────────
try {
    $health = Invoke-RestMethod -Uri "http://localhost:9099/api/v1/health" -Method Get -TimeoutSec 5
    Write-Host ""
    Write-Host "╔══════════════════════════════════════════╗" -ForegroundColor Green
    Write-Host "║  ✓ Narad Engine is running!              ║" -ForegroundColor Green
    Write-Host "║                                          ║" -ForegroundColor Green
    Write-Host "║  Dashboard:  http://localhost:9099       ║" -ForegroundColor Green
    Write-Host "║  Default login: admin@narad.ai           ║" -ForegroundColor Green
    Write-Host "║  Password: admin123                      ║" -ForegroundColor Green
    Write-Host "║                                          ║" -ForegroundColor Green
    Write-Host "║  To add more servers:                    ║" -ForegroundColor Green
    Write-Host "║  Open Dashboard → Install Agent          ║" -ForegroundColor Green
    Write-Host "╚══════════════════════════════════════════╝" -ForegroundColor Green
} catch {
    Write-Host ""
    Write-Host "⚠ Services starting. Check: docker compose ps" -ForegroundColor Yellow
    Write-Host "  Dashboard: http://localhost:9099" -ForegroundColor Yellow
}
