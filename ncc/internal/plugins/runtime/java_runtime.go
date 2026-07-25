package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type JavaRuntimePlugin struct{}

func NewJavaRuntimePlugin() *JavaRuntimePlugin {
	return &JavaRuntimePlugin{}
}

func (p *JavaRuntimePlugin) Name() string                 { return "java" }
func (p *JavaRuntimePlugin) Version() string              { return "1.0.0" }
func (p *JavaRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *JavaRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapScale,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *JavaRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "pom.xml") || ral.FileExists(path, "build.gradle")
}

func (p *JavaRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	info := &ral.RuntimeInfo{
		Runtime:  "java",
		Framework: "java",
		Language: "java",
		Ports:    []int{8080},
		EnvFiles: []string{".env"},
		BuildCommand: "mvn clean package -DskipTests",
	}

	if ral.FileExists(path, "gradlew") || ral.FileExists(path, "gradlew.bat") {
		info.BuildCommand = "./gradlew build -x test"
	}

	if ral.FileExists(path, "pom.xml") {
		data, err := ral.ReadFile(path, "pom.xml")
		if err == nil {
			lower := strings.ToLower(data)
			// Detect framework from pom.xml
			if strings.Contains(lower, "spring-boot-starter") {
				info.Framework = "spring-boot"
				info.StartCommand = "java -jar target/*.jar"
				info.BuildCommand = "mvn clean package -DskipTests"

				if strings.Contains(lower, "spring-boot-starter-webflux") {
					info.Framework = "spring-boot-webflux"
				}
			} else if strings.Contains(lower, "quarkus") {
				info.Framework = "quarkus"
				info.StartCommand = "java -jar target/quarkus-app/quarkus-run.jar"
				info.BuildCommand = "./mvnw package -DskipTests"
			} else if strings.Contains(lower, "micronaut") {
				info.Framework = "micronaut"
				info.StartCommand = "java -jar build/libs/*-all.jar"
			}

			// Extract version from properties
			if strings.Contains(lower, "<java.version>") {
				start := strings.Index(lower, "<java.version>") + len("<java.version>")
				end := strings.Index(lower[start:], "</java.version>")
				if end > 0 {
					info.Version = strings.TrimSpace(lower[start : start+end])
				}
			}

			// Detect database dependencies
			if strings.Contains(lower, "mysql-connector") {
				info.HasDatabase = true
				info.DatabaseType = "mysql"
			} else if strings.Contains(lower, "postgresql") {
				info.HasDatabase = true
				info.DatabaseType = "postgresql"
			} else if strings.Contains(lower, "h2database") {
				info.HasDatabase = true
				info.DatabaseType = "h2"
			}
		}
	}

	if ral.FileExists(path, "build.gradle") {
		data, err := ral.ReadFile(path, "build.gradle")
		if err == nil {
			lower := strings.ToLower(data)
			if strings.Contains(lower, "spring-boot-starter") {
				info.Framework = "spring-boot"
				info.StartCommand = "java -jar build/libs/*.jar"
				if info.BuildCommand == "" {
					info.BuildCommand = "./gradlew build -x test"
				}
			}
		}
	}

	if info.StartCommand == "" {
		info.StartCommand = "java -jar target/*.jar"
	}

	if info.Version == "" {
		out, err := exec.Command("java", "-version").CombinedOutput()
		if err == nil {
			versionStr := string(out)
			if idx := strings.Index(versionStr, "\""); idx >= 0 {
				rest := versionStr[idx+1:]
				if idx2 := strings.Index(rest, "\""); idx2 >= 0 {
					info.Version = rest[:idx2]
				}
			}
		}
		if info.Version == "" {
			info.Version = "17"
		}
	}

	return info, nil
}

func (p *JavaRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &javaEntity{
		name:     manifest.Name,
		manifest: manifest,
	}, nil
}

func (p *JavaRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &javaEntity{name: resourceID}, nil
}

type javaEntity struct {
	name     string
	manifest ral.EntityManifest
}

func (e *javaEntity) ID() string             { return e.name }
func (e *javaEntity) Name() string           { return e.name }
func (e *javaEntity) Type() ral.EntityType   { return ral.TypeApplication }
func (e *javaEntity) Runtime() string        { return "java" }

func (e *javaEntity) Start(ctx context.Context) error {
	return pm2Cmd("start", e.name)
}

func (e *javaEntity) Stop(ctx context.Context) error {
	return pm2Cmd("stop", e.name)
}

func (e *javaEntity) Restart(ctx context.Context) error {
	return pm2Cmd("restart", e.name)
}

func (e *javaEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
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

func (e *javaEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying java entity")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *javaEntity) Rollback(ctx context.Context, version string) error {
	log.Info().Str("entity", e.name).Str("version", version).Msg("rollback")
	return nil
}

func (e *javaEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *javaEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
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

func (e *javaEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	out, err := exec.Command("jcmd", e.name, "VM.uptime").Output()
	if err != nil {
		return &ral.MetricsSnapshot{}, nil
	}
	snap := &ral.MetricsSnapshot{}
	fmt.Sscanf(string(out), "%f", &snap.CPUPercent)
	return snap, nil
}

func (e *javaEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *javaEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "java", "manager": "pm2"}, nil
}

func (e *javaEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *javaEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *javaEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *javaEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *javaEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *javaEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "java-backup"}, nil
}

func (e *javaEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *javaEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{}, nil
}

func (e *javaEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	return nil
}

func (e *javaEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}
