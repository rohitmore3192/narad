package mcp

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id"`
	Result  interface{}   `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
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
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

type MCPServer struct {
	name      string
	version   string
	tools     map[string]Tool
	resources map[string]Resource
	prompts   map[string]Prompt
	client    *NCCClient
}

func New(nccURL, nccToken string) *MCPServer {
	s := &MCPServer{
		name:      "narad",
		version:   "1.0.0",
		client:    NewNCCClient(nccURL, nccToken),
		tools:     make(map[string]Tool),
		resources: make(map[string]Resource),
		prompts:   make(map[string]Prompt),
	}
	s.registerTools()
	s.registerResources()
	s.registerPrompts()
	return s
}

func (s *MCPServer) Run() {
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	for {
		var req JSONRPCRequest
		if err := decoder.Decode(&req); err != nil {
			if err == io.EOF { break }
			continue
		}
		resp := s.handleRequest(req)
		if resp.ID != nil {
			encoder.Encode(resp)
		}
	}
}

func (s *MCPServer) handleRequest(req JSONRPCRequest) JSONRPCResponse {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "notifications/initialized":
		return JSONRPCResponse{}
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
		return JSONRPCResponse{ID: req.ID, Error: &JSONRPCError{Code: -32601, Message: "Method not found: " + req.Method}}
	}
}

func (s *MCPServer) handleInitialize(req JSONRPCRequest) JSONRPCResponse {
	return JSONRPCResponse{
		ID: req.ID,
		Result: map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"serverInfo": map[string]string{
				"name":    s.name,
				"version": s.version,
			},
			"capabilities": map[string]interface{}{
				"tools":     map[string]bool{},
				"resources": map[string]bool{"subscribe": false},
				"prompts":   map[string]bool{},
			},
		},
	}
}

func (s *MCPServer) handleToolsList(req JSONRPCRequest) JSONRPCResponse {
	tools := make([]Tool, 0, len(s.tools))
	for _, t := range s.tools {
		tools = append(tools, t)
	}
	return JSONRPCResponse{ID: req.ID, Result: map[string]interface{}{"tools": tools}}
}

func (s *MCPServer) handleToolCall(req JSONRPCRequest) JSONRPCResponse {
	var params struct {
		Name      string                 `json:"name"`
		Arguments map[string]interface{} `json:"arguments"`
	}
	json.Unmarshal(req.Params, &params)

	tool, ok := s.tools[params.Name]
	if !ok {
		return JSONRPCResponse{ID: req.ID, Error: &JSONRPCError{Code: -32602, Message: "Tool not found: " + params.Name}}
	}

	result, err := tool.Handler(params.Arguments)
	if err != nil {
		return JSONRPCResponse{
			ID: req.ID,
			Result: map[string]interface{}{
				"content": []map[string]string{{"type": "text", "text": fmt.Sprintf("Error: %v", err)}},
				"isError": true,
			},
		}
	}

	return JSONRPCResponse{
		ID: req.ID,
		Result: map[string]interface{}{
			"content": []map[string]string{{"type": "text", "text": result}},
		},
	}
}

func (s *MCPServer) handleResourcesList(req JSONRPCRequest) JSONRPCResponse {
	resources := make([]map[string]string, 0, len(s.resources))
	for _, r := range s.resources {
		resources = append(resources, map[string]string{"uri": r.URI, "name": r.Name, "description": r.Description, "mimeType": r.MimeType})
	}
	return JSONRPCResponse{ID: req.ID, Result: map[string]interface{}{"resources": resources}}
}

func (s *MCPServer) handleResourceRead(req JSONRPCRequest) JSONRPCResponse {
	var params struct{ URI string `json:"uri"` }
	json.Unmarshal(req.Params, &params)

	for _, r := range s.resources {
		if r.URI == params.URI {
			data, err := r.Handler(params.URI)
			if err != nil {
				return JSONRPCResponse{ID: req.ID, Error: &JSONRPCError{Code: -32000, Message: err.Error()}}
			}
			return JSONRPCResponse{ID: req.ID, Result: map[string]interface{}{
				"contents": []map[string]string{{"uri": params.URI, "mimeType": r.MimeType, "text": data}},
			}}
		}
	}
	return JSONRPCResponse{ID: req.ID, Error: &JSONRPCError{Code: -32602, Message: "Resource not found: " + params.URI}}
}

func (s *MCPServer) handlePromptsList(req JSONRPCRequest) JSONRPCResponse {
	prompts := make([]Prompt, 0, len(s.prompts))
	for _, p := range s.prompts {
		prompts = append(prompts, p)
	}
	return JSONRPCResponse{ID: req.ID, Result: map[string]interface{}{"prompts": prompts}}
}

func (s *MCPServer) handlePromptGet(req JSONRPCRequest) JSONRPCResponse {
	var params struct{ Name string `json:"name"` }
	json.Unmarshal(req.Params, &params)
	_ = params
	return JSONRPCResponse{ID: req.ID, Result: map[string]interface{}{
		"messages": []map[string]interface{}{
			{"role": "user", "content": map[string]string{"type": "text", "text": "Prompt template for: " + params.Name}},
		},
	}}
}
