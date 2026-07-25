package ral

import (
	"context"
	"time"
)

// ─── Types ────────────────────────────────────────

type EntityType string

const (
	TypeApplication EntityType = "application"
	TypeDatabase    EntityType = "database"
	TypeProxy       EntityType = "proxy"
	TypeTunnel      EntityType = "tunnel"
	TypeService     EntityType = "service"
)

type Capability string

const (
	CapDeploy     Capability = "deploy"
	CapStart      Capability = "start"
	CapStop       Capability = "stop"
	CapRestart    Capability = "restart"
	CapLogs       Capability = "logs"
	CapMetrics    Capability = "metrics"
	CapHealth     Capability = "health"
	CapBackup     Capability = "backup"
	CapRestore    Capability = "restore"
	CapConfig     Capability = "config"
	CapEnvVars    Capability = "env_vars"
	CapScale      Capability = "scale"
	CapSSL        Capability = "ssl"
	CapRollback   Capability = "rollback"
	CapAutoRepair Capability = "auto_repair"
	CapMonitor    Capability = "monitoring"
	CapVersion    Capability = "versioning"
)

type PluginCategory string

const (
	CategoryRuntime   PluginCategory = "runtime"
	CategoryDatabase  PluginCategory = "database"
	CategoryProxy     PluginCategory = "proxy"
	CategoryTunnel    PluginCategory = "tunnel"
	CategoryMonitor   PluginCategory = "monitor"
	CategoryStorage   PluginCategory = "storage"
	CategoryMessaging PluginCategory = "messaging"
)

// ─── Entity Status ─────────────────────────────────

type EntityStatus struct {
	State     string
	Healthy   bool
	Uptime    time.Duration
	PID       int
	StartedAt time.Time
}

type MetricsSnapshot struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryMB      float64 `json:"memory_mb"`
	DiskMB        float64 `json:"disk_mb"`
	NetworkRxBps  float64 `json:"network_rx_bps"`
	NetworkTxBps  float64 `json:"network_tx_bps"`
	RequestRate   float64 `json:"request_rate"`
	ErrorRate     float64 `json:"error_rate"`
	LatencyP95Ms float64 `json:"latency_p95_ms"`
}

type ResourceUsage struct {
	CPUsAllocated     float64
	CPUsUsed          float64
	MemoryAllocatedMB float64
	MemoryUsedMB      float64
	DiskAllocatedGB   float64
	DiskUsedGB        float64
	Ports             []PortBinding
}

type PortBinding struct {
	Port     int
	Protocol string
	State    string
	Process  string
}

type HealthReport struct {
	Status      string
	Score       int
	Checks      []HealthCheck
	LastChecked time.Time
}

type HealthCheck struct {
	Name      string
	Status    string
	Message   string
	LatencyMs float64
}

type HealthResult struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	LatencyMs float64 `json:"latency_ms"`
}

type HealthResponse struct {
	Status      string         `json:"status"`
	Score       int            `json:"score"`
	Checks      []HealthResult `json:"checks"`
	LastChecked time.Time      `json:"last_checked"`
}

type ConfigMap map[string]interface{}

type DeployRequest struct {
	Version     string
	ArtifactURL string
	Strategy    string
	Metadata    map[string]string
}

type DeployResult struct {
	Version   string
	Status    string
	LogOutput string
	Duration  time.Duration
}

type Deployment struct {
	ID        string
	Version   string
	Status    string
	StartedAt time.Time
	EndedAt   time.Time
}

type LogOptions struct {
	Lines int
	Since time.Duration
}

type LogEntry struct {
	Stream    string
	Message   string
	Timestamp time.Time
}

type BackupOptions struct {
	Type      string
	TargetDir string
}

type BackupResult struct {
	ID       string
	Path     string
	SizeBytes int64
	Checksum string
}

type Certificate struct {
	Domain      string
	CertPath    string
	KeyPath     string
	ExpiresAt   time.Time
	AutoRenew   bool
}

type SSLBinding struct {
	Domain   string
	Port     int
	CertPath string
	KeyPath  string
	Bound    bool
}

type AutoRepairPolicy struct {
	Enabled             bool
	MaxRestartsPerHour  int
	CooldownSeconds     int
	EscalationAfterFail int
	Strategy            string
}

type Dependency struct {
	Name     string
	Type     string
	Critical bool
}

// ─── Runtime Info (detection result) ────────────────

type RuntimeInfo struct {
	Runtime      string
	Framework    string
	Version      string
	Language     string
	Ports        []int
	Dependencies []string
	BuildCommand string
	StartCommand string
	EnvFiles     []string
	StaticOutput string
	HasDatabase  bool
	DatabaseType string
}

// ─── Entity Manifest ────────────────────────────────

type EntityManifest struct {
	Name        string
	Runtime     string
	Framework   string
	Hosting     string
	Source      SourceConfig
	Resources   ResourceConfig
	Networking  NetworkConfig
	Database    DatabaseConfig
	Deployment  DeploymentConfig
	Scaling     ScalingConfig
	Monitoring  MonitoringConfig
	Backup      BackupConfig
	AutoRepair  AutoRepairConfig
	Environment map[string]string
	Secrets     []string
	Deps        []ManifestDependency
}

type SourceConfig struct {
	Repository string
	Branch     string
	BuildCmd   string
	StartCmd   string
	WorkDir    string
}

type ResourceConfig struct {
	CPU    ResourceLimit
	Memory ResourceLimit
	Disk   DiskLimit
}

type ResourceLimit struct {
	Min float64
	Max float64
}

type DiskLimit struct {
	Size string
	Type string
}

type NetworkConfig struct {
	Ports   []PortConfig
	Domain  string
	SSL     SSLConfig
	Ingress IngressConfig
}

type PortConfig struct {
	Port     int
	Protocol string
	Name     string
	Public   bool
}

type SSLConfig struct {
	Enabled  bool
	Provider string
}

type IngressConfig struct {
	Enabled     bool
	Proxy       string
	Middlewares []MiddlewareConfig
}

type MiddlewareConfig struct {
	Name   string
	Config map[string]interface{}
}

type DatabaseConfig struct {
	Engine           string
	Version          string
	Name             string
	ConnectionString string
}

type DeploymentConfig struct {
	Strategy           string
	HealthCheckPath    string
	HealthCheckPort    int
	RollbackOnFailure  bool
	MaxHistory         int
}

type ScalingConfig struct {
	MinInstances int
	MaxInstances int
	TargetCPU    int
	TargetMemory int
	ScaleDownDelay string
}

type MonitoringConfig struct {
	MetricsPort int
	Alerts      []AlertRule
}

type AlertRule struct {
	Metric   string
	Threshold float64
	Severity string
	Channels []string
}

type BackupConfig struct {
	Enabled   bool
	Schedule  string
	Retention string
}

type AutoRepairConfig struct {
	Enabled             bool
	MaxRestartsPerHour  int
	CooldownSeconds     int
	EscalationAfterFail int
	Strategy            string
}

type ManifestDependency struct {
	Name     string
	Type     string
	Required bool
}

// ─── ManagedEntity Interface ───────────────────────

// ManagedEntity is the universal contract every managed resource implements.
type ManagedEntity interface {
	ID()      string
	Name()    string
	Type()    EntityType
	Runtime() string

	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Restart(ctx context.Context) error
	Status(ctx context.Context) (*EntityStatus, error)

	Deploy(ctx context.Context, req DeployRequest) (*DeployResult, error)
	Rollback(ctx context.Context, version string) error
	DeploymentHistory(ctx context.Context) ([]Deployment, error)

	Health(ctx context.Context) (*HealthReport, error)

	Metrics(ctx context.Context) (*MetricsSnapshot, error)
	Logs(ctx context.Context, opts LogOptions) ([]LogEntry, error)

	GetConfig(ctx context.Context) (ConfigMap, error)
	UpdateConfig(ctx context.Context, cfg ConfigMap) error
	EnvVars(ctx context.Context) (map[string]string, error)

	Ports(ctx context.Context) ([]PortBinding, error)
	Resources(ctx context.Context) (*ResourceUsage, error)

	Dependencies(ctx context.Context) ([]Dependency, error)

	Backup(ctx context.Context, opts BackupOptions) (*BackupResult, error)
	Restore(ctx context.Context, backupID string) error

	SSL(ctx context.Context) (*SSLBinding, error)
	BindSSL(ctx context.Context, cert Certificate) error

	AutoRepairPolicy() AutoRepairPolicy
}

// ─── Plugin Interface ──────────────────────────────

// Plugin is the interface every Runtime/Database/Infra plugin implements.
type Plugin interface {
	Name()        string
	Version()     string
	Category()    PluginCategory
	Capabilities() []Capability

	CanManage(path string) bool
	DetectRuntime(path string) (*RuntimeInfo, error)

	Create(ctx context.Context, manifest EntityManifest) (ManagedEntity, error)
	Adopt(ctx context.Context, resourceID string) (ManagedEntity, error)
}
