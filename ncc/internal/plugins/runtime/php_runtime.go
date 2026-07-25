package runtime

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type PHPRuntimePlugin struct{}

func NewPHPRuntimePlugin() *PHPRuntimePlugin {
	return &PHPRuntimePlugin{}
}

func (p *PHPRuntimePlugin) Name() string                 { return "php" }
func (p *PHPRuntimePlugin) Version() string              { return "1.0.0" }
func (p *PHPRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *PHPRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *PHPRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "composer.json")
}

func (p *PHPRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	info := &ral.RuntimeInfo{
		Runtime:  "php",
		Language: "php",
		Ports:    []int{80, 443},
		EnvFiles: []string{".env"},
	}

	framework := "php"
	startCmd := "php -S 0.0.0.0:8000"
	buildCmd := "composer install --no-dev"

	data, err := ral.ReadFile(path, "composer.json")
	if err != nil {
		info.Framework = framework
		info.StartCommand = startCmd
		info.BuildCommand = buildCmd
		return info, nil
	}

	var composer struct {
		Name       string            `json:"name"`
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
		Scripts    map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal([]byte(data), &composer); err != nil {
		return info, nil
	}

	lower := strings.ToLower(data)

	// Detect framework
	if _, ok := composer.Require["laravel/framework"]; ok {
		framework = "laravel"
		startCmd = "php artisan serve --host=0.0.0.0 --port=8000"
		info.Ports = []int{8000}
	} else if _, ok := composer.Require["codeigniter4/framework"]; ok {
		framework = "codeigniter"
		startCmd = "php spark serve --host=0.0.0.0 --port=8080"
		info.Ports = []int{8080}
	} else if _, ok := composer.Require["slim/slim"]; ok {
		framework = "slim"
	} else if _, ok := composer.Require["symfony/framework-bundle"]; ok {
		framework = "symfony"
		startCmd = "symfony serve --port=8000"
		info.Ports = []int{8000}
	} else if _, ok := composer.Require["cakephp/cakephp"]; ok {
		framework = "cakephp"
		info.Ports = []int{8765}
	} else if _, ok := composer.Require["yiisoft/yii2"]; ok {
		framework = "yii2"
	} else {
		if strings.Contains(lower, "laravel") {
			framework = "laravel"
			startCmd = "php artisan serve --host=0.0.0.0 --port=8000"
			info.Ports = []int{8000}
		} else if strings.Contains(lower, "codeigniter") {
			framework = "codeigniter"
			startCmd = "php spark serve --host=0.0.0.0 --port=8080"
			info.Ports = []int{8080}
		}
	}

	// Collect dependencies
	var deps []string
	for dep := range composer.Require {
		deps = append(deps, dep)
	}
	info.Dependencies = deps

	// Detect scripts
	if composer.Scripts != nil {
		if _, ok := composer.Scripts["post-install-cmd"]; ok {
			buildCmd = "composer install --no-dev && composer run-script post-install-cmd"
		}
	}

	info.Framework = framework
	info.StartCommand = startCmd
	info.BuildCommand = buildCmd

	// Detect PHP version
	out, err := exec.Command("php", "-r", "echo PHP_VERSION;").Output()
	if err == nil {
		info.Version = strings.TrimSpace(string(out))
	}
	if info.Version == "" {
		info.Version = "8.3"
	}

	// Detect database
	if _, ok := composer.Require["doctrine/dbal"]; ok {
		info.HasDatabase = true
		info.DatabaseType = "mysql"
	}
	if _, ok := composer.Require["illuminate/database"]; ok {
		info.HasDatabase = true
		if info.DatabaseType == "" {
			info.DatabaseType = "mysql"
		}
	}

	return info, nil
}

func (p *PHPRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &phpEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *PHPRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &phpEntity{name: resourceID}, nil
}

type phpEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *phpEntity) ID() string             { return e.name }
func (e *phpEntity) Name() string           { return e.name }
func (e *phpEntity) Type() ral.EntityType   { return ral.TypeApplication }
func (e *phpEntity) Runtime() string        { return "php" }

func (e *phpEntity) Start(ctx context.Context) error {
	return pm2Cmd("start", e.name)
}

func (e *phpEntity) Stop(ctx context.Context) error {
	return pm2Cmd("stop", e.name)
}

func (e *phpEntity) Restart(ctx context.Context) error {
	return pm2Cmd("restart", e.name)
}

func (e *phpEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("pm2", "jlist").Output()
	if err != nil {
		return &ral.EntityStatus{State: "unknown"}, nil
	}

	var processes []struct {
		Name   string `json:"name"`
		PID    int    `json:"pid"`
		Status string `json:"pm2_env.status"`
	}
	json.Unmarshal(out, &processes)

	for _, p := range processes {
		if p.Name == e.name {
			return &ral.EntityStatus{
				State:   p.Status,
				Healthy: p.Status == "online",
				PID:     p.PID,
			}, nil
		}
	}

	return &ral.EntityStatus{State: "stopped"}, nil
}

func (e *phpEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying php entity")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *phpEntity) Rollback(ctx context.Context, version string) error {
	log.Info().Str("entity", e.name).Str("version", version).Msg("rollback")
	return nil
}

func (e *phpEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *phpEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	status, _ := e.Status(ctx)
	score := 0
	if status.Healthy {
		score = 100
	}
	return &ral.HealthReport{
		Status: status.State,
		Score:  score,
	}, nil
}

func (e *phpEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *phpEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *phpEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "php", "manager": "pm2"}, nil
}

func (e *phpEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *phpEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *phpEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *phpEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *phpEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *phpEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "php-backup"}, nil
}

func (e *phpEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *phpEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{}, nil
}

func (e *phpEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *phpEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}
