package aiops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// ─── LLM Router ──────────────────────────────────

type LLMProvider string

const (
	ProviderDeepSeek LLMProvider = "deepseek"
	ProviderOpenAI   LLMProvider = "openai"
	ProviderClaude   LLMProvider = "claude"
	ProviderLocal    LLMProvider = "local"
)

type LLMRouter struct {
	providers       map[LLMProvider]LLMClient
	defaultProvider LLMProvider
	routingRules    []RoutingRule
	mu              sync.RWMutex
}

type LLMClient interface {
	Query(ctx context.Context, prompt string, opts QueryOpts) (string, error)
	Name() LLMProvider
}

type QueryOpts struct {
	MaxTokens    int     `json:"max_tokens"`
	Temperature  float64 `json:"temperature"`
	SystemPrompt string  `json:"system_prompt"`
	Priority     string  `json:"priority"`
}

type RoutingRule struct {
	TaskType string      `json:"task_type"`
	Provider LLMProvider `json:"provider"`
	Priority int         `json:"priority"`
}

// ─── Standard chat completion request/response ────

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	Stream      bool          `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

type chatError struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

var httpClient = &http.Client{Timeout: 60 * time.Second}

func callLLM(endpoint, apiKey, model, systemPrompt, prompt string, maxTokens int, temp float64) (string, error) {
	req := chatRequest{
		Model: model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: prompt},
		},
		MaxTokens:   maxTokens,
		Temperature: temp,
		Stream:      false,
	}

	body, _ := json.Marshal(req)
	httpReq, _ := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("llm request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		var chatErr chatError
		json.Unmarshal(respBody, &chatErr)
		return "", fmt.Errorf("llm error %d: %s", resp.StatusCode, chatErr.Error.Message)
	}

	var chatRes chatResponse
	if err := json.Unmarshal(respBody, &chatRes); err != nil {
		return "", fmt.Errorf("failed to parse llm response: %w", err)
	}
	if len(chatRes.Choices) == 0 {
		return "", fmt.Errorf("no response from llm")
	}
	return chatRes.Choices[0].Message.Content, nil
}

func NewLLMRouter(defaultProvider LLMProvider) *LLMRouter {
	r := &LLMRouter{
		providers:       make(map[LLMProvider]LLMClient),
		defaultProvider: defaultProvider,
		routingRules: []RoutingRule{
			{TaskType: "rca", Provider: ProviderDeepSeek, Priority: 1},
			{TaskType: "optimization", Provider: ProviderDeepSeek, Priority: 1},
			{TaskType: "infrastructure", Provider: ProviderDeepSeek, Priority: 1},
			{TaskType: "documentation", Provider: ProviderOpenAI, Priority: 2},
			{TaskType: "knowledge", Provider: ProviderOpenAI, Priority: 2},
			{TaskType: "executive_summary", Provider: ProviderOpenAI, Priority: 2},
			{TaskType: "architecture_review", Provider: ProviderClaude, Priority: 3},
			{TaskType: "design_validation", Provider: ProviderClaude, Priority: 3},
			{TaskType: "sensitive_data", Provider: ProviderLocal, Priority: 4},
			{TaskType: "offline", Provider: ProviderLocal, Priority: 4},
			{TaskType: "edge_ai", Provider: ProviderLocal, Priority: 4},
		},
	}
	r.Register(&LocalLLM{name: ProviderLocal})
	return r
}

func (r *LLMRouter) Register(client LLMClient) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[client.Name()] = client
	log.Info().Str("provider", string(client.Name())).Msg("LLM provider registered")
}

func (r *LLMRouter) Route(taskType string) LLMProvider {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, rule := range r.routingRules {
		if rule.TaskType == taskType {
			if _, ok := r.providers[rule.Provider]; ok {
				return rule.Provider
			}
		}
	}
	return r.defaultProvider
}

func (r *LLMRouter) Query(ctx context.Context, taskType, prompt string, opts QueryOpts) (string, error) {
	provider := r.Route(taskType)
	r.mu.RLock()
	client, ok := r.providers[provider]
	r.mu.RUnlock()
	if !ok {
		client, ok = r.providers[r.defaultProvider]
		if !ok {
			return r.localFallback(prompt, opts)
		}
	}
	return client.Query(ctx, prompt, opts)
}

func (r *LLMRouter) localFallback(prompt string, opts QueryOpts) (string, error) {
	log.Warn().Msg("no LLM provider available, using rule-based fallback")
	return fmt.Sprintf("[Narad AI — Rule-Based Mode]\n\nAnalysis based on platform state. To enable full AI capabilities, configure an LLM provider (DeepSeek V4 Pro, OpenAI, or Claude).\n\nQuery: %s", truncate(prompt, 200)), nil
}

// ─── Local LLM (Rule-Based Fallback) ─────────────

type LocalLLM struct{ name LLMProvider }

func (l *LocalLLM) Query(_ context.Context, prompt string, _ QueryOpts) (string, error) {
	return fmt.Sprintf("[Narad Local AI]\n\nProcessing query with local intelligence engine.\n\n%s", prompt), nil
}
func (l *LocalLLM) Name() LLMProvider { return l.name }

// ─── DeepSeek Client (Real API) ──────────────────

type DeepSeekClient struct {
	name     LLMProvider
	endpoint string
	apiKey   string
	model    string
}

func NewDeepSeekClient(endpoint, apiKey string) *DeepSeekClient {
	return &DeepSeekClient{
		name:     ProviderDeepSeek,
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    "deepseek-chat",
	}
}

func (d *DeepSeekClient) Query(_ context.Context, prompt string, opts QueryOpts) (string, error) {
	sysPrompt := opts.SystemPrompt
	if sysPrompt == "" {
		sysPrompt = "You are Narad AI, an enterprise infrastructure AI assistant. Provide concise, accurate analysis of infrastructure, servers, networks, and security. Format responses in Markdown."
	}
	maxTokens := opts.MaxTokens
	if maxTokens == 0 {
		maxTokens = 2048
	}
	temp := opts.Temperature
	if temp == 0 {
		temp = 0.7
	}

	log.Info().Str("provider", "deepseek").Str("model", d.model).Int("tokens", maxTokens).Msg("LLM query")
	return callLLM(d.endpoint, d.apiKey, d.model, sysPrompt, prompt, maxTokens, temp)
}
func (d *DeepSeekClient) Name() LLMProvider { return d.name }

// ─── OpenAI Client (Real API) ────────────────────

type OpenAIClient struct {
	name     LLMProvider
	endpoint string
	apiKey   string
	model    string
}

func NewOpenAIClient(endpoint, apiKey string) *OpenAIClient {
	return &OpenAIClient{
		name:     ProviderOpenAI,
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    "gpt-4o-mini",
	}
}

func (o *OpenAIClient) Query(_ context.Context, prompt string, opts QueryOpts) (string, error) {
	sysPrompt := opts.SystemPrompt
	if sysPrompt == "" {
		sysPrompt = "You are Narad AI, an enterprise documentation and knowledge assistant."
	}
	maxTokens := opts.MaxTokens
	if maxTokens == 0 {
		maxTokens = 2048
	}
	temp := opts.Temperature
	if temp == 0 {
		temp = 0.7
	}
	log.Info().Str("provider", "openai").Str("model", o.model).Msg("LLM query")
	return callLLM(o.endpoint, o.apiKey, o.model, sysPrompt, prompt, maxTokens, temp)
}
func (o *OpenAIClient) Name() LLMProvider { return o.name }

// ─── Claude Client (Real API) ────────────────────

type ClaudeClient struct {
	name     LLMProvider
	endpoint string
	apiKey   string
	model    string
}

func NewClaudeClient(endpoint, apiKey string) *ClaudeClient {
	return &ClaudeClient{
		name:     ProviderClaude,
		endpoint: endpoint,
		apiKey:   apiKey,
		model:    "claude-3-haiku-20240307",
	}
}

func (c *ClaudeClient) Query(_ context.Context, prompt string, opts QueryOpts) (string, error) {
	sysPrompt := opts.SystemPrompt
	if sysPrompt == "" {
		sysPrompt = "You are Narad AI, an enterprise architecture review and design validation assistant."
	}
	maxTokens := opts.MaxTokens
	if maxTokens == 0 {
		maxTokens = 2048
	}
	temp := opts.Temperature
	if temp == 0 {
		temp = 0.7
	}
	log.Info().Str("provider", "claude").Str("model", c.model).Msg("LLM query")
	return callLLM(c.endpoint, c.apiKey, c.model, sysPrompt, prompt, maxTokens, temp)
}
func (c *ClaudeClient) Name() LLMProvider { return c.name }

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
