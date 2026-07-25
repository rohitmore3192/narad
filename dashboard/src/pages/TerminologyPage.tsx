import { useState } from 'react'
import { motion } from 'framer-motion'
import { Search, BookOpen, ExternalLink } from 'lucide-react'

const terms = [
  { term: 'Narad Agent', definition: 'Lightweight binary (< 50 MB RAM, < 30 MB disk) installed on every managed server. Reports to NCC via gRPC, collects system metrics, manages tunnels, and discovers services.', business: 'Enables any server to join the Narad connectivity fabric without manual configuration.', technical: 'Rust binary using tokio async runtime, tonic gRPC client, sysinfo for metrics. Runs as systemd service (Linux) or Windows Service.', related: ['NCC', 'Tunnel Engine', 'Heartbeat Protocol'] },
  { term: 'NCC (Narad Control Center)', definition: 'Central control plane of Narad. Go-based application managing registries, orchestration, policies, dashboard, and agent coordination.', business: 'Single pane of glass for all connectivity management — replaces 4-7 separate tools.', technical: 'Go modular monolith with chi routing, sqlx database, zerolog logging. Deployed as Docker container on Kubernetes.', related: ['Agent', 'Dashboard', 'API Gateway'] },
  { term: 'Tunnel', definition: 'Encrypted, multiplexed communication channel between two Narad Agents. Carries service-to-service traffic over mTLS 1.3 with optional zstd compression.', business: 'Enables secure cross-network communication without VPNs or open firewall ports.', technical: 'TCP connection with TLS 1.3 + mTLS. Frame-based multiplexing supports 10,000+ logical channels. Credit-based flow control per channel.', related: ['Tunnel Engine', 'mTLS', 'Compression', 'Multiplexing'] },
  { term: 'mTLS (Mutual TLS)', definition: 'Transport Layer Security where both client AND server authenticate each other using X.509 certificates. All Narad internal communication uses mTLS 1.3.', business: 'Zero Trust security — no implicit trust between any two components.', technical: 'TLS 1.3 with mutual certificate verification. Certificates issued by Vault PKI. Certificate pinning prevents MITM attacks.', related: ['Certificate Management', 'Vault', 'Zero Trust'] },
  { term: 'Heartbeat', definition: 'Bidirectional gRPC streaming between Agent and NCC at 250ms intervals. Carries agent status, system metrics (CPU, RAM, Disk), and configuration deltas.', business: 'Real-time visibility into every server\'s health. Enables proactive alerting.', technical: 'gRPC bidirectional stream. 250ms interval. Payload: cpu_percent, ram_used_bytes, disk_used_bytes, active_connections, active_tunnels, uptime_seconds.', related: ['Agent', 'NCC', 'Health Monitoring'] },
  { term: 'Service Discovery', definition: 'Mechanism by which services locate each other dynamically by name (not IP). Narad provides registry-backed discovery with health-aware filtering.', business: 'Developers write narad.connect("service-name") — no hardcoded IPs or ports.', technical: 'Agents scan listening ports and detect HTTP/gRPC. NCC maintains service registry. Bridge SDK resolves names to healthy instances.', related: ['Service Registry', 'Bridge SDK', 'DNS'] },
  { term: 'RCA (Root Cause Analysis)', definition: 'Systematic process of identifying the fundamental cause of an incident. Narad automates correlation, timeline reconstruction, and report generation.', business: 'Reduces MTTR from hours to minutes. Eliminates manual log correlation.', technical: 'AI agent correlates alerts, logs, metrics, and topology changes. Ranks probable causes by confidence score. Generates incident timeline and remediation suggestions.', related: ['RCA Engine', 'Incident Management', 'AI Assistant'] },
  { term: 'RAG (Retrieval-Augmented Generation)', definition: 'AI technique combining retrieval from a knowledge base with language model generation. Powers the Narad AI Assistant for grounded, context-aware responses.', business: 'AI answers are based on actual platform state and documentation — not hallucinations.', technical: 'Retrieves relevant documents from KB, feeds as context to LLM. Ensures responses are grounded in Narad\'s actual configuration and state.', related: ['AI Assistant', 'Knowledge Base', 'LLM Router'] },
  { term: 'Digital Twin', definition: 'Real-time virtual replica of your entire infrastructure — servers, services, connections, tunnels, dependencies.', business: 'Simulate changes before applying them. Know the impact of a restart before executing it.', technical: 'Snapshot of all entities (servers, services, connections, tunnels). Simulation engine predicts impact, downtime, and rollback strategy.', related: ['Simulation', 'Impact Analysis', 'Change Management'] },
  { term: 'Self-Healing', definition: 'Autonomous remediation engine that can restart services, reconnect tunnels, rotate certificates, and execute approved runbooks without human intervention.', business: 'Reduces downtime. Services recover automatically within seconds.', technical: 'AI agent monitors health events. Executes pre-approved actions (restart, reconnect, rotate). Every action is logged, audited, and reversible. Governance modes control autonomy level.', related: ['AI Agents', 'Governance', 'Runbooks'] },
  { term: 'Zero Trust', definition: 'Security model where no entity is trusted by default — every access is authenticated, authorized, and encrypted. Narad is built on Zero Trust principles.', business: 'Eliminates implicit trust. Even internal traffic is encrypted and authenticated.', technical: 'mTLS everywhere. Every request authenticated independently. Least privilege RBAC. Certificate-based identity for all components.', related: ['mTLS', 'RBAC', 'Certificate Management'] },
  { term: 'Multiplexing', definition: 'Carrying multiple logical channels (streams) over a single physical connection. Narad tunnels support 10,000+ concurrent multiplexed channels.', business: 'Single TCP connection handles all communication between two agents — efficient and firewall-friendly.', technical: 'Frame-based protocol with channel IDs. Each channel has independent flow control and backpressure. Credit-based window (64KB default).', related: ['Tunnel', 'Flow Control', 'Frame Protocol'] },
  { term: 'Knowledge Graph', definition: 'Semantic network connecting all Narad entities with typed relationships — servers, services, APIs, connections, documents, incidents.', business: 'AI can reason across relationships. Ask "what depends on payment-api?" and get a complete answer.', technical: 'Graph database model. Nodes (server, service, API) connected by edges (RUNS_ON, DEPENDS_ON, CONNECTS_TO). Supports graph traversal queries.', related: ['AI Assistant', 'Digital Twin', 'Dependency Analyzer'] },
  { term: 'Event Bus', definition: 'Internal messaging system (NATS) for asynchronous communication between NCC components. Used for metrics ingestion, alert evaluation, and config change notifications.', business: 'Decouples NCC components. Enables real-time processing of 10,000+ metrics/sec.', technical: 'NATS pub/sub with at-least-once delivery. Topics: config.changed, alert.evaluate, metrics.ingest. Lightweight — single binary, < 20 MB.', related: ['NATS', 'Pub/Sub', 'Asynchronous'] },
  { term: 'Connector', definition: 'Integration point for external systems — EXE applications, engines (Ganesh, Surya), databases (PostgreSQL, Redis), and external services (FIX, Kafka, TradingView).', business: '28 pre-built connectors. Connect any system to Narad in minutes.', technical: 'Connector registry with category (exe/engine/database/external), protocol, health URL, and configuration. Auto-validated on registration.', related: ['Connection Manager', 'EXE Framework', 'Engine Framework'] },
]

export function TerminologyPage() {
  const [search, setSearch] = useState('')

  const filtered = search ? terms.filter(t => t.term.toLowerCase().includes(search.toLowerCase()) || t.definition.toLowerCase().includes(search.toLowerCase())) : terms

  return (
    <div className="max-w-5xl mx-auto">
      <motion.div initial={{ opacity: 0, y: -10 }} animate={{ opacity: 1, y: 0 }} className="mb-6">
        <h1 className="text-2xl font-bold text-white flex items-center gap-2"><BookOpen size={22} className="text-purple-400" />Terminology Dictionary</h1>
        <p className="text-gray-400 text-sm mt-1">Understand every technical term in the Narad ecosystem</p>
      </motion.div>
      <div className="relative mb-6">
        <Search size={16} className="absolute left-4 top-1/2 -translate-y-1/2 text-gray-500" />
        <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search terms... (e.g., tunnel, mTLS, heartbeat)" className="w-full pl-11 pr-4 py-3 bg-gray-900/80 border border-gray-800 rounded-2xl text-white text-sm placeholder-gray-500 focus:outline-none focus:border-purple-500 transition-all" />
      </div>
      <div className="space-y-3">
        {filtered.map((t, i) => (
          <motion.div key={t.term} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: i * 0.03 }} className="bg-gray-900/80 border border-gray-800/50 rounded-2xl p-5">
            <h3 className="text-white font-semibold text-sm mb-2">{t.term}</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div><div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Definition</div><p className="text-gray-300 text-xs leading-relaxed">{t.definition}</p></div>
              <div><div className="text-[10px] text-gray-500 uppercase tracking-wider mb-1">Business Meaning</div><p className="text-gray-300 text-xs leading-relaxed">{t.business}</p></div>
            </div>
            <div className="mt-3 pt-3 border-t border-gray-800/50 flex items-center justify-between">
              <div className="flex items-center gap-2 flex-wrap">
                <span className="text-[10px] text-gray-600">Related:</span>
                {t.related.map(r => <span key={r} className="text-[10px] px-1.5 py-0.5 bg-gray-800 rounded text-gray-400">{r}</span>)}
              </div>
              <span className="text-[10px] text-gray-600 flex items-center gap-1"><ExternalLink size={10} /> Full documentation</span>
            </div>
          </motion.div>
        ))}
        {filtered.length === 0 && <div className="text-center py-16 text-gray-500">No terms found for "{search}"</div>}
      </div>
    </div>
  )
}
