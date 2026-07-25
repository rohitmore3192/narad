package blueprint

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type ActionType string

const (
	ActionProvisionServer ActionType = "provision_server"
	ActionDeployApp       ActionType = "deploy_app"
	ActionInstallService  ActionType = "install_service"
	ActionCreateTunnel    ActionType = "create_tunnel"
	ActionConfigureSSL    ActionType = "configure_ssl"
	ActionSetupMonitoring ActionType = "setup_monitoring"
	ActionSetupBackup     ActionType = "setup_backup"
	ActionConfigureDomain ActionType = "configure_domain"
	ActionRunScript       ActionType = "run_script"
)

type ActionStatus string

const (
	StatusPending    ActionStatus = "pending"
	StatusRunning    ActionStatus = "running"
	StatusCompleted  ActionStatus = "completed"
	StatusFailed     ActionStatus = "failed"
	StatusSkipped    ActionStatus = "skipped"
)

type BlueprintTemplate struct {
	ID          string          `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Category    string          `json:"category" db:"category"`
	Version     string          `json:"version" db:"version"`
	Icon        string          `json:"icon" db:"icon"`
	Actions     json.RawMessage `json:"actions" db:"actions"`
	IsBuiltin   bool            `json:"is_builtin" db:"is_builtin"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

type BlueprintAction struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        ActionType             `json:"type"`
	Description string                 `json:"description"`
	ServerRef   string                 `json:"server_ref"`
	DependsOn   []string               `json:"depends_on,omitempty"`
	Config      map[string]interface{} `json:"config"`
	Timeout     int                    `json:"timeout"`
}

type BlueprintInstance struct {
	ID          string          `json:"id" db:"id"`
	TemplateID  string          `json:"template_id" db:"template_id"`
	Name        string          `json:"name" db:"name"`
	Status      string          `json:"status" db:"status"`
	Actions     json.RawMessage `json:"actions" db:"actions"`
	Results     json.RawMessage `json:"results" db:"results"`
	TotalSteps  int             `json:"total_steps" db:"total_steps"`
	CurrentStep int             `json:"current_step" db:"current_step"`
	ErrorMessage string         `json:"error_message,omitempty" db:"error_message"`
	StartedAt   *time.Time      `json:"started_at,omitempty" db:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty" db:"completed_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

type ActionResult struct {
	ActionID string       `json:"action_id"`
	Status   ActionStatus `json:"status"`
	Output   string       `json:"output,omitempty"`
	Error    string       `json:"error,omitempty"`
	Duration string       `json:"duration,omitempty"`
}

type WorkflowEngine struct {
	db        *sqlx.DB
	submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)
}

func NewWorkflowEngine(db *sqlx.DB, submitJob func(jobType, entityType, entityID, serverID string, payload interface{}) (string, error)) *WorkflowEngine {
	db.Exec(`CREATE TABLE IF NOT EXISTS blueprint_templates (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		description TEXT DEFAULT '',
		category VARCHAR(50) DEFAULT 'general',
		version VARCHAR(20) DEFAULT '1.0',
		icon VARCHAR(50) DEFAULT 'layers',
		actions JSONB NOT NULL DEFAULT '[]',
		is_builtin BOOLEAN DEFAULT false,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	db.Exec(`CREATE TABLE IF NOT EXISTS blueprint_instances (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		template_id UUID REFERENCES blueprint_templates(id),
		name VARCHAR(255) NOT NULL,
		status VARCHAR(20) DEFAULT 'pending',
		actions JSONB DEFAULT '[]',
		results JSONB DEFAULT '[]',
		total_steps INT DEFAULT 0,
		current_step INT DEFAULT 0,
		error_message TEXT DEFAULT '',
		started_at TIMESTAMPTZ,
		completed_at TIMESTAMPTZ,
		created_at TIMESTAMPTZ DEFAULT NOW()
	)`)

	engine := &WorkflowEngine{db: db, submitJob: submitJob}
	engine.seedBuiltinTemplates()
	return engine
}

func (we *WorkflowEngine) seedBuiltinTemplates() {
	var count int
	we.db.Get(&count, `SELECT COUNT(*) FROM blueprint_templates WHERE is_builtin=true`)
	if count > 0 {
		return
	}

	templates := []BlueprintTemplate{
		{
			Name: "Trading Company Infrastructure", Description: "Complete trading company setup: 3 servers, PM2, Redis, MariaDB, Cloudflare tunnel, SSL, monitoring, backups, deployment pipeline",
			Category: "trading", Version: "1.0", Icon: "trending-up", IsBuiltin: true,
			Actions: mustMarshal([]BlueprintAction{
				{ID: "srv1", Name: "Provision Server 1 (Trading Engine)", Type: ActionProvisionServer, Description: "Primary trading engine server", ServerRef: "server-1", Config: map[string]interface{}{"cpu": 8, "ram": "32GB", "disk": "200GB", "os": "ubuntu-24.04"}},
				{ID: "srv2", Name: "Provision Server 2 (Database)", Type: ActionProvisionServer, Description: "Dedicated database server", ServerRef: "server-2", Config: map[string]interface{}{"cpu": 4, "ram": "16GB", "disk": "500GB", "os": "ubuntu-24.04"}},
				{ID: "srv3", Name: "Provision Server 3 (Web/Monitoring)", Type: ActionProvisionServer, Description: "Web frontend and monitoring server", ServerRef: "server-3", Config: map[string]interface{}{"cpu": 4, "ram": "8GB", "disk": "100GB", "os": "ubuntu-24.04"}},
				{ID: "pm2", Name: "Install PM2 on all servers", Type: ActionInstallService, DependsOn: []string{"srv1", "srv2", "srv3"}, Description: "Install PM2 process manager on all 3 servers", Config: map[string]interface{}{"package": "pm2", "servers": []string{"server-1", "server-2", "server-3"}}},
				{ID: "redis", Name: "Deploy Redis", Type: ActionInstallService, DependsOn: []string{"srv2"}, Description: "Redis cache on database server", Config: map[string]interface{}{"item_id": "redis", "server_id": "server-2"}},
				{ID: "mariadb", Name: "Deploy MariaDB", Type: ActionInstallService, DependsOn: []string{"srv2"}, Description: "MariaDB on database server", Config: map[string]interface{}{"item_id": "mariadb", "server_id": "server-2"}},
				{ID: "cf-tunnel", Name: "Setup Cloudflare Tunnel", Type: ActionCreateTunnel, DependsOn: []string{"srv1", "srv2", "srv3"}, Description: "Secure tunnels for all servers", Config: map[string]interface{}{"type": "cloudflare", "servers": []string{"server-1", "server-2", "server-3"}}},
				{ID: "ssl", Name: "Configure SSL Certificates", Type: ActionConfigureSSL, DependsOn: []string{"cf-tunnel"}, Description: "Auto SSL via LetsEncrypt", Config: map[string]interface{}{"provider": "letsencrypt", "domains": []string{"trading.algoiq.com", "api.algoiq.com", "db.algoiq.com"}}},
				{ID: "monitoring", Name: "Setup Monitoring Stack", Type: ActionSetupMonitoring, DependsOn: []string{"srv3"}, Description: "Prometheus + Grafana + Node Exporter", Config: map[string]interface{}{"items": []string{"prometheus", "grafana", "node-exporter"}, "server_id": "server-3"}},
				{ID: "backup", Name: "Configure Automated Backups", Type: ActionSetupBackup, DependsOn: []string{"mariadb", "redis"}, Description: "Daily backups with 7-day retention", Config: map[string]interface{}{"schedule": "0 2 * * *", "retention": "7d", "targets": []string{"mariadb", "redis"}}},
				{ID: "pipeline", Name: "Setup Deployment Pipeline", Type: ActionDeployApp, DependsOn: []string{"pm2", "ssl"}, Description: "CI/CD pipeline with blue-green deployment", Config: map[string]interface{}{"type": "github_actions", "strategy": "blue_green"}},
			}),
		},
		{
			Name: "Web Application Stack", Description: "Standard web stack: 2 servers, NGINX, Node.js, PostgreSQL, SSL, monitoring",
			Category: "web", Version: "1.0", Icon: "globe", IsBuiltin: true,
			Actions: mustMarshal([]BlueprintAction{
				{ID: "srv1", Name: "Provision App Server", Type: ActionProvisionServer, Config: map[string]interface{}{"cpu": 4, "ram": "8GB", "disk": "100GB"}},
				{ID: "srv2", Name: "Provision DB Server", Type: ActionProvisionServer, Config: map[string]interface{}{"cpu": 2, "ram": "8GB", "disk": "200GB"}},
				{ID: "nginx", Name: "Install NGINX", Type: ActionInstallService, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"item_id": "nginx", "server_id": "server-1"}},
				{ID: "postgres", Name: "Deploy PostgreSQL", Type: ActionInstallService, DependsOn: []string{"srv2"}, Config: map[string]interface{}{"item_id": "postgresql", "server_id": "server-2"}},
				{ID: "ssl", Name: "Configure SSL", Type: ActionConfigureSSL, DependsOn: []string{"nginx"}, Config: map[string]interface{}{"provider": "letsencrypt"}},
				{ID: "monitoring", Name: "Setup Monitoring", Type: ActionSetupMonitoring, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"items": []string{"prometheus", "grafana"}}},
				{ID: "backup", Name: "Setup Backups", Type: ActionSetupBackup, DependsOn: []string{"postgres"}, Config: map[string]interface{}{"schedule": "0 1 * * *", "retention": "14d"}},
			}),
		},
		{
			Name: "Microservices Platform", Description: "Kafka + 3 microservices + Redis + PostgreSQL + monitoring",
			Category: "microservices", Version: "1.0", Icon: "git-branch", IsBuiltin: true,
			Actions: mustMarshal([]BlueprintAction{
				{ID: "srv1", Name: "Provision Infrastructure Server", Type: ActionProvisionServer, Config: map[string]interface{}{"cpu": 8, "ram": "32GB", "disk": "300GB"}},
				{ID: "kafka", Name: "Deploy Kafka", Type: ActionInstallService, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"item_id": "kafka", "server_id": "server-1"}},
				{ID: "redis", Name: "Deploy Redis", Type: ActionInstallService, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"item_id": "redis", "server_id": "server-1"}},
				{ID: "postgres", Name: "Deploy PostgreSQL", Type: ActionInstallService, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"item_id": "postgresql", "server_id": "server-1"}},
				{ID: "monitoring", Name: "Setup Full Observability", Type: ActionSetupMonitoring, DependsOn: []string{"srv1"}, Config: map[string]interface{}{"items": []string{"prometheus", "grafana", "loki", "tempo", "jaeger"}}},
			}),
		},
	}

	for _, t := range templates {
		we.db.Exec(`INSERT INTO blueprint_templates (name, description, category, version, icon, actions, is_builtin) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			t.Name, t.Description, t.Category, t.Version, t.Icon, t.Actions, t.IsBuiltin)
	}

	log.Info().Int("templates", len(templates)).Msg("builtin blueprint templates seeded")
}

func (we *WorkflowEngine) ListTemplates(category string) ([]BlueprintTemplate, error) {
	var templates []BlueprintTemplate
	query := `SELECT * FROM blueprint_templates`
	args := []interface{}{}
	if category != "" {
		query += ` WHERE category = $1`
		args = append(args, category)
	}
	query += ` ORDER BY is_builtin DESC, created_at DESC`
	err := we.db.Select(&templates, query, args...)
	return templates, err
}

func (we *WorkflowEngine) GetTemplate(id string) (*BlueprintTemplate, error) {
	var t BlueprintTemplate
	err := we.db.Get(&t, `SELECT * FROM blueprint_templates WHERE id = $1`, id)
	return &t, err
}

func (we *WorkflowEngine) Execute(templateID, instanceName string) (*BlueprintInstance, error) {
	tmpl, err := we.GetTemplate(templateID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	var actions []BlueprintAction
	json.Unmarshal(tmpl.Actions, &actions)

	now := time.Now()
	inst := &BlueprintInstance{
		TemplateID: templateID,
		Name:       instanceName,
		Status:     "running",
		Actions:    tmpl.Actions,
		Results:    json.RawMessage("[]"),
		TotalSteps: len(actions),
		CurrentStep: 0,
		StartedAt:  &now,
	}

	we.db.Get(inst, `INSERT INTO blueprint_instances (template_id, name, status, actions, results, total_steps, current_step, started_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING *`,
		inst.TemplateID, inst.Name, inst.Status, inst.Actions, inst.Results, inst.TotalSteps, inst.CurrentStep, inst.StartedAt)

	go we.executeWorkflow(inst, actions)

	return inst, nil
}

func (we *WorkflowEngine) executeWorkflow(inst *BlueprintInstance, actions []BlueprintAction) {
	completed := map[string]bool{}
	results := []ActionResult{}

	for step := 0; step < len(actions); step++ {
		// Find next ready action (all dependencies completed)
		var next *BlueprintAction
		for i := range actions {
			if completed[actions[i].ID] {
				continue
			}
			depsMet := true
			for _, dep := range actions[i].DependsOn {
				if !completed[dep] {
					depsMet = false
					break
				}
			}
			if depsMet {
				next = &actions[i]
				break
			}
		}

		if next == nil {
			// Check if there are remaining blocked actions
			remaining := 0
			for i := range actions {
				if !completed[actions[i].ID] {
					remaining++
				}
			}
			if remaining == 0 {
				break
			}
			log.Warn().Str("instance", inst.ID).Int("remaining", remaining).Msg("workflow blocked — some dependencies unsatisfied")
			break
		}

		start := time.Now()
		log.Info().Str("action", next.Name).Str("instance", inst.ID).Msg("executing blueprint action")

		result := ActionResult{ActionID: next.ID, Status: StatusRunning}
		err := we.executeAction(next)

		if err != nil {
			result.Status = StatusFailed
			result.Error = err.Error()
			results = append(results, result)
			completed[next.ID] = true

			we.db.Exec(`UPDATE blueprint_instances SET status='failed', current_step=$1, results=$2, error_message=$3 WHERE id=$4`,
				step+1, mustMarshal(results), err.Error(), inst.ID)
			log.Error().Err(err).Str("instance", inst.ID).Str("action", next.Name).Msg("blueprint action failed")
			return
		}

		result.Status = StatusCompleted
		result.Duration = time.Since(start).String()
		results = append(results, result)
		completed[next.ID] = true

		we.db.Exec(`UPDATE blueprint_instances SET current_step=$1, results=$2 WHERE id=$3`,
			step+1, mustMarshal(results), inst.ID)
	}

	now := time.Now()
	we.db.Exec(`UPDATE blueprint_instances SET status='completed', completed_at=$1 WHERE id=$2`, now, inst.ID)
	log.Info().Str("instance", inst.ID).Int("steps", len(results)).Msg("blueprint completed")
}

func (we *WorkflowEngine) executeAction(action *BlueprintAction) error {
	switch action.Type {
	case ActionProvisionServer:
		log.Info().Str("server", action.ServerRef).Msg("provisioning server")
	case ActionInstallService:
		itemID, _ := action.Config["item_id"].(string)
		serverID, _ := action.Config["server_id"].(string)
		if itemID != "" {
			we.submitJob("deploy", "marketplace_item", itemID, serverID, map[string]string{"item_id": itemID, "server_id": serverID})
		}
	case ActionDeployApp:
		log.Info().Str("action", action.Name).Msg("deploying application")
	case ActionCreateTunnel:
		tunnelType, _ := action.Config["type"].(string)
		log.Info().Str("type", tunnelType).Msg("creating tunnel")
	case ActionConfigureSSL:
		provider, _ := action.Config["provider"].(string)
		log.Info().Str("provider", provider).Msg("configuring SSL")
	case ActionSetupMonitoring:
		items, _ := action.Config["items"].([]interface{})
		for _, item := range items {
			if s, ok := item.(string); ok {
				serverID, _ := action.Config["server_id"].(string)
				we.submitJob("deploy", "marketplace_item", s, serverID, map[string]string{"item_id": s})
			}
		}
	case ActionSetupBackup:
		log.Info().Str("action", action.Name).Msg("setting up backups")
	case ActionRunScript:
		log.Info().Str("action", action.Name).Msg("running script")
	}
	time.Sleep(200 * time.Millisecond)
	return nil
}

func (we *WorkflowEngine) GetInstance(id string) (*BlueprintInstance, error) {
	var inst BlueprintInstance
	err := we.db.Get(&inst, `SELECT * FROM blueprint_instances WHERE id = $1`, id)
	return &inst, err
}

func (we *WorkflowEngine) ListInstances(limit int) ([]BlueprintInstance, error) {
	if limit == 0 {
		limit = 30
	}
	var instances []BlueprintInstance
	err := we.db.Select(&instances, `SELECT * FROM blueprint_instances ORDER BY created_at DESC LIMIT $1`, limit)
	return instances, err
}

func (we *WorkflowEngine) GetInstanceProgress(id string) (map[string]interface{}, error) {
	inst, err := we.GetInstance(id)
	if err != nil {
		return nil, err
	}

	var results []ActionResult
	json.Unmarshal(inst.Results, &results)

	completed := 0
	failed := 0
	for _, r := range results {
		if r.Status == StatusCompleted {
			completed++
		} else if r.Status == StatusFailed {
			failed++
		}
	}

	return map[string]interface{}{
		"instance_id":  inst.ID,
		"name":         inst.Name,
		"status":       inst.Status,
		"total_steps":  inst.TotalSteps,
		"current_step": inst.CurrentStep,
		"completed":    completed,
		"failed":       failed,
		"progress_pct": float64(inst.CurrentStep) / float64(inst.TotalSteps) * 100,
		"results":      results,
	}, nil
}

func mustMarshal(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
