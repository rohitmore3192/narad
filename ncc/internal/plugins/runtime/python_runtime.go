package runtime

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type PythonRuntimePlugin struct{}

func NewPythonRuntimePlugin() *PythonRuntimePlugin {
	return &PythonRuntimePlugin{}
}

func (p *PythonRuntimePlugin) Name() string                 { return "python" }
func (p *PythonRuntimePlugin) Version() string              { return "1.0.0" }
func (p *PythonRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *PythonRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *PythonRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "requirements.txt") ||
		ral.FileExists(path, "pyproject.toml") ||
		ral.FileExists(path, "Pipfile")
}

func (p *PythonRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	info := &ral.RuntimeInfo{
		Runtime:  "python",
		Language: "python",
		Ports:    []int{5000},
		EnvFiles: []string{".env"},
	}

	framework := "python"
	startCmd := "python app.py"
	buildCmd := ""

	if ral.FileExists(path, "requirements.txt") {
		data, err := ral.ReadFile(path, "requirements.txt")
		if err == nil {
			lower := strings.ToLower(data)
			if strings.Contains(lower, "flask") {
				framework = "flask"
				startCmd = "flask run --host=0.0.0.0"
				info.Ports = []int{5000}
			} else if strings.Contains(lower, "django") {
				framework = "django"
				startCmd = "python manage.py runserver 0.0.0.0:8000"
				info.Ports = []int{8000}
			} else if strings.Contains(lower, "fastapi") {
				framework = "fastapi"
				startCmd = "uvicorn main:app --host 0.0.0.0 --port 8000"
				info.Ports = []int{8000}
			}

			var deps []string
			for _, line := range strings.Split(data, "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "#") {
					deps = append(deps, line)
				}
			}
			info.Dependencies = deps
		}
	}

	if ral.FileExists(path, "pyproject.toml") {
		data, err := ral.ReadFile(path, "pyproject.toml")
		if err == nil {
			lower := strings.ToLower(data)
			if strings.Contains(lower, "flask") && framework == "python" {
				framework = "flask"
				startCmd = "flask run --host=0.0.0.0"
				info.Ports = []int{5000}
			}
			if strings.Contains(lower, "django") && framework == "python" {
				framework = "django"
				startCmd = "python manage.py runserver 0.0.0.0:8000"
				info.Ports = []int{8000}
			}
			if strings.Contains(lower, "fastapi") && framework == "python" {
				framework = "fastapi"
				startCmd = "uvicorn main:app --host 0.0.0.0 --port 8000"
				info.Ports = []int{8000}
			}
		}
	}

	// Pipfile detection
	if ral.FileExists(path, "Pipfile") {
		data, err := ral.ReadFile(path, "Pipfile")
		if err == nil {
			lower := strings.ToLower(data)
			if strings.Contains(lower, "flask") && framework == "python" {
				framework = "flask"
				startCmd = "pipenv run flask run --host=0.0.0.0"
			}
			if strings.Contains(lower, "django") && framework == "python" {
				framework = "django"
				startCmd = "pipenv run python manage.py runserver 0.0.0.0:8000"
			}
			if strings.Contains(lower, "fastapi") && framework == "python" {
				framework = "fastapi"
				startCmd = "pipenv run uvicorn main:app --host 0.0.0.0 --port 8000"
			}
		}
	}

	info.Framework = framework
	info.StartCommand = startCmd
	info.BuildCommand = buildCmd

	version := "unknown"
	out, err := exec.Command("python", "--version").Output()
	if err == nil {
		parts := strings.Split(strings.TrimSpace(string(out)), " ")
		if len(parts) >= 2 {
			version = parts[1]
		}
	}
	info.Version = version

	return info, nil
}

func (p *PythonRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &pythonEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *PythonRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &pythonEntity{name: resourceID}, nil
}

type pythonEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *pythonEntity) ID() string             { return e.name }
func (e *pythonEntity) Name() string           { return e.name }
func (e *pythonEntity) Type() ral.EntityType   { return ral.TypeApplication }
func (e *pythonEntity) Runtime() string        { return "python" }

func (e *pythonEntity) Start(ctx context.Context) error {
	return pm2Cmd("start", e.name)
}

func (e *pythonEntity) Stop(ctx context.Context) error {
	return pm2Cmd("stop", e.name)
}

func (e *pythonEntity) Restart(ctx context.Context) error {
	return pm2Cmd("restart", e.name)
}

func (e *pythonEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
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

func (e *pythonEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying python entity")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *pythonEntity) Rollback(ctx context.Context, version string) error {
	log.Info().Str("entity", e.name).Str("version", version).Msg("rollback")
	return nil
}

func (e *pythonEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *pythonEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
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

func (e *pythonEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *pythonEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *pythonEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "python", "manager": "pm2"}, nil
}

func (e *pythonEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *pythonEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *pythonEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *pythonEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *pythonEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *pythonEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "python-backup"}, nil
}

func (e *pythonEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *pythonEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{}, nil
}

func (e *pythonEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *pythonEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}
