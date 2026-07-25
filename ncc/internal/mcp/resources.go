package mcp

func (s *MCPServer) registerResources() {
	res := func(uri, name, desc string, handler ResourceHandler) {
		s.resources[uri] = Resource{URI: uri, Name: name, Description: desc, MimeType: "application/json", Handler: handler}
	}

	res("narad://servers/list", "All Servers", "List all registered servers", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v1/servers")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://pm2/processes", "PM2 Processes", "All PM2 processes across servers", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/pm2/processes")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://tunnels/list", "All Tunnels", "WireGuard peers and tunnel links", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/wg/peers")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://deployments/recent", "Recent Deployments", "Last 30 deployment jobs", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/scheduler/jobs")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://alerts/active", "Active Alerts", "Currently active alerts", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v1/alerts?status=active")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://certificates/list", "SSL Certificates", "All SSL certificates with expiry", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v1/security/certificates")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://graph/topology", "Knowledge Graph", "Full infrastructure topology graph", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/graph/")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://ai/insights", "AI Insights", "AI-generated infrastructure insights", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/ai/insights")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://observability/unified", "Unified Observability", "Metrics + logs + events + topology in one view", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/observability/unified")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://marketplace/catalog", "Marketplace Catalog", "All installable infrastructure services", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/marketplace/catalog")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://automation/rules", "Automation Rules", "All automation rules with status", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/automation/rules")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://blueprints/templates", "Blueprint Templates", "Infrastructure deployment templates", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/blueprints/templates")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://health/global", "Global Health", "System-wide health score and summary", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v1/health")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://connections/list", "Connections", "All service connections", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v1/connections")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://plugins/list", "Plugins", "All registered plugins with capabilities", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/ral/plugins")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
	res("narad://ai/agents", "AI Agents", "All 20 AI agents with roles", func(_ string) (string, error) {
		data, err := s.client.Get("/api/v2/ai/agents")
		if err != nil { return "", err }
		return formatJSON(data), nil
	})
}

func (s *MCPServer) registerPrompts() {
	s.prompts["diagnose_server"] = Prompt{
		Name: "diagnose_server", Description: "Diagnose a server issue — check CPU, RAM, disk, deployments, alerts, and PM2 processes",
		Arguments: []PromptArgument{{Name: "server_id", Description: "Server name or ID to diagnose", Required: true}},
	}
	s.prompts["deploy_application"] = Prompt{
		Name: "deploy_application", Description: "Guided deployment — check resources, validate deps, queue deployment, monitor progress",
		Arguments: []PromptArgument{
			{Name: "app_name", Description: "Application name", Required: true},
			{Name: "version", Description: "Version to deploy", Required: true},
			{Name: "server_id", Description: "Target server", Required: true},
		},
	}
	s.prompts["audit_security"] = Prompt{
		Name: "audit_security", Description: "Security audit — SSL certs, RBAC, firewall, unauthorized access, risk flags",
		Arguments: []PromptArgument{},
	}
	s.prompts["capacity_planning"] = Prompt{
		Name: "capacity_planning", Description: "Capacity forecast — CPU/RAM/Disk trends, bottlenecks, scaling recommendations",
		Arguments: []PromptArgument{{Name: "server_id", Description: "Server to analyze", Required: false}},
	}
	s.prompts["incident_postmortem"] = Prompt{
		Name: "incident_postmortem", Description: "Incident analysis — root cause, timeline, affected services, preventive measures",
		Arguments: []PromptArgument{{Name: "incident_id", Description: "Incident ID to analyze", Required: true}},
	}
	s.prompts["tunnel_setup"] = Prompt{
		Name: "tunnel_setup", Description: "Setup secure tunnel between servers — WireGuard key exchange, IP allocation, peer config",
		Arguments: []PromptArgument{
			{Name: "source", Description: "Source server", Required: true},
			{Name: "destination", Description: "Destination server", Required: true},
			{Name: "tunnel_type", Description: "Tunnel type (wireguard/ssh/cloudflare)", Required: false},
		},
	}
	s.prompts["health_check"] = Prompt{
		Name: "health_check", Description: "Comprehensive health check — all servers, tunnels, certificates, deployments, alerts. Score 0-100.",
		Arguments: []PromptArgument{},
	}
	s.prompts["optimize_infrastructure"] = Prompt{
		Name: "optimize_infrastructure", Description: "Optimization recommendations — right-sizing, idle resources, consolidation, cost savings",
		Arguments: []PromptArgument{{Name: "server_id", Description: "Server to analyze (or omit for all)", Required: false}},
	}
	s.prompts["generate_runbook"] = Prompt{
		Name: "generate_runbook", Description: "Generate operational runbook — startup, shutdown, monitoring, backup, restore, troubleshooting",
		Arguments: []PromptArgument{{Name: "service_name", Description: "Service to generate runbook for", Required: true}},
	}
	s.prompts["onboard_developer"] = Prompt{
		Name: "onboard_developer", Description: "Infrastructure overview for new team members — key services, dependencies, architecture, deployment",
		Arguments: []PromptArgument{},
	}
	s.prompts["migrate_service"] = Prompt{
		Name: "migrate_service", Description: "Service migration plan — dependencies, backup, deploy, validate, cutover",
		Arguments: []PromptArgument{
			{Name: "service_name", Description: "Service to migrate", Required: true},
			{Name: "source_server", Description: "Current server", Required: true},
			{Name: "target_server", Description: "Target server", Required: true},
		},
	}
}
