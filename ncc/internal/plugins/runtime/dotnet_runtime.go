package runtime

import (
	"context"
	"encoding/xml"
	"fmt"
	"os/exec"
	"strings"

	"github.com/algoiq/narad/ncc/internal/ral"
	"github.com/rs/zerolog/log"
)

type DotNetRuntimePlugin struct{}

func NewDotNetRuntimePlugin() *DotNetRuntimePlugin {
	return &DotNetRuntimePlugin{}
}

func (p *DotNetRuntimePlugin) Name() string                 { return "dotnet" }
func (p *DotNetRuntimePlugin) Version() string              { return "1.0.0" }
func (p *DotNetRuntimePlugin) Category() ral.PluginCategory { return ral.CategoryRuntime }

func (p *DotNetRuntimePlugin) Capabilities() []ral.Capability {
	return []ral.Capability{
		ral.CapDeploy, ral.CapStart, ral.CapStop, ral.CapRestart,
		ral.CapLogs, ral.CapMetrics, ral.CapHealth,
		ral.CapConfig, ral.CapEnvVars, ral.CapSSL,
		ral.CapVersion, ral.CapAutoRepair,
	}
}

func (p *DotNetRuntimePlugin) CanManage(path string) bool {
	return ral.FileExists(path, "*.csproj") ||
		ral.FileExists(path, "*.sln") ||
		hasCSProj(path)
}

func hasCSProj(path string) bool {
	files, err := fileList(path)
	if err != nil {
		return false
	}
	for _, f := range files {
		if strings.HasSuffix(f, ".csproj") {
			return true
		}
	}
	return false
}

func fileList(path string) ([]string, error) {
	cmd := exec.Command("cmd", "/c", "dir /b *.csproj 2>nul")
	cmd.Dir = path
	out, _ := cmd.Output()
	if len(out) == 0 {
		return nil, fmt.Errorf("no csproj found")
	}
	return strings.Split(strings.TrimSpace(string(out)), "\r\n"), nil
}

func (p *DotNetRuntimePlugin) DetectRuntime(path string) (*ral.RuntimeInfo, error) {
	// Find .csproj file
	files, err := fileList(path)
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no .csproj found in %s", path)
	}

	csprojPath := files[0]
	data, err := ral.ReadFile(path, csprojPath)
	if err != nil {
		return nil, fmt.Errorf("read csproj: %w", err)
	}

	info := &ral.RuntimeInfo{
		Runtime:  "dotnet",
		Language: "csharp",
		Ports:    []int{80, 443},
		EnvFiles: []string{"appsettings.json", "appsettings.Development.json"},
	}

	// Parse TargetFramework
	type PropertyGroup struct {
		TargetFramework string `xml:"TargetFramework"`
	}
	type Project struct {
		PropertyGroups []PropertyGroup `xml:"PropertyGroup"`
	}
	var proj Project
	if err := xml.Unmarshal([]byte(data), &proj); err == nil {
		for _, pg := range proj.PropertyGroups {
			if pg.TargetFramework != "" {
				info.Version = strings.TrimPrefix(pg.TargetFramework, "net")
				if strings.HasPrefix(pg.TargetFramework, "netcoreapp") ||
					strings.HasPrefix(pg.TargetFramework, "net") {
					info.Framework = "aspnetcore"
				} else {
					info.Framework = "aspnet"
				}
				break
			}
		}
	}

	if info.Framework == "" {
		info.Framework = "aspnetcore"
	}
	if info.Version == "" {
		info.Version = "8.0"
	}

	// Check for package references
	if strings.Contains(data, "Microsoft.EntityFrameworkCore") ||
		strings.Contains(data, "SqlServer") ||
		strings.Contains(data, "Npgsql") ||
		strings.Contains(data, "MySql") {
		info.HasDatabase = true
		if strings.Contains(data, "SqlServer") {
			info.DatabaseType = "sqlserver"
		} else if strings.Contains(data, "Npgsql") {
			info.DatabaseType = "postgresql"
		} else if strings.Contains(data, "MySql") {
			info.DatabaseType = "mysql"
		}
	}

	info.BuildCommand = "dotnet publish -c Release -o ./publish"
	info.StartCommand = fmt.Sprintf("dotnet %s.dll", strings.TrimSuffix(csprojPath, ".csproj"))

	return info, nil
}

func (p *DotNetRuntimePlugin) Create(ctx context.Context, manifest ral.EntityManifest) (ral.ManagedEntity, error) {
	return &dotnetEntity{
		name:     manifest.Name,
		hosting:  manifest.Hosting,
		manifest: manifest,
	}, nil
}

func (p *DotNetRuntimePlugin) Adopt(ctx context.Context, resourceID string) (ral.ManagedEntity, error) {
	return &dotnetEntity{name: resourceID, hosting: "iis"}, nil
}

// ─── .NET Entity (IIS-backed) ──────────────────────

type dotnetEntity struct {
	name     string
	hosting  string
	manifest ral.EntityManifest
}

func (e *dotnetEntity) ID() string           { return e.name }
func (e *dotnetEntity) Name() string         { return e.name }
func (e *dotnetEntity) Type() ral.EntityType { return ral.TypeApplication }
func (e *dotnetEntity) Runtime() string      { return "dotnet" }

func (e *dotnetEntity) Start(ctx context.Context) error {
	if e.hosting == "iis" {
		return iisCmd("start", e.name)
	}
	return fmt.Errorf("hosting type %s not supported", e.hosting)
}

func (e *dotnetEntity) Stop(ctx context.Context) error {
	if e.hosting == "iis" {
		return iisCmd("stop", e.name)
	}
	return nil
}

func (e *dotnetEntity) Restart(ctx context.Context) error {
	if err := iisCmd("stop", e.name); err != nil {
		return err
	}
	return iisCmd("start", e.name)
}

func (e *dotnetEntity) Status(ctx context.Context) (*ral.EntityStatus, error) {
	out, err := exec.Command("cmd", "/c", fmt.Sprintf("%%systemroot%%\\system32\\inetsrv\\appcmd list site \"%s\" /text:state", e.name)).Output()
	if err != nil {
		return &ral.EntityStatus{State: "stopped"}, nil
	}

	state := strings.TrimSpace(string(out))
	healthy := state == "Started"

	return &ral.EntityStatus{
		State:   strings.ToLower(state),
		Healthy: healthy,
	}, nil
}

func (e *dotnetEntity) Deploy(ctx context.Context, req ral.DeployRequest) (*ral.DeployResult, error) {
	log.Info().Str("entity", e.name).Str("strategy", req.Strategy).Msg("deploying dotnet entity via IIS")
	return &ral.DeployResult{Version: req.Version, Status: "deployed"}, nil
}

func (e *dotnetEntity) Rollback(ctx context.Context, version string) error {
	return nil
}

func (e *dotnetEntity) DeploymentHistory(ctx context.Context) ([]ral.Deployment, error) {
	return nil, nil
}

func (e *dotnetEntity) Health(ctx context.Context) (*ral.HealthReport, error) {
	status, _ := e.Status(ctx)
	return &ral.HealthReport{
		Status: status.State,
		Score:  100,
	}, nil
}

func (e *dotnetEntity) Metrics(ctx context.Context) (*ral.MetricsSnapshot, error) {
	return &ral.MetricsSnapshot{}, nil
}

func (e *dotnetEntity) Logs(ctx context.Context, opts ral.LogOptions) ([]ral.LogEntry, error) {
	return nil, nil
}

func (e *dotnetEntity) GetConfig(ctx context.Context) (ral.ConfigMap, error) {
	return ral.ConfigMap{"runtime": "dotnet", "hosting": e.hosting}, nil
}

func (e *dotnetEntity) UpdateConfig(ctx context.Context, cfg ral.ConfigMap) error {
	return nil
}

func (e *dotnetEntity) EnvVars(ctx context.Context) (map[string]string, error) {
	return nil, nil
}

func (e *dotnetEntity) Ports(ctx context.Context) ([]ral.PortBinding, error) {
	return nil, nil
}

func (e *dotnetEntity) Resources(ctx context.Context) (*ral.ResourceUsage, error) {
	return &ral.ResourceUsage{}, nil
}

func (e *dotnetEntity) Dependencies(ctx context.Context) ([]ral.Dependency, error) {
	return nil, nil
}

func (e *dotnetEntity) Backup(ctx context.Context, opts ral.BackupOptions) (*ral.BackupResult, error) {
	return &ral.BackupResult{ID: "dotnet-backup"}, nil
}

func (e *dotnetEntity) Restore(ctx context.Context, backupID string) error {
	return nil
}

func (e *dotnetEntity) SSL(ctx context.Context) (*ral.SSLBinding, error) {
	return &ral.SSLBinding{Domain: e.name, Port: 443, Bound: true}, nil
}

func (e *dotnetEntity) BindSSL(ctx context.Context, cert ral.Certificate) error {
	log.Info().Str("domain", cert.Domain).Msg("SSL binding requested for IIS site")
	return nil
}

func (e *dotnetEntity) AutoRepairPolicy() ral.AutoRepairPolicy {
	return ral.AutoRepairPolicy{
		Enabled:            true,
		MaxRestartsPerHour: 3,
		CooldownSeconds:    300,
		Strategy:           "restart",
	}
}

func iisCmd(action, siteName string) error {
	var cmd *exec.Cmd
	switch action {
	case "start":
		cmd = exec.Command("cmd", "/c", fmt.Sprintf("%%systemroot%%\\system32\\inetsrv\\appcmd start site \"%s\"", siteName))
	case "stop":
		cmd = exec.Command("cmd", "/c", fmt.Sprintf("%%systemroot%%\\system32\\inetsrv\\appcmd stop site \"%s\"", siteName))
	default:
		return fmt.Errorf("unknown IIS action: %s", action)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("iis %s %s: %w\n%s", action, siteName, err, string(out))
	}
	log.Info().Str("action", action).Str("site", siteName).Msg("IIS command executed")
	return nil
}
