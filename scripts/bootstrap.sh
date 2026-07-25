#!/bin/bash
# Narad Platform Bootstrap Script
# Run this on a machine with Go 1.22+, Rust 1.80+, Node 20+

set -e

echo "=== Narad Platform Bootstrap ==="

# Check prerequisites
command -v go >/dev/null 2>&1 || { echo "Error: Go 1.22+ required"; exit 1; }
command -v cargo >/dev/null 2>&1 || { echo "Error: Rust 1.80+ required"; exit 1; }
command -v node >/dev/null 2>&1 || { echo "Error: Node 20+ required"; exit 1; }
command -v psql >/dev/null 2>&1 || { echo "Warning: psql not found — seed data requires PostgreSQL"; }

echo "[1/7] Generating go.sum..."
cd ncc
go mod tidy
go mod verify
cd ..

echo "[2/7] Building NCC..."
cd ncc
CGO_ENABLED=0 go build -ldflags="-s -w" -o ../bin/ncc ./cmd/ncc
cd ..
echo "  ✓ NCC built → bin/ncc"

echo "[3/7] Building Rust Agent..."
cd agent
cargo build --release -p narad-agent
cd ..
echo "  ✓ Agent built → agent/target/release/narad-agent"

echo "[4/7] Building Dashboard..."
cd dashboard
npm ci
npm run build
cd ..
echo "  ✓ Dashboard built → dashboard/dist/"

echo "[5/7] Running database migrations..."
if command -v psql >/dev/null 2>&1; then
    export PGHOST=${NARAD_DB_HOST:-localhost}
    export PGPORT=${NARAD_DB_PORT:-5432}
    export PGDATABASE=${NARAD_DB_NAME:-narad}
    export PGUSER=${NARAD_DB_USER:-narad}
    export PGPASSWORD=${NARAD_DB_PASSWORD:-narad}
    
    # Create database if not exists
    psql -c "CREATE DATABASE narad" 2>/dev/null || true
    
    echo "  Database ready. Auto-migration runs on NCC start."
else
    echo "  PostgreSQL not found. Start NCC with 'make run-ncc' — auto-migration runs on startup."
fi

echo "[6/7] Running seed data..."
cat ncc/scripts/seed.sql | psql 2>/dev/null || echo "  Seed skipped — start NCC and POST to /api/v1/auth/register"

echo "[7/7] Running tests..."
cd ncc
go test ./... -v -cover -race 2>&1 | head -50
cd ..

echo ""
echo "=== Bootstrap Complete ==="
echo ""
echo "Start the platform:"
echo "  docker compose up -d          # Infrastructure"
echo "  make run-ncc                  # NCC on :8080"
echo "  make run-dash                 # Dashboard on :5173"
echo ""
echo "API:  http://localhost:8080/api/v1/health"
echo "UI:   http://localhost:5173"
echo "WS:   ws://localhost:8080/ws"
echo "gRPC: localhost:8443"
echo "Metrics: http://localhost:8080/metrics"
