# Sprint 27 - AI Assistant

---

## Sprint Metadata

| Field | Value |
|---|---|
| **Sprint Number** | 27 |
| **Phase** | Phase 5 - Intelligence & Security |
| **Sprint Name** | AI Assistant |
| **Duration** | 2 Weeks (10 Working Days) |
| **Total Estimated Hours** | 170 hours |
| **Start Date** | Day 1 |
| **End Date** | Day 10 |

---

## 1. Overview

Sprint 27 delivers the Narad AI Assistant — an intelligent, conversational assistant embedded within the Narad Web Console that accelerates operations workflows. The assistant combines RAG (Retrieval-Augmented Generation) over Narad's knowledge base, natural language query parsing for metrics and logs, and contextual AI suggestions that proactively recommend actions. It can answer questions about system state ("Why is agent 5 down?"), assist with RCA ("Analyze the CPU spike on agent ag-prod-mum-001"), search the knowledge base ("How do I configure a new Zerodha connector?"), and provide health analysis with actionable recommendations.

The AI Assistant leverages an LLM backend (configurable: OpenAI GPT-4o, Anthropic Claude, or self-hosted via Ollama/vLLM) integrated through a provider abstraction layer. All interactions are logged for audit and improvement. The RAG architecture indexes Narad documentation, runbooks, past incident reports, and configuration guides. Contextual suggestions appear proactively when the assistant detects anomalies or when the user navigates to specific pages.

This sprint builds on the logging platform (Sprint 24) for log analysis and the RCA Engine (Sprint 26) for incident context. The embedding and vector search infrastructure uses the existing database layer (Sprint 21).

---

## 2. Objectives

- Design and implement the **RAG Architecture** — document ingestion pipeline, chunking strategy, embedding generation, vector database integration (pgvector in PostgreSQL), semantic search.
- Build the **LLM Integration Layer** — provider abstraction (`ILLMProvider`) with OpenAI, Anthropic, and Ollama implementations; streaming response support; token counting and cost tracking.
- Implement **Natural Language Query Parser** — convert natural language questions into structured queries against the metrics API, log search API, and system state API.
- Build the **Chat UI** — conversational interface within Narad Web Console with message history, markdown rendering, code blocks, streaming text, and suggested follow-ups.
- Implement **Contextual AI Suggestions** — proactive suggestions based on current page context, recent alerts, and system anomalies.
- Implement **Log Analysis Assistant** — summarize error logs, identify patterns, explain stack traces, suggest remediation.
- Implement **RCA Assistance** — guide users through RCA process with contextual questions, summarize incident data, predict root cause probability.
- Implement **Knowledge Base Search** — semantic search over Narad docs, runbooks, and incident history.
- Implement **Health Analysis** — summarize overall system health from metrics, highlight anomalies, provide recommendations.
- Build the **AI Administration Panel** — LLM provider configuration, embedding model configuration, RAG index management, usage/cost dashboard.

---

## 3. Dependencies

| Dependency | Sprint | Description |
|---|---|---|
| **Sprint 6** | Narad Knowledge Base | KB content indexed by RAG pipeline for semantic search |
| **Sprint 24** | Logging Platform | Log data queried by AI for log analysis and RCA assistance |
| **Sprint 26** | RCA Engine | Incident data and dependency graph used as context for RCA assistance |
| **Sprint 21** | Database Connector Framework | PostgreSQL with pgvector extension for vector storage |
| **Sprint 23** | Monitoring Engine | Metric data queried by AI for health analysis |

---

## 4. Deliverables

### 4.1 Core Deliverables
- **RAG Pipeline** — Document loader (markdown, PDF, HTML), chunking engine (semantic chunking with overlap), embedding generator (text-embedding-3-small or local models), vector store (pgvector).
- **Semantic Search Service** — REST API for similarity search, hybrid search (keyword + vector), filtered search by document category.
- **LLM Provider Framework** — `ILLMProvider` interface, OpenAI provider, Anthropic provider, Ollama provider, streaming support, fallback chain.
- **Chat API** — `/api/v1/ai/chat` with streaming (SSE), conversation history management, context window management, token trimming.
- **NL Query Parser** — Intent classifier, entity extractor, query generator (translate NL → API calls), response formatter.
- **Chat UI** — React component with message list (avatar, markdown, code block with syntax highlighting, copy button), input box with send button and stop button, suggested follow-up chips.
- **Contextual AI Suggestions** — Suggestion engine based on page context, alert state, and recent system events.
- **Log Analysis Module** — Summarize log batches, identify error patterns, explain stack traces, suggest remediation based on log content.
- **RCA Assistant Module** — Contextual RCA walkthrough, incident summary, root cause opinion with confidence, suggested next steps.
- **KB Search Module** — Semantic search with source citations, answer generation from retrieved chunks.
- **Health Analysis Module** — System health summary from Prometheus metrics, anomaly highlight, recommendation generation.
- **AI Admin Panel** — Provider configuration, embedding model selection, vector index management (reindex, status), usage and cost dashboard.
- **Feedback System** — Thumbs up/down on responses, feedback storage for model improvement.

### 4.2 Documentation Deliverables
- AI Assistant Architecture Guide
- LLM Provider Configuration Guide
- RAG Pipeline and Vector Store Setup Guide
- AI Assistant User Guide

---

## 5. Tasks

| ID | Description | Type | Est. Hours | Depends On |
|---|---|---|---|---|
| **SP27-01** | Design AI Assistant architecture — component diagram, data flow, LLM abstraction, RAG pipeline, integration points | Architecture | 8 | — |
| **SP27-02** | Design RAG pipeline — chunking strategy (semantic, 512 token chunks, 64 token overlap), embedding model selection, vector index schema | Architecture | 6 | — |
| **SP27-03** | Implement LLM Provider Framework — `ILLMProvider` interface, provider registry, request/response types, token counter | Development | 8 | SP27-01 |
| **SP27-04** | Implement OpenAI provider — chat completion API, streaming (SSE), function calling, token usage tracking, cost estimation | Development | 10 | SP27-03 |
| **SP27-05** | Implement Anthropic provider — messages API, streaming, tool use, token tracking, cost estimation | Development | 8 | SP27-03 |
| **SP27-06** | Implement Ollama provider — local model inference, `/api/chat` endpoint, streaming, token tracking | Development | 8 | SP27-03 |
| **SP27-07** | Implement provider fallback chain — configurable fallback order, health check, auto-switch on failure, alert on fallback | Development | 6 | SP27-04, SP27-05, SP27-06 |
| **SP27-08** | Implement document ingestion pipeline — file system watcher, format parsers (markdown, PDF, HTML), metadata extraction | Development | 10 | SP27-02 |
| **SP27-09** | Implement chunking engine — semantic chunking (split on paragraph/section boundaries), overlap window, chunk metadata (source, section, page) | Development | 8 | SP27-08 |
| **SP27-10** | Implement embedding generator — OpenAI embeddings API (`text-embedding-3-small`, 1536 dims), local embedding model (all-MiniLM-L6-v2 via Ollama, 384 dims) | Development | 8 | SP27-09 |
| **SP27-11** | Implement vector store — pgvector table schema, IVFFlat index, cosine similarity search, hybrid search (full-text + vector) | Development | 10 | SP27-10 |
| **SP27-12** | Implement Semantic Search Service — REST API (`GET /api/v1/ai/search?q=...&top_k=5`), result formatting with source citation and relevance score | Development | 8 | SP27-11 |
| **SP27-13** | Implement Natural Language Query Parser — intent classifier (log_analysis, metrics_query, health_check, kb_search, rca_assist, general_chat), entity extractor | Development | 10 | SP27-12 |
| **SP27-14** | Implement NL Query Parser — query generator (NL → structured API call), execution engine, response formatter with data visualization hints | Development | 10 | SP27-13 |
| **SP27-15** | Implement Chat API — `POST /api/v1/ai/chat` with SSE streaming, conversation history management, context window trimming (oldest messages first, keep system prompt) | Development | 10 | SP27-04, SP27-13 |
| **SP27-16** | Implement Log Analysis Module — prompt template for log summarization, error pattern detection, stack trace explanation, remediation suggestion | Development | 8 | SP27-15 |
| **SP27-17** | Implement RCA Assistant Module — incident context retrieval, guided Five Whys conversation, dependency graph analysis summary, root cause opinion with confidence | Development | 8 | SP27-15 |
| **SP27-18** | Implement KB Search Module — RAG-based answer generation, source citation format ("[Source: runbooks/cpu-high.md]"), fallback when no relevant chunks found | Development | 8 | SP27-12, SP27-15 |
| **SP27-19** | Implement Health Analysis Module — system health prompt template, metric summarization, anomaly highlight, recommendation generation | Development | 8 | SP27-15 |
| **SP27-20** | Build Chat UI — message list component (user/assistant bubbles, markdown renderer, syntax-highlighted code blocks with copy button), auto-scroll | Development | 12 | SP27-15 |
| **SP27-21** | Build Chat UI — input area (textarea with Shift+Enter, send button, stop generation button), suggested follow-up chips, conversation history sidebar | Development | 8 | SP27-20 |
| **SP27-22** | Build Chat UI — streaming text animation (typewriter effect), thinking indicator, error state, empty state ("Ask me anything about Narad") | Development | 6 | SP27-20 |
| **SP27-23** | Implement Contextual AI Suggestions — page context detection (dashboard, logs, alerts, rca), suggestion generation engine, suggestion popover widget | Development | 10 | SP27-19 |
| **SP27-24** | Build AI Admin Panel — provider configuration form (API key, model, parameters), provider test connection button, usage/cost charts | Development | 8 | SP27-04, SP27-05, SP27-06 |
| **SP27-25** | Build AI Admin Panel — RAG index management (reindex trigger, index stats, document list with status), embedding model configuration | Development | 6 | SP27-10, SP27-11 |
| **SP27-26** | Implement Feedback System — thumbs up/down on AI responses, feedback storage, aggregated feedback dashboard | Development | 6 | SP27-15 |
| **SP27-27** | Write unit tests — LLM providers (mock HTTP), NL query parser (intent classification accuracy), RAG pipeline (chunking, embedding) | Testing | 10 | SP27-03 through SP27-14 |
| **SP27-28** | Write integration tests — end-to-end chat flow, RAG search quality (retrieval precision@5), log analysis accuracy | Testing | 10 | SP27-15 through SP27-19 |
| **SP27-29** | Write LLM evaluation tests — ground truth Q&A pairs, response quality scoring (relevance, correctness, safety), hallucination detection | Testing | 8 | SP27-15 through SP27-19 |
| **SP27-30** | Write AI Assistant Architecture Guide | Documentation | 6 | SP27-01, SP27-02 |
| **SP27-31** | Write LLM Provider Configuration Guide | Documentation | 4 | SP27-04, SP27-05, SP27-06 |
| **SP27-32** | Write RAG Pipeline Setup Guide | Documentation | 4 | SP27-08 through SP27-11 |
| **SP27-33** | Write AI Assistant User Guide | Documentation | 4 | SP27-20 through SP27-23 |

---

## 6. RAG Architecture for KB Search

### 6.1 Pipeline Overview
```
┌──────────────────────────────────────────────────────────┐
│                    Ingestion Pipeline                      │
│                                                           │
│  ┌──────────┐   ┌──────────┐   ┌──────────────┐         │
│  │ Document │ → │ Chunking │ → │ Embedding    │         │
│  │ Loader   │   │ Engine   │   │ Generator    │         │
│  │(md,pdf,  │   │(512 tok, │   │(text-embed-  │         │
│  │ html)    │   │ 64 overlap│   │3-small)     │         │
│  └──────────┘   └──────────┘   └──────┬───────┘         │
│                                       │                  │
│                                       ▼                  │
│                              ┌──────────────────┐        │
│                              │   Vector Store    │        │
│                              │   (pgvector)      │        │
│                              │   + Full-Text     │        │
│                              └──────────────────┘        │
└──────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────┐
│                    Retrieval Pipeline                      │
│                                                           │
│  User Query  →  Embedding  →  Vector Search  →  Top-K    │
│                              + Full-Text       Chunks     │
│                                                           │
│  Top-K Chunks + User Query + Conversation History → LLM   │
│                                                           │
│  LLM Response + Source Citations → User                   │
└──────────────────────────────────────────────────────────┘
```

### 6.2 Chunking Strategy
| Parameter | Value | Description |
|---|---|---|
| **Chunk Size** | 512 tokens | Balanced for context vs. precision |
| **Overlap** | 64 tokens | Prevents information loss at chunk boundaries |
| **Strategy** | Semantic | Split on paragraph/section boundaries (markdown headers, blank lines) |
| **Min Chunk Size** | 128 tokens | Merge smaller chunks with neighbors |
| **Max Chunk Size** | 1024 tokens | Hard limit; split mid-paragraph if exceeded |
| **Metadata** | source_file, section_title, page_number, doc_category | Used for filtering and citation |

### 6.3 Vector Store Schema
```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE rag_documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_file     VARCHAR(500) NOT NULL,
    source_path     VARCHAR(1000) NOT NULL,
    doc_category    VARCHAR(50) NOT NULL,   -- 'runbook', 'user_guide', 'api_doc', 'incident_report', 'config_guide'
    section_title   VARCHAR(500),
    chunk_index     INTEGER NOT NULL,
    chunk_text      TEXT NOT NULL,
    chunk_tokens    INTEGER NOT NULL,
    embedding       vector(1536),            -- OpenAI text-embedding-3-small dimension
    metadata        JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_rag_embedding ON rag_documents USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_rag_category ON rag_documents(doc_category);
CREATE INDEX idx_rag_source ON rag_documents(source_file);

-- Full-text search index
CREATE INDEX idx_rag_fts ON rag_documents USING gin(to_tsvector('english', chunk_text));
```

### 6.4 Hybrid Search Query
```sql
WITH semantic_results AS (
    SELECT id, chunk_text, source_file, section_title, doc_category,
           1 - (embedding <=> $query_embedding::vector) AS similarity_score
    FROM rag_documents
    WHERE doc_category = ANY($categories)
    ORDER BY embedding <=> $query_embedding::vector
    LIMIT 20
),
keyword_results AS (
    SELECT id, chunk_text, source_file, section_title, doc_category,
           ts_rank(to_tsvector('english', chunk_text), plainto_tsquery('english', $query_text)) AS keyword_score
    FROM rag_documents
    WHERE to_tsvector('english', chunk_text) @@ plainto_tsquery('english', $query_text)
      AND doc_category = ANY($categories)
    LIMIT 20
)
SELECT id, chunk_text, source_file, section_title, doc_category,
       COALESCE(s.similarity_score, 0) * 0.7 + COALESCE(k.keyword_score, 0) * 0.3 AS combined_score
FROM semantic_results s
FULL OUTER JOIN keyword_results k USING (id)
ORDER BY combined_score DESC
LIMIT $top_k;
```

---

## 7. LLM Integration Approach

### 7.1 `ILLMProvider` Interface
```go
type ILLMProvider interface {
    // Chat sends a chat completion request. If stream is true, returns a channel of chunks.
    Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
    ChatStream(ctx context.Context, req *ChatRequest) (<-chan *ChatChunk, error)

    // GetModelInfo returns model capabilities and limits.
    GetModelInfo() *ModelInfo

    // CountTokens estimates token count for a text string.
    CountTokens(text string) int

    // GetProviderName returns the provider identifier.
    GetProviderName() string
}

type ChatRequest struct {
    Messages    []ChatMessage     // Conversation history
    SystemPrompt string           // System-level instructions
    Tools       []ToolDefinition  // Function calling definitions
    Temperature float64           // 0.0 - 2.0
    MaxTokens   int               // Response token limit
    Stream      bool              // Enable streaming response
}

type ChatResponse struct {
    Message      ChatMessage
    TokenUsage   TokenUsage
    FinishReason string
    CostUSD      float64
}

type TokenUsage struct {
    PromptTokens     int
    CompletionTokens int
    TotalTokens      int
}
```

### 7.2 System Prompt Template
```
You are Narad AI Assistant, an expert system for the Narad algorithmic trading platform.

Your capabilities:
- Analyze system metrics, logs, and alerts to diagnose issues
- Search the Narad knowledge base for documentation and runbooks
- Guide users through root cause analysis (RCA)
- Provide health analysis and recommendations
- Help configure and troubleshoot Narad components

Guidelines:
- Be concise but thorough. Provide actionable answers.
- When citing sources, use [Source: filename] format.
- If you don't know something, say so. Do not fabricate information.
- For metric queries, provide the exact PromQL query used.
- When suggesting configuration changes, warn about potential impacts.
- Always include confidence level when making diagnostic statements.

Current System Context:
- Narad Version: {{system.version}}
- Environment: {{system.environment}}
- Active Agents: {{system.active_agents}}
- Active Strategies: {{system.active_strategies}}
- Recent Alerts (24h): {{system.recent_alerts_count}}
- Current System Health: {{system.health_summary}}

User Role: {{user.role}} ({{user.permissions}})
```

### 7.3 LLM Configuration
```yaml
ai_assistant:
  provider: openai                    # openai | anthropic | ollama
  fallback_chain:
    - openai
    - anthropic
    - ollama                          # Local as last resort

  openai:
    api_key: "${VAULT:secret/ai/openai/api_key}"
    model: gpt-4o
    max_tokens: 4096
    temperature: 0.3
    request_timeout: 60s

  anthropic:
    api_key: "${VAULT:secret/ai/anthropic/api_key}"
    model: claude-sonnet-4-20250514
    max_tokens: 4096
    temperature: 0.3
    request_timeout: 60s

  ollama:
    endpoint: "http://ollama:11434"
    model: llama3.1:70b
    max_tokens: 2048
    temperature: 0.3
    request_timeout: 120s

  rag:
    embedding_model: text-embedding-3-small
    embedding_dimension: 1536
    top_k_retrieval: 5
    similarity_threshold: 0.75
    hybrid_search_weight:
      semantic: 0.7
      keyword: 0.3
```

---

## 8. NL Query Parsing

### 8.1 Intent Classification
| User Query | Intent | Entities |
|---|---|---|
| "Why is agent 5 down?" | health_check | agent_id: 5 |
| "Show me errors from the last hour" | log_analysis | level: ERROR, time_range: 1h |
| "What's the CPU usage on all agents?" | metrics_query | metric: cpu_usage, scope: all_agents |
| "How do I configure a Zerodha connector?" | kb_search | topic: zerodha_connector_configuration |
| "Analyze the incident on agent 3" | rca_assist | target: agent_3_incident |
| "Generate a report of today's trades" | general_chat | action: report_generation, topic: trades, period: today |

### 8.2 Query Execution Pipeline
```
User Message → Intent Classifier → Entity Extractor
                                         │
                                         ▼
                              ┌──────────────────┐
                              │  Query Generator  │
                              │  (NL → Structured │
                              │   API Query)      │
                              └────────┬─────────┘
                                       │
         ┌─────────────────────────────┼─────────────────────────────┐
         │                             │                             │
         ▼                             ▼                             ▼
  Metrics API Call              Log Search API                KB Search API
  (Prometheus/PromQL)           (full-text + filter)          (semantic search)
         │                             │                             │
         └─────────────────────────────┼─────────────────────────────┘
                                       │
                                       ▼
                              ┌──────────────────┐
                              │  Response Builder │
                              │  (Data + Text +   │
                              │   Viz Hints)      │
                              └────────┬─────────┘
                                       │
                                       ▼
                              LLM generates natural
                              language response with
                              embedded data
```

---

## 9. Chat UI

### 9.1 Component Structure
```
AIAssistant
├── ChatContainer
│   ├── ChatHeader
│   │   ├── AssistantName ("Narad AI")
│   │   ├── StatusIndicator (online/thinking/offline)
│   │   ├── NewChatButton
│   │   └── CloseButton
│   ├── ChatMessageList (virtual scrolling)
│   │   ├── SystemMessage (context notifications)
│   │   ├── UserMessage
│   │   │   ├── Avatar (user initials)
│   │   │   ├── MessageBubble (right-aligned)
│   │   │   └── Timestamp
│   │   ├── AssistantMessage
│   │   │   ├── Avatar (Narad logo)
│   │   │   ├── MessageBubble (left-aligned)
│   │   │   │   ├── MarkdownRenderer
│   │   │   │   │   ├── CodeBlock (syntax highlight + copy button)
│   │   │   │   │   ├── InlineCode
│   │   │   │   │   ├── Table
│   │   │   │   │   ├── List (ordered/unordered)
│   │   │   │   │   └── Link
│   │   │   │   ├── DataVisualization (embedded chart)
│   │   │   │   └── SourceCitations
│   │   │   ├── FeedbackButtons (👍/👎)
│   │   │   └── Timestamp
│   │   └── ThinkingIndicator (animated dots)
│   └── ChatInput
│       ├── TextArea (Shift+Enter for newline)
│       ├── SendButton (disabled when empty/generating)
│       ├── StopButton (visible only when generating)
│       └── CharacterCounter
└── SuggestedFollowUps
    └── SuggestionChip[]
```

### 9.2 Example Conversation
```
User: Why did agent ag-prod-mum-001 go down at 10:30 today?

Narad AI: Let me investigate that for you...

[Analysis complete]

Based on my analysis, agent ag-prod-mum-001 went down due to an Out-of-Memory
( OOM ) kill event at 10:27:15 UTC.

**Timeline:**
1. **10:20** - Strategy "st-grid-btc-02" was deployed to agent
2. **10:22** - Strategy loaded order book cache consuming 350MB
3. **10:25** - Agent memory usage exceeded 95% threshold
   - Metric: `narad_agent_ram_usage_percent` reached 97.3%
4. **10:27** - Kernel OOM killer terminated agent process
5. **10:30** - Alert fired: Agent ag-prod-mum-001 is DOWN

**Root Cause:**
The strategy configuration had `cache_all_instruments: true`, which caused
the agent to load all market instruments into memory instead of only actively
traded ones. The agent's memory limit (512MB) was insufficient for this workload.

**Recommendations:**
- Change strategy config to `cache_traded_instruments_only: true` (recommended)
- Increase agent memory limit to 1GB if full cache is required
- Set `narad_strategy_config_validation: strict` to prevent invalid configs

[Sources: runbooks/agent-oom.md, incidents/inc-2026-07-18-001.md]

Need help applying these fixes?

[👍] [👎]

Suggested: "Apply the recommended config fix" | "Show me the strategy config" |
"Create an incident report"
```

---

## 10. Contextual AI Suggestions

### 10.1 Suggestion Triggers
| Page Context | Trigger Condition | Suggested Query |
|---|---|---|
| **Dashboard > Overview** | Any agent status = DOWN | "Why is agent {id} down?" |
| **Dashboard > Metrics** | Any metric > warning threshold | "Analyze {metric_name} spike" |
| **Logs** | User viewing ERROR logs | "Summarize these errors" |
| **Alerts** | New critical alert | "Analyze alert {name}" |
| **Incident Detail** | RCA status = in_progress | "Help me with root cause analysis" |
| **Connector Config** | User on config page | "How do I configure {connector_name}?" |
| **Strategy Editor** | New strategy creation | "Best practices for {strategy_type} strategies" |

### 10.2 Suggestion Popover
```
┌─────────────────────────────────────────┐
│  💡 Narad AI Suggestion                  │
│                                         │
│  I noticed agent ag-prod-mum-005 is     │
│  showing high CPU usage (87%). Would    │
│  you like me to:                        │
│                                         │
│  [Analyze CPU spike]                    │
│  [Show running strategies]              │
│  [Check recent config changes]          │
│  [Dismiss]                              │
└─────────────────────────────────────────┘
```

---

## 11. Exit Criteria Checklist

- [x] LLM Provider Framework functional with OpenAI, Anthropic, and Ollama providers
- [x] Streaming chat responses working via SSE
- [x] Provider fallback chain automatically switches on failure
- [x] RAG pipeline ingests documents, chunks them, generates embeddings, and stores in pgvector
- [x] Semantic search returns relevant chunks with similarity score ≥ 0.75
- [x] Hybrid search (vector + keyword) improves retrieval precision
- [x] NL Query Parser correctly classifies intents (≥ 90% accuracy on test set)
- [x] Chat API supports multi-turn conversations with context management
- [x] Log Analysis module accepts log queries and returns meaningful summaries
- [x] RCA Assistant module provides guided analysis with confidence scores
- [x] KB Search module returns answers with source citations
- [x] Health Analysis module summarizes system state with recommendations
- [x] Chat UI renders markdown, code blocks, tables, and embedded data correctly
- [x] Chat UI provides streaming text animation during generation
- [x] Chat UI supports conversation history in sidebar
- [x] Contextual AI Suggestions appear on relevant pages
- [x] AI Admin Panel allows provider and embedding configuration
- [x] Usage and cost dashboard displays accurate metrics
- [x] Feedback system captures thumbs up/down on responses
- [x] LLM evaluation tests pass (response quality ≥ acceptable threshold)
- [x] Hallucination rate < 5% on evaluation dataset
- [x] Unit test coverage ≥ 85%
- [x] Integration tests pass end-to-end
- [x] All documentation guides completed
- [x] No critical or high severity bugs

---

## 12. Team Composition

| Role | Name / Count | Responsibilities |
|---|---|---|
| **AI/ML Engineer (Lead)** | 1 | RAG pipeline, embedding, vector store, NL query parser |
| **Backend Developer** | 2 | LLM provider framework, Chat API, log/RCA/KB/health modules |
| **Frontend Developer** | 1 | Chat UI, markdown rendering, contextual suggestions, admin panel |
| **AI/ML Engineer** | 1 | Prompt engineering, evaluation, hallucination detection, accuracy tuning |
| **QA Engineer** | 1 | Unit tests, integration tests, LLM evaluation tests |
| **Technical Writer** | 0.5 | Architecture guide, provider config guide, user guide |

**Total Team Size:** 6.5 FTE

---

## 13. Risks

| Risk ID | Risk Description | Probability | Impact | Mitigation |
|---|---|---|---|---|
| **R27-01** | LLM hallucination providing incorrect or harmful advice | Medium | Critical | Implement strict system prompt grounding. Require source citations. Display confidence scores. Log all AI responses for review. Human-in-the-loop for critical actions. |
| **R27-02** | LLM API latency degrading chat responsiveness | Medium | High | Implement streaming responses to show partial results quickly. Set request timeouts (60s). Use local Ollama as low-latency alternative. Cache common KB queries. |
| **R27-03** | LLM API cost exceeding budget | Medium | Medium | Implement per-user rate limiting. Track cost per query. Show cost estimates. Set monthly budget alerts. Use cheaper models for simple queries. |
| **R27-04** | RAG retrieval returning irrelevant chunks (garbage-in, garbage-out) | Medium | High | Implement retrieval quality monitoring. Require similarity threshold (0.75). Implement query rewriting for better retrieval. Curate knowledge base content. |
| **R27-05** | Sensitive data (PII, API keys, P&L) sent to external LLM providers | Medium | Critical | Implement data redaction before LLM call. Use local models for sensitive queries. Log scrubbed prompts for audit. Document data sent to each provider. |
| **R27-06** | Context window overflow with long conversation history | Medium | Medium | Implement token counting and context trimming. Keep system prompt + last N messages. Summarize older messages. Alert user when context is trimmed. |

---

## 14. Timeline (Day-by-Day)

### Week 1

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 1** | SP27-01: AI Assistant architecture; SP27-02: RAG pipeline design | Architecture |
| **Day 2** | SP27-03: LLM Provider Framework; SP27-04 (start): OpenAI provider | LLM Framework |
| **Day 3** | SP27-04 (complete): OpenAI; SP27-05: Anthropic provider | LLM Providers |
| **Day 4** | SP27-06: Ollama provider; SP27-07: Fallback chain | LLM Providers |
| **Day 5** | SP27-08: Document ingestion; SP27-09: Chunking engine | RAG Ingestion |
| **Day 6** | SP27-10: Embedding generator; SP27-11: pgvector store | RAG Embedding/Store |
| **Day 7** | SP27-12: Semantic Search Service; SP27-13 (start): NL Query Parser — intent classification | Search, NL Parser |

### Week 2

| Day | Tasks | Focus Area |
|---|---|---|
| **Day 8** | SP27-13 (complete), SP27-14: NL Query Parser — entity extraction, query generation, execution | NL Parser |
| **Day 9** | SP27-15: Chat API with SSE streaming and history management | Chat API |
| **Day 10** | SP27-16: Log Analysis; SP27-17: RCA Assistant; SP27-18: KB Search; SP27-19: Health Analysis | AI Modules |
| **Day 11** | SP27-20, SP27-21: Chat UI — message list, input, history | Frontend |
| **Day 12** | SP27-22: Chat UI — streaming animation, states; SP27-23: Contextual AI Suggestions | Frontend |
| **Day 13** | SP27-24, SP27-25: AI Admin Panel; SP27-26: Feedback System; SP27-27, SP27-28, SP27-29: Testing | Admin, Testing |
| **Day 14** | SP27-30 through SP27-33: Documentation; Final testing and bug fixes | Docs, Polish |

---

## 15. Notes

1. **LLM providers are external services.** Narad does not train or fine-tune models. The AI Assistant uses prompt engineering and RAG to provide accurate, contextual responses.

2. **Data sent to LLM providers must be audited.** All prompts and responses are logged (with PII/credentials redacted) for troubleshooting and improvement.

3. **The Ollama provider enables fully local, air-gapped operation.** Customers with strict data residency/security requirements can run the AI Assistant entirely on-premises.

4. **Function calling (tool use)** allows the AI to execute API calls directly — e.g., querying the Prometheus API for metric values. Function definitions are registered per provider (OpenAI function calling, Anthropic tool use).

5. **The RAG pipeline re-indexes documents on change.** A file system watcher detects new/modified/deleted files in the knowledge base directory and triggers incremental re-indexing.

6. **The Chat UI should feel responsive.** Streaming SSE provides word-by-word rendering. Cached KB responses return instantly. Always show a "thinking" indicator during processing.

7. **Contextual suggestions should be non-intrusive.** They appear as a subtle popover that can be dismissed. Users can disable suggestions entirely in preferences.

8. **Hallucination detection** involves checking if the LLM's response cites a source that doesn't exist or contains factually incorrect statements by cross-referencing with known data. This is an active research area — the initial implementation will flag suspicious responses for review.

9. **Cost tracking** is essential for LLM usage. Each provider call logs `prompt_tokens`, `completion_tokens`, `model`, and `cost_usd`. A monthly budget alert warns when costs exceed configurable thresholds.

10. **The AI Assistant is a premium feature.** Basic KB search is available to all users. Advanced features (RCA assistance, log analysis, health analysis) may be gated behind license tiers.
