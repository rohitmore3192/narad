package scheduler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	sched *Scheduler
}

func NewHandler(sched *Scheduler) *Handler {
	return &Handler{sched: sched}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/scheduler", func(r chi.Router) {
		r.Post("/jobs", h.SubmitJob)
		r.Get("/jobs", h.ListJobs)
		r.Get("/jobs/{id}", h.GetJob)
		r.Post("/jobs/{id}/cancel", h.CancelJob)
		r.Get("/queue", h.QueueStatus)
		r.Post("/pause", h.Pause)
		r.Post("/resume", h.Resume)
	})
}

func (h *Handler) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type           string          `json:"type"`
		EntityType     string          `json:"entity_type"`
		EntityID       string          `json:"entity_id"`
		ServerID       string          `json:"server_id"`
		Payload        json.RawMessage `json:"payload"`
		TriggeredBy    string          `json:"triggered_by"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if req.TriggeredBy == "" {
		req.TriggeredBy = "api"
	}

	job, err := h.sched.Submit(r.Context(), JobType(req.Type), req.EntityType, req.EntityID, req.ServerID, req.Payload, req.TriggeredBy)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 201, map[string]interface{}{"data": job})
}

func (h *Handler) ListJobs(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	jobs, err := h.sched.ListJobs(status, limit, offset)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": jobs, "count": len(jobs)})
}

func (h *Handler) GetJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	job, err := h.sched.GetJob(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "job not found"})
		return
	}
	respond(w, 200, map[string]interface{}{"data": job})
}

func (h *Handler) CancelJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.sched.Cancel(id); err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]string{"message": "job cancelled"})
}

func (h *Handler) QueueStatus(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, map[string]interface{}{
		"queue_length": h.sched.QueueLength(),
	})
}

func (h *Handler) Pause(w http.ResponseWriter, r *http.Request) {
	h.sched.Pause()
	respond(w, 200, map[string]string{"message": "scheduler paused"})
}

func (h *Handler) Resume(w http.ResponseWriter, r *http.Request) {
	h.sched.Resume()
	respond(w, 200, map[string]string{"message": "scheduler resumed"})
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
