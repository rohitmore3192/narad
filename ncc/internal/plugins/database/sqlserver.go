package database

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type SQLServerPlugin struct{}

func NewSQLServerPlugin() *SQLServerPlugin {
	return &SQLServerPlugin{}
}

func (p *SQLServerPlugin) Name() string                 { return "sqlserver" }
func (p *SQLServerPlugin) Version() string              { return "1.0.0" }
func (p *SQLServerPlugin) Category() ral.PluginCategory { return ral.CategoryDatabase }

func (p *SQLServerPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop,
		ral.CapBackup, ral.CapRestore, ral.CapHealth, ral.CapMetrics,
	}
}

func (p *SQLServerPlugin) CanManage(path string) bool { return false }

func (p *SQLServerPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *SQLServerPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &sqlserverEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *SQLServerPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &sqlserverEntity{name: resourceID}, nil
}

type sqlserverEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *sqlserverEntity) ID() string           { return e.name }
func (e *sqlserverEntity) Name() string         { return e.name }
func (e *sqlserverEntity) Type() ral.EntityType { return ral.TypeDatabase }
func (e *sqlserverEntity) Runtime() string      { return "sqlserver" }

func (e *sqlserverEntity) Start(ctx context.Context) error {
	return sqlCmd("net", "start", "MSSQLSERVER")
}

func (e *sqlserverEntity) Stop(ctx context.Context) error {
	return sqlCmd("net", "stop", "MSSQLSERVER")
}

func (e *sqlserverEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *sqlserverEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("sqlcmd", "-Q", "SELECT 1").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "1")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *sqlserverEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *sqlserverEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *sqlserverEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *sqlserverEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *sqlserverEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *sqlserverEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *sqlserverEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "sqlserver"}, nil
}

func (e *sqlserverEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *sqlserverEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *sqlserverEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 1433, Protocol: "tcp", State: "listening"}}, nil
}

func (e *sqlserverEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *sqlserverEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *sqlserverEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	outPath := fmt.Sprintf("%s/%s_%s.bak", opts.TargetDir, e.name, "backup")
	cmd := exec.Command("sqlcmd", "-Q", fmt.Sprintf("BACKUP DATABASE [%s] TO DISK='%s'", e.name, outPath))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("sqlserver backup: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("path", outPath).Msg("sqlserver backup completed")
	return &ral.BackupResult{ID: "sqlserver-backup", Path: outPath}, nil
}

func (e *sqlserverEntity) Restore(ctx context.Context, backupID string) error {
	cmd := exec.Command("sqlcmd", "-Q", fmt.Sprintf("RESTORE DATABASE [%s] FROM DISK='%s'", e.name, backupID))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sqlserver restore: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("backup", backupID).Msg("sqlserver restore completed")
	return nil
}

func (e *sqlserverEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *sqlserverEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *sqlserverEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func sqlCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("sqlserver %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("sqlserver command executed")
	return nil
}
