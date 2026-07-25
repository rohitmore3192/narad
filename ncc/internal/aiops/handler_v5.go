package aiops

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type AIHandlerV5 struct {
	gateway *AIGateway
	upgrader websocket.Upgrader
}

func NewAIHandlerV5(gateway *AIGateway) *AIHandlerV5 {
	return &AIHandlerV5{
		gateway:  gateway,
		upgrader: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
	}
}

func (h *AIHandlerV5) RegisterRoutes(r chi.Router) {
	r.Route("/api/v2/ai", func(r chi.Router) {
		r.Post("/chat", h.Chat)
		r.Get("/chat/ws", h.ChatWebSocket)
		r.Post("/analyze", h.Analyze)
		r.Get("/insights", h.Insights)
		r.Get("/agents", h.ListAgents)
		r.Get("/sessions", h.ListSessions)
		r.Get("/sessions/{id}", h.GetSession)
		r.Delete("/sessions/{id}", h.DeleteSession)
		r.Get("/approvals", h.ListApprovals)
		r.Post("/approvals/{id}/resolve", h.ResolveApproval)
	})
}

func (h *AIHandlerV5) Chat(w http.ResponseWriter, r *http.Request) {
	var query AIQuery
	if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
		respond(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if query.Query == "" {
		respond(w, 400, map[string]string{"error": "query is required"})
		return
	}

	// Check if streaming is requested
	if r.URL.Query().Get("stream") == "true" {
		h.handleStreamingChat(w, r, query)
		return
	}

	resp, err := h.gateway.Chat(r.Context(), query)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": resp})
}

func (h *AIHandlerV5) handleStreamingChat(w http.ResponseWriter, r *http.Request, query AIQuery) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		respond(w, 500, map[string]string{"error": "streaming not supported"})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	chunks := make(chan AIStreamChunk, 100)
	go h.gateway.ChatStream(r.Context(), query, chunks)

	for chunk := range chunks {
		data, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
}

func (h *AIHandlerV5) ChatWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Error().Err(err).Msg("ws upgrade failed")
		return
	}
	defer conn.Close()

	for {
		var query AIQuery
		if err := conn.ReadJSON(&query); err != nil {
			break
		}

		chunks := make(chan AIStreamChunk, 100)
		go h.gateway.ChatStream(r.Context(), query, chunks)

		for chunk := range chunks {
			conn.WriteJSON(chunk)
		}
	}
}

func (h *AIHandlerV5) Analyze(w http.ResponseWriter, r *http.Request) {
	var query AIQuery
	json.NewDecoder(r.Body).Decode(&query)

	resp, err := h.gateway.Chat(r.Context(), query)
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": resp})
}

func (h *AIHandlerV5) Insights(w http.ResponseWriter, r *http.Request) {
	insights, err := h.gateway.GetInsights(r.Context())
	if err != nil {
		respond(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respond(w, 200, map[string]interface{}{"data": insights})
}

func (h *AIHandlerV5) ListAgents(w http.ResponseWriter, r *http.Request) {
	agents := h.gateway.GetAgents()
	respond(w, 200, map[string]interface{}{"data": agents, "count": len(agents)})
}

func (h *AIHandlerV5) ListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, _ := h.gateway.Memory().ListSessions(30)
	respond(w, 200, map[string]interface{}{"data": sessions})
}

func (h *AIHandlerV5) GetSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	session, err := h.gateway.Memory().GetSession(id)
	if err != nil {
		respond(w, 404, map[string]string{"error": "session not found"})
		return
	}
	messages, _ := h.gateway.Memory().GetConversation(id, 50)
	respond(w, 200, map[string]interface{}{"session": session, "messages": messages})
}

func (h *AIHandlerV5) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	h.gateway.Memory().DeleteSession(id)
	respond(w, 200, map[string]string{"message": "session deleted"})
}

func (h *AIHandlerV5) ListApprovals(w http.ResponseWriter, r *http.Request) {
	approvals, _ := h.gateway.Safety().GetPendingApprovals()
	respond(w, 200, map[string]interface{}{"data": approvals})
}

func (h *AIHandlerV5) ResolveApproval(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	h.gateway.Safety().ResolveApproval(id, req.Status, req.Reason)
	respond(w, 200, map[string]string{"message": "approval " + req.Status})
}

var _ = strings.TrimSpace
