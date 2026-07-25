# Narad FAQ — Technical

> **Status:** Approved | **Version:** 1.0

### What protocols does Narad support?
TCP, UDP, HTTP/HTTPS, gRPC, WebSocket, Kafka, NATS, RabbitMQ, FIX Protocol 4.4, MQTT, and custom protocols via the Bridge SDK.

### Is all traffic encrypted?
Yes. Narad enforces mTLS 1.3 on all internal Agent↔Agent and Agent↔NCC communication. Certificates are managed via Vault PKI with automatic renewal.

### How does RBAC work?
6 roles (super_admin, admin, operator, developer, viewer, auditor) with 36 granular permissions. Every API endpoint enforces role-based access via middleware.

### How do AI agents work?
13 specialized AI agents monitor infrastructure 24/7:
- **Narad Sentinel:** Infrastructure health monitoring
- **Tunnel Master:** Tunnel encryption & management
- **Latency Optimizer:** Network performance
- **Service Guardian:** Service lifecycle
- **Self-Healing Agent:** Autonomous remediation
- Plus 8 more specialized agents

Agents use multi-LLM routing (DeepSeek, OpenAI, Claude, Local) for analysis.

### Can I use my own LLM provider?
Yes. Set `NARAD_DEEPSEEK_KEY`, `NARAD_OPENAI_KEY`, or `NARAD_CLAUDE_KEY` environment variables. The LLM Router automatically selects the best provider for each task type.

### How many servers can Narad manage?
Single NCC instance: 10,000 agents. Clustered: 30,000+. Each agent supports thousands of concurrent connections.

### Does Narad support high availability?
Yes. NCC supports active-passive HA with Raft consensus (3 nodes). Database replication, Redis Sentinel, and NATS clustering ensure no single point of failure.

### How does the tunnel protocol work?
mTLS 1.3 encrypted tunnels with:
- Multiplexing: 10,000+ channels per connection
- Compression: zstd (configurable)
- Flow control: Credit-based per channel (64 KB windows)
- Performance: > 5 Gbps throughput, < 100 μs latency overhead

### Can I integrate Narad with my CI/CD pipeline?
Yes. REST APIs support automation. Bridge SDK available in Go, Python, Node.js, Java, C++, .NET.

### How do I bulk-import servers?
1. CSV import via Dashboard → Servers → Import
2. REST API: `POST /api/v1/servers` (supports bulk array)
3. Agent auto-registration: Install agent, it auto-registers with NCC
