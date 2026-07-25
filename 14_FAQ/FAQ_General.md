# Narad FAQ — General

> **Status:** Approved | **Version:** 1.0

### What is Narad?
Narad is a Universal Enterprise Connectivity Platform that orchestrates, secures, monitors, and documents inter-service communication across hybrid and multi-cloud environments. It provides server inventory, software registry, connection management, encrypted tunnels, and AI-powered operations.

### What problem does Narad solve?
Modern enterprises have hundreds of servers running thousands of services. Tracking what runs where, how they connect, and whether they're healthy is a nightmare. Narad provides a single pane of glass for infrastructure visibility, connectivity management, and AI-driven operations.

### Is Narad open source?
Narad is proprietary software by AlgoIQ Software Solutions. Enterprise licenses are available with varying feature tiers.

### What's the difference between NCC and Agent?
- **NCC (Narad Control Center):** Central hub — Go service managing registries, APIs, dashboard, AI orchestration, monitoring
- **Narad Agent:** Lightweight Rust binary (< 30 MB) running on each managed server — reports health, manages tunnels, discovers services

### Does Narad replace my existing monitoring tools?
No. Narad complements existing tools (Prometheus, Grafana, PagerDuty). It exposes Prometheus metrics at `/metrics` and integrates with 8 notification channels including Slack, Teams, Email, SMS, PagerDuty.

### How is Narad different from Consul/etcd/Zookeeper?
Narad is not a service mesh or distributed KV store. It focuses on:
- **Visibility:** Complete inventory of servers, software, APIs, connections
- **Connectivity:** Encrypted tunnels between any endpoints
- **Intelligence:** 13 AI agents that monitor, predict, and self-heal
- **Documentation:** Integrated Knowledge Base with AI search

### What databases does Narad support?
PostgreSQL 15+ is the primary database. The agent uses SQLite for local configuration and offline cache.

### Can I run Narad on-premise?
Yes. Narad supports Windows Server, Linux (Ubuntu/RHEL/Debian), Docker, and Kubernetes deployments — all on-premise.

### What's the performance impact of the Agent?
Minimal: < 30 MB binary, < 50 MB RAM, < 1% CPU at 250ms heartbeat interval.

### Where do I start?
1. Run the Setup Wizard at `/setup`
2. Install agents on your servers
3. View your infrastructure at the Dashboard
4. Ask AI questions at `/ai-ask`
