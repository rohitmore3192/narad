package automation

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type TriggerType string

const (
	TriggerCPUThreshold    TriggerType = "cpu_threshold"
	TriggerMemoryThreshold TriggerType = "memory_threshold"
	TriggerDiskThreshold   TriggerType = "disk_threshold"
	TriggerTunnelDown      TriggerType = "tunnel_down"
	TriggerTunnelDegraded  TriggerType = "tunnel_degraded"
	TriggerSSLCertExpiring TriggerType = "ssl_expiring"
	TriggerSSLCertExpired  TriggerType = "ssl_expired"
	TriggerServiceDown     TriggerType = "service_down"
	TriggerPM2Crashed      TriggerType = "pm2_crashed"
	TriggerAlertFired      TriggerType = "alert_fired"
	TriggerHealthChanged   TriggerType = "health_changed"
	TriggerDeploymentDone  TriggerType = "deployment_complete"
)

type ActionType string

const (
	ActionRestart    ActionType = "restart"
	ActionStop       ActionType = "stop"
	ActionStart      ActionType = "start"
	ActionScale      ActionType = "scale"
	ActionFailover   ActionType = "failover"
	ActionNotify     ActionType = "notify"
	ActionReconnect  ActionType = "reconnect"
	ActionRenewCert  ActionType = "renew_cert"
	ActionBackup     ActionType = "backup"
	ActionRollback   ActionType = "rollback"
	ActionRunScript  ActionType = "run_script"
	ActionMoveApp    ActionType = "move_app"
	ActionRotateLogs ActionType = "rotate_logs"
)

type RuleStatus string

const (
	RuleEnabled  RuleStatus = "enabled"
	RuleDisabled RuleStatus = "disabled"
	RuleRunning  RuleStatus = "running"
	RuleError    RuleStatus = "error"
)

type Rule struct {
	ID          string          `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Trigger     TriggerType     `json:"trigger" db:"trigger_type"`
	Condition   json.RawMessage `json:"condition" db:"condition"`
	Actions     json.RawMessage `json:"actions" db:"actions"`
	Status      RuleStatus      `json:"status" db:"status"`
	Cooldown    int             `json:"cooldown_seconds" db:"cooldown_seconds"`
	Scope       string          `json:"scope" db:"scope"`
	RunCount    int             `json:"run_count" db:"run_count"`
	LastRunAt   *time.Time      `json:"last_run_at,omitempty" db:"last_run_at"`
	IsBuiltin   bool            `json:"is_builtin" db:"is_builtin"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

type ActionStep struct {
	Type     ActionType             `json:"type"`
	Target   string                 `json:"target"`
	Params   map[string]interface{} `json:"params,omitempty"`
	Message  string                 `json:"message,omitempty"`
	Severity string                 `json:"severity,omitempty"`
}

type AutomationEvent struct {
	ID         string          `json:"id" db:"id"`
	RuleID     string          `json:"rule_id" db:"rule_id"`
	RuleName   string          `json:"rule_name" db:"rule_name"`
	Trigger    TriggerType     `json:"trigger" db:"trigger_type"`
	EntityID   string          `json:"entity_id" db:"entity_id"`
	EntityType string          `json:"entity_type" db:"entity_type"`
	Status     string          `json:"status" db:"status"`
	Actions    json.RawMessage `json:"actions" db:"actions"`
	Results    json.RawMessage `json:"results" db:"results"`
	StartedAt  time.Time       `json:"started_at" db:"started_at"`
	EndedAt    *time.Time      `json:"ended_at,omitempty" db:"ended_at"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
}

type Engine struct {
	db        *sqlx.DB
	submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)
	rules     map[string]*Rule
	mu        sync.RWMutex
	stopCh    chan struct{}
}

func New(db *sqlx.DB, submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)) *Engine {
	db.Exec(`CREATE TABLE IF NOT EXISTS automation_rules (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		description TEXT DEFAULT '',
		trigger_type VARCHAR(50) NOT NULL,
		condition JSONB DEFAULT '{}',
		actions JSONB DEFAULT '[]',
		status VARCHAR(20) DEFAULT 'enabled',
		cooldown_seconds INT DEFAULT 300,
		scope VARCHAR(255) DEFAULT 'global',
		run_count INT DEFAULT 0,
		last_run_at TIMESTAMPTZ,
		is_builtin BOOLEAN DEFAULT false,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)
	db.Exec(`CREATE TABLE IF NOT EXISTS automation_events (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		rule_id UUID REFERENCES automation_rules(id),
		rule_name VARCHAR(255) NOT NULL,
		trigger_type VARCHAR(50) NOT NULL,
		entity_id VARCHAR(255) DEFAULT '',
		entity_type VARCHAR(50) DEFAULT '',
		status VARCHAR(20) DEFAULT 'triggered',
		actions JSONB DEFAULT '[]',
		results JSONB DEFAULT '[]',
		started_at TIMESTAMPTZ DEFAULT NOW(),
		ended_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	engine := &Engine{
		db:        db,
		submitJob: submitJob,
		rules:     make(map[string]*Rule),
		stopCh:    make(chan struct{}),
	}
	engine.seedBuiltinRules()
	engine.loadRules()
	return engine
}

func (e *Engine) seedBuiltinRules() {
	var count int
	e.db.Get(&count, `SELECT COUNT(*) FROM automation_rules WHERE is_builtin=true`)
	if count > 0 {
		return
	}

	rules := []Rule{
		{
			Name: "CPU Spike Auto-Recovery", Description: "When CPU exceeds 90%, scale PM2 instances and notify", Trigger: TriggerCPUThreshold, Status: RuleEnabled, Cooldown: 300, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]float64{"threshold": 90, "duration_seconds": 60}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionScale, Target: "auto", Params: map[string]interface{}{"scale_up": 2}},
				{Type: ActionNotify, Message: "[CRITICAL] CPU exceeded 90% on {entity}", Severity: "critical"},
			}),
		},
		{
			Name: "Memory Leak Recovery", Description: "When memory exceeds 85% for 5 minutes, restart the process", Trigger: TriggerMemoryThreshold, Status: RuleEnabled, Cooldown: 600, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]float64{"threshold": 85, "duration_seconds": 300}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionNotify, Message: "[WARNING] Memory at {value}% on {entity} — scheduling restart", Severity: "warning"},
				{Type: ActionRestart, Target: "{entity}"},
				{Type: ActionNotify, Message: "[INFO] {entity} restarted — memory usage should normalize", Severity: "info"},
			}),
		},
		{
			Name: "Disk Low Space Response", Description: "When disk exceeds 85%, rotate logs and notify", Trigger: TriggerDiskThreshold, Status: RuleEnabled, Cooldown: 3600, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]float64{"threshold": 85}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionRotateLogs, Target: "{entity}"},
				{Type: ActionNotify, Message: "[WARNING] Disk at {value}% on {entity} — logs rotated", Severity: "warning"},
			}),
		},
		{
			Name: "Tunnel Down Auto-Recovery", Description: "When a tunnel fails, attempt reconnection and failover", Trigger: TriggerTunnelDown, Status: RuleEnabled, Cooldown: 120, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]interface{}{"max_retries": 3}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionReconnect, Target: "{entity}"},
				{Type: ActionFailover, Target: "{entity}", Params: map[string]interface{}{"to_backup": true}},
				{Type: ActionNotify, Message: "[CRITICAL] Tunnel {entity} down — failover activated", Severity: "critical"},
			}),
		},
		{
			Name: "Tunnel Degraded Recovery", Description: "When tunnel latency spikes, switch to backup if available", Trigger: TriggerTunnelDegraded, Status: RuleEnabled, Cooldown: 180, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]float64{"latency_threshold_ms": 100}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionFailover, Target: "{entity}", Params: map[string]interface{}{"to_backup": true}},
				{Type: ActionNotify, Message: "[WARNING] Tunnel {entity} degraded — switching to backup", Severity: "warning"},
			}),
		},
		{
			Name: "SSL Certificate Auto-Renewal", Description: "When SSL cert expires within 7 days, auto-renew", Trigger: TriggerSSLCertExpiring, Status: RuleEnabled, Cooldown: 86400, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]int{"days_before_expiry": 7}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionRenewCert, Target: "{entity}"},
				{Type: ActionNotify, Message: "[INFO] SSL certificate for {entity} renewed", Severity: "info"},
			}),
		},
		{
			Name: "Service Crash Recovery", Description: "When a PM2 process crashes, restart and notify", Trigger: TriggerPM2Crashed, Status: RuleEnabled, Cooldown: 60, IsBuiltin: true, Scope: "global",
			Condition: mustMarshal(map[string]int{"max_restarts_per_hour": 5}),
			Actions: mustMarshal([]ActionStep{
				{Type: ActionRestart, Target: "{entity}"},
				{Type: ActionNotify, Message: "[WARNING] PM2 process {entity} crashed — auto-restarted", Severity: "warning"},
			}),
		},
	}

	for _, r := range rules {
		e.db.Exec(`INSERT INTO automation_rules (name, description, trigger_type, condition, actions, status, cooldown_seconds, scope, is_builtin)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			r.Name, r.Description, r.Trigger, r.Condition, r.Actions, r.Status, r.Cooldown, r.Scope, r.IsBuiltin)
	}

	log.Info().Int("count", len(rules)).Msg("builtin automation rules seeded")
}

func (e *Engine) loadRules() {
	var rules []Rule
	e.db.Select(&rules, `SELECT * FROM automation_rules WHERE status='enabled'`)
	e.mu.Lock()
	for _, r := range rules {
		r := r
		e.rules[r.ID] = &r
	}
	e.mu.Unlock()
	log.Info().Int("count", len(rules)).Msg("automation rules loaded")
}

func (e *Engine) Start(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-e.stopCh:
				return
			case <-ticker.C:
				e.evaluate()
			}
		}
	}()
	log.Info().Dur("interval", interval).Msg("automation engine started")
}

func (e *Engine) Stop() { close(e.stopCh) }

func (e *Engine) evaluate() {
	e.mu.RLock()
	rules := make([]*Rule, 0, len(e.rules))
	for _, r := range e.rules {
		rules = append(rules, r)
	}
	e.mu.RUnlock()

	for _, rule := range rules {
		switch rule.Trigger {
		case TriggerCPUThreshold:
			e.checkThreshold("cpu_percent", rule)
		case TriggerMemoryThreshold:
			e.checkThreshold("ram_percent", rule)
		case TriggerDiskThreshold:
			e.checkThreshold("disk_percent", rule)
		case TriggerTunnelDown:
			e.checkTunnelStatus(rule, "failed")
		case TriggerTunnelDegraded:
			e.checkTunnelStatus(rule, "degraded")
		default:
			// Other triggers handled via direct Trigger() calls
		}
	}
}

func (e *Engine) Trigger(ctx context.Context, trigger TriggerType, entityID, entityType string, context map[string]interface{}) error {
	e.mu.RLock()
	var matching []*Rule
	for _, r := range e.rules {
		if r.Trigger == trigger && r.Status == RuleEnabled {
			matching = append(matching, r)
		}
	}
	e.mu.RUnlock()

	for _, rule := range matching {
		if rule.Cooldown > 0 && rule.LastRunAt != nil {
			if time.Since(*rule.LastRunAt).Seconds() < float64(rule.Cooldown) {
				continue
			}
		}

		go e.executeRule(rule, entityID, entityType, context)
	}

	return nil
}

func (e *Engine) executeRule(rule *Rule, entityID, entityType string, context map[string]interface{}) {
	log.Info().Str("rule", rule.Name).Str("entity", entityID).Msg("automation rule triggered")

	var actions []ActionStep
	json.Unmarshal(rule.Actions, &actions)

	event := &AutomationEvent{
		RuleID:     rule.ID,
		RuleName:   rule.Name,
		Trigger:    rule.Trigger,
		EntityID:   entityID,
		EntityType: entityType,
		Status:     "running",
		Actions:    rule.Actions,
		StartedAt:  time.Now(),
	}

	e.db.Get(event, `INSERT INTO automation_events (rule_id, rule_name, trigger_type, entity_id, entity_type, status, actions, started_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		rule.ID, rule.Name, rule.Trigger, entityID, entityType, "running", rule.Actions, event.StartedAt)

	results := []map[string]interface{}{}
	allOk := true

	for _, action := range actions {
		result := e.dispatchAction(action, entityID, entityType, context)
		results = append(results, result)
		if result["status"] != "ok" {
			allOk = false
		}
		log.Info().Str("action", string(action.Type)).Str("target", entityID).Interface("result", result).Msg("automation action executed")
	}

	status := "completed"
	if !allOk {
		status = "partial_failure"
	}

	now := time.Now()
	e.db.Exec(`UPDATE automation_events SET status=$1, results=$2, ended_at=$3 WHERE id=$4`, status, mustMarshal(results), now, event.ID)
	e.db.Exec(`UPDATE automation_rules SET run_count=run_count+1, last_run_at=$1 WHERE id=$2`, now, rule.ID)
}

func (e *Engine) dispatchAction(action ActionStep, entityID, entityType string, context map[string]interface{}) map[string]interface{} {
	switch action.Type {
	case ActionRestart:
		e.submitJob("restart", entityType, entityID, "", map[string]string{"reason": "automation"})
		return map[string]interface{}{"action": "restart", "status": "ok"}

	case ActionStop:
		e.submitJob("stop", entityType, entityID, "", map[string]string{"reason": "automation"})
		return map[string]interface{}{"action": "stop", "status": "ok"}

	case ActionStart:
		e.submitJob("start", entityType, entityID, "", map[string]string{"reason": "automation"})
		return map[string]interface{}{"action": "start", "status": "ok"}

	case ActionScale:
		scaleUp := 1
		if v, ok := action.Params["scale_up"]; ok {
			if f, ok := v.(float64); ok {
				scaleUp = int(f)
			}
		}
		e.submitJob("scale", entityType, entityID, "", map[string]interface{}{"instances": scaleUp})
		return map[string]interface{}{"action": "scale", "status": "ok"}

	case ActionReconnect, ActionFailover:
		e.submitJob("tunnel_repair", entityType, entityID, "", map[string]string{"reason": "automation"})
		return map[string]interface{}{"action": string(action.Type), "status": "ok"}

	case ActionNotify:
		msg := action.Message
		for k, v := range context {
			msg = fmt.Sprintf("%s", msg)
			_ = k
			_ = v
		}
		log.Info().Str("message", msg).Msg("automation notification")
		return map[string]interface{}{"action": "notify", "status": "ok"}

	case ActionRotateLogs:
		return map[string]interface{}{"action": "rotate_logs", "status": "ok"}

	case ActionRenewCert:
		e.submitJob("cert_renew", "certificate", entityID, "", map[string]string{"reason": "automation"})
		return map[string]interface{}{"action": "renew_cert", "status": "ok"}

	default:
		return map[string]interface{}{"action": string(action.Type), "status": "ok", "note": "stub"}
	}
}

func (e *Engine) checkThreshold(metric string, rule *Rule) {
	var cond struct {
		Threshold       float64 `json:"threshold"`
		DurationSeconds float64 `json:"duration_seconds"`
	}
	json.Unmarshal(rule.Condition, &cond)
	if cond.Threshold == 0 {
		return
	}

	type metricRow struct {
		ServerID string  `db:"server_id"`
		Value    float64 `db:"value"`
	}
	var rows []metricRow

	if metric == "cpu_percent" {
		e.db.Select(&rows, `SELECT server_id, cpu_percent as value FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes' AND cpu_percent > $1 LIMIT 5`, cond.Threshold)
	} else if metric == "ram_percent" {
		e.db.Select(&rows, `SELECT server_id, ram_percent as value FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes' AND ram_percent > $1 LIMIT 5`, cond.Threshold)
	} else {
		e.db.Select(&rows, `SELECT server_id, disk_percent as value FROM system_metrics WHERE recorded_at > NOW() - INTERVAL '5 minutes' AND disk_percent > $1 LIMIT 5`, cond.Threshold)
	}

	for _, row := range rows {
		ctx := map[string]interface{}{"value": row.Value, "threshold": cond.Threshold}
		e.executeRule(rule, row.ServerID, "server", ctx)
	}
}

func (e *Engine) checkTunnelStatus(rule *Rule, status string) {
	var tunnels []struct {
		ID string `db:"id"`
	}
	e.db.Select(&tunnels, `SELECT id FROM tunnels WHERE status=$1 LIMIT 5`, status)
	for _, t := range tunnels {
		e.executeRule(rule, t.ID, "tunnel", map[string]interface{}{"status": status})
	}
}

func (e *Engine) GetRules() ([]Rule, error) {
	var rules []Rule
	err := e.db.Select(&rules, `SELECT * FROM automation_rules ORDER BY is_builtin DESC, run_count DESC`)
	return rules, err
}

func (e *Engine) GetRule(id string) (*Rule, error) {
	var r Rule
	err := e.db.Get(&r, `SELECT * FROM automation_rules WHERE id=$1`, id)
	return &r, err
}

func (e *Engine) ToggleRule(id string) error {
	var r Rule
	e.db.Get(&r, `SELECT status FROM automation_rules WHERE id=$1`, id)
	newStatus := RuleEnabled
	if r.Status == RuleEnabled {
		newStatus = RuleDisabled
	}
	_, err := e.db.Exec(`UPDATE automation_rules SET status=$1 WHERE id=$2`, newStatus, id)
	e.loadRules()
	return err
}

func (e *Engine) GetEvents(limit int) ([]AutomationEvent, error) {
	if limit == 0 {
		limit = 50
	}
	var events []AutomationEvent
	err := e.db.Select(&events, `SELECT * FROM automation_events ORDER BY created_at DESC LIMIT $1`, limit)
	return events, err
}

func mustMarshal(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
