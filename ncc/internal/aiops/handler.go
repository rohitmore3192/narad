package aiops

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

type AIHandler struct {
	orch     *Orchestrator
	gov      *Governor
	twin     *DigitalTwin
	kg       *KnowledgeGraph
	scorer   *AIPerformanceScorer
}

func NewAIHandler(orch *Orchestrator, gov *Governor, twin *DigitalTwin, kg *KnowledgeGraph, scorer *AIPerformanceScorer) *AIHandler {
	return &AIHandler{orch: orch, gov: gov, twin: twin, kg: kg, scorer: scorer}
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// ─── Orchestrator ────────────────────────────────

func (h *AIHandler) ExecutiveSummary(w http.ResponseWriter, r *http.Request) {
	summary := h.orch.GenerateExecutiveSummary()
	respond(w, http.StatusOK, map[string]any{"data": summary})
}

func (h *AIHandler) ListAgents(w http.ResponseWriter, r *http.Request) {
	agents := h.orch.GetAgents()
	respond(w, http.StatusOK, map[string]any{"data": agents})
}

func (h *AIHandler) EmitEvent(w http.ResponseWriter, r *http.Request) {
	var event AIEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid event"})
		return
	}
	h.orch.Emit(event)
	respond(w, http.StatusAccepted, map[string]string{"status": "event emitted"})
}

// ─── Governance ──────────────────────────────────

func (h *AIHandler) GetMode(w http.ResponseWriter, r *http.Request) {
	respond(w, http.StatusOK, map[string]any{"data": map[string]string{"mode": string(h.gov.GetMode())}})
}

func (h *AIHandler) SetMode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.gov.SetMode(ApprovalMode(req.Mode))
	respond(w, http.StatusOK, map[string]string{"mode": req.Mode})
}

func (h *AIHandler) ListApprovals(w http.ResponseWriter, r *http.Request) {
	requests := h.gov.ListPendingApprovals()
	respond(w, http.StatusOK, map[string]any{"data": requests})
}

func (h *AIHandler) Approve(w http.ResponseWriter, r *http.Request) {
	var req struct{ ApprovedBy string `json:"approved_by"` }
	json.NewDecoder(r.Body).Decode(&req)
	h.gov.Approve(chi.URLParam(r, "id"), req.ApprovedBy)
	respond(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (h *AIHandler) Deny(w http.ResponseWriter, r *http.Request) {
	h.gov.Deny(chi.URLParam(r, "id"), "operator")
	respond(w, http.StatusOK, map[string]string{"status": "denied"})
}

// ─── Digital Twin ────────────────────────────────

func (h *AIHandler) TwinSnapshot(w http.ResponseWriter, r *http.Request) {
	snap := h.twin.Snapshot()
	respond(w, http.StatusOK, map[string]any{"data": snap})
}

func (h *AIHandler) TwinSimulate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action   string `json:"action"`
		TargetID string `json:"target_id"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	result := h.twin.Simulate(req.Action, req.TargetID)
	log.Info().Str("action", req.Action).Str("target", req.TargetID).Str("risk", result.RiskLevel).Msg("simulation run")
	respond(w, http.StatusOK, map[string]any{"data": result})
}

// ─── Knowledge Graph ─────────────────────────────

func (h *AIHandler) GraphQuery(w http.ResponseWriter, r *http.Request) {
	q := GraphQuery{
		NodeType: r.URL.Query().Get("type"),
		NodeID:   r.URL.Query().Get("id"),
		Depth:    2,
	}
	node := h.kg.Query(q)
	respond(w, http.StatusOK, map[string]any{"data": node})
}

// ─── Performance Score ───────────────────────────

func (h *AIHandler) ScoreServer(w http.ResponseWriter, r *http.Request) {
	score := h.scorer.ScoreServer(chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]any{"data": score})
}

func (h *AIHandler) GlobalScore(w http.ResponseWriter, r *http.Request) {
	score := h.scorer.GlobalScore()
	respond(w, http.StatusOK, map[string]any{"data": score})
}

// ─── Self-Healing ────────────────────────────────

func (h *AIHandler) SelfHeal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		Target string `json:"target"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	event := AIEvent{
		Type:        req.Action,
		Severity:    "high",
		Source:      "api",
		TargetAgent: "self_healing",
		Payload:     req.Target,
	}
	h.orch.Emit(event)
	respond(w, http.StatusAccepted, map[string]string{"status": "self-healing initiated"})
}

// ─── RCA ────────────────────────────────────────

func (h *AIHandler) Investigate(w http.ResponseWriter, r *http.Request) {
	incidentID := chi.URLParam(r, "id")
	event := AIEvent{
		Type: "rca_requested", Severity: "high", Source: "api",
		TargetAgent: "rca_investigator", Payload: incidentID,
	}
	h.orch.Emit(event)
	respond(w, http.StatusAccepted, map[string]string{"status": "RCA investigation started", "incident_id": incidentID})
}

// ─── Maturity Level ──────────────────────────────

func (h *AIHandler) MaturityLevel(w http.ResponseWriter, r *http.Request) {
	level := struct {
		Current int    `json:"current"`
		Label   string `json:"label"`
		Capabilities []string `json:"capabilities"`
	}{
		Current: 3,
		Label:   "Level 3 — Predict",
		Capabilities: []string{
			"Level 1 ✓ Observe — Full infrastructure monitoring",
			"Level 2 ✓ Understand — Event correlation, dependency analysis, RCA",
			"Level 3 ✓ Predict — Failure forecasting, capacity planning",
			"Level 4 ◐ Act — Self-healing with approval policies (partial)",
			"Level 5 ○ Evolve — Continuous learning (planned)",
		},
	}
	respond(w, http.StatusOK, map[string]any{"data": level})
}
