package messaging

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type KafkaPlugin struct{}

func NewKafkaPlugin() *KafkaPlugin {
	return &KafkaPlugin{}
}

func (p *KafkaPlugin) Name() string                 { return "kafka" }
func (p *KafkaPlugin) Version() string              { return "1.0.0" }
func (p *KafkaPlugin) Category() ral.PluginCategory { return ral.CategoryMessaging }

func (p *KafkaPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop,
		ral.CapHealth, ral.CapConfig,
	}
}

func (p *KafkaPlugin) CanManage(path string) bool { return false }

func (p *KafkaPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *KafkaPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &kafkaEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *KafkaPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &kafkaEntity{name: resourceID}, nil
}

type kafkaEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *kafkaEntity) ID() string           { return e.name }
func (e *kafkaEntity) Name() string         { return e.name }
func (e *kafkaEntity) Type() ral.EntityType { return ral.TypeService }
func (e *kafkaEntity) Runtime() string      { return "kafka" }

func (e *kafkaEntity) Start(ctx context.Context) error {
	return kafkaCmd("kafka-server-start", "/etc/kafka/server.properties")
}

func (e *kafkaEntity) Stop(ctx context.Context) error {
	return kafkaCmd("kafka-server-stop")
}

func (e *kafkaEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *kafkaEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("kafka-broker-api-versions", "--bootstrap-server", "localhost:9092").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "api_versions")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *kafkaEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *kafkaEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *kafkaEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *kafkaEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *kafkaEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *kafkaEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *kafkaEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "kafka", "bootstrap_servers": "localhost:9092"}, nil
}

func (e *kafkaEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *kafkaEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *kafkaEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 9092, Protocol: "tcp", State: "listening"}}, nil
}

func (e *kafkaEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *kafkaEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *kafkaEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return nil, nil
}

func (e *kafkaEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *kafkaEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *kafkaEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *kafkaEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func kafkaCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("kafka %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("kafka command executed")
	return nil
}
