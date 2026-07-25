package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Service Models ───────────────────────────────

type Service struct {
	ID               string    `db:"id" json:"id"`
	Name             string    `db:"name" json:"name"`
	Type             string    `db:"type" json:"type"`
	Description      *string   `db:"description" json:"description,omitempty"`
	OwnerTeam        *string   `db:"owner_team" json:"owner_team,omitempty"`
	Criticality      string    `db:"criticality" json:"criticality"`
	SLATarget        *float64  `db:"sla_target" json:"sla_target,omitempty"`
	DocumentationURL *string   `db:"documentation_url" json:"documentation_url,omitempty"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

type ServiceInstance struct {
	ID            string     `db:"id" json:"id"`
	ServiceID     string     `db:"service_id" json:"service_id"`
	ServerID      *string    `db:"server_id" json:"server_id,omitempty"`
	SoftwareID    *string    `db:"software_id" json:"software_id,omitempty"`
	Host          *string    `db:"host" json:"host,omitempty"`
	Port          *int       `db:"port" json:"port,omitempty"`
	Status        string     `db:"status" json:"status"`
	IsReady       bool       `db:"is_ready" json:"is_ready"`
	LastHeartbeat *time.Time `db:"last_heartbeat" json:"last_heartbeat,omitempty"`
	Metadata      *string    `db:"metadata" json:"metadata,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
}

type ServiceCapability struct {
	ID         string `db:"id" json:"id"`
	ServiceID  string `db:"service_id" json:"service_id"`
	Capability string `db:"capability" json:"capability"`
	Version    *string `db:"version" json:"version,omitempty"`
	Protocol   *string `db:"protocol" json:"protocol,omitempty"`
	Endpoint   *string `db:"endpoint" json:"endpoint,omitempty"`
	Metadata   *string `db:"metadata" json:"metadata,omitempty"`
}

type CreateServiceRequest struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Description string  `json:"description,omitempty"`
	OwnerTeam   string  `json:"owner_team,omitempty"`
	Criticality string  `json:"criticality,omitempty"`
	SLATarget   float64 `json:"sla_target,omitempty"`
}

type RegisterInstanceRequest struct {
	ServerID   string `json:"server_id,omitempty"`
	SoftwareID string `json:"software_id,omitempty"`
	Host       string `json:"host,omitempty"`
	Port       int    `json:"port"`
}

type ServiceListParams struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Type     string `json:"type"`
	Search   string `json:"search"`
}

// ─── Service Repository ───────────────────────────

type ServiceRepository struct {
	db *sqlx.DB
}

func NewServiceRepository(db *sqlx.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Create(req CreateServiceRequest) (Service, error) {
	s := Service{
		ID:   generateUUID(),
		Name: req.Name,
		Type: req.Type,
	}
	if req.Criticality == "" { req.Criticality = "medium" }
	s.Criticality = req.Criticality
	if req.Description != "" { s.Description = &req.Description }
	if req.OwnerTeam != "" { s.OwnerTeam = &req.OwnerTeam }
	if req.SLATarget > 0 { s.SLATarget = &req.SLATarget }

	err := r.db.QueryRow(`
		INSERT INTO services (name, type, description, owner_team, criticality, sla_target)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at, updated_at
	`, s.Name, s.Type, s.Description, s.OwnerTeam, s.Criticality, s.SLATarget,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)

	return s, err
}

func (r *ServiceRepository) Get(id string) (Service, error) {
	var s Service
	err := r.db.Get(&s, `SELECT * FROM services WHERE id = $1`, id)
	if err == sql.ErrNoRows { return Service{}, fmt.Errorf("service not found") }
	return s, err
}

func (r *ServiceRepository) List(params ServiceListParams) ([]Service, int, error) {
	where := "1=1"
	args := []interface{}{}
	if params.Type != "" {
		where += " AND type = $1"
		args = append(args, params.Type)
	}
	if params.Search != "" {
		where += fmt.Sprintf(" AND name ILIKE $%d", len(args)+1)
		args = append(args, "%"+params.Search+"%")
	}

	var total int
	r.db.Get(&total, fmt.Sprintf("SELECT COUNT(*) FROM services WHERE %s", where), args...)

	page := params.Page
	if page < 1 { page = 1 }
	pageSize := params.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }

	var services []Service
	r.db.Select(&services, fmt.Sprintf(
		"SELECT * FROM services WHERE %s ORDER BY name LIMIT %d OFFSET %d",
		where, pageSize, (page-1)*pageSize,
	), args...)

	return services, total, nil
}

func (r *ServiceRepository) Delete(id string) error {
	_, err := r.db.Exec(`DELETE FROM services WHERE id = $1`, id)
	return err
}

// ─── Instances ────────────────────────────────────

func (r *ServiceRepository) RegisterInstance(svcID string, req RegisterInstanceRequest) (ServiceInstance, error) {
	i := ServiceInstance{
		ID:        generateUUID(),
		ServiceID: svcID,
		Status:    "starting",
	}
	if req.ServerID != "" { i.ServerID = &req.ServerID }
	if req.SoftwareID != "" { i.SoftwareID = &req.SoftwareID }
	if req.Host != "" { i.Host = &req.Host }
	if req.Port > 0 { i.Port = &req.Port }

	err := r.db.QueryRow(`
		INSERT INTO service_instances (service_id, server_id, software_id, host, port, status)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at
	`, i.ServiceID, i.ServerID, i.SoftwareID, i.Host, i.Port, i.Status,
	).Scan(&i.ID, &i.CreatedAt)
	return i, err
}

func (r *ServiceRepository) ListInstances(svcID string) ([]ServiceInstance, error) {
	var instances []ServiceInstance
	err := r.db.Select(&instances, `
		SELECT * FROM service_instances WHERE service_id = $1 ORDER BY created_at DESC
	`, svcID)
	return instances, err
}

func (r *ServiceRepository) UpdateInstance(id string, status string, isReady bool) error {
	_, err := r.db.Exec(`
		UPDATE service_instances SET status=$1, is_ready=$2, last_heartbeat=NOW()
		WHERE id=$3
	`, status, isReady, id)
	return err
}

// ─── Capabilities ─────────────────────────────────

func (r *ServiceRepository) AddCapability(svcID string, capability, version, protocol, endpoint string) (ServiceCapability, error) {
	c := ServiceCapability{
		ID:         generateUUID(),
		ServiceID:  svcID,
		Capability: capability,
	}
	if version != "" { c.Version = &version }
	if protocol != "" { c.Protocol = &protocol }
	if endpoint != "" { c.Endpoint = &endpoint }

	_, err := r.db.Exec(`
		INSERT INTO service_capabilities (service_id, capability, version, protocol, endpoint)
		VALUES ($1,$2,$3,$4,$5)
	`, c.ServiceID, c.Capability, c.Version, c.Protocol, c.Endpoint)
	return c, err
}

func (r *ServiceRepository) ListCapabilities(svcID string) ([]ServiceCapability, error) {
	var caps []ServiceCapability
	err := r.db.Select(&caps, `
		SELECT * FROM service_capabilities WHERE service_id = $1 ORDER BY capability
	`, svcID)
	return caps, err
}

func (r *ServiceRepository) SearchCapabilities(query string) ([]ServiceCapability, error) {
	var caps []ServiceCapability
	err := r.db.Select(&caps, `
		SELECT sc.*, s.name as service_name FROM service_capabilities sc
		JOIN services s ON s.id = sc.service_id
		WHERE sc.capability ILIKE $1
		ORDER BY sc.capability
	`, "%"+query+"%")
	return caps, err
}

// ─── Handlers ─────────────────────────────────────

type ServiceHandler struct {
	repo *ServiceRepository
}

func NewServiceHandler(repo *ServiceRepository) *ServiceHandler {
	return &ServiceHandler{repo: repo}
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	params := ServiceListParams{
		Page:     parseIntParam(q.Get("page"), 1),
		PageSize: parseIntParam(q.Get("page_size"), 20),
		Type:     q.Get("type"),
		Search:   q.Get("search"),
	}
	services, total, err := h.repo.List(params)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{
		"data": services,
		"meta": map[string]interface{}{
			"page": params.Page, "page_size": params.PageSize,
			"total": total, "total_pages": (total + params.PageSize - 1) / params.PageSize,
		},
	})
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateServiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" || req.Type == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name and type are required"})
		return
	}
	s, err := h.repo.Create(req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": s})
}

func (h *ServiceHandler) Get(w http.ResponseWriter, r *http.Request) {
	s, err := h.repo.Get(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "service not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": s})
}

func (h *ServiceHandler) RegisterInstance(w http.ResponseWriter, r *http.Request) {
	var req RegisterInstanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	i, err := h.repo.RegisterInstance(chi.URLParam(r, "id"), req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "register failed"})
		return
	}
	log.Info().Str("service_id", chi.URLParam(r, "id")).Str("instance_id", i.ID).Msg("instance registered")
	respond(w, http.StatusCreated, map[string]interface{}{"data": i})
}

func (h *ServiceHandler) ListInstances(w http.ResponseWriter, r *http.Request) {
	instances, err := h.repo.ListInstances(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": instances})
}

func (h *ServiceHandler) UpdateInstance(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status  string `json:"status"`
		IsReady bool   `json:"is_ready"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.repo.UpdateInstance(chi.URLParam(r, "instanceID"), req.Status, req.IsReady)
	respond(w, http.StatusOK, map[string]string{"message": "updated"})
}

func (h *ServiceHandler) AddCapability(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Capability string `json:"capability"`
		Version    string `json:"version,omitempty"`
		Protocol   string `json:"protocol,omitempty"`
		Endpoint   string `json:"endpoint,omitempty"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	c, err := h.repo.AddCapability(chi.URLParam(r, "id"), req.Capability, req.Version, req.Protocol, req.Endpoint)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "capability add failed"})
		return
	}
	respond(w, http.StatusCreated, map[string]interface{}{"data": c})
}

func (h *ServiceHandler) ListCapabilities(w http.ResponseWriter, r *http.Request) {
	caps, err := h.repo.ListCapabilities(chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": caps})
}

func (h *ServiceHandler) SearchCapabilities(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	caps, err := h.repo.SearchCapabilities(q)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "search failed"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": caps})
}
