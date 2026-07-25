# Narad MCP Server — Architecture & Implementation Plan

## Document Information

| Field | Value |
|---|---|
| **Document Type** | MCP Server Architecture & Implementation Plan |
| **Version** | v1.0.0 |
| **Status** | Ready for Implementation |
| **Target** | OpenCode, Antigravity, Codex, Claude Code, Cursor, Windsurf |
| **Protocol** | MCP (Model Context Protocol) — stdio transport |
| **Language** | Go (same codebase as NCC) |
| **Classification** | Internal — Confidential |

---

## 1. WHAT IS THIS?

An MCP server that turns Narad into an AI-accessible infrastructure copilot. Instead of clicking through dashboards, engineers can ask their coding assistant:

```
"Show me all servers with CPU above 80%"
"Restart the payment-api PM2 process on web-prod-01"
"Deploy v2.4.0 of order-matcher using blue-green strategy"
"What caused the outage at 14:32 today?"
"Add a WireGuard tunnel between AIQ-4 and AIQ-18"
"Show the knowledge graph path from Redis to payment-api"
```

The MCP server connects directly to Narad NCC's REST APIs and exposes them as MCP tools/resources.

---

## 2. ARCHITECTURE

```
┌─────────────────────────────────────────────────────────────────┐
│  AI CODING ASSISTANT (OpenCode / Claude Code / Antigravity)     │
│                                                                  │
│  User: "Why is Server-4 slow?"                                   │
│  AI: calls list_servers tool → gets Server-4 CPU 92%            │
│  AI: calls get_metrics tool → sees spike at 14:32              │
│  AI: calls get_deployments tool → finds v2.3.7 deployed 14:30  │
│  AI: "Server-4 CPU spiked after deployment v2.3.7. Rollback?"   │
│                                                                  │
└──────────────────────────┬──────────────────────────────────────┘
                           │ MCP Protocol (JSON-RPC over stdio)
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                    NARAD MCP SERVER (Go)                          │
│                                                                   │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌───────────────┐  │
│  │ TOOLS    │  │ RESOURCES│  │ PROMPTS  │  │ TRANSPORT      │  │
│  │ (30+)    │  │ (15+)    │  │ (10+)    │  │ (stdio/sse)    │  │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └───────────────┘  │
│       │              │              │                            │
│       └──────────────┼──────────────┘                            │
│                      │                                           │
│  ┌───────────────────▼───────────────────────────────────────┐  │
│  │              NCC CLIENT (HTTP)                              │  │
│  │  baseURL: https://ncc.algoiq.com:8080                      │  │
│  │  auth: Bearer token or API key                              │  │
│  └───────────────────────────────────────────────────────────┘  │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTPS
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                     NARAD NCC (existing)                          │
│  All REST APIs already built: servers, PM2, tunnels, AI, etc.   │
└─────────────────────────────────────────────────────────────────┘
```

---

## 3. MCP TOOLS (Functions AI can call)

### 3.1 Server Management (5 tools)

| Tool | Description | Parameters |
|---|---|---|
| `list_servers` | List all registered servers | `status?`, `environment?` |
| `get_server` | Get detailed server info | `server_id` |
| `get_server_health` | Get health score and metrics | `server_id` |
| `get_server_metrics` | Get CPU/RAM/Disk history | `server_id`, `minutes?` |
| `provision_server` | Provision a new server | `name`, `cpu`, `ram_gb`, `disk_gb`, `os` |

### 3.2 PM2 Management (6 tools)

| Tool | Description | Parameters |
|---|---|---|
| `list_pm2_processes` | List PM2 processes | `server_id?`, `status?` |
| `start_pm2_process` | Start a PM2 process | `process_name`, `server_id` |
| `stop_pm2_process` | Stop a PM2 process | `process_name`, `server_id` |
| `restart_pm2_process` | Restart a PM2 process | `process_name`, `server_id` |
| `get_pm2_logs` | Get PM2 process logs | `process_name`, `server_id`, `lines?` |
| `scale_pm2_process` | Scale PM2 instances | `process_name`, `server_id`, `instances` |

### 3.3 Tunnel Management (5 tools)

| Tool | Description | Parameters |
|---|---|---|
| `list_tunnels` | List all tunnels | `status?`, `type?` |
| `create_tunnel` | Create WireGuard/SSH/CF tunnel | `source_server`, `dest_server`, `type` |
| `delete_tunnel` | Remove a tunnel | `tunnel_id` |
| `get_tunnel_metrics` | Get tunnel latency/bandwidth | `tunnel_id` |
| `get_tunnel_peers` | List WireGuard peers | - |

### 3.4 Deployment (4 tools)

| Tool | Description | Parameters |
|---|---|---|
| `deploy_application` | Deploy an application | `app_name`, `version`, `server_id`, `strategy?` |
| `rollback_deployment` | Rollback to previous version | `app_name`, `server_id` |
| `list_deployments` | Get deployment history | `app_name?`, `server_id?`, `limit?` |
| `get_deployment_status` | Get live deployment progress | `deployment_id` |

### 3.5 AI & Insights (5 tools)

| Tool | Description | Parameters |
|---|---|---|
| `ask_ai_copilot` | Ask the AI copilot a question | `query` |
| `get_ai_insights` | Get AI-generated insights | - |
| `analyze_incident` | Run RCA on an incident | `incident_id` |
| `predict_metric` | Predict future metric value | `metric`, `entity_id`, `days` |
| `get_capacity_report` | Get capacity forecast | `server_id?` |

### 3.6 Infrastructure Query (4 tools)

| Tool | Description | Parameters |
|---|---|---|
| `search_infrastructure` | Full-text search across all entities | `query` |
| `get_dependency_graph` | Get dependency graph for entity | `entity_id` |
| `get_impact_analysis` | What depends on this entity? | `entity_id` |
| `get_infrastructure_summary` | Global infrastructure summary | - |

### 3.7 Automation & Workflow (3 tools)

| Tool | Description | Parameters |
|---|---|---|
| `execute_blueprint` | Execute a blueprint template | `template_name`, `instance_name` |
| `list_automation_rules` | List automation rules | - |
| `toggle_automation_rule` | Enable/disable a rule | `rule_id` |

### 3.8 Marketplace (2 tools)

| Tool | Description | Parameters |
|---|---|---|
| `search_marketplace` | Search installable services | `query?`, `category?` |
| `install_service` | Install from marketplace | `item_id`, `server_id` |

---

## 4. MCP RESOURCES (Data AI can read)

Resources provide structured data access without needing function calls.

| Resource URI | Description | Returns |
|---|---|---|
| `narad://servers/list` | All servers | JSON array |
| `narad://servers/{id}` | Single server detail | JSON object |
| `narad://pm2/processes` | All PM2 processes | JSON array |
| `narad://tunnels/list` | All tunnels | JSON array |
| `narad://tunnels/{id}/metrics` | Tunnel metrics | JSON object |
| `narad://deployments/recent` | Recent deployments | JSON array |
| `narad://alerts/active` | Active alerts | JSON array |
| `narad://certificates/expiring` | Expiring SSL certs | JSON array |
| `narad://graph/topology` | Knowledge graph topology | JSON object |
| `narad://graph/entity/{id}` | Entity with dependencies | JSON object |
| `narad://ai/insights` | AI-generated insights | JSON array |
| `narad://observability/unified` | Unified observability view | JSON object |
| `narad://marketplace/catalog` | Marketplace catalog | JSON array |
| `narad://automation/rules` | Automation rules | JSON array |
| `narad://blueprints/templates` | Blueprint templates | JSON array |
| `narad://health/global` | Global health summary | JSON object |

---

## 5. MCP PROMPTS (Guided workflows)

Prompts are pre-built conversation starters that guide the AI through common tasks.

| Prompt | Description | Template |
|---|---|---|
| `diagnose_server` | Diagnose a server issue | "Analyze server {server_id}. Check CPU, RAM, disk, recent deployments, active alerts, and PM2 processes. Provide root cause and recommendations." |
| `deploy_application` | Guided deployment | "Prepare deployment of {app_name} v{version} to {server_id}. Check resource availability, validate dependencies, queue deployment, monitor progress." |
| `audit_security` | Security audit | "Audit security posture. Check SSL certificates, RBAC roles, firewall rules, recent unauthorized access attempts. Flag risks with severity." |
| `capacity_planning` | Capacity forecast | "Analyze capacity for {server_id}. Forecast CPU/RAM/Disk 30 days out. Identify bottlenecks. Recommend scaling actions." |
| `incident_postmortem` | Incident analysis | "Analyze incident timeline for {incident_id}. Identify root cause, contributing factors, affected services, and preventive measures." |
| `tunnel_setup` | Setup secure tunnel | "Setup {tunnel_type} tunnel from {source} to {destination}. Generate keys, allocate IPs, configure peers, verify connectivity." |
| `migrate_service` | Service migration | "Plan migration of {service_name} from {source_server} to {target_server}. Check dependencies, backup data, deploy, validate, cutover." |
| `health_check` | Full health check | "Run comprehensive health check. Report on all servers, tunnels, certificates, deployments, and active alerts. Score 0-100." |
| `optimize_infrastructure` | Optimization recommendations | "Analyze infrastructure for optimization opportunities. Right-sizing, idle resources, consolidation, cost savings." |
| `generate_runbook` | Generate runbook | "Generate an operational runbook for {service_name}. Include startup, shutdown, monitoring, backup, restore, and troubleshooting steps." |
| `onboard_developer` | Onboard new developer | "Show infrastructure overview for a new team member. Key services, dependencies, architecture, deployment process, and useful commands." |

---

## 6. IMPLEMENTATION

### 6.1 Package Structure

```
ncc/cmd/narad-mcp/
├── main.go              # Entry point — starts MCP server
│
ncc/internal/mcp/
├── server.go            # MCP server — tool/resource/prompt registration
├── transport.go         # stdio transport (JSON-RPC)
├── tools_servers.go     # Server management tools
├── tools_pm2.go         # PM2 management tools
├── tools_tunnels.go     # Tunnel management tools
├── tools_deployments.go # Deployment tools
├── tools_ai.go          # AI & insights tools
├── tools_query.go       # Infrastructure query tools
├── tools_automation.go  # Automation & workflow tools
├── tools_marketplace.go # Marketplace tools
├── resources.go         # Resource definitions
├── prompts.go           # Prompt definitions
├── client.go            # NCC HTTP client (shared)
└── mcp_test.go          # Tests
```

### 6.2 Core MCP Server (Go)

```go
package mcp

import (
    "encoding/json"
    "fmt"
    "io"
    "os"
)

type MCPServer struct {
    name      string
    version   string
    tools     map[string]Tool
    resources map[string]Resource
    prompts   map[string]Prompt
    client    *NCCClient
}

type Tool struct {
    Name        string          `json:"name"`
    Description string          `json:"description"`
    InputSchema json.RawMessage `json:"inputSchema"`
    Handler     ToolHandler
}

type ToolHandler func(args map[string]interface{}) (string, error)

type Resource struct {
    URI         string `json:"uri"`
    Name        string `json:"name"`
    Description string `json:"description"`
    MimeType    string `json:"mimeType"`
    Handler     ResourceHandler
}

type ResourceHandler func(uri string) (string, error)

type Prompt struct {
    Name        string            `json:"name"`
    Description string            `json:"description"`
    Arguments   []PromptArgument  `json:"arguments"`
}

type PromptArgument struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    Required    bool   `json:"required"`
}

func NewMCPServer(name, version, nccURL, nccToken string) *MCPServer {
    s := &MCPServer{
        name:    name,
        version: version,
        client:  NewNCCClient(nccURL, nccToken),
        tools:     make(map[string]Tool),
        resources: make(map[string]Resource),
        prompts:   make(map[string]Prompt),
    }
    s.registerTools()
    s.registerResources()
    s.registerPrompts()
    return s
}

func (s *MCPServer) Run() error {
    // stdio transport: read JSON-RPC from stdin, write to stdout
    decoder := json.NewDecoder(os.Stdin)
    encoder := json.NewEncoder(os.Stdout)

    for {
        var req JSONRPCRequest
        if err := decoder.Decode(&req); err != nil {
            if err == io.EOF { break }
            continue
        }
        resp := s.handleRequest(req)
        encoder.Encode(resp)
    }
    return nil
}

func (s *MCPServer) handleRequest(req JSONRPCRequest) JSONRPCResponse {
    switch req.Method {
    case "initialize":
        return s.handleInitialize(req)
    case "tools/list":
        return s.handleToolsList(req)
    case "tools/call":
        return s.handleToolCall(req)
    case "resources/list":
        return s.handleResourcesList(req)
    case "resources/read":
        return s.handleResourceRead(req)
    case "prompts/list":
        return s.handlePromptsList(req)
    case "prompts/get":
        return s.handlePromptGet(req)
    default:
        return JSONRPCResponse{ID: req.ID, Error: &JSONRPCError{Code: -32601, Message: "method not found"}}
    }
}
```

### 6.3 Tool Definition Example

```go
func (s *MCPServer) registerTools() {
    s.tools["list_servers"] = Tool{
        Name:        "list_servers",
        Description: "List all registered servers in Narad infrastructure. Returns server name, IP, OS, status, CPU cores, RAM, and health.",
        InputSchema: json.RawMessage(`{
            "type": "object",
            "properties": {
                "status": {"type": "string", "enum": ["online", "offline", "degraded"]},
                "environment": {"type": "string"}
            }
        }`),
        Handler: func(args map[string]interface{}) (string, error) {
            params := ""
            if v, ok := args["status"]; ok {
                params += "?status=" + v.(string)
            }
            data, err := s.client.Get("/api/v1/servers" + params)
            if err != nil {
                return "", err
            }
            return formatJSON(data), nil
        },
    }
    
    s.tools["restart_pm2_process"] = Tool{
        Name:        "restart_pm2_process",
        Description: "Restart a PM2 process on a specific server. ⚠️ MEDIUM RISK — will cause brief service interruption.",
        InputSchema: json.RawMessage(`{
            "type": "object",
            "properties": {
                "process_name": {"type": "string", "description": "PM2 process name"},
                "server_id": {"type": "string", "description": "Target server ID"}
            },
            "required": ["process_name", "server_id"]
        }`),
        Handler: func(args map[string]interface{}) (string, error) {
            name := args["process_name"].(string)
            sid := args["server_id"].(string)
            data, err := s.client.Post("/api/v2/pm2/processes/"+name+"/restart", map[string]string{"server_id": sid})
            if err != nil {
                return "", err
            }
            return fmt.Sprintf("PM2 process '%s' restart queued on server '%s'. Monitor via get_deployment_status.", name, sid), nil
        },
    }
}
```

### 6.4 NCC HTTP Client

```go
type NCCClient struct {
    baseURL    string
    token      string
    httpClient *http.Client
}

func NewNCCClient(baseURL, token string) *NCCClient {
    return &NCCClient{
        baseURL:    strings.TrimRight(baseURL, "/"),
        token:      token,
        httpClient: &http.Client{Timeout: 30 * time.Second},
    }
}

func (c *NCCClient) Get(path string) (interface{}, error) {
    req, _ := http.NewRequest("GET", c.baseURL+path, nil)
    req.Header.Set("Authorization", "Bearer "+c.token)
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := c.httpClient.Do(req)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    return result["data"], nil
}

func (c *NCCClient) Post(path string, body interface{}) (interface{}, error) {
    b, _ := json.Marshal(body)
    req, _ := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(b))
    req.Header.Set("Authorization", "Bearer "+c.token)
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := c.httpClient.Do(req)
    if err != nil { return nil, err }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    return result["data"], nil
}
```

### 6.5 MCP Client Configuration (for AI assistants)

```json
// .opencode/mcp.json or claude_desktop_config.json or .cursor/mcp.json
{
  "mcpServers": {
    "narad": {
      "command": "narad-mcp",
      "args": [],
      "env": {
        "NARAD_NCC_URL": "https://ncc.algoiq.com:8080",
        "NARAD_NCC_TOKEN": "nar_sk_live_xxxx"
      }
    }
  }
}
```

---

## 7. IMPLEMENTATION PLAN (5 Days)

| Day | Task | Deliverables |
|---|---|---|
| **1** | Core MCP server: stdio transport, tool/resource/prompt registration, JSON-RPC handler, NCC HTTP client | Working `narad-mcp` binary that responds to `initialize`, `tools/list` |
| **2** | Tools: servers, PM2, tunnels, deployments (15 tools) | Full CRUD on core infrastructure |
| **3** | Tools: AI, insights, query, automation, marketplace (15 tools) | AI copilot + insights + marketplace |
| **4** | Resources + Prompts: 16 resources, 11 prompts | Data access + guided workflows |
| **5** | Testing + Documentation | MCP test suite, README, configuration examples |

---

## 8. EXAMPLE INTERACTIONS

### Example 1: Diagnose a slow server

```
User (in OpenCode): Why is Server-4 slow?

AI calls: list_servers(status="degraded") → finds Server-4
AI calls: get_server_health("server-4") → CPU 92%
AI calls: get_server_metrics("server-4", minutes=60) → spike at 14:32
AI calls: list_deployments(server_id="server-4") → v2.3.7 at 14:30
AI calls: list_pm2_processes(server_id="server-4") → order-matcher 6.2GB RAM

AI response:
"Server-4 CPU is at 92%, spiking at 14:32. This correlates with deployment 
v2.3.7 of 'order-matcher' at 14:30. The order-matcher PM2 process is using 
6.2 GB RAM (normally 2-3 GB).

Recommendations:
1. Rollback order-matcher to v2.3.6 
2. Investigate memory profile diff between versions
3. Add CPU auto-rollback rule

Would you like me to queue the rollback?"
```

### Example 2: Deploy an application

```
User: Deploy v2.4.0 of payment-api to web-prod-01 using blue-green

AI calls: get_server("web-prod-01") → checks resources
AI calls: get_dependency_graph("payment-api") → checks deps OK
AI calls: deploy_application("payment-api", "2.4.0", "web-prod-01", "blue_green")
         → returns deployment_id

AI calls: get_deployment_status(deployment_id) → building... deploying... running

AI response:
"✅ payment-api v2.4.0 deployed to web-prod-01 using blue-green strategy.
   Build: ✓ | Deploy: ✓ | Health Check: ✓ (200 OK, 23ms)
   Previous version v2.3.9 is still running on standby. 
   Run rollback_deployment to revert if needed."
```

### Example 3: Infrastructure audit

```
User: Audit security posture

AI calls: list_servers() → 4 servers
AI calls: narad://certificates/expiring → 2 certs expiring within 30 days
AI calls: list_automation_rules() → 5 of 7 enabled
AI calls: get_ai_insights() → 2 critical, 3 warnings

AI response:
"🔒 Security Audit — 4 servers analyzed

CRITICAL (2):
• SSL cert api.algoiq.com expires in 3 days — auto-renewal rule DISABLED
• Agent on AIQ-6 connected via plaintext (mTLS not configured)

WARNINGS (3):
• JWT secret using default value (changeme-in-production)
• 2 users have failed login >5 times in 24h
• No rate limiting on v2 API routes

RECOMMENDATIONS:
1. Enable SSL auto-renewal automation rule
2. Configure mTLS on AIQ-6 agent
3. Rotate JWT secret"
```

---

## 9. SECURITY CONSIDERATIONS

| Risk | Mitigation |
|---|---|
| MCP server has full API access | Token-scoped to user's RBAC role. Read-only tokens for viewers. |
| Destructive actions via AI | High-risk tools (restart, delete, deploy) are flagged ⚠️. AI should confirm before calling. |
| Token in env var | Standard MCP pattern. Could also read from `narad login` session file. |
| stdio transport local only | MCP stdio runs on same machine as AI assistant. No network exposure. |

---

## 10. TOOL INVENTORY SUMMARY

| Category | Tools | Resources | Prompts |
|---|---|---|---|
| Servers | 5 | 2 | 2 |
| PM2 | 6 | 1 | - |
| Tunnels | 5 | 2 | 1 |
| Deployments | 4 | 1 | 1 |
| AI & Insights | 5 | 1 | 1 |
| Infrastructure Query | 4 | 4 | 2 |
| Automation & Workflow | 3 | 1 | 1 |
| Marketplace | 2 | 1 | - |
| Security | - | 1 | 1 |
| Health | - | 1 | 1 |
| Graph | - | 1 | - |
| **TOTAL** | **34** | **16** | **11** |

---

*Document Version: v1.0.0*
*Status: Ready for Implementation — 5-day build plan*
*Compatible: OpenCode, Claude Code, Antigravity, Codex, Cursor, Windsurf, Continue*
