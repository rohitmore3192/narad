package guardian

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	g *Guardian
}

func NewHandler(g *Guardian) *Handler { return &Handler{g: g} }

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/guardian", func(r chi.Router) {
		r.Post("/scan", h.Scan)
		r.Get("/scans", h.ListScans)
		r.Get("/scans/{id}", h.GetScan)
		r.Get("/quarantine", h.ListQuarantine)
		r.Post("/quarantine/{id}/restore", h.RestoreFile)
		r.Post("/check-deps", h.CheckDeps)
	})
}

func (h *Handler) Scan(w http.ResponseWriter, r *http.Request) {
	var req struct{ ProjectPath string `json:"project_path"` }
	json.NewDecoder(r.Body).Decode(&req)
	if req.ProjectPath == "" {
		respond(w, 400, map[string]string{"error": "project_path is required"})
		return
	}
	report, findings, err := h.g.ScanProject(req.ProjectPath)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"report": report, "findings": findings})
}

func (h *Handler) ListScans(w http.ResponseWriter, r *http.Request) {
	scans, _ := h.g.GetScans(20)
	respond(w, 200, map[string]interface{}{"data": scans})
}

func (h *Handler) GetScan(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	report, findings, err := h.g.GetScan(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "scan not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"report": report, "findings": findings})
}

func (h *Handler) ListQuarantine(w http.ResponseWriter, r *http.Request) {
	items, _ := h.g.GetQuarantined()
	respond(w, 200, map[string]interface{}{"data": items})
}

func (h *Handler) RestoreFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct{ ApprovedBy string `json:"approved_by"` }
	json.NewDecoder(r.Body).Decode(&req)
	if err := h.g.RestoreFile(id, req.ApprovedBy); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "file restored"})
}

func (h *Handler) CheckDeps(w http.ResponseWriter, r *http.Request) {
	var req struct{ ProjectPath string `json:"project_path"` }
	json.NewDecoder(r.Body).Decode(&req)
	issues, _ := h.g.CheckDependencyVulnerabilities(req.ProjectPath)
	respond(w, 200, map[string]interface{}{"data": issues})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
