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

// ─── Models ─────────────────────────────────────────

type Organization struct {
	ID          string    `db:"id" json:"id"`
	Name        string    `db:"name" json:"name"`
	Slug        string    `db:"slug" json:"slug"`
	Description *string   `db:"description" json:"description,omitempty"`
	LogoURL     *string   `db:"logo_url" json:"logo_url,omitempty"`
	IsActive    bool      `db:"is_active" json:"is_active"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type Environment struct {
	ID             string    `db:"id" json:"id"`
	OrganizationID string    `db:"organization_id" json:"organization_id"`
	Name           string    `db:"name" json:"name"`
	Type           string    `db:"type" json:"type"`
	Color          *string   `db:"color" json:"color,omitempty"`
	Description    *string   `db:"description" json:"description,omitempty"`
	IsDefault      bool      `db:"is_default" json:"is_default"`
	SortOrder      int       `db:"sort_order" json:"sort_order"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

type Site struct {
	ID            string    `db:"id" json:"id"`
	EnvironmentID string    `db:"environment_id" json:"environment_id"`
	Name          string    `db:"name" json:"name"`
	Location      *string   `db:"location" json:"location,omitempty"`
	Provider      *string   `db:"provider" json:"provider,omitempty"`
	Region        *string   `db:"region" json:"region,omitempty"`
	Description   *string   `db:"description" json:"description,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

type CreateOrgRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type CreateEnvRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Color       string `json:"color,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateSiteRequest struct {
	Name        string `json:"name"`
	Location    string `json:"location,omitempty"`
	Provider    string `json:"provider,omitempty"`
	Region      string `json:"region,omitempty"`
	Description string `json:"description,omitempty"`
}

// ─── Repository ────────────────────────────────────

type OrgRepository struct {
	db *sqlx.DB
}

func NewOrgRepository(db *sqlx.DB) *OrgRepository {
	return &OrgRepository{db: db}
}

// Organizations

func (r *OrgRepository) CreateOrg(req CreateOrgRequest) (Organization, error) {
	o := Organization{
		ID:   generateUUID(),
		Name: req.Name,
		Slug: slugify(req.Name),
	}
	if req.Description != "" {
		o.Description = &req.Description
	}

	err := r.db.QueryRow(`
		INSERT INTO organizations (name, slug, description)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`, o.Name, o.Slug, o.Description).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)

	return o, err
}

func (r *OrgRepository) GetOrg(id string) (Organization, error) {
	var o Organization
	err := r.db.Get(&o, `SELECT * FROM organizations WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return Organization{}, fmt.Errorf("organization not found")
	}
	return o, err
}

func (r *OrgRepository) ListOrgs() ([]Organization, error) {
	var orgs []Organization
	err := r.db.Select(&orgs, `SELECT * FROM organizations WHERE is_active = true ORDER BY name`)
	return orgs, err
}

func (r *OrgRepository) UpdateOrg(id string, name string, desc *string) error {
	_, err := r.db.Exec(`
		UPDATE organizations SET name=$1, description=$2, slug=$3, updated_at=NOW()
		WHERE id=$4
	`, name, desc, slugify(name), id)
	return err
}

func (r *OrgRepository) DeleteOrg(id string) error {
	_, err := r.db.Exec(`UPDATE organizations SET is_active=false WHERE id=$1`, id)
	return err
}

// Environments

func (r *OrgRepository) CreateEnv(orgID string, req CreateEnvRequest) (Environment, error) {
	e := Environment{
		ID:             generateUUID(),
		OrganizationID: orgID,
		Name:           req.Name,
		Type:           req.Type,
	}
	if req.Color != "" {
		e.Color = &req.Color
	}
	if req.Description != "" {
		e.Description = &req.Description
	}

	err := r.db.QueryRow(`
		INSERT INTO environments (organization_id, name, type, color, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`, e.OrganizationID, e.Name, e.Type, e.Color, e.Description).Scan(&e.ID, &e.CreatedAt)

	return e, err
}

func (r *OrgRepository) ListEnvs(orgID string) ([]Environment, error) {
	var envs []Environment
	err := r.db.Select(&envs, `
		SELECT * FROM environments WHERE organization_id = $1 ORDER BY sort_order, name
	`, orgID)
	return envs, err
}

func (r *OrgRepository) GetEnv(id string) (Environment, error) {
	var e Environment
	err := r.db.Get(&e, `SELECT * FROM environments WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return Environment{}, fmt.Errorf("environment not found")
	}
	return e, err
}

// Sites

func (r *OrgRepository) CreateSite(envID string, req CreateSiteRequest) (Site, error) {
	s := Site{
		ID:            generateUUID(),
		EnvironmentID: envID,
		Name:          req.Name,
	}
	if req.Location != "" {
		s.Location = &req.Location
	}
	if req.Provider != "" {
		s.Provider = &req.Provider
	}
	if req.Region != "" {
		s.Region = &req.Region
	}
	if req.Description != "" {
		s.Description = &req.Description
	}

	err := r.db.QueryRow(`
		INSERT INTO sites (environment_id, name, location, provider, region, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`, s.EnvironmentID, s.Name, s.Location, s.Provider, s.Region, s.Description).
		Scan(&s.ID, &s.CreatedAt)

	return s, err
}

func (r *OrgRepository) ListSites(envID string) ([]Site, error) {
	var sites []Site
	err := r.db.Select(&sites, `
		SELECT * FROM sites WHERE environment_id = $1 ORDER BY name
	`, envID)
	return sites, err
}

func (r *OrgRepository) GetSite(id string) (Site, error) {
	var s Site
	err := r.db.Get(&s, `SELECT * FROM sites WHERE id = $1`, id)
	if err == sql.ErrNoRows {
		return Site{}, fmt.Errorf("site not found")
	}
	return s, err
}

func (r *OrgRepository) AssignServer(siteID, serverID string) error {
	_, err := r.db.Exec(`
		INSERT INTO site_server_assignments (site_id, server_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, siteID, serverID)
	return err
}

func (r *OrgRepository) RemoveServer(siteID, serverID string) error {
	_, err := r.db.Exec(`
		DELETE FROM site_server_assignments WHERE site_id = $1 AND server_id = $2
	`, siteID, serverID)
	return err
}

func (r *OrgRepository) ListSiteServers(siteID string) ([]string, error) {
	rows, err := r.db.Query(`SELECT server_id FROM site_server_assignments WHERE site_id = $1`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, nil
}

// ─── Handlers ──────────────────────────────────────

type OrgHandler struct {
	repo *OrgRepository
}

func NewOrgHandler(repo *OrgRepository) *OrgHandler {
	return &OrgHandler{repo: repo}
}

func (h *OrgHandler) ListOrgs(w http.ResponseWriter, r *http.Request) {
	orgs, err := h.repo.ListOrgs()
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": orgs})
}

func (h *OrgHandler) CreateOrg(w http.ResponseWriter, r *http.Request) {
	var req CreateOrgRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	org, err := h.repo.CreateOrg(req)
	if err != nil {
		log.Error().Err(err).Msg("create org")
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	respond(w, http.StatusCreated, map[string]interface{}{"data": org})
}

func (h *OrgHandler) ListEnvs(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	envs, err := h.repo.ListEnvs(orgID)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": envs})
}

func (h *OrgHandler) CreateEnv(w http.ResponseWriter, r *http.Request) {
	orgID := chi.URLParam(r, "orgID")
	var req CreateEnvRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" || req.Type == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name and type are required"})
		return
	}

	env, err := h.repo.CreateEnv(orgID, req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	respond(w, http.StatusCreated, map[string]interface{}{"data": env})
}

func (h *OrgHandler) ListSites(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envID")
	sites, err := h.repo.ListSites(envID)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": sites})
}

func (h *OrgHandler) CreateSite(w http.ResponseWriter, r *http.Request) {
	envID := chi.URLParam(r, "envID")
	var req CreateSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	site, err := h.repo.CreateSite(envID, req)
	if err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}

	respond(w, http.StatusCreated, map[string]interface{}{"data": site})
}

func (h *OrgHandler) AssignServer(w http.ResponseWriter, r *http.Request) {
	siteID := chi.URLParam(r, "siteID")

	var req struct {
		ServerID string `json:"server_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.repo.AssignServer(siteID, req.ServerID); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "assign failed"})
		return
	}

	respond(w, http.StatusOK, map[string]string{"message": "server assigned"})
}

func (h *OrgHandler) RemoveServer(w http.ResponseWriter, r *http.Request) {
	siteID := chi.URLParam(r, "siteID")
	serverID := chi.URLParam(r, "serverID")

	if err := h.repo.RemoveServer(siteID, serverID); err != nil {
		respond(w, http.StatusInternalServerError, map[string]string{"error": "remove failed"})
		return
	}

	respond(w, http.StatusOK, map[string]string{"message": "server removed"})
}

func slugify(name string) string {
	s := strings.ToLower(name)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	return s
}
