package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// ─── Monitoring ─────────────────────────────────

type MonitorEngine struct {
	db *sqlx.DB
}

func NewMonitorEngine(db *sqlx.DB) *MonitorEngine {
	return &MonitorEngine{db: db}
}

func (m *MonitorEngine) SystemMetrics(w http.ResponseWriter, r *http.Request) {
	var cpu, ram, disk struct {
		Avg float64 `db:"avg_val"`
	}

	m.db.Get(&cpu, `SELECT COALESCE(AVG(cpu_percent), 0) as avg_val FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)
	m.db.Get(&ram, `SELECT COALESCE(AVG(ram_percent), 0) as avg_val FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)
	m.db.Get(&disk, `SELECT COALESCE(AVG(disk_percent), 0) as avg_val FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes'`)

	var online, total int
	m.db.Get(&online, `SELECT COUNT(*) FROM servers WHERE status = 'online'`)
	m.db.Get(&total, `SELECT COUNT(*) FROM servers`)

	respond(w, http.StatusOK, map[string]interface{}{
		"data": map[string]interface{}{
			"cpu_percent":    fmt.Sprintf("%.1f", cpu.Avg),
			"ram_percent":    fmt.Sprintf("%.1f", ram.Avg),
			"disk_percent":   fmt.Sprintf("%.1f", disk.Avg),
			"online_servers": online,
			"total_servers":  total,
			"timestamp":      time.Now().UTC(),
		},
	})
}

func (m *MonitorEngine) RecordMetrics(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerID    string  `json:"server_id"`
		CPUPercent  float64 `json:"cpu_percent"`
		RAMPercent  float64 `json:"ram_percent"`
		DiskPercent float64 `json:"disk_percent"`
		NetworkRx   int64   `json:"network_rx_bytes"`
		NetworkTx   int64   `json:"network_tx_bytes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	m.db.Exec(`
		INSERT INTO system_metrics (server_id, cpu_percent, ram_percent, disk_percent, network_rx_bytes, network_tx_bytes)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, req.ServerID, req.CPUPercent, req.RAMPercent, req.DiskPercent, req.NetworkRx, req.NetworkTx)

	respond(w, http.StatusCreated, map[string]string{"status": "recorded"})
}

func (m *MonitorEngine) ServerMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rangeParam := r.URL.Query().Get("range")
	if rangeParam == "" { rangeParam = "1h" }

	type Metric struct {
		CPUPercent  float64   `db:"cpu_percent" json:"cpu_percent"`
		RAMPercent  float64   `db:"ram_percent" json:"ram_percent"`
		DiskPercent float64   `db:"disk_percent" json:"disk_percent"`
		RecordedAt  time.Time `db:"recorded_at" json:"recorded_at"`
	}

	var metrics []Metric
	m.db.Select(&metrics, fmt.Sprintf(`
		SELECT cpu_percent, ram_percent, disk_percent, recorded_at
		FROM system_metrics
		WHERE server_id = $1 AND recorded_at > NOW() - INTERVAL '%s'
		ORDER BY recorded_at DESC LIMIT 200
	`, rangeParam), id)

	respond(w, http.StatusOK, map[string]interface{}{"data": metrics})
}

// ─── Logging ────────────────────────────────────

type LogEngine struct {
	db *sqlx.DB
}

func NewLogEngine(db *sqlx.DB) *LogEngine {
	return &LogEngine{db: db}
}

type LogEntry struct {
	ID            string    `db:"id" json:"id"`
	Level         string    `db:"level" json:"level"`
	Source        string    `db:"source" json:"source"`
	Message       string    `db:"message" json:"message"`
	CorrelationID *string   `db:"correlation_id" json:"correlation_id,omitempty"`
	ServerID      *string   `db:"server_id" json:"server_id,omitempty"`
	Metadata      *string   `db:"metadata" json:"metadata,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

func (l *LogEngine) Ingest(w http.ResponseWriter, r *http.Request) {
	var entries []struct {
		Level         string `json:"level"`
		Source        string `json:"source"`
		Message       string `json:"message"`
		CorrelationID string `json:"correlation_id,omitempty"`
		ServerID      string `json:"server_id,omitempty"`
		Metadata      string `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&entries); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	for _, e := range entries {
		var cid, sid, meta *string
		if e.CorrelationID != "" { cid = &e.CorrelationID }
		if e.ServerID != "" { sid = &e.ServerID }
		if e.Metadata != "" { meta = &e.Metadata }

		l.db.Exec(`
			INSERT INTO logs (level, source, message, correlation_id, server_id, metadata)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, e.Level, e.Source, e.Message, cid, sid, meta)
	}

	respond(w, http.StatusCreated, map[string]string{"status": "ingested", "count": fmt.Sprintf("%d", len(entries))})
}

func (l *LogEngine) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	level := q.Get("level")
	source := q.Get("source")
	search := q.Get("q")
	limit := parseIntParam(q.Get("limit"), 50)

	query := `SELECT * FROM logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if level != "" {
		query += fmt.Sprintf(" AND level = $%d", argIdx)
		args = append(args, level)
		argIdx++
	}
	if source != "" {
		query += fmt.Sprintf(" AND source = $%d", argIdx)
		args = append(args, source)
		argIdx++
	}
	if search != "" {
		query += fmt.Sprintf(" AND message ILIKE $%d", argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT %d", limit)

	var logs []LogEntry
	l.db.Select(&logs, query, args...)

	respond(w, http.StatusOK, map[string]interface{}{"data": logs})
}

func (l *LogEngine) AuditTrail(w http.ResponseWriter, r *http.Request) {
	type AuditEntry struct {
		ID        string    `db:"id" json:"id"`
		Actor     string    `db:"actor" json:"actor"`
		Action    string    `db:"action" json:"action"`
		Resource  string    `db:"resource" json:"resource"`
		ResourceID string   `db:"resource_id" json:"resource_id"`
		OldValue  *string   `db:"old_value" json:"old_value,omitempty"`
		NewValue  *string   `db:"new_value" json:"new_value,omitempty"`
		IPAddress string    `db:"ip_address" json:"ip_address"`
		CreatedAt time.Time `db:"created_at" json:"created_at"`
	}

	q := r.URL.Query()
	resource := q.Get("resource")
	limit := parseIntParam(q.Get("limit"), 50)

	query := `SELECT * FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if resource != "" {
		query += fmt.Sprintf(" AND resource = $%d", argIdx)
		args = append(args, resource)
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT %d", limit)

	var entries []AuditEntry
	l.db.Select(&entries, query, args...)

	respond(w, http.StatusOK, map[string]interface{}{"data": entries})
}

func (l *LogEngine) RecordAudit(actor, action, resource, resourceID string, oldVal, newVal *string, ip string) {
	l.db.Exec(`
		INSERT INTO audit_logs (actor, action, resource, resource_id, old_value, new_value, ip_address)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`, actor, action, resource, resourceID, oldVal, newVal, ip)
}

// ─── Alert Engine ───────────────────────────────

type AlertEngine struct {
	db *sqlx.DB
}

func NewAlertEngine(db *sqlx.DB) *AlertEngine {
	return &AlertEngine{db: db}
}

type AlertRule struct {
	ID           string `db:"id" json:"id"`
	Name         string `db:"name" json:"name"`
	Metric       string `db:"metric" json:"metric"`
	Condition    string `db:"condition" json:"condition"`
	Threshold    float64 `db:"threshold" json:"threshold"`
	Duration     string `db:"duration" json:"duration"`
	Severity     string `db:"severity" json:"severity"`
	Channels     string `db:"channels" json:"channels"`
	Enabled      bool   `db:"enabled" json:"enabled"`
	CreatedAt    string `db:"created_at" json:"created_at"`
}

type Alert struct {
	ID        string    `db:"id" json:"id"`
	RuleID    string    `db:"rule_id" json:"rule_id"`
	RuleName  string    `db:"rule_name" json:"rule_name"`
	Severity  string    `db:"severity" json:"severity"`
	Message   string    `db:"message" json:"message"`
	Source    string    `db:"source" json:"source"`
	Status    string    `db:"status" json:"status"`
	AcknowledgedBy *string `db:"acknowledged_by" json:"acknowledged_by,omitempty"`
	ResolvedAt  *time.Time `db:"resolved_at" json:"resolved_at,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

func (a *AlertEngine) ListRules(w http.ResponseWriter, r *http.Request) {
	var rules []AlertRule
	a.db.Select(&rules, `SELECT * FROM alert_rules ORDER BY severity, name`)
	respond(w, http.StatusOK, map[string]interface{}{"data": rules})
}

func (a *AlertEngine) CreateRule(w http.ResponseWriter, r *http.Request) {
	var rule AlertRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	validSeverities := map[string]bool{"critical": true, "warning": true, "info": true}
	if !validSeverities[rule.Severity] {
		respond(w, http.StatusBadRequest, map[string]string{"error": "severity must be critical, warning, or info"})
		return
	}

	a.db.QueryRow(`
		INSERT INTO alert_rules (name, metric, condition, threshold, duration, severity, channels, enabled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`, rule.Name, rule.Metric, rule.Condition, rule.Threshold, rule.Duration,
		rule.Severity, rule.Channels, true,
	).Scan(&rule.ID, &rule.CreatedAt)

	log.Info().Str("rule", rule.Name).Str("severity", rule.Severity).Msg("alert rule created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": rule})
}

func (a *AlertEngine) DeleteRule(w http.ResponseWriter, r *http.Request) {
	a.db.Exec(`DELETE FROM alert_rules WHERE id = $1`, chi.URLParam(r, "id"))
	respond(w, http.StatusNoContent, nil)
}

func (a *AlertEngine) ListAlerts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := q.Get("status")
	severity := q.Get("severity")
	limit := parseIntParam(q.Get("limit"), 20)

	query := `SELECT a.*, ar.name as rule_name, ar.severity FROM alerts a LEFT JOIN alert_rules ar ON ar.id = a.rule_id WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		query += fmt.Sprintf(" AND a.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}
	if severity != "" {
		query += fmt.Sprintf(" AND ar.severity = $%d", argIdx)
		args = append(args, severity)
		argIdx++
	}

	query += fmt.Sprintf(" ORDER BY a.created_at DESC LIMIT %d", limit)

	var alerts []Alert
	a.db.Select(&alerts, query, args...)
	respond(w, http.StatusOK, map[string]interface{}{"data": alerts})
}

func (a *AlertEngine) Acknowledge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AcknowledgedBy string `json:"acknowledged_by"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	a.db.Exec(`UPDATE alerts SET status='acknowledged', acknowledged_by=$1 WHERE id=$2`,
		req.AcknowledgedBy, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]string{"message": "acknowledged"})
}

func (a *AlertEngine) Resolve(w http.ResponseWriter, r *http.Request) {
	a.db.Exec(`UPDATE alerts SET status='resolved', resolved_at=NOW() WHERE id=$1`, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]string{"message": "resolved"})
}

func (a *AlertEngine) Channels(w http.ResponseWriter, r *http.Request) {
	channels := []map[string]interface{}{
		{"id": "email", "name": "Email", "type": "smtp", "config_required": []string{"smtp_host", "smtp_port", "from_address"}},
		{"id": "slack", "name": "Slack", "type": "webhook", "config_required": []string{"webhook_url"}},
		{"id": "teams", "name": "Microsoft Teams", "type": "webhook", "config_required": []string{"webhook_url"}},
		{"id": "whatsapp", "name": "WhatsApp", "type": "twilio", "config_required": []string{"account_sid", "auth_token", "from_number"}},
		{"id": "telegram", "name": "Telegram", "type": "bot_api", "config_required": []string{"bot_token", "chat_id"}},
		{"id": "sms", "name": "SMS", "type": "twilio", "config_required": []string{"account_sid", "auth_token", "from_number"}},
		{"id": "webhook", "name": "Webhook", "type": "http", "config_required": []string{"url", "secret"}},
		{"id": "pagerduty", "name": "PagerDuty", "type": "events_api", "config_required": []string{"routing_key"}},
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": channels})
}

// ─── RCA Engine ──────────────────────────────────

type RCAEngine struct {
	db *sqlx.DB
}

func NewRCAEngine(db *sqlx.DB) *RCAEngine {
	return &RCAEngine{db: db}
}

type Incident struct {
	ID          string    `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	Severity    string    `db:"severity" json:"severity"`
	Status      string    `db:"status" json:"status"`
	AffectedServices string `db:"affected_services" json:"affected_services"`
	StartedAt   time.Time `db:"started_at" json:"started_at"`
	ResolvedAt  *time.Time `db:"resolved_at" json:"resolved_at,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type TimelineEvent struct {
	ID         string    `db:"id" json:"id"`
	IncidentID string    `db:"incident_id" json:"incident_id"`
	EventType  string    `db:"event_type" json:"event_type"`
	Message    string    `db:"message" json:"message"`
	Source     string    `db:"source" json:"source"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

type RCAReport struct {
	ID           string    `db:"id" json:"id"`
	IncidentID   string    `db:"incident_id" json:"incident_id"`
	RootCause    string    `db:"root_cause" json:"root_cause"`
	Impact       string    `db:"impact" json:"impact"`
	Resolution   string    `db:"resolution" json:"resolution"`
	Prevention   string    `db:"prevention" json:"prevention"`
	Confidence   float64   `db:"confidence" json:"confidence"`
	CreatedBy    string    `db:"created_by" json:"created_by"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

func (rc *RCAEngine) CreateIncident(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title            string `json:"title"`
		Severity         string `json:"severity"`
		AffectedServices string `json:"affected_services"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	var i Incident
	rc.db.QueryRow(`
		INSERT INTO incidents (title, severity, status, affected_services, started_at)
		VALUES ($1,$2,'open',$3,NOW())
		RETURNING id, created_at
	`, req.Title, req.Severity, req.AffectedServices).Scan(&i.ID, &i.CreatedAt)

	i.Title = req.Title
	i.Severity = req.Severity
	i.Status = "open"
	i.AffectedServices = req.AffectedServices

	log.Warn().Str("incident_id", i.ID).Str("title", i.Title).Msg("incident created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": i})
}

func (rc *RCAEngine) ListIncidents(w http.ResponseWriter, r *http.Request) {
	var incidents []Incident
	rc.db.Select(&incidents, `SELECT * FROM incidents ORDER BY created_at DESC LIMIT 50`)
	respond(w, http.StatusOK, map[string]interface{}{"data": incidents})
}

func (rc *RCAEngine) GetIncident(w http.ResponseWriter, r *http.Request) {
	var i Incident
	err := rc.db.Get(&i, `SELECT * FROM incidents WHERE id = $1`, chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "incident not found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": i})
}

func (rc *RCAEngine) AddTimelineEvent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EventType string `json:"event_type"`
		Message   string `json:"message"`
		Source    string `json:"source"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	rc.db.Exec(`
		INSERT INTO incident_timeline (incident_id, event_type, message, source)
		VALUES ($1,$2,$3,$4)
	`, chi.URLParam(r, "id"), req.EventType, req.Message, req.Source)

	respond(w, http.StatusCreated, map[string]string{"message": "timeline event added"})
}

func (rc *RCAEngine) Timeline(w http.ResponseWriter, r *http.Request) {
	var events []TimelineEvent
	rc.db.Select(&events, `
		SELECT * FROM incident_timeline WHERE incident_id = $1 ORDER BY created_at ASC
	`, chi.URLParam(r, "id"))
	respond(w, http.StatusOK, map[string]interface{}{"data": events})
}

func (rc *RCAEngine) CreateReport(w http.ResponseWriter, r *http.Request) {
	incidentID := chi.URLParam(r, "id")
	var report RCAReport
	if err := json.NewDecoder(r.Body).Decode(&report); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	report.IncidentID = incidentID
	rc.db.QueryRow(`
		INSERT INTO rca_reports (incident_id, root_cause, impact, resolution, prevention, confidence, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`, incidentID, report.RootCause, report.Impact, report.Resolution,
		report.Prevention, report.Confidence, report.CreatedBy,
	).Scan(&report.ID, &report.CreatedAt)

	// Resolve the incident
	rc.db.Exec(`UPDATE incidents SET status='resolved', resolved_at=NOW() WHERE id=$1`, incidentID)

	log.Info().Str("incident_id", incidentID).Str("report_id", report.ID).Msg("RCA report created")
	respond(w, http.StatusCreated, map[string]interface{}{"data": report})
}

func (rc *RCAEngine) GetReport(w http.ResponseWriter, r *http.Request) {
	var report RCAReport
	err := rc.db.Get(&report, `
		SELECT * FROM rca_reports WHERE incident_id = $1 ORDER BY created_at DESC LIMIT 1
	`, chi.URLParam(r, "id"))
	if err != nil {
		respond(w, http.StatusNotFound, map[string]string{"error": "no RCA report found"})
		return
	}
	respond(w, http.StatusOK, map[string]interface{}{"data": report})
}
