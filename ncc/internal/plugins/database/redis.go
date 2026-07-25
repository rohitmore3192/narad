package database

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type RedisPlugin struct{}

func NewRedisPlugin() *RedisPlugin {
	return &RedisPlugin{}
}

func (p *RedisPlugin) Name() string                 { return "redis" }
func (p *RedisPlugin) Version() string              { return "1.0.0" }
func (p *RedisPlugin) Category() ral.PluginCategory { return ral.CategoryDatabase }

func (p *RedisPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapBackup, ral.CapRestore, ral.CapHealth, ral.CapMetrics,
		ral.CapConfig, ral.CapMonitor,
	}
}

func (p *RedisPlugin) CanManage(path string) bool { return false }

func (p *RedisPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *RedisPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &redisEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *RedisPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &redisEntity{name: resourceID}, nil
}

type redisEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *redisEntity) ID() string             { return e.name }
func (e *redisEntity) Name() string           { return e.name }
func (e *redisEntity) Type() ral.EntityType   { return ral.TypeDatabase }
func (e *redisEntity) Runtime() string        { return "redis" }

func (e *redisEntity) Start(ctx context.Context) error {
	return redisCmd("redis-server", "--daemonize", "yes")
}

func (e *redisEntity) Stop(ctx context.Context) error {
	return redisCmd("redis-cli", "shutdown")
}

func (e *redisEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *redisEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("redis-cli", "ping").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.TrimSpace(string(out)) == "PONG"
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *redisEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *redisEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *redisEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *redisEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *redisEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	out, err := exec.Command("redis-cli", "INFO", "stats").Output()
	if err != nil {
		return &ral.MetricsSnapshot{}, nil
	}
	snap := &ral.MetricsSnapshot{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "total_commands_processed:") {
			val := strings.Split(line, ":")
			if len(val) == 2 {
				fmt.Sscanf(strings.TrimSpace(val[1]), "%f", &snap.RequestRate)
			}
		}
	}
	return snap, nil
}

func (e *redisEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *redisEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "redis"}, nil
}

func (e *redisEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *redisEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *redisEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 6379, Protocol: "tcp", State: "listening"}}, nil
}

func (e *redisEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *redisEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *redisEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	out, err := exec.Command("redis-cli", "BGSAVE").Output()
	if err != nil {
		return nil, fmt.Errorf("redis BGSAVE: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Msg("redis BGSAVE triggered")
	return &ral.BackupResult{ID: "redis-backup", Path: "dump.rdb"}, nil
}

func (e *redisEntity) Restore(ctx context.Context, backupID string) error {
	log.Info().Str("entity", e.name).Str("backup", backupID).Msg("redis restore requested")
	return nil
}

func (e *redisEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *redisEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *redisEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func redisCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("redis %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("redis command executed")
	return nil
}
