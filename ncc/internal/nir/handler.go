package nir

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

type Handler struct {
	reg *Registry
}

func NewHandler(reg *Registry) *Handler {
	return &Handler{reg: reg}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/nir", func(r chi.Router) {
		r.Post("/register", h.Register)
		r.Get("/{entityID}", h.Get)
		r.Put("/{entityID}", h.Update)
		r.Delete("/{entityID}", h.Delete)
		r.Get("/query", h.Query)
		r.Put("/{entityID}/state", h.SetState)
		r.Put("/{entityID}/health", h.SetHealth)
		r.Get("/{entityID}/dependencies", h.GetDependencies)
		r.Post("/dependencies", h.AddDependency)
		r.Delete("/dependencies/{depID}", h.RemoveDependency)
		r.Get("/{entityID}/resources", h.GetResources)
		r.Post("/{entityID}/resources", h.AllocateResource)
		r.Delete("/resources/{resID}", h.ReleaseResource)
		r.Get("/{entityID}/children", h.GetChildren)
		r.Get("/impact/{entityID}", h.Impact)
		r.Get("/{entityID}/transitions", h.GetTransitions)
		r.Get("/{entityID}/versions", h.GetVersions)
		r.Post("/{entityID}/rollback", h.Rollback)
		r.Get("/summary", h.Summary)
		r.Post("/batch", h.Batch)
	})
}

// ─── Handlers ──────────────────────────────────────

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type     string          `json:"type"`
		Name     string          `json:"name"`
		Metadata json.RawMessage `json:"metadata"`
		Labels   json.RawMessage `json:"labels"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": "invalid body: " + err.Error()})
		return
	}
	if req.Type == "" || req.Name == "" {
		respond(w, 400, map[string]string{"error": "type and name are required"})
		return
	}

	e, err := h.reg.Register(req.Type, req.Name, req.Metadata, req.Labels)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, map[string]interface{}{"data": e})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	e, err := h.reg.Get(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": e})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	var req struct {
		Name     *string         `json:"name"`
		Metadata json.RawMessage `json:"metadata"`
		Labels   json.RawMessage `json:"labels"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	e, err := h.reg.Update(id, req.Name, req.Metadata, req.Labels)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": e})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	if err := h.reg.Delete(id); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "entity archived"})
}

func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := QueryFilter{
		Type:   q.Get("type"),
		State:  q.Get("state"),
		Health: q.Get("health"),
		Parent: q.Get("parent"),
		Search: q.Get("search"),
		Limit:  parseInt(q.Get("limit"), 100),
		Offset: parseInt(q.Get("offset"), 0),
	}

	entities, err := h.reg.Query(f)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": entities, "count": len(entities)})
}

func (h *Handler) SetState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	var req struct {
		State       string `json:"state"`
		TriggeredBy string `json:"triggered_by"`
		Reason      string `json:"reason"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.TriggeredBy == "" {
		req.TriggeredBy = "api"
	}

	if err := h.reg.SetState(id, req.State, req.TriggeredBy, req.Reason); err != nil {
		code := 500
		if err.Error()[:7] == "invalid" {
			code = 400
		}
		respond(w, code, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "state updated", "state": req.State})
}

func (h *Handler) SetHealth(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	var req struct {
		Health string `json:"health"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.reg.SetHealth(id, req.Health); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "health updated"})
}

func (h *Handler) GetDependencies(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	up, down, err := h.reg.GetDependencies(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"upstream": up, "downstream": down})
}

func (h *Handler) AddDependency(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SourceID   string `json:"source_id"`
		TargetID   string `json:"target_id"`
		Type       string `json:"type"`
		IsCritical bool   `json:"is_critical"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	d, err := h.reg.AddDependency(req.SourceID, req.TargetID, req.Type, req.IsCritical)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, map[string]interface{}{"data": d})
}

func (h *Handler) RemoveDependency(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "depID"), 10, 64)
	if err := h.reg.RemoveDependency(id); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "dependency removed"})
}

func (h *Handler) GetResources(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	resources, err := h.reg.GetResources(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": resources})
}

func (h *Handler) AllocateResource(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	var req struct {
		Type  string  `json:"type"`
		Value float64 `json:"value"`
		Unit  string  `json:"unit"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	res, err := h.reg.AllocateResource(id, req.Type, req.Value, req.Unit)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, map[string]interface{}{"data": res})
}

func (h *Handler) ReleaseResource(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "resID"), 10, 64)
	if err := h.reg.ReleaseResource(id); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "resource released"})
}

func (h *Handler) GetChildren(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	children, err := h.reg.GetChildren(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": children})
}

func (h *Handler) Impact(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	impact, err := h.reg.Impact(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": impact})
}

func (h *Handler) GetTransitions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	transitions, err := h.reg.GetTransitions(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": transitions})
}

func (h *Handler) GetVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	versions, err := h.reg.GetVersions(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": versions})
}

func (h *Handler) Rollback(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "entityID")
	var req struct {
		Version int `json:"version"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	e, err := h.reg.Rollback(id, req.Version)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": e})
}

func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.reg.Summary()
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": summary})
}

func (h *Handler) Batch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Operations []BatchOp `json:"operations"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	results, err := h.reg.Batch(req.Operations)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": results})
}

// ─── Helpers ───────────────────────────────────────

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func parseInt(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

// For compatibility with chi router logging
var _ = log.Logger
