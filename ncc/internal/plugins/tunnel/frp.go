package tunnel

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type FRPPlugin struct{}

func NewFRPPlugin() *FRPPlugin { return &FRPPlugin{} }
func (p *FRPPlugin) Name() string    { return "frp" }
func (p *FRPPlugin) Version() string { return "1.0.0" }
func (p *FRPPlugin) Category() ral.PluginCategory { return ral.CategoryTunnel }

func (p *FRPPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{ral.CapStart, ral.CapStop, ral.CapHealth}
}

func (p *FRPPlugin) CanManage(path string) bool { return false }
func (p *FRPPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) { return nil, nil }

func (p *FRPPlugin) Create(ctx context.Context, m ral.EntityManifest) (ral.ManagedEntity, error) {
	return &frpEntity{name: m.Name, manifest: m}, nil
}

func (p *FRPPlugin) Adopt(ctx context.Context, id string) (ral.ManagedEntity, error) {
	return &frpEntity{name: id}, nil
}

type frpEntity struct {
	name     string
	manifest ral.EntityManifest
	cmd      *exec.Cmd
}

func (e *frpEntity) ID() string              { return e.name }
func (e *frpEntity) Name() string            { return e.name }
func (e *frpEntity) Type() ral.EntityType    { return ral.TypeTunnel }
func (e *frpEntity) Runtime() string         { return "frp" }

func (e *frpEntity) Start(ctx context.Context) error {
	e.cmd = exec.Command("frpc", "-c", "config.ini")
	out, err := e.cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("frpc start: %w\n%s", err, out)
	}
	log.Info().Str("entity", e.name).Msg("FRP client started")
	return nil
}

func (e *frpEntity) Stop(ctx context.Context) error {
	if e.cmd != nil && e.cmd.Process != nil {
		err := e.cmd.Process.Kill()
		if err != nil {
			return fmt.Errorf("frpc stop: %w", err)
		}
		log.Info().Str("entity", e.name).Msg("FRP client stopped")
	}
	return nil
}

func (e *frpEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *frpEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("frpc", "status", "-c", "config.ini").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "running")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *frpEntity) Deploy(ctx context.Context, rq ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *frpEntity) Rollback(ctx context.Context, v string) error { return nil }
func (e *frpEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) { return nil, nil }

func (e *frpEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *frpEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *frpEntity) Logs(ctx context.Context, o ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *frpEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "frp", "config_file": "config.ini"}, nil
}

func (e *frpEntity) UpdateConfig(ctx context.Context, c ral.ConfigMap) error { return nil }
func (e *frpEntity) EnvVars(ctx context.Context) (map[string]string, error) { return nil, nil }
func (e *frpEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) { return nil, nil }
func (e *frpEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) { return &ral.ResourceUsage{}, nil }
func (e *frpEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) { return nil, nil }
func (e *frpEntity) Backup(ctx context.Context, o ral.BackupOptions) (*ral.BackupResult, error) { return nil, nil }
func (e *frpEntity) Restore(ctx context.Context, id string) error { return nil }
func (e *frpEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) { return nil, nil }
func (e *frpEntity) BindSSL(ctx context.Context, c ral.Certificate) error { return nil }

func (e *frpEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 5, CooldownSeconds: 60, Strategy: "restart"}
}
