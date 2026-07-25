# Narad — Frequently Asked Questions (FAQ)

## General

### Q1: What is Narad?
Narad is a secure connectivity platform that enables encrypted, identity-based
connections between servers and services across any network. It eliminates the need
for VPNs, open firewall ports, and complex network configurations by using
lightweight agents that connect outbound to a central control plane.

### Q2: How does Narad differ from a service mesh?
Narad operates at **Layer 3/4 (network/transport)**, while service meshes
(like Istio, Linkerd) typically operate at **Layer 7 (application)** with sidecar
proxies. Key differences:

| Feature | Narad | Service Mesh |
|---|---|---|
| Scope | Cross-network, cross-cloud, cross-datacenter | Typically within a Kubernetes cluster |
| Deployment | Agent per server (not per pod) | Sidecar per pod |
| Protocols | TCP, HTTP, gRPC — any TCP-based protocol | Primarily HTTP/gRPC |
| Networking | Builds encrypted tunnels between agents | Routes within existing network |
| Inbound ports | None required (agents connect outbound) | Requires network connectivity between sidecars |

Narad and service meshes are complementary — many organizations use both.

### Q3: Can Narad work with existing infrastructure?
Yes. Narad is designed to be deployed alongside existing infrastructure without
requiring changes to your applications, networking, or firewall rules. Agents
install on existing servers and create outbound-only connections.

### Q4: What protocols does Narad support?
Narad supports **any TCP-based protocol**:
- HTTP/1.1, HTTP/2, HTTP/3
- gRPC
- PostgreSQL, MySQL, MSSQL, Oracle DB
- Redis, Memcached
- SSH
- AMQP, MQTT
- Custom TCP protocols

**UDP support** is available in experimental mode and not recommended for production.

### Q5: Who is the typical Narad user?
- **Platform / Infrastructure teams** managing multi-cloud or hybrid infrastructure
- **SRE / DevOps teams** needing secure, auditable access between services
- **Security teams** wanting to eliminate open firewall ports and implement zero-trust networking
- **Developers** who need self-service access to databases and internal services without filing network tickets

### Q6: What does the name "Narad" mean?
Narad (नारद) is named after Narada Muni from Indian mythology — a sage who could
travel freely between all worlds and deliver messages. Similarly, Narad enables
seamless connectivity between all your infrastructure "worlds."

---

## Architecture

### Q7: How does the architecture work?
Narad has two components:
1. **Narad Control Center (NCC)** — The central management plane. It orchestrates
   connections, manages policies, and provides the UI/API. NCC never handles
   data-plane traffic (your application data).
2. **Narad Agent** — Installed on each server. Agents connect **outbound** to NCC,
   then NCC instructs two agents to establish a direct, encrypted tunnel between
   them when a connection is requested.

```
Control plane:  Agent <──> NCC <──> Agent
Data plane:     Agent <═══════ encrypted tunnel ═══════> Agent
```

### Q8: What happens if NCC goes down?
Existing tunnels **continue to function** — NCC is only required for establishing
new connections and managing the control plane. Agents cache their configuration
and maintain existing tunnels. When NCC comes back online, agents reconnect and
sync automatically. No data-plane traffic is interrupted.

### Q9: Can I run multiple NCC instances?
Yes. NCC supports **High Availability (HA)** mode with 3 or 5 nodes in a cluster.
Nodes elect a leader via Raft consensus. In HA mode:
- If the leader fails, a new leader is elected within seconds
- All nodes share the same database and Redis
- Agents connect to any node and are redirected to the leader for control operations
- Load balancer distributes agent connections across all nodes

### Q10: Where does encryption happen?
Encryption is **end-to-end** between the two agents:
- Each agent has a unique TLS certificate (auto-generated or customer-provided)
- When a tunnel is established, agents perform a mutual TLS (mTLS) handshake
- Traffic is encrypted with TLS 1.3 (AES-256-GCM by default)
- NCC orchestrates the connection but **cannot decrypt the traffic** — it only
  knows that a connection exists, not the data flowing through it

### Q11: How does service discovery work?
Narad offers three service discovery mechanisms:
1. **Port scanning** — Agent scans its localhost for listening TCP ports
2. **Process inspection** — Agent detects running processes and their listening ports
3. **Platform integration** — Kubernetes services, Docker container labels,
   systemd units, Consul, and custom plugins

Discovered services are reported to NCC and appear in the service catalog.
You can also register services manually.

### Q12: What is the agent footprint?
The Narad agent is a single binary (approximately 15 MB) with minimal resource usage:

| Resource | Typical Usage |
|---|---|
| CPU | <1% idle, 2–5% under load |
| Memory | 50–100 MB (scales with connection count) |
| Disk | ~50 MB (binary + config + logs) |
| Network | Heartbeat: ~2 KB/min + tunnel overhead (~1% of throughput) |

---

## Security

### Q13: How is security handled?
Narad's security model is built on several layers:
- **Identity-based access**: Every agent has a unique certificate; policies are based on agent identity, not IP address
- **Mutual TLS (mTLS)**: All connections (agent-to-NCC and agent-to-agent) use mutual TLS
- **No open ports**: Agents initiate outbound connections only — no inbound firewall rules needed
- **End-to-end encryption**: NCC orchestrates but cannot decrypt data-plane traffic
- **RBAC**: Fine-grained user roles and permissions in NCC
- **Audit logging**: Every action (login, connection creation, config change) is logged
- **MFA support**: Multi-Factor Authentication for NCC users
- **Token-based API access**: API tokens with scoped permissions

### Q14: Is Narad SOC 2 / HIPAA / PCI compliant?
Narad can be deployed in environments requiring SOC 2, HIPAA, and PCI DSS compliance.
The platform itself provides:
- Full audit trail of all administrative actions
- End-to-end encryption for data in transit
- Role-based access control
- Configurable data retention policies

Compliance certification depends on your specific deployment and operational
procedures. Contact your account representative for compliance documentation.

### Q15: How are connections authenticated?
Every agent has an X.509 certificate issued or trusted by the NCC. When a tunnel
is established:
1. Each agent presents its certificate to the other
2. Both agents verify the certificate against the NCC's Certificate Authority
3. NCC verifies that the requested connection is authorized by the access policy
4. If all checks pass, the encrypted tunnel is established

### Q16: Can I use my own PKI / certificates?
Yes. NCC supports:
- Auto-generated certificates (managed by NCC — default)
- Custom certificates signed by your internal CA
- Integration with Vault, AWS ACM, or other certificate management tools
- Certificate revocation via CRL or OCSP

### Q17: How are API keys and secrets stored?
- All secrets (API tokens, passwords) are hashed using Argon2id before storage
- Database passwords and SMTP credentials are stored encrypted at rest
- Configuration files with secrets have restricted permissions (0600)
- Secrets are never logged or included in diagnostic bundles
- Support for external secret stores (Vault, AWS Secrets Manager) is available

---

## Operations

### Q18: What monitoring is available?
Narad provides:
- **Built-in dashboards**: Agent status, connection throughput/latency, error rates
- **Prometheus metrics endpoint**: All NCC and agent metrics are exported
- **Grafana dashboards**: Pre-built templates available
- **Alerting**: Configurable alerts on agent status, connection health, latency, resource usage
- **Alert channels**: Email, Slack, PagerDuty, OpsGenie, Webhook, Microsoft Teams

### Q19: Can I export data to external tools?
Yes:
- **Metrics**: Prometheus endpoint at `/metrics` on NCC and agents
- **Logs**: Syslog, file output, or direct integration with ELK, Splunk, Loki
- **Audit logs**: API export (JSON/CSV), syslog streaming, database query access
- **Webhooks**: Real-time event notifications (agent online/offline, connection created/deleted)
- **SIEM integration**: All audit events can be forwarded to Splunk, Elastic, or any syslog-compatible SIEM

### Q20: How do I add a new server?
1. In NCC UI, go to **Agents** → **Generate Token**
2. Select the agent group and add tags
3. Copy the one-time token
4. Install the agent on the server using the token
5. The agent registers automatically — no manual approval needed (configurable)

Full details in the [Server Onboarding SOP](../12_Runbooks/SOP.md#server-onboarding-sop).

### Q21: How are upgrades handled?
Agents can be upgraded directly from the NCC UI (push upgrade). NCC supports
canary and rolling upgrade strategies. See the [Upgrade Guide](../12_Runbooks/UpgradeGuide.md).

### Q22: How do I create a connection programmatically?
Use the NCC API:
```bash
curl -X POST https://ncc.company.com/api/v1/connections \
  -H "Authorization: Bearer $API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-connection",
    "source_agent": "bastion-01",
    "target_agent": "db-01",
    "target_port": 5432,
    "protocol": "tcp"
  }'
```

Or use the CLI:
```bash
narad-ncc connection create \
  --name "my-connection" \
  --source-agent bastion-01 \
  --target-agent db-01 \
  --port 5432
```

### Q23: What happens if an agent server is rebooted?
The agent starts automatically on boot (systemd service on Linux, Windows Service).
It reconnects to NCC within a few seconds and re-establishes any persistent
connections. Brief interruption of tunnels is expected (typically <30 seconds).

---

## Performance

### Q24: What is the latency overhead?
Typical tunnel overhead is **1–5 milliseconds** added to the underlying network
latency. This comes from:
- Encryption/decryption (negligible with AES-NI hardware acceleration)
- Tunnel framing and multiplexing

| Network RTT | Tunnel RTT | Overhead |
|---|---|---|
| 1 ms (same DC) | 2–3 ms | +1–2 ms |
| 10 ms (same region) | 12–15 ms | +2–5 ms |
| 100 ms (cross-continent) | 103–106 ms | +3–6 ms |
| 200 ms (intercontinental) | 204–208 ms | +4–8 ms |

### Q25: What throughput can tunnels handle?
A single tunnel can handle up to **2 Gbps** with default configuration
(tested on 10 Gbps network links). Throughput can be increased by:
- Increasing tunnel buffer size
- Enabling compression (beneficial for compressible data on low-bandwidth links)
- Using multiple parallel connections for high-throughput workloads

### Q26: How many concurrent connections can NCC handle?
A single NCC node supports approximately:
- **5,000 agents** connected simultaneously
- **10,000 concurrent tunnels**
- **20,000 API requests per minute**

For larger deployments, use NCC HA clusters or contact Narad for enterprise scaling.

---

## Troubleshooting

### Q27: I can't connect to NCC from my agent. What should I check?
1. Verify the NCC hostname resolves from the agent: `nslookup ncc.company.com`
2. Check connectivity to port 8443: `nc -zv ncc.company.com 8443`
3. Verify the agent token is valid and not expired
4. Ensure time synchronization (NTP) is within 30 seconds of NCC
5. Check firewall rules allow outbound to NCC:8443
6. Review agent logs: `journalctl -u narad-agent`

See full [Troubleshooting Guide](../12_Runbooks/Troubleshooting.md).

### Q28: My connections keep dropping. Why?
Common causes:
- Network instability between the agent and NCC or between agents
- Firewall connection tracking timeouts (idle connections being killed)
- Agent resource exhaustion (CPU/memory)
- NCC overloaded

See the [Connection Drops section](../12_Runbooks/Troubleshooting.md#7-connection-drops).

### Q29: How do I check the health of my Narad deployment?
```bash
# NCC health
narad-ncc healthcheck

# Or via API
curl https://ncc.company.com/api/v1/health

# Agent health
narad-ncc agent list --status online --count
```

### Q30: Where are the logs stored?
| Component | Location |
|---|---|
| NCC | `/var/log/narad/ncc.log` and `journalctl -u narad-ncc` |
| Agent (Linux) | `/var/log/narad/agent.log` and `journalctl -u narad-agent` |
| Agent (Windows) | `C:\ProgramData\Narad\Agent\logs\agent.log` |

---

## Billing and Licensing

### Q31: How is licensing handled?
Narad is licensed based on:
- **Number of agents** (each server running an agent counts)
- **Support tier** (Standard, Premium, Enterprise)
- **Features** (some features require specific license tiers)

Check your current license: `narad-ncc license status`

### Q32: What happens when the license expires?
A 30-day grace period applies. During the grace period:
- **Days 1–15**: Full functionality, warning banners in UI
- **Days 16–30**: New connections are blocked; existing tunnels work; agent onboarding disabled
- **After 30 days**: All functionality suspended

Contact your account manager 60+ days before expiry to renew.

---

## Integration

### Q33: Can Narad integrate with Kubernetes?
Yes. Narad provides:
- **Agent DaemonSet** — Deploy one agent per Kubernetes node
- **Service auto-discovery** — Automatically detect Kubernetes services
- **Ingress integration** — Route external traffic via Narad tunnels
- **Helm chart** for NCC deployment on Kubernetes

### Q34: Does Narad work with cloud providers?
Yes. Narad works with:
- **AWS** (EC2, ECS, EKS, Lambda via agent on VPC)
- **Azure** (VMs, AKS, Container Instances)
- **GCP** (Compute Engine, GKE, Cloud Run)
- **On-premises** data centers
- **Hybrid** — Connect across any combination

### Q35: Is there a Terraform provider?
Yes. The official Narad Terraform provider supports:
- Agent management
- Connection management
- Policy management
- Service registration
- Alert configuration

```hcl
resource "narad_connection" "db_access" {
  name          = "app-to-db"
  source_agent  = "app-server-01"
  target_agent  = "db-primary-01"
  target_port   = 5432
  protocol      = "tcp"
}
```

### Q36: What APIs are available?
Narad provides a comprehensive REST API for all operations. API documentation
is available at `https://ncc.company.com/api/docs` (Swagger UI) when logged in.
CLI (`narad-ncc`) and SDKs (Python, Go, JavaScript) are also available.

---

## Migration

### Q37: Can I migrate from a VPN to Narad?
Yes. The recommended approach:
1. Deploy Narad agents alongside existing VPN infrastructure
2. Migrate services one at a time, testing each migration
3. After all services are migrated, decommission the VPN

No downtime is required — both can coexist during the migration.

### Q38: Can I migrate from another connectivity tool (Tailscale, ZeroTier, etc.)?
Yes. Narad provides import tools and migration guides for common platforms.
Contact support for platform-specific migration assistance.

### Q39: What is the migration path from Narad 2.x to 3.x?
Narad 3.x is a major rewrite and requires a fresh installation. Data migration
tools are available for exporting agents, connections, and policies from 2.x
and importing into 3.x. Contact support for the migration runbook.

---

## Support

### Q40: How do I get support?
| Channel | Use For |
|---|---|
| **Documentation** (`docs.narad.io`) | Self-service answers |
| **In-app help** (question mark icon) | Guided help within NCC |
| **Community forum** (`community.narad.io`) | Questions, best practices, community support |
| **Email support** (`support@narad.io`) | Bug reports, feature requests |
| **Phone support** | Sev 1 incidents (Enterprise tier) |
| **Slack Connect** | Real-time support (Enterprise tier) |

### Q41: How do I file a bug report?
1. Collect a diagnostic bundle: `narad-ncc diagnostics collect`
2. Go to **Help** → **Submit Bug Report**
3. Attach the diagnostic bundle
4. Describe:
   - What you were doing
   - What you expected to happen
   - What actually happened
   - Steps to reproduce

### Q42: What is the SLA for support?
| Tier | Sev 1 Response | Sev 2 Response | Sev 3 Response |
|---|---|---|---|
| Enterprise | 15 minutes | 1 hour | 4 hours |
| Premium | 1 hour | 4 hours | 1 business day |
| Standard | 4 hours | 1 business day | 2 business days |

---

## Related Documentation

- [Getting Started](../13_Help/GettingStarted.md)
- [User Guide](../18_UserGuide/UserGuide.md)
- [Administrator Guide](../17_AdminGuide/AdminGuide.md)
- [Installation Guide](../12_Runbooks/InstallationGuide.md)
