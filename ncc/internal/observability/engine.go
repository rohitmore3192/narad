package observability

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

type UnifiedView struct {
	Timestamp  time.Time              `json:"timestamp"`
	Metrics    MetricsSummary         `json:"metrics"`
	Logs       LogsSummary            `json:"logs"`
	Events     EventsSummary          `json:"events"`
	Topology   TopologySummary        `json:"topology"`
	Dependencies DependenciesSummary  `json:"dependencies"`
	AI         AISummary              `json:"ai"`
	Timeline   []TimelineEvent        `json:"timeline"`
	HealthScore int                   `json:"health_score"`
}

type MetricsSummary struct {
	TotalServers   int     `json:"total_servers"`
	OnlineServers  int     `json:"online_servers"`
	AvgCPU         float64 `json:"avg_cpu"`
	AvgRAM         float64 `json:"avg_ram"`
	AvgDisk        float64 `json:"avg_disk"`
	AlertCount     int     `json:"active_alerts"`
}

type LogsSummary struct {
	Total24h    int `json:"total_24h"`
	Errors24h   int `json:"errors_24h"`
	Warnings24h int `json:"warnings_24h"`
}

type EventsSummary struct {
	Total24h       int `json:"total_24h"`
	CriticalEvents int `json:"critical_events"`
	Deployments24h int `json:"deployments_24h"`
}

type TopologySummary struct {
	TotalEntities int `json:"total_entities"`
	TotalEdges    int `json:"total_edges"`
	Servers       int `json:"servers"`
	Applications  int `json:"applications"`
	Tunnels       int `json:"tunnels"`
}

type DependenciesSummary struct {
	TotalDependencies int `json:"total"`
	CriticalPaths     int `json:"critical_paths"`
}

type AISummary struct {
	AgentsActive       int `json:"agents_active"`
	InsightsGenerated  int `json:"insights_24h"`
	PredictionsPending int `json:"predictions_pending"`
}

type TimelineEvent struct {
	Time      string `json:"time"`
	Category  string `json:"category"`
	Message   string `json:"message"`
	Severity  string `json:"severity"`
}

type Engine struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Engine { return &Engine{db: db} }

func (e *Engine) GetUnifiedView() (*UnifiedView, error) {
	v := &UnifiedView{Timestamp: time.Now()}

	// Metrics
	e.db.Get(&v.Metrics.TotalServers, `SELECT COUNT(*) FROM servers`)
	e.db.Get(&v.Metrics.OnlineServers, `SELECT COUNT(*) FROM servers WHERE status='online'`)
	e.db.Get(&v.Metrics.AvgCPU, `SELECT COALESCE(AVG(cpu_percent),0) FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)
	e.db.Get(&v.Metrics.AvgRAM, `SELECT COALESCE(AVG(ram_percent),0) FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)
	e.db.Get(&v.Metrics.AvgDisk, `SELECT COALESCE(AVG(disk_percent),0) FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)
	e.db.Get(&v.Metrics.AlertCount, `SELECT COUNT(*) FROM alerts WHERE status='active'`)

	// Logs
	e.db.Get(&v.Logs.Total24h, `SELECT COUNT(*) FROM logs WHERE created_at > NOW() - INTERVAL '24 hours'`)
	e.db.Get(&v.Logs.Errors24h, `SELECT COUNT(*) FROM logs WHERE level='ERROR' AND created_at > NOW() - INTERVAL '24 hours'`)
	e.db.Get(&v.Logs.Warnings24h, `SELECT COUNT(*) FROM logs WHERE level='WARN' AND created_at > NOW() - INTERVAL '24 hours'`)

	// Events
	e.db.Get(&v.Events.Total24h, `SELECT COUNT(*) FROM drift_events WHERE created_at > NOW() - INTERVAL '24 hours'`)
	e.db.Get(&v.Events.Deployments24h, `SELECT COUNT(*) FROM deployments WHERE created_at > NOW() - INTERVAL '24 hours'`)

	// Topology
	e.db.Get(&v.Topology.TotalEntities, `SELECT COUNT(*) FROM registry_entities WHERE deleted_at IS NULL`)
	e.db.Get(&v.Topology.TotalEdges, `SELECT COUNT(*) FROM registry_dependencies`)
	e.db.Get(&v.Topology.Servers, `SELECT COUNT(*) FROM servers`)
	e.db.Get(&v.Topology.Applications, `SELECT COUNT(*) FROM pm2_processes`)
	e.db.Get(&v.Topology.Tunnels, `SELECT COUNT(*) FROM tunnels`)

	// Dependencies
	e.db.Get(&v.Dependencies.TotalDependencies, `SELECT COUNT(*) FROM registry_dependencies`)
	e.db.Get(&v.Dependencies.CriticalPaths, `SELECT COUNT(*) FROM registry_dependencies WHERE is_critical=true`)

	// AI
	v.AI.AgentsActive = 20

	// Timeline (last 20 events chronologically)
	var events []struct {
		CreatedAt time.Time `db:"created_at"`
		Message   string    `db:"message"`
		Severity  string    `db:"severity"`
	}
	e.db.Select(&events, `SELECT created_at, message, COALESCE(severity,'info') as severity FROM automation_events ORDER BY created_at DESC LIMIT 10`)
	for _, ev := range events {
		v.Timeline = append(v.Timeline, TimelineEvent{
			Time: ev.CreatedAt.Format("15:04:05"), Category: "automation", Message: ev.Message, Severity: ev.Severity,
		})
	}

	// Health score
	v.HealthScore = 100
	if v.Metrics.TotalServers > 0 {
		v.HealthScore = v.Metrics.OnlineServers * 100 / v.Metrics.TotalServers
	}
	if v.Events.CriticalEvents > 0 { v.HealthScore -= 10 }
	if v.Metrics.AlertCount > 5 { v.HealthScore -= 5 }

	return v, nil
}

func (e *Engine) Routes() func(chi.Router) {
	eng := e
	return func(r chi.Router) {
		r.Get("/unified", func(w http.ResponseWriter, _ *http.Request) {
			v, err := eng.GetUnifiedView()
			if err != nil {
				respond(w, 500, map[string]string{"error": err.Error()})
				return
			}
			respond(w, 200, map[string]interface{}{"data": v})
		})
	}
}

func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
