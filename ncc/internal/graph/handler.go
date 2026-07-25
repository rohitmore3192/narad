package graph

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	kg *KnowledgeGraph
}

func NewHandler(kg *KnowledgeGraph) *Handler {
	return &Handler{kg: kg}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/graph", func(r chi.Router) {
		r.Get("/", h.GetGraph)
		r.Get("/entity/{id}", h.GetEntity)
		r.Get("/entity/{id}/dependencies", h.GetDependencies)
		r.Get("/impact/{id}", h.ImpactAnalysis)
		r.Get("/path", h.FindPath)
		r.Get("/query", h.QueryEntities)
		r.Get("/stats", h.Stats)
	})
}

func (h *Handler) GetGraph(w http.ResponseWriter, r *http.Request) {
	graph, err := h.kg.Build()
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": graph})
}

func (h *Handler) GetEntity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	entity, err := h.kg.GetEntity(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "entity not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": entity})
}

func (h *Handler) GetDependencies(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	direction := r.URL.Query().Get("direction")
	if direction == "" {
		direction = "both"
	}
	graph, err := h.kg.GetDependencies(id, direction)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": graph})
}

func (h *Handler) ImpactAnalysis(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	report, err := h.kg.ImpactAnalysis(id)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": report})
}

func (h *Handler) FindPath(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	target := r.URL.Query().Get("target")
	if source == "" || target == "" {
		respond(w, 400, map[string]string{"error": "source and target required"})
		return
	}
	chain, err := h.kg.FindPath(source, target)
	if err != nil {
		respond(w, 404, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": chain})
}

func (h *Handler) QueryEntities(w http.ResponseWriter, r *http.Request) {
	types := strings.Split(r.URL.Query().Get("types"), ",")
	if len(types) == 1 && types[0] == "" {
		types = nil
	}
	nodes, err := h.kg.QueryEntities(types, r.URL.Query().Get("search"))
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": nodes, "count": len(nodes)})
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.kg.Stats()
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": stats})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
