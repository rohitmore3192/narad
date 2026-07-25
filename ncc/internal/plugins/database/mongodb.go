package database

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type MongoDBPlugin struct{}

func NewMongoDBPlugin() *MongoDBPlugin {
	return &MongoDBPlugin{}
}

func (p *MongoDBPlugin) Name() string                 { return "mongodb" }
func (p *MongoDBPlugin) Version() string              { return "1.0.0" }
func (p *MongoDBPlugin) Category() ral.PluginCategory { return ral.CategoryDatabase }

func (p *MongoDBPlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapStart, ral.CapStop,
		ral.CapBackup, ral.CapRestore, ral.CapHealth, ral.CapMetrics,
	}
}

func (p *MongoDBPlugin) CanManage(path string) bool { return false }

func (p *MongoDBPlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	return nil, nil
}

func (p *MongoDBPlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &mongoEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *MongoDBPlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &mongoEntity{name: resourceID}, nil
}

type mongoEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *mongoEntity) ID() string           { return e.name }
func (e *mongoEntity) Name() string         { return e.name }
func (e *mongoEntity) Type() ral.EntityType { return ral.TypeDatabase }
func (e *mongoEntity) Runtime() string      { return "mongodb" }

func (e *mongoEntity) Start(ctx context.Context) error {
	return mongoCmd("mongod", "--fork", "--logpath", "/var/log/mongodb/mongod.log", "--dbpath", "/data/db")
}

func (e *mongoEntity) Stop(ctx context.Context) error {
	return mongoCmd("mongosh", "--eval", "db.adminCommand({shutdown:1})")
}

func (e *mongoEntity) Restart(ctx context.Context) error {
	e.Stop(ctx)
	return e.Start(ctx)
}

func (e *mongoEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("mongosh", "--eval", "db.runCommand({ping:1})").Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}
	healthy := strings.Contains(string(out), "ok")
	state := "stopped"
	if healthy {
		state = "running"
	}
	return &ral.EntityStatus{State: state, Healthy: healthy}, nil
}

func (e *mongoEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	return &ral.DeployResult{}, nil
}

func (e *mongoEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *mongoEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *mongoEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	s, _ := e.Status(ctx)
	score := 0
	if s.Healthy {
		score = 100
	}
	return &ral.HealthReport{Status: s.State, Score: score}, nil
}

func (e *mongoEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *mongoEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *mongoEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"engine": "mongodb"}, nil
}

func (e *mongoEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *mongoEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *mongoEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return []ral.PortBinding{{Port: 27017, Protocol: "tcp", State: "listening"}}, nil
}

func (e *mongoEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *mongoEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *mongoEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	outPath := fmt.Sprintf("%s/%s_backup", opts.TargetDir, e.name)
	cmd := exec.Command("mongodump", "--out", outPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("mongodump: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("path", outPath).Msg("mongodb backup completed")
	return &ral.BackupResult{ID: "mongo-backup", Path: outPath}, nil
}

func (e *mongoEntity) Restore(ctx context.Context, backupID string) error {
	cmd := exec.Command("mongorestore", backupID)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mongorestore: %w\n%s", err, string(out))
	}
	log.Info().Str("entity", e.name).Str("backup", backupID).Msg("mongodb restore completed")
	return nil
}

func (e *mongoEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return nil, nil
}

func (e *mongoEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *mongoEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{Enabled: true, MaxRestartsPerHour: 3, CooldownSeconds: 300, Strategy: "restart"}
}

func mongoCmd(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mongodb %s: %w\n%s", args[0], err, string(out))
	}
	log.Info().Str("cmd", args[0]).Msg("mongodb command executed")
	return nil
}
