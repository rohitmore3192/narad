package aiops

import (
	"fmt"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── AI Governance ───────────────────────────────

type ApprovalMode string

const (
	ModeAdvisory    ApprovalMode = "advisory"
	ModeApprovalReq ApprovalMode = "approval_required"
	ModeAutonomous  ApprovalMode = "autonomous"
)

type Governor struct {
	db       *sqlx.DB
	mode     ApprovalMode
	policies []ApprovalPolicy
	mu       sync.RWMutex
}

type ApprovalPolicy struct {
	AgentName   string       `json:"agent_name"`
	ActionType  string       `json:"action_type"`
	Mode        ApprovalMode `json:"mode"`
	MaxAutoCount int         `json:"max_auto_count"`
	AutoCount   int          `json:"auto_count"`
}

type ApprovalRequest struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	Agent     string    `json:"agent"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	Risk      string    `json:"risk"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func NewGovernor(db *sqlx.DB) *Governor {
	return &Governor{
		db:   db,
		mode: ModeApprovalReq,
		policies: []ApprovalPolicy{
			{AgentName: "narad_sentinel", ActionType: "health_check", Mode: ModeAutonomous, MaxAutoCount: -1},
			{AgentName: "narad_sentinel", ActionType: "server_offline", Mode: ModeApprovalReq, MaxAutoCount: 5},
			{AgentName: "narad_sentinel", ActionType: "service_down", Mode: ModeApprovalReq, MaxAutoCount: 3},
			{AgentName: "tunnel_master", ActionType: "tunnel_broken", Mode: ModeAutonomous, MaxAutoCount: -1},
			{AgentName: "self_healing", ActionType: "restart_service", Mode: ModeApprovalReq, MaxAutoCount: 5},
			{AgentName: "self_healing", ActionType: "rotate_certificates", Mode: ModeAutonomous, MaxAutoCount: -1},
			{AgentName: "self_healing", ActionType: "execute_runbook", Mode: ModeApprovalReq, MaxAutoCount: 2},
		},
	}
}

func (g *Governor) RequiresApproval(agent, action string) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	for _, p := range g.policies {
		if p.AgentName == agent && p.ActionType == action {
			if p.Mode == ModeAutonomous && (p.MaxAutoCount == -1 || p.AutoCount < p.MaxAutoCount) {
				return false
			}
			return p.Mode == ModeApprovalReq
		}
	}
	return g.mode == ModeApprovalReq
}

func (g *Governor) SubmitForApproval(task Task) {
	req := ApprovalRequest{
		ID:     fmt.Sprintf("apr-%d", time.Now().UnixNano()),
		TaskID: task.ID,
		Agent:  task.Agent,
		Action: task.Action,
		Reason: fmt.Sprintf("Agent %s requested %s action", task.Agent, task.Action),
		Risk:   "medium",
		Status: "pending",
	}

	g.db.Exec(`
		INSERT INTO approval_requests (id, task_id, agent, action, reason, risk, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, req.ID, req.TaskID, req.Agent, req.Action, req.Reason, req.Risk, req.Status)

	log.Info().Str("request", req.ID).Str("agent", req.Agent).Msg("approval required")
}

func (g *Governor) GetMode() ApprovalMode { return g.mode }

func (g *Governor) SetMode(mode ApprovalMode) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.mode = mode
	log.Info().Str("mode", string(mode)).Msg("AI governance mode changed")
}

func (g *Governor) ListPendingApprovals() []ApprovalRequest {
	var requests []ApprovalRequest
	g.db.Select(&requests, `SELECT * FROM approval_requests WHERE status = 'pending' ORDER BY created_at DESC`)
	return requests
}

func (g *Governor) Approve(requestID, approvedBy string) error {
	_, err := g.db.Exec(`
		UPDATE approval_requests SET status='approved', task_id = (SELECT task_id FROM approval_requests WHERE id = $1)
		WHERE id = $1
	`, requestID)
	log.Info().Str("request", requestID).Str("by", approvedBy).Msg("AI action approved")
	return err
}

func (g *Governor) Deny(requestID, deniedBy string) error {
	_, err := g.db.Exec(`UPDATE approval_requests SET status='denied' WHERE id = $1`, requestID)
	log.Info().Str("request", requestID).Str("by", deniedBy).Msg("AI action denied")
	return err
}

// ─── Digital Twin ────────────────────────────────

type DigitalTwin struct {
	db  *sqlx.DB
}

func NewDigitalTwin(db *sqlx.DB) *DigitalTwin {
	return &DigitalTwin{db: db}
}

type TwinSnapshot struct {
	Servers     []TwinServer    `json:"servers"`
	Services    []TwinService   `json:"services"`
	Connections []TwinConn      `json:"connections"`
	Tunnels     []TwinTunnel    `json:"tunnels"`
	SnapshotAt  time.Time       `json:"snapshot_at"`
}

type TwinServer struct {
	ID     string `db:"id" json:"id"`
	Name   string `db:"name" json:"name"`
	Status string `db:"status" json:"status"`
	CPU    *int   `db:"cpu_cores" json:"cpu_cores"`
	RAM    *int   `db:"ram_gb" json:"ram_gb"`
}

type TwinService struct {
	ID   string `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Type string `db:"type" json:"type"`
}

type TwinConn struct {
	ID       string  `db:"id" json:"id"`
	Protocol string  `db:"protocol" json:"protocol"`
	Status   string  `db:"status" json:"status"`
	Latency  *float64 `db:"latency_ms" json:"latency_ms"`
}

type TwinTunnel struct {
	ID     string `db:"id" json:"id"`
	Status string `db:"status" json:"status"`
}

type SimulationResult struct {
	Action      string   `json:"action"`
	ImpactScore float64  `json:"impact_score"`
	Affected    []string `json:"affected_services"`
	RiskLevel   string   `json:"risk_level"`
	Downtime    string   `json:"estimated_downtime"`
	Rollback    string   `json:"rollback_strategy"`
}

func (dt *DigitalTwin) Snapshot() TwinSnapshot {
	var servers []TwinServer
	var services []TwinService
	var connections []TwinConn
	var tunnels []TwinTunnel

	dt.db.Select(&servers, `SELECT id, name, status, cpu_cores, ram_gb FROM servers`)
	dt.db.Select(&services, `SELECT id, name, type FROM services`)
	dt.db.Select(&connections, `SELECT id, protocol, status, latency_ms FROM connections`)
	dt.db.Select(&tunnels, `SELECT id, status FROM tunnels`)

	return TwinSnapshot{
		Servers: servers, Services: services,
		Connections: connections, Tunnels: tunnels,
		SnapshotAt: time.Now(),
	}
}

func (dt *DigitalTwin) Simulate(action string, targetID string) SimulationResult {
	switch action {
	case "restart_server":
		var depCount int
		dt.db.Get(&depCount, `SELECT COUNT(*) FROM software WHERE server_id = $1`, targetID)
		affected := []string{}
		dt.db.Select(&affected, `SELECT name FROM software WHERE server_id = $1`, targetID)

		return SimulationResult{
			Action: "restart_server", ImpactScore: 0.65,
			Affected: affected, RiskLevel: "medium",
			Downtime: "~30 seconds", Rollback: "N/A (restart)",
		}
	case "stop_service":
		var consumers int
		dt.db.Get(&consumers, `SELECT COUNT(*) FROM software_dependencies WHERE depends_on_id = $1`, targetID)
		risk := "low"
		if consumers > 3 { risk = "high" }
		return SimulationResult{
			Action: "stop_service", ImpactScore: float64(consumers) / 10.0,
			Affected: []string{fmt.Sprintf("%d dependent services", consumers)},
			RiskLevel: risk, Downtime: "~10 seconds", Rollback: "restart service",
		}
	case "deploy_change":
		return SimulationResult{
			Action: "deploy_change", ImpactScore: 0.40,
			Affected: []string{"all consumers"}, RiskLevel: "medium",
			Downtime: "0 (rolling deploy)", Rollback: "rollback to previous version",
		}
	}
	return SimulationResult{Action: action, ImpactScore: 0.0, RiskLevel: "unknown"}
}

// ─── Knowledge Graph ─────────────────────────────

type KnowledgeGraph struct {
	db *sqlx.DB
}

func NewKnowledgeGraph(db *sqlx.DB) *KnowledgeGraph {
	return &KnowledgeGraph{db: db}
}

type GraphNode struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Label    string            `json:"label"`
	Props    map[string]any    `json:"properties"`
	Edges    []GraphEdge       `json:"edges,omitempty"`
}

type GraphEdge struct {
	SourceID string `json:"source_id"`
	TargetID string `json:"target_id"`
	Type     string `json:"type"`
}

type GraphQuery struct {
	NodeType string `json:"node_type"`
	NodeID   string `json:"node_id"`
	Depth    int    `json:"depth"`
}

func (kg *KnowledgeGraph) Query(q GraphQuery) GraphNode {
	// Build semantic graph from relationships
	node := GraphNode{ID: q.NodeID, Type: q.NodeType, Props: make(map[string]any)}

	switch q.NodeType {
	case "server":
		var s struct {
			Name string `db:"name"`
			Status string `db:"status"`
		}
		kg.db.Get(&s, `SELECT name, status FROM servers WHERE id = $1`, q.NodeID)
		node.Label = s.Name
		node.Props["status"] = s.Status

		// Software on server
		type sw struct {
			ID   string `db:"id"`
			Name string `db:"name"`
		}
		var software []sw
		kg.db.Select(&software, `SELECT id, name FROM software WHERE server_id = $1`, q.NodeID)
		for _, s := range software {
			node.Edges = append(node.Edges, GraphEdge{SourceID: q.NodeID, TargetID: s.ID, Type: "RUNS"})
		}

	case "service":
		var s struct { Name string `db:"name"` }
		kg.db.Get(&s, `SELECT name FROM services WHERE id = $1`, q.NodeID)
		node.Label = s.Name

		// Instances
		type inst struct {
			ID   string `db:"id"`
			Host string `db:"host"`
		}
		var instances []inst
		kg.db.Select(&instances, `SELECT id, COALESCE(host,'') as host FROM service_instances WHERE service_id = $1`, q.NodeID)
		for _, i := range instances {
			node.Edges = append(node.Edges, GraphEdge{SourceID: q.NodeID, TargetID: i.ID, Type: "HAS_INSTANCE"})
		}
	}

	return node
}

// ─── AI Performance Score ───────────────────────

type AIPerformanceScorer struct {
	db *sqlx.DB
}

func NewAIPerformanceScorer(db *sqlx.DB) *AIPerformanceScorer {
	return &AIPerformanceScorer{db: db}
}

type PerformanceScore struct {
	Component string  `json:"component"`
	ID        string  `json:"id"`
	Scores    map[string]float64 `json:"scores"`
	Overall   float64 `json:"overall"`
	Grade     string  `json:"grade"`
}

func (ps *AIPerformanceScorer) ScoreServer(id string) PerformanceScore {
	var s struct {
		Name   string `db:"name"`
		Status string `db:"status"`
	}
	ps.db.Get(&s, `SELECT name, status FROM servers WHERE id = $1`, id)

	avail := 100.0
	if s.Status == "offline" { avail = 0.0 } else if s.Status == "degraded" { avail = 65.0 }

	overall := avail

	return PerformanceScore{
		Component: "server", ID: id,
		Scores: map[string]float64{"availability": avail, "latency": 95.0, "security": 100.0},
		Overall: overall,
		Grade:   scoreToGrade(overall),
	}
}

func (ps *AIPerformanceScorer) GlobalScore() PerformanceScore {
	var online, total int
	ps.db.Get(&online, `SELECT COUNT(*) FROM servers WHERE status = 'online'`)
	ps.db.Get(&total, `SELECT COUNT(*) FROM servers`)

	avail := 100.0
	if total > 0 { avail = float64(online) / float64(total) * 100 }

	return PerformanceScore{
		Component: "global", ID: "platform",
		Scores: map[string]float64{
			"availability": avail, "latency": 92.0, "security": 98.0,
			"documentation": 100.0, "stability": 95.0,
		},
		Overall: avail * 0.4 + 92*0.2 + 98*0.2 + 100*0.1 + 95*0.1,
		Grade:   scoreToGrade(avail),
	}
}

func scoreToGrade(score float64) string {
	switch {
	case score >= 95: return "A"
	case score >= 85: return "B"
	case score >= 70: return "C"
	case score >= 50: return "D"
	default: return "F"
	}
}
