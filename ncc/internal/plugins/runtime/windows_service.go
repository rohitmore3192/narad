package runtime

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type WindowsServicePlugin struct{}

func NewWindowsServicePlugin() *WindowsServicePlugin {
	return &WindowsServicePlugin{}
}

func (p *WindowsServicePlugin) Name() string                 { return "windows-service" }
func (p *WindowsServicePlugin) Version() string              { return "1.0.0" }
func (p *WindowsServicePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *WindowsServicePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapHealth, ral.CapMetrics,
		ral.CapConfig, ral.CapAutoRepair, ral.CapMonitor,
	}
}

func (p *WindowsServicePlugin) CanManage(path string) bool { return false }

func (p *WindowsServicePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *WindowsServicePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &winSvcEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *WindowsServicePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &winSvcEntity{name: resourceID}, nil
}

type winSvcEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *winSvcEntity) ID() string             { return e.name }
func (e *winSvcEntity) Name() string           { return e.name }
func (e *winSvcEntity) Type() ral.EntityType   { return ral.TypeService }
func (e *winSvcEntity) Runtime() string        { return "windows-service" }

func (e *winSvcEntity) Start(ctx context.Context) error {
	return scCmd("start", e.name)
}

func (e *winSvcEntity) Stop(ctx context.Context) error {
	return scCmd("stop", e.name)
}

func (e *winSvcEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *winSvcEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("sc", "query", e.name).Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}

	output := string(out)
	healthy := false
	state := "unknown"

	if strings.Contains(output, "RUNNING") {
		state = "running"
		healthy = true
	} else if strings.Contains(output, "STOPPED") {
		state = "stopped"
	} else if strings.Contains(output, "START_PENDING") {
		state = "starting"
	} else if strings.Contains(output, "STOP_PENDING") {
		state = "stopping"
	} else if strings.Contains(output, "PAUSED") {
		state = "paused"
	}

	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *winSvcEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *winSvcEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *winSvcEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *winSvcEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *winSvcEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *winSvcEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *winSvcEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	out, err := exec.Command("sc", "qc", e.name).Output()
	if err != nil {
		return ral.ConfigMap{"runtime": "windows-service"}, nil
	}
	return ral.ConfigMap{"runtime": "windows-service", "config": string(out)}, nil
}

func (e *winSvcEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *winSvcEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *winSvcEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *winSvcEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *winSvcEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *winSvcEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "winsvc-backup"}, nil
}

func (e *winSvcEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *winSvcEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *winSvcEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *winSvcEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}

func scCmd(action, serviceName string) error {
	cmd := exec.Command("sc", action, serviceName)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sc %s %s: %w\n%s", action, serviceName, err, string(out))
	}
	log.Info().Str("action", action).Str("service", serviceName).Msg("windows service command executed")
	return nil
}
