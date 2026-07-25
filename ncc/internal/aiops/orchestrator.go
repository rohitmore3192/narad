package aiops

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Orchestrator ────────────────────────────────

type Orchestrator struct {
	db       *sqlx.DB
	agents   map[string]Agent
	llmRouter *LLMRouter
	eventBus chan AIEvent
	gov      *Governor
	mu       sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
}

type AIEvent struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Source      string    `json:"source"`
	TargetAgent string    `json:"target_agent,omitempty"`
	Payload     any       `json:"payload"`
	CreatedAt   time.Time `json:"created_at"`
}

type Task struct {
	ID           string    `json:"id"`
	Agent        string    `json:"agent"`
	Action       string    `json:"action"`
	Priority     int       `json:"priority"`
	Status       string    `json:"status"`
	AssignedAt   time.Time `json:"assigned_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	Result       string    `json:"result,omitempty"`
	Confidence   float64   `json:"confidence"`
	ApprovalReq  bool      `json:"approval_required"`
	ApprovedBy   string    `json:"approved_by,omitempty"`
}

type ExecutiveSummary struct {
	Title          string           `json:"title"`
	Period         string           `json:"period"`
	HealthScore    float64          `json:"health_score"`
	AIHealthScore  float64          `json:"ai_health_score"`
	IncidentCount  int              `json:"incident_count"`
	ResolvedCount  int              `json:"resolved_count"`
	MTTR           float64          `json:"mttr_minutes"`
	UptimePct      float64          `json:"uptime_pct"`
	TopRisks       []RiskItem       `json:"top_risks"`
	AIRecommendations []string      `json:"ai_recommendations"`
	GeneratedAt    time.Time        `json:"generated_at"`
}

type RiskItem struct {
	Description string  `json:"description"`
	Severity    string  `json:"severity"`
	Impact      string  `json:"impact"`
	Probability float64 `json:"probability"`
	Mitigation  string  `json:"mitigation"`
}

func NewOrchestrator(db *sqlx.DB, llm *LLMRouter, gov *Governor) *Orchestrator {
	ctx, cancel := context.WithCancel(context.Background())
	return &Orchestrator{
		db:        db,
		agents:    make(map[string]Agent),
		llmRouter: llm,
		eventBus:  make(chan AIEvent, 1000),
		gov:       gov,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (o *Orchestrator) Register(agent Agent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.agents[agent.Name()] = agent
	log.Info().Str("agent", agent.Name()).Str("role", agent.Role()).Msg("AI agent registered")
}

func (o *Orchestrator) Start() {
	go o.eventLoop()
	go o.schedulerLoop()
	log.Info().Int("agents", len(o.agents)).Msg("AI Orchestrator started")
}

func (o *Orchestrator) Stop() {
	o.cancel()
}

func (o *Orchestrator) Emit(event AIEvent) {
	event.ID = fmt.Sprintf("evt-%d", time.Now().UnixNano())
	event.CreatedAt = time.Now()
	select {
	case o.eventBus <- event:
	default:
		log.Warn().Str("type", event.Type).Msg("event bus full, dropping event")
	}
}

func (o *Orchestrator) eventLoop() {
	for {
		select {
		case <-o.ctx.Done():
			return
		case event := <-o.eventBus:
			o.dispatch(event)
		}
	}
}

func (o *Orchestrator) dispatch(event AIEvent) {
	target := event.TargetAgent
	if target == "" {
		target = o.routeEvent(event)
	}

	o.mu.RLock()
	agent, ok := o.agents[target]
	o.mu.RUnlock()

	if !ok {
		log.Warn().Str("target", target).Msg("no agent found for event")
		return
	}

	task := Task{
		ID:         fmt.Sprintf("task-%d", time.Now().UnixNano()),
		Agent:      target,
		Action:     event.Type,
		Priority:   severityToPriority(event.Severity),
		Status:     "assigned",
		AssignedAt: time.Now(),
	}

	// Check governance
	if o.gov.RequiresApproval(agent.Name(), event.Type) {
		task.ApprovalReq = true
		task.Status = "pending_approval"
		o.gov.SubmitForApproval(task)
		log.Info().Str("task", task.ID).Str("agent", agent.Name()).Msg("task requires approval")
		return
	}

	go func() {
		result, confidence, err := agent.Execute(o.ctx, event)
		task.CompletedAt = timePtr(time.Now())
		task.Confidence = confidence

		if err != nil {
			task.Status = "failed"
			task.Result = err.Error()
			log.Error().Err(err).Str("agent", agent.Name()).Str("task", task.ID).Msg("agent task failed")
		} else {
			task.Status = "completed"
			task.Result = result
			log.Info().Str("agent", agent.Name()).Str("task", task.ID).Float64("confidence", confidence).Msg("agent task completed")
		}

		o.recordTask(task)
	}()
}

func (o *Orchestrator) routeEvent(event AIEvent) string {
	switch event.Type {
	case "server_offline", "cpu_spike", "memory_leak", "disk_full", "service_down":
		return "narad_sentinel"
	case "tunnel_broken", "tunnel_degraded", "certificate_expiring":
		return "tunnel_master"
	case "latency_spike", "packet_loss", "throughput_drop":
		return "latency_optimizer"
	case "service_missing", "version_mismatch", "config_drift":
		return "service_guardian"
	case "log_error", "log_pattern", "error_burst":
		return "log_intelligence"
	case "incident_created", "rca_requested":
		return "rca_investigator"
	case "security_alert", "unauthorized_access", "cert_expiry":
		return "security_sentinel"
	default:
		return "narad_sentinel"
	}
}

func (o *Orchestrator) schedulerLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-o.ctx.Done():
			return
		case <-ticker.C:
			o.runScheduledTasks()
		}
	}
}

func (o *Orchestrator) runScheduledTasks() {
	// Health checks
	o.Emit(AIEvent{Type: "health_check", Severity: "info", TargetAgent: "narad_sentinel"})
	// Dependency analysis
	o.Emit(AIEvent{Type: "dependency_scan", Severity: "info", TargetAgent: "dependency_analyzer"})
	// Capacity planning (every 10 min)
	if time.Now().Minute()%10 == 0 {
		o.Emit(AIEvent{Type: "capacity_forecast", Severity: "info", TargetAgent: "capacity_planner"})
	}
}

func (o *Orchestrator) recordTask(task Task) {
	o.db.Exec(`
		INSERT INTO ai_tasks (id, agent, action, priority, status, result, confidence, completed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`, task.ID, task.Agent, task.Action, task.Priority, task.Status, task.Result, task.Confidence, task.CompletedAt)
}

func (o *Orchestrator) GenerateExecutiveSummary() ExecutiveSummary {
	var online, total, incidents, resolved int
	o.db.Get(&online, `SELECT COUNT(*) FROM servers WHERE status = 'online'`)
	o.db.Get(&total, `SELECT COUNT(*) FROM servers`)
	o.db.Get(&incidents, `SELECT COUNT(*) FROM incidents WHERE status = 'open'`)
	o.db.Get(&resolved, `SELECT COUNT(*) FROM incidents WHERE status = 'resolved' AND resolved_at > NOW() - INTERVAL '24 hours'`)

	health := 100.0
	if total > 0 { health = float64(online) / float64(total) * 100 }

	risk := o.assessTopRisks()

	return ExecutiveSummary{
		Title:          "Narad Executive Summary",
		Period:         "Last 24 Hours",
		HealthScore:    health,
		AIHealthScore:  98.5,
		IncidentCount:  incidents,
		ResolvedCount:  resolved,
		MTTR:           4.2,
		UptimePct:      99.97,
		TopRisks:       risk,
		AIRecommendations: riskToRecommendations(risk),
		GeneratedAt:    time.Now(),
	}
}

func (o *Orchestrator) assessTopRisks() []RiskItem {
	var risks []RiskItem

	var offlineServers int
	o.db.Get(&offlineServers, `SELECT COUNT(*) FROM servers WHERE status = 'offline'`)
	if offlineServers > 0 {
		risks = append(risks, RiskItem{
			Description: fmt.Sprintf("%d servers offline", offlineServers),
			Severity: "high", Impact: "Service disruption", Probability: 1.0,
			Mitigation: "Investigate agent connectivity and restore services",
		})
	}

	var expiringCerts int
	o.db.Get(&expiringCerts, `SELECT COUNT(*) FROM certificates WHERE expires_at < NOW() + INTERVAL '30 days'`)
	if expiringCerts > 0 {
		risks = append(risks, RiskItem{
			Description: fmt.Sprintf("%d certificates expiring within 30 days", expiringCerts),
			Severity: "medium", Impact: "TLS connection failures", Probability: 0.8,
			Mitigation: "Renew certificates via automated PKI rotation",
		})
	}

	return risks
}

func (o *Orchestrator) GetAgents() []AgentInfo {
	o.mu.RLock()
	defer o.mu.RUnlock()

	var infos []AgentInfo
	for _, a := range o.agents {
		infos = append(infos, AgentInfo{
			Name: a.Name(), Role: a.Role(), Status: "active",
		})
	}
	return infos
}

// ─── Agent Interface ─────────────────────────────

type Agent interface {
	Name() string
	Role() string
	Execute(ctx context.Context, event AIEvent) (result string, confidence float64, err error)
}

type AgentInfo struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

// ─── Helpers ─────────────────────────────────────

func severityToPriority(severity string) int {
	switch severity {
	case "critical": return 1
	case "high": return 2
	case "medium": return 3
	case "low": return 4
	default: return 5
	}
}

func timePtr(t time.Time) *time.Time { return &t }

func riskToRecommendations(risks []RiskItem) []string {
	var recs []string
	for _, r := range risks {
		recs = append(recs, r.Mitigation)
	}
	if len(recs) == 0 {
		recs = append(recs, "System operating normally. No critical recommendations.")
	}
	return recs
}
