package automation

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	engine *Engine
}

func NewHandler(engine *Engine) *Handler {
	return &Handler{engine: engine}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/automation", func(r chi.Router) {
		r.Get("/rules", h.ListRules)
		r.Get("/rules/{id}", h.GetRule)
		r.Post("/rules/{id}/toggle", h.ToggleRule)
		r.Get("/events", h.ListEvents)
	})
}

func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.engine.GetRules()
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": rules, "count": len(rules)})
}

func (h *Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rule, err := h.engine.GetRule(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "rule not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": rule})
}

func (h *Handler) ToggleRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.engine.ToggleRule(id); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "rule toggled"})
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.engine.GetEvents(50)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": events, "count": len(events)})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
