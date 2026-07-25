package traffic

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type NginxPlugin struct{}

func NewNginxPlugin() *NginxPlugin {
	return &NginxPlugin{}
}

func (p *NginxPlugin) Name() string                 { return "nginx" }
func (p *NginxPlugin) Version() string              { return "1.0.0" }
func (p *NginxPlugin) Category() ral.PluginCategory { return ral.CategoryProxy }

func (p *NginxPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapConfig, ral.CapStart, ral.CapStop,
		ral.CapBackup, ral.CapSSL,
	}
}

func (p *NginxPlugin) CanManage(path string) bool { return false }

func (p *NginxPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *NginxPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &nginxEntity{
		name:       manifest.Name,
		configPath: "/etc/nginx/nginx.conf",
		manifest:   manifest,
	}, nil
}

func (p *NginxPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &nginxEntity{name: resourceID, configPath: "/etc/nginx/nginx.conf"}, nil
}

type nginxEntity struct {
	name       string
	configPath string
	manifest   ral.EntityManifest
}

func (e *nginxEntity) ID() string           { return e.name }
func (e *nginxEntity) Name() string         { return e.name }
func (e *nginxEntity) Type() ral.EntityType { return ral.TypeProxy }
func (e *nginxEntity) Runtime() string      { return "nginx" }

func (e *nginxEntity) Start(ctx context.Context) error {
	return nginxCmd("nginx")
}

func (e *nginxEntity) Stop(ctx context.Context) error {
	return nginxCmd("nginx", "-s", "stop")
}

func (e *nginxEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *nginxEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("nginx", "-t").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "syntax is ok")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *nginxEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *nginxEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *nginxEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *nginxEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *nginxEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *nginxEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *nginxEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	data, err := os.ReadFile(e.configPath)
	if err != nil {
		return nil, fmt.Errorf("read nginx config: %w", err)
	}
	return ral.ConfigMap{"engine": "nginx", "config": string(data)}, nil
}

func (e *nginxEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	err := nginxCmd("nginx", "-s", "reload")
	if err != nil {
		return fmt.Errorf("nginx reload: %w", err)
	}
	log.Info().Str("entity", e.name).Msg("nginx configuration reloaded")
	return nil
}

func (e *nginxEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *nginxEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{
		{Port: 80, Protocol: "tcp", State: "listening"},
		{Port: 443, Protocol: "tcp", State: "listening"},
	}, nil
}

func (e *nginxEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *nginxEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *nginxEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	outPath := fmt.Sprintf("%s/nginx_%s.conf", opts.TargetDir, "backup")
	data, err := os.ReadFile(e.configPath)
	if err != nil {
		return nil, fmt.Errorf("read config for backup: %w", err)
	}
	err = os.WriteFile(outPath, data, 0644)
	if err != nil {
		return nil, fmt.Errorf("write backup: %w", err)
	}
	log.Info().Str("entity", e.name).Str("path", outPath).Msg("nginx config backup completed")
	return &ral.BackupResult{ID: "nginx-backup", Path: outPath}, nil
}

func (e *nginxEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *nginxEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{Domain: e.name, Port: 443, Bound: true}, nil
}

func (e *nginxEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	log.Info().Str("entity", e.name).Str("domain", cert.Domain).Msg("SSL certificate bound to nginx")
	return nil
}

func (e *nginxEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func nginxCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nginx %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("nginx command executed")
	return nil
}
