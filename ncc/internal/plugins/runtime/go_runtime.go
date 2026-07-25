package runtime

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type GoRuntimePlugin struct{}

func NewGoRuntimePlugin() *GoRuntimePlugin {
	return &GoRuntimePlugin{}
}

func (p *GoRuntimePlugin) Name() string                 { return "go" }
func (p *GoRuntimePlugin) Version() string              { return "1.0.0" }
func (p *GoRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *GoRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *GoRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "go.mod")
}

func (p *GoRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	info := &ral.RuntimeInfo{
		Runtime:      "go",
		Framework:    "go",
		Language:     "go",
		Ports:        []int{8080},
		EnvFiles:     []string{".env"},
		BuildCommand: "go build -o app .",
		StartCommand: "./app",
	}

	data, err := ral.ReadFile(path, "go.mod")
	if err == nil {
		lines := strings.Split(data, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "module ") {
				_ = line
			}
			if strings.HasPrefix(line, "go ") {
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					info.Version = parts[1]
				}
			}
			if strings.Contains(line, "github.com/gin-gonic/gin") {
				info.Framework = "gin"
				info.Ports = []int{8080}
			}
			if strings.Contains(line, "github.com/gofiber/fiber") {
				info.Framework = "fiber"
				info.Ports = []int{3000}
			}
			if strings.Contains(line, "github.com/labstack/echo") {
				info.Framework = "echo"
				info.Ports = []int{1323}
			}
			if strings.Contains(line, "github.com/go-chi/chi") {
				info.Framework = "chi"
				info.Ports = []int{8080}
			}
			if strings.Contains(line, "net/http") && info.Framework == "go" {
				info.Framework = "net-http"
			}
		}
	}

	if info.Version == "" {
		out, err := exec.Command("go", "version").Output()
		if err == nil {
			versionStr := string(out)
			parts := strings.Fields(versionStr)
			if len(parts) >= 3 {
				info.Version = strings.TrimPrefix(parts[2], "go")
			}
		}
		if info.Version == "" {
			info.Version = "1.23"
		}
	}

	return info, nil
}

func (p *GoRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &goEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *GoRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &goEntity{name: resourceID}, nil
}

type goEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *goEntity) ID() string             { return e.name }
func (e *goEntity) Name() string           { return e.name }
func (e *goEntity) Type() ral.EntityType   { return ral.TypeApplication }
func (e *goEntity) Runtime() string        { return "go" }

func (e *goEntity) Start(ctx context.Context) error {
	return pm2Cmd("start", e.name)
}

func (e *goEntity) Stop(ctx context.Context) error {
	return pm2Cmd("stop", e.name)
}

func (e *goEntity) Restart(ctx context.Context) error {
	return pm2Cmd("restart", e.name)
}

func (e *goEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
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

func (e *goEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying go entity")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *goEntity) Rollback(ctx context.Context, version string) error {
	log.Info().Str("entity", e.name).Str("version", version).Msg("rollback")
	return nil
}

func (e *goEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *goEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	status, _ := e.Status(ctx)
	score := 0
	if status.Healthy {
		score = 100
	}
	return &ral.HealthReport{
		Status: status.State,
		Score:  score,
	}, nil
}

func (e *goEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *goEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *goEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "go", "manager": "pm2"}, nil
}

func (e *goEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *goEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *goEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *goEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *goEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *goEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "go-backup"}, nil
}

func (e *goEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *goEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{}, nil
}

func (e *goEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *goEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}
