#!/bin/bash
# Narad Backup Utility
BACKUP_DIR="${1:-/opt/narad/backups}"
DATE=$(date +%Y%m%d-%H%M%S)
BACKUP_PATH="$BACKUP_DIR/narad-backup-$DATE"
DB_NAME="${DB_NAME:-narad}"
DB_USER="${DB_USER:-narad}"
CONFIG_PATH="${CONFIG_PATH:-/opt/narad/config}"
LOG_FILE="/tmp/narad-backup-$DATE.log"

log() { echo "$(date '+%H:%M:%S') $1" | tee -a "$LOG_FILE"; }

log "=== Narad Backup Utility ==="
mkdir -p "$BACKUP_PATH"

log "Backing up configuration..."
cp -r "$CONFIG_PATH" "$BACKUP_PATH/config" 2>/dev/null || log "  Config dir empty or missing"

log "Backing up database..."
PGPASSWORD="${DB_PASSWORD:-narad}" pg_dump -h localhost -U "$DB_USER" -d "$DB_NAME" -F c -f "$BACKUP_PATH/database.dump" 2>/dev/null && log "  Database dumped" || log "  Database dump skipped (no pg_dump or DB not accessible)"

log "Backing up certificates..."
cp -r /etc/narad/certs "$BACKUP_PATH/certs" 2>/dev/null || log "  Certs dir empty or missing"

log "Backing up license and logs..."
cp /opt/narad/license.* "$BACKUP_PATH/" 2>/dev/null || true
tar -czf "$BACKUP_PATH/logs.tar.gz" /opt/narad/logs/ 2>/dev/null || true

tar -czf "$BACKUP_PATH.tar.gz" -C "$BACKUP_DIR" "narad-backup-$DATE"
rm -rf "$BACKUP_PATH"

log "Backup complete: $BACKUP_PATH.tar.gz"
echo "$BACKUP_PATH.tar.gz"
