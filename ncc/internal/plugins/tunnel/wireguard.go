package tunnel

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type WireGuardPlugin struct{}

func NewWireGuardPlugin() *WireGuardPlugin { return &WireGuardPlugin{} }
func (p *WireGuardPlugin) Name() string    { return "wireguard" }
func (p *WireGuardPlugin) Version() string { return "1.0.0" }
func (p *WireGuardPlugin) Category() ral.PluginCategory { return ral.CategoryTunnel }

func (p *WireGuardPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{ral.CapStart, ral.CapStop, ral.CapRestart, ral.CapMetrics, ral.CapHealth, ral.CapConfig}
}

func (p *WireGuardPlugin) CanManage(path string) bool { return false }
func (p *WireGuardPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) { return nil, nil }

func (p *WireGuardPlugin) Create(ctx context.Context, m ral.EntityManifest) (ral.ManagedEntity, error) {
	return &wgEntity{name: m.Name, config: m}, nil
}

func (p *WireGuardPlugin) Adopt(ctx context.Context, id string) (ral.ManagedEntity, error) {
	return &wgEntity{name: id}, nil
}

type wgEntity struct {
	name   string
	config ral.EntityManifest
}

func (e *wgEntity) ID() string { return e.name }
func (e *wgEntity) Name() string { return e.name }
func (e *wgEntity) Type() ral.EntityType { return ral.TypeTunnel }
func (e *wgEntity) Runtime() string { return "wireguard" }
func (e *wgEntity) Start(ctx context.Context) error {
	out, err := exec.Command("wg-quick", "up", e.name).CombinedOutput()
	if err != nil { return fmt.Errorf("wg up: %w\n%s", err, out) }
	log.Info().Str("interface", e.name).Msg("WireGuard interface up")
	return nil
}
func (e *wgEntity) Stop(ctx context.Context) error {
	out, err := exec.Command("wg-quick", "down", e.name).CombinedOutput()
	if err != nil { return fmt.Errorf("wg down: %w\n%s", err, out) }
	return nil
}
func (e *wgEntity) Restart(ctx context.Context) error { e.Stop(ctx); return e.Start(ctx) }
func (e *wgEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("wg", "show", e.name).Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "latest handshake")
	state := "stopped"
	if healthy { state = "established" }
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}
func (e *wgEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	out, _ := exec.Command("wg", "show", e.name, "transfer").Output()
	s := string(out)
	rx, tx := int64(0), int64(0)
	fmt.Sscanf(s, "%d\t%d", &rx, &tx)
	return &ral.MetricsSnapshot{NetworkRxBps: float64(rx), NetworkTxBps: float64(tx)}, nil
}
func (e *wgEntity) Deploy(ctx context.Context, rq ral.DeployRequest) (*ral.DeployResult, error) { return &ral.DeployResult{}, nil }
func (e *wgEntity) Rollback(ctx context.Context, v string) error { return nil }
func (e *wgEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) { return nil, nil }
func (e *wgEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	return &ral.HealthReport{Status: s.State, Score: 100}, nil
}
func (e *wgEntity) Logs(ctx context.Context, o ral.LogOptions) ([]ral.LogEntry, error) { return nil, nil }
func (e *wgEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) { return nil, nil }
func (e *wgEntity) UpdateConfig(ctx context.Context, c ral.ConfigMap) error { return nil }
func (e *wgEntity) EnvVars(ctx context.Context) (map[string]string, error) { return nil, nil }
func (e *wgEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) { return nil, nil }
func (e *wgEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) { return &ral.ResourceUsage{}, nil }
func (e *wgEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) { return nil, nil }
func (e *wgEntity) Backup(ctx context.Context, o ral.BackupOptions) (*ral.BackupResult, error) { return nil, nil }
func (e *wgEntity) Restore(ctx context.Context, id string) error { return nil }
func (e *wgEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) { return nil, nil }
func (e *wgEntity) BindSSL(ctx context.Context, c ral.Certificate) error { return nil }
func (e *wgEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 5, CooldownSeconds: 60, Strategy: "failover"}
}
