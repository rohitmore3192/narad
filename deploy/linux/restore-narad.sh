#!/bin/bash
# Narad Restore Utility
BACKUP_FILE="$1"
RESTORE_DIR="/opt/narad"
DB_NAME="${DB_NAME:-narad}"
DB_USER="${DB_USER:-narad}"

if [ -z "$BACKUP_FILE" ] || [ ! -f "$BACKUP_FILE" ]; then
    echo "Usage: $0 <backup-file.tar.gz>"
    exit 1
fi

echo "=== Narad Restore Utility ==="
echo "Restoring from: $BACKUP_FILE"

systemctl stop narad-ncc narad-agent 2>/dev/null || true

TEMP=$(mktemp -d)
tar -xzf "$BACKUP_FILE" -C "$TEMP"
BACKUP_DIR=$(ls "$TEMP" | head -1)

echo "Restoring configuration..."
cp -r "$TEMP/$BACKUP_DIR/config/"* "$RESTORE_DIR/config/" 2>/dev/null || echo "  No config to restore"

echo "Restoring database..."
if [ -f "$TEMP/$BACKUP_DIR/database.dump" ]; then
    PGPASSWORD="${DB_PASSWORD:-narad}" pg_restore -h localhost -U "$DB_USER" -d "$DB_NAME" -c "$TEMP/$BACKUP_DIR/database.dump" 2>/dev/null
    echo "  Database restored"
fi

echo "Restoring certificates..."
cp -r "$TEMP/$BACKUP_DIR/certs/"* /etc/narad/certs/ 2>/dev/null || echo "  No certs to restore"

rm -rf "$TEMP"

systemctl start narad-ncc narad-agent 2>/dev/null || true
sleep 3

echo "Restore complete. Checking health..."
curl -s http://localhost:8080/api/v1/health
echo ""
