import { useState } from 'react'
import { motion } from 'framer-motion'
import { Search, HelpCircle, ChevronDown } from 'lucide-react'

const faqCategories: Record<string, { q: string; a: string }[]> = {
  General: [
    { q: 'What is Narad?', a: 'Narad is a Universal Enterprise Connectivity Platform that orchestrates, secures, monitors, and documents inter-service communication across hybrid and multi-cloud environments. It provides a unified control plane for service-to-service networking with built-in AI assistance.' },
    { q: 'What does the name Narad mean?', a: 'Narad is named after Narada, the divine sage and cosmic messenger in Hindu mythology who traverses all realms carrying messages and knowledge. Similarly, Narad connects every service, server, and API across your infrastructure.' },
    { q: 'Who should use Narad?', a: 'Platform engineers, SRE teams, DevOps engineers, software architects, security engineers, and developers managing distributed microservice architectures across hybrid infrastructure.' },
    { q: 'How is Narad different from Istio or Consul?', a: 'Narad combines service mesh, API gateway, documentation, knowledge base, AI assistant, and RCA engine in one platform. Unlike Istio or Consul which focus on networking only, Narad provides unified orchestration + documentation + AI operations.' },
  ],
  Installation: [
    { q: 'How do I install the Narad Agent?', a: 'The Agent is a single binary (< 30 MB). On Linux: curl install script | bash. On Windows: download MSI installer. Agents connect outbound to NCC — no inbound ports needed.' },
    { q: 'What are the Agent system requirements?', a: '< 50 MB RAM at idle, < 2% CPU. Runs on Linux (x86_64, aarch64), Windows, and macOS. Requires outbound network access to the NCC on port 8443.' },
    { q: 'How do I deploy the NCC?', a: 'NCC runs as a Docker container or on Kubernetes. Use docker-compose.yml for dev. For production, use Helm charts with 3+ replicas, PostgreSQL, Redis, and NATS.' },
  ],
  Configuration: [
    { q: 'How do I configure alert rules?', a: 'Navigate to Alerts → Alert Rules → Create Rule. Define metric (cpu_percent, ram_percent, latency_ms), condition (gt/lt), threshold, duration, severity, and notification channels.' },
    { q: 'What is the heartbeat interval?', a: 'Agents send heartbeats every 250ms to NCC via bidirectional gRPC streaming. The heartbeat carries CPU, RAM, Disk, active connections, and tunnel counts.' },
    { q: 'How do I enable MFA?', a: 'After login, go to Profile → Security → Enable MFA. Scan the QR code with Google Authenticator or any TOTP app. Enter the verification code to activate.' },
  ],
  Connectivity: [
    { q: 'How do tunnels work?', a: 'NCC orchestrates encrypted tunnels between agents. Each tunnel uses mTLS 1.3, supports 10,000+ multiplexed channels, and can use zstd compression. Tunnels auto-reconnect on failure.' },
    { q: 'What protocols do connections support?', a: '12 protocols: TCP, UDP, HTTP, HTTPS, gRPC, WebSocket, Kafka, NATS, RabbitMQ, FIX Protocol, MQTT, and Custom. Each has protocol-specific configuration.' },
    { q: 'How does service discovery work?', a: 'Agents scan listening ports and detect HTTP/gRPC services. They report discovered services to NCC. Applications resolve services by name via the Bridge SDK — no hardcoded IPs or ports.' },
  ],
  Security: [
    { q: 'Is all traffic encrypted?', a: 'Yes. Narad enforces mTLS 1.3 on all internal communication (Agent-to-NCC and Agent-to-Agent). Certificates are auto-issued and rotated via HashiCorp Vault PKI.' },
    { q: 'What authentication methods are supported?', a: 'Human users: JWT (RS256) with MFA (TOTP). Agents: mTLS certificates. SDK clients: API keys. SSO via OIDC/SAML integration (Okta, Azure AD, Keycloak).' },
    { q: 'How does RBAC work?', a: '6 roles: super_admin, admin, operator, developer, viewer, auditor. 13 granular permissions (servers:read, users:write, etc.). Middleware enforces permissions on every API endpoint.' },
  ],
  'AI Agents': [
    { q: 'What AI agents are available?', a: '13 specialized agents: Narad Sentinel (health), Tunnel Master (tunnels), Latency Optimizer, Service Guardian, Dependency Analyzer, Log Intelligence, RCA Investigator, Self-Healing Agent, Capacity Planner, Security Sentinel, Knowledge Manager, Operations Analyst, Connector Manager.' },
    { q: 'Can AI take autonomous actions?', a: 'Yes, through three governance modes: Advisory (AI suggests, human decides), Approval Required (AI requests approval for critical actions), Autonomous (AI acts independently with full audit trail).' },
    { q: 'What LLM providers are supported?', a: 'DeepSeek V4 Pro (infrastructure reasoning, RCA), OpenAI GPT (documentation, knowledge), Claude (architecture reviews), and Local AI (offline/sensitive data). The LLM Router selects the best model per task.' },
  ],
  Troubleshooting: [
    { q: 'Agent shows offline — what should I check?', a: '1) Verify agent process is running (systemctl status narad-agent). 2) Check network connectivity to NCC on port 8443. 3) Check agent logs at /var/log/narad/agent.log. 4) Verify TLS certificates haven\'t expired.' },
    { q: 'Tunnel not connecting between agents', a: 'Check: 1) Both agents are online. 2) Firewall allows agent-to-agent communication on configured port range (10000-11000). 3) Certificate validity on both agents. 4) NCC has authorized the tunnel.' },
    { q: 'Dashboard shows stale data', a: 'The dashboard uses WebSocket for real-time updates. If WebSocket fails, it falls back to 10-second polling. Check browser console for WebSocket errors. Verify NCC WebSocket endpoint is accessible.' },
  ],
}

export function FAQPage() {
  const [search, setSearch] = useState('')
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})

  const toggle = (key: string) => setExpanded(prev => ({ ...prev, [key]: !prev[key] }))

  return (
    <div className="max-w-4xl mx-auto">
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white flex items-center gap-2"><HelpCircle size={22} className="text-blue-400" />Frequently Asked Questions</h1>
        <p className="text-gray-400 text-sm mt-1">Find answers to common questions about Narad</p>
      </motion.div>
      <div className="relative mb-6">
        <Search size={16} className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-500" />
        <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search FAQs..." className="w-full pl-11 pr-4 py-3 bg-gray-900/80 border border-gray-800 rounded-2xl text-white text-sm placeholder-gray-500 focus:outline-none focus:border-blue-500 transition-all" />
      </div>
      <div className="space-y-4">
        {Object.entries(faqCategories).map(([cat, items]) => {
          const filtered = items.filter(i => !search || i.q.toLowerCase().includes(search.toLowerCase()) || i.a.toLowerCase().includes(search.toLowerCase()))
          if (filtered.length === 0) return null
          return (
            <motion.div key={cat} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} className="bg-gray-900/80 border border-gray-800/50 rounded-2xl overflow-hidden">
              <div className="px-5 py-3 border-b border-gray-800/50 text-white font-medium text-sm">{cat}</div>
              {filtered.map((item, i) => {
                const key = `${cat}-${i}`
                return (
                  <div key={key} className="border-b border-gray-800/30 last:border-0">
                    <button onClick={() => toggle(key)} className="w-full text-left px-5 py-3 flex items-center justify-between hover:bg-gray-800/30 transition-all">
                      <span className="text-gray-300 text-sm pr-4">{item.q}</span>
                      <motion.div animate={{ rotate: expanded[key] ? 180 : 0 }} transition={{ duration: 0.2 }}><ChevronDown size={16} className="text-gray-500" /></motion.div>
                    </button>
                    {expanded[key] && <motion.div initial={{ height: 0 }} animate={{ height: 'auto' }} className="overflow-hidden"><div className="px-5 pb-4 text-gray-400 text-sm leading-relaxed">{item.a}</div></motion.div>}
                  </div>
                )
              })}
            </motion.div>
          )
        })}
      </div>
    </div>
  )
}
