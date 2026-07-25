package aiops

import (
	"testing"
)

func TestLLMRouter_New(t *testing.T) {
	router := NewLLMRouter(ProviderLocal)
	if router == nil {
		t.Fatal("router should not be nil")
	}
	if router.defaultProvider != ProviderLocal {
		t.Error("default provider should be local")
	}

	provider := router.Route("rca")
	if provider != ProviderLocal {
		t.Errorf("expected local fallback, got %s", provider)
	}
}

func TestLLMRouter_Register(t *testing.T) {
	router := NewLLMRouter(ProviderLocal)
	local := &LocalLLM{name: ProviderLocal}
	router.Register(local)

	provider := router.Route("infrastructure")
	if provider != ProviderLocal {
		t.Errorf("expected local, got %s", provider)
	}
}

func TestLLMRouter_Route(t *testing.T) {
	router := NewLLMRouter(ProviderLocal)
	local := &LocalLLM{name: ProviderLocal}
	router.Register(local)

	tests := []struct {
		taskType string
		expected LLMProvider
	}{
		{"rca", ProviderLocal},
		{"optimization", ProviderLocal},
		{"documentation", ProviderLocal},
		{"unknown_task", ProviderLocal},
	}

	for _, tt := range tests {
		t.Run(tt.taskType, func(t *testing.T) {
			got := router.Route(tt.taskType)
			if got != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}

func TestLocalLLM_Query(t *testing.T) {
	llm := &LocalLLM{name: ProviderLocal}
	resp, err := llm.Query(nil, "test query", QueryOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if resp == "" {
		t.Error("response should not be empty")
	}
}

func TestLLMProvider_Names(t *testing.T) {
	names := map[LLMProvider]bool{
		ProviderDeepSeek: true, ProviderOpenAI: true,
		ProviderClaude: true, ProviderLocal: true,
	}
	if len(names) != 4 {
		t.Error("should have 4 providers")
	}
}

func TestTruncate(t *testing.T) {
	if s := truncate("hello", 10); s != "hello" {
		t.Errorf("expected 'hello', got '%s'", s)
	}
	if s := truncate("hello world", 5); s != "hello..." {
		t.Errorf("expected 'hello...', got '%s'", s)
	}
}
