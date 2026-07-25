package aiops

import (
	"context"
	"strings"
)

type Domain string

const (
	DomainInfrastructure Domain = "infrastructure"
	DomainNetwork        Domain = "network"
	DomainDatabase       Domain = "database"
	DomainWindows        Domain = "windows"
	DomainLinux          Domain = "linux"
	DomainContainers     Domain = "containers"
	DomainPM2            Domain = "pm2"
	DomainIIS            Domain = "iis"
	DomainTunnels        Domain = "tunnels"
	DomainSecurity       Domain = "security"
	DomainDeployment     Domain = "deployment"
	DomainMonitoring     Domain = "monitoring"
	DomainRCA            Domain = "rca"
	DomainPrediction     Domain = "prediction"
	DomainDocumentation  Domain = "documentation"
	DomainWorkflow       Domain = "workflow"
	DomainKnowledge      Domain = "knowledge"
	DomainCapacity       Domain = "capacity"
	DomainConfig         Domain = "configuration"
	DomainAdvisor        Domain = "advisor"
)

type AIAgent interface {
	Name()       string
	Role()       string
	Domain()     Domain
	Expertise()  string
	CanHandle(intent string, query AIQuery) bool
}

type baseAgent struct {
	name      string
	role      string
	domain    Domain
	expertise string
	keywords  []string
}

func (a *baseAgent) Name() string      { return a.name }
func (a *baseAgent) Role() string      { return a.role }
func (a *baseAgent) Domain() Domain    { return a.domain }
func (a *baseAgent) Expertise() string { return a.expertise }
func (a *baseAgent) CanHandle(intent string, query AIQuery) bool {
	q := strings.ToLower(query.Query)
	for _, kw := range a.keywords {
		if strings.Contains(q, kw) || strings.Contains(intent, kw) {
			return true
		}
	}
	return false
}

type AgentFramework struct {
	agents map[string]AIAgent
	rag    *RAGPipeline
}

func NewAgentFramework(rag *RAGPipeline) *AgentFramework {
	af := &AgentFramework{
		agents: make(map[string]AIAgent),
		rag:    rag,
	}

	af.register(&baseAgent{"infra_agent", "Senior Infrastructure Engineer", DomainInfrastructure, "Servers, VMs, resource allocation, capacity", []string{"server", "cpu", "ram", "disk", "slow", "resource", "health", "capacity"}})
	af.register(&baseAgent{"network_agent", "Senior Network Engineer", DomainNetwork, "Tunnels, latency, bandwidth, ports, connectivity", []string{"network", "tunnel", "latency", "bandwidth", "port", "connect", "packet"}})
	af.register(&baseAgent{"database_agent", "Senior Database Administrator", DomainDatabase, "PostgreSQL, MySQL, Redis, SQL Server, MongoDB", []string{"database", "postgres", "mysql", "redis", "sql", "mongo", "query", "connection pool"}})
	af.register(&baseAgent{"windows_agent", "Senior Windows Administrator", DomainWindows, "IIS, Windows Services, .NET, PowerShell", []string{"windows", "iis", "dotnet", "asp", "appcmd", "service"}})
	af.register(&baseAgent{"linux_agent", "Senior Linux Administrator", DomainLinux, "systemd, processes, kernel, PM2, shell", []string{"linux", "systemd", "kernel", "process", "pm2", "bash"}})
	af.register(&baseAgent{"container_agent", "Senior Container Engineer", DomainContainers, "Docker, containers, images, compose, Kubernetes", []string{"docker", "container", "image", "compose", "k8s", "kubernetes"}})
	af.register(&baseAgent{"pm2_agent", "PM2 Process Specialist", DomainPM2, "PM2 processes, Node.js apps, clustering", []string{"pm2", "pm2 process", "node process"}})
	af.register(&baseAgent{"iis_agent", "IIS Specialist", DomainIIS, "IIS sites, app pools, bindings, SSL", []string{"iis site", "app pool", "binding", "iis"}})
	af.register(&baseAgent{"tunnel_agent", "Tunnel Specialist", DomainTunnels, "WireGuard, SSH, Cloudflare, FRP tunnels", []string{"wireguard", "ssh tunnel", "cloudflare", "frp", "vpn"}})
	af.register(&baseAgent{"security_agent", "Senior Security Advisor", DomainSecurity, "Certificates, RBAC, vulnerabilities, compliance", []string{"security", "ssl", "cert", "vulnerab", "rbac", "firewall", "compliance"}})
	af.register(&baseAgent{"deployment_agent", "Senior DevOps Engineer", DomainDeployment, "Deployments, rollbacks, CI/CD, pipelines", []string{"deploy", "rollback", "ci/cd", "pipeline", "release"}})
	af.register(&baseAgent{"monitor_agent", "Senior SRE", DomainMonitoring, "Metrics, thresholds, alerts, trends", []string{"metric", "alert", "threshold", "prometheus", "grafana", "trend"}})
	af.register(&baseAgent{"rca_agent", "RCA Investigator", DomainRCA, "Root cause analysis, incident correlation", []string{"rca", "root cause", "incident", "outage", "why"}})
	af.register(&baseAgent{"predict_agent", "Predictive Analytics Engineer", DomainPrediction, "Forecasting, anomaly detection, trends", []string{"predict", "forecast", "trend", "next month", "future", "anomaly"}})
	af.register(&baseAgent{"docs_agent", "Technical Documentation Specialist", DomainDocumentation, "Runbooks, guides, API docs, configuration", []string{"docs", "documentation", "runbook", "guide", "how to"}})
	af.register(&baseAgent{"workflow_agent", "Workflow Automation Engineer", DomainWorkflow, "Blueprints, workflows, automation", []string{"workflow", "blueprint", "automation", "generate workflow"}})
	af.register(&baseAgent{"knowledge_agent", "Knowledge Graph Specialist", DomainKnowledge, "Entity relationships, dependencies, topology", []string{"depend", "blast radius", "relationship", "impact", "which apps"}})
	af.register(&baseAgent{"capacity_agent", "Capacity Planning Engineer", DomainCapacity, "Resource forecasting, scaling, right-sizing", []string{"capacity", "scale", "enough", "shortage", "provision"}})
	af.register(&baseAgent{"config_agent", "Configuration Management Specialist", DomainConfig, "Config drift, env vars, settings", []string{"config", "env var", "setting", "duplicate", "drift"}})
	af.register(&baseAgent{"advisor_agent", "Senior Platform Advisor", DomainAdvisor, "Cross-domain optimization and recommendations", []string{"optimize", "recommend", "improve", "best practice", "review"}})

	return af
}

func (af *AgentFramework) register(a AIAgent) {
	af.agents[a.Name()] = a
}

func (af *AgentFramework) Route(intent string, query AIQuery) []AIAgent {
	var matched []AIAgent

	for _, agent := range af.agents {
		if agent.CanHandle(intent, query) {
			matched = append(matched, agent)
		}
	}

	if len(matched) == 0 {
		if infra, ok := af.agents["infra_agent"]; ok {
			matched = append(matched, infra)
		}
	}

	if advisor, ok := af.agents["advisor_agent"]; ok {
		alreadyHas := false
		for _, m := range matched {
			if m.Name() == "advisor_agent" {
				alreadyHas = true
				break
			}
		}
		if !alreadyHas {
			matched = append(matched, advisor)
		}
	}

	if len(matched) > 4 {
		matched = matched[:4]
	}

	return matched
}

func (af *AgentFramework) Get(name string) (AIAgent, bool) {
	a, ok := af.agents[name]
	return a, ok
}

func (af *AgentFramework) List() []AIAgent {
	result := make([]AIAgent, 0, len(af.agents))
	for _, a := range af.agents {
		result = append(result, a)
	}
	return result
}

func (af *AgentFramework) Info() []map[string]interface{} {
	var info []map[string]interface{}
	for _, a := range af.agents {
		info = append(info, map[string]interface{}{
			"name": a.Name(), "role": a.Role(), "domain": string(a.Domain()),
			"expertise": a.Expertise(),
		})
	}
	return info
}

var _ = context.Background
