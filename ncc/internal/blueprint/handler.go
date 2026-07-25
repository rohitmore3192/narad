package blueprint

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	engine *WorkflowEngine
}

func NewHandler(engine *WorkflowEngine) *Handler {
	return &Handler{engine: engine}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/blueprints", func(r chi.Router) {
		r.Get("/templates", h.ListTemplates)
		r.Get("/templates/{id}", h.GetTemplate)
		r.Post("/execute", h.Execute)
		r.Get("/instances", h.ListInstances)
		r.Get("/instances/{id}", h.GetInstance)
		r.Get("/instances/{id}/progress", h.GetProgress)
	})
}

func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	templates, err := h.engine.ListTemplates(category)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": templates, "count": len(templates)})
}

func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tmpl, err := h.engine.GetTemplate(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "template not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": tmpl})
}

func (h *Handler) Execute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TemplateID   string `json:"template_id"`
		InstanceName string `json:"instance_name"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.TemplateID == "" || req.InstanceName == "" {
		respond(w, 400, map[string]string{"error": "template_id and instance_name required"})
		return
	}

	inst, err := h.engine.Execute(req.TemplateID, req.InstanceName)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 202, map[string]interface{}{"data": inst, "message": "blueprint execution started"})
}

func (h *Handler) ListInstances(w http.ResponseWriter, r *http.Request) {
	instances, err := h.engine.ListInstances(30)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": instances, "count": len(instances)})
}

func (h *Handler) GetInstance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	inst, err := h.engine.GetInstance(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "instance not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": inst})
}

func (h *Handler) GetProgress(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	progress, err := h.engine.GetInstanceProgress(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "instance not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": progress})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
