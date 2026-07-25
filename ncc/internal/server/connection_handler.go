package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Models ──────────────────────────────────────

type Connection struct {
	ID              string     `db:"id" json:"id"`
	SourceID        string     `db:"source_id" json:"source_id"`
	SourceType      string     `db:"source_type" json:"source_type"`
	DestID          string     `db:"dest_id" json:"dest_id"`
	DestType        string     `db:"dest_type" json:"dest_type"`
	Protocol        string     `db:"protocol" json:"protocol"`
	Port            *int       `db:"port" json:"port,omitempty"`
	AuthType        string     `db:"auth_type" json:"auth_type"`
	Encryption      string     `db:"encryption" json:"encryption"`
	Compression     string     `db:"compression" json:"compression"`
	Priority        int        `db:"priority" json:"priority"`
	RetryAttempts   int        `db:"retry_attempts" json:"retry_attempts"`
	TimeoutMs       int        `db:"timeout_ms" json:"timeout_ms"`
	Status          string     `db:"status" json:"status"`
	LatencyMs       *float64   `db:"latency_ms" json:"latency_ms,omitempty"`
	ThroughputMbps  *float64   `db:"throughput_mbps" json:"throughput_mbps,omitempty"`
	IsTemplate      bool       `db:"is_template" json:"is_template"`
	TemplateName    *string    `db:"template_name" json:"template_name,omitempty"`
	Config          *string    `db:"config" json:"config,omitempty"`
	LastTestedAt    *time.Time `db:"last_tested_at" json:"last_tested_at,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type CreateConnectionRequest struct {
	SourceID      string `json:"source_id"`
	SourceType    string `json:"source_type"`
	DestID        string `json:"dest_id"`
	DestType      string `json:"dest_type"`
	Protocol      string `json:"protocol"`
	Port          int    `json:"port,omitempty"`
	AuthType      string `json:"auth_type,omitempty"`
	Encryption    string `json:"encryption,omitempty"`
	Compression   string `json:"compression,omitempty"`
	Priority      int    `json:"priority,omitempty"`
	RetryAttempts int    `json:"retry_attempts,omitempty"`
	TimeoutMs     int    `json:"timeout_ms,omitempty"`
}

type ConnectionTemplate struct {
	ID           string    `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Description  *string   `db:"description" json:"description,omitempty"`
	Protocol     string    `db:"protocol" json:"protocol"`
	AuthType     string    `db:"auth_type" json:"auth_type"`
	Encryption   string    `db:"encryption" json:"encryption"`
	Compression  string    `db:"compression" json:"compression"`
	Config       *string   `db:"config" json:"config,omitempty"`
	UseCount     int       `db:"use_count" json:"use_count"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type ConnectionListParams struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Status   string `json:"status"`
	Protocol string `json:"protocol"`
	Search   string `json:"search"`
}

// ─── Repository ──────────────────────────────────

type ConnectionRepository struct {
	db *sqlx.DB
}

func NewConnectionRepository(db *sqlx.DB) *ConnectionRepository {
	return &ConnectionRepository{db: db}
}

func (r *ConnectionRepository) Create(req CreateConnectionRequest) (Connection, error) {
	c := Connection{
		ID:            generateUUID(),
		SourceID:      req.SourceID,
		SourceType:    req.SourceType,
		DestID:        req.DestID,
		DestType:      req.DestType,
		Protocol:      req.Protocol,
		AuthType:      req.AuthType,
		Encryption:    req.Encryption,
		Compression:   req.Compression,
		Priority:      req.Priority,
		RetryAttempts: req.RetryAttempts,
		TimeoutMs:     req.TimeoutMs,
		Status:        "unknown",
	}

	if req.Port > 0 { c.Port = &req.Port }
	if req.AuthType == "" { c.AuthType = "none" }
	if req.Encryption == "" { c.Encryption = "tls" }
	if req.Priority == 0 { c.Priority = 5 }
	if req.RetryAttempts == 0 { req.RetryAttempts = 3 }
	if req.TimeoutMs == 0 { req.TimeoutMs = 30000 }

	err := r.db.QueryRow(`
		INSERT INTO connections (source_id, source_type, dest_id, dest_type, protocol, port,
			auth_type, encryption, compression, priority, retry_attempts, timeout_ms, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, created_at, updated_at
	`, c.SourceID, c.SourceType, c.DestID, c.DestType, c.Protocol, c.Port,
		c.AuthType, c.Encryption, c.Compression, c.Priority, c.RetryAttempts, c.TimeoutMs,
		c.Status).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)

	return c, err
}

func (r *ConnectionRepository) Get(id string) (Connection, error) {
	var c Connection
	err := r.db.Get(&c, `SELECT * FROM connections WHERE id = $1 AND is_template = false`, id)
	if err == sql.ErrNoRows { return Connection{}, fmt.Errorf("connection not found") }
	return c, err
}

func (r *ConnectionRepository) List(params ConnectionListParams) ([]Connection, int, error) {
	where := []string{"is_template = false"}
	args := []interface{}{}
	argIdx := 1

	if params.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, params.Status)
		argIdx++
	}
	if params.Protocol != "" {
		where = append(where, fmt.Sprintf("protocol = $%d", argIdx))
		args = append(args, params.Protocol)
		argIdx++
	}
	if params.Search != "" {
		where = append(where, fmt.Sprintf("(source_id ILIKE $%d OR dest_id ILIKE $%d)", argIdx, argIdx+1))
		args = append(args, "%"+params.Search+"%", "%"+params.Search+"%")
		argIdx += 2
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	r.db.Get(&total, fmt.Sprintf("SELECT COUNT(*) FROM connections WHERE %s", whereClause), args...)

	page := params.Page
	if page < 1 { page = 1 }
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }

	var items []Connection
	err := r.db.Select(&items, fmt.Sprintf(
		"SELECT * FROM connections WHERE %s ORDER BY priority DESC, created_at DESC LIMIT %d OFFSET %d",
		whereClause, pageSize, (page-1)*pageSize,
	), args...)
	return items, total, err
}

func (r *ConnectionRepository) Update(id string, status *string, latency *float64, throughput *float64) error {
	_, err := r.db.Exec(`
		UPDATE connections SET
			status = COALESCE($1, status),
			latency_ms = COALESCE($2, latency_ms),
			throughput_mbps = COALESCE($3, throughput_mbps),
			last_tested_at = NOW(),
			updated_at = NOW()
		WHERE id = $4
	`, status, latency, throughput, id)
	return err
}

func (r *ConnectionRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM connections WHERE id = $1`, id)
	return err
}

func (r *ConnectionRepository) Toggle(id string, enable bool) error {
	status := "disabled"
	if enable { status = "unknown" }
	_, err := r.db.Exec(`UPDATE connections SET status=$1, updated_at=NOW() WHERE id=$2`, status, id)
	return err
}

func (r *ConnectionRepository) SaveAsTemplate(connID, name string) (ConnectionTemplate, error) {
	var t ConnectionTemplate
	err := r.db.QueryRow(`
		INSERT INTO connection_templates (name, protocol, auth_type, encryption, compression, config)
		SELECT $2, protocol, auth_type, encryption, compression, config
		FROM connections WHERE id = $1
		RETURNING id, name, protocol, auth_type, encryption, compression, config, use_count, created_at
	`, connID, name).Scan(&t.ID, &t.Name, &t.Protocol, &t.AuthType, &t.Encryption, &t.Compression, &t.Config, &t.UseCount, &t.CreatedAt)
	return t, err
}

func (r *ConnectionRepository) ListTemplates() ([]ConnectionTemplate, error) {
	var templates []ConnectionTemplate
	err := r.db.Select(&templates, `SELECT * FROM connection_templates ORDER BY use_count DESC`)
	return templates, err
}

func (r *ConnectionRepository) CreateFromTemplate(templateID, sourceID, sourceType, destID, destType string) (Connection, error) {
	var t ConnectionTemplate
	err := r.db.Get(&t, `SELECT * FROM connection_templates WHERE id = $1`, templateID)
	if err != nil { return Connection{}, err }

	r.db.Exec(`UPDATE connection_templates SET use_count = use_count + 1 WHERE id = $1`, templateID)

	c := Connection{
		ID:          generateUUID(),
		SourceID:    sourceID,
		SourceType:  sourceType,
		DestID:      destID,
		DestType:    destType,
		Protocol:    t.Protocol,
		AuthType:    t.AuthType,
		Encryption:  t.Encryption,
		Compression: t.Compression,
		Config:      t.Config,
		Status:      "unknown",
	}

	err = r.db.QueryRow(`
		INSERT INTO connections (source_id, source_type, dest_id, dest_type, protocol,
			auth_type, encryption, compression, config, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at, updated_at
	`, c.SourceID, c.SourceType, c.DestID, c.DestType, c.Protocol,
		c.AuthType, c.Encryption, c.Compression, c.Config, c.Status,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// ─── Handlers ────────────────────────────────────

type ConnectionHandler struct {
	repo *ConnectionRepository
}

func NewConnectionHandler(repo *ConnectionRepository) *ConnectionHandler {
	return &ConnectionHandler{repo: repo}
}

func (h *ConnectionHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := ConnectionListParams{
		Page:     parseIntParam(q.Get("page"), 1),
		PageSize: parseIntParam(q.Get("page_size"), 20),
		Status:   q.Get("status"),
		Protocol: q.Get("protocol"),
		Search:   q.Get("search"),
	}

	items, total, _ := h.repo.List(params)
	respond(w, http.StatusOK, map[string]interface{}{
		"data": items,
		"meta": map[string]interface{}{
			"page": params.Page, "page_size": params.PageSize,
			"total": total, "total_pages": (total + params.PageSize - 1) / params.PageSize,
		},
	})
}

func (h *ConnectionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateConnectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	validProtocols := map[string]bool{
		"tcp": true, "udp": true, "http": true, "https": true,
		"grpc": true, "ws": true, "wss": true, "kafka": true,
		"nats": true, "rabbitmq": true, "fix": true, "mqtt": true,
	}
	if !validProtocols[req.Protocol] {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid protocol"})
		return
	}

	conn, err := h.repo.Create(req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	log.Info().Str("connection_id", conn.ID).Str("protocol", conn.Protocol).Msg("connection created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": conn})
}

func (h *ConnectionHandler) Get(w http.ResponseWriter, r *http.Request) {
	conn, err := h.repo.Get(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "connection not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": conn})
}

func (h *ConnectionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.repo.Delete(chi.URLParam(r, "id"))
	respond(w, http.StatusNoContent, nil)
}

func (h *ConnectionHandler) Test(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	conn, err := h.repo.Get(id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	// Simulated test
	latency := 12.5
	throughput := 100.0
	status := "connected"
	if conn.Protocol == "fix" {
		latency = 2.1
		throughput = 500.0
	}

	h.repo.Update(id, &status, &latency, &throughput)

	log.Info().Str("connection_id", id).Str("status", status).Float64("latency", latency).Msg("connection tested")
	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"status":      status,
			"latency_ms":  latency,
			"throughput_mbps": throughput,
		},
	})
}

func (h *ConnectionHandler) Enable(w http.ResponseWriter, r *http.Request) {
	h.repo.Toggle(chi.URLParam(r, "id"), true)
	respond(w, http.StatusOK, map[string]string{"message": "enabled"})
}

func (h *ConnectionHandler) Disable(w http.ResponseWriter, r *http.Request) {
	h.repo.Toggle(chi.URLParam(r, "id"), false)
	respond(w, http.StatusOK, map[string]string{"message": "disabled"})
}

func (h *ConnectionHandler) SaveTemplate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	t, err := h.repo.SaveAsTemplate(chi.URLParam(r, "id"), req.Name)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "template save failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": t})
}

func (h *ConnectionHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates, _ := h.repo.ListTemplates()
	respond(w, http.StatusOK, map[string]interface{}{"data": templates})
}

func (h *ConnectionHandler) CreateFromTemplate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TemplateID string `json:"template_id"`
		SourceID   string `json:"source_id"`
		SourceType string `json:"source_type"`
		DestID     string `json:"dest_id"`
		DestType   string `json:"dest_type"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	conn, err := h.repo.CreateFromTemplate(req.TemplateID, req.SourceID, req.SourceType, req.DestID, req.DestType)
	if err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "template instantiation failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": conn})
}
