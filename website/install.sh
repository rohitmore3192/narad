#!/bin/bash
set -e

echo "╔══════════════════════════════════════════╗"
echo "║     Narad Engine — One-Click Install     ║"
echo "║     Enterprise Infrastructure OS          ║"
echo "╚══════════════════════════════════════════╝"
echo ""

# ─── Check Docker ──────────────────────────────
if ! command -v docker &> /dev/null; then
    echo "Docker not found. Installing..."
    curl -fsSL https://get.docker.com | sh
    sudo usermod -aG docker $USER
    echo "Docker installed. You may need to log out and back in."
fi

if ! command -v docker &> /dev/null; then
    echo "Failed to install Docker. Install manually: https://docs.docker.com/engine/install/"
    exit 1
fi

echo "✓ Docker found"

# ─── Clone Narad ───────────────────────────────
NARAD_DIR="$HOME/narad"
if [ -d "$NARAD_DIR" ]; then
    echo "Narad directory exists. Updating..."
    cd "$NARAD_DIR"
    git pull origin main 2>/dev/null || echo "Continuing with existing installation..."
else
    echo "Downloading Narad..."
    git clone https://github.com/rohitmore3192/narad.git "$NARAD_DIR"
    cd "$NARAD_DIR"
fi

echo "✓ Narad downloaded"

# ─── Configure ──────────────────────────────────
if [ ! -f .env ]; then
    cat > .env << 'EOF'
NARAD_SERVER_port: 9099
NARAD_DB_HOST=postgres
NARAD_DB_NAME=narad
NARAD_DB_USER=narad
NARAD_DB_PASSWORD=narad
NARAD_REDIS_HOST=redis
NARAD_NATS_URL=nats://nats:4222
NARAD_LOG_LEVEL=info
NARAD_LOG_FORMAT=json
NARAD_JWT_SECRET=$(openssl rand -hex 32 2>/dev/null || echo "change-me-in-production")
NARAD_ENV=production
EOF
    echo "✓ Configuration created"
fi

# ─── Start ──────────────────────────────────────
echo ""
echo "Starting Narad Engine..."
docker compose up -d

echo ""
echo "Waiting for services to be ready..."
sleep 5

# ─── Verify ─────────────────────────────────────
if curl -s http://localhost:9099/api/v1/health > /dev/null 2>&1; then
    echo ""
    echo "╔══════════════════════════════════════════╗"
    echo "║  ✓ Narad Engine is running!              ║"
    echo "║                                          ║"
    echo "║  Dashboard:  http://localhost:9099       ║"
    echo "║  Default login: admin@narad.ai           ║"
    echo "║  Password: admin123                      ║"
    echo "║                                          ║"
    echo "║  To add more servers:                    ║"
    echo "║  Open Dashboard → Install Agent          ║"
    echo "╚══════════════════════════════════════════╝"
else
    echo ""
    echo "⚠ Services starting. Check status: docker compose ps"
    echo "  Dashboard: http://localhost:9099"
fi
