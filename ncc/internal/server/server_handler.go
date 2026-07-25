package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"

	"github.com/algoiq/narad/ncc/internal/auth"
)

type ServerRepository struct {
	db *sqlx.DB
}

func NewServerRepository(db *sqlx.DB) *ServerRepository {
	return &ServerRepository{db: db}
}

// ─── Models ─────────────────────────────────────────

type Server struct {
	ID          string     `db:"id" json:"id"`
	Name        string     `db:"name" json:"name"`
	Environment string     `db:"environment" json:"environment"`
	PublicIP    *string    `db:"public_ip" json:"public_ip,omitempty"`
	PrivateIP   *string    `db:"private_ip" json:"private_ip,omitempty"`
	OS          *string    `db:"os" json:"os,omitempty"`
	CPUCores    *int       `db:"cpu_cores" json:"cpu_cores,omitempty"`
	RAMGB       *int       `db:"ram_gb" json:"ram_gb,omitempty"`
	StorageGB   *int       `db:"storage_gb" json:"storage_gb,omitempty"`
	Owner       *string    `db:"owner" json:"owner,omitempty"`
	Status      string     `db:"status" json:"status"`
	LastSeen    *time.Time `db:"last_seen" json:"last_seen,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type ServerHardware struct {
	ID       string `db:"id" json:"id"`
	ServerID string `db:"server_id" json:"server_id"`
	CPUModel string `db:"cpu_model" json:"cpu_model"`
	RAMTotal int64  `db:"ram_total_bytes" json:"ram_total_bytes"`
	DiskTotal int64 `db:"disk_total_bytes" json:"disk_total_bytes"`
}

type Agent struct {
	ID            string     `db:"id" json:"id"`
	ServerID      *string    `db:"server_id" json:"server_id,omitempty"`
	AgentVersion  *string    `db:"agent_version" json:"agent_version,omitempty"`
	Status        string     `db:"status" json:"status"`
	LastHeartbeat *time.Time `db:"last_heartbeat" json:"last_heartbeat,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
}

type CreateServerRequest struct {
	Name        string `json:"name"`
	Environment string `json:"environment"`
	PublicIP    string `json:"public_ip,omitempty"`
	PrivateIP   string `json:"private_ip,omitempty"`
	OS          string `json:"os,omitempty"`
	CPUCores    int    `json:"cpu_cores,omitempty"`
	RAMGB       int    `json:"ram_gb,omitempty"`
	StorageGB   int    `json:"storage_gb,omitempty"`
	Owner       string `json:"owner,omitempty"`
}

type UpdateServerRequest struct {
	Name        *string `json:"name,omitempty"`
	Environment *string `json:"environment,omitempty"`
	PublicIP    *string `json:"public_ip,omitempty"`
	PrivateIP   *string `json:"private_ip,omitempty"`
	OS          *string `json:"os,omitempty"`
	CPUCores    *int    `json:"cpu_cores,omitempty"`
	RAMGB       *int    `json:"ram_gb,omitempty"`
	StorageGB   *int    `json:"storage_gb,omitempty"`
	Owner       *string `json:"owner,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type ServerListParams struct {
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
	Environment string `json:"environment"`
	Status      string `json:"status"`
	Search      string `json:"search"`
	Sort        string `json:"sort"`
	Order       string `json:"order"`
}

// ─── Repository Methods ────────────────────────────

func (r *ServerRepository) Create(req CreateServerRequest) (Server, error) {
	server := Server{
		ID:          generateUUID(),
		Name:        req.Name,
		Environment: req.Environment,
		Status:      "offline",
	}

	if req.PublicIP != "" {
		server.PublicIP = &req.PublicIP
	}
	if req.PrivateIP != "" {
		server.PrivateIP = &req.PrivateIP
	}
	if req.OS != "" {
		server.OS = &req.OS
	}
	if req.CPUCores > 0 {
		server.CPUCores = &req.CPUCores
	}
	if req.RAMGB > 0 {
		server.RAMGB = &req.RAMGB
	}
	if req.StorageGB > 0 {
		server.StorageGB = &req.StorageGB
	}
	if req.Owner != "" {
		server.Owner = &req.Owner
	}

	err := r.db.QueryRow(`
		INSERT INTO servers (name, environment, public_ip, private_ip, os, cpu_cores, ram_gb, storage_gb, owner, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`, server.Name, server.Environment, server.PublicIP, server.PrivateIP,
		server.OS, server.CPUCores, server.RAMGB, server.StorageGB,
		server.Owner, server.Status,
	).Scan(&server.ID, &server.CreatedAt, &server.UpdatedAt)

	if err != nil {
		return Server{}, fmt.Errorf("create server: %w", err)
	}

	return server, nil
}

func (r *ServerRepository) GetByID(id string) (Server, error) {
	var s Server
	err := r.db.Get(&s, `SELECT * FROM servers WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return Server{}, fmt.Errorf("server not found")
	}
	return s, err
}

func (r *ServerRepository) List(params ServerListParams) ([]Server, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if params.Environment != "" {
		where = append(where, fmt.Sprintf("environment = $%d", argIdx))
		args = append(args, params.Environment)
		argIdx++
	}
	if params.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, params.Status)
		argIdx++
	}
	if params.Search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR public_ip ILIKE $%d)", argIdx, argIdx+1))
		args = append(args, "%"+params.Search+"%", "%"+params.Search+"%")
		argIdx += 2
	}

	whereClause := strings.Join(where, " AND ")

	// Count
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM servers WHERE %s", whereClause)
	if err := r.db.Get(&total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	// Applied filters consume args, re-slice for actual query
	page := params.Page
	if page < 1 {
		page = 1
	}
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	sort := params.Sort
	if sort == "" {
		sort = "created_at"
	}
	order := strings.ToUpper(params.Order)
	if order != "ASC" && order != "DESC" {
		order = "DESC"
	}

	query := fmt.Sprintf(
		"SELECT * FROM servers WHERE %s ORDER BY %s %s LIMIT %d OFFSET %d",
		whereClause, sort, order, pageSize, (page-1)*pageSize,
	)

	var servers []Server
	if err := r.db.Select(&servers, query, args...); err != nil {
		return nil, 0, err
	}

	return servers, total, nil
}

func (r *ServerRepository) Update(id string, req UpdateServerRequest) (Server, error) {
	s, err := r.GetByID(id)
	if err != nil {
		return Server{}, err
	}

	if req.Name != nil {
		s.Name = *req.Name
	}
	if req.Environment != nil {
		s.Environment = *req.Environment
	}
	if req.PublicIP != nil {
		s.PublicIP = req.PublicIP
	}
	if req.PrivateIP != nil {
		s.PrivateIP = req.PrivateIP
	}
	if req.OS != nil {
		s.OS = req.OS
	}
	if req.CPUCores != nil {
		s.CPUCores = req.CPUCores
	}
	if req.RAMGB != nil {
		s.RAMGB = req.RAMGB
	}
	if req.StorageGB != nil {
		s.StorageGB = req.StorageGB
	}
	if req.Owner != nil {
		s.Owner = req.Owner
	}
	if req.Status != nil {
		s.Status = *req.Status
	}

	_, err = r.db.Exec(`
		UPDATE servers
		SET name=$1, environment=$2, public_ip=$3, private_ip=$4, os=$5,
		    cpu_cores=$6, ram_gb=$7, storage_gb=$8, owner=$9, status=$10,
		    updated_at=NOW()
		WHERE id=$11
	`, s.Name, s.Environment, s.PublicIP, s.PrivateIP, s.OS,
		s.CPUCores, s.RAMGB, s.StorageGB, s.Owner, s.Status, id)

	if err != nil {
		return Server{}, fmt.Errorf("update server: %w", err)
	}

	return s, nil
}

func (r *ServerRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM servers WHERE id = $1`, id)
	return err
}

func (r *ServerRepository) UpdateHealth(id string, status string, cpuCores, ramGB, storageGB int, os string) error {
	_, err := r.db.Exec(`
		UPDATE servers
		SET status=$1, cpu_cores=$2, ram_gb=$3, storage_gb=$4, os=$5, last_seen=NOW(), updated_at=NOW()
		WHERE id=$6
	`, status, cpuCores, ramGB, storageGB, os, id)
	return err
}

func (r *ServerRepository) UpdateAgentHeartbeat(agentID string, status string) error {
	_, err := r.db.Exec(`
		UPDATE agents SET status=$1, last_heartbeat=NOW() WHERE id=$2
	`, status, agentID)
	return err
}

// ─── Handlers ──────────────────────────────────────

type ServerHandler struct {
	repo *ServerRepository
}

func NewServerHandler(repo *ServerRepository) *ServerHandler {
	return &ServerHandler{repo: repo}
}

func (h *ServerHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := ServerListParams{
		Page:        parseIntParam(q.Get("page"), 1),
		PageSize:    parseIntParam(q.Get("page_size"), 20),
		Environment: q.Get("environment"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Sort:        q.Get("sort"),
		Order:       q.Get("order"),
	}

	servers, total, err := h.repo.List(params)
	if err != nil {
		log.Error().Err(err).Msg("list servers")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	respond(w, http.StatusOK, map[string]interface{}{
		"data": servers,
		"meta": map[string]interface{}{
			"page":       params.Page,
			"page_size":  params.PageSize,
			"total":      total,
			"total_pages": (total + params.PageSize - 1) / params.PageSize,
		},
	})
}

func (h *ServerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if req.Name == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}
	if req.Environment == "" {
		req.Environment = "development"
	}
	if req.OS == "" {
		req.OS = "unknown"
	}
	if req.CPUCores < 0 {
		respond(w, http.StatusBadRequest, map[string]string{"error": "cpu_cores must be non-negative"})
		return
	}

	server, err := h.repo.Create(req)
	if err != nil {
		log.Error().Err(err).Msg("create server")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	log.Info().Str("server_id", server.ID).Str("name", server.Name).Msg("server created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": server})
}

func (h *ServerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	server, err := h.repo.GetByID(id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "server not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": server})
}

func (h *ServerHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req UpdateServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	server, err := h.repo.Update(id, req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respond(w, http.StatusNotFound, map[string]string{"error": "server not found"})
			return
		}
		respond(w, http.StatusInternalServerError, map[string]string{"error": "update failed"})
		return
	}

	log.Info().Str("server_id", id).Msg("server updated")
	respond(w, http.StatusOK, map[string]interface{}{"data": server})
}

func (h *ServerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(id); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "delete failed"})
		return
	}

	log.Info().Str("server_id", id).Msg("server deleted")
	respond(w, http.StatusNoContent, nil)
}

func (h *ServerHandler) Health(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	server, err := h.repo.GetByID(id)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "server not found"})
		return
	}

	response := map[string]interface{}{
		"server_id":    server.ID,
		"status":       server.Status,
		"health_score": calculateHealthScore(server),
		"last_seen":    server.LastSeen,
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": response})
}

// ─── Agent Handlers ────────────────────────────────

func (h *ServerHandler) RegisterAgent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID  string `json:"agent_id"`
		Hostname string `json:"hostname"`
		OSType   string `json:"os_type"`
		OSVersion string `json:"os_version"`
		AgentVersion string `json:"agent_version"`
		CPUModel string `json:"cpu_model"`
		CPUCores int    `json:"cpu_cores"`
		RAMBytes int64  `json:"ram_bytes"`
		DiskBytes int64 `json:"disk_bytes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	os := req.OSType
	if req.OSVersion != "" {
		os = os + " " + req.OSVersion
	}
	ramGB := int(req.RAMBytes / 1_073_741_824)
	diskGB := int(req.DiskBytes / 1_073_741_824)

	// Create or update server from agent registration
	server := Server{
		Name:        req.Hostname,
		Environment: "development",
		OS:          &os,
		CPUCores:    &req.CPUCores,
		RAMGB:       &ramGB,
		StorageGB:   &diskGB,
		Status:      "online",
	}

	server.ID = generateUUID()

	err := h.repo.db.QueryRow(`
		INSERT INTO servers (name, environment, os, cpu_cores, ram_gb, storage_gb, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT DO NOTHING
		RETURNING id
	`, server.Name, server.Environment, server.OS, server.CPUCores,
		server.RAMGB, server.StorageGB, server.Status,
	).Scan(&server.ID)

	if err != nil && err != sql.ErrNoRows {
		log.Error().Err(err).Msg("agent registration failed")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "registration failed"})
		return
	}

	// Register agent
	h.repo.db.Exec(`
		INSERT INTO agents (id, server_id, agent_version, status, last_heartbeat)
		VALUES ($1, $2, $3, 'online', NOW())
		ON CONFLICT (id) DO UPDATE SET status='online', last_heartbeat=NOW()
	`, req.AgentID, server.ID, req.AgentVersion)

	log.Info().Str("agent_id", req.AgentID).Str("hostname", req.Hostname).Msg("agent registered")

	respond(w, http.StatusCreated, map[string]interface{}{
		"data": map[string]interface{}{
			"agent_id":  req.AgentID,
			"server_id": server.ID,
			"status":    "registered",
		},
	})
}

func (h *ServerHandler) AgentHeartbeat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AgentID          string  `json:"agent_id"`
		Status           string  `json:"status"`
		CPUPercent       float64 `json:"cpu_percent"`
		RAMUsedBytes     int64   `json:"ram_used_bytes"`
		DiskUsedBytes    int64   `json:"disk_used_bytes"`
		ActiveConnections int    `json:"active_connections"`
		ActiveTunnels    int     `json:"active_tunnels"`
		UptimeSeconds    int64   `json:"uptime_seconds"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.repo.UpdateAgentHeartbeat(req.AgentID, req.Status); err != nil {
		log.Error().Err(err).Str("agent_id", req.AgentID).Msg("heartbeat update failed")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "heartbeat failed"})
		return
	}

	respond(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ─── Helpers ───────────────────────────────────────

func parseIntParam(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

func calculateHealthScore(s Server) int {
	switch s.Status {
	case "online":
		return 100
	case "degraded":
		return 65
	case "offline":
		return 0
	default:
		return 0
	}
}

// Ensure auth is imported (used by handlers)
var _ = auth.RoleSuperAdmin
