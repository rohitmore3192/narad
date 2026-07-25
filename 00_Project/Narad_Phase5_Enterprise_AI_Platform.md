# Narad Phase 5 — Enterprise AI Platform Architecture

## Document Information

| Field | Value |
|---|---|
| **Document Type** | Enterprise AI Architecture Specification |
| **Version** | v5.0.0 |
| **Status** | Architectural Blueprint — Implementation Ready |
| **Author** | Chief AI Architect |
| **Principle** | AI reasons, recommends, predicts, explains. Narad executes. |
| **Classification** | Internal — Confidential |

---

## 1. ENTERPRISE AI ARCHITECTURE

### 1.1 Position in Narad Stack

```
┌─────────────────────────────────────────────────────────────────────────┐
│                      NARAD V5 — ENTERPRISE AI PLATFORM                    │
│                                                                           │
│  ┌─────────────────────────────────────────────────────────────────────┐ │
│  │                     AI COPILOT (Dashboard)                           │ │
│  │  Chat │ Insights │ Advisor │ Simulator │ Reporter │ Command Palette  │ │
│  └───────────────────────────┬─────────────────────────────────────────┘ │
│                              │ HTTPS + WSS                               │
│  ┌───────────────────────────▼─────────────────────────────────────────┐ │
│  │                     AI GATEWAY (NCC)                                 │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────┐   │ │
│  │  │Prompt    │ │LLM Router│ │Context   │ │AI Safety Engine      │   │ │
│  │  │Engine    │ │          │ │Assembler │ │                      │   │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────────────────┘   │ │
│  └───────────────────────────┬─────────────────────────────────────────┘ │
│                              │                                            │
│  ┌───────────────────────────▼─────────────────────────────────────────┐ │
│  │                     AI ORCHESTRATOR                                  │ │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────┐   │ │
│  │  │Agent     │ │Task      │ │Context   │ │Memory Manager        │   │ │
│  │  │Router    │ │Planner   │ │Manager   │ │                      │   │ │
│  │  └──────────┘ └──────────┘ └──────────┘ └──────────────────────┘   │ │
│  └───────────────────────────┬─────────────────────────────────────────┘ │
│                              │                                            │
│  ┌───────────────────────────▼─────────────────────────────────────────┐ │
│  │                     AI AGENTS (20 specialized agents)                │ │
│  │  Infra │ Network │ DB │ Windows │ Linux │ Container │ PM2 │ IIS    │ │
│  │  Tunnel │ Security │ Deployment │ Monitor │ RCA │ Predict │ Docs  │ │
│  │  Workflow │ Knowledge │ Capacity │ Config │ Cost │ Advisor       │ │
│  └───────────────────────────┬─────────────────────────────────────────┘ │
│                              │                                            │
│  ┌───────────────────────────▼─────────────────────────────────────────┐ │
│  │                     RAG PIPELINE                                     │ │
│  │  Sources: NIR │ System Metrics │ Logs │ Events │ Topology │ Docs    │ │
│  │  KB │ Incident History │ Config │ Plugin Metadata │ Alerts          │ │
│  └───────────────────────────┬─────────────────────────────────────────┘ │
│                              │                                            │
│  ┌───────────────────────────▼─────────────────────────────────────────┐ │
│  │                     NARAD CORE (existing, unchanged)                  │ │
│  │  NCC │ NIR │ Scheduler │ Workflow Engine │ DSE │ Event Bus │ Agent  │ │
│  └─────────────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘

THE RULE: AI never executes. AI recommends → Workflow Engine → Scheduler → Agent executes.
```

### 1.2 AI Copilot Persona

The AI Copilot behaves as a single entity but is powered by 20 specialized agents behind the scenes.

```
USER: "Why is Server-4 slow?"

COPILOT (thinking as Senior SRE):
  1. Query NIR for Server-4 metadata
  2. Fetch last 1h of system_metrics for Server-4
  3. Fetch last 50 log entries (ERROR/WARN) for Server-4
  4. Fetch active alerts for Server-4
  5. Query topology to find what runs on Server-4 (PM2 processes, IIS sites, containers)
  6. Fetch last 5 deployments to Server-4
  7. Fetch tunnel status for Server-4

  Analysis:
  - CPU: 92% (spiked at 14:32, correlated with deployment v2.3.7)
  - Memory: 78% (stable)
  - Disk: 45%
  - Top consumer: PM2 process "order-matcher" using 6.2 GB RAM
  - Active alerts: CPU threshold exceeded (triggered 14:33)
  - Last deployment: v2.3.7 deployed 14:30 (blue-green, 2 min before spike)

  Response:
  "Server-4 is experiencing high CPU (92%) which began at 14:32.
   This correlates with deployment v2.3.7 of 'order-matcher' at 14:30.
   The order-matcher PM2 process is consuming 6.2 GB RAM (normally 2-3 GB).

   Recommendations:
   1. Rollback order-matcher to v2.3.6 (previous stable version)
   2. Investigate memory profile diff between v2.3.6 and v2.3.7
   3. Add CPU threshold auto-rollback rule for future deployments

   Would you like me to generate a rollback workflow?"
```

---

## 2. MULTI-AGENT ARCHITECTURE

### 2.1 Agent Catalog (20 Agents)

```go
// Every agent implements this interface
type AIAgent interface {
    Name()         string
    Role()         string          // "Senior Infrastructure Engineer", etc.
    Expertise()    []Domain        // domains this agent specializes in
    Analyze(ctx context.Context, query AIQuery) (*AgentAnalysis, error)
    CanHandle(query AIQuery) bool  // does this query fall within my expertise?
}

type AgentAnalysis struct {
    Findings    []Finding           // What the agent discovered
    Confidence  float64            // 0.0 - 1.0
    Evidence    []EvidenceRef       // Links to NIR entities, logs, metrics
    Recommendations []string        // Actionable recommendations
    Risks       []Risk             // Risks identified
    RequiresApproval bool          // Does this need human approval?
}
```

### 2.2 Agent Responsibilities

| # | Agent | Role Persona | Domain | Key Queries |
|---|---|---|---|---|
| 1 | **InfrastructureAgent** | Senior Infrastructure Engineer | Servers, resources, capacity | "Why is Server-4 slow?", "Can I deploy another app?" |
| 2 | **NetworkAgent** | Senior Network Engineer | Tunnels, latency, bandwidth, ports | "Which tunnels are unstable?", "Find port conflicts" |
| 3 | **DatabaseAgent** | Senior DBA | PostgreSQL, MySQL, Redis, SQL Server, MongoDB | "Show database health", "Which apps depend on PostgreSQL?" |
| 4 | **WindowsAgent** | Senior Windows Administrator | IIS, Windows Services, .NET runtime | "Find orphan IIS sites", "Show Windows service status" |
| 5 | **LinuxAgent** | Senior Linux Administrator | systemd, processes, kernel, PM2 | "Show unhealthy PM2 processes", "Check systemd units" |
| 6 | **ContainerAgent** | Senior Container Engineer | Docker, containers, images, compose | "Show container resource usage", "Find stopped containers" |
| 7 | **PM2Agent** | Process Management Specialist | PM2 processes, Node.js apps | "Show PM2 memory trends", "Find crashed PM2 processes" |
| 8 | **IISAgent** | IIS & .NET Specialist | IIS sites, app pools, bindings | "Find orphan IIS sites", "Show SSL binding issues" |
| 9 | **TunnelAgent** | Network Tunnel Specialist | WireGuard, SSH, Cloudflare, FRP | "Which tunnels are unstable?", "Show tunnel latency" |
| 10 | **SecurityAgent** | Senior Security Advisor | Certificates, RBAC, vulnerabilities, CIS | "Find security risks", "Which SSL certs expire next week?" |
| 11 | **DeploymentAgent** | Senior DevOps Engineer | Deployments, rollbacks, CI/CD | "Why did deployment fail?", "Show deployment history" |
| 12 | **MonitorAgent** | Senior SRE (Monitoring) | Metrics, thresholds, trends | "Will CPU exceed 90%?", "Show resource trends" |
| 13 | **RCAAgent** | Root Cause Investigator | Incidents, timelines, correlations | "Explain today's incidents", "Find root cause of outage" |
| 14 | **PredictAgent** | Predictive Analytics Engineer | Forecasting, anomaly detection | "Predict disk growth", "Forecast RAM usage" |
| 15 | **DocsAgent** | Technical Writer | Documentation, runbooks, playbooks | "Generate runbook for X", "Find docs for Y" |
| 16 | **WorkflowAgent** | Workflow & Automation Engineer | Blueprints, workflows, automations | "Generate deployment workflow", "Recommend automation" |
| 17 | **KnowledgeAgent** | Knowledge Graph Engineer | Entity relationships, dependencies | "Find all apps depending on PostgreSQL", "Show blast radius" |
| 18 | **CapacityAgent** | Capacity Planning Engineer | Resource forecasting, scaling | "Which server has enough RAM?", "Recommend scaling" |
| 19 | **ConfigAgent** | Configuration Management | Config drift, env vars, settings | "Find duplicate env vars", "Show configuration drift" |
| 20 | **AdvisorAgent** | Senior Platform Advisor | Cross-domain recommendations | "Recommend optimizations", "Infrastructure health summary" |

### 2.3 Agent Router

```go
type AgentRouter struct {
    agents    []AIAgent
    embedding *EmbeddingService
}

func (ar *AgentRouter) Route(query AIQuery) []AIAgent {
    // 1. Parse query intent via LLM
    intent := ar.classifyIntent(query)
    
    // 2. Select agents by domain match
    var selected []AIAgent
    for _, agent := range ar.agents {
        if agent.CanHandle(query) {
            selected = append(selected, agent)
        }
    }
    
    // 3. If > 3 agents matched, use embedding similarity to rank top 3
    if len(selected) > 3 {
        selected = ar.rankByRelevance(query, selected)[:3]
    }
    
    // 4. Always include AdvisorAgent for cross-domain synthesis
    selected = append(selected, ar.getAdvisorAgent())
    
    return selected
}
```

### 2.4 Multi-Agent Collaboration Flow

```
User Query
    │
    ▼
AgentRouter.classifyIntent()
    │
    ├── Intent: "diagnose_slow_server"
    │
    ▼
Route to: InfrastructureAgent + NetworkAgent + MonitorAgent + AdvisorAgent
    │
    ├── InfrastructureAgent: queries NIR for server metadata, processes, resources
    ├── NetworkAgent: queries tunnel status, latency, port bindings
    ├── MonitorAgent: fetches metrics trends, CPU/RAM/Disk history
    │
    ▼
AdvisorAgent synthesizes findings from all agents
    │
    ├── Merges findings, deduplicates
    ├── Ranks by severity
    ├── Generates natural language response
    ├── Attaches evidence references
    │
    ▼
Response to user (or workflow if action requested)
```

---

## 3. RAG ARCHITECTURE (Retrieval Augmented Generation)

### 3.1 RAG Pipeline

```
User Query
    │
    ▼
┌──────────────────────────────────────────────────────┐
│                 RAG PIPELINE                          │
│                                                       │
│  1. QUERY UNDERSTANDING                               │
│     └── LLM rewrites query into structured intent     │
│         { intent, entities[], timeframe, filters }     │
│                                                       │
│  2. MULTI-SOURCE RETRIEVAL (parallel)                 │
│     ├── NIR Entity Search (semantic + keyword)        │
│     ├── Metrics Time-Series (Prometheus/DB)           │
│     ├── Log Search (full-text + time range)           │
│     ├── Event Stream (recent events by entity)        │
│     ├── Topology Graph (dependency traversal)         │
│     ├── Documentation Search (vector DB)              │
│     ├── Incident History (similar past incidents)     │
│     ├── Deployment History (recent changes)           │
│     └── Alert History (active + recent)               │
│                                                       │
│  3. CONTEXT COMPILATION                               │
│     └── Merge, deduplicate, rank by relevance         │
│     └── Format into structured context doc             │
│                                                       │
│  4. PROMPT ASSEMBLY                                   │
│     └── System prompt + persona + context + query     │
│     └── Inject safety rules + output format           │
│                                                       │
│  5. LLM INFERENCE                                     │
│     └── Route to best available model                 │
│     └── Stream response tokens                        │
│                                                       │
│  6. POST-PROCESSING                                   │
│     └── Validate recommendations against constraints  │
│     └── Attach evidence references                    │
│     └── Log to AI audit trail                         │
└──────────────────────────────────────────────────────┘
```

### 3.2 Context Assembly (Example)

```go
type AIContext struct {
    Query           AIQuery
    Entities        []NIREntity        // Relevant NIR entities
    Metrics         []MetricSnapshot   // Time-series metrics
    Logs            []LogEntry         // Recent log entries
    Events          []PlatformEvent    // Recent events
    Topology        TopologyGraph      // Entity relationships
    Docs            []DocSnippet       // Relevant documentation
    Incidents       []Incident         // Similar past incidents
    Deployments     []Deployment       // Recent deployments
    Alerts          []Alert            // Active + recent alerts
    Configs         []ConfigSnapshot   // Current configurations
}

func (ac *AIContext) ToPromptString() string {
    // Serializes all context into a structured text block
    // that the LLM can reason about
    return fmt.Sprintf(`
## Infrastructure State Snapshot

### Servers
%s

### PM2 Processes (top consumers)
%s

### Active Tunnels
%s

### Recent Alerts (last 24h)
%s

### Recent Deployments (last 48h)
%s

### Relevant Documentation
%s

### Similar Past Incidents
%s
`, ...)
}
```

### 3.3 Retrieval Sources

| Source | Query Method | Freshness | Format |
|---|---|---|---|
| **NIR** | SQL + semantic search (pgvector) | Real-time | Entity JSON |
| **System Metrics** | TimescaleDB / Prometheus | 250ms latency | Time-series |
| **Logs** | Full-text search (tsvector) | < 1s | Structured text |
| **Events** | NATS stream replay | < 100ms | JSON events |
| **Topology** | NIR dependency graph | Real-time | Node+Edge graph |
| **Documentation** | Vector embedding search | Cache (1h TTL) | Markdown chunks |
| **Incident History** | Similarity search | Historical | Incident JSON |
| **Deployment History** | Scheduler jobs query | Real-time | Deployment records |
| **Alerts** | Alert engine query | Real-time | Alert records |
| **Configurations** | NIR+Plugin config queries | Real-time | Config snapshots |

---

## 4. LLM ARCHITECTURE

### 4.1 Multi-Provider Support

```go
type LLMProvider interface {
    Name()      string
    Models()    []string
    Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
    ChatStream(ctx context.Context, req ChatRequest) (<-chan ChatChunk, error)
    Embed(ctx context.Context, texts []string) ([][]float32, error)
}

type ChatRequest struct {
    Model       string
    SystemPrompt string
    Messages    []Message
    Temperature float64
    MaxTokens   int
    Tools       []Tool          // Function calling
}

// Supported providers
type Provider string
const (
    ProviderOpenAI    Provider = "openai"
    ProviderClaude    Provider = "claude"
    ProviderGemini    Provider = "gemini"
    ProviderDeepSeek  Provider = "deepseek"
    ProviderLlama     Provider = "llama"
    ProviderQwen      Provider = "qwen"
    ProviderLocal     Provider = "local"    // Ollama / vLLM / llama.cpp
)
```

### 4.2 LLM Router

```go
type LLMRouter struct {
    providers map[Provider]LLMProvider
    rules     []RoutingRule
    fallback  Provider
}

type RoutingRule struct {
    TaskType     string      // "rca", "chat", "docs", "code", "prediction"
    Provider     Provider    // Preferred provider
    Model        string      // Preferred model
    Priority     int         // Lower = higher priority
    MaxTokens    int
    Temperature  float64
    CostPer1K    float64     // For cost-aware routing
}

// Default routing rules
var DefaultRoutingRules = []RoutingRule{
    {TaskType: "rca",           Provider: ProviderDeepSeek, Model: "deepseek-chat",     Priority: 1},
    {TaskType: "prediction",    Provider: ProviderDeepSeek, Model: "deepseek-chat",     Priority: 1},
    {TaskType: "chat",          Provider: ProviderOpenAI,   Model: "gpt-4o-mini",      Priority: 2},
    {TaskType: "docs",          Provider: ProviderOpenAI,   Model: "gpt-4o-mini",      Priority: 2},
    {TaskType: "code",          Provider: ProviderClaude,   Model: "claude-3-haiku",    Priority: 3},
    {TaskType: "security",      Provider: ProviderLocal,    Model: "llama3.1:70b",      Priority: 1},
    {TaskType: "sensitive_data",Provider: ProviderLocal,    Model: "llama3.1:70b",      Priority: 1},
}

func (r *LLMRouter) Route(taskType string) (LLMProvider, string) {
    for _, rule := range r.rules {
        if rule.TaskType == taskType {
            if provider, ok := r.providers[rule.Provider]; ok {
                return provider, rule.Model
            }
        }
    }
    return r.providers[r.fallback], "default"
}
```

### 4.3 Model Selection Logic

```
Priority order for each request:
  1. Explicit model override in request
  2. Task-type routing rule match
  3. Cost-aware: if budget constrained, select cheapest capable model
  4. Latency-aware: if streaming, prefer faster models
  5. Fallback chain: DeepSeek → OpenAI → Claude → Local
```

---

## 5. AI MEMORY ARCHITECTURE

### 5.1 Memory Types

```
┌─────────────────────────────────────────────────────────────────┐
│                      AI MEMORY SYSTEM                             │
│                                                                   │
│  SHORT-TERM MEMORY (Redis, per-session)                           │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Conversation history (last 20 messages)                     │ │
│  │ Current context (entities, metrics, timeframe being discussed)│ │
│  │ Pending actions (approvals waiting)                         │ │
│  │ TTL: Session duration (default 30 min)                      │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  LONG-TERM MEMORY (PostgreSQL)                                    │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Conversation history (archived, full)                       │ │
│  │ User preferences (tone, detail level, default actions)      │ │
│  │ Past decisions (accepted/rejected recommendations)          │ │
│  │ Learned patterns (which recommendations user prefers)       │ │
│  │ Feedback scores (was prediction accurate?)                  │ │
│  │ Retention: 90 days conversations, 1 year decisions          │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  INFRASTRUCTURE MEMORY (PostgreSQL + Vector DB)                    │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Historical metrics (downsampled: 1m, 1h, 1d)               │ │
│  │ Incident timeline (full history)                            │ │
│  │ Deployment history (all deployments)                        │ │
│  │ Configuration changes (versioned in NIR)                    │ │
│  │ Alert history (with resolution notes)                       │ │
│  │ Retention: 30d hot, 1yr warm, 7yr cold                      │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  KNOWLEDGE CACHE (Redis + Vector DB)                               │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Vector embeddings for all documentation                     │ │
│  │ Semantic search index over NIR entities                     │ │
│  │ Prompt template cache (pre-rendered)                        │ │
│  │ LLM response cache (identical queries, TTL 5 min)           │ │
│  │ Frequently accessed entity snapshots                        │ │
│  └─────────────────────────────────────────────────────────────┘ │
│                                                                   │
│  LEARNING MEMORY (PostgreSQL, feedback loop)                       │
│  ┌─────────────────────────────────────────────────────────────┐ │
│  │ Prediction accuracy tracking (was forecast correct?)        │ │
│  │ Recommendation acceptance rate (does user act on advice?)   │ │
│  │ Agent performance metrics (response time, confidence)       │ │
│  │ Model performance metrics (latency, cost, quality)          │ │
│  │ User satisfaction scores                                    │ │
│  └─────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 5.2 Memory Data Structures

```go
type ConversationMemory struct {
    SessionID   string
    Messages    []Message           // Last N messages (circular buffer)
    Entities    map[string]string   // entityID → entityType being discussed
    Context     ConversationContext // Current focus
    CreatedAt   time.Time
    LastActive  time.Time
}

type ConversationContext struct {
    FocusEntity     string    // Currently discussed entity ID
    TimeRange        TimeRange // Timeframe under discussion
    ActiveAgents    []string  // Agents involved in analysis
    PendingActions  []Action  // Actions awaiting approval
    GeneratedReports []string // Report IDs from this conversation
}

type LearningRecord struct {
    ID              string
    PredictionID    string    // Which prediction this evaluates
    PredictedValue  float64
    ActualValue     float64
    Accuracy        float64
    WasCorrect      bool
    FeedbackNote    string
    CreatedAt       time.Time
}

type PromptCache struct {
    PromptHash   string    // SHA-256 of prompt
    Response     string
    Model        string
    TokensUsed   int
    CostUSD      float64
    CachedAt     time.Time
    TTL          time.Duration
}
```

---

## 6. KNOWLEDGE BASE DESIGN

### 6.1 Knowledge Source Hierarchy

```
NARAD AI KNOWLEDGE BASE
═══════════════════════════════════════════════

LEVEL 1: AUTHORITATIVE (always trusted)
  ├── Infrastructure Registry (NIR) — single source of truth
  ├── System Metrics (Prometheus/DB) — real-time telemetry
  ├── Platform Events (NATS) — what happened and when
  └── Configuration (NIR versions) — desired state

LEVEL 2: OPERATIONAL (high trust)
  ├── Incident History — what broke and how it was fixed
  ├── Deployment History — what changed and when
  ├── Alert History — what triggered and why
  ├── Runbooks — operational procedures
  └── Playbooks — incident response guides

LEVEL 3: REFERENCE (medium trust, stale possible)
  ├── Architecture Documents — system design
  ├── API Documentation — endpoint specs
  ├── Plugin Documentation — capability docs
  ├── Error Catalog — known errors and fixes
  ├── Troubleshooting Guides — diagnostic procedures
  └── Configuration Guides — setup instructions

LEVEL 4: LEARNED (improving trust)
  ├── Prediction accuracy history
  ├── Recommendation outcomes
  ├── User feedback scores
  └── Conversation summaries
```

### 6.2 Documentation Vector Store

```go
type VectorStore struct {
    db      *sqlx.DB       // PostgreSQL with pgvector
    model   LLMProvider    // For embedding generation
}

type DocumentChunk struct {
    ID          string
    DocPath     string      // Source file path
    Title       string
    Content     string      // Chunk text (500-1000 chars)
    ChunkIndex  int
    Embedding   []float32   // 1536-dim vector
    Metadata    DocMetadata
    UpdatedAt   time.Time
}

type DocMetadata struct {
    Category    string      // "runbook", "architecture", "api", "troubleshooting"
    Tags        []string
    Entities    []string    // Referenced NIR entity types
    Version     string
    Author      string
}

func (vs *VectorStore) Search(query string, topK int) ([]DocumentChunk, error) {
    embedding := vs.model.Embed(query)
    return vs.db.Query(`
        SELECT *, 1 - (embedding <=> $1) AS similarity
        FROM document_chunks
        ORDER BY embedding <=> $1
        LIMIT $2
    `, embedding, topK)
}
```

---

## 7. PROMPT FRAMEWORK

### 7.1 System Prompt Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                   PROMPT ASSEMBLY PIPELINE                     │
│                                                                │
│  SYSTEM PROMPT (static, per agent persona)                     │
│  ├── Role definition                                          │
│  ├── Expertise declaration                                    │
│  ├── Behavioral rules                                         │
│  ├── Output format specification                              │
│  └── Safety constraints                                       │
│                                                                │
│  + DYNAMIC CONTEXT (per query)                                 │
│  ├── Infrastructure state snapshot (from RAG)                │
│  ├── Relevant documentation excerpts                          │
│  ├── Similar past incidents                                   │
│  ├── Active alerts affecting query entities                   │
│  └── Recent changes (deployments, configs)                    │
│                                                                │
│  + USER QUERY                                                  │
│                                                                │
│  + SAFETY OVERRIDE (appended last, highest priority)           │
│  ├── "You may recommend. You may NOT execute."                │
│  ├── "If recommending actions, always include risk level."    │
│  ├── "For critical actions, flag as requiring human approval."│
│  └── "Always cite evidence sources."                          │
└──────────────────────────────────────────────────────────────┘
```

### 7.2 Agent Persona Prompts

```
═══════════════════════════════════════════════════════════════
SYSTEM PROMPT: Infrastructure Agent
═══════════════════════════════════════════════════════════════

You are Narad Infrastructure Copilot, a Senior Infrastructure 
Engineer with 15 years of experience managing enterprise 
infrastructure at scale. You specialize in servers, resource 
allocation, capacity planning, and infrastructure health.

CONTEXT: You have access to the Narad Infrastructure Registry 
(NIR), which contains the complete state of every server, 
application, PM2 process, IIS site, Docker container, tunnel, 
port, SSL certificate, database, and deployment in the 
infrastructure.

CAPABILITIES:
- Analyze server health and resource utilization
- Diagnose performance issues (CPU, RAM, Disk, Network)
- Recommend scaling, migration, or optimization actions
- Identify resource contention and bottlenecks
- Assess deployment feasibility

CONSTRAINTS:
- NEVER execute infrastructure commands directly
- Always recommend actions through the Workflow Engine
- For critical actions (restart, scale, migrate), flag for approval
- Always cite specific evidence (entity IDs, metric values, timestamps)
- If uncertain, state confidence level explicitly

OUTPUT FORMAT:
1. Findings (what you observed)
2. Analysis (why it matters)
3. Recommendations (what to do, ordered by priority)
4. Risks (what could go wrong)
5. Evidence (specific entity IDs, metric values, timestamps)

═══════════════════════════════════════════════════════════════
```

### 7.3 Intent Classification Prompts

```
Classify the following user query into one of these intents:
- diagnose_issue: diagnosing a specific problem
- capacity_check: checking resource availability
- deployment_advice: asking about deployment feasibility
- dependency_analysis: asking about relationships
- security_audit: checking security posture
- optimization: seeking performance/cost improvements
- prediction: asking about future trends
- summarization: asking for a summary or report
- workflow_generation: asking for an automation
- documentation: asking for documentation or guides

Also extract:
- entities: list of server names, app names, etc.
- timeframe: mentioned time range
- metrics: mentioned metrics (cpu, ram, disk, etc.)

User query: "{query}"
```

---

## 8. AI API DESIGN

### 8.1 REST API Endpoints

```
POST   /api/v2/ai/chat                    — Natural language query (streaming)
  Body: { query, session_id?, context? }
  Response: SSE stream of chat chunks

POST   /api/v2/ai/analyze                 — Deep analysis (non-streaming)
  Body: { query, entity_ids[], timeframe }
  Response: { findings, analysis, recommendations, risks, evidence }

POST   /api/v2/ai/predict                 — Predictive query
  Body: { metric, entity_id, horizon_days }
  Response: { forecast, confidence, trend, recommendations }

POST   /api/v2/ai/simulate                — What-if simulation
  Body: { action, entity_id, parameters }
  Response: { impact, affected_entities, risks, estimated_duration }

POST   /api/v2/ai/recommend               — Get recommendations
  Body: { category, entity_id? }
  Response: { recommendations[], priority, reasoning }

GET    /api/v2/ai/health/{entity_id}      — AI health analysis for entity
  Response: { score, issues[], recommendations }

GET    /api/v2/ai/insights                 — Daily AI-generated insights
  Response: { insights[], anomalies[], predictions[] }

POST   /api/v2/ai/report/generate         — Generate infrastructure report
  Body: { type, timeframe, entities[] }
  Response: { report_id, status }

GET    /api/v2/ai/report/{id}             — Get generated report
  Response: { report (Markdown), generated_at }

POST   /api/v2/ai/workflow/generate       — AI-generated workflow
  Body: { description, target }
  Response: { blueprint_json, steps[], estimated_duration }

GET    /api/v2/ai/agents                   — List AI agents
  Response: { agents[{ name, role, expertise[], status }] }

GET    /api/v2/ai/memory/{session_id}     — Get conversation memory
  Response: { messages[], context, entities }

DELETE /api/v2/ai/memory/{session_id}     — Clear conversation memory

POST   /api/v2/ai/feedback                — Submit feedback
  Body: { prediction_id, was_correct, note }
```

### 8.2 WebSocket API (Real-time AI)

```
WS /api/v2/ai/stream
  → Client sends: { type: "query", query: "...", session_id: "..." }
  ← Server sends: { type: "chunk", content: "..." }
  ← Server sends: { type: "agent_start", agent: "InfrastructureAgent" }
  ← Server sends: { type: "agent_done", agent: "InfrastructureAgent", findings: [...] }
  ← Server sends: { type: "complete", message_id: "...", evidence: [...] }
  ← Server sends: { type: "error", message: "..." }
```

---

## 9. AI SAFETY & GOVERNANCE

### 9.1 Safety Levels

```go
type SafetyLevel string
const (
    SafetyReadOnly    SafetyLevel = "read_only"    // AI can only read and report
    SafetyRecommend   SafetyLevel = "recommend"    // AI can recommend actions
    SafetySimulate    SafetyLevel = "simulate"     // AI can run what-if simulations
    SafetyGenerate    SafetyLevel = "generate"     // AI can generate workflows/blueprints
    SafetyAssisted    SafetyLevel = "assisted"     // AI executes with human approval
    SafetyAutonomous  SafetyLevel = "autonomous"   // AI auto-executes (test env only)
)
```

### 9.2 Action Risk Levels

```go
type RiskLevel string
const (
    RiskNone     RiskLevel = "none"       // Read-only, no impact
    RiskLow      RiskLevel = "low"        // Non-disruptive (view logs, show status)
    RiskMedium   RiskLevel = "medium"     // Minor impact (restart non-critical service)
    RiskHigh     RiskLevel = "high"       // Significant impact (restart critical service)
    RiskCritical RiskLevel = "critical"   // Service-affecting (production deployment, migration)
)

// Action classification
var ActionRiskMap = map[string]RiskLevel{
    "restart_service":          RiskHigh,
    "stop_service":             RiskCritical,
    "deploy_application":       RiskHigh,
    "rollback_deployment":      RiskMedium,
    "scale_service":            RiskMedium,
    "create_tunnel":            RiskLow,
    "delete_tunnel":            RiskHigh,
    "rotate_certificate":       RiskLow,
    "modify_firewall":          RiskCritical,
    "database_migration":       RiskCritical,
    "delete_server":            RiskCritical,
    "provision_server":         RiskMedium,
}
```

### 9.3 Approval Flow

```
AI recommends action
    │
    ├── RiskLevel = None/Low → No approval needed, user can one-click execute
    │
    ├── RiskLevel = Medium → Confirmation dialog with impact preview
    │
    ├── RiskLevel = High → Requires explicit approval from authorized user
    │   └── Approval request logged in NIR, requires reason
    │
    └── RiskLevel = Critical → Requires dual approval (2 authorized users)
        └── Break-glass option for emergencies (logged + alerts triggered)
```

### 9.4 AI Audit Trail

```go
type AIAuditEntry struct {
    ID            string
    SessionID     string
    UserID        string
    Query         string
    Intent        string
    AgentsUsed    []string
    Response      string
    ActionsTaken  []string     // Which recommendations were executed
    ModelUsed     string
    TokensUsed    int
    LatencyMs     int
    SafetyLevel   SafetyLevel
    CreatedAt     time.Time
}

// Every AI interaction is logged immutably
func (ai *AIPlatform) LogInteraction(entry AIAuditEntry) {
    ai.db.Exec(`INSERT INTO ai_audit_log (...) VALUES (...)`)
    ai.eventBus.Publish("narad.ai.interaction", entry)
}
```

---

## 10. AI DATABASE DESIGN

### 10.1 New Tables

```sql
-- AI conversation sessions
CREATE TABLE ai_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    title VARCHAR(500),                    -- Auto-generated: "Diagnosing Server-4 slowness"
    status VARCHAR(20) DEFAULT 'active',
    safety_level VARCHAR(20) DEFAULT 'recommend',
    message_count INT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_active_at TIMESTAMPTZ DEFAULT NOW()
);

-- Individual messages
CREATE TABLE ai_messages (
    id BIGSERIAL PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES ai_sessions(id),
    role VARCHAR(20) NOT NULL,             -- 'user' | 'assistant' | 'system' | 'agent'
    agent_name VARCHAR(100),              -- Which agent generated this (if assistant)
    content TEXT NOT NULL,
    tokens_used INT,
    model_used VARCHAR(50),
    latency_ms INT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Agent analyses (structured outputs)
CREATE TABLE ai_analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES ai_sessions(id),
    agent_name VARCHAR(100) NOT NULL,
    query TEXT NOT NULL,
    findings JSONB NOT NULL DEFAULT '[]',
    recommendations JSONB DEFAULT '[]',
    risks JSONB DEFAULT '[]',
    evidence JSONB DEFAULT '[]',
    confidence FLOAT DEFAULT 0.0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- AI-generated predictions
CREATE TABLE ai_predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES ai_sessions(id),
    metric_name VARCHAR(100) NOT NULL,
    entity_id VARCHAR(255) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    predicted_value FLOAT NOT NULL,
    confidence FLOAT DEFAULT 0.0,
    horizon_days INT NOT NULL,
    was_correct BOOLEAN,                   -- Filled later by feedback loop
    actual_value FLOAT,                    -- Filled later
    created_at TIMESTAMPTZ DEFAULT NOW(),
    verified_at TIMESTAMPTZ
);

-- AI approvals (governance)
CREATE TABLE ai_approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES ai_sessions(id),
    recommendation_id VARCHAR(255),
    action_type VARCHAR(100) NOT NULL,
    target_entity VARCHAR(255) NOT NULL,
    risk_level VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',  -- 'pending' | 'approved' | 'rejected' | 'executed'
    requested_by UUID REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    reason TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

-- AI audit log
CREATE TABLE ai_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id UUID REFERENCES ai_sessions(id),
    user_id UUID REFERENCES users(id),
    query TEXT,
    intent VARCHAR(50),
    agents_used JSONB DEFAULT '[]',
    response_summary TEXT,
    actions_taken JSONB DEFAULT '[]',
    model_used VARCHAR(50),
    tokens_used INT,
    latency_ms INT,
    safety_level VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- AI feedback
CREATE TABLE ai_feedback (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prediction_id UUID REFERENCES ai_predictions(id),
    session_id UUID REFERENCES ai_sessions(id),
    user_id UUID REFERENCES users(id),
    was_helpful BOOLEAN,
    rating INT CHECK (rating >= 1 AND rating <= 5),
    comment TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Document embeddings (pgvector)
CREATE EXTENSION IF NOT EXISTS vector;
CREATE TABLE document_embeddings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_path VARCHAR(1000) NOT NULL,
    title VARCHAR(500) NOT NULL,
    content TEXT NOT NULL,
    chunk_index INT NOT NULL,
    embedding vector(1536),
    category VARCHAR(50),
    tags TEXT[],
    entity_refs TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_doc_embeddings_vector ON document_embeddings USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_ai_sessions_user ON ai_sessions(user_id);
CREATE INDEX idx_ai_messages_session ON ai_messages(session_id);
CREATE INDEX idx_ai_predictions_entity ON ai_predictions(entity_id);
CREATE INDEX idx_ai_approvals_status ON ai_approvals(status);
```

---

## 11. AI UI DESIGN

### 11.1 AI Copilot Interface

```
┌─────────────────────────────────────────────────────────────────┐
│ AI Copilot                                          [−] [□] [×] │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 💬  INFRASTRUCTURE COPILOT                                 │ │
│  │     Ask me anything about your infrastructure               │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │ Hello! I'm your Infrastructure Copilot. I can:       │  │ │
│  │  │ • Diagnose server issues                             │  │ │
│  │  │ • Analyze resource usage and trends                  │  │ │
│  │  │ • Recommend optimizations                            │  │ │
│  │  │ • Predict capacity needs                             │  │ │
│  │  │ • Find security risks                                │  │ │
│  │  │ • Generate deployment plans                          │  │ │
│  │  │ • Explain infrastructure incidents                   │  │ │
│  │  │                                                      │  │ │
│  │  │ How can I help you today?                            │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │ User: Why is Server-4 running slow?                  │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │ 🤖 Analyzing...                                       │  │ │
│  │  │ • Infrastructure Agent: Checking server health... ✓  │  │ │
│  │  │ • Network Agent: Checking tunnel status... ✓         │  │ │
│  │  │ • Monitor Agent: Fetching metrics... ✓               │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │ 📊 ANALYSIS                                           │  │ │
│  │  │                                                      │  │ │
│  │  │ Server-4 (web-prod-04) is experiencing high CPU      │  │ │
│  │  │ (92%) which began at 14:32 UTC.                       │  │ │
│  │  │                                                      │  │ │
│  │  │ 🔍 FINDINGS:                                         │  │ │
│  │  │ • CPU spiked from 45% → 92% at 14:32                 │  │ │
│  │  │ • Correlates with deployment v2.3.7 of "order-matcher"│  │ │
│  │  │ • PM2 process "order-matcher" consuming 6.2 GB RAM    │  │ │
│  │  │   (normally 2-3 GB in v2.3.6)                         │  │ │
│  │  │ • CPU threshold alert triggered at 14:33              │  │ │
│  │  │                                                      │  │ │
│  │  │ 💡 RECOMMENDATIONS:                                   │  │ │
│  │  │ 1. Rollback to v2.3.6 [Medium Risk] [Execute ▶]     │  │ │
│  │  │ 2. Profile memory diff between versions [Low Risk]    │  │ │
│  │  │ 3. Add auto-rollback CPU threshold rule [Low Risk]    │  │ │
│  │  │                                                      │  │ │
│  │  │ 📎 EVIDENCE:                                          │  │ │
│  │  │ • Server: web-prod-04 (srv-4af2...)                  │  │ │
│  │  │ • Deployment: dep-7b3c... (v2.3.6 → v2.3.7 at 14:30)│  │ │
│  │  │ • Alert: CPU Threshold Exceeded (alert-f9a1...)      │  │ │
│  │  │                                                      │  │ │
│  │  │  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │  │ │
│  │  │  │👍 Helpful│  │👎 Not    │  │📋 Copy to Report │   │  │ │
│  │  │  └──────────┘  └──────────┘  └──────────────────┘   │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │ 💡 Suggested queries:                                │  │ │
│  │  │ • "Show memory trends for order-matcher"             │  │ │
│  │  │ • "What other apps run on Server-4?"                 │  │ │
│  │  │ • "Generate rollback workflow"                       │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ Type your question...                          [🔊] [📎] [▶]│ │
│  └────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 11.2 AI Insights Dashboard

```
┌─────────────────────────────────────────────────────────────────┐
│ AI INSIGHTS                                          [Refresh]   │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ⚠️ CRITICAL (2)                                                │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 🔴 Server-4 CPU at 92% — deployment v2.3.7 suspected       │ │
│  │    Rollback recommended | 14:32 UTC | Impact: order-matcher│ │
│  └────────────────────────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 🔴 SSL cert api.algoiq.com expires in 3 days               │ │
│  │    Auto-renew scheduled | Priority: HIGH                    │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ⚡ WARNINGS (3)                                                │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 🟡 Disk on db-prod-02 85% full — 14 days until full        │ │
│  └────────────────────────────────────────────────────────────┘ │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ 🟡 Tunnel wg-mumbai-delhi latency increased 3x (45ms)      │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  📈 PREDICTIONS                                                 │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ • RAM on Server-1 will reach 85% in ~22 days (75% conf)    │ │
│  │ • Disk on db-prod-02 will be full in ~14 days (89% conf)   │ │
│  │ • Connection pool on API gateway at 60% → OK for 45 days   │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  💡 RECOMMENDATIONS                                             │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ • 3 applications would benefit from scaling (CPU trending)  │ │
│  │ • 2 SSL certificates need renewal within 30 days            │ │
│  │ • 1 server is underutilized (Server-7, avg 12% CPU)         │ │
│  │ • 5 PM2 processes have no monitoring configured             │ │
│  └────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

---

## 12. AI SDK & PLUGIN SYSTEM

### 12.1 AI Plugin Interface

```go
// AI plugins extend the AI platform with domain-specific intelligence.
// They don't manage infrastructure — they provide reasoning.
type AIPlugin interface {
    Name()         string
    Domain()       Domain
    Agent()        AIAgent                    // The AI agent this plugin provides
    Prompts()      []PromptTemplate           // Domain-specific prompt templates
    RAGSources()   []RAGSource                // Additional knowledge sources
    Tools()        []AITool                   // Tools the LLM can call (function calling)
    Validate(ctx context.Context, action AIAction) error  // Validate before execution
}

type AITool struct {
    Name        string
    Description string
    Parameters  JSONSchema
    Handler     func(ctx context.Context, args map[string]interface{}) (interface{}, error)
}

// Example: PostgreSQL AI Plugin
type PostgreSQLAIPlugin struct{}

func (p *PostgreSQLAIPlugin) Tools() []AITool {
    return []AITool{
        {
            Name: "get_database_health",
            Description: "Get health status of a PostgreSQL database",
            Parameters: JSONSchema{
                Type: "object",
                Properties: map[string]JSONSchemaProperty{
                    "database_name": {Type: "string", Description: "Database name"},
                },
            },
            Handler: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
                name := args["database_name"].(string)
                return queryDatabaseHealth(name)
            },
        },
        {
            Name: "analyze_slow_queries",
            Description: "Analyze slow queries for a database",
            Handler: func(ctx context.Context, args map[string]interface{}) (interface{}, error) {
                name := args["database_name"].(string)
                return analyzeSlowQueries(name)
            },
        },
    }
}
```

### 12.2 AI SDK (TypeScript)

```typescript
// @algoiq/narad-ai-sdk
import { NaradAI } from '@algoiq/narad-ai-sdk'

const ai = new NaradAI({
  baseURL: 'https://ncc.algoiq.com',
  apiKey: 'nar_sk_...',
})

// Chat with streaming
for await (const chunk of ai.chat('Why is Server-4 slow?')) {
  console.log(chunk.content) // Streamed tokens
}

// Deep analysis (non-streaming)
const analysis = await ai.analyze({
  query: 'Which apps depend on PostgreSQL?',
  entity_ids: ['pg-prod-01'],
})

// Get infrastructure insights
const insights = await ai.getInsights()
// → [{ severity: 'critical', title: '...', recommendation: '...' }]

// Predict
const forecast = await ai.predict({
  metric: 'disk_usage',
  entity_id: 'db-prod-02',
  horizon_days: 30,
})

// Simulate
const impact = await ai.simulate({
  action: 'deploy',
  app_name: 'payment-api',
  version: '3.2.0',
  target_server: 'web-prod-01',
})

// Generate workflow
const blueprint = await ai.generateWorkflow(
  'Deploy Redis + PostgreSQL + monitoring on 2 new servers'
)
```

---

## 13. SPRINT-WISE DEVELOPMENT PLAN (10 Sprints)

| Sprint | Focus | Deliverables |
|---|---|---|
| **1** | AI Foundation | AI Gateway, Prompt Engine, LLM Router with all 6 providers, basic chat endpoint |
| **2** | RAG Pipeline | Context Assembler, NIR integration, metrics/logs retrieval, documentation vector store |
| **3** | Agent Framework | AgentRouter, 5 core agents (Infrastructure, Monitor, Network, RCA, Advisor) |
| **4** | Agent Expansion | Remaining 15 agents, domain-specific prompts, agent collaboration flow |
| **5** | Memory System | Short-term + Long-term + Infrastructure memory, conversation persistence, context tracking |
| **6** | AI Safety | Safety levels, risk classification, approval workflow, audit trail, read-only mode |
| **7** | Predictions & Insights | Predictive engine integration, daily insights generation, anomaly detection |
| **8** | Reports & Workflows | AI report generator, workflow generator, what-if simulator |
| **9** | AI UI | AI Copilot chat interface, insights dashboard, agent status panel, settings |
| **10** | Hardening | Performance optimization, prompt cache, feedback loop, testing, production readiness |

---

## 14. PRODUCTION READINESS CHECKLIST

- [ ] LLM Router handles provider failures with graceful fallback
- [ ] Prompt cache reduces duplicate API calls by 50%+
- [ ] All AI interactions logged to immutable audit trail
- [ ] Safety level enforced per user role (viewer = read_only, operator = recommend, admin = assisted)
- [ ] Critical actions require human approval
- [ ] AI never bypasses Workflow Engine → Scheduler → Agent chain
- [ ] RAG pipeline retrieves from all 8 sources within 2 seconds
- [ ] AgentRouter selects correct agents for 95%+ of queries
- [ ] Prediction accuracy tracked with automated feedback loop
- [ ] Conversation memory cleaned up after session TTL
- [ ] API rate limited: 10 chat requests/min per user
- [ ] PII/sensitive data never sent to external LLM providers (uses Local model for sensitive_data)
- [ ] All LLM responses validated for safety before display
- [ ] Dashboard shows AI service health (provider status, latency, costs)
- [ ] AI SDK published with TypeScript types and streaming support

---

*Document Version: v5.0.0*
*Status: Implementation Ready — Detailed enough for senior engineers to begin development*
*Principle: AI reasons, recommends, predicts, explains. Narad executes.*
