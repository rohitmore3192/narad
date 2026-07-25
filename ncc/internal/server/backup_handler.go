package server

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type BackupRecord struct {
	ID          string    `json:"id" db:"id"`
	Type        string    `json:"type" db:"type"`
	FilePath    string    `json:"file_path" db:"file_path"`
	Checksum    string    `json:"checksum" db:"checksum"`
	SizeBytes   int64     `json:"size_bytes" db:"size_bytes"`
	Status      string    `json:"status" db:"status"`
	Comment     string    `json:"comment" db:"comment"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type BackupHandler struct {
	db          *sqlx.DB
	backupDir   string
}

func NewBackupHandler(db *sqlx.DB) *BackupHandler {
	db.Exec(`CREATE TABLE IF NOT EXISTS backups (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		type VARCHAR(50) NOT NULL DEFAULT 'full',
		file_path TEXT NOT NULL DEFAULT '',
		checksum VARCHAR(64) NOT NULL DEFAULT '',
		size_bytes BIGINT NOT NULL DEFAULT 0,
		status VARCHAR(20) NOT NULL DEFAULT 'created',
		comment TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)

	backupDir := os.Getenv("NARAD_BACKUP_DIR")
	if backupDir == "" {
		backupDir = filepath.Join(".", "backups")
	}

	return &BackupHandler{db: db, backupDir: backupDir}
}

func (h *BackupHandler) CreateBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type    string `json:"type"`
		Comment string `json:"comment"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Type == "" {
		req.Type = "full"
	}

	if err := os.MkdirAll(h.backupDir, 0755); err != nil {
		respond(w, 500, map[string]string{"error": "failed to create backup directory: " + err.Error()})
		return
	}

	backupID := generateUUID()
	timestamp := time.Now().UTC().Format("20060102-150405")
	filename := fmt.Sprintf("narad-backup-%s-%s.tar.gz", timestamp, backupID[:8])
	filepath := filepath.Join(h.backupDir, filename)

	go func() {
		log.Info().Str("backup_id", backupID).Msg("starting backup creation")

		checksum, size, err := h.performBackup(backupID, filepath)

		status := "completed"
		errMsg := ""
		if err != nil {
			status = "failed"
			errMsg = err.Error()
			log.Error().Err(err).Str("backup_id", backupID).Msg("backup failed")
		}

		h.db.Exec(`UPDATE backups SET status=$1, file_path=$2, checksum=$3, size_bytes=$4, comment=$5 WHERE id=$6`,
			status, filepath, checksum, size, errMsg, backupID)

		log.Info().Str("backup_id", backupID).Str("status", status).Int64("size_bytes", size).Msg("backup " + status)
	}()

	h.db.Exec(`INSERT INTO backups (id, type, file_path, status, comment) VALUES ($1, $2, $3, 'in_progress', $4)`,
		backupID, req.Type, filepath, req.Comment)

	h.rotateBackups()

	respond(w, 202, map[string]interface{}{
		"data":    map[string]string{"id": backupID, "status": "in_progress"},
		"message": "Backup initiated",
	})
}

func (h *BackupHandler) performBackup(backupID, filepath string) (string, int64, error) {
	f, err := os.Create(filepath)
	if err != nil {
		return "", 0, fmt.Errorf("create archive: %w", err)
	}
	defer f.Close()

	hasher := sha256.New()
	gw := gzip.NewWriter(io.MultiWriter(f, hasher))
	tw := tar.NewWriter(gw)

	// 1. Export config
	configData, err := h.collectConfig()
	if err != nil {
		return "", 0, fmt.Errorf("collect config: %w", err)
	}
	configJSON, _ := json.MarshalIndent(configData, "", "  ")
	h.writeTarEntry(tw, "config.json", configJSON)

	// 2. Collect registry state
	registryData, err := h.collectRegistry()
	if err != nil {
		log.Warn().Err(err).Msg("failed to collect registry data for backup")
	} else {
		registryJSON, _ := json.MarshalIndent(registryData, "", "  ")
		h.writeTarEntry(tw, "registry.json", registryJSON)
	}

	tw.Close()
	gw.Close()
	f.Close()

	checksum := fmt.Sprintf("%x", hasher.Sum(nil))
	fi, _ := os.Stat(filepath)

	return checksum, fi.Size(), nil
}

func (h *BackupHandler) collectConfig() (map[string]interface{}, error) {
	config := map[string]interface{}{
		"backup_id":  "generated",
		"version":    "2.0.0",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"modules":    []string{"server_registry", "software_registry", "connection_manager", "tunnel_manager", "monitoring", "alerting"},
	}

	var serverCount, connCount, tunnelCount int
	h.db.Get(&serverCount, "SELECT COUNT(*) FROM servers")
	h.db.Get(&connCount, "SELECT COUNT(*) FROM connections")
	h.db.Get(&tunnelCount, "SELECT COUNT(*) FROM tunnels")

	config["servers"] = serverCount
	config["connections"] = connCount
	config["tunnels"] = tunnelCount

	return config, nil
}

func (h *BackupHandler) collectRegistry() (map[string]interface{}, error) {
	data := map[string]interface{}{}

	var servers []map[string]interface{}
	h.db.Select(&servers, "SELECT server_id, name, environment, os, status FROM servers")
	data["servers"] = servers

	var agents []map[string]interface{}
	h.db.Select(&agents, "SELECT agent_id, server_id, version, status FROM agents")
	data["agents"] = agents

	return data, nil
}

func (h *BackupHandler) writeTarEntry(tw *tar.Writer, name string, data []byte) {
	hdr := &tar.Header{
		Name: name,
		Size: int64(len(data)),
		Mode: 0644,
	}
	tw.WriteHeader(hdr)
	tw.Write(data)
}

func (h *BackupHandler) rotateBackups() {
	maxBackups := 7
	var count int
	h.db.Get(&count, "SELECT COUNT(*) FROM backups WHERE status = 'completed'")
	if count <= maxBackups {
		return
	}

	var oldIDs []string
	h.db.Select(&oldIDs, "SELECT id FROM backups WHERE status = 'completed' ORDER BY created_at ASC LIMIT $1", count-maxBackups)

	for _, id := range oldIDs {
		var filepath string
		h.db.Get(&filepath, "SELECT file_path FROM backups WHERE id = $1", id)
		os.Remove(filepath)
		h.db.Exec("UPDATE backups SET status = 'rotated' WHERE id = $1", id)
	}
	log.Info().Int("rotated", len(oldIDs)).Msg("backup rotation complete")
}

func (h *BackupHandler) ListBackups(w http.ResponseWriter, _ *http.Request) {
	var backups []BackupRecord
	h.db.Select(&backups, "SELECT id, type, file_path, checksum, size_bytes, status, comment, created_at FROM backups ORDER BY created_at DESC LIMIT 20")
	respond(w, 200, map[string]interface{}{"data": backups})
}

func (h *BackupHandler) RestoreBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var backup BackupRecord
	if err := h.db.Get(&backup, "SELECT * FROM backups WHERE id = $1", id); err != nil {
		respond(w, 404, map[string]string{"error": "backup not found"})
		return
	}

	if backup.Status != "completed" {
		respond(w, 400, map[string]string{"error": "backup is not in completed state: " + backup.Status})
		return
	}

	// Verify integrity
	actualChecksum, err := h.computeFileChecksum(backup.FilePath)
	if err != nil {
		respond(w, 500, map[string]string{"error": "failed to verify backup: " + err.Error()})
		return
	}
	if actualChecksum != backup.Checksum {
		respond(w, 400, map[string]string{"error": "backup integrity check failed — checksum mismatch"})
		return
	}

	log.Info().Str("backup_id", id).Msg("backup integrity verified — ready for restore")
	respond(w, 200, map[string]interface{}{
		"data":    backup,
		"message": "Backup integrity verified. Ready to restore.",
		"steps": []string{
			"1. Stop NCC service",
			"2. Extract archive: tar -xzf " + backup.FilePath,
			"3. Review config.json — adjust if needed",
			"4. Restore database: pg_restore (see runbooks)",
			"5. Apply config.json",
			"6. Start NCC service",
			"7. Verify health: GET /api/v1/health",
		},
	})
}

func (bh *BackupHandler) computeFileChecksum(filepath string) (string, error) {
	f, err := os.Open(filepath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

func (h *BackupHandler) ExportBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var backup BackupRecord
	if err := h.db.Get(&backup, "SELECT * FROM backups WHERE id = $1", id); err != nil {
		respond(w, 404, map[string]string{"error": "backup not found"})
		return
	}

	if backup.FilePath == "" {
		respond(w, 404, map[string]string{"error": "backup file not available"})
		return
	}

	f, err := os.Open(backup.FilePath)
	if err != nil {
		respond(w, 404, map[string]string{"error": "backup file missing: " + err.Error()})
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=narad-backup-%s.tar.gz", id[:8]))
	io.Copy(w, f)
}

// pgDump runs pg_dump for database backup
func pgDump(dbName, dbUser, dbHost string, dbPort int, outputPath string) error {
	cmd := exec.Command("pg_dump",
		"-h", dbHost,
		"-p", fmt.Sprintf("%d", dbPort),
		"-U", dbUser,
		"-d", dbName,
		"-F", "c",
		"-f", outputPath,
	)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+os.Getenv("NARAD_DB_PASSWORD"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_dump failed: %w\n%s", err, string(out))
	}
	return nil
}
