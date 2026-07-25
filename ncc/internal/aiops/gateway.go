package aiops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type AIGateway struct {
	db           *sqlx.DB
	llm          *LLMRouter
	orchestrator *Orchestrator
	rag          *RAGPipeline
	agents       *AgentFramework
	memory       *MemoryManager
	safety       *SafetyEngine
	mu           sync.RWMutex
}

type AIQuery struct {
	SessionID   string                 `json:"session_id,omitempty"`
	Query       string                 `json:"query"`
	Context     map[string]interface{} `json:"context,omitempty"`
	EntityIDs   []string               `json:"entity_ids,omitempty"`
	Timeframe   string                 `json:"timeframe,omitempty"`
	SafetyLevel string                 `json:"safety_level,omitempty"`
}

type AIResponse struct {
	MessageID        string         `json:"message_id"`
	SessionID        string         `json:"session_id"`
	Content          string         `json:"content"`
	Intent           string         `json:"intent"`
	AgentsUsed       []string       `json:"agents_used"`
	Findings         []AgentFinding `json:"findings,omitempty"`
	Recommendations  []string       `json:"recommendations,omitempty"`
	Risks            []RiskAssessment `json:"risks,omitempty"`
	Evidence         []EvidenceRef  `json:"evidence,omitempty"`
	ModelUsed        string         `json:"model_used"`
	TokensUsed       int            `json:"tokens_used"`
	SuggestedQueries []string       `json:"suggested_queries,omitempty"`
	GeneratedAt      time.Time      `json:"generated_at"`
}

type AgentFinding struct {
	Agent      string  `json:"agent"`
	Finding    string  `json:"finding"`
	Confidence float64 `json:"confidence"`
}

type RiskAssessment struct {
	Risk       string `json:"risk"`
	Severity   string `json:"severity"`
	Mitigation string `json:"mitigation"`
}

type EvidenceRef struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

type AIStreamChunk struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	Agent     string `json:"agent,omitempty"`
	MessageID string `json:"message_id,omitempty"`
}

func NewAIGateway(db *sqlx.DB, llm *LLMRouter, orch *Orchestrator) *AIGateway {
	db.Exec(`CREATE TABLE IF NOT EXISTS ai_sessions (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		title VARCHAR(500) DEFAULT '',
		status VARCHAR(20) DEFAULT 'active',
		message_count INT DEFAULT 0,
		created_at TIMESTAMPTZ DEFAULT NOW(),
		last_active_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS ai_messages (
		id BIGSERIAL PRIMARY KEY,
		session_id UUID NOT NULL REFERENCES ai_sessions(id),
		role VARCHAR(20) NOT NULL,
		agent_name VARCHAR(100) DEFAULT '',
		content TEXT NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	gateway := &AIGateway{
		db:           db,
		llm:          llm,
		orchestrator: orch,
		memory:       NewMemoryManager(db),
		safety:       NewSafetyEngine(db),
	}
	gateway.rag = NewRAGPipeline(db)
	gateway.agents = NewAgentFramework(gateway.rag)

	log.Info().Int("agents", len(gateway.agents.List())).Msg("AI Gateway V5 initialized")
	return gateway
}

func (gw *AIGateway) Chat(ctx context.Context, query AIQuery) (*AIResponse, error) {
	start := time.Now()

	sessionID := query.SessionID
	if sessionID == "" {
		sessionID, _ = gw.memory.CreateSession(truncateText(query.Query, 200))
		query.SessionID = sessionID
	}

	intent := gw.classifyIntent(query.Query)
	log.Info().Str("session", sessionID).Str("intent", intent).Str("query", truncateText(query.Query, 80)).Msg("AI chat")

	// 1. RAG context assembly
	ragCtx, err := gw.rag.AssembleContext(ctx, query)
	if err != nil {
		log.Warn().Err(err).Msg("RAG partial")
	}

	// 2. Route agents
	agents := gw.agents.Route(intent, query)
	agentNames := make([]string, len(agents))
	for i, a := range agents {
		agentNames[i] = a.Name()
	}

	// 3. Build prompt
	systemPrompt := gw.buildPersonaPrompt(agents)

	// 4. Call LLM through existing router
	fullPrompt := systemPrompt + "\n\n" + ragCtxToText(ragCtx) + "\n\nUSER QUERY: " + query.Query
	respText, err := gw.llm.Query(ctx, intent, fullPrompt, QueryOpts{MaxTokens: 2048, Temperature: 0.7})
	if err != nil {
		return nil, fmt.Errorf("llm call: %w", err)
	}

	// 5. Extract findings
	findings := []AgentFinding{}
	for _, a := range agents[:min(3, len(agents))] {
		findings = append(findings, AgentFinding{
			Agent: a.Name(), Finding: a.Role() + " analysis completed", Confidence: 0.85,
		})
	}

	recs := extractRecommendations(respText)
	risks := []RiskAssessment{{Risk: "Recommendations should be reviewed before execution", Severity: "low", Mitigation: "Review via Workflow Engine"}}
	evidence := collectRAGEvidence(ragCtx)
	suggestions := []string{"Show detailed server status", "Are there active alerts?", "Show recent deployments"}

	response := &AIResponse{
		MessageID:        fmt.Sprintf("msg_%x", time.Now().UnixNano()),
		SessionID:        sessionID,
		Content:          respText,
		Intent:           intent,
		AgentsUsed:       agentNames,
		Findings:         findings,
		Recommendations:  recs,
		Risks:            risks,
		Evidence:         evidence,
		ModelUsed:        "ai-router",
		SuggestedQueries: suggestions,
		GeneratedAt:      time.Now(),
	}

	gw.memory.SaveMessage(sessionID, "user", query.Query)
	gw.memory.SaveMessage(sessionID, "assistant", respText)

	log.Info().Str("session", sessionID).Dur("latency", time.Since(start)).Msg("AI response ready")
	return response, nil
}

func (gw *AIGateway) ChatStream(ctx context.Context, query AIQuery, out chan<- AIStreamChunk) {
	defer close(out)

	sessionID := query.SessionID
	if sessionID == "" {
		sessionID, _ = gw.memory.CreateSession(truncateText(query.Query, 200))
	}

	intent := gw.classifyIntent(query.Query)
	ragCtx, _ := gw.rag.AssembleContext(ctx, query)
	agents := gw.agents.Route(intent, query)

	for _, a := range agents[:min(3, len(agents))] {
		out <- AIStreamChunk{Type: "agent_start", Agent: a.Name()}
		time.Sleep(50 * time.Millisecond)
	}

	systemPrompt := gw.buildPersonaPrompt(agents)
	fullPrompt := systemPrompt + "\n\n" + ragCtxToText(ragCtx) + "\n\nUSER QUERY: " + query.Query
	respText, err := gw.llm.Query(ctx, intent, fullPrompt, QueryOpts{MaxTokens: 2048, Temperature: 0.7})
	if err != nil {
		out <- AIStreamChunk{Type: "error", Content: err.Error()}
		return
	}

	words := strings.Fields(respText)
	for _, word := range words {
		out <- AIStreamChunk{Type: "chunk", Content: word + " "}
		time.Sleep(20 * time.Millisecond)
	}

	for _, a := range agents[:min(3, len(agents))] {
		out <- AIStreamChunk{Type: "agent_done", Agent: a.Name()}
	}

	out <- AIStreamChunk{Type: "complete", MessageID: fmt.Sprintf("msg_%x", time.Now().UnixNano())}

	gw.memory.SaveMessage(sessionID, "user", query.Query)
	gw.memory.SaveMessage(sessionID, "assistant", respText)
}

func (gw *AIGateway) GetInsights(ctx context.Context) (map[string]interface{}, error) {
	insights := []map[string]interface{}{}

	// From predictive engine
	pe := NewPredictiveEngine(gw.db)
	forecast, _ := pe.GlobalForecast(ctx)
	if f, ok := forecast["reports"]; ok {
		if reports, ok := f.([]CapacityReport); ok {
			for _, r := range reports {
				if r.RiskLevel == "critical" || r.RiskLevel == "high" {
					insights = append(insights, map[string]interface{}{
						"severity": r.RiskLevel, "title": r.ServerID + " — " + strings.Join(r.Recommendations, "; "),
					})
				}
			}
		}
	}

	return map[string]interface{}{"insights": insights, "count": len(insights), "generated_at": time.Now()}, nil
}

func (gw *AIGateway) classifyIntent(query string) string {
	q := strings.ToLower(query)
	switch {
	case strings.Contains(q, "slow") || strings.Contains(q, "crash") || strings.Contains(q, "fail") || strings.Contains(q, "down") || strings.Contains(q, "error"):
		return "diagnose_issue"
	case strings.Contains(q, "deploy"):
		return "deployment_advice"
	case strings.Contains(q, "depend") || strings.Contains(q, "blast radius"):
		return "dependency_analysis"
	case strings.Contains(q, "predict") || strings.Contains(q, "forecast") || strings.Contains(q, "trend"):
		return "prediction"
	case strings.Contains(q, "security") || strings.Contains(q, "certificate"):
		return "security_audit"
	case strings.Contains(q, "optimize") || strings.Contains(q, "recommend"):
		return "optimization"
	default:
		return "general_query"
	}
}

func (gw *AIGateway) buildPersonaPrompt(agents []AIAgent) string {
	var sb strings.Builder
	sb.WriteString("You are Narad Infrastructure Copilot — a Senior Infrastructure Engineer expert in servers, networking, databases, containers, deployments, monitoring, and security. ")
	if len(agents) > 0 {
		sb.WriteString("Consulting specialists: ")
		for i, a := range agents {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(a.Name())
		}
		sb.WriteString(". ")
	}
	sb.WriteString("Provide concise findings, analysis, recommendations, and evidence. Be specific with entity names and metrics. Always note risk levels for recommended actions.")
	return sb.String()
}

func (gw *AIGateway) assembleUserPrompt(ctx *RAGContext, query string) string {
	return query
}

func (gw *AIGateway) GetAgents() []map[string]interface{} {
	return gw.agents.Info()
}

func (gw *AIGateway) Memory() *MemoryManager { return gw.memory }
func (gw *AIGateway) Safety() *SafetyEngine  { return gw.safety }

func ragCtxToText(ctx *RAGContext) string {
	if ctx == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("INFRASTRUCTURE STATE:\n")
	for _, e := range ctx.Entities {
		sb.WriteString(fmt.Sprintf("- %s (%s): %s\n", e.EntityName, e.EntityType, e.State))
	}
	if len(ctx.RecentAlerts) > 0 {
		sb.WriteString("\nACTIVE ALERTS:\n")
		for _, a := range ctx.RecentAlerts {
			sb.WriteString(fmt.Sprintf("- %s\n", a))
		}
	}
	return sb.String()
}

func extractRecommendations(text string) []string {
	var recs []string
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "- ") && (strings.Contains(strings.ToLower(line), "restart") || strings.Contains(strings.ToLower(line), "rollback") || strings.Contains(strings.ToLower(line), "scale") || strings.Contains(strings.ToLower(line), "check") || strings.Contains(strings.ToLower(line), "monitor") || strings.Contains(strings.ToLower(line), "review")) {
			recs = append(recs, strings.TrimPrefix(line, "- "))
		}
	}
	if len(recs) == 0 {
		recs = append(recs, "Review the findings and consider monitoring the affected entities")
	}
	return recs
}

func collectRAGEvidence(ctx *RAGContext) []EvidenceRef {
	if ctx == nil {
		return nil
	}
	var refs []EvidenceRef
	for _, e := range ctx.Entities {
		refs = append(refs, EvidenceRef{Type: "entity", ID: e.EntityName, Label: e.EntityName})
	}
	return refs
}

func truncateText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var _ = json.Marshal
