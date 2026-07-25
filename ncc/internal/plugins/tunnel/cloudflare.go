package tunnel

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type CloudflarePlugin struct{}

func NewCloudflarePlugin() *CloudflarePlugin { return &CloudflarePlugin{} }
func (p *CloudflarePlugin) Name() string     { return "cloudflare" }
func (p *CloudflarePlugin) Version() string  { return "1.0.0" }
func (p *CloudflarePlugin) Category() ral.PluginCategory { return ral.CategoryTunnel }
func (p *CloudflarePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{ral.CapStart, ral.CapStop, ral.CapHealth}
}
func (p *CloudflarePlugin) CanManage(string) bool { return false }
func (p *CloudflarePlugin) DetectRuntime(string) (*ral.RuntimeInfo, error) { return nil, nil }
func (p *CloudflarePlugin) Create(ctx context.Context, m ral.EntityManifest) (ral.ManagedEntity, error) {
	return &cfEntity{name: m.Name}, nil
}
func (p *CloudflarePlugin) Adopt(ctx context.Context, id string) (ral.ManagedEntity, error) { return &cfEntity{name: id}, nil }

type cfEntity struct{ name string }

func (e *cfEntity) ID() string            { return e.name }
func (e *cfEntity) Name() string          { return e.name }
func (e *cfEntity) Type() ral.EntityType  { return ral.TypeTunnel }
func (e *cfEntity) Runtime() string       { return "cloudflare" }
func (e *cfEntity) Start(ctx context.Context) error {
	cmd := exec.Command("cloudflared", "tunnel", "run", e.name)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cloudflared: %w", err)
	}
	log.Info().Str("tunnel", e.name).Msg("Cloudflare tunnel started")
	return nil
}
func (e *cfEntity) Stop(ctx context.Context) error {
	exec.Command("pkill", "-f", "cloudflared tunnel run "+e.name).Run()
	return nil
}
func (e *cfEntity) Restart(ctx context.Context) error  { e.Stop(ctx); return e.Start(ctx) }
func (e *cfEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	return &ral.EntityStatus{State: "established", Healthy: true}, nil
}
func (e *cfEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error)  { return &ral.MetricsSnapshot{}, nil }
func (e *cfEntity) Deploy(ctx context.Context, rq ral.DeployRequest) (*ral.DeployResult, error) { return &ral.DeployResult{}, nil }
func (e *cfEntity) Rollback(ctx context.Context, v string) error                { return nil }
func (e *cfEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) { return nil, nil }
func (e *cfEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	return &ral.HealthReport{Status: "healthy", Score: 100}, nil
}
func (e *cfEntity) Logs(ctx context.Context, o ral.LogOptions) ([]ral.LogEntry, error) { return nil, nil }
func (e *cfEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error)               { return nil, nil }
func (e *cfEntity) UpdateConfig(ctx context.Context, c ral.ConfigMap) error            { return nil }
func (e *cfEntity) EnvVars(ctx context.Context) (map[string]string, error)             { return nil, nil }
func (e *cfEntity) Ports(ctx context.Context) ([]ral.PortBinding, error)               { return nil, nil }
func (e *cfEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error)           { return &ral.ResourceUsage{}, nil }
func (e *cfEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error)          { return nil, nil }
func (e *cfEntity) Backup(ctx context.Context, o ral.BackupOptions) (*ral.BackupResult, error) { return nil, nil }
func (e *cfEntity) Restore(ctx context.Context, id string) error                       { return nil }
func (e *cfEntity) SSL(ctx context.Context) (*ral.SSLBinding, error)                   { return nil, nil }
func (e *cfEntity) BindSSL(ctx context.Context, c ral.Certificate) error               { return nil }
func (e *cfEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 5, CooldownSeconds: 30, Strategy: "failover"}
}
