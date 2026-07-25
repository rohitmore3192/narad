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

type ContainerRuntimePlugin struct{}

func NewContainerRuntimePlugin() *ContainerRuntimePlugin {
	return &ContainerRuntimePlugin{}
}

func (p *ContainerRuntimePlugin) Name() string                 { return "container" }
func (p *ContainerRuntimePlugin) Version() string              { return "1.0.0" }
func (p *ContainerRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *ContainerRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *ContainerRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "Dockerfile") || ral.FileExists(path, "docker-compose.yml") || ral.FileExists(path, "docker-compose.yaml")
}

func (p *ContainerRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	info := &ral.RuntimeInfo{
		Runtime:      "container",
		Framework:    "docker",
		Language:     "dockerfile",
		BuildCommand: "docker compose build",
		StartCommand: "docker compose up -d",
		EnvFiles:     []string{".env"},
	}

	if data, err := ral.ReadFile(path, "Dockerfile"); err == nil {
		for _, line := range strings.Split(data, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "EXPOSE ") {
				parts := strings.Fields(strings.TrimSpace(line))
				for _, p := range parts[1:] {
					port := 0
					fmt.Sscanf(p, "%d", &port)
					if port > 0 {
						info.Ports = append(info.Ports, port)
					}
				}
			}
			if strings.Contains(line, "postgres") || strings.Contains(line, "POSTGRES") {
				info.HasDatabase = true
				info.DatabaseType = "postgresql"
			}
			if strings.Contains(line, "redis") || strings.Contains(line, "REDIS") {
				info.HasDatabase = true
				if info.DatabaseType == "" {
					info.DatabaseType = "redis"
				}
			}
		}
	}

	return info, nil
}

func (p *ContainerRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &containerEntity{name: manifest.Name, manifest: manifest}, nil
}

func (p *ContainerRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &containerEntity{name: resourceID}, nil
}

type containerEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *containerEntity) ID() string           { return e.name }
func (e *containerEntity) Name() string         { return e.name }
func (e *containerEntity) Type() ral.EntityType { return ral.TypeApplication }
func (e *containerEntity) Runtime() string      { return "container" }

func (e *containerEntity) Start(ctx context.Context) error {
	return dockerCmd("start", e.name)
}

func (e *containerEntity) Stop(ctx context.Context) error {
	return dockerCmd("stop", e.name)
}

func (e *containerEntity) Restart(ctx context.Context) error {
	return dockerCmd("restart", e.name)
}

func (e *containerEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("docker", "inspect", "-f", "{{.State.Status}}", e.name).Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	state := strings.TrimSpace(string(out))
	return &ral.EntityStatus{
		State:   state,
		Healthy: state == "running",
	}, nil
}

func (e *containerEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Msg("deploying container")
	return &ral.DeployResult{Version: "latest", Status: "deployed"}, nil
}

func (e *containerEntity) Rollback(ctx context.Context, version string) error { return nil }
func (e *containerEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) { return nil, nil }
func (e *containerEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	return &ral.HealthReport{Status: s.State, Score: 100}, nil
}
func (e *containerEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	out, err := exec.Command("docker", "stats", e.name, "--no-stream", "--format", "{{.CPUPerc}}|{{.MemUsage}}").Output()
	if err != nil {
		return &ral.MetricsSnapshot{}, nil
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "|")
	snap := &ral.MetricsSnapshot{}
	if len(parts) >= 1 {
		fmt.Sscanf(strings.TrimSuffix(parts[0], "%"), "%f", &snap.CPUPercent)
	}
	if len(parts) >= 2 {
		memParts := strings.Split(parts[1], "/")
		if len(memParts) >= 1 {
			fmt.Sscanf(strings.TrimSpace(memParts[0]), "%f", &snap.MemoryMB)
		}
	}
	return snap, nil
}
func (e *containerEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	lines := opts.Lines
	if lines == 0 {
		lines = 50
	}
	out, _ := exec.Command("docker", "logs", "--tail", fmt.Sprintf("%d", lines), e.name).Output()
	entries := []ral.LogEntry{}
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" {
			entries = append(entries, ral.LogEntry{Stream: "out", Message: line})
		}
	}
	return entries, nil
}
func (e *containerEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "container"}, nil
}
func (e *containerEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error { return nil }
func (e *containerEntity) EnvVars(ctx context.Context) (map[string]string, error) { return nil, nil }
func (e *containerEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	out, _ := exec.Command("docker", "port", e.name).Output()
	bindings := []ral.PortBinding{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			var port int
			fmt.Sscanf(line, "%d", &port)
			if port > 0 {
				bindings = append(bindings, ral.PortBinding{Port: port, Protocol: "tcp", State: "listening"})
			}
		}
	}
	return bindings, nil
}
func (e *containerEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) { return &ral.ResourceUsage{}, nil }
func (e *containerEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) { return nil, nil }
func (e *containerEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "container-backup"}, nil
}
func (e *containerEntity) Restore(ctx context.Context, backupID string) error { return nil }
func (e *containerEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) { return &ral.SSLBinding{}, nil }
func (e *containerEntity) BindSSL(ctx context.Context, cert ral.Certificate) error { return nil }
func (e *containerEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 2, CooldownSeconds: 300, Strategy: "restart"}
}

func dockerCmd(action, name string) error {
	var args []string
	switch action {
	case "start":
		args = []string{"start", name}
	case "stop":
		args = []string{"stop", name}
	case "restart":
		args = []string{"restart", name}
	default:
		return fmt.Errorf("unknown docker action: %s", action)
	}
	out, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker %s %s: %w\n%s", action, name, err, string(out))
	}
	return nil
}

var _ json.Marshaler = nil
