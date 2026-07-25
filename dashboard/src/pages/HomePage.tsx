import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { motion, AnimatePresence } from 'framer-motion'
import { useAuth } from '../auth/AuthContext'
import { useQuery } from '@tanstack/react-query'
import { listServers } from '../api/servers'
import {
  LayoutDashboard, Server, Activity, Shield, Zap, ArrowRight, Sparkles,
  Globe, BookOpen, Code, GitBranch, Wifi, BrainCircuit, Network,
  FileText, MessageCircle, LifeBuoy, Download, ChevronRight, Key
} from 'lucide-react'

const container = { hidden: { opacity: 0 }, show: { opacity: 1, transition: { staggerChildren: 0.06 } } }
const item = { hidden: { opacity: 0, y: 20 }, show: { opacity: 1, y: 0, transition: { duration: 0.4 } } }

const features = [
  { icon: Network, title: 'Universal Connectivity', desc: 'Connect servers, services, APIs, databases, and external systems. 12 protocols supported including TCP, HTTP, gRPC, Kafka, FIX.', color: 'text-blue-400', bg: 'bg-blue-500/5' },
  { icon: BrainCircuit, title: 'AI-Powered Operations', desc: '13 specialized AI agents monitor, predict, and self-heal your infrastructure. BOD/EOD automation with retry and escalation.', color: 'text-purple-400', bg: 'bg-purple-500/5' },
  { icon: Shield, title: 'Zero Trust Security', desc: 'mTLS 1.3 everywhere. JWT + MFA authentication. 6-role RBAC with 36 granular permissions. Immutable audit trail.', color: 'text-green-400', bg: 'bg-green-500/5' },
  { icon: Activity, title: 'Real-Time Observability', desc: '250ms heartbeats from every server. Prometheus metrics, centralized logging, 8 notification channels.', color: 'text-yellow-400', bg: 'bg-yellow-500/5' },
  { icon: BookOpen, title: 'Integrated Knowledge Base', desc: '200+ documentation files, 24 modules, terminology dictionary, FAQ, troubleshooting guides with AI-powered search.', color: 'text-cyan-400', bg: 'bg-cyan-500/5' },
  { icon: Zap, title: 'Autonomous Self-Healing', desc: 'Auto-restart services, reconnect tunnels, rotate certificates, execute runbooks. Logged, audited, reversible.', color: 'text-rose-400', bg: 'bg-rose-500/5' },
]

const integrations = [
  { name: 'TalkDelta', desc: 'Options Greeks & Volatility', status: 'connected' },
  { name: 'TalkOptions', desc: 'Multi-leg Strategy Builder', status: 'connected' },
  { name: 'TalkOffice', desc: 'Back-Office & Settlement', status: 'connected' },
  { name: 'Delta XI', desc: 'Low-Latency Execution', status: 'connected' },
  { name: 'TradePilot', desc: 'Trade Management', status: 'connected' },
  { name: 'Hanuman', desc: 'Feed Server', status: 'connected' },
  { name: 'AALAP', desc: 'Trading Calls Distribution', status: 'connected' },
  { name: 'Vidur', desc: 'Analytics Dashboard', status: 'coming' },
  { name: 'Arjun', desc: 'Risk Management', status: 'coming' },
  { name: 'API Doctor', desc: 'API Health Monitoring', status: 'coming' },
]

const faqItems = [
  { q: "What is Narad Engine?", a: "Narad is a Universal Enterprise Connectivity Platform that orchestrates, secures, monitors, and documents inter-service communication across hybrid and multi-cloud environments. It serves as the central nervous system for enterprise infrastructure." },
  { q: "How does Narad handle security?", a: "Narad enforces Zero Trust security with mTLS 1.3 on all communication, JWT + MFA authentication, 6-role RBAC with 36 permissions, CSRF protection, rate limiting, and immutable hash-chained audit logs." },
  { q: "What protocols are supported?", a: "TCP, UDP, HTTP/HTTPS, gRPC, WebSocket, Kafka, NATS, RabbitMQ, FIX Protocol 4.4, MQTT, and custom protocols via the Bridge SDK for Go, Python, Node.js, Java, C++, and .NET." },
  { q: "Can Narad self-heal?", a: "Yes. 13 AI agents (Sentinel, Tunnel Master, Service Guardian, RCA Investigator, Self-Healing, etc.) autonomously detect failures, restart services, reconnect tunnels, and execute remediation runbooks." },
  { q: "How is Narad deployed?", a: "Windows native, Linux (Ubuntu/RHEL/Debian), Docker Compose, Kubernetes. Silent installation via JSON config. 14-step enterprise SetupWizard available." },
  { q: "What AI capabilities are included?", a: "Multi-LLM router (DeepSeek V4 Pro, OpenAI, Claude, Local), 13 specialized AI agents, Digital Twin simulation, Knowledge Graph, AI Governance with approval workflows, and RAG-powered Knowledge Base search." },
]

export function HomePage() {
  const { user } = useAuth()
  const navigate = useNavigate()
  const { data: serverData } = useQuery({ queryKey: ['servers'], queryFn: () => listServers({ limit: 100 }) })
  const servers = serverData?.data || []
  const online = servers.filter((s: any) => s.status === 'online').length
  const total = serverData?.meta?.total || servers.length
  const [activeFAQ, setActiveFAQ] = useState<number | null>(null)

  return (
    <div style={{ background: 'linear-gradient(180deg, #f8fafc 0%, #f1f5f9 100%)' }}>
      {/* Hero */}
      <section className="relative overflow-hidden" style={{ background: 'linear-gradient(135deg, #1e3a5f 0%, #0f172a 50%, #1e1b4b 100%)' }}>
        <div className="absolute inset-0 bg-[url('data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iNjAiIGhlaWdodD0iNjAiIHZpZXdCb3g9IjAgMCA2MCA2MCIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48ZyBmaWxsPSJub25lIiBmaWxsLXJ1bGU9ImV2ZW5vZGQiPjxnIGZpbGw9IiNmZmYiIGZpbGwtb3BhY2l0eT0iMC4wMiI+PHBhdGggZD0iTTM2IDE4YzEuNjU3IDAgMy0xLjM0MyAzLTNzLTEuMzQzLTMtMy0zLTMgMS4zNDMtMyAzIDEuMzQzIDMgMyAzem0wIDMwYzEuNjU3IDAgMy0xLjM0MyAzLTNzLTEuMzQzLTMtMy0zLTMgMS4zNDMtMyAzIDEuMzQzIDMgMyAzeiIvPjwvZz48L2c+PC9zdmc+')] opacity-50" />
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 sm:py-32 relative z-10">
          <motion.div initial={{ opacity: 0, y: 30 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.8 }} className="text-center">
            <div className="inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-white/5 border border-white/10 text-blue-300 text-sm mb-8">
              <Sparkles size={16} />v1.0.0 — Enterprise Ready
            </div>
            <h1 className="text-4xl sm:text-6xl lg:text-7xl font-bold text-white tracking-tight mb-6">
              Narad Engine
            </h1>
            <p className="text-lg sm:text-xl text-blue-100/80 max-w-3xl mx-auto mb-10 leading-relaxed">
              Universal Enterprise Connectivity & Autonomous Operations Platform. 
              Connect, monitor, secure, and self-heal your entire infrastructure with AI-powered intelligence.
            </p>
            <div className="flex flex-wrap gap-4 justify-center">
              {user ? (
                <>
                  <button onClick={() => navigate('/dashboard')} className="px-8 py-3.5 bg-gradient-to-r from-blue-600 to-blue-700 text-white rounded-xl text-base font-semibold hover:shadow-lg hover:shadow-blue-500/25 transition-all flex items-center gap-2">
                    <LayoutDashboard size={18} />Dashboard
                  </button>
                  <button onClick={() => navigate('/servers')} className="px-8 py-3.5 bg-white/5 border border-white/10 text-white rounded-xl text-base font-semibold hover:bg-white/10 transition-all flex items-center gap-2">
                    <Server size={18} />Servers {total > 0 && `(${online}/${total})`}
                  </button>
                </>
              ) : (
                <>
                  <button onClick={() => navigate('/login')} className="px-8 py-3.5 bg-gradient-to-r from-blue-600 to-blue-700 text-white rounded-xl text-base font-semibold hover:shadow-lg hover:shadow-blue-500/25 transition-all flex items-center gap-2">
                    <Key size={18} />Sign In
                  </button>
                  <button onClick={() => navigate('/setup')} className="px-8 py-3.5 bg-white/5 border border-white/10 text-white rounded-xl text-base font-semibold hover:bg-white/10 transition-all flex items-center gap-2">
                    <Download size={18} />Get Started
                  </button>
                </>
              )}
              <button onClick={() => navigate('/ai-ask')} className="px-8 py-3.5 bg-purple-600 text-white rounded-xl text-base font-semibold hover:bg-purple-700 transition-all flex items-center gap-2">
                <Sparkles size={18} />Ask Narad AI
              </button>
            </div>
          </motion.div>
        </div>
      </section>

      {/* Stats Bar */}
      <section className="relative -mt-10 z-20 max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <motion.div variants={container} initial="hidden" whileInView="show" viewport={{ once: true }} className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {[
            { v: String(total || '0'), l: 'Servers', icon: Server, c: 'text-blue-600' },
            { v: String(online || '0'), l: 'Online', icon: Activity, c: 'text-green-600' },
            { v: '0', l: 'API Endpoints', icon: Code, c: 'text-purple-600' },
            { v: '0', l: 'AI Agents', icon: BrainCircuit, c: 'text-rose-600' },
          ].map(s => (
            <motion.div key={s.l} variants={item} className="bg-white rounded-2xl shadow-lg border border-gray-100 p-6 text-center hover:shadow-xl transition-shadow">
              <s.icon size={24} className={`${s.c} mx-auto mb-3`} />
              <div className={`text-3xl font-bold ${s.c}`}>{s.v}</div>
              <div className="text-sm text-gray-500 mt-1">{s.l}</div>
            </motion.div>
          ))}
        </motion.div>
      </section>

      {/* Features Grid */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24">
        <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="text-center mb-16">
          <h2 className="text-3xl sm:text-4xl font-bold text-gray-900 mb-4">Everything You Need to Run Enterprise Infrastructure</h2>
          <p className="text-lg text-gray-500 max-w-2xl mx-auto">Narad provides a complete platform for connectivity, security, observability, and AI-powered operations — all in one place.</p>
        </motion.div>
        <motion.div variants={container} initial="hidden" whileInView="show" viewport={{ once: true }} className="grid sm:grid-cols-2 lg:grid-cols-3 gap-6">
          {features.map(f => (
            <motion.div key={f.title} variants={item} className={`${f.bg} rounded-2xl p-6 border border-gray-100 hover:shadow-lg transition-all`}>
              <f.icon size={28} className={`${f.color} mb-4`} />
              <h3 className="text-lg font-semibold text-gray-900 mb-2">{f.title}</h3>
              <p className="text-gray-500 text-sm leading-relaxed">{f.desc}</p>
            </motion.div>
          ))}
        </motion.div>
      </section>

      {/* How It Works — Animated Workflow */}
      <section className="py-24" style={{ background: 'linear-gradient(135deg, #0f172a 0%, #1e1b4b 100%)' }}>
        <div className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <h2 className="text-3xl sm:text-4xl font-bold text-white mb-4">How Narad Engine Works</h2>
          <p className="text-gray-400 mb-12">Every request flows through Narad's intelligent routing, security, and monitoring layers.</p>
          <div className="flex flex-col items-center gap-3">
            {[
              { label: 'Application', icon: Globe, color: 'text-blue-400' },
              { label: 'Narad Engine', icon: Network, color: 'text-purple-400' },
              { label: 'Routing & Validation', icon: GitBranch, color: 'text-cyan-400' },
              { label: 'Authentication', icon: Shield, color: 'text-green-400' },
              { label: 'Communication Protocol', icon: Wifi, color: 'text-yellow-400' },
              { label: 'Target Services', icon: Server, color: 'text-rose-400' },
              { label: 'Monitoring & Observability', icon: Activity, color: 'text-orange-400' },
              { label: 'Logs & Audit Trail', icon: FileText, color: 'text-gray-400' },
            ].map((step, i) => (
              <motion.div key={step.label} initial={{ opacity: 0, x: -20 }} whileInView={{ opacity: 1, x: 0 }} viewport={{ once: true }} transition={{ delay: i * 0.1 }} className="flex items-center gap-4 w-full max-w-md">
                <div className={`w-10 h-10 rounded-xl ${step.color.replace('text', 'bg')}/10 flex items-center justify-center shrink-0`}>
                  <step.icon size={18} className={step.color} />
                </div>
                <div className="flex-1 text-left">
                  <span className="text-white font-medium text-sm">{step.label}</span>
                </div>
                {i < 7 && <ArrowRight size={16} className="text-gray-600 shrink-0" />}
              </motion.div>
            ))}
            <motion.div initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={{ once: true }} className="mt-8 text-center">
              <div className="inline-flex items-center gap-2 text-sm text-gray-400">
                <Sparkles size={14} className="text-purple-400" />
                AI-Powered Analytics & Self-Healing
              </div>
            </motion.div>
          </div>
        </div>
      </section>

      {/* Integrations */}
      <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-24">
        <div className="text-center mb-16">
          <h2 className="text-3xl font-bold text-gray-900 mb-4">AlgoIQ Ecosystem Integrations</h2>
          <p className="text-gray-500 max-w-2xl mx-auto">Narad connects seamlessly with the entire AlgoIQ product ecosystem for trading, analytics, risk management, and operations.</p>
        </div>
        <div className="grid sm:grid-cols-2 lg:grid-cols-5 gap-4">
          {integrations.map(p => (
            <motion.div key={p.name} whileHover={{ y: -2 }} className="bg-white rounded-xl border border-gray-100 p-4 text-center hover:shadow-md transition-all">
              <div className="font-semibold text-gray-900 text-sm mb-1">{p.name}</div>
              <div className="text-gray-500 text-xs mb-3">{p.desc}</div>
              {p.status === 'connected' ? (
                <span className="inline-flex items-center gap-1 text-xs text-green-600 bg-green-50 px-2 py-0.5 rounded-full">Connected</span>
              ) : (
                <span className="inline-flex items-center gap-1 text-xs text-gray-400 bg-gray-50 px-2 py-0.5 rounded-full">Coming Soon</span>
              )}
            </motion.div>
          ))}
        </div>
      </section>

      {/* FAQ Accordion */}
      <section className="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-24">
        <div className="text-center mb-12">
          <h2 className="text-3xl font-bold text-gray-900 mb-4">Frequently Asked Questions</h2>
        </div>
        <div className="space-y-3">
          {faqItems.map((f, i) => (
            <motion.div key={i} initial={{ opacity: 0, y: 10 }} whileInView={{ opacity: 1, y: 0 }} viewport={{ once: true }} className="bg-white rounded-xl border border-gray-100 overflow-hidden">
              <button onClick={() => setActiveFAQ(activeFAQ === i ? null : i)} className="w-full flex items-center justify-between p-5 text-left hover:bg-gray-50 transition-colors">
                <span className="font-medium text-gray-900 pr-4">{f.q}</span>
                <ChevronRight size={18} className={`text-gray-400 transition-transform shrink-0 ${activeFAQ === i ? 'rotate-90' : ''}`} />
              </button>
              <AnimatePresence>
                {activeFAQ === i && (
                  <motion.div initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }} className="overflow-hidden">
                    <div className="px-5 pb-5 text-gray-600 text-sm leading-relaxed border-t border-gray-50 pt-4">{f.a}</div>
                  </motion.div>
                )}
              </AnimatePresence>
            </motion.div>
          ))}
        </div>
      </section>

      {/* Quick Links */}
      <section className="border-t border-gray-100 py-24" style={{ background: 'linear-gradient(180deg, #f8fafc 0%, #e2e8f0 100%)' }}>
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
          <h2 className="text-2xl font-bold text-gray-900 mb-8">Explore Narad</h2>
          <div className="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-3">
            {[
              { label: 'Dashboard', path: '/dashboard', icon: LayoutDashboard },
              { label: 'Servers', path: '/servers', icon: Server },
              { label: 'AI Ask', path: '/ai-ask', icon: Sparkles },
              { label: 'Topology', path: '/topology', icon: GitBranch },
              { label: 'API Docs', path: '/docs', icon: BookOpen },
              { label: 'KB Browser', path: '/knowledge-base', icon: FileText },
              { label: 'Troubleshoot', path: '/troubleshooting', icon: LifeBuoy },
              { label: 'FAQ', path: '/faq', icon: MessageCircle },
            ].map(l => (
              <button key={l.label} onClick={() => navigate(l.path)} className="flex flex-col items-center gap-2 p-4 bg-white rounded-xl border border-gray-100 hover:shadow-md hover:border-blue-200 transition-all group">
                <l.icon size={24} className="text-gray-400 group-hover:text-blue-600 transition-colors" />
                <span className="text-xs font-medium text-gray-600 group-hover:text-gray-900">{l.label}</span>
              </button>
            ))}
          </div>
        </div>
      </section>
    </div>
  )
}
