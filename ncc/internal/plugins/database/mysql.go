package database

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type MySQLPlugin struct{}

func NewMySQLPlugin() *MySQLPlugin {
	return &MySQLPlugin{}
}

func (p *MySQLPlugin) Name() string                 { return "mysql" }
func (p *MySQLPlugin) Version() string              { return "1.0.0" }
func (p *MySQLPlugin) Category() ral.PluginCategory { return ral.CategoryDatabase }

func (p *MySQLPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapBackup, ral.CapRestore, ral.CapHealth, ral.CapMetrics,
		ral.CapConfig, ral.CapMonitor,
	}
}

func (p *MySQLPlugin) CanManage(path string) bool { return false }

func (p *MySQLPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *MySQLPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &mysqlEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *MySQLPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &mysqlEntity{name: resourceID}, nil
}

type mysqlEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *mysqlEntity) ID() string             { return e.name }
func (e *mysqlEntity) Name() string           { return e.name }
func (e *mysqlEntity) Type() ral.EntityType   { return ral.TypeDatabase }
func (e *mysqlEntity) Runtime() string        { return "mysql" }

func (e *mysqlEntity) Start(ctx context.Context) error {
	return mysqlCmd("net", "start", "MySQL")
}

func (e *mysqlEntity) Stop(ctx context.Context) error {
	return mysqlCmd("net", "stop", "MySQL")
}

func (e *mysqlEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *mysqlEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("mysqladmin", "ping").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "alive")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *mysqlEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *mysqlEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *mysqlEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *mysqlEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *mysqlEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *mysqlEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *mysqlEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "mysql"}, nil
}

func (e *mysqlEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *mysqlEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *mysqlEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 3306, Protocol: "tcp", State: "listening"}}, nil
}

func (e *mysqlEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *mysqlEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *mysqlEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	outPath := fmt.Sprintf("%s/%s_backup.sql", opts.TargetDir, e.name)
	cmd := exec.Command("mysqldump", "-u", "root", e.name, "--result-file="+outPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("mysqldump: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("path", outPath).Msg("mysql backup completed")
	return &ral.BackupResult{ID: "mysql-backup", Path: outPath}, nil
}

func (e *mysqlEntity) Restore(ctx context.Context, backupID string) error {
	cmd := exec.Command("mysql", "-u", "root", e.name)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	go func() {
		defer stdin.Close()
		data, err := exec.Command("cmd", "/c", "type", backupID).Output()
		if err == nil {
			stdin.Write(data)
		}
	}()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mysql restore: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("backup", backupID).Msg("mysql restore completed")
	return nil
}

func (e *mysqlEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *mysqlEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *mysqlEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func mysqlCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mysql %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("mysql command executed")
	return nil
}
