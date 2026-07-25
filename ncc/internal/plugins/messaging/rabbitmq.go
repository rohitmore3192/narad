package messaging

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type RabbitMQPlugin struct{}

func NewRabbitMQPlugin() *RabbitMQPlugin {
	return &RabbitMQPlugin{}
}

func (p *RabbitMQPlugin) Name() string                 { return "rabbitmq" }
func (p *RabbitMQPlugin) Version() string              { return "1.0.0" }
func (p *RabbitMQPlugin) Category() ral.PluginCategory { return ral.CategoryMessaging }

func (p *RabbitMQPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop,
		ral.CapHealth, ral.CapMetrics,
	}
}

func (p *RabbitMQPlugin) CanManage(path string) bool { return false }

func (p *RabbitMQPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *RabbitMQPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &rabbitEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *RabbitMQPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &rabbitEntity{name: resourceID}, nil
}

type rabbitEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *rabbitEntity) ID() string           { return e.name }
func (e *rabbitEntity) Name() string         { return e.name }
func (e *rabbitEntity) Type() ral.EntityType { return ral.TypeService }
func (e *rabbitEntity) Runtime() string      { return "rabbitmq" }

func (e *rabbitEntity) Start(ctx context.Context) error {
	return rabbitCmd("rabbitmq-server", "-detached")
}

func (e *rabbitEntity) Stop(ctx context.Context) error {
	return rabbitCmd("rabbitmqctl", "stop")
}

func (e *rabbitEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *rabbitEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("rabbitmqctl", "status").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "RabbitMQ")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *rabbitEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *rabbitEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *rabbitEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *rabbitEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	out, err := exec.Command("rabbitmqctl", "node_health_check").Output()
	if err != nil {
		return &ral.HealthReport{Status: "unhealthy", Score: 0}, nil
	}
	healthy := strings.Contains(string(out), "Health check passed")
	score := 0
	if healthy {
		score = 100
	}
	status := "unhealthy"
	if healthy {
		status = "healthy"
	}
	return &ral.HealthReport{Status: status, Score: score}, nil
}

func (e *rabbitEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *rabbitEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *rabbitEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "rabbitmq"}, nil
}

func (e *rabbitEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *rabbitEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *rabbitEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{
		{Port: 5672, Protocol: "tcp", State: "listening"},
		{Port: 15672, Protocol: "tcp", State: "listening"},
	}, nil
}

func (e *rabbitEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *rabbitEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *rabbitEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return nil, nil
}

func (e *rabbitEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *rabbitEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *rabbitEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *rabbitEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func rabbitCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("rabbitmq %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("rabbitmq command executed")
	return nil
}
