package server

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
)

type APIEndpoint struct {
	ID              string         `json:"id" db:"id"`
	Name            string         `json:"name" db:"name"`
	BaseURL         string         `json:"base_url" db:"base_url"`
	Method          string         `json:"method" db:"method"`
	AuthType        string         `json:"auth_type" db:"auth_type"`
	Headers         string         `json:"headers" db:"headers"`
	TimeoutMs       int            `json:"timeout_ms" db:"timeout_ms"`
	RetryPolicy     string         `json:"retry_policy" db:"retry_policy"`
	Version         string         `json:"version" db:"version"`
	OpenAPISpec     string         `json:"openapi_spec" db:"openapi_spec"`
	SoftwareID      sql.NullString `json:"software_id" db:"software_id"`
	Status          string         `json:"status" db:"status"`
	AvgResponseMs   float64        `json:"avg_response_ms" db:"avg_response_ms"`
	AvailabilityPct float64        `json:"availability_pct" db:"availability_pct"`
	ErrorRate       float64        `json:"error_rate" db:"error_rate"`
	CreatedAt       time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at" db:"updated_at"`
}

type APIVersion struct {
	ID        string    `json:"id" db:"id"`
	APIID     string    `json:"api_id" db:"api_id"`
	Version   string    `json:"version" db:"version"`
	Spec      string    `json:"spec" db:"spec"`
	Changelog string    `json:"changelog" db:"changelog"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type CreateAPIRequest struct {
	Name       string `json:"name"`
	BaseURL    string `json:"base_url"`
	Method     string `json:"method"`
	AuthType   string `json:"auth_type"`
	Headers    string `json:"headers"`
	TimeoutMs  int    `json:"timeout_ms"`
	RetryPolicy string `json:"retry_policy"`
	Version    string `json:"version"`
	OpenAPISpec string `json:"openapi_spec"`
	SoftwareID  string `json:"software_id"`
}

type APIImportRequest struct {
	OpenAPISpec string `json:"openapi_spec"`
	Source      string `json:"source"`
}

type APIListParams struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	SoftwareID string `json:"software_id"`
	Search     string `json:"search"`
	Method     string `json:"method"`
}

type APIRepository struct{ db *sqlx.DB }

func NewAPIRepository(db *sqlx.DB) *APIRepository { return &APIRepository{db: db} }

func (r *APIRepository) Create(req CreateAPIRequest) (APIEndpoint, error) {
	api := APIEndpoint{
		ID: generateUUID(), Name: req.Name, BaseURL: req.BaseURL, Method: req.Method,
		AuthType: req.AuthType, Headers: req.Headers, TimeoutMs: req.TimeoutMs,
		RetryPolicy: req.RetryPolicy, Version: req.Version, OpenAPISpec: req.OpenAPISpec,
		Status: "active", CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	if api.TimeoutMs == 0 { api.TimeoutMs = 5000 }
	if api.Method == "" { api.Method = "GET" }

	var softwareID interface{}
	if req.SoftwareID != "" {
		softwareID = req.SoftwareID
	}

	_, err := r.db.NamedExec(`INSERT INTO apis (id, name, base_url, method, auth_type, headers, timeout_ms, retry_policy, version, openapi_spec, software_id, status, created_at, updated_at)
		VALUES (:id, :name, :base_url, :method, :auth_type, :headers, :timeout_ms, :retry_policy, :version, :openapi_spec, :software_id, :status, :created_at, :updated_at)`, map[string]interface{}{
		"id": api.ID, "name": api.Name, "base_url": api.BaseURL, "method": api.Method,
		"auth_type": api.AuthType, "headers": api.Headers, "timeout_ms": api.TimeoutMs,
		"retry_policy": api.RetryPolicy, "version": api.Version, "openapi_spec": api.OpenAPISpec,
		"software_id": softwareID, "status": api.Status, "created_at": api.CreatedAt, "updated_at": api.UpdatedAt,
	})
	return api, err
}

func (r *APIRepository) GetByID(id string) (APIEndpoint, error) {
	var api APIEndpoint
	err := r.db.Get(&api, "SELECT * FROM apis WHERE id = $1", id)
	return api, err
}

func (r *APIRepository) List(params APIListParams) ([]APIEndpoint, int, error) {
	var total int
	query := "SELECT COUNT(*) FROM apis WHERE 1=1"
	dataQuery := "SELECT * FROM apis WHERE 1=1"
	args := []interface{}{}
	argIdx := 1

	if params.SoftwareID != "" {
		query += " AND software_id = $" + strconv.Itoa(argIdx)
		dataQuery += " AND software_id = $" + strconv.Itoa(argIdx)
		args = append(args, params.SoftwareID); argIdx++
	}
	if params.Method != "" {
		query += " AND method = $" + strconv.Itoa(argIdx)
		dataQuery += " AND method = $" + strconv.Itoa(argIdx)
		args = append(args, params.Method); argIdx++
	}
	if params.Search != "" {
		query += " AND (name ILIKE $" + strconv.Itoa(argIdx) + " OR base_url ILIKE $" + strconv.Itoa(argIdx) + ")"
		dataQuery += " AND (name ILIKE $" + strconv.Itoa(argIdx) + " OR base_url ILIKE $" + strconv.Itoa(argIdx) + ")"
		args = append(args, "%"+params.Search+"%"); argIdx++
	}

	r.db.Get(&total, query, args...)

	limit := params.Limit
	if limit <= 0 { limit = 20 }
	offset := (params.Page - 1) * limit
	if offset < 0 { offset = 0 }
	dataQuery += " ORDER BY created_at DESC LIMIT $" + strconv.Itoa(argIdx) + " OFFSET $" + strconv.Itoa(argIdx+1)
	args = append(args, limit, offset)

	var apis []APIEndpoint
	err := r.db.Select(&apis, dataQuery, args...)
	return apis, total, err
}

func (r *APIRepository) Update(id string, req CreateAPIRequest) (APIEndpoint, error) {
	_, err := r.db.Exec(`UPDATE apis SET name=$1, base_url=$2, method=$3, auth_type=$4, headers=$5, timeout_ms=$6, retry_policy=$7, version=$8, openapi_spec=$9, software_id=$10, updated_at=$11 WHERE id=$12`,
		req.Name, req.BaseURL, req.Method, req.AuthType, req.Headers, req.TimeoutMs, req.RetryPolicy, req.Version, req.OpenAPISpec, req.SoftwareID, time.Now(), id)
	if err != nil { return APIEndpoint{}, err }
	return r.GetByID(id)
}

func (r *APIRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM apis WHERE id = $1", id)
	return err
}

func (r *APIRepository) AddVersion(apiID, version, spec, changelog string) (APIVersion, error) {
	v := APIVersion{ID: generateUUID(), APIID: apiID, Version: version, Spec: spec, Changelog: changelog, CreatedAt: time.Now()}
	_, err := r.db.NamedExec(`INSERT INTO api_versions (id, api_id, version, spec, changelog, created_at) VALUES (:id, :api_id, :version, :spec, :changelog, :created_at)`, v)
	return v, err
}

func (r *APIRepository) ListVersions(apiID string) ([]APIVersion, error) {
	var versions []APIVersion
	err := r.db.Select(&versions, "SELECT * FROM api_versions WHERE api_id = $1 ORDER BY created_at DESC", apiID)
	return versions, err
}

// ─── API Handler ──────────────────────────────────────

type APIHandler struct{ repo *APIRepository }

func NewAPIHandler(repo *APIRepository) *APIHandler { return &APIHandler{repo: repo} }

func (h *APIHandler) List(w http.ResponseWriter, r *http.Request) {
	params := APIListParams{
		Page:       parseIntParam(r.URL.Query().Get("page"), 1),
		Limit:      parseIntParam(r.URL.Query().Get("limit"), 20),
		SoftwareID: r.URL.Query().Get("software_id"),
		Search:     r.URL.Query().Get("search"),
		Method:     r.URL.Query().Get("method"),
	}
	apis, total, err := h.repo.List(params)
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 200, map[string]interface{}{"data": apis, "meta": map[string]int{"page": params.Page, "page_size": params.Limit, "total": total}})
}

func (h *APIHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid request body"}); return
	}
	if req.Name == "" || req.BaseURL == "" {
		respond(w, 400, map[string]string{"error": "name and base_url are required"}); return
	}
	api, err := h.repo.Create(req)
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 201, map[string]interface{}{"data": api})
}

func (h *APIHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	api, err := h.repo.GetByID(id)
	if err != nil { respond(w, 404, map[string]string{"error": "api not found"}); return }
	respond(w, 200, map[string]interface{}{"data": api})
}

func (h *APIHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req CreateAPIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid request body"}); return
	}
	api, err := h.repo.Update(id, req)
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 200, map[string]interface{}{"data": api})
}

func (h *APIHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.repo.Delete(id); err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 204, nil)
}

func (h *APIHandler) ImportOpenAPI(w http.ResponseWriter, r *http.Request) {
	var req APIImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid request body"}); return
	}
	if req.OpenAPISpec == "" {
		respond(w, 400, map[string]string{"error": "openapi_spec is required"}); return
	}
	api, err := h.repo.Create(CreateAPIRequest{
		Name: "Imported API", BaseURL: "http://localhost", OpenAPISpec: req.OpenAPISpec,
	})
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 201, map[string]interface{}{"data": api})
}

func (h *APIHandler) ExportOpenAPI(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	api, err := h.repo.GetByID(id)
	if err != nil { respond(w, 404, map[string]string{"error": "api not found"}); return }
	if api.OpenAPISpec == "" {
		respond(w, 404, map[string]string{"error": "no OpenAPI spec available"}); return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(api.OpenAPISpec))
}

func (h *APIHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	versions, err := h.repo.ListVersions(id)
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 200, map[string]interface{}{"data": versions})
}

func (h *APIHandler) AddVersion(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Version   string `json:"version"`
		Spec      string `json:"spec"`
		Changelog string `json:"changelog"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid request body"}); return
	}
	if req.Version == "" { respond(w, 400, map[string]string{"error": "version is required"}); return }
	v, err := h.repo.AddVersion(id, req.Version, req.Spec, req.Changelog)
	if err != nil { respond(w, 500, map[string]string{"error": err.Error()}); return }
	respond(w, 201, map[string]interface{}{"data": v})
}
