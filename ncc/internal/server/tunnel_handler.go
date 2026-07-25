package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Models ──────────────────────────────────────

type Tunnel struct {
	ID              string     `db:"id" json:"id"`
	SourceAgentID   string     `db:"source_agent_id" json:"source_agent_id"`
	DestAgentID     string     `db:"dest_agent_id" json:"dest_agent_id"`
	Status          string     `db:"status" json:"status"`
	Encryption      string     `db:"encryption" json:"encryption"`
	Compression     string     `db:"compression" json:"compression"`
	CompressionLevel int      `db:"compression_level" json:"compression_level"`
	ActiveChannels  int        `db:"active_channels" json:"active_channels"`
	BytesSent       int64      `db:"bytes_sent" json:"bytes_sent"`
	BytesReceived   int64      `db:"bytes_received" json:"bytes_received"`
	ReconnectCount  int        `db:"reconnect_count" json:"reconnect_count"`
	UptimeSeconds   int64      `db:"uptime_seconds" json:"uptime_seconds"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	LastActiveAt    *time.Time `db:"last_active_at" json:"last_active_at,omitempty"`
}

type CreateTunnelRequest struct {
	SourceAgentID    string `json:"source_agent_id"`
	DestAgentID      string `json:"dest_agent_id"`
	Compression      string `json:"compression,omitempty"`
	CompressionLevel int    `json:"compression_level,omitempty"`
}

// ─── Repository ──────────────────────────────────

type TunnelRepository struct {
	db *sqlx.DB
}

func NewTunnelRepository(db *sqlx.DB) *TunnelRepository {
	return &TunnelRepository{db: db}
}

func (r *TunnelRepository) Create(req CreateTunnelRequest) (Tunnel, error) {
	t := Tunnel{
		ID:           generateUUID(),
		SourceAgentID: req.SourceAgentID,
		DestAgentID:  req.DestAgentID,
		Status:       "establishing",
		Encryption:   "mtls",
		Compression:  req.Compression,
		CompressionLevel: req.CompressionLevel,
	}
	if t.Compression == "" { t.Compression = "zstd" }
	if t.CompressionLevel == 0 { t.CompressionLevel = 3 }

	err := r.db.QueryRow(`
		INSERT INTO tunnels (source_agent_id, dest_agent_id, status, encryption, compression, compression_level)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at
	`, t.SourceAgentID, t.DestAgentID, t.Status, t.Encryption, t.Compression, t.CompressionLevel,
	).Scan(&t.ID, &t.CreatedAt)
	return t, err
}

func (r *TunnelRepository) Get(id string) (Tunnel, error) {
	var t Tunnel
	err := r.db.Get(&t, `SELECT * FROM tunnels WHERE id = $1`, id)
	return t, err
}

func (r *TunnelRepository) UpdateStatus(id, status string) error {
	_, err := r.db.Exec(`
		UPDATE tunnels SET status=$1, last_active_at=NOW() WHERE id=$2
	`, status, id)
	return err
}

func (r *TunnelRepository) UpdateMetrics(id string, channels int, sent, received int64, uptime int64) error {
	_, err := r.db.Exec(`
		UPDATE tunnels SET
			active_channels = $1, bytes_sent = $2, bytes_received = $3,
			uptime_seconds = $4, last_active_at = NOW()
		WHERE id = $5
	`, channels, sent, received, uptime, id)
	return err
}

func (r *TunnelRepository) IncrementReconnect(id string) error {
	_, err := r.db.Exec(`
		UPDATE tunnels SET reconnect_count = reconnect_count + 1, last_active_at = NOW()
		WHERE id = $1
	`, id)
	return err
}

func (r *TunnelRepository) ListByAgent(agentID string) ([]Tunnel, error) {
	var tunnels []Tunnel
	err := r.db.Select(&tunnels, `
		SELECT * FROM tunnels WHERE source_agent_id = $1 OR dest_agent_id = $1
		ORDER BY created_at DESC
	`, agentID)
	return tunnels, err
}

func (r *TunnelRepository) Close(id string) error {
	_, err := r.db.Exec(`UPDATE tunnels SET status='closed' WHERE id=$1`, id)
	return err
}

// ─── Handlers ────────────────────────────────────

type TunnelHandler struct {
	repo *TunnelRepository
}

func NewTunnelHandler(repo *TunnelRepository) *TunnelHandler {
	return &TunnelHandler{repo: repo}
}

func (h *TunnelHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateTunnelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if req.SourceAgentID == "" || req.DestAgentID == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "source_agent_id and dest_agent_id required"})
		return
	}

	t, err := h.repo.Create(req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "tunnel create failed"})
		return
	}

	log.Info().Str("tunnel_id", t.ID).Str("source", req.SourceAgentID).Str("dest", req.DestAgentID).Msg("tunnel created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": t})
}

func (h *TunnelHandler) Get(w http.ResponseWriter, r *http.Request) {
	t, err := h.repo.Get(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "tunnel not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": t})
}

func (h *TunnelHandler) Status(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.repo.UpdateStatus(chi.URLParam(r, "id"), req.Status)
	respond(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *TunnelHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Channels      int   `json:"active_channels"`
		BytesSent     int64 `json:"bytes_sent"`
		BytesReceived int64 `json:"bytes_received"`
		UptimeSeconds int64 `json:"uptime_seconds"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.repo.UpdateMetrics(chi.URLParam(r, "id"), req.Channels, req.BytesSent, req.BytesReceived, req.UptimeSeconds)
	respond(w, http.StatusOK, map[string]string{"message": "metrics updated"})
}

func (h *TunnelHandler) Reconnect(w http.ResponseWriter, r *http.Request) {
	h.repo.IncrementReconnect(chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]string{"message": "reconnect recorded"})
}

func (h *TunnelHandler) Close(w http.ResponseWriter, r *http.Request) {
	h.repo.Close(chi.URLParam(r, "id"))
	log.Info().Str("tunnel_id", chi.URLParam(r, "id")).Msg("tunnel closed")
	respond(w, http.StatusOK, map[string]string{"message": "closed"})
}

// ─── Health Engine ───────────────────────────────

type HealthEngine struct {
	db *sqlx.DB
}

func NewHealthEngine(db *sqlx.DB) *HealthEngine {
	return &HealthEngine{db: db}
}

func (e *HealthEngine) SystemHealth(w http.ResponseWriter, r *http.Request) {
	var onlineCount, totalCount, degradedCount int
	e.db.Get(&onlineCount, `SELECT COUNT(*) FROM servers WHERE status = 'online'`)
	e.db.Get(&totalCount, `SELECT COUNT(*) FROM servers`)
	e.db.Get(&degradedCount, `SELECT COUNT(*) FROM servers WHERE status = 'degraded'`)

	score := 100
	if totalCount > 0 {
		score = (onlineCount * 100) / totalCount
	}

	var activeConnections int
	e.db.Get(&activeConnections, `SELECT COUNT(*) FROM connections WHERE status = 'connected'`)

	var activeTunnels int
	e.db.Get(&activeTunnels, `SELECT COUNT(*) FROM tunnels WHERE status = 'established'`)

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"health_score":       score,
			"status":             healthStatus(score),
			"online_servers":     onlineCount,
			"total_servers":      totalCount,
			"degraded_servers":   degradedCount,
			"active_connections": activeConnections,
			"active_tunnels":     activeTunnels,
		},
	})
}

func (e *HealthEngine) ServerHealth(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	type Result struct {
		Status   string  `db:"status"`
		LastSeen *time.Time `db:"last_seen"`
		CPU      *int    `db:"cpu_cores"`
		RAM      *int    `db:"ram_gb"`
	}

	var s Result
	err := e.db.Get(&s, `SELECT status, last_seen, cpu_cores, ram_gb FROM servers WHERE id = $1`, id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "server not found"})
		return
	}

	score := 0
	switch s.Status {
	case "online": score = 100
	case "degraded": score = 65
	case "offline": score = 0
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"server_id":    id,
			"status":       s.Status,
			"health_score": score,
			"last_seen":    s.LastSeen,
		},
	})
}

func (e *HealthEngine) DashboardSummary(w http.ResponseWriter, r *http.Request) {
	var online, total int
	e.db.Get(&online, `SELECT COUNT(*) FROM servers WHERE status = 'online'`)
	e.db.Get(&total, `SELECT COUNT(*) FROM servers`)

	var conns, tunnelCount int
	e.db.Get(&conns, `SELECT COUNT(*) FROM connections WHERE status = 'connected'`)
	e.db.Get(&tunnelCount, `SELECT COUNT(*) FROM tunnels WHERE status = 'established'`)

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"online_servers":     online,
			"total_servers":      total,
			"offline_servers":    total - online,
			"active_connections": conns,
			"active_tunnels":     tunnelCount,
			"health_score":       func() int {
				if total == 0 { return 100 }
				return (online * 100) / total
			}(),
		},
	})
}

func healthStatus(score int) string {
	switch {
	case score >= 90: return "healthy"
	case score >= 60: return "degraded"
	default: return "critical"
	}
}
