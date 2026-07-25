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
)

// ─── Software Models ──────────────────────────────

type Software struct {
	ID          string     `db:"id" json:"id"`
	ServerID    string     `db:"server_id" json:"server_id"`
	Name        string     `db:"name" json:"name"`
	Version     string     `db:"version" json:"version"`
	Vendor      *string    `db:"vendor" json:"vendor,omitempty"`
	Type        string     `db:"type" json:"type"`
	InstallPath *string    `db:"install_path" json:"install_path,omitempty"`
	PortBindings *string   `db:"port_bindings" json:"port_bindings,omitempty"`
	ProcessName *string    `db:"process_name" json:"process_name,omitempty"`
	ServiceName *string    `db:"service_name" json:"service_name,omitempty"`
	HealthURL   *string    `db:"health_url" json:"health_url,omitempty"`
	DocsURL     *string    `db:"docs_url" json:"docs_url,omitempty"`
	StartCmd    *string    `db:"start_cmd" json:"start_cmd,omitempty"`
	StopCmd     *string    `db:"stop_cmd" json:"stop_cmd,omitempty"`
	Status      string     `db:"status" json:"status"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type SoftwareVersion struct {
	ID           string    `db:"id" json:"id"`
	SoftwareID   string    `db:"software_id" json:"software_id"`
	Version      string    `db:"version" json:"version"`
	ReleaseDate  *string   `db:"release_date" json:"release_date,omitempty"`
	Changelog    *string   `db:"changelog" json:"changelog,omitempty"`
	DeployedBy   *string   `db:"deployed_by" json:"deployed_by,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type SoftwareDependency struct {
	SoftwareID       string `db:"software_id" json:"software_id"`
	DependsOnID      string `db:"depends_on_id" json:"depends_on_id"`
	DependencyType   string `db:"dependency_type" json:"dependency_type"`
}

type HealthCheckConfig struct {
	ID          string    `db:"id" json:"id"`
	SoftwareID  string    `db:"software_id" json:"software_id"`
	Type        string    `db:"type" json:"type"`
	Endpoint    *string   `db:"endpoint" json:"endpoint,omitempty"`
	Port        *int      `db:"port" json:"port,omitempty"`
	IntervalSec int       `db:"interval_sec" json:"interval_sec"`
	TimeoutSec  int       `db:"timeout_sec" json:"timeout_sec"`
	Threshold   int       `db:"threshold" json:"threshold"`
	Enabled     bool      `db:"enabled" json:"enabled"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type CreateSoftwareRequest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Type        string `json:"type"`
	Vendor      string `json:"vendor,omitempty"`
	InstallPath string `json:"install_path,omitempty"`
	ProcessName string `json:"process_name,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	HealthURL   string `json:"health_url,omitempty"`
}

type SoftwareListParams struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	ServerID string `json:"server_id"`
	Type     string `json:"type"`
	Status   string `json:"status"`
	Search   string `json:"search"`
}

// ─── Software Repository ──────────────────────────

type SoftwareRepository struct {
	db *sqlx.DB
}

func NewSoftwareRepository(db *sqlx.DB) *SoftwareRepository {
	return &SoftwareRepository{db: db}
}

func (r *SoftwareRepository) Create(req CreateSoftwareRequest, serverID string) (Software, error) {
	s := Software{
		ID:       generateUUID(),
		ServerID: serverID,
		Name:     req.Name,
		Version:  req.Version,
		Type:     req.Type,
		Status:   "unknown",
	}

	if req.Vendor != "" { s.Vendor = &req.Vendor }
	if req.InstallPath != "" { s.InstallPath = &req.InstallPath }
	if req.ProcessName != "" { s.ProcessName = &req.ProcessName }
	if req.ServiceName != "" { s.ServiceName = &req.ServiceName }
	if req.HealthURL != "" { s.HealthURL = &req.HealthURL }

	err := r.db.QueryRow(`
		INSERT INTO software (server_id, name, version, vendor, type, install_path, process_name, service_name, health_url, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at, updated_at
	`, s.ServerID, s.Name, s.Version, s.Vendor, s.Type, s.InstallPath,
		s.ProcessName, s.ServiceName, s.HealthURL, s.Status,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)

	return s, err
}

func (r *SoftwareRepository) Get(id string) (Software, error) {
	var s Software
	err := r.db.Get(&s, `SELECT * FROM software WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return Software{}, fmt.Errorf("software not found")
	}
	return s, err
}

func (r *SoftwareRepository) List(params SoftwareListParams) ([]Software, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if params.ServerID != "" {
		where = append(where, fmt.Sprintf("server_id = $%d", argIdx))
		args = append(args, params.ServerID)
		argIdx++
	}
	if params.Type != "" {
		where = append(where, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, params.Type)
		argIdx++
	}
	if params.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, params.Status)
		argIdx++
	}
	if params.Search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR vendor ILIKE $%d)", argIdx, argIdx+1))
		args = append(args, "%"+params.Search+"%", "%"+params.Search+"%")
		argIdx += 2
	}

	whereClause := strings.Join(where, " AND ")

	var total int
	r.db.Get(&total, fmt.Sprintf("SELECT COUNT(*) FROM software WHERE %s", whereClause), args...)

	page := params.Page
	if page < 1 { page = 1 }
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }

	var items []Software
	err := r.db.Select(&items, fmt.Sprintf(
		"SELECT * FROM software WHERE %s ORDER BY created_at DESC LIMIT %d OFFSET %d",
		whereClause, pageSize, (page-1)*pageSize,
	), args...)

	return items, total, err
}

func (r *SoftwareRepository) Update(id string, name, version, status *string) (Software, error) {
	s, err := r.Get(id)
	if err != nil { return Software{}, err }

	if name != nil { s.Name = *name }
	if version != nil { s.Version = *version }
	if status != nil { s.Status = *status }

	_, err = r.db.Exec(`
		UPDATE software SET name=$1, version=$2, status=$3, updated_at=NOW() WHERE id=$4
	`, s.Name, s.Version, s.Status, id)

	return s, err
}

func (r *SoftwareRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM software WHERE id = $1`, id)
	return err
}

func (r *SoftwareRepository) AddVersion(swID, version string, changelog *string) (SoftwareVersion, error) {
	v := SoftwareVersion{
		ID:         generateUUID(),
		SoftwareID: swID,
		Version:    version,
		Changelog:  changelog,
	}
	err := r.db.QueryRow(`
		INSERT INTO software_versions (software_id, version, changelog)
		VALUES ($1,$2,$3) RETURNING id, created_at
	`, v.SoftwareID, v.Version, v.Changelog).Scan(&v.ID, &v.CreatedAt)
	return v, err
}

func (r *SoftwareRepository) ListVersions(swID string) ([]SoftwareVersion, error) {
	var versions []SoftwareVersion
	err := r.db.Select(&versions, `
		SELECT * FROM software_versions WHERE software_id = $1 ORDER BY created_at DESC
	`, swID)
	return versions, err
}

func (r *SoftwareRepository) AddDependency(swID, dependsOnID, depType string) error {
	_, err := r.db.Exec(`
		INSERT INTO software_dependencies (software_id, depends_on_id, dependency_type)
		VALUES ($1,$2,$3) ON CONFLICT DO NOTHING
	`, swID, dependsOnID, depType)
	return err
}

func (r *SoftwareRepository) ListDependencies(swID string) ([]SoftwareDependency, error) {
	var deps []SoftwareDependency
	err := r.db.Select(&deps, `
		SELECT * FROM software_dependencies WHERE software_id = $1
	`, swID)
	return deps, err
}

func (r *SoftwareRepository) ConfigureHealthCheck(config HealthCheckConfig) (HealthCheckConfig, error) {
	err := r.db.QueryRow(`
		INSERT INTO software_health_checks (software_id, type, endpoint, port, interval_sec, timeout_sec, threshold, enabled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`, config.SoftwareID, config.Type, config.Endpoint, config.Port,
		config.IntervalSec, config.TimeoutSec, config.Threshold, config.Enabled,
	).Scan(&config.ID, &config.CreatedAt)
	return config, err
}

// ─── Software Handlers ────────────────────────────

type SoftwareHandler struct {
	repo *SoftwareRepository
}

func NewSoftwareHandler(repo *SoftwareRepository) *SoftwareHandler {
	return &SoftwareHandler{repo: repo}
}

func (h *SoftwareHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := SoftwareListParams{
		Page:     parseIntParam(q.Get("page"), 1),
		PageSize: parseIntParam(q.Get("page_size"), 20),
		ServerID: q.Get("server_id"),
		Type:     q.Get("type"),
		Status:   q.Get("status"),
		Search:   q.Get("search"),
	}

	items, total, err := h.repo.List(params)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"data": items,
		"meta": map[string]interface{}{
			"page": params.Page, "page_size": params.PageSize,
			"total": total, "total_pages": (total + params.PageSize - 1) / params.PageSize,
		},
	})
}

func (h *SoftwareHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateSoftwareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" || req.Type == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name and type are required"})
		return
	}

	serverID := chi.URLParam(r, "serverID")
	s, err := h.repo.Create(req, serverID)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": s})
}

func (h *SoftwareHandler) Get(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.Get(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "software not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": s})
}

func (h *SoftwareHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    *string `json:"name"`
		Version *string `json:"version"`
		Status  *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	s, err := h.repo.Update(chi.URLParam(r, "id"), req.Name, req.Version, req.Status)
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "software not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": s})
}

func (h *SoftwareHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.repo.Delete(chi.URLParam(r, "id"))
	respond(w, http.StatusNoContent, nil)
}

func (h *SoftwareHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	versions, err := h.repo.ListVersions(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": versions})
}

func (h *SoftwareHandler) AddVersion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Version   string `json:"version"`
		Changelog string `json:"changelog,omitempty"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	var changelog *string
	if req.Changelog != "" { changelog = &req.Changelog }
	v, err := h.repo.AddVersion(chi.URLParam(r, "id"), req.Version, changelog)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "add version failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": v})
}

func (h *SoftwareHandler) AddDependency(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DependsOnID    string `json:"depends_on_id"`
		DependencyType string `json:"dependency_type"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.repo.AddDependency(chi.URLParam(r, "id"), req.DependsOnID, req.DependencyType); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	respond(w, http.StatusCreated, map[string]string{"message": "dependency added"})
}

func (h *SoftwareHandler) ListDependencies(w http.ResponseWriter, r *http.Request) {
	deps, err := h.repo.ListDependencies(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": deps})
}

func (h *SoftwareHandler) ConfigureHealthCheck(w http.ResponseWriter, r *http.Request) {
	var config HealthCheckConfig
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	config.SoftwareID = chi.URLParam(r, "id")
	c, err := h.repo.ConfigureHealthCheck(config)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "config failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": c})
}
