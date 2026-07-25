#!/bin/bash
# Narad Enterprise Installation Script — Linux
# Run as root or with sudo
set -e

VERSION="1.0.0-rc1"
MODE="${1:-full}"
INSTALL_PATH="${2:-/opt/narad}"
LOG_FILE="/tmp/narad-install-$(date +%Y%m%d-%H%M%S).log"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-narad}"
DB_USER="${DB_USER:-narad}"
API_PORT="${API_PORT:-8080}"
AGENT_PORT="${AGENT_PORT:-8443}"
SCORE=0; TOTAL=0; PASSED=0

log() { echo "$(date '+%Y-%m-%d %H:%M:%S') [$1] $2" | tee -a "$LOG_FILE"; }
check() { TOTAL=$((TOTAL+1)); log "CHECK" "$1"; if eval "$2" 2>/dev/null; then log "PASS" "$1"; PASSED=$((PASSED+1)); else log "FAIL" "$1"; fi }

echo "==============================================" | tee -a "$LOG_FILE"
log "INFO" "Narad Enterprise Installer v$VERSION"
log "INFO" "Mode: $MODE | Path: $INSTALL_PATH"
echo "==============================================" | tee -a "$LOG_FILE"

# Phase 1: System Compatibility
log "INFO" "=== Phase 1: System Compatibility ==="
check "Linux OS" "[ -f /etc/os-release ]"
check "64-bit Architecture" "[ $(uname -m) = 'x86_64' ]"
check "RAM >= 4GB" "[ $(free -g | awk '/^Mem:/{print $2}') -ge 4 ]"
check "Disk >= 2GB" "[ $(df -BG /opt 2>/dev/null | awk 'NR==2{print $4}' | sed 's/G//') -ge 2 ]"
check "Root Privileges" "[ $(id -u) -eq 0 ]"
check "systemd Available" "[ -d /run/systemd/system ]"

# Phase 2: Dependencies
log "INFO" "=== Phase 2: Dependencies ==="
check "curl" "command -v curl"
check "openssl" "command -v openssl"
check "Port $API_PORT Available" "! ss -tlnp | grep -q ':$API_PORT '"
check "Internet" "curl -s --max-time 5 https://google.com > /dev/null"

# Phase 3: Installation
log "INFO" "=== Phase 3: Installation ==="
mkdir -p "$INSTALL_PATH" "$INSTALL_PATH/config" "$INSTALL_PATH/logs" "$INSTALL_PATH/data"

# Create systemd services
if [[ "$MODE" =~ ^(full|controlcenter|ha|production)$ ]]; then
    cat > /etc/systemd/system/narad-ncc.service << EOF
[Unit]
Description=Narad Control Center
After=network.target postgresql.service
[Service]
Type=simple
ExecStart=$INSTALL_PATH/ncc
Restart=always
RestartSec=5
Environment="NARAD_SERVER_PORT=$API_PORT"
Environment="NARAD_DB_HOST=$DB_HOST"
Environment="NARAD_DB_PORT=$DB_PORT"
Environment="NARAD_DB_NAME=$DB_NAME"
Environment="NARAD_DB_USER=$DB_USER"
[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    systemctl enable narad-ncc
    check "NCC Service Created" "systemctl is-enabled narad-ncc"
fi

if [[ "$MODE" =~ ^(full|agentonly|standalone|dev)$ ]]; then
    cat > /etc/systemd/system/narad-agent.service << EOF
[Unit]
Description=Narad Agent
After=network.target narad-ncc.service
[Service]
Type=simple
ExecStart=$INSTALL_PATH/narad-agent
Restart=always
RestartSec=5
[Install]
WantedBy=multi-user.target
EOF
    systemctl daemon-reload
    systemctl enable narad-agent
    check "Agent Service Created" "systemctl is-enabled narad-agent"
fi

# Firewall
if command -v ufw &>/dev/null; then
    ufw allow $API_PORT/tcp 2>/dev/null || true
    ufw allow $AGENT_PORT/tcp 2>/dev/null || true
    check "Firewall Configured" "ufw status | grep -q '$API_PORT'"
fi

# Phase 4: Start Services
log "INFO" "=== Phase 4: Starting Services ==="
systemctl start narad-ncc 2>/dev/null || true
systemctl start narad-agent 2>/dev/null || true
sleep 5

# Phase 5: Health Validation
log "INFO" "=== Phase 5: Health Validation ==="
check "NCC API Health" "curl -s http://localhost:$API_PORT/api/v1/health | grep -q healthy"
check "NCC Service Running" "systemctl is-active narad-ncc 2>/dev/null | grep -q active"

# Phase 6: Report
SCORE=$((PASSED * 100 / TOTAL))
log "INFO" "=============================================="
log "INFO" "INSTALLATION COMPLETE"
log "INFO" "Health Score: $SCORE% ($PASSED/$TOTAL)"
log "INFO" "Dashboard: http://localhost:$API_PORT"
log "INFO" "Log: $LOG_FILE"
log "INFO" "=============================================="

cat > "$INSTALL_PATH/install-report.json" << EOF
{"version":"$VERSION","mode":"$MODE","path":"$INSTALL_PATH","score":$SCORE,"passed":$PASSED,"total":$TOTAL,"timestamp":"$(date -Iseconds)"}
EOF

exit 0
