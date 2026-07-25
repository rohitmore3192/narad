package tunnel

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type SSHPlugin struct{}

func NewSSHPlugin() *SSHPlugin             { return &SSHPlugin{} }
func (p *SSHPlugin) Name() string          { return "ssh" }
func (p *SSHPlugin) Version() string       { return "1.0.0" }
func (p *SSHPlugin) Category() ral.PluginCategory { return ral.CategoryTunnel }

func (p *SSHPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{ral.CapStart, ral.CapStop, ral.CapRestart, ral.CapHealth, ral.CapMetrics, ral.CapConfig}
}

func (p *SSHPlugin) CanManage(string) bool                       { return false }
func (p *SSHPlugin) DetectRuntime(string) (*ral.RuntimeInfo, error) { return nil, nil }
func (p *SSHPlugin) Create(ctx context.Context, m ral.EntityManifest) (ral.ManagedEntity, error) {
	return &sshEntity{name: m.Name, config: m}, nil
}
func (p *SSHPlugin) Adopt(ctx context.Context, id string) (ral.ManagedEntity, error) {
	return &sshEntity{name: id}, nil
}

type sshEntity struct {
	name   string
	config ral.EntityManifest
	pid    int
}

func (e *sshEntity) ID() string              { return e.name }
func (e *sshEntity) Name() string            { return e.name }
func (e *sshEntity) Type() ral.EntityType    { return ral.TypeTunnel }
func (e *sshEntity) Runtime() string         { return "ssh" }

func (e *sshEntity) Start(ctx context.Context) error {
	args := []string{"-N", "-R", fmt.Sprintf("0:localhost:22")}
	if e.config.Networking.Domain != "" {
		args = []string{"-N", "-R", fmt.Sprintf("%s:0:localhost:22", e.config.Networking.Domain)}
	}

	cmd := exec.Command("ssh", args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ssh tunnel start: %w", err)
	}
	e.pid = cmd.Process.Pid
	log.Info().Str("tunnel", e.name).Int("pid", e.pid).Msg("SSH tunnel started")
	return nil
}

func (e *sshEntity) Stop(ctx context.Context) error {
	if e.pid > 0 {
		return exec.Command("kill", fmt.Sprintf("%d", e.pid)).Run()
	}
	exec.Command("pkill", "-f", "ssh.*-R.*"+e.name).Run()
	return nil
}

func (e *sshEntity) Restart(ctx context.Context) error { e.Stop(ctx); return e.Start(ctx) }

func (e *sshEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, _ := exec.Command("pgrep", "-f", "ssh.*-R").Output()
	healthy := strings.TrimSpace(string(out)) != ""
	state := "stopped"
	if healthy { state = "established" }
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *sshEntity) Deploy(ctx context.Context, rq ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{Version: "ssh", Status: "deployed"}, nil
}
func (e *sshEntity) Rollback(ctx context.Context, v string) error                  { return nil }
func (e *sshEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) { return nil, nil }
func (e *sshEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	return &ral.HealthReport{Status: s.State, Score: 100}, nil
}
func (e *sshEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error)     { return &ral.MetricsSnapshot{}, nil }
func (e *sshEntity) Logs(ctx context.Context, o ral.LogOptions) ([]ral.LogEntry, error) { return nil, nil }
func (e *sshEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error)           { return ral.ConfigMap{"type": "ssh"}, nil }
func (e *sshEntity) UpdateConfig(ctx context.Context, c ral.ConfigMap) error        { return nil }
func (e *sshEntity) EnvVars(ctx context.Context) (map[string]string, error)         { return nil, nil }
func (e *sshEntity) Ports(ctx context.Context) ([]ral.PortBinding, error)           { return nil, nil }
func (e *sshEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error)       { return &ral.ResourceUsage{}, nil }
func (e *sshEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error)      { return nil, nil }
func (e *sshEntity) Backup(ctx context.Context, o ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "ssh-backup"}, nil
}
func (e *sshEntity) Restore(ctx context.Context, id string) error                   { return nil }
func (e *sshEntity) SSL(ctx context.Context) (*ral.SSLBinding, error)                { return &ral.SSLBinding{}, nil }
func (e *sshEntity) BindSSL(ctx context.Context, c ral.Certificate) error            { return nil }
func (e *sshEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 5, CooldownSeconds: 30, Strategy: "failover"}
}
