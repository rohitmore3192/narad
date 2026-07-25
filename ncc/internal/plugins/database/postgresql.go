package database

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type PostgreSQLPlugin struct{}

func NewPostgreSQLPlugin() *PostgreSQLPlugin {
	return &PostgreSQLPlugin{}
}

func (p *PostgreSQLPlugin) Name() string                 { return "postgresql" }
func (p *PostgreSQLPlugin) Version() string              { return "1.0.0" }
func (p *PostgreSQLPlugin) Category() ral.PluginCategory { return ral.CategoryDatabase }

func (p *PostgreSQLPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapBackup, ral.CapRestore, ral.CapHealth, ral.CapMetrics,
		ral.CapConfig, ral.CapMonitor,
	}
}

func (p *PostgreSQLPlugin) CanManage(path string) bool { return false }

func (p *PostgreSQLPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *PostgreSQLPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &pgEntity{
		name:     manifest.Name,
		host:     manifest.Database.ConnectionString,
		manifest: manifest,
	}, nil
}

func (p *PostgreSQLPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &pgEntity{name: resourceID}, nil
}

type pgEntity struct {
	name     string
	host     string
	manifest ral.EntityManifest
}

func (e *pgEntity) ID() string             { return e.name }
func (e *pgEntity) Name() string           { return e.name }
func (e *pgEntity) Type() ral.EntityType   { return ral.TypeDatabase }
func (e *pgEntity) Runtime() string        { return "postgresql" }

func (e *pgEntity) Start(ctx context.Context) error {
	return pgCmd("pg_ctl", "start", "-D", e.name)
}

func (e *pgEntity) Stop(ctx context.Context) error {
	return pgCmd("pg_ctl", "stop", "-D", e.name)
}

func (e *pgEntity) Restart(ctx context.Context) error {
	return pgCmd("pg_ctl", "restart", "-D", e.name)
}

func (e *pgEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("pg_isready", "-h", "localhost").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "accepting connections")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *pgEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *pgEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *pgEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *pgEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *pgEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	out, err := exec.Command("psql", "-c", "SELECT pg_database_size(current_database())").Output()
	if err != nil {
		return &ral.MetricsSnapshot{}, nil
	}
	snap := &ral.MetricsSnapshot{}
	fmt.Sscanf(string(out), "%f", &snap.DiskMB)
	return snap, nil
}

func (e *pgEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *pgEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "postgresql", "host": e.host}, nil
}

func (e *pgEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *pgEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *pgEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 5432, Protocol: "tcp", State: "listening"}}, nil
}

func (e *pgEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *pgEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *pgEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	outPath := fmt.Sprintf("%s/%s_%s.sql", opts.TargetDir, e.name, "backup")
	cmd := exec.Command("pg_dump", "-h", "localhost", "-F", "c", "-f", outPath, e.name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("pg_dump: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("path", outPath).Msg("postgresql backup completed")
	return &ral.BackupResult{ID: "pg-backup", Path: outPath}, nil
}

func (e *pgEntity) Restore(ctx context.Context, backupID string) error {
	cmd := exec.Command("pg_restore", "-h", "localhost", "-d", e.name, backupID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_restore: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("backup", backupID).Msg("postgresql restore completed")
	return nil
}

func (e *pgEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *pgEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *pgEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func pgCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("postgresql command executed")
	return nil
}
