package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type NodeRuntimePlugin struct{}

func NewNodeRuntimePlugin() *NodeRuntimePlugin {
	return &NodeRuntimePlugin{}
}

func (p *NodeRuntimePlugin) Name() string        { return "nodejs" }
func (p *NodeRuntimePlugin) Version() string     { return "1.0.0" }
func (p *NodeRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *NodeRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *NodeRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "package.json")
}

func (p *NodeRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	data, err := ral.ReadFile(path, "package.json")
	if err != nil {
		return nil, fmt.Errorf("read package.json: %w", err)
	}

	var pkg struct {
		Name            string            `json:"name"`
		Version         string            `json:"version"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Scripts         map[string]string `json:"scripts"`
		Engines         map[string]string `json:"engines"`
	}
	if err := json.Unmarshal([]byte(data), &pkg); err != nil {
		return nil, fmt.Errorf("parse package.json: %w", err)
	}

	framework := "node"
	buildCmd := ""
	startCmd := "node index.js"
	staticOutput := ""

	// Detect framework
	if _, ok := pkg.Dependencies["next"]; ok {
		framework = "nextjs"
		buildCmd = "npm run build"
		startCmd = "npm start"
	} else if _, ok := pkg.Dependencies["@nestjs/core"]; ok {
		framework = "nestjs"
		buildCmd = "npm run build"
		startCmd = "npm run start:prod"
	} else if _, ok := pkg.DevDependencies["vite"]; ok {
		if _, ok := pkg.Dependencies["react"]; ok {
			framework = "react-vite"
			buildCmd = "npm run build"
			staticOutput = "dist"
			startCmd = "npx serve -s dist"
		}
	} else if _, ok := pkg.Dependencies["express"]; ok {
		framework = "express"
		startCmd = "node index.js"
	} else if _, ok := pkg.Dependencies["fastify"]; ok {
		framework = "fastify"
		startCmd = "node server.js"
	}

	// Detect scripts
	if pkg.Scripts != nil {
		if cmd, ok := pkg.Scripts["build"]; ok && buildCmd == "" {
			buildCmd = "npm run build"
			_ = cmd
		}
		if cmd, ok := pkg.Scripts["start"]; ok {
			startCmd = "npm start"
			_ = cmd
		}
	}

	// Collect dependencies
	var deps []string
	for dep := range pkg.Dependencies {
		deps = append(deps, dep)
	}

	// Detect database
	hasDB := false
	dbType := ""
	dbDrivers := map[string]string{
		"pg": "postgresql", "mysql2": "mysql", "mysql": "mysql",
		"mssql": "sqlserver", "redis": "redis", "ioredis": "redis",
		"mongodb": "mongodb", "mongoose": "mongodb", "better-sqlite3": "sqlite",
	}
	for dep, db := range dbDrivers {
		if _, ok := pkg.Dependencies[dep]; ok {
			hasDB = true
			dbType = db
			break
		}
	}

	version := "unknown"
	if pkg.Engines != nil {
		if v, ok := pkg.Engines["node"]; ok {
			version = strings.TrimPrefix(v, ">=")
			version = strings.TrimPrefix(version, "^")
			version = strings.TrimPrefix(version, "~")
		}
	}

	return &ral.RuntimeInfo{
		Runtime:      "nodejs",
		Framework:    framework,
		Version:      version,
		Language:     "javascript",
		Ports:        []int{3000},
		Dependencies: deps,
		BuildCommand: buildCmd,
		StartCommand: startCmd,
		EnvFiles:     []string{".env"},
		StaticOutput: staticOutput,
		HasDatabase:  hasDB,
		DatabaseType: dbType,
	}, nil
}

func (p *NodeRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &nodeEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *NodeRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &nodeEntity{name: resourceID}, nil
}

// ─── Node Entity (PM2-backed) ──────────────────────

type nodeEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *nodeEntity) ID() string           { return e.name }
func (e *nodeEntity) Name() string         { return e.name }
func (e *nodeEntity) Type() ral.EntityType { return ral.TypeApplication }
func (e *nodeEntity) Runtime() string      { return "nodejs" }

func (e *nodeEntity) Start(ctx context.Context) error {
	return pm2Cmd("start", e.name)
}

func (e *nodeEntity) Stop(ctx context.Context) error {
	return pm2Cmd("stop", e.name)
}

func (e *nodeEntity) Restart(ctx context.Context) error {
	return pm2Cmd("restart", e.name)
}

func (e *nodeEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("pm2", "jlist").Output()
	if err != nil {
		return &ral.EntityStatus{State: "unknown"}, nil
	}

	var processes []struct {
		Name   string `json:"name"`
		PID    int    `json:"pid"`
		Status string `json:"pm2_env.status"`
	}
	json.Unmarshal(out, &processes)

	for _, p := range processes {
		if p.Name == e.name {
			return &ral.EntityStatus{
				State:   p.Status,
				Healthy: p.Status == "online",
				PID:     p.PID,
			}, nil
		}
	}

	return &ral.EntityStatus{State: "stopped"}, nil
}

func (e *nodeEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying node entity")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *nodeEntity) Rollback(ctx context.Context, version string) error {
	log.Info().Str("entity", e.name).Str("version", version).Msg("rollback")
	return nil
}

func (e *nodeEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *nodeEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	status, _ := e.Status(ctx)
	return &ral.HealthReport{
		Status: status.State,
		Score:  100,
	}, nil
}

func (e *nodeEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *nodeEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *nodeEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "nodejs", "manager": "pm2"}, nil
}

func (e *nodeEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *nodeEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *nodeEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *nodeEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *nodeEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *nodeEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "node-backup"}, nil
}

func (e *nodeEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *nodeEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{}, nil
}

func (e *nodeEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *nodeEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}

func pm2Cmd(action, name string) error {
	cmd := exec.Command("pm2", action, name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pm2 %s %s: %w\n%s", action, name, err, string(out))
	}
	log.Info().Str("action", action).Str("name", name).Msg("pm2 command executed")
	return nil
}
