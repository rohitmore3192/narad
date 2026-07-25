package server

import (
	"encoding/json"
	"net/http"
	"strings"
)

type APIDoc struct {
	OpenAPI string        `json:"openapi"`
	Info    APIInfo       `json:"info"`
	Paths   map[string]map[string]APIPath `json:"paths"`
}

type APIInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

type APIPath struct {
	Summary     string              `json:"summary"`
	OperationID string              `json:"operationId"`
	Tags        []string            `json:"tags"`
	Parameters  []APIParam          `json:"parameters,omitempty"`
	Responses   map[string]APIResp  `json:"responses"`
}

type APIParam struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Required    bool   `json:"required"`
	Schema      map[string]string `json:"schema"`
}

type APIResp struct {
	Description string `json:"description"`
}

func OpenAPISpec(w http.ResponseWriter, r *http.Request) {
	spec := APIDoc{
		OpenAPI: "3.1.0",
		Info: APIInfo{
			Title: "Narad Enterprise Connectivity Platform",
			Version: "1.0.0",
			Description: "Universal Enterprise Connectivity & Autonomous Operations Platform API",
		},
		Paths: make(map[string]map[string]APIPath),
	}

	spec.Paths["/api/v1/health"] = map[string]APIPath{
		"get": {Summary: "Health check", OperationID: "healthCheck", Tags: []string{"System"}, Responses: map[string]APIResp{"200": {Description: "Healthy"}}},
	}
	spec.Paths["/api/v1/auth/login"] = map[string]APIPath{
		"post": {Summary: "User login", OperationID: "login", Tags: []string{"Auth"}, Responses: map[string]APIResp{"200": {Description: "JWT token"}, "401": {Description: "Invalid credentials"}}},
	}
	spec.Paths["/api/v1/auth/register"] = map[string]APIPath{
		"post": {Summary: "User registration", OperationID: "register", Tags: []string{"Auth"}, Responses: map[string]APIResp{"201": {Description: "User created"}}},
	}
	spec.Paths["/api/v1/servers"] = map[string]APIPath{
		"get": {Summary: "List servers", OperationID: "listServers", Tags: []string{"Servers"}, Parameters: []APIParam{
			{Name: "page", In: "query", Schema: map[string]string{"type": "integer"}},
			{Name: "page_size", In: "query", Schema: map[string]string{"type": "integer"}},
			{Name: "environment", In: "query", Schema: map[string]string{"type": "string"}},
			{Name: "status", In: "query", Schema: map[string]string{"type": "string"}},
		}, Responses: map[string]APIResp{"200": {Description: "Server list"}}},
		"post": {Summary: "Create server", OperationID: "createServer", Tags: []string{"Servers"}, Responses: map[string]APIResp{"201": {Description: "Server created"}}},
	}
	spec.Paths["/api/v1/servers/{id}"] = map[string]APIPath{
		"get": {Summary: "Get server", OperationID: "getServer", Tags: []string{"Servers"}, Responses: map[string]APIResp{"200": {Description: "Server details"}}},
		"put": {Summary: "Update server", OperationID: "updateServer", Tags: []string{"Servers"}, Responses: map[string]APIResp{"200": {Description: "Server updated"}}},
		"delete": {Summary: "Delete server", OperationID: "deleteServer", Tags: []string{"Servers"}, Responses: map[string]APIResp{"204": {Description: "Deleted"}}},
	}
	spec.Paths["/api/v1/connections"] = map[string]APIPath{
		"get": {Summary: "List connections", OperationID: "listConnections", Tags: []string{"Connections"}, Responses: map[string]APIResp{"200": {Description: "Connection list"}}},
		"post": {Summary: "Create connection", OperationID: "createConnection", Tags: []string{"Connections"}, Responses: map[string]APIResp{"201": {Description: "Connection created"}}},
	}
	spec.Paths["/api/v1/alerts"] = map[string]APIPath{
		"get": {Summary: "List alerts", OperationID: "listAlerts", Tags: []string{"Alerts"}, Responses: map[string]APIResp{"200": {Description: "Alert list"}}},
	}
	spec.Paths["/api/v1/services"] = map[string]APIPath{
		"get": {Summary: "List services", OperationID: "listServices", Tags: []string{"Services"}, Responses: map[string]APIResp{"200": {Description: "Service list"}}},
		"post": {Summary: "Create service", OperationID: "createService", Tags: []string{"Services"}, Responses: map[string]APIResp{"201": {Description: "Service created"}}},
	}
	spec.Paths["/api/v1/organizations"] = map[string]APIPath{
		"get": {Summary: "List organizations", OperationID: "listOrgs", Tags: []string{"Organizations"}, Responses: map[string]APIResp{"200": {Description: "Organization list"}}},
	}
	spec.Paths["/api/v1/tunnels"] = map[string]APIPath{
		"get": {Summary: "List tunnels", OperationID: "listTunnels", Tags: []string{"Tunnels"}, Responses: map[string]APIResp{"200": {Description: "Tunnel list"}}},
		"post": {Summary: "Create tunnel", OperationID: "createTunnel", Tags: []string{"Tunnels"}, Responses: map[string]APIResp{"201": {Description: "Tunnel created"}}},
	}
	spec.Paths["/api/v1/ai/summary"] = map[string]APIPath{
		"get": {Summary: "AI executive summary", OperationID: "aiSummary", Tags: []string{"AI"}, Responses: map[string]APIResp{"200": {Description: "AI summary"}}},
	}
	spec.Paths["/api/v1/operations/bod"] = map[string]APIPath{
		"get": {Summary: "BOD checklist", OperationID: "bodChecklist", Tags: []string{"Operations"}, Responses: map[string]APIResp{"200": {Description: "Checklist results"}}},
	}
	spec.Paths["/api/v1/discovery/resolve/{name}"] = map[string]APIPath{
		"get": {Summary: "Resolve service", OperationID: "resolveService", Tags: []string{"Discovery"}, Responses: map[string]APIResp{"200": {Description: "Service resolved"}}},
	}
	spec.Paths["/api/v1/incidents"] = map[string]APIPath{
		"get": {Summary: "List incidents", OperationID: "listIncidents", Tags: []string{"RCA"}, Responses: map[string]APIResp{"200": {Description: "Incident list"}}},
		"post": {Summary: "Create incident", OperationID: "createIncident", Tags: []string{"RCA"}, Responses: map[string]APIResp{"201": {Description: "Incident created"}}},
	}
	spec.Paths["/api/v1/logs/search"] = map[string]APIPath{
		"get": {Summary: "Search logs", OperationID: "searchLogs", Tags: []string{"Logging"}, Responses: map[string]APIResp{"200": {Description: "Log results"}}},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(spec)
}

var _ = strings.TrimSpace
