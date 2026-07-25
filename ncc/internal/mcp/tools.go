package mcp

import "encoding/json"

func (s *MCPServer) registerTools() {
	// ─── Servers (5) ──────────────────────────────
	s.tools["list_servers"] = Tool{
		Name:        "list_servers",
		Description: "List all registered servers in Narad. Returns name, IP, OS, status, CPU, RAM, disk, and health.",
		InputSchema: rawSchema(`{"type":"object","properties":{"status":{"type":"string","enum":["online","offline","degraded"]},"environment":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			q := ""
			if v, ok := args["status"].(string); ok { q += "?status=" + v }
			data, err := s.client.Get("/api/v1/servers" + q)
			if err != nil { return "NCC not reachable", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_server"] = Tool{
		Name: "get_server", Description: "Get detailed info for a server by name or ID.",
		InputSchema: rawSchema(`{"type":"object","properties":{"server_id":{"type":"string"}},"required":["server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v1/servers/" + args["server_id"].(string))
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_server_health"] = Tool{
		Name: "get_server_health", Description: "Get health score and status for a server.",
		InputSchema: rawSchema(`{"type":"object","properties":{"server_id":{"type":"string"}},"required":["server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v1/monitoring/health")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_server_metrics"] = Tool{
		Name: "get_server_metrics", Description: "Get CPU/RAM/Disk metrics for a server over time.",
		InputSchema: rawSchema(`{"type":"object","properties":{"server_id":{"type":"string"},"minutes":{"type":"number"}},"required":["server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v1/monitoring/metrics")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["provision_server"] = Tool{
		Name: "provision_server", Description: "Provision a new server in Narad. ⚠️ Creates infrastructure resources.",
		InputSchema: rawSchema(`{"type":"object","properties":{"name":{"type":"string"},"cpu":{"type":"number"},"ram_gb":{"type":"number"},"disk_gb":{"type":"number"},"os":{"type":"string"}},"required":["name"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v1/servers", args)
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── PM2 (6) ──────────────────────────────────
	s.tools["list_pm2_processes"] = Tool{
		Name: "list_pm2_processes", Description: "List PM2 processes across all servers or filter by server/status.",
		InputSchema: rawSchema(`{"type":"object","properties":{"server_id":{"type":"string"},"status":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			q := ""
			if v, ok := args["server_id"].(string); ok { q += "?server_id=" + v }
			data, err := s.client.Get("/api/v2/pm2/processes" + q)
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["start_pm2_process"] = Tool{
		Name: "start_pm2_process", Description: "Start a PM2 process. ⚠️ MEDIUM RISK.",
		InputSchema: rawSchema(`{"type":"object","properties":{"process_id":{"type":"string"}},"required":["process_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/pm2/processes/"+args["process_id"].(string)+"/start", nil)
			if err != nil { return "", err }
			return "PM2 process start queued: " + formatJSON(data), nil
		},
	}
	s.tools["stop_pm2_process"] = Tool{
		Name: "stop_pm2_process", Description: "Stop a PM2 process. ⚠️ HIGH RISK — will cause service interruption.",
		InputSchema: rawSchema(`{"type":"object","properties":{"process_id":{"type":"string"}},"required":["process_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/pm2/processes/"+args["process_id"].(string)+"/stop", nil)
			if err != nil { return "", err }
			return "PM2 process stop queued: " + formatJSON(data), nil
		},
	}
	s.tools["restart_pm2_process"] = Tool{
		Name: "restart_pm2_process", Description: "Restart a PM2 process. ⚠️ MEDIUM RISK — brief interruption.",
		InputSchema: rawSchema(`{"type":"object","properties":{"process_id":{"type":"string"}},"required":["process_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/pm2/processes/"+args["process_id"].(string)+"/restart", nil)
			if err != nil { return "", err }
			return "PM2 process restart queued: " + formatJSON(data), nil
		},
	}
	s.tools["get_pm2_logs"] = Tool{
		Name: "get_pm2_logs", Description: "Get recent logs for a PM2 process.",
		InputSchema: rawSchema(`{"type":"object","properties":{"process_id":{"type":"string"},"lines":{"type":"number"}},"required":["process_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			lines := "100"
			if v, ok := args["lines"]; ok { lines = v.(string) }
			data, err := s.client.Get("/api/v2/pm2/processes/" + args["process_id"].(string) + "/logs?limit=" + lines)
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["scale_pm2_process"] = Tool{
		Name: "scale_pm2_process", Description: "Scale PM2 process instances. ⚠️ MEDIUM RISK.",
		InputSchema: rawSchema(`{"type":"object","properties":{"process_id":{"type":"string"},"instances":{"type":"number"}},"required":["process_id","instances"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/pm2/processes/"+args["process_id"].(string)+"/scale", map[string]interface{}{"instances": args["instances"]})
			if err != nil { return "", err }
			return "Scale queued: " + formatJSON(data), nil
		},
	}

	// ─── Tunnels (5) ──────────────────────────────
	s.tools["list_tunnels"] = Tool{
		Name: "list_tunnels", Description: "List all WireGuard/SSH/Cloudflare tunnels and their status.",
		InputSchema: rawSchema(`{"type":"object","properties":{"status":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/wg/peers")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_tunnel_config"] = Tool{
		Name: "get_tunnel_config", Description: "Get WireGuard config for an agent — includes peer list.",
		InputSchema: rawSchema(`{"type":"object","properties":{"agent_id":{"type":"string"}},"required":["agent_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/wg/peers/" + args["agent_id"].(string) + "/config")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["create_tunnel_link"] = Tool{
		Name: "create_tunnel_link", Description: "Create a WireGuard tunnel between two agents.",
		InputSchema: rawSchema(`{"type":"object","properties":{"source_agent_id":{"type":"string"},"dest_agent_id":{"type":"string"}},"required":["source_agent_id","dest_agent_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/wg/links", args)
			if err != nil { return "", err }
			return "Tunnel link created: " + formatJSON(data), nil
		},
	}
	s.tools["get_tunnel_links"] = Tool{
		Name: "get_tunnel_links", Description: "List all active tunnel links between agents.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/wg/links")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_ncc_wg_key"] = Tool{
		Name: "get_ncc_wg_key", Description: "Get NCC WireGuard public key and subnet info.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/wg/ncc-key")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── Deployments (4) ──────────────────────────
	s.tools["list_deployments"] = Tool{
		Name: "list_deployments", Description: "List recent deployments with status.",
		InputSchema: rawSchema(`{"type":"object","properties":{"status":{"type":"string"},"limit":{"type":"number"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/scheduler/jobs")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["deploy_application"] = Tool{
		Name: "deploy_application", Description: "Queue an application deployment. ⚠️ HIGH RISK.",
		InputSchema: rawSchema(`{"type":"object","properties":{"app_name":{"type":"string"},"version":{"type":"string"},"server_id":{"type":"string"},"strategy":{"type":"string","enum":["direct","blue_green","canary"]}},"required":["app_name","server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/scheduler/jobs", map[string]interface{}{"type": "deploy", "payload": args})
			if err != nil { return "", err }
			return "Deployment queued: " + formatJSON(data), nil
		},
	}
	s.tools["rollback_deployment"] = Tool{
		Name: "rollback_deployment", Description: "Rollback an application to previous version. ⚠️ HIGH RISK.",
		InputSchema: rawSchema(`{"type":"object","properties":{"app_name":{"type":"string"},"server_id":{"type":"string"}},"required":["app_name","server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/scheduler/jobs", map[string]interface{}{"type": "rollback", "payload": args})
			if err != nil { return "", err }
			return "Rollback queued: " + formatJSON(data), nil
		},
	}
	s.tools["get_deployment_status"] = Tool{
		Name: "get_deployment_status", Description: "Check status of a deployment job.",
		InputSchema: rawSchema(`{"type":"object","properties":{"job_id":{"type":"string"}},"required":["job_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/scheduler/jobs/" + args["job_id"].(string))
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── AI & Insights (5) ────────────────────────
	s.tools["ask_ai_copilot"] = Tool{
		Name: "ask_ai_copilot", Description: "Ask the Narad AI Copilot any infrastructure question. Returns analysis with findings, recommendations, and risks.",
		InputSchema: rawSchema(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/ai/chat", map[string]interface{}{"query": args["query"]})
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_ai_insights"] = Tool{
		Name: "get_ai_insights", Description: "Get AI-generated infrastructure insights, anomalies, and predictions.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/ai/insights")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["analyze_incident"] = Tool{
		Name: "analyze_incident", Description: "Run root cause analysis on an incident.",
		InputSchema: rawSchema(`{"type":"object","properties":{"incident_id":{"type":"string"}},"required":["incident_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v1/ai/investigate/"+args["incident_id"].(string), nil)
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_capacity_report"] = Tool{
		Name: "get_capacity_report", Description: "Get capacity forecast for servers — CPU/RAM/Disk trends 30 days out.",
		InputSchema: rawSchema(`{"type":"object","properties":{"server_id":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v1/ai/scores/global")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["list_ai_agents"] = Tool{
		Name: "list_ai_agents", Description: "List all 20 AI agents with their roles and expertise.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/ai/agents")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── Query & Graph (4) ────────────────────────
	s.tools["search_infrastructure"] = Tool{
		Name: "search_infrastructure", Description: "Full-text search across all infrastructure entities (servers, apps, PM2, tunnels, databases).",
		InputSchema: rawSchema(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/nir/query?search=" + args["query"].(string))
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_dependency_graph"] = Tool{
		Name: "get_dependency_graph", Description: "Get upstream and downstream dependencies for an entity.",
		InputSchema: rawSchema(`{"type":"object","properties":{"entity_id":{"type":"string"}},"required":["entity_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/graph/entity/" + args["entity_id"].(string) + "/dependencies?direction=both")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_impact_analysis"] = Tool{
		Name: "get_impact_analysis", Description: "What depends on this entity? Blast radius analysis with critical path detection.",
		InputSchema: rawSchema(`{"type":"object","properties":{"entity_id":{"type":"string"}},"required":["entity_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/graph/impact/" + args["entity_id"].(string))
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["get_infrastructure_summary"] = Tool{
		Name: "get_infrastructure_summary", Description: "Global infrastructure summary — counts by type, health scores.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/nir/summary")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── Automation & Workflows (3) ───────────────
	s.tools["list_automation_rules"] = Tool{
		Name: "list_automation_rules", Description: "List automation rules with status (enabled/disabled) and run counts.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/automation/rules")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["toggle_automation_rule"] = Tool{
		Name: "toggle_automation_rule", Description: "Enable or disable an automation rule.",
		InputSchema: rawSchema(`{"type":"object","properties":{"rule_id":{"type":"string"}},"required":["rule_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/automation/rules/"+args["rule_id"].(string)+"/toggle", nil)
			if err != nil { return "", err }
			return "Rule toggled: " + formatJSON(data), nil
		},
	}
	s.tools["list_blueprint_templates"] = Tool{
		Name: "list_blueprint_templates", Description: "List available blueprint templates for one-click infrastructure deployment.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/blueprints/templates")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}

	// ─── Marketplace (2) ──────────────────────────
	s.tools["search_marketplace"] = Tool{
		Name: "search_marketplace", Description: "Search the infrastructure marketplace for installable services (Redis, PostgreSQL, Prometheus, Grafana, etc.).",
		InputSchema: rawSchema(`{"type":"object","properties":{"query":{"type":"string"},"category":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			q := ""
			if v, ok := args["query"].(string); ok { q += "?search=" + v }
			data, err := s.client.Get("/api/v2/marketplace/catalog" + q)
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["install_service"] = Tool{
		Name: "install_service", Description: "Install a service from the marketplace on a server. ⚠️ MEDIUM RISK.",
		InputSchema: rawSchema(`{"type":"object","properties":{"item_id":{"type":"string"},"server_id":{"type":"string"}},"required":["item_id","server_id"]}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Post("/api/v2/marketplace/install", args)
			if err != nil { return "", err }
			return "Installation queued: " + formatJSON(data), nil
		},
	}

	// ─── Connections (2) ──────────────────────────
	s.tools["list_connections"] = Tool{
		Name: "list_connections", Description: "List all service connections with protocol, status, and latency.",
		InputSchema: rawSchema(`{"type":"object","properties":{"status":{"type":"string"}}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v1/connections")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
	s.tools["list_plugins"] = Tool{
		Name: "list_plugins", Description: "List all registered plugins with their capabilities.",
		InputSchema: rawSchema(`{"type":"object","properties":{}}`),
		Handler: func(args map[string]interface{}) (string, error) {
			data, err := s.client.Get("/api/v2/ral/plugins")
			if err != nil { return "", err }
			return formatJSON(data), nil
		},
	}
}

func rawSchema(s string) json.RawMessage { return json.RawMessage(s) }
